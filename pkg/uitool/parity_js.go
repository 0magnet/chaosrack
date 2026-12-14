package uitool

import (
	"fmt"
	"os"
)

func parityPrepare() {}

// runParity starts a browser and an Xvfb, which a page cannot.
func runParity() {
	fmt.Fprintln(os.Stderr, "parity: runs on a host")
	exit(1)
}
