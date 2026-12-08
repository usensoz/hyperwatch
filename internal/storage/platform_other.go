//go:build !linux && !windows

package storage

import (
	"errors"
	"os"
)

func acquire(string, bool, bool) (*os.File, error) {
	return nil, errors.New("history writing is unsupported on this OS")
}

func openRead(path string) (*os.File, error) { return os.Open(path) }
