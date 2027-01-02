//go:build js && wasm && !canvasonly

package attractor

// The Mod module (the last bay, Routing): every audio-modulation route on one pin matrix,
// the selected route's knobs beside it and its EQ under it.
//
// Each row is a destination: the running model's parameters in one block and
// the view's routable controls in the other, nine rows each, side by side.
// Each column is a source (modChannels). A pin routes its column's source to
// its row; a row holds one route, so pressing another pin in it moves the
// route there, and pressing a lit one takes it away.
//
// The matrix is one size whatever model runs, so nothing in the rack moves
// with the model. A row with no parameter is not shown. A model with more
// parameters than the block has rows shows them a page at a time, by the
// buttons under the block (modMxPageRow), which only such a model has. Each
// name is on a character display, because a row is a different parameter for
// each model.
//
// It is built once. A model change or a page rewrites the names, which rows
// show and DEST's list (modMxRetarget, modMxRowsShow); every pin and name
// reads which control its row is for when it is pressed, so none of them is
// rewired.
//
// It replaces two surfaces that edited the same pmod.params: the Patchbay's
// pins and a Mod/EQ pair of modules per destination group. The routes, and
// the m./vm. keys a link carries them in, are unchanged.

import (
	"encoding/json"
	"html"
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/led"
)

// modMxViewCols are the view's routable controls, in the panel's order:
// View's spins and position, then the Colors module's period, shift and
// trail. Not viewModTargets' order, which MIDI's CC map fixes.
var modMxViewCols = []struct{ id, label string }{
	{"view-spinx", "spin X"}, {"view-spiny", "spin Y"}, {"view-spinz", "spin Z"},
	{"view-panx", "pan X"}, {"view-pany", "pan Y"}, {"view-zoom", "zoom"},
	{"view-rfreq", "period"}, {"view-pshift", "shift"}, {"view-trail", "trail"},
}

// modMxDefDepth is the depth a route is made with when it had none.
const modMxDefDepth = 0.4

// modMxBlockRows is how many destinations stand in one block of the matrix
// (ModBlockRows). The view's controls are exactly one block.
const modMxBlockRows = ModBlockRows

// modMxParamCols is how many places the parameters get: as many as the model
// with the most has, in whole pages (modMxBlockRows), so every model fits
// and no model changes what is in the module. Custom is left out: its
// parameters are whatever its equations name, and it gets as many as fit.
func modMxParamCols() int {
	n := 0
	for m, ps := range attractorParams {
		if m != "custom" {
			n = max(n, len(ps))
		}
	}
	n += len(effectsParams()) // which follow the model's while they are on
	return (n + modMxBlockRows - 1) / modMxBlockRows * modMxBlockRows
}

// modMxCol is one destination: its pmod key and name, or blank.
type modMxCol struct{ id, label string }

// modMxRow is one row's parts: its name display and its pins, in source
// order.
type modMxRow struct {
	legend js.Value
	pins   []js.Value
	col    modMxCol // what it routes to now
	named  bool     // its name has been written at least once
	// lit is what each pin was last lit as ("" dark, else its opacity),
	// so modMxLight touches only the pins that change: lit from scratch
	// it was four crossings a pin, a thousand on every model change.
	lit []string
}

// modMx is the module's live parts.
var modMx struct {
	params  []paramDef // the running model's
	sel     string     // the selected row's pmod key
	nParams int        // how many places the parameters have, over every page
	cols    []modMxCol // every destination, blanks included
	page    int        // the page of parameters shown
	rows    []modMxRow // each row's parts: the parameters' block, then the view's
	pages   []js.Value // the button of each page
	dest    js.Value   // the hidden select the DEST knob turns
	depth   js.Value   // the hidden range behind the DPTH knob
	depthRO js.Value   // its readout
	shape   js.Value   // the hidden select the SHAPE knob turns
	eqHold  js.Value   // where the selected route's EQ strip goes
	eqFuncs []js.Func  // the strip's listeners, rebuilt with the selection
	funcs   []js.Func  // the module's own listeners, kept for its life
}

