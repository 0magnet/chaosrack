package rhythm

import (
	"math"
	"testing"
)

func TestDuckFollowsTheHits(t *testing.T) {
	const sr = 48000
	d := Duck{Amount: 1, Release: 0.3, From: "bass"}
	var f DuckFollower
	f.Hit(sr / 2)
	f.Hit(100)
	e, most, at := 0.0, 0.0, 0
	for i := range sr {
		was := e
		if e = f.Next(sr, d.Tau()); math.Abs(e-was) > 1/(DuckAttack*sr)+1e-9 {
			t.Fatalf("a step of %v at %d", e-was, i)
		}
		if i < sr/2 && e > most {
			most, at = e, i
		}
	}
	if most < 0.999 || at != 100+int(DuckAttack*sr)-1 {
		t.Errorf("the first hit reaches %v at %d", most, at)
	}
	if DuckGain(0, 0.7) != 1 || DuckGain(1, 1) != 0 || DuckGain(-1, 1) != 1 || DuckGain(-1, 0) != 0 {
		t.Error("the gain is not what the amount says")
	}
	if !d.Hears(Bass) || d.Hears(Hat) || d.Hears(-1) || !(Duck{From: "all"}).Hears(-1) {
		t.Error("the wrong drums work it")
	}
}
