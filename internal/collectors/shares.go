package collectors

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const SharesProbeArgument = "__read-vmware-shares"

var errSharesUnsupported = errors.New("VMware Guest SDK unavailable or does not expose memory shares")
var errSharesRead = errors.New("VMware Guest SDK could not read memory shares")

// RunSharesProbe is called in a separate process so native calls share the
// same bounded execution policy as the Toolbox commands.
func RunSharesProbe(toolbox string, out io.Writer) int {
	if !filepath.IsAbs(toolbox) {
		return 2
	}
	value, err := nativeShares(filepath.Dir(toolbox))
	switch {
	case errors.Is(err, errSharesUnsupported):
		fmt.Fprintln(out, "unsupported")
		return 1
	case err != nil:
		fmt.Fprintln(out, errSharesRead)
		return 1
	default:
		_, err := fmt.Fprintf(out, "%d shares\n", value)
		if err != nil {
			return 1
		}
		return 0
	}
}

func selfExecutable() string {
	path, err := os.Executable()
	if err == nil && filepath.IsAbs(path) {
		return path
	}
	return ""
}
