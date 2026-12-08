//go:build !windows && (!linux || !cgo || !vmware_guestlib)

package collectors

func nativeShares(string) (uint64, error) { return 0, errSharesUnsupported }
