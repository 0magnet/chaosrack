package attractor

import (
	"math"
	"strings"
	"testing"
)

// With its angles at 0 the model inside is square to what shows it, whatever pose it
// opens in, as the model on the screen is.
func TestTheModelInsideAtZeroIsSquare(t *testing.T) {
	for _, model := range []string{"globe", "torus", "lorenz", "spectrogram"} {
		if got := (InsideView{Size: 100}).Turn(model, turnIdentity); got != turnIdentity {
			t.Errorf("%s at 0 is turned by %v", model, got)
		}
	}
	if got := InsideOpening("globe", nil); got != [3]float64{-10, 10, 30} {
		t.Errorf("the globe opens at %v", got)
	}
}

// A link from when the angles were from the opening pose shows what it did.
func TestAnOldLinkTurnsTheModelInsideAsItDid(t *testing.T) {
	pose, _ := OpeningPose("globe", false)
	for _, c := range []struct {
		link  string
		angle [3]float64
		flat  bool
	}{
		{"#videocube&ivm=globe&p.faces=2", [3]float64{}, false},
		{"#videocube&ivm=globe&ivx=20&ivz=-75&p.faces=2", [3]float64{20, 0, -75}, false},
		{"#videocube&ivm=globe&ip.dim=2", [3]float64{}, true},
	} {
		now := LinkMigrate(c.link)
		if again := LinkMigrate(now); again != now {
			t.Errorf("%s is %s and then %s", c.link, now, again)
		}
		var at [3]float64
		for p := range strings.SplitSeq(now, "&") {
			for i, key := range insideAngleKeys {
				if v, ok := strings.CutPrefix(p, key+"="); ok {
					at[i], _ = linkFloat(v)
				}
			}
		}
		want := TurnOf(radiansOf(c.angle))
		if !c.flat {
			want = want.After(TurnOf(pose))
		}
		got := InsideView{Angles: at, Size: 100}.Turn("globe", turnIdentity)
		for i := range 3 {
			for j := range 3 {
				if math.Abs(got[i][j]-want[i][j]) > 1e-4 {
					t.Fatalf("%s: %s turns the globe by %v, want %v", c.link, now, got, want)
				}
			}
		}
	}
	if got := LinkMigrate("#videocube&ivm=globe&ivy=40&ivo=1"); !strings.Contains(got, "&ivx=0&ivy=40&ivz=0&ivo=1") {
		t.Errorf("a link of now is %s", got)
	}
}

// A model turned by hand stays so when a knob makes it flat, and one that is not stands
// as a flat one does.
func TestTheOpeningOfAModelInsideFollowsItsFlatness(t *testing.T) {
	var o InsideOpened
	at, set := o.Choose("globe", nil)
	if !set || at == [3]float64{} {
		t.Fatalf("chosen it opens at %v", at)
	}
	if _, set := o.Choose("globe", nil); set {
		t.Error("the same model is opened again")
	}
	flat := func(id string) float64 { return map[string]float64{"globe-dim": 2}[id] }
	if to, set := o.Follow("globe", flat, at); !set || to != [3]float64{} {
		t.Errorf("flat it stands at %v", to)
	}
	if _, set := o.Follow("globe", nil, [3]float64{5, 0, 0}); set {
		t.Error("a turned one is turned back")
	}
}