// buildModMatrix points the Mod module at params, the running model's
// parameters, building it first, after the Parameters module (the rack's
// packer puts it in the mod bay), if it is not there yet.
func buildModMatrix(params []paramDef) {
	if !dom.Doc.Call("getElementById", "mod-matrix").Truthy() {
		at := dom.Doc.Call("getElementById", "params-module")
		if !at.Truthy() {
			return
		}
		dom.RebuildInto(&modMx.funcs, func() {
			at.Get("parentNode").Call("insertBefore", modMxModule(), at.Get("nextSibling"))
		})
	}
	// DEST, DPTH and SHAPE are controls of the rack, so ctl and a rack
	// without the page reach them; the pins and the EQ are pressed parts
	// (their ids).
	registerControl(ControlDesc{ID: "modmx-dest", Label: "dest", IsSelect: true}, moduleOfControl("modmx-dest"))
	registerControl(ControlDesc{ID: "modmx-depth", Label: "dpth", Min: -4, Max: 4, Step: 0.01}, moduleOfControl("modmx-depth"))
	registerControl(ControlDesc{ID: "modmx-shape", Label: "shape", IsSelect: true, SelectDef: ModShapePush}, moduleOfControl("modmx-shape"))
	modMx.params = slices.DeleteFunc(slices.Clone(params), func(p paramDef) bool { return ModelUnrouted(run.selectedMode, p.ID) })
	modMxDestsFollow()
}

// modMxDestsFollow points the matrix at the running model's parameters, and
// those of the effects that are on.
func modMxDestsFollow() {
	if modMx.dest.Truthy() {
		modMxRetarget(append(slices.Clip(modMx.params), effectsDests()...))
	}
}

// modMxModule builds the module: the matrix with the selected route's EQ
// under it, and its knobs beside them.
func modMxModule() js.Value {
	modMx.nParams = modMxParamCols()
	modMx.cols = make([]modMxCol, modMx.nParams+len(modMxViewCols))
	modMx.rows = make([]modMxRow, modMxBlockRows+len(modMxViewCols))

	mod := dom.Doc.Call("createElement", "div")
	mod.Set("className", "sect")
	mod.Set("id", "mod-matrix")
	h := dom.Doc.Call("createElement", "div")
	h.Set("className", "sect-hdr")
	h.Set("textContent", "Mod")
	h.Call("setAttribute", "data-doc", "mod-matrix")
	h.Set("title", doc("mod-matrix"))
	mod.Call("appendChild", h)
	body := dom.Doc.Call("createElement", "div")
	body.Set("className", "row modmx")
	main := dom.Doc.Call("createElement", "div")
	main.Set("className", "modmx-main")
	main.Call("appendChild", modMxGrid())
	main.Call("appendChild", modMxEQCell())
	body.Call("appendChild", main)
	body.Call("appendChild", modMxEditCol())
	mod.Call("appendChild", body)
	return mod
}

