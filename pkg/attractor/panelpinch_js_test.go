//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"testing"
)

func TestPanelZoomedKeepsWithinItsLimitsAndSnapsToItsOwnSize(t *testing.T) {
	for _, c := range []struct{ zoom, want float64 }{
		{0.1, panelZoomLeast}, {0.8, 0.8}, {0.95, 1}, {1.05, 1}, {1.2, 1.2}, {9, panelZoomMost}, {math.NaN(), 1},
	} {
		if got := panelZoomed(c.zoom); got != c.want {
			t.Errorf("panelZoomed(%v) = %v, want %v", c.zoom, got, c.want)
		}
	}
}
