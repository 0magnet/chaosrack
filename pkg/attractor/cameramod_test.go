package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

func TestCameraModValueReadsEachMeasure(t *testing.T) {
	m := videoin.Measures{Brightness: 0.25, Motion: 0.5, X: 0.75, Y: 0.125}
	for _, c := range []struct {
		name string
		want float32
	}{
		{modSrcCamBrightness, 0.25},
		{modSrcCamMotion, 0.5},
		{modSrcCamX, 0.75},
		{modSrcCamY, 0.875}, // up, where the picture's rows run down
		{"mx", 0},
	} {
		if got := CameraModValue(c.name, m); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	for _, c := range modChannels {
		if (c.group == "video") != isCameraModSource(c.name) {
			t.Errorf("%s in group %s", c.name, c.group)
		}
	}
}
