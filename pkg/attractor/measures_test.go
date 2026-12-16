package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The camera's measures are read by the Mod matrix's names. They were read
// as cam-x and the rest, which no source is called, and so were always 0.
func TestCameraMeasuresFollowTheCamera(t *testing.T) {
	out := map[string]float64{}
	CameraMeasuresAdd(out, videoin.Measures{Brightness: 0.75, Motion: 0.5, X: 0.25, Y: 0.25})
	want := map[string]float64{"camera/brightness": 0.75, "camera/motion": 0.5, "camera/x": 0.25, "camera/y": 0.75}
	for k, v := range want {
		if out[k] != v {
			t.Errorf("%s = %v, want %v", k, out[k], v)
		}
	}
}

func TestSoundMeasuresHearATone(t *testing.T) {
	l, r := make([]float32, 1024), make([]float32, 1024)
	for i := range l {
		l[i] = float32(0.5 * math.Sin(2*math.Pi*100*float64(i)/24000))
		r[i] = l[i]
	}
	out := map[string]float64{}
	SoundMeasuresAdd(out, l, r, 24000)
	if lv := out["sound/level"]; lv < 0.3 || lv > 0.4 {
		t.Errorf("a sine of 0.5 has level %v, want its RMS, 0.35", lv)
	}
	if out["sound/bass"] <= out["sound/treble"] {
		t.Errorf("a 100 Hz tone has bass %v and treble %v", out["sound/bass"], out["sound/treble"])
	}
	if _, ok := out["sound/band0"]; !ok {
		t.Error("no sound/band0")
	}
}
