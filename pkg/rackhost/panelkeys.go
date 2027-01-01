package rackhost

import (
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/conway"
)

// The small keys beside the panel's knobs. The catalog marks those that are the face of a
// switch or that set controls to fixed values ("set ID=VALUE"). Here are the others.

// panelKeyMark marks such a key, with its place in Rack.panelKeys.
const panelKeyMark = "btn panel-key-"

// panelKey is one of them.
type panelKey struct {
	title string // how its title begins, after its address
	nth   int    // which of the items so titled it is, or anyKey
	press func(r *Rack)
	lit   func(r *Rack) bool // nil for a key with no lamp
}

// anyKey is every item so titled.
const anyKey = -1

// panelKeyAt is a key where it is drawn, the item after it being its letter.
type panelKeyAt struct {
	key  *panelKey
	item int
}

// keySets is a key that sets control id to v.
func keySets(title, id, v string) panelKey {
	return panelKey{title: title, press: func(r *Rack) { r.keySet(id, v) }, lit: func(r *Rack) bool { return r.value(id) == v }}
}

// keyFlips is a key that sets control id to v, and to off where it is there already.
func keyFlips(title, id, v, off string) panelKey {
	k := keySets(title, id, v)
	k.press = func(r *Rack) {
		if r.value(id) == v {
			r.keySet(id, off)
			return
		}
		r.keySet(id, v)
	}
	return k
}

// keySet is set for a key's control.
func (r *Rack) keySet(id, v string) {
	_ = r.set(id, v) //nolint:errcheck // the key's own values, or a cell there is not
}

// panelKeysAll are the keys.
func panelKeysAll() []panelKey {
	keys := []panelKey{
		keySets("T — T: tile", "grid-ovl", "0"),
		keySets("O — O: overlay", "grid-ovl", "1"),
		{title: "+ — the next cell", press: func(r *Rack) { r.keyStep("grid-focus", attractor.SelectNext) }},
		{title: "− — the cell before", press: func(r *Rack) { r.keyStep("grid-focus", attractor.SelectPrevious) }},
		{title: "+ — unassigned", nth: anyKey, press: func(*Rack) {}},
		{title: "0 — unassigned", nth: anyKey, press: func(*Rack) {}},
		{title: "− — unassigned", nth: anyKey, press: func(*Rack) {}},
		{title: "0 — line: solid line", press: func(r *Rack) {
			r.keySet("use-points", "0")
			r.keySet("dash-duty", "0")
		}, lit: func(r *Rack) bool { return r.value("use-points") != "1" && r.number("dash-duty") == 0 }},
		{title: "0 — scan: the whole trail", press: func(r *Rack) {
			r.keySet("persist-trail", "0")
			r.keySet("ring-sw", "0")
		}, lit: func(r *Rack) bool { return r.value("persist-trail") != "1" && r.value("ring-sw") != "1" }},
		{title: "+ — the next named solid along the morph", press: func(r *Rack) { r.keyMorph(conway.MorphNext) }},
		{title: "0 — back to the solid itself", press: func(r *Rack) { r.keyMorph(func(float64) float64 { return 0 }) },
			lit: func(r *Rack) bool { return r.number("polyhedron-morph") < 1e-3 }},
		{title: "− — the previous named solid along the morph", press: func(r *Rack) { r.keyMorph(conway.MorphPrevious) }},
	}
	for i, k := range []struct{ title, v string }{{"+ — raise a pyramid", "0.25"}, {"0 — flat faces", "0"}, {"− — press a pyramid", "-0.25"}} {
		keys = append(keys, panelKey{title: k.title, press: func(r *Rack) { r.keySet("polyhedron-kis", k.v) }, lit: func(r *Rack) bool {
			at := r.number("polyhedron-kis")
			return [3]bool{at > 1e-3, math.Abs(at) <= 1e-3, at < -1e-3}[i]
		}})
	}
	for k, title := range []string{"U — U: unit", "1 — 1: forget the unit", "C — C: clear — every measurement"} {
		key := panelKey{title: title, press: func(r *Rack) { r.measured.Key(k) }}
		if k == attractor.MeasureUnitKey {
			key.lit = func(r *Rack) bool { return r.measured.Unit() }
		}
		keys = append(keys, key)
	}
	for axis, name := range []string{"X", "Y", "Z"} {
		for end, sign := range []string{"+", "−"} {
			keys = append(keys, panelKey{title: "Normalize " + name + sign, press: func(r *Rack) { r.poseSquare(axis, end == 1) }})
		}
	}
	for n, scope := range []string{"scope", "scope2", "scope3", "scope4"} {
		for _, k := range []panelKey{
			keySets("IN 1 — ", scope+"-chan", "0"), keySets("IN 2 — ", scope+"-chan", "1"), keySets("SUM — ", scope+"-chan", "2"), keySets("X-Y — ", scope+"-chan", "3"),
			keySets("+ — slope: ", scope+"-slope", "0"), keySets("− — slope: ", scope+"-slope", "1"),
			keySets("auto — sweep mode: ", scope+"-tmode", "0"), keySets("norm — sweep mode: ", scope+"-tmode", "1"),
		} {
			k.nth = n
			keys = append(keys, k)
		}
	}
	for n, gen := range []string{"x", "y", "z", "v"} {
		id, number := "gen-"+gen, "Gen "+strconv.Itoa(n+1)
		keys = append(keys,
			keyFlips("env — envelope: lit, "+number, id+"-env", "rpt", "off"),
			keyFlips("solo — solo: lit, "+number, "gen-solo", gen, ""))
		for pc, note := range []string{"A", "A#", "B", "C", "C#", "D", "D#", "E", "F", "F#", "G", "G#"} {
			keys = append(keys, panelKey{title: "Gen " + strings.ToUpper(gen) + " — set note " + note + " ", press: func(r *Rack) {
				r.keySet(id+"-freq", strconv.FormatFloat(attractor.GenNoteAt(r.number(id+"-freq"), pc), 'f', 0, 64))
			}})
		}
	}
	return keys
}