// modMxGrid is the pin matrix: the rows in blocks of modMxBlockRows, the
// parameters' first and then the view's, each block a column of names on
// character displays with a row of pins beside each, under a row of the
// sources' keys.
func modMxGrid() js.Value {
	blocks := dom.Doc.Call("createElement", "div")
	blocks.Set("className", "modmx-blocks")
	var grid js.Value
	for i := range modMx.rows {
		if i%modMxBlockRows == 0 {
			grid = dom.Doc.Call("createElement", "div")
			grid.Set("className", "mxgrid")
			grid.Call("setAttribute", "data-doc", "mod-grid")
			grid.Set("title", doc("mod-grid"))
			grid.Get("style").Set("gridTemplateColumns", "auto repeat("+strconv.Itoa(len(modChannels))+",var(--pin))")
			// The groups over their columns, RACK and HEAD, as the Mixer
			// heads its own: HEAD is the trail, not Model Out's sound.
			grid.Call("appendChild", mxAxis("from ▸", "mx-from"))
			for s := 0; s < len(modChannels); {
				e := s
				for e < len(modChannels) && modChannels[e].group == modChannels[s].group {
					e++
				}
				g := dom.Doc.Call("createElement", "span")
				g.Set("className", "mxlbl mixgrp")
				g.Set("textContent", modChannels[s].group)
				g.Call("setAttribute", "data-doc", "mod-group="+modChannels[s].group)
				g.Set("title", doc("mod-group="+modChannels[s].group))
				g.Get("style").Set("gridColumn", "span "+strconv.Itoa(e-s))
				grid.Call("appendChild", g)
				s = e
			}
			grid.Call("appendChild", mxAxis("to ▾", "mx-to"))
			for _, src := range modChannels {
				l := dom.Doc.Call("createElement", "span")
				l.Set("className", "mxlbl")
				l.Set("textContent", src.key)
				l.Call("setAttribute", "data-doc", "mod-src="+src.key)
				l.Set("title", doc("mod-src="+src.key))
				grid.Call("appendChild", l)
			}
			blocks.Call("appendChild", grid)
		}
		row := i
		lg := dotDisplayN("", false, dispFullChars)
		lg.Get("classList").Call("add", "mxleg")
		// Named and marked as a display, so a rack without the page writes
		// each row's name into it (rackpic's "led" mark).
		lg.Set("id", "mxleg-"+strconv.Itoa(row))
		lg.Call("setAttribute", "data-meter", "")
		dom.On(lg, "click", func(js.Value, []js.Value) any {
			modMxSelect(modMx.rows[row].col.id)
			return nil
		})
		grid.Call("appendChild", lg)
		modMx.rows[i].legend = lg
		for si, src := range modChannels {
			pin := dom.Doc.Call("createElement", "span")
			pin.Set("className", "mxpin")
			// A rack without the page presses it too, by row and column.
			pin.Set("id", "mxpin-"+strconv.Itoa(row)+"-"+strconv.Itoa(si))
			pin.Call("setAttribute", "data-press", "")
			pin.Call("setAttribute", "data-src", src.name)
			if i >= modMxBlockRows {
				pin.Call("setAttribute", "data-view", "")
			}
			grid.Call("appendChild", pin)
			modMx.rows[i].pins = append(modMx.rows[i].pins, pin)
			ch := src.name
			dom.On(pin, "click", func(js.Value, []js.Value) any {
				id := modMx.rows[row].col.id
				if id == "" {
					return nil
				}
				m := pmod.params[id]
				if m.channel == ch && m.level != 0 {
					m.channel = ""
				} else {
					m.channel = ch
					if m.level == 0 {
						m.level = modMxDefDepth
					}
				}
				pmod.params[id] = m
				syncAudioMod()
				perma.syncPermalinkNow()
				modMxSelect(id)
				modMxLight(row)
				modMxPagesLight()
				return nil
			})
			pin.Call("addEventListener", "wheel", dom.FuncOf(func(_ js.Value, a []js.Value) any {
				e := a[0]
				id := modMx.rows[row].col.id
				if m := pmod.params[id]; id == "" || m.channel != ch || m.level == 0 {
					return nil
				}
				e.Call("preventDefault")
				step := 0.05 * float64(wheelNotch(e))
				if step == 0 {
					return nil
				}
				modMxSelect(id)
				v := dom.Num(modMx.depth)
				modMx.depth.Set("value", strconv.FormatFloat(v+step, 'g', -1, 64))
				dom.Fire(modMx.depth, "input")
				return nil
			}), map[string]any{"passive": false})
		}
		if i == modMxBlockRows-1 {
			grid.Call("appendChild", modMxPageRow())
		}
	}
	return blocks
}

// modMxPageRow is the row under the parameters' block with a button for each
// page of them, for a model with more than the block has rows.
func modMxPageRow() js.Value {
	row := dom.Doc.Call("createElement", "div")
	row.Set("className", "modmx-pages")
	modMx.pages = nil
	for p := range modMx.nParams / modMxBlockRows {
		b := dom.Doc.Call("createElement", "button")
		b.Set("className", "pslot mxpage")
		b.Set("id", "mxpage-"+strconv.Itoa(p))
		b.Call("setAttribute", "data-press", "")
		first, last := p*modMxBlockRows+1, (p+1)*modMxBlockRows
		b.Set("textContent", ModPageLabel(p, modMx.nParams/modMxBlockRows))
		key := "mod-page"
		b.Call("setAttribute", "data-doc", key)
		b.Set("title", docf(key, "first", strconv.Itoa(first), "last", strconv.Itoa(last)))
		dom.On(b, "click", func(js.Value, []js.Value) any {
			modMx.page = p
			modMxRowsShow()
			return nil
		})
		row.Call("appendChild", b)
		modMx.pages = append(modMx.pages, b)
	}
	return row
}

