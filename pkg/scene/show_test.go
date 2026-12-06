package scene

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

func TestShownLayerIsTheLeastFadedTopmost(t *testing.T) {
	for _, c := range []struct {
		fades []float64
		want  int
	}{
		{nil, -1},
		{[]float64{1, 1}, -1},
		{[]float64{0, 1}, 0},
		{[]float64{0, 0}, 1},
		{[]float64{0.2, 0.6, 1}, 0},
		{[]float64{-1, 0.5}, 0},
		{[]float64{2, 0.9}, 1},
	} {
		var layers []scenekit.Layer
		for _, f := range c.fades {
			layers = append(layers, scenekit.Layer{Fade: f})
		}
		if got := ShownLayer(layers); got != c.want {
			t.Errorf("fades %v show layer %d, want %d", c.fades, got, c.want)
		}
	}
}
