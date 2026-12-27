//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The effects' leads and names (effectpanel.go) on the page, and SOURCE on the
// machine's own sound.

// panelTurn is that lead or name id is at v now: what goes with it is set.
func (e *effectsRack) panelTurn(id, v string) { effectsSet(e.panel.Turn(id, v, perfNowMS()/1000)) }

// effectsSet sets controls as a hand would.
func effectsSet(sets []EffectSet) {
	for _, s := range sets {
		el := dom.Doc.Call("getElementById", s.ID)
		if !el.Truthy() || controlHolds(el, s.Value) {
			continue
		}
		setControlValue(el, s.Value)
		dispatchControlEvents(el)
	}
}

// leadTurned is what knob d does with v: apply, and what goes with it where it is
// a lead.
func (e *effectsRack) leadTurned(d *ControlDesc, apply func(v float64)) func(v float64) {
	return func(v float64) {
		v = d.Settle(v)
		apply(v)
		if EffectLead(d.ID) {
			e.panelTurn(d.ID, controlValue(v))
		}
	}
}

// leadPicked is what selector d does with v: apply, given its number unless it is
// off, and what goes with it.
func (e *effectsRack) leadPicked(d *ControlDesc, apply func(v float64)) func(v string) {
	return func(v string) {
		if x, err := strconv.ParseFloat(v, 64); err == nil {
			apply(x)
		}
		if EffectLead(d.ID) {
			e.panelTurn(d.ID, v)
		}
	}
}

// nameSwitched is what name id does with on: apply, and its lead turned.
func (e *effectsRack) nameSwitched(id string, apply func(on bool)) func(on bool) {
	return func(on bool) {
		if apply != nil {
			apply(on)
		}
		e.panelTurn(id, switchValue(on))
	}
}

// effectWays are the ways of the three buttons beside a lead, from the top.
var effectWays = [3]string{SelectNext, EffectSwitched, SelectPrevious}

// effectTrio is the three buttons beside lead d.
func effectTrio(d *ControlDesc) trioProgram {
	var sets [][]string
	for _, way := range effectWays {
		sets = append(sets, []string{d.ID + "=" + way})
	}
	return trioProgram{
		help: []string{doc("trio.effect=0"), doc("trio.effect=1"), doc("trio.effect=2")},
		sets: sets,
		press: func(i int) {
			to, _ := effects.panel.Press(d.ID, effectWays[i])
			effectsSet(to)
		},
		lit: func() int {
			if effects.panel.On(d.ID) {
				return 1
			}
			return -1
		},
	}
}

// routeAfterMS is how long SOURCE stands on system before the machine's sound is
// routed here, and off it before it goes back: a turn past it does neither.
const routeAfterMS = 600

// sourceRoute is SOURCE as the machine is wired.
type sourceRoute struct {
	timer   js.Value // running since a hand left SOURCE where it is
	turned  js.Func
	held    int  // a link or a reset is turning it, which rewires nothing
	refused bool // the server did not do it
}

// sourceTaken is SOURCE at v.
func (e *effectsRack) sourceTaken(v string) {
	if v == e.Source {
		return
	}
	e.Source = v
	e.update()
	e.panelTurn(EffectsSourceID, v)
	r := &e.route
	if r.held > 0 {
		return
	}
	if !r.turned.Truthy() {
		r.turned = js.FuncOf(func(js.Value, []js.Value) any {
			r.timer = js.Undefined()
			setFVFRoute(e.Source == EffectsSystem || e.Source == EffectsBoth)
			return nil
		})
	}
	if r.timer.Truthy() {
		js.Global().Call("clearTimeout", r.timer)
	}
	r.timer = js.Global().Call("setTimeout", r.turned, routeAfterMS)
}

// sourceHold has what turns SOURCE until the function it answers is called leave
// the machine's wiring as it is, and SOURCE say how that is.
func (e *effectsRack) sourceHold() (release func()) {
	e.route.held++
	return func() {
		e.sourceAsWired()
		e.route.held--
	}
}

// sourceAsWired turns SOURCE to what it is with the machine's sound routed here,
// or not.
func (e *effectsRack) sourceAsWired() {
	if e.route.timer.Truthy() {
		return // it is about to be wired as SOURCE is
	}
	v := e.Source
	switch wired := fvf.routed && fvf.here; {
	case wired && v == EffectOff:
		v = EffectsSystem
	case wired && v == EffectsAll:
		v = EffectsBoth
	case !wired && sourceRouteOffered() && v == EffectsSystem:
		v = EffectOff
	case !wired && sourceRouteOffered() && v == EffectsBoth:
		v = EffectsAll
	}
	effectsSet([]EffectSet{{EffectsSourceID, v}})
}

// sourceRouteOffered reports whether the machine's sound can be routed here, or is.
func sourceRouteOffered() bool { return fvfRouteOffered() || fvf.routed }

// sourceRouted is that the server said how the machine is wired, or refused.
func (e *effectsRack) sourceRouted(ok bool) {
	e.route.refused = !ok
	if ok {
		e.route.held++
		e.sourceAsWired()
		e.route.held--
	}
	e.sourceNames()
	e.update()
}

// sourceNames has the display say of SOURCE's two places for the machine's sound
// whether there is any.
func (e *effectsRack) sourceNames() {
	sel := dom.Doc.Call("getElementById", EffectsSourceID)
	if !sel.Truthy() {
		return
	}
	texts := effectsSourceTexts(sourceRouteOffered() && !e.route.refused)
	opts := sel.Get("options")
	for i := range opts.Length() {
		if t := texts[opts.Index(i).Get("value").String()]; t != "" {
			opts.Index(i).Set("textContent", t)
		}
	}
	dom.Fire(sel, "change")
}

// effectOf is a name for the effect control id is of.
func effectOf(id string) string {
	switch id {
	case "fx-mout": // the mouth is the vowel's
		return "fx-vowl"
	case EffectsRoomID:
		return "fx-verb"
	case "fx-etim", "fx-efbk":
		return "fx-echo"
	case EffectsWetID, EffectsLevelID:
		return EffectsSourceID
	}
	if moduleWobbulator.Has(id) {
		return WobbulatorSwitch
	}
	if slices.Contains(effectsOwnLeads, id) || id == EffectsSourceID {
		return id
	}
	return id[:strings.LastIndex(id, "-")]
}

// cellEdges are the sides of module m's cell i on which one effect ends
// and another begins: its left, and its top.
func (m *RackModule) cellEdges(i int) (out []string) {
	of := func(i int) string { return effectOf(m.Cells[i].ID) }
	if len(m.Screens) > 0 {
		if i > 0 && of(i) != of(i-1) {
			out = append(out, "left")
		}
		return out
	}
	if i >= moduleRows && of(i) != of(i-moduleRows) {
		out = append(out, "left")
	}
	if i%moduleRows > 0 && of(i) != of(i-1) {
		out = append(out, "top")
	}
	return out
}

// moduleRows is how many cells a column of a module has.
const moduleRows = 3
