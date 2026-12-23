package uitool

import (
	"fmt"
	"os"
)

func dragsPrepare() {}

// runDrags needs a browser to touch and a window to press in, which a page
// has no way to start.
func runDrags() {
	fmt.Fprintln(os.Stderr, "drags: runs on a host, against a page's server")
	exit(1)
}
