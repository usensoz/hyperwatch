package probe

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("HYPERWATCH_PROBE_TEST") == "" {
		return
	}
	switch os.Args[len(os.Args)-1] {
	case "sleep":
		time.Sleep(time.Minute)
	case "large":
		fmt.Print(strings.Repeat("x", outputLimit*2))
	}
	os.Exit(0)
}

func TestCommandBounds(t *testing.T) {
	t.Setenv("HYPERWATCH_PROBE_TEST", "1")
	testBinary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	short := Command{Timeout: 100 * time.Millisecond}
	start := time.Now()
	r := short.Run(context.Background(), testBinary, "-test.run=^TestHelperProcess$", "--", "sleep")
	if r.Status != "timed out" || time.Since(start) >= 3*time.Second {
		t.Fatalf("tool should time out promptly: %+v", r)
	}
	long := Command{Timeout: 5 * time.Second}
	r = long.Run(context.Background(), testBinary, "-test.run=^TestHelperProcess$", "--", "large")
	if r.Status != "output too large" || len(r.Output) != outputLimit {
		t.Fatalf("tool output cap failed: %s, %d bytes", r.Status, len(r.Output))
	}
}
