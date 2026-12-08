//go:build !amd64 && !386

package detection

func cpuSignals() Signals { return Signals{} }
