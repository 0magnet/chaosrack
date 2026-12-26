package dynamics

import (
	"math"
	"testing"
)

// tryoutAt is TryoutOf mode with constant id at v.
func tryoutAt(t *testing.T, mode, id string, v float32) Tryout {
	t.Helper()
	for _, p := range Constants(mode) {
		if p.ID == id {
			was := *p.Value
			*p.Value = v
			defer func() { *p.Value = was }()
			return TryoutOf(mode)
		}
	}
	t.Fatalf("%s has no constant %s", mode, id)
	return Tryout{}
}

// Every flow and map with equations of its own is, at its defaults, a figure that
// is worth showing.
func TestTryoutTakesEveryModelAtItsDefaults(t *testing.T) {
	for _, mode := range append(Keys(), MapKeys()...) {
		got := TryoutOf(mode)
		if !got.Kept || !got.Moving || got.Filled < 40 || !(got.Reach > 0) || math.IsInf(got.Reach, 0) {
			t.Errorf("%s at its defaults is %+v", mode, got)
		}
	}
}

func TestTryoutTellsRestAndEscape(t *testing.T) {
	// Below ρ = 24.74 the Lorenz flow comes to rest on a point, below 1 at once.
	for _, r := range []float32{1, 5, 12, 18} {
		if got := tryoutAt(t, "lorenz", "lorenz-r", r); !got.Kept || got.Moving {
			t.Errorf("Lorenz at ρ %g is %+v, wanted at rest", r, got)
		}
	}
	if got := tryoutAt(t, "lorenz", "lorenz-r", 28); !got.Moving || got.Filled < 200 {
		t.Errorf("Lorenz at ρ 28 is %+v, wanted its butterfly", got)
	}
	// The Hénon map leaves for infinity past a = 1.43, and at 0.1 is on a point.
	if got := tryoutAt(t, "henon", "henon-a", 1.45); got.Kept {
		t.Errorf("Hénon at a 1.45 is %+v, wanted gone", got)
	}
	if got := tryoutAt(t, "henon", "henon-a", 0.1); got.Moving && got.Filled > 40 {
		t.Errorf("Hénon at a 0.1 is %+v, wanted a point", got)
	}
}

func TestTryoutPoints(t *testing.T) {
	if got := TryoutPoints(nil); got.Kept || got.Moving {
		t.Errorf("no points are %+v", got)
	}
	if got := TryoutPoints([][3]float64{{1, 1, 1}, {1, 1, 1}}); got.Moving {
		t.Errorf("one place twice is %+v", got)
	}
	if got := TryoutPoints([][3]float64{{0, 0, 0}, {math.NaN(), 0, 0}}); got.Kept {
		t.Errorf("a figure with no place for a point is %+v", got)
	}
	got := TryoutPoints([][3]float64{{0, 0, 0}, {2, 0, 0}, {0, 2, 0}})
	if !got.Kept || !got.Moving || got.Filled != 3 || got.Mid != [3]float64{1, 1, 0} || math.Abs(got.Reach-math.Sqrt2) > 1e-9 {
		t.Errorf("a triangle is %+v", got)
	}
}
