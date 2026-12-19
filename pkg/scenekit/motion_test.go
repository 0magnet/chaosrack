package scenekit

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestMotionClosesItsLoop(t *testing.T) {
	for name, f := range map[string]func(float64) float64{
		"Swing": Swing,
		"Tri":   Tri,
		"Sine":  func(p float64) float64 { return Sine(p, 3) },
		"Turn": func(p float64) float64 {
			return math.Mod(Turn(p, [3]float64{0.5, 0, 0}, [3]int{2, 0, 0})[0], 2*math.Pi)
		},
	} {
		if !near(f(0), f(1)) {
			t.Errorf("%s: %v at phase 0, %v at phase 1", name, f(0), f(1))
		}
	}
	if !near(Swing(0.5), 1) || !near(Tri(0.5), 1) {
		t.Errorf("Swing and Tri peak halfway: %v %v", Swing(0.5), Tri(0.5))
	}
}

func TestKeysFollowTheirCurves(t *testing.T) {
	for _, c := range []struct {
		curve Curve
		at    float64
		want  float64
	}{
		{CurveSmooth, 1, 2.5}, {CurveSmooth, 0.5, 0.78125}, // smoothstep(0.25) = 0.15625
		{CurveLinear, 0.5, 1.25},
		{CurveStep, 1.9, 0},
		{CurveRamp, 1, 1.25},
		{CurveEaseOut, 1, 3.75}, // 1-(1-0.5)^2 = 0.75
	} {
		ks := []Key{{At: 2, V: 5}, {At: 0, V: 0, Curve: c.curve}}
		if got := Keys(c.at, ks...); !near(got, c.want) {
			t.Errorf("curve %d at %v = %v, want %v", c.curve, c.at, got, c.want)
		}
	}
	if Keys(-1, Key{At: 0, V: 3}, Key{At: 1, V: 4}) != 3 || Keys(9, Key{At: 0, V: 3}, Key{At: 1, V: 4}) != 4 {
		t.Error("Keys does not hold the first and last values outside them")
	}
}

// TestEnvelopeIsTheSameAtAnyFrameRate follows a step for a second at 20
// and at 60 frames a second.
func TestEnvelopeIsTheSameAtAnyFrameRate(t *testing.T) {
	var got []float64
	for _, fps := range []int{20, 60} {
		e := Envelope{Rise: 0.1, Fall: 0.5}
		var v float64
		for range fps / 4 {
			v = e.Next(1, 1/float64(fps))
		}
		got = append(got, v)
	}
	if math.Abs(got[0]-got[1]) > 1e-9 || math.Abs(got[0]-(1-math.Exp(-2.5))) > 1e-9 {
		t.Errorf("a quarter second at 20 and 60 fps: %v, want both %v", got, 1-math.Exp(-2.5))
	}
}

func TestSoundBandsGroup(t *testing.T) {
	s := Sound{Bands: []float64{1, 0.5, 0, 0, 0.3, 0.9, 0.9, 0.9}}
	if !near(s.Bass(), 0.75) || !near(s.Mid(), 0.1) || !near(s.High(), 0.9) {
		t.Errorf("Bass %v Mid %v High %v", s.Bass(), s.Mid(), s.High())
	}
	if s.Band(nil, 0, 1) != 0 {
		t.Error("a band of nothing is not 0")
	}
}

func TestBeatHelpers(t *testing.T) {
	b := Beat{Count: 6}
	if !near(b.Sine(4), -1) || !near(b.Of(4), 0.5) || b.Sine(0) != 0 {
		t.Errorf("Sine(4) %v Of(4) %v", b.Sine(4), b.Of(4))
	}
}

func TestUseRegistersTheScene(t *testing.T) {
	Use(Scene{Frame: func(In) Out { return Out{Layers: []Layer{{Model: "lorenz"}}} }})
	if out := Registered().Frame(In{}); len(out.Layers) != 1 || out.Layers[0].Model != "lorenz" {
		t.Errorf("Registered().Frame gave %+v", out)
	}
	in := In{Controls: map[string]float64{"speed": 2}}
	if in.Control("speed", 1) != 2 || in.Control("size", 1) != 1 {
		t.Error("Control does not give the value, or the default without one")
	}
}

func TestExpKeysMoveByAConstantRatio(t *testing.T) {
	ks := []Key{{At: 0, V: 100, Curve: CurveExp}, {At: 2, V: 400}}
	for at, want := range map[float64]float64{0.5: 141.4213562, 1: 200, 1.5: 282.8427125} {
		if got := Keys(at, ks...); math.Abs(got-want) > 1e-6 {
			t.Errorf("exp at %v = %v, want %v", at, got, want)
		}
	}
	if got := Keys(1, Key{At: 0, V: -1, Curve: CurveExp}, Key{At: 2, V: 3}); !near(got, 1) {
		t.Errorf("exp across zero = %v, want the linear 1", got)
	}
}
