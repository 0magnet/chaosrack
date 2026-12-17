package attractor

import (
	"math"
	"strconv"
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

// The bands are on the level's scale: a sine's band reads its RMS, the
// others next to nothing, and the bands' powers add up to the level's.
func TestSoundMeasuresBandsAreLevels(t *testing.T) {
	const sr, n, amp = 24000, 1024, 0.5
	l, r := make([]float32, n), make([]float32, n)
	for i := range l {
		l[i] = float32(amp * math.Sin(2*math.Pi*1000*float64(i)/sr))
		r[i] = l[i]
	}
	out := map[string]float64{}
	SoundMeasuresAdd(out, l, r, sr)
	rms := amp / math.Sqrt2
	if m := out["sound/mid"]; math.Abs(m-rms) > 0.03 {
		t.Errorf("a 1 kHz sine of %v has mid %v, want its RMS %.3f", amp, m, rms)
	}
	if b := out["sound/bass"]; b > 0.02 {
		t.Errorf("a 1 kHz sine has bass %v, want about 0", b)
	}
	sum := 0.0
	for i := range 8 {
		v := out["sound/band"+strconv.Itoa(i)]
		if v < 0 || v > 1 {
			t.Errorf("band%d = %v, outside 0 to 1", i, v)
		}
		sum += v * v
	}
	if math.Abs(math.Sqrt(sum)-out["sound/level"]) > 0.03 {
		t.Errorf("the bands add up to %v, the level is %v", math.Sqrt(sum), out["sound/level"])
	}
}