// modMxCell is one labeled cell of the selected route: the cell, and its top
// line, where a display goes.
func modMxCell(label, title string) (cell, top js.Value) {
	c := dom.Doc.Call("createElement", "span")
	c.Set("className", "pcell axcol vmcell")
	c.Set("title", title)
	top = dom.Doc.Call("createElement", "span")
	top.Set("className", "punit-top")
	l := dom.Doc.Call("createElement", "span")
	l.Set("className", "plabel")
	l.Set("textContent", label)
	top.Call("appendChild", l)
	c.Call("appendChild", top)
	return c, top
}

// modMxEQCell is EQ, the selected route's band curve, as wide as the matrix
// it stands under.
func modMxEQCell() js.Value {
	ec, _ := modMxCell("eq", doc("mod-eq"))
	ec.Get("classList").Call("add", "modmx-eq")
	modMx.eqHold = dom.Doc.Call("createElement", "span")
	modMx.eqHold.Set("className", "grp vmbay")
	ec.Call("appendChild", modMx.eqHold)
	return ec
}

// modMxEditCol is the selected route beside the matrix, in standard cells: DEST,
// a knob that steps through the destinations; DPTH, its depth; and SHAPE, which
// way it moves.
func modMxEditCol() js.Value {
	col := dom.Doc.Call("createElement", "div")
	col.Set("className", "modmx-edit")
	cell := func(label, title string) (js.Value, js.Value) {
		c, top := modMxCell(label, title)
		c.Set("className", "punit radio-knob")
		col.Call("appendChild", c)
		return c, top
	}

	// DEST: its positions are this model's rows, so they change with the
	// model; it is the lit-dot selector (ledSelector) with the selected one's
	// name on a display rather than a printed ring. Built once: the knob
	// counts its positions as it turns, and modMxDest refills the list.
	dc, dtop := cell("dest", doc("mod-dest"))
	dc.Call("setAttribute", "data-param", "modmx-dest") // where the catalog finds it
	sel := dom.Doc.Call("createElement", "select")
	sel.Set("style", "display:none")
	sel.Set("id", "modmx-dest")
	dc.Call("appendChild", sel)
	name := dotDisplayN("", false, dispFullChars)
	name.Get("classList").Call("add", "dmdval")
	dtop.Call("appendChild", name)
	ledPick(name, sel)
	dom.On(sel, "change", func(js.Value, []js.Value) any {
		if i := sel.Get("selectedIndex").Int(); i >= 0 {
			setDotText(name, sel.Get("options").Index(i).Get("textContent").String())
		}
		// Turned by hand; modMxSelect's own change is already selected.
		if v := sel.Get("value").String(); v != modMx.sel {
			modMxSelect(v)
		}
		return nil
	})
	modMx.dest = sel

	// DPTH: signed, ±4, as the old per-control knob was. The modulation is
	// depth × the source × the control's range, and real music averages well
	// under full scale, so ±1 could only overdrive on rare peaks.
	pc, ptop := cell("dpth", doc("mod-depth"))
	pc.Call("setAttribute", "data-param", "modmx-depth")
	pc.Call("setAttribute", "data-stops", "") // 4 is the most a route may have
	rng := dom.Doc.Call("createElement", "input")
	rng.Set("type", "range")
	rng.Set("id", "modmx-depth")
	rng.Set("min", "-4")
	rng.Set("max", "4")
	rng.Set("step", "0.01")
	rng.Set("value", "0")
	rng.Set("style", "display:none")
	rng.Set("title", doc("mod-depth"))
	ro := dom.Doc.Call("createElement", "input")
	ro.Set("type", "text")
	ro.Set("inputmode", "decimal")
	ro.Set("className", "numin u-val")
	ro.Set("title", doc("mod-depth.field"))
	ptop.Call("appendChild", ro)
	sizeLEDField(ro, -4, 4, 2, true)
	pc.Call("appendChild", rng)
	pc.Call("appendChild", makeKnob(rng, ro, true, false, true))
	dom.On(rng, "input", func(js.Value, []js.Value) any {
		v, err := strconv.ParseFloat(rng.Get("value").String(), 64)
		if err != nil || modMx.sel == "" {
			return nil
		}
		if v > -0.005 && v < 0.005 {
			v = 0
		}
		m := pmod.params[modMx.sel]
		m.level = float32(v)
		pmod.params[modMx.sel] = m
		ro.Set("value", led.Format(v, 1, 2, true))
		modMxLight(modMxRowOf(modMx.sel))
		modMxPagesLight()
		syncAudioMod()
		perma.syncPermalinkNow()
		return nil
	})
	dom.On(ro, "change", func(js.Value, []js.Value) any {
		if v, err := led.Parse(ro.Get("value").String()); err == nil {
			rng.Set("value", strconv.FormatFloat(v, 'g', -1, 64))
			dom.Fire(rng, "input")
		}
		return nil
	})
	modMx.depth, modMx.depthRO = rng, ro

	// SHAPE: how the source moves the control (ModShapes), a lit-dot
	// selector with the shape's name on a display, as DEST is.
	sc, stop := cell("shape", doc("mod-shape"))
	sc.Call("setAttribute", "data-param", "modmx-shape")
	shp := dom.Doc.Call("createElement", "select")
	shp.Set("style", "display:none")
	shp.Set("id", "modmx-shape")
	var opts strings.Builder
	for _, m := range ModShapes {
		opts.WriteString(`<option value="` + m.Value + `">` + displayText(m.Label) + `</option>`)
	}
	shp.Set("innerHTML", opts.String())
	sc.Call("appendChild", shp)
	sname := dotDisplayN("", false, dispFullChars)
	sname.Get("classList").Call("add", "dmdval")
	stop.Call("appendChild", sname)
	ledPick(sname, shp)
	// Named from the start: push is the select's first option, which nothing
	// changes to, so a display written only on change stayed blank.
	showShape := func() {
		if i := shp.Get("selectedIndex").Int(); i >= 0 {
			setDotText(sname, shp.Get("options").Index(i).Get("textContent").String())
		}
	}
	showShape()
	dom.On(shp, "change", func(js.Value, []js.Value) any {
		showShape()
		v := shp.Get("value").String()
		if modMx.sel == "" || !IsModShape(v) || pmod.params[modMx.sel].shape == v {
			return nil
		}
		m := pmod.params[modMx.sel]
		m.shape = v
		pmod.params[modMx.sel] = m
		perma.syncPermalinkNow()
		return nil
	})
	modMx.shape = shp

	resetButton(dc, sel, "dest", func() { stepSelect("modmx-dest", 0) })
	resetButton(pc, rng, "dpth", func() { setParamSlider("modmx-depth", 0) })
	resetButton(sc, shp, "shape", func() { stepSelect("modmx-shape", 0) })
	withStepField(pc)
	trioPrograms["modmx-dest"] = selectorTrio("modmx-dest", "trio.modmx-dest")
	trioPrograms["modmx-depth"] = trioNone
	trioPrograms["modmx-shape"] = selectorTrio("modmx-shape", "trio.modmx-shape")
	for _, c := range [...]js.Value{dc, pc, sc} {
		standardCell(c)
	}
	wireTrios()
	syncTriosIn(col, ".trio")
	return col
}

