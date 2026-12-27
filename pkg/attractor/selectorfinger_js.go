//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// A finger on a selector's knob. A tap opens the knob's list and a turn steps
// it, by the rules the native rack has too (pkg/controlhand finger.go).
//
// The list is the browser's own, from a select laid unseen over the knob: iPad
// Safari opens one only for a finger that taps the select itself.

// fingersClass is on the document once a finger has touched it, or from the
// start where fingers are what there is. It puts the lists over the knobs.
const fingersClass = "fingers"

// fingersOn is that the document has fingersClass.
var fingersOn bool

// fingersNoted notes that the page is under fingers, and gives every
// selector's knob its list.
func fingersNoted() {
	if fingersOn {
		return
	}
	fingersOn = true
	dom.Doc.Get("documentElement").Get("classList").Call("add", fingersClass)
	knobs := dom.Doc.Call("querySelectorAll", ".knobsel")
	for i := range knobs.Length() {
		knobTapAdd(knobs.Index(i))
	}
}

// knobTapAdd lays selector knob's list over it, on a page under fingers.
func knobTapAdd(knob js.Value) {
	if !fingersOn || knob.Get("tapPick").Truthy() {
		return
	}
	of := dom.Doc.Call("createElement", "i")
	of.Set("hidden", true)
	pick := dom.Doc.Call("createElement", "select")
	pick.Set("className", "ledpick knobtap")
	pick.Set("tabIndex", -1)
	knob.Call("appendChild", of)
	knob.Call("appendChild", pick)
	knob.Set("tapPick", pick)
	sel := knob.Get("tapSel")
	if !sel.Truthy() {
		sel = knob.Get("knobSel")
	}
	ledPickFor(of, sel)
	ledPickWire()
}

// onKnobTap reports whether event e is a finger's on a knob's list, which the
// browser is left to open.
func onKnobTap(e js.Value) bool {
	return e.Get("pointerType").String() != "mouse" && touchClosest(e.Get("target"), ".knobtap").Truthy()
}

// bayTurn is a merged bay's MODEL knob under a finger: its cell names what the
// turn stands at, which is drawn once the finger rests or lifts.
type bayTurn struct {
	bay      bayRecord
	category bool   // the outer ring, which steps the categories
	was      string // the model at the press
	at, done string // where the turn stands, and what was last drawn
}

// bayTurnOf is the turn knob begins, or nil for a knob that is not a merged
// bay's MODEL.
func bayTurnOf(sel js.Value) *bayTurn {
	id := sel.Get("id").String()
	for _, b := range rackBays {
		category := id == bayCatSelectID(b.Label, b.N)
		if !category && id != baySelectID(b.Label, b.N) {
			continue
		}
		p := dom.Doc.Call("getElementById", baySelectID(b.Label, b.N)+"-all")
		if !p.Truthy() {
			return nil
		}
		m := p.Get("value").String()
		return &bayTurn{bay: b, category: category, was: m, at: m, done: m}
	}
	return nil
}

// positions is where the ring stops: OFF, then every model in the bay by
// category, a family as its present member; or for the outer ring one of each.
func (t *bayTurn) positions() []string {
	out := []string{""}
	for _, c := range rowCategories(t.bay.Label) {
		var models []string
		for _, m := range modesOfCategory(t.bay.Modes, c) {
			if f := familyOf(m); f != nil {
				m = f.current()
			}
			if !slices.Contains(models, m) {
				models = append(models, m)
			}
		}
		if t.category && len(models) > 0 {
			m := models[0]
			if last := bayCatModel[bayID(t.bay.Label, t.bay.N)+"/"+c]; last != "" {
				m = last
			}
			if categoryOf(t.was) == c {
				m = t.was
			}
			models = []string{m}
		}
		out = append(out, models...)
	}
	return out
}

// step takes the turn one position on, round and round, and shows it.
func (t *bayTurn) step(dir int) {
	stops := t.positions()
	at := slices.IndexFunc(stops, func(m string) bool {
		return m == t.at || t.category && categoryOf(m) == categoryOf(t.at)
	})
	at, _ = controlhand.SelectorStepped(max(at, 0), dir, len(stops), true)
	t.at = stops[at]
	t.show(t.at)
}

// show turns both rings and the display to model m without drawing it.
func (t *bayTurn) show(m string) {
	sel := dom.Doc.Call("getElementById", baySelectID(t.bay.Label, t.bay.N))
	if !sel.Truthy() {
		return
	}
	catRotarySyncing = true
	defer func() { catRotarySyncing = false }()
	if m == "" {
		if catSel := dom.Doc.Call("getElementById", bayCatSelectID(t.bay.Label, t.bay.N)); catSel.Truthy() {
			catSel.Set("value", "")
			dom.Fire(catSel, "change")
		}
		sel.Set("selectedIndex", -1)
	} else {
		setBayCategory(t.bay, categoryOf(m))
		sel.Set("value", m)
	}
	dom.Fire(sel, "change")
	dom.Fire(sel, "input")
}

