package attractor

import (
	"errors"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

func outlineSceneOf(model, frozen string, playing bool) OutlineScene {
	return OutlineScene{Model: model, Knob: knobsOf(model, nil), Frozen: frozen, Playing: playing}
}

// The source follows the model and its knobs, not faster than they can be
// heard, plays what is frozen instead while something is, and holds on to the
// last outline when a model with none comes.
func TestTheOutlineFollowsTheModel(t *testing.T) {
	var o OutlineSource
	s := outlineSceneOf("polyhedron", "", true)
	if changed, _ := o.Look(s, 0); !changed || o.Cycle == nil {
		t.Fatal("no outline at first", o.Err)
	}
	if changed, _ := o.Look(s, 1000); changed {
		t.Error("changed with nothing turned")
	}
	first := o.Cycle.Encode()
	s.Knob = knobsOf("polyhedron", map[string]float64{"polyhedron-p": 4})
	if changed, _ := o.Look(s, 1000); !changed || o.Cycle.Encode() == first {
		t.Error("a knob turned changes nothing")
	}
	s.Knob = knobsOf("polyhedron", map[string]float64{"polyhedron-p": 5})
	if changed, _ := o.Look(s, 1010); changed {
		t.Error("changed again 10 ms on")
	}
	if changed, _ := o.Look(s, 1100); !changed {
		t.Error("not changed 100 ms on")
	}
	last := o.Cycle.Encode()
	changed, hold := o.Look(outlineSceneOf("lorenz", "", true), 2000)
	if !changed || hold != last {
		t.Errorf("a model with none holds %q, want %q", hold, last)
	}
	if changed, hold = o.Look(outlineSceneOf("lorenz", last, true), 2100); !changed || hold != "" || o.Cycle == nil {
		t.Error("the held one is not played", o.Err)
	}
	if changed, hold = o.Look(outlineSceneOf("lorenz", "", true), 2200); !changed || hold != "" || o.Err == nil {
		t.Errorf("let go it holds %q, and says %v", hold, o.Err)
	}
	o.Look(outlineSceneOf("lorenz", "nonsense", true), 2300)
	if o.Cycle != nil || o.Err == nil {
		t.Error("nonsense is an outline")
	}
}

func TestAPressOfFreeze(t *testing.T) {
	var o OutlineSource
	c, err := ModelOutline("lissajou", knobsOf("lissajou", nil), "")
	if err != nil {
		t.Fatal(err)
	}
	chord := func() (*outline.Cycle, error) { return c, nil }
	silence := func() (*outline.Cycle, error) { return nil, outline.ErrHeardSilent }
	code := c.Encode()
	for _, k := range []struct {
		name     string
		s        OutlineScene
		sounding func() (*outline.Cycle, error)
		silent   bool
		want     string // what syn-outl becomes
		then     string // and the other control
		err      error
	}{
		{"a model's own", outlineSceneOf("lissajou", "", false), silence, false, code, OutlineShapeID, nil},
		{"let go", outlineSceneOf("lissajou", code, true), silence, false, "", "", nil},
		{"a chord", outlineSceneOf("quad", "", false), chord, true, code, "syn-preset", nil},
		{"no chord", outlineSceneOf("quad", "", false), silence, false, "", "", outline.ErrHeardSilent},
		{"another chord", outlineSceneOf("quad", "1.x", true), chord, false, code, OutlineShapeID, nil},
		{"let go in silence", outlineSceneOf("quad", code, true), silence, false, "", "", nil},
		{"none to have", outlineSceneOf("lorenz", "", false), silence, false, "", "", errOutlineFree},
	} {
		p := o.Press(OutlineFreezeID, k.s, k.sounding, k.silent)
		if !errors.Is(p.Err, k.err) || k.err != nil && len(p.Set) > 0 {
			t.Errorf("%s: %v, %v", k.name, p.Set, p.Err)
		}
		if k.err != nil {
			continue
		}
		if p.Set[0] != [2]string{OutlineFrozenID, k.want} {
			t.Errorf("%s: %v", k.name, p.Set)
		}
		if k.then != "" && (len(p.Set) != 2 || p.Set[1] != [2]string{k.then, keysynth.ShapeOutline}) {
			t.Errorf("%s: %v", k.name, p.Set)
		}
	}
}

// MORPH goes to the second frozen outline, or with only the first frozen and
// MORPH in use to the model's, which is held on to as the first is.
func TestTheOutlineMorphGoesTo(t *testing.T) {
	var o OutlineSource
	cube, err := ModelOutline("polyhedron", knobsOf("polyhedron", nil), "")
	if err != nil {
		t.Fatal(err)
	}
	kept := cube.Encode()
	s := outlineSceneOf("lissajou", kept, true)
	o.Look(s, 0)
	if from, to := o.Ends(); from == nil || to != nil {
		t.Error("MORPH at rest has something to go to")
	}
	s.Morphing = true
	if changed, _ := o.Look(s, 1000); !changed {
		t.Error("MORPH turned changes nothing")
	}
	if _, to := o.Ends(); to == nil {
		t.Fatal("nothing to go to with a model that has a curve")
	}
	last := o.to.Cycle.Encode()
	gone := outlineSceneOf("lorenz", kept, true)
	gone.Morphing = true
	_, hold := o.Look(gone, 2000)
	if hold != outline.CodeJoin(kept, last) {
		t.Errorf("a model with none holds %q", hold)
	}
	if changed, hold := o.Look(outlineSceneOf("lorenz", hold, true), 2100); !changed || hold != "" {
		t.Error("the change that went with the hold is lost", hold)
	}
	if from, to := o.Ends(); from == nil || to == nil {
		t.Error("the held one is not gone to")
	}
	o.Look(outlineSceneOf("lorenz", outline.CodeJoin("", kept), true), 2200)
	if from, to := o.Ends(); from == nil || to != nil {
		t.Error("the only one there is is not played")
	}
}

func TestAPressOfTheSecondFreeze(t *testing.T) {
	var o OutlineSource
	p := o.Press(OutlineFreezeToID, outlineSceneOf("lissajou", "a", true), nil, false)
	if p.Err != nil || len(p.Set) == 0 {
		t.Fatal(p.Err)
	}
	from, to := outline.CodeSplit(p.Set[0][1])
	if from != "a" || to == "" {
		t.Errorf("it freezes %q and %q", from, to)
	}
	p = o.Press(OutlineFreezeToID, outlineSceneOf("lissajou", "a~b", true), nil, false)
	if p.Err != nil || p.Set[0][1] != "a" {
		t.Errorf("pressed again it leaves %v", p.Set)
	}
}
