package rackhost

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
)

// handPoint is the middle of the first item marked mark inside control
// id's box, and that item.
func handPoint(t *testing.T, r *Rack, id, mark string) (x, y float64, item int) {
	t.Helper()
	box, ok := r.pic.Ctls[id]
	if !ok {
		t.Fatalf("%s has no box", id)
	}
	for i, it := range r.pic.Items {
		if it == nil {
			continue
		}
		if word, _, _ := strings.Cut(it.Mark, " "); word == mark && inside(it, box) {
			return it.X + it.W/2, it.Y + it.H/2, i
		}
	}
	t.Fatalf("%s has no %q", id, mark)
	return 0, 0, -1
}

// The step knob under a bank knob turns the step ten times coarser a notch
// up and finer a notch down, its display shows the step, and the ↺ by it
// puts the step back, as the page's do.
func TestAStepKnobTurnsTheStepAndItsResetPutsItBack(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz")
	id := "lorenz-s"
	c := &r.ctls[r.byID[id]]
	base := c.Step
	x, y, _ := handPoint(t, r, id, "stepknob")
	_, _, show := handPoint(t, r, id, "ustep")
	if err := r.Act(r.pic.Gen, x, y, "wheel", 1); err != nil {
		t.Fatal(err)
	}
	if c.Step >= base {
		t.Fatalf("a notch down left the step %g from %g", c.Step, base)
	}
	want := controlhand.StepReading(c.Step, c.Min, c.Max)
	if got := r.pic.Items[show].Text; got != want {
		t.Errorf("the step display says %q for a step of %g, want %q", got, c.Step, want)
	}
	rx, ry, _ := handPoint(t, r, id, "steprst")
	if err := r.Act(r.pic.Gen, rx, ry, "click", 0); err != nil {
		t.Fatal(err)
	}
	if c.Step != base {
		t.Errorf("the step's reset left it %g, not %g", c.Step, base)
	}
}

// The ↺ by a value's display puts the value back to its default.
func TestAResetPutsTheValueBack(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz")
	id := "lorenz-r"
	c := &r.ctls[r.byID[id]]
	def := c.Value
	set(t, r, id, strconv.FormatFloat(c.Def+3*c.Step, 'f', -1, 64))
	if c.Value == def {
		t.Fatal("the value did not move")
	}
	x, y, _ := handPoint(t, r, id, "rst")
	if err := r.Act(r.pic.Gen, x, y, "click", 0); err != nil {
		t.Fatal(err)
	}
	if c.Value != def {
		t.Errorf("reset left %s at %s, not %s", id, c.Value, def)
	}
}

// A lit ring LED glows and a dark one has a rim, as panel.css draws them.
func TestARingsLEDsGlowLitAndHaveARimDark(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz")
	rg := r.rings["lorenz-s"]
	var lit, dark bool
	for _, i := range rg.leds {
		if i < 0 {
			continue
		}
		it := r.pic.Items[i]
		switch {
		case it.Glow != nil && it.Rim == nil && it.GlowBlur > 0:
			lit = true
		case it.Rim != nil && it.Glow == nil && it.RimWidth > 0:
			dark = true
		default:
			t.Fatalf("LED %d has glow %v and rim %v", i, it.Glow, it.Rim)
		}
	}
	if !lit || !dark {
		t.Errorf("the ring has lit LEDs %v and dark ones %v", lit, dark)
	}
}

// resetAt clicks the reset whose mark names id among those it resets.
func resetAt(t *testing.T, r *Rack, id string) {
	t.Helper()
	for _, it := range r.pic.Items {
		if it == nil || !strings.HasPrefix(it.Mark, "rst ") || !slices.Contains(strings.Fields(it.Mark)[1:], id) {
			continue
		}
		if err := r.Act(r.pic.Gen, it.X+it.W/2, it.Y+it.H/2, "click", 0); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatalf("no reset names %s", id)
}

// One reset can put several controls back, as the page's does: Zoom's
// resets Fore too, and a color's its hue and level knobs.
func TestAResetPutsBackEveryControlItResets(t *testing.T) {
	r := newRack(t)
	set(t, r, "camera-zoom", "10", "model-fore", "0.5", "ck-color-base-hue", "18", "ck-color-base-lvl", "70")
	resetAt(t, r, "camera-zoom")
	resetAt(t, r, "ck-color-base-hue")
	for id, want := range map[string]string{"camera-zoom": "0", "model-fore": "-1", "ck-color-base-hue": "0", "ck-color-base-lvl": "50"} {
		if got := r.ctls[r.byID[id]].Value; got != want {
			t.Errorf("after the resets %s is %s, not %s", id, got, want)
		}
	}
}

// The + 0 − buttons of a selector turn it on, back and home, and hold at the ends
// of its list, as the page's do.
func TestTheButtonsOfASelectorTurnIt(t *testing.T) {
	r := newRack(t)
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.ctls[r.byID["modmx-shape"]].Options
	for _, step := range []struct{ button, want string }{
		{attractor.SelectPrevious, list[0]},
		{attractor.SelectNext, list[1]},
		{attractor.SelectNext, list[2]},
		{attractor.SelectPrevious, list[1]},
		{attractor.SelectHome, list[0]},
	} {
		if !r.press("set modmx-shape=" + step.button) {
			t.Fatalf("%s does nothing", step.button)
		}
		if got := r.value("modmx-shape"); got != step.want {
			t.Errorf("%s turns SHAPE to %s, want %s", step.button, got, step.want)
		}
	}
	if err := r.set("modmx-shape", list[len(list)-1]); err != nil {
		t.Fatal(err)
	}
	r.press("set modmx-shape=" + attractor.SelectNext)
	if got := r.value("modmx-shape"); got != list[len(list)-1] {
		t.Errorf("past the end of its list SHAPE is %s", got)
	}
}

// The ↺ of an inner knob puts back that knob alone: a View rate's leaves the axis
// where it is turned.
func TestTheResetOfAnInnerKnobLeavesTheOuter(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz", "auto-rotate", "0", "view-angle-x", "231", "rotation-controls-x", "0.5", "syn-chor", "0.5", "syn-crat", "2")
	r.mu.Lock()
	for _, id := range []string{"rotation-controls-x", "syn-crat"} {
		if did, err := r.hand("rstunder "+id, 0, 0, "click", 0); !did || err != nil {
			t.Errorf("%s: %v, %v", id, did, err)
		}
		if c := &r.ctls[r.byID[id]]; r.number(id) != c.Def {
			t.Errorf("%s is at %v after its reset, want %v", id, r.number(id), c.Def)
		}
	}
	r.mu.Unlock()
	ctls, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range ctls {
		if want := map[string]string{"view-angle-x": "231", "syn-chor": "0.5"}[c.ID]; want != "" && c.Value != want {
			t.Errorf("%s is at %s after the reset of its inner knob, want %s", c.ID, c.Value, want)
		}
	}
}