// modMxRetarget points the matrix at the running model: the parameters'
// places at params, in order, and blank past the last of them; DEST's list;
// and the selection, which stays where it was while it is still a control of
// this model.
func modMxRetarget(params []paramDef) {
	for i := range modMx.cols {
		c := modMxCol{}
		switch {
		case i >= modMx.nParams:
			v := modMxViewCols[i-modMx.nParams]
			c = modMxCol{v.id, v.label}
		case i < len(params):
			c = modMxCol{params[i].ID, params[i].Label}
		}
		modMx.cols[i] = c
	}
	modMxDest()
	if modMxColOf(modMx.sel) < 0 {
		modMx.sel = ""
		for _, c := range modMx.cols {
			if m := pmod.params[c.id]; c.id != "" && m.channel != "" && m.level != 0 {
				modMx.sel = c.id
				break
			}
		}
		if modMx.sel == "" {
			for _, c := range modMx.cols {
				if c.id != "" {
					modMx.sel = c.id
					break
				}
			}
		}
	}
	if modMx.page > 0 && modMx.cols[modMx.page*modMxBlockRows].id == "" {
		modMx.page = 0 // the last model's page, which this one has no rows on
	}
	modMxRowsShow()
	modMxSelect(modMx.sel)
	// The list was rewritten under DEST, so its knob and name catch up even
	// when the selection did not move.
	modMx.dest.Set("value", modMx.sel)
	dom.Fire(modMx.dest, "change")
	for _, c := range modMx.cols {
		modMxMark(c.id, pmod.params[c.id])
	}
}