// draw has the rack draw what the turn stands at.
func (t *bayTurn) draw() {
	if t.at == t.done {
		return
	}
	t.done = t.at
	onBayPick(t.bay.Label, t.bay.N, t.at)
}

// drop puts the cell back on what is drawn, for a turn taken away.
func (t *bayTurn) drop() {
	if t.at != t.done {
		t.show(t.done)
		t.at = t.done
	}
}

// bayTurnTimer draws what a resting finger has turned MODEL to.
var bayTurnTimer struct {
	id   js.Value
	fn   js.Func
	turn *bayTurn
}

// settleSoon draws the turn once the finger has rested on it.
func (t *bayTurn) settleSoon() {
	s := &bayTurnTimer
	if s.fn.IsUndefined() {
		s.fn = js.FuncOf(func(js.Value, []js.Value) any {
			if t := s.turn; t != nil {
				s.turn = nil
				t.draw()
			}
			return nil
		})
	}
	if s.id.Truthy() {
		js.Global().Call("clearTimeout", s.id)
	}
	s.turn = t
	s.id = js.Global().Call("setTimeout", s.fn, controlhand.FingerSettle.Milliseconds())
}

// fingerPressed begins a finger's turn at dx, dy from the middle of the knob.
func (s *selectorKnobTurn) fingerPressed(dx, dy, radius float64) {
	n := s.sel.Get("options").Get("length").Int()
	if s.bay = bayTurnOf(s.sel); s.bay != nil {
		n = len(s.bay.positions())
	}
	f := controlhand.FingerPress(dx, dy, radius)
	s.finger, s.detent = &f, controlhand.FingerDetentDeg(n, radius)
}

// fingerMoved turns the selector with the finger at dx, dy.
func (s *selectorKnobTurn) fingerMoved(dx, dy float64) {
	s.finger.Move(dx, dy)
	going := s.finger.Strayed()
	for dir := s.finger.Step(s.detent); dir != 0; dir = s.finger.Step(s.detent) {
		if s.bay != nil {
			s.bay.step(dir)
			going = true
		} else {
			s.step(dir)
		}
	}
	if s.bay != nil && going {
		s.bay.settleSoon()
	}
}

// fingerLifted ends the turn: what MODEL stands at is drawn, or dropped where
// the finger was taken away.
func (s *selectorKnobTurn) fingerLifted(taken bool) {
	touchTurned = touchTurned || s.finger.Moving()
	if s.bay == nil {
		return
	}
	if bayTurnTimer.turn == s.bay {
		bayTurnTimer.turn = nil
	}
	if taken {
		s.bay.drop()
	} else {
		s.bay.draw()
	}
}

// touchTurned is that the finger just lifted had turned a knob, so its
// touchend, which comes next, is kept from opening the list under it.
var touchTurned bool

// legendNear is the printed position nearest (x, y) round the knob's dial and
// within touchReach of it, for a finger that landed beside one.
func legendNear(knob js.Value, x, y float64) js.Value {
	best, near := js.Null(), touchReach
	stack := touchClosest(knob, ".knobstack")
	if !stack.Truthy() {
		return best
	}
	r := knob.Call("getBoundingClientRect")
	w := r.Get("width").Float() / 2
	if math.Hypot(x-r.Get("left").Float()-w, y-r.Get("top").Float()-w) <= w {
		return best // on the knob
	}
	labels := stack.Call("querySelectorAll", touchLegendSel)
	for i := range labels.Length() {
		b := labels.Index(i).Call("getBoundingClientRect")
		dx := max(b.Get("left").Float()-x, 0, x-b.Get("right").Float())
		dy := max(b.Get("top").Float()-y, 0, y-b.Get("bottom").Float())
		if off := math.Hypot(dx, dy); off < near {
			best, near = labels.Index(i), off
		}
	}
	return best
}

// knobTapList has a finger's tap on knob open sel's list rather than its own.
func knobTapList(knob, sel js.Value) {
	knob.Set("tapSel", sel)
	if p := knob.Get("tapPick"); p.Truthy() {
		ledPickFor(p.Get("previousElementSibling"), sel)
	}
}

// displayTapAdd lays a second list for sel over its display in wrap, wider
// than the display by what the cell has free, for a finger.
func displayTapAdd(wrap, sel js.Value) {
	of := dom.Doc.Call("createElement", "i")
	of.Set("hidden", true)
	pick := dom.Doc.Call("createElement", "select")
	pick.Set("className", "ledpick knobtap displaytap")
	pick.Set("tabIndex", -1)
	wrap.Call("appendChild", of)
	wrap.Call("appendChild", pick)
	ledPickFor(of, sel)
	ledPickWire()
}
