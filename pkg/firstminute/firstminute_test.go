package firstminute

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

func TestOpensForAStrangerAndNobodyElse(t *testing.T) {
	stranger := Visit{Storage: true}
	with := func(change func(*Visit)) Visit {
		v := stranger
		change(&v)
		return v
	}
	for name, c := range map[string]struct {
		visit Visit
		want  bool
	}{
		"never here":                    {stranger, true},
		"a bare hash":                   {with(func(v *Visit) { v.Hash = "#" }), true},
		"here, and still at it":         {with(func(v *Visit) { v.Settings, v.Kept = true, KeptOpen }), true},
		"here, suggestions put away":    {with(func(v *Visit) { v.Settings, v.Kept = true, KeptDismissed }), true},
		"here, with the knobs":          {with(func(v *Visit) { v.Settings, v.Kept = true, KeptDone }), false},
		"here before there was one":     {with(func(v *Visit) { v.Settings = true }), false},
		"a link":                        {with(func(v *Visit) { v.Hash = "#lorenz&z=3" }), false},
		"a link while still at it":      {with(func(v *Visit) { v.Hash, v.Kept = "#lorenz", KeptOpen }), false},
		"a scene":                       {with(func(v *Visit) { v.Search = "?scene=/scene.wasm" }), false},
		"a kiosk":                       {with(func(v *Visit) { v.Search = "?panel=none" }), false},
		"the panel asked for":           {with(func(v *Visit) { v.Search = "?panel=shown" }), false},
		"the harnesses":                 {with(func(v *Visit) { v.Search = "?arenacheck" }), false},
		"inside a page or OBS":          {with(func(v *Visit) { v.Framed = true }), false},
		"a server with this machine's":  {with(func(v *Visit) { v.Feed = true }), false},
		"a browser that keeps nothing":  {Visit{}, false},
		"asked for by name":             {with(func(v *Visit) { v.Settings, v.Kept, v.Search = true, KeptDone, "?first=1" }), true},
		"asked for by name with a link": {with(func(v *Visit) { v.Hash, v.Search = "#globe", "?first=1" }), false},
	} {
		if got := Opens(c.visit); got != c.want {
			t.Errorf("%s: Opens = %v, want %v", name, got, c.want)
		}
	}
}

// Every pair of notes sounding together is a ratio of small whole numbers, up
// to the minor sixth and seventh over an octave or two, which is what closes
// the figure. The wolf fifth is 27:40.
func TestTuneChordsArePure(t *testing.T) {
	tuning := keysynth.Tuning{Amount: 1, Scale: keysynth.TuningJust5, Root: "d"}
	notes := Tune.Notes
	for i, a := range notes {
		for _, b := range notes[i+1:] {
			if a.Start+a.Dur <= b.Start+3*tuneRoll || b.Start+b.Dur <= a.Start+3*tuneRoll {
				continue // they only brush past each other
			}
			r := tuning.Hz(a.Key, 0) / tuning.Hz(b.Key, 0)
			if r < 1 {
				r = 1 / r
			}
			best := math.Inf(1)
			var p, q int
			for n := 1; n <= 16; n++ {
				m := math.Round(r * float64(n))
				if e := math.Abs(1200 * math.Log2(r*float64(n)/m)); e < 0.5 && best > 0.5 {
					best, p, q = e, int(m), n
				}
			}
			if q == 0 {
				t.Errorf("keys %d and %d at %.1f s stand at %.4f, no small ratio", a.Key, b.Key, max(a.Start, b.Start), r)
				continue
			}
			t.Logf("%d over %d is %d:%d", a.Key, b.Key, p, q)
		}
	}
}

// The voices are dealt one to each axis by pitch, so there are never more
// than four and each has a pitch of its own.
func TestTuneHasFourVoicesAtMost(t *testing.T) {
	for at := 0.05; at < Tune.Seconds; at += 0.1 {
		down := map[int]bool{}
		n := 0
		for _, a := range Tune.Notes {
			if a.Start <= at && at < a.Start+a.Dur {
				n++
				down[a.Key] = true
			}
		}
		if n > 4 || len(down) != n {
			t.Fatalf("at %.1f s %d notes sound on %d keys", at, n, len(down))
		}
		if n == 0 && at < Tune.Seconds-tuneRest-0.2 {
			t.Fatalf("nothing sounds at %.1f s", at)
		}
	}
	if Tune.Seconds < 60 || Tune.Seconds > 90 {
		t.Errorf("a round is %.1f s", Tune.Seconds)
	}
}

func TestSuggestionsAreThreeAndDifferent(t *testing.T) {
	if len(Suggestions) != 3 {
		t.Fatalf("%d suggestions", len(Suggestions))
	}
	seen := map[string]bool{}
	for _, s := range Suggestions {
		if s.Title == "" || s.Line == "" || s.Caption == "" || seen[s.Key] || seen[s.Title] {
			t.Errorf("%q: wants a title, a line, a caption and a key of its own", s.Key)
		}
		seen[s.Key], seen[s.Title] = true, true
		if s.Held == 0 && len(s.Notes) == 0 && !s.ModelHeard {
			t.Errorf("%q makes no sound", s.Key)
		}
	}
}
