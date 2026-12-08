//go:build !linux && !windows

package detection

func platformSignals() Signals { return Signals{} }