// modMxRowsShow points the rows at the page of parameters shown and at the
// view's controls, hides the rows with no parameter, and marks the selected
// one.
func modMxRowsShow() {
	// Decided here, applied in one crossing (fastDOM mxRetarget): row by
	// row and pin by pin from Go it was a thousand crossings on every
	// model change.
	type rowWrite struct {
		I     int      `json:"i"`
		SVG   string   `json:"svg"`
		Title string   `json:"title"`
		Col   string   `json:"col"`
		Pins  []string `json:"pins"`
	}
	var writes []rowWrite
	for i := range modMx.rows {
		c := modMx.cols[ModRowPlace(i, modMx.page, modMx.nParams)]
		if c == modMx.rows[i].col && modMx.rows[i].named {
			continue
		}
		modMx.rows[i].col = c
		modMx.rows[i].named = true
		w := rowWrite{I: i, SVG: dotSVG(displayText(c.label), false, dispFullChars), Col: c.id}
		if c.id != "" {
			w.Title = docf("mod-row", "control", c.label)
			for j := range modMx.rows[i].pins {
				w.Pins = append(w.Pins, docf("mod-pin", "src", modSrcLabel(modChannels[j].name), "control", c.label))
			}
		}
		writes = append(writes, w)
	}
	if len(writes) > 0 {
		if b, err := json.Marshal(writes); err == nil {
			fastDOM().Call("mxRetarget", len(modChannels), string(b))
		}
	}
	for i := range modMx.rows {
		modMxLight(i)
	}
	modMxSelectedMark()
	modMxPagesLight()
}

// modMxSelectedMark rings the selected destination's name, if its page is
// the one shown.
func modMxSelectedMark() {
	at := modMxRowOf(modMx.sel)
	for i, r := range modMx.rows {
		r.legend.Get("classList").Call("toggle", "mxsel", i == at)
	}
}

// modMxPagesLight shows the page buttons where the model has more than one
// page, lights the one shown, and outlines one with a route on it that the
// page shown hides.
func modMxPagesLight() {
	for p, b := range modMx.pages {
		cols := modMx.cols[p*modMxBlockRows : (p+1)*modMxBlockRows]
		more := modMx.nParams > modMxBlockRows && modMx.cols[modMxBlockRows].id != ""
		routed := false
		for _, c := range cols {
			m := pmod.params[c.id]
			routed = routed || c.id != "" && m.channel != "" && m.level != 0
		}
		cl := b.Get("classList")
		cl.Call("toggle", "mxpage-none", !more || cols[0].id == "")
		cl.Call("toggle", "on", p == modMx.page)
		cl.Call("toggle", "mxpage-routed", routed && p != modMx.page)
	}
}

// modMxDest refills DEST's list with the rows there are, in one write: it
// is rewritten on every model change.
func modMxDest() {
	var b strings.Builder
	for _, c := range modMx.cols {
		if c.id != "" {
			b.WriteString(`<option value="` + html.EscapeString(c.id) + `">` + html.EscapeString(displayText(c.label)) + `</option>`)
		}
	}
	modMx.dest.Set("innerHTML", b.String())
}

// modMxColOf is destination id's place among the model's, or -1.
func modMxColOf(id string) int {
	for i, c := range modMx.cols {
		if id != "" && c.id == id {
			return i
		}
	}
	return -1
}

// modMxRowOf is the row routing to id, or -1 when none on show does.
func modMxRowOf(id string) int {
	for i, r := range modMx.rows {
		if id != "" && r.col.id == id {
			return i
		}
	}
	return -1
}

