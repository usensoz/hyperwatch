// Package probe runs bounded local diagnostic commands.
package probe

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

const outputLimit = 4096

type Result struct {
	Output string
	Status string
}

type Runner interface {
	Run(context.Context, string, ...string) Result
}

type Command struct{ Timeout time.Duration }

func (c Command) Run(parent context.Context, executable string, args ...string) Result {
	ctx, cancel := context.WithTimeout(parent, c.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	cmd.WaitDelay = 200 * time.Millisecond
	var output limitedBuffer
	cmd.Stdout, cmd.Stderr = &output, &output
	err := cmd.Run()

	result := Result{Output: strings.TrimSpace(strings.ToValidUTF8(output.buffer.String(), "�")), Status: "ok"}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.Status = "timed out"
	case errors.Is(ctx.Err(), context.Canceled):
		result.Status = "cancelled"
	case errors.Is(err, os.ErrPermission):
		result.Status = "permission denied"
	case errors.Is(err, os.ErrNotExist):
		result.Status = "tool missing"
	case output.truncated:
		result.Status = "output too large"
	case err != nil:
		result.Status = "tool failed"
	}
	return result
}

type limitedBuffer struct {
	buffer    bytes.Buffer
	truncated bool
}

func (b *limitedBuffer) Write(data []byte) (int, error) {
	n := len(data)
	if room := outputLimit - b.buffer.Len(); n > room {
		data = data[:room]
		b.truncated = true
	}
	_, _ = b.buffer.Write(data)
	return n, nil
}
