//go:build !windows

package main

import (
	"io"
	"os"
)

func terminalRefresh(out io.Writer) func() {
	f, ok := out.(*os.File)
	if !ok || os.Getenv("TERM") == "" || os.Getenv("TERM") == "dumb" {
		return nil
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return nil
	}
	return func() { _, _ = io.WriteString(out, "\x1b[H\x1b[2J") }
}