// modMxSelect makes id the route beside the matrix: its page shown and its
// row marked, the DEST knob on it, its depth on DPTH, its shape on SHAPE, and
// its EQ strip.
func modMxSelect(id string) {
	at := modMxColOf(id)
	if at < 0 {
		return
	}
	modMx.sel = id
	if p := at / modMxBlockRows; at < modMx.nParams && p != modMx.page {
		modMx.page = p
		modMxRowsShow()
	}
	modMxSelectedMark()
	if modMx.dest.Truthy() && modMx.dest.Get("value").String() != id {
		modMx.dest.Set("value", id)
		dom.Fire(modMx.dest, "change")
	}
	if modMx.depth.Truthy() {
		v := float64(pmod.params[id].level)
		modMx.depth.Set("value", strconv.FormatFloat(v, 'g', -1, 64))
		modMx.depthRO.Set("value", led.Format(v, 1, 2, true))
		if f := knobRefresh["modmx-depth"]; f != nil {
			f()
		}
	}
	if modMx.shape.Truthy() && modMx.shape.Get("value").String() != pmod.params[id].shape {
		modMx.shape.Set("value", pmod.params[id].shape)
		dom.Fire(modMx.shape, "change")
	}
	if modMx.eqHold.Truthy() {
		dom.RebuildInto(&modMx.eqFuncs, func() {
			modMx.eqHold.Set("innerHTML", "")
			label := id // the panel's name for it, as its row says it
			for _, c := range modMx.cols {
				if c.id == id {
					label = c.label
				}
			}
			modMx.eqHold.Call("appendChild", makeEQStrip(id, label))
		})
	}
}

// modMxLight lights row i's pins: the one its route comes from, as bright as
// the route is deep.
func modMxLight(i int) {
	if i < 0 || i >= len(modMx.rows) {
		return
	}
	r := &modMx.rows[i]
	id := r.col.id
	m := pmod.params[id]
	if len(r.lit) != len(r.pins) {
		r.lit = make([]string, len(r.pins))
		for j := range r.lit {
			r.lit[j] = "?" // never lit: written the first time
		}
	}
	for j, pin := range r.pins {
		on := id != "" && m.level != 0 && m.channel == modChannels[j].name
		op := ""
		if on {
			d := float64(m.level)
			if d < 0 {
				d = -d
			}
			op = strconv.FormatFloat(min(1, 0.45+0.55*d), 'f', 2, 64)
		}
		if r.lit[j] == op {
			continue
		}
		r.lit[j] = op
		pin.Get("classList").Call("toggle", "on", on)
		pin.Get("style").Set("opacity", op)
	}
	modMxMark(id, m)
}

// modSrcLabel is a route's source as the matrix's heads name it: its group
// and its column, "HEAD z" rather than a z that could be the rack's.
func modSrcLabel(name string) string {
	for _, c := range modChannels {
		if c.name == name {
			return strings.ToUpper(c.group) + " " + c.key
		}
	}
	return name
}

// modMxMark says on the control route id moves that it is routed: its cell
// outlined (.routed) and its tooltip naming the route (mod-routed). Its knob
// reads its setting, since a route only lends the model a value for a frame,
// so without it nothing on the control told it from one nobody had routed.
func modMxMark(id string, m paramMod) {
	if id == "" {
		return
	}
	cid := id
	for _, vt := range viewModTargets {
		if vt.id == id {
			cid = vt.anchor
		}
	}
	var cells []js.Value
	add := func(c js.Value) {
		for _, have := range cells {
			if have.Equal(c) {
				return
			}
		}
		cells = append(cells, c)
	}
	if el := dom.Doc.Call("getElementById", cid); el.Truthy() {
		if c := el.Call("closest", "[data-param], .pcell"); c.Truthy() {
			add(c)
		}
	}
	all := dom.Doc.Call("querySelectorAll", `[data-param="`+cid+`"]`)
	for i := range all.Length() {
		add(all.Index(i))
	}
	on := m.channel != "" && m.level != 0
	note := ""
	if on {
		src, shape := modSrcLabel(m.channel), "push"
		for _, s := range ModShapes {
			if s.Value == m.shape {
				shape = s.Label
			}
		}
		note = docf("mod-routed", "src", src, "depth", strconv.FormatFloat(float64(m.level), 'f', 2, 32), "shape", shape)
	}
	for _, c := range cells {
		c.Get("classList").Call("toggle", "routed", on)
		// The tooltip as it was before the route, kept to put back.
		ds := c.Get("dataset")
		base := ds.Get("tipBase")
		if !base.Truthy() {
			if !on {
				continue
			}
			base = c.Get("title")
			ds.Set("tipBase", base)
		}
		if on {
			c.Set("title", base.String()+"\n\n"+note)
		} else {
			c.Set("title", base)
			c.Call("removeAttribute", "data-tip-base")
		}
	}
}
