package scenekit

import (
	"math"
	"testing"
)

func TestMotionClosesItsLoop(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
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

func TestKeysEasesBetweenKeyframes(t *testing.T) {
	ks := []Key{{At: 4, V: 10}, {At: 0, V: 0}}
	for _, c := range []struct{ t, want float64 }{{-1, 0}, {0, 0}, {2, 5}, {4, 10}, {9, 10}} {
		if got := Keys(c.t, ks...); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Keys(%v) = %v, want %v", c.t, got, c.want)
		}
	}
}

func TestLevelAveragesBands(t *testing.T) {
	in := In{Audio: map[string][]float32{"mono": {1, 0.5, 0, 0, 0, 0, 0, 0}}}
	if got := in.Level("mono", 0, 1); got != 0.75 {
		t.Errorf("Level = %v, want 0.75", got)
	}
	if got := in.Level("L", 0, 1); got != 0 {
		t.Errorf("Level of a channel not heard = %v, want 0", got)
	}
}

func TestUseRegistersTheScene(t *testing.T) {
	Use(Scene{Frame: func(In) Out { return Out{Layers: []Layer{{Model: "lorenz"}}} }})
	if out := Registered().Frame(In{}); len(out.Layers) != 1 || out.Layers[0].Model != "lorenz" {
		t.Errorf("Registered().Frame gave %+v", out)
	}
}
