//go:build !js || !wasm || canvasonly

package attractor

import (
	"runtime"

	"github.com/0magnet/chaosrack/pkg/basin"
)

// basinPrepare has a map as fine as the machine's cores make it soon.
func basinPrepare(e *basin.Explorer) {
	if runtime.GOMAXPROCS(0) > 3 {
		e.Atlas = basin.Atlas{Side: 512, First: 32}
	}
}
