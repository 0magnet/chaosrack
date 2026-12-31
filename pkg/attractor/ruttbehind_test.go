package attractor

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/soundraster"
)

// seen is where p shows in a scene wide times as wide as high, from -1 to 1 each way, and
// how far off it is.
func (v RuttBehindView) seen(p [3]float64, wide float64) (x, y, off float64) {
	for i := range p {
		p[i] -= v.Mid[i]
	}
	q := TurnOf(v.Pose).Of(p)
	off = v.Dist - q[2]
	return q[0] / (off * ViewTan * wide), q[1] / (off * ViewTan), off
}

// The dark of a picture behind fills the scene, whatever the shapes of the two are, and
// no point of it is behind the eye.
func TestTheRuttEtraBehindFillsTheScene(t *testing.T) {
	for _, aspect := range []float64{4. / 3, 16. / 9, 1} {
		for _, wide := range []float64{16. / 9, 4. / 3, 1, 0.6, 2.4} {
			for _, listens := range []bool{false, true} {
				for _, disp := range []float64{0, 0.6, 2} {
					v, size := RuttBehindViewOf(aspect, wide, disp, listens), 1.
					if listens {
						size = soundraster.Size
					}
					at := func(x, y, lift float64) (float64, float64, float64) {
						return v.seen([3]float64{x * aspect * size, y * size, (lift - 0.5) * disp * size}, wide)
					}
					if disp < 1 && aspect > wide/2 { // farther off than that to have room for the lines
						if _, y, _ := at(0, 1, 0); y < 0.9999 {
							t.Errorf("%v in %v: the top is at %v", aspect, wide, y)
						}
						if _, y, _ := at(0, -1, 0); y > -0.9999 {
							t.Errorf("%v in %v: the bottom is at %v", aspect, wide, y)
						}
						for y := -1.; y <= 1; y += 0.01 {
							if x, up, _ := at(1, y, 0); math.Abs(up) <= 1 && x < 0.9999 {
								t.Errorf("%v in %v: the side at %v is at %v", aspect, wide, y, x)
							}
						}
					}
					for y := -1.; y <= 1; y += 0.1 {
						if _, dark, off := at(0, y, 0); math.Abs(dark) <= 1 && off > 0 {
							if _, _, off := at(0, y, 1); off < v.Dist/RuttBehindEye*0.999 {
								t.Errorf("%v in %v lifted %v: %v is %v off, of %v", aspect, wide, disp, y, off, v.Dist)
							}
						}
					}
				}
			}
		}
	}
}

func TestTheRuttEtraBehindHasColorsOfItsOwn(t *testing.T) {
	at := map[string]float64{}
	knob := func(id string) float64 { return at[id] }
	p := DefaultBackPalette
	if lines, within := RuttBehindColors(p, "", knob); lines.Source != 1 || lines.Colors != 8 || within != nil {
		t.Errorf("with SRC off they have %+v and %v", lines, within)
	}
	if lines, within := RuttBehindColors(p, "globe", knob); lines.Source != gradientSourceCamera || within != nil {
		t.Errorf("with a model inside they have %+v and %v", lines, within)
	}
	p.Source, p.Colors = 2, 5
	if lines, _ := RuttBehindColors(p, "", knob); lines != p {
		t.Errorf("a palette of %+v is %+v", p, lines)
	}
	if lines, within := RuttBehindColors(p, "globe", knob); lines.Source != gradientSourceCamera || within == nil || *within != p {
		t.Errorf("the model inside has %v, and the lines %+v", within, lines)
	}
	at[RuttColor] = 1
	if lines, within := RuttBehindColors(p, "globe", knob); lines != p || within != nil {
		t.Errorf("with COLOR on lines they have %+v and %v", lines, within)
	}
}

func TestTheRuttEtraIsNotBehindItself(t *testing.T) {
	if RuttBehindShown("ruttetra", "ruttetra") || RuttBehindShown("camera", "lorenz") || !RuttBehindShown("ruttetra", "lorenz") {
		t.Error("it is behind the wrong models")
	}
	if BackLayerModel("ruttetra", "shader") != "ruttetra" || BackLayerModel("camera", "shader") != "shader" {
		t.Error("BACK points the bank at another model")
	}
	if got := BackLinkParams("ruttetra", ""); !slices.Contains(got, RuttSource) || slices.Contains(got, "shader-pick") {
		t.Errorf("a link carries %v", got)
	}
	if got := BackLinkParams("spectrogram", "camera"); got != nil {
		t.Errorf("a link carries %v", got)
	}
	names := settingNames["bg-visual"]
	if at := slices.Index(names, "video"); names[at+1] != "ruttetra" {
		t.Errorf("BEHIND's names are %v", names)
	}
}
