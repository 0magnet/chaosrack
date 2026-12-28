package keysynth

import (
	"math"
	"testing"
)

func tuned(scale, root string) Tuning { return Tuning{Amount: 1, Scale: scale, Root: root} }

// The ratios over the root, as the sources in tuning.go give them.
func TestTuningRatios(t *testing.T) {
	fifth := math.Pow(5, 0.25)
	for _, c := range []struct {
		scale string
		step  int
		want  float64
	}{
		{TuningJust5, 3, 6. / 5}, {TuningJust5, 4, 5. / 4}, {TuningJust5, 7, 3. / 2}, {TuningJust5, 10, 9. / 5}, {TuningJust5, 16, 5. / 2},
		{TuningPythagorean, 4, 81. / 64}, {TuningPythagorean, 8, 128. / 81}, {TuningPythagorean, 7, 3. / 2},
		{TuningJust7, 6, 7. / 5}, {TuningJust7, 10, 7. / 4}, {TuningJust7, 4, 5. / 4},
		{TuningMeantone, 4, 5. / 4}, {TuningMeantone, 8, 8. / 5}, {TuningMeantone, 7, fifth}, {TuningMeantone, 2, fifth * fifth / 2},
		{TuningHarmonics, 1, 17. / 16}, {TuningHarmonics, 6, 11. / 8}, {TuningHarmonics, 8, 13. / 8}, {TuningHarmonics, 23, 15. / 4},
		{TuningSuperJust, 5, 4. / 3}, {TuningSuperJust, 6, 11. / 8}, {TuningSuperJust, 9, 5. / 3},
		{TuningWellTuned, 1, 567. / 512}, {TuningWellTuned, 5, 1323. / 1024}, {TuningWellTuned, 10, 441. / 256},
	} {
		n := tuned(c.scale, TuningChord)
		if got := n.Hz(48+c.step, 48) / n.Hz(48, 48); math.Abs(got/c.want-1) > 1e-12 {
			t.Errorf("%s: %d semitones up is %.9f times the root, want %.9f", c.scale, c.step, got, c.want)
		}
	}
}

// Every scale is in order and near equal temperament, which a ratio typed wrong
// would not be. In the Well-Tuned Piano two keys sound lower than the ones
// before them, by 27 cents.
func TestTuningScalesAreScales(t *testing.T) {
	for _, s := range TuningScales {
		near, back := 32.0, 1.0
		switch s {
		case TuningHarmonics, TuningSuperJust:
			near = 60
		case TuningWellTuned:
			near, back = 78, 64./63
		}
		last := 0.0
		for i, r := range tuningRatios[s] {
			if r*back*(1+1e-9) <= last || r >= 2 {
				t.Errorf("%s: note %d is %g after %g", s, i, r, last)
			}
			last = r
			if c := tuned(s, TuningChord).Cents(60+i, 60); math.Abs(c) > near {
				t.Errorf("%s: note %d is %.1f cents off", s, i, c)
			}
		}
	}
}

// Werckmeister III in the cents of werck3.scl, which has them to a hundredth.
func TestTuningWerckmeisterIsItsFile(t *testing.T) {
	n := tuned(TuningWerckmeister, TuningChord)
	for step, want := range map[int]float64{2: 192.18, 4: 390.225, 7: 696.09, 9: 888.27, 11: 1092.18} {
		if got := n.Cents(60+step, 60) + float64(100*step); math.Abs(got-want) > 0.006 {
			t.Errorf("note %d is at %.3f cents, want %.3f", step, got, want)
		}
	}
}

func TestTuningZeroIsEqualTemperament(t *testing.T) {
	for _, s := range TuningScales {
		for _, r := range TuningRoots {
			for m := RangeLow; m <= RangeHigh; m++ {
				if n := (Tuning{Scale: s, Root: r}); n.Hz(m, 45) != Hz(m) {
					t.Fatalf("%s from %s: note %d is moved at 0", s, r, m)
				}
			}
		}
	}
}

// A set key keeps its own pitch whatever the chord, and halfway up the knob
// is half the cents.
func TestTuningFromAKey(t *testing.T) {
	n := tuned(TuningJust5, "a")
	if got := n.Hz(69, 60); math.Abs(got-440) > 1e-9 {
		t.Errorf("A in A is %g", got)
	}
	if got := n.Hz(76, 60); math.Abs(got-660) > 1e-9 {
		t.Errorf("E in A is %g", got)
	}
	half := n
	half.Amount = 0.5
	if a, b := half.Cents(73, 0), n.Cents(73, 0); math.Abs(2*a-b) > 1e-12 {
		t.Errorf("halfway is %g of %g cents", a, b)
	}
}

// A chord spread from a new root glides there in a straight line without a
// jump, and a note at its start has no glide.
func TestTuningCourseGlides(t *testing.T) {
	n := tuned(TuningJust5, TuningChord)
	c := TuningCourseOf(64, 1)
	if g := c.ChordSet(n, 60, 1, 0); len(g) != 1 || g[0].Over != 0 || g[0].To != n.Cents(64, 60) {
		t.Fatalf("the start: %+v", g)
	}
	c.ChordSet(n, 57, 2, 1.5)
	c.ChordSet(n, 60, 2+TuningGlideSeconds/2, 2) // before the first is done
	if got, want := c.Cents(9), n.Cents(64, 60); math.Abs(got-want) > 1e-12 {
		t.Errorf("ends at %g cents, want %g", got, want)
	}
	last := c.Cents(1)
	for x := 1.0; x < 3; x += 1e-4 {
		v := c.Cents(x)
		if math.Abs(v-last) > 0.05 {
			t.Fatalf("a jump of %g cents at %g", v-last, x)
		}
		last = v
	}
}

// A change set for later stays when the knob is turned before it.
func TestTuningCourseKeepsWhatIsToCome(t *testing.T) {
	c := TuningCourseOf(64, 0)
	if g := c.ChordSet(Tuning{}, 60, 0, 0); g != nil {
		t.Fatalf("a glide at 0: %+v", g)
	}
	if g := c.ChordSet(Tuning{}, 57, 5, 0); g != nil {
		t.Fatalf("a glide at 0: %+v", g)
	}
	n := tuned(TuningJust5, TuningChord)
	if g := c.Retune(n, 1, 1); len(g) != 2 {
		t.Fatalf("%d glides, want now's and the one to come", len(g))
	}
	if got, want := c.Cents(4), n.Cents(64, 60); math.Abs(got-want) > 1e-12 {
		t.Errorf("before the change %g, want %g", got, want)
	}
	if got, want := c.Cents(6), n.Cents(64, 57); math.Abs(got-want) > 1e-12 {
		t.Errorf("after it %g, want %g", got, want)
	}
	if g := c.Retune(Tuning{}, 7, 7); len(g) != 1 || g[0].To != 0 {
		t.Errorf("back to 0: %+v", g)
	}
}
