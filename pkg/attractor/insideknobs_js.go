//go:build js && wasm && !canvasonly

package attractor

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// insideKnobSet are the knobs of the model inside as the page has them (insideknobs.go):
// their values, and their cells in the model bank.
type insideKnobSet struct {
	model  string
	knobs  []ModelKnob
	values []float32
	ctls   []*Control
	arena  []js.Func
	// placed are the cells that have a position, and hidden the rest.
	placed, hidden []js.Value
	routes         EffectRoutes
}

// modelSet has the knobs be model's, at its defaults, unless they are already.
func (s *insideKnobSet) modelSet(model string) {
	if s.model == model || !bankPaging.grid.Truthy() {
		return
	}
	for _, k := range s.knobs {
		delete(pmod.params, k.ID)
		delete(trioPrograms, k.ID)
		delete(turnSpecs, k.ID)
		controlRegistry = slices.DeleteFunc(controlRegistry, func(c ControlInfo) bool { return c.ID == k.ID })
	}
	for _, c := range slices.Concat(s.placed, s.hidden) {
		c.Call("remove")
	}
	s.model, s.knobs, s.ctls, s.placed, s.hidden = model, InsideKnobs(model), nil, nil, nil
	s.routes = InsideKnobRoutes(model)
	s.values = make([]float32, len(s.knobs))
	dom.RebuildInto(&s.arena, func() {
		for i, k := range s.knobs {
			s.values[i] = k.Def
			s.cell(k, &s.values[i])
		}
	})
	trioDrivenBy = nil // the buttons of these are others
	wireTrios()
	syncAudioMod()
	modMxDestsFollow()
	bankPaging.follow()
}

// cell builds the cell of knob k, whose value is v.
func (s *insideKnobSet) cell(k ModelKnob, v *float32) {
	of := InsideKnobOf(k.ID)
	if k.Names != nil {
		paramLabels[k.ID] = k.Names
	}
	if k.Ring != nil {
		ringNamed(k.ID, k.Ring)
	}
	quietParams[k.ID] = true // the picture is drawn anew every frame
	if p, one := trioPrograms[of]; one {
		if p, one = s.buttons(k.ID, p); one {
			trioPrograms[k.ID] = p
		}
	}
	before := len(paramControls)
	c := buildParamUnitAs(s.model, paramDef{ID: k.ID, Label: k.Label, Value: v, Def: k.Def, Min: k.Min, Max: k.Max, Step: k.Step}, true)
	s.ctls = append(s.ctls, paramControls[before:]...)
	paramControls = paramControls[:before]
	key := InsideKnobKey(s.model, k.ID)
	s.ctls[len(s.ctls)-1].permaKey = key
	registerControl(ControlDesc{
		ID: k.ID, Label: k.Label, PermaKey: key,
		Min: float64(k.Min), Max: float64(k.Max), Step: asWritten(k.Step), Def: asWritten(k.Def),
	}, "visual · model")
	c.Get("classList").Call("add", "bankextra")
	c.Call("setAttribute", "data-param", k.ID)
	title := "Inside, " + modeLabel(s.model) + " — " + k.Label
	if h := helpFor(of); h != "" {
		title = "Inside, " + modeLabel(s.model) + " — " + h
	}
	c.Set("title", title)
	c.Get("style").Set("display", "none")
	bankPaging.grid.Call("appendChild", c)
	if !InsideKnobPlaced(k.ID) {
		s.hidden = append(s.hidden, c)
		return
	}
	bankPosition(c)
	s.placed = append(s.placed, c)
}

// buttons is the program p of the rack's knob for the model inside's, id.
func (s *insideKnobSet) buttons(id string, p trioProgram) (trioProgram, bool) {
	at := func() float64 { return paramSliderValue(id) }
	switch InsideKnobOf(id) {
	case "polyhedron-morph":
		return morphTrio(id, at), true
	case "polyhedron-kis":
		return kisTrio(id, at), true
	}
	if p.sets == nil || p.press != nil {
		return p, false
	}
	p.sets, p.drive = InsideKnobSets(p.sets), slices.Clone(p.drive)
	for i := range p.drive {
		p.drive[i] = InsideKnobPrefix + p.drive[i]
	}
	p.lit = func() int {
		return slices.IndexFunc(p.sets, func(set []string) bool {
			return !slices.ContainsFunc(set, func(kv string) bool {
				id, v, _ := strings.Cut(kv, "=")
				return paramSliderValue(id) != parseOr0(v)
			})
		})
	}
	return p, true
}

// value is where knob id of the model inside stands, or nil.
func (s *insideKnobSet) value(id string) *float32 {
	if i := slices.IndexFunc(s.knobs, func(k ModelKnob) bool { return k.ID == id }); i >= 0 {
		return &s.values[i]
	}
	return nil
}

// now is the knobs of the model as the picture has them, routes and all, by the ids of
// the rack's.
func (s *insideKnobSet) now() map[string]float32 {
	over := maps.Collect(s.routes.routed)
	out := make(map[string]float32, len(s.knobs))
	for i, k := range s.knobs {
		v, routed := over[k.ID]
		if !routed {
			v = s.values[i]
		}
		out[InsideKnobOf(k.ID)] = v
	}
	return out
}

// reset puts every one back.
func (s *insideKnobSet) reset() {
	for _, c := range s.ctls {
		c.resetToDefault()
	}
}

// linkWrite appends those that are not at their defaults, with a model inside.
func (s *insideKnobSet) linkWrite(b *strings.Builder) {
	if !insides.on || s.model != insides.model {
		return
	}
	for i, k := range s.knobs {
		if math.Abs(float64(s.values[i]-k.Def)) > 1e-6*max(1, math.Abs(float64(k.Def))) {
			b.WriteString("&" + InsideKnobKey(s.model, k.ID) + "=" + permaFmt(s.values[i]))
		}
	}
}

// linked puts the knob of link key at val, or back to its default with "".
func (s *insideKnobSet) linked(key, val string) {
	i := slices.IndexFunc(s.knobs, func(k ModelKnob) bool { return InsideKnobKey(s.model, k.ID) == key })
	if i < 0 {
		return
	}
	v, err := strconv.ParseFloat(val, 64)
	if err != nil {
		v = float64(s.knobs[i].Def)
	}
	setParamSlider(s.knobs[i].ID, v)
}

// tunedFollow has the knobs be of the model TUNE stands at, once it rests there.
func (s *insideKnobSet) tunedFollow() {
	if insides.tuned() == s.model {
		return
	}
	go func() {
		time.Sleep(radioSettle)
		s.modelSet(insides.tuned())
	}()
}