// keyStep moves selector id as a key beside it does (attractor's selectstep.go).
func (r *Rack) keyStep(id, step string) {
	if i, ok := r.byID[id]; ok {
		r.keySet(id, selectorTurned(&r.ctls[i], step))
	}
}

// keyMorph moves the Polyhedron's morph to where next says from where it is.
func (r *Rack) keyMorph(next func(float64) float64) {
	r.keySet("polyhedron-morph", strconv.FormatFloat(next(r.number("polyhedron-morph")), 'f', -1, 64))
}

// poseSquare turns the model's axis straight to the viewer and stops any spin.
func (r *Rack) poseSquare(axis int, back bool) {
	pose := attractor.NormalPose(axis, back)
	if r.layerInner() {
		for i, rad := range pose {
			r.keySet(attractor.InsideRates[i], "0")
			r.keySet(attractor.InsideAngles[i], strconv.FormatFloat(math.Remainder(float64(rad)*180/math.Pi, 360), 'f', -1, 64))
		}
		return
	}
	r.poseTo = &[3]float64{float64(pose[0]), float64(pose[1]), float64(pose[2])}
	for _, id := range []string{"rotation-controls-x", "rotation-controls-y", "rotation-controls-z", "auto-rotate"} {
		r.keySet(id, "0")
	}
}

// panelKeysMark marks the keys and the choices printed round a selector among the items
// from lo up to hi. Called with r.mu held.
func (r *Rack) panelKeysMark(lo, hi int) {
	kept := r.keysAt[:0]
	for _, k := range r.keysAt {
		if k.item < lo || k.item >= hi && k.item < len(r.pic.Items) {
			kept = append(kept, k)
		}
	}
	r.keysAt = kept
	seen := map[string]int{}
	for i := lo; i < hi; i++ {
		it := r.pic.Items[i]
		if it == nil || it.Mark != "" || it.Fill == nil && it.Text == "" {
			continue
		}
		_, title, addressed := strings.Cut(it.Title, " · ")
		if !addressed || !strings.Contains(title, " — ") {
			continue
		}
		for k := range r.panelKeys {
			key := &r.panelKeys[k]
			if key.nth != seen[title] && key.nth != anyKey || !strings.HasPrefix(title, key.title) {
				continue
			}
			marked := *it
			marked.Mark = panelKeyMark + strconv.Itoa(k)
			r.pic.Items[i] = &marked
			r.keysAt = append(r.keysAt, panelKeyAt{key: key, item: i})
			seen[title]++
			break
		}
	}
	if lo == 0 {
		r.choicesMark("phosphor", 1)
		r.choicesMark("syn-scal", 0)
	}
}

// choicesMark marks the words or lamps round selector id, which stand in the order of its
// options from number from on, each to choose its own.
func (r *Rack) choicesMark(id string, from int) {
	c, ok := r.byID[id]
	if !ok {
		return
	}
	options := r.ctls[c].Options[from:]
	for i, it := range r.pic.Items[:r.outside] {
		if len(options) == 0 {
			return
		}
		if it == nil || it.Mark != "" || it.Fill == nil || it.W > 30 || it.H > 20 {
			continue
		}
		if place, title, _ := strings.Cut(it.Title, " · "); place == r.ctls[c].Loc && strings.Contains(title, " — ") && !strings.Contains(title, " / ") {
			r.itemMark(i, "set "+id+"="+options[0])
			options = options[1:]
		}
	}
}

// panelKeyPress presses the key a mark names, and reports whether it is one.
func (r *Rack) panelKeyPress(id string) bool {
	n, ok := strings.CutPrefix(id, strings.TrimPrefix(panelKeyMark, "btn "))
	if !ok {
		return false
	}
	k, err := strconv.Atoi(n)
	if err != nil || k < 0 || k >= len(r.panelKeys) {
		return false
	}
	r.panelKeys[k].press(r)
	return true
}

// panelKeysLight lights the letter of every key that is on. Called with r.mu held.
func (r *Rack) panelKeysLight() {
	look := attractor.LEDColors[r.ledColorIndex()]
	ink, glow, dark := hexColor(look.Col), hexColor(look.Glow), unlitWord
	for _, k := range r.keysAt {
		letter := k.item + 1
		if k.key.lit == nil || letter >= len(r.pic.Items) || r.pic.Items[letter] == nil || r.pic.Items[letter].Text == "" {
			continue
		}
		it := *r.pic.Items[letter]
		it.Ink, it.TextGlow = &dark, nil
		if k.key.lit(r) {
			it.Ink, it.TextGlow = &ink, &glow
		}
		r.setItem(letter, &it)
	}
}
