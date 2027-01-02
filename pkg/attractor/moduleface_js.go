//go:build js && wasm && !canvasonly

package attractor

import (
	"cmp"
	"slices"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/rackspec"
)

// The modules the page builds from their descriptors (module.go): the element,
// its cells, and its screen with the switches and the presses under it.

// modulePage is what the page does for a module beside showing what its
// descriptor says. Its functions are by control.
type modulePage struct {
	// turned has a knob's value after the engine's number has it (synth.Field),
	// and picked a selector's, which it is also given as the module is built.
	turned   map[string]func(float64)
	picked   map[string]func(string)
	switched map[string]func(bool)
	pressed  map[string]func()
	// dressed adds to a selector's cell. What it answers, if anything, is done
	// once the selector works.
	dressed map[string]func(cell, top, sel js.Value) func()
	// screened is given the module's screen as it is built.
	screened func(screen js.Value)
	// face builds a module that is more than its cells and its screen.
	face func(p modulePage, m *RackModule, mod js.Value)
	// frame runs every frame, before the meters and the instruments.
	frame func()
	// trios are the buttons of a cell that are not its kind's.
	trios map[string]trioProgram
	// built runs once the module is whole.
	built func()
}

// moduleFrames are the built modules' frames, in rack order.
var moduleFrames []func()

// modulesBuild builds those of the page's own that rackModules has after the module
// by the key after, up to until or, with none, to its end, in parent before before.
func modulesBuild(after, until string, parent, before js.Value) {
	pages := modulePages()
	end := len(rackModules)
	if until != "" {
		end = modulePlaces[until]
	}
	for i := modulePlaces[after] + 1; i < end; i++ {
		m := &rackModules[i]
		p, built := pages[m.ID]
		if !built {
			continue
		}
		mod := moduleElement(m)
		parent.Call("insertBefore", mod, before) // in the page first: the cells are found by id
		if p.face != nil {
			p.face(p, m, mod)
		} else {
			p.build(m, mod)
		}
		if p.built != nil {
			p.built()
		}
		if p.frame != nil {
			moduleFrames = append(moduleFrames, p.frame)
		}
	}
}

// moduleElement is m with only its header.
func moduleElement(m *RackModule) js.Value {
	cls := "sect gen-osc"
	if m.Standard {
		cls = "sect"
	}
	mod := moduleEl("div", cls, "")
	mod.Set("id", m.ID)
	hdr := moduleEl("div", "sect-hdr", doc(m.Doc))
	hdr.Set("textContent", m.Title)
	mod.Call("appendChild", hdr)
	return mod
}

// moduleEl is a new element of class cls with the tooltip help.
func moduleEl(tag, cls, help string) js.Value {
	e := dom.Doc.Call("createElement", tag)
	e.Set("className", cls)
	if help != "" {
		e.Set("title", help)
	}
	return e
}

// moduleAppend is a new div of class cls at the end of parent.
func moduleAppend(parent js.Value, cls string) js.Value {
	e := moduleEl("div", cls, "")
	parent.Call("appendChild", e)
	return e
}

// moduleColumns has mod hold more than one block side by side, and is what they
// go in.
func moduleColumns(mod js.Value) js.Value {
	mod.Get("classList").Call("add", "keys-sect")
	return moduleAppend(mod, "row keysflex")
}

// moduleHolder is a place in mod for the switches behind its presses, out of
// sight.
func moduleHolder(mod js.Value) js.Value {
	holder := moduleEl("span", "", "")
	holder.Set("hidden", true)
	mod.Call("appendChild", holder)
	return holder
}

// build puts m's cells and its screen in mod.
func (p modulePage) build(m *RackModule, mod js.Value) {
	if m.Standard {
		p.standard(m, mod)
		return
	}
	if m.Screen.ID == "" {
		p.row(mod, m)
		p.switchesWire(m)
		return
	}
	var holder js.Value
	if len(m.Presses) > 0 {
		holder = moduleHolder(mod)
	}
	columns := moduleColumns(mod)
	p.cells(moduleAppend(columns, "vmrow"), m.Cells[:m.Screen.After])
	cls := "screen-body"
	if m.Screen.Class != "" {
		cls += " " + m.Screen.Class
	}
	body := moduleAppend(columns, cls)
	screen := moduleEl("canvas", "screen-face", doc(m.Screen.ID))
	screen.Set("id", m.Screen.ID)
	body.Call("appendChild", screen)
	if p.screened != nil {
		p.screened(screen)
	}
	under := moduleAppend(body, "screen-under")
	for _, s := range m.Switches {
		under.Call("appendChild", moduleSwitchLabel(s))
	}
	for _, b := range m.Presses {
		under.Call("appendChild", modulePressLabel(pressButton(holder, b.ID, "pushbtn", doc(b.ID), p.pressed[b.ID]), b.Label))
	}
	if rest := m.Cells[m.Screen.After:]; len(rest) > 0 {
		p.cells(moduleAppend(columns, "vmrow"), rest)
	}
	p.switchesWire(m)
}

// row puts m's cells in mod, with those of its switches that have one.
func (p modulePage) row(mod js.Value, m *RackModule) {
	row, cells := moduleAppend(mod, "row vmrow"), m.Cells
	for place := 1; place <= len(m.Cells)+len(m.Switches); place++ {
		if i := slices.IndexFunc(m.Switches, func(s ModuleSwitch) bool { return s.Cell == place }); i >= 0 {
			label := moduleSwitchLabel(m.Switches[i])
			label.Get("style").Set("cursor", "pointer")
			cell := moduleEl("span", "pcell axcol vmcell", "")
			cell.Call("appendChild", label)
			row.Call("appendChild", cell)
		} else if len(cells) > 0 {
			p.cells(row, cells[:1])
			cells = cells[1:]
		}
	}
	// A place left at the foot of the last column says that it is one.
	for place := len(m.Cells) + len(m.Switches); place%rackspec.RowsPerPanel() != 0; place++ {
		row.Call("appendChild", moduleEl("div", unitPlaceCls, doc("empty-place-control")))
	}
}

// standard puts m's cells in mod as standard cells, three to a column or in a row
// under its screens, and out of sight the switches that are only names.
func (p modulePage) standard(m *RackModule, mod js.Value) {
	grid := moduleAppend(mod, "punit-grid modgrid")
	at := 1
	for _, s := range m.Screens {
		place := moduleAppend(grid, "screen-place")
		place.Get("style").Set("gridColumn", strconv.Itoa(at)+" / span "+strconv.Itoa(s.wide()))
		at += s.wide()
		screen := moduleEl("canvas", "screen-face", doc(s.ID))
		screen.Set("id", s.ID)
		place.Call("appendChild", screen)
	}
	for i := range m.Cells {
		cell := p.standardCell(grid, &m.Cells[i])
		if len(m.Screens) > 0 {
			cell.Get("style").Set("gridArea", strconv.Itoa(moduleRows)+" / "+strconv.Itoa(1+i))
		}
		for n, edge := range m.cellEdges(i) {
			cell.Call("insertBefore", moduleEl("i", "cell-edge "+edge, ""), cell.Get("children").Index(n))
		}
	}
	holder := moduleHolder(mod)
	if len(m.Presses) > 0 {
		buttons := moduleAppend(grid, "mutate-btns")
		buttons.Get("style").Set("gridArea", strconv.Itoa(moduleRows)+" / "+strconv.Itoa(1+len(m.Cells)))
		for _, b := range m.Presses {
			buttons.Call("appendChild", modulePressLabel(pressButton(holder, b.ID, "pushbtn", doc(b.ID), p.pressed[b.ID]), b.Label))
		}
	}
	for _, s := range m.Switches {
		in := moduleEl("input", "sw", doc(cmp.Or(s.Doc, s.ID)))
		in.Set("type", "checkbox")
		in.Set("id", s.ID)
		holder.Call("appendChild", in)
	}
	p.switchesWire(m)
	wireTrios()
	syncTriosIn(grid, ".trio")
}

// standardCell puts the standard cell for d in grid.
func (p modulePage) standardCell(grid js.Value, d *ControlDesc) (cell js.Value) {
	cell = moduleEl("div", "punit", d.help())
	cell.Call("setAttribute", "data-param", d.ID)
	cell.Call("setAttribute", "data-stops", "") // the effects take no more than the range
	top := moduleAppend(cell, "punit-top")
	label := moduleEl("span", "u-lbl", "")
	label.Set("textContent", d.Label)
	top.Call("appendChild", label)
	grid.Call("appendChild", cell)
	var control js.Value
	if d.IsSelect {
		control, _ = d.selectorParts()
		control.Set("value", d.SelectDef)
		cell.Call("appendChild", control)
	} else {
		var readout js.Value
		control, readout = d.knobParts()
		readout.Get("classList").Call("add", "u-val")
		top.Call("appendChild", readout)
		cell.Call("appendChild", control)
		if d.OffApart {
			switchPots[d.ID] = switchPot{off: d.Min, low: d.Lowest()}
		}
		cell.Call("appendChild", makeKnob(control, readout, AngleRate(d.ID) == "", false, true))
	}
	rst := moduleEl("button", "rst", docf("reset", "label", d.Label))
	rst.Set("id", "rst-"+d.ID)
	rst.Set("textContent", "↺")
	cell.Call("appendChild", rst)
	p.adopt(d, d.ID)
	if AngleRate(d.ID) != "" {
		angleCell(cell, control)
		rate, shown := d.Inner.knobParts()
		shown.Get("classList").Call("add", "u-step")
		small := rateRow(cell, d.Inner, rate, shown)
		small.Call("appendChild", rate)
		small.Call("setAttribute", "data-ctl-part", "")
		p.adopt(d.Inner, d.ID)
	} else {
		withStepField(cell)
	}
	if EffectLead(d.ID) {
		trioPrograms[d.ID] = effectTrio(d)
	} else if own, ok := p.trios[d.ID]; ok {
		trioPrograms[d.ID] = own
	} else if d.IsSelect {
		trioPrograms[d.ID] = selectorTrio(d.ID, "trio.effect-list")
	} else {
		trioPrograms[d.ID] = trioNone
	}
	standardCell(cell)
	if d.Inner != nil && d.Inner.IsSelect {
		small := smallSelectorOf(d.Inner)
		knob := small.mount(cell)
		knob.Call("appendChild", small.sel)
		knob.Call("setAttribute", "data-ctl-part", "")
		p.adopt(d.Inner, d.Inner.ID)
	}
	return cell
}

// switchesWire has m's switches do what they do.
func (p modulePage) switchesWire(m *RackModule) {
	for _, s := range m.Switches {
		wireSwitch(s.ID, p.switched[s.ID])
	}
}

// moduleSwitchLabel is switch s with its name after it.
func moduleSwitchLabel(s ModuleSwitch) js.Value {
	label := moduleEl("label", "grp", doc(cmp.Or(s.Doc, s.ID)))
	in := moduleEl("input", "sw", "")
	in.Set("type", "checkbox")
	in.Set("id", s.ID)
	label.Call("appendChild", in)
	label.Call("appendChild", dom.Doc.Call("createTextNode", " "+s.Label))
	return label
}

// modulePressLabel is button with label under it.
func modulePressLabel(button js.Value, label string) js.Value {
	grp := moduleEl("span", "grp btn-row", "")
	grp.Call("appendChild", button)
	name := moduleEl("span", "btn-lbl", "")
	name.Set("textContent", label)
	grp.Call("appendChild", name)
	return grp
}

// cells builds a cell for each of ds in row.
func (p modulePage) cells(row js.Value, ds []ControlDesc) {
	for i := range ds {
		switch d := &ds[i]; {
		case d.IsSelect && d.Inner != nil:
			p.selectorPairCell(row, d)
		case d.IsSelect:
			p.selectorCell(row, d)
		case d.Inner != nil:
			p.knobPairCell(row, d)
		default:
			p.knobCell(row, d)
		}
	}
}

// help is the control's entry in the manual.
func (d *ControlDesc) help() string { return docf(cmp.Or(d.Doc, d.ID), d.DocWords...) }

// optionHelp is the entry of its position o.
func (d *ControlDesc) optionHelp(o ControlOption) string {
	return docf(cmp.Or(o.Doc, cmp.Or(d.Doc, d.ID)+"="+o.Value), o.DocWords...)
}

// moduleCell is a standard cell for d in row: its label, a place for the knob,
// and its reset.
func moduleCell(row js.Value, d *ControlDesc) (cell, top, stack js.Value) {
	cell = moduleEl("span", "pcell axcol vmcell gen-cell", d.help())
	top = moduleEl("span", "punit-top", "")
	label := moduleEl("span", "plabel", "")
	label.Set("textContent", d.Label)
	top.Call("appendChild", label)
	cell.Call("appendChild", top)
	bay := moduleEl("span", "grp vmbay", "")
	stack = dom.Doc.Call("createElement", "span")
	bay.Call("appendChild", stack)
	cell.Call("appendChild", bay)
	rst := moduleEl("button", "rst", docf("reset", "label", d.Label))
	rst.Set("id", "rst-"+d.ID)
	rst.Set("textContent", "↺")
	cell.Call("appendChild", rst)
	row.Call("appendChild", cell)
	return cell, top, stack
}

// knobCell is a knob's cell: readout, knob with its scale, reset.
func (p modulePage) knobCell(row js.Value, d *ControlDesc) {
	cell, top, stack := moduleCell(row, d)
	sl, led := d.knobParts()
	top.Call("appendChild", led)
	cell.Call("insertBefore", sl, top.Get("nextSibling"))
	stack.Call("appendChild", makeKnob(sl, led, true, false, true))
	p.adopt(d, d.ID)
}

// cellUnderRow is the lower row of a cell with a second knob on its shaft, control
// id: its readout shown under the one over the knob, its label up the cell's side
// as the cell's own is down it, and a ↺ that puts back id alone.
func cellUnderRow(id, label string, shown js.Value) js.Value {
	row := moduleEl("span", "cell-under", "")
	name := moduleEl("span", symClass("plabel", labelIsSym(label)), "")
	name.Set("textContent", label)
	rst := moduleEl("button", "rst rst-under", docf("reset-under", "label", label))
	rst.Set("id", "rst-"+id)
	rst.Set("textContent", "↺")
	resetsNote(rst, id)
	dom.On(rst, "click", func(js.Value, []js.Value) any {
		controlHome(dom.Doc.Call("getElementById", id))
		return nil
	})
	row.Call("append", name, shown, rst)
	return row
}

// knobPairCell is the cell of two knobs on one shaft, the outer's value over it
// and the inner's under it. The cell's reset does both, and the inner's own the
// inner alone. The inner may be a selector.
func (p modulePage) knobPairCell(row js.Value, d *ControlDesc) {
	cell, top, stack := moduleCell(row, d)
	outer, outerLED := d.knobParts()
	top.Call("appendChild", outerLED)
	cell.Call("insertBefore", outer, top.Get("nextSibling"))
	knob := makeKnob(outer, outerLED, false, false, true)
	knob.Get("classList").Call("add", "syn-pair")
	var small, shown js.Value
	if d.Inner.IsSelect {
		inner, _ := d.Inner.selectorParts()
		inner.Set("value", d.Inner.SelectDef)
		cell.Call("appendChild", inner)
		wrap := selectorKnobReadout(inner)
		small, shown = wrap.Get("firstChild").Get("firstChild"), wrap.Get("lastChild")
		small.Get("classList").Call("remove", "knob-ring")
	} else {
		inner, led := d.Inner.knobParts()
		small, shown = makeKnob(inner, led, true, false, false), led
		// The inner knob is its range's part, as Fore is Zoom's (main.go).
		small.Call("appendChild", inner)
		small.Call("setAttribute", "data-ctl-part", "")
	}
	small.Get("classList").Call("add", "knob-inner")
	knob.Call("appendChild", small)
	stack.Call("appendChild", knob)
	cell.Call("appendChild", cellUnderRow(d.Inner.ID, d.Inner.Label, shown))
	p.adopt(d, d.ID)
	p.adopt(d.Inner, d.ID)
}

// knobParts are a knob's hidden range, and its readout.
func (d *ControlDesc) knobParts() (sl, led js.Value) {
	led = moduleEl("input", "numin", d.help())
	led.Set("type", "number")
	led.Set("id", d.ID+"-led")
	sl = dom.Doc.Call("createElement", "input")
	sl.Set("type", "range")
	sl.Set("id", d.ID)
	for _, a := range [][2]any{{"min", d.Min}, {"max", d.Max}, {"step", d.Step}, {"value", d.Def}} {
		sl.Call("setAttribute", a[0], a[1])
	}
	sl.Set("title", d.help())
	sl.Get("style").Set("display", "none")
	return sl, led
}

// selectorCell is a selector's cell: a ring of printed positions, or a knob
// with the setting's name on a display.
func (p modulePage) selectorCell(row js.Value, d *ControlDesc) {
	cell, top, stack := moduleCell(row, d)
	sel, texts := d.selectorParts()
	var after func()
	if dress := p.dressed[d.ID]; dress != nil {
		after = dress(cell, top, sel)
	}
	sel.Set("value", d.SelectDef)
	cell.Call("appendChild", sel)
	if d.OptionShown {
		stack.Call("appendChild", selectorKnobReadout(sel))
	} else {
		stack.Call("appendChild", singleSelectorKnob(sel, texts))
	}
	p.adopt(d, d.ID)
	if after != nil {
		after()
	}
}

// selectorPairCell is the cell of two selectors on one shaft: the outer's positions
// printed round it, the inner's on a display under it, and resets as knobPairCell's.
func (p modulePage) selectorPairCell(row js.Value, d *ControlDesc) {
	cell, _, stack := moduleCell(row, d)
	outer, texts := d.selectorParts()
	inner, _ := d.Inner.selectorParts()
	outer.Set("value", d.SelectDef)
	inner.Set("value", d.Inner.SelectDef)
	cell.Call("appendChild", outer)
	cell.Call("appendChild", inner)
	wrap := selectorKnobReadout(inner)
	knob, shown := wrap.Get("firstChild").Get("firstChild"), wrap.Get("lastChild")
	knob.Get("classList").Call("remove", "knob-ring")
	rings := stackKnobs(selk.makeSelectorKnob(outer), knob)
	addSelectorLabels(rings, texts, outer)
	stack.Call("appendChild", rings)
	cell.Call("appendChild", cellUnderRow(d.Inner.ID, d.Inner.Label, shown))
	p.adopt(d, d.ID)
	p.adopt(d.Inner, d.ID)
}

// selectorParts are a selector's hidden select, and its positions as printed.
func (d *ControlDesc) selectorParts() (sel js.Value, texts []string) {
	sel = dom.Doc.Call("createElement", "select")
	sel.Set("id", d.ID)
	sel.Set("title", d.help())
	sel.Get("style").Set("display", "none")
	for _, o := range d.Options {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", o.Value)
		opt.Set("textContent", o.Text)
		opt.Set("title", d.optionHelp(o))
		sel.Call("appendChild", opt)
		texts = append(texts, o.Text)
	}
	return sel, texts
}

// adopt wires control d, which the reset of cell resets.
func (p modulePage) adopt(d *ControlDesc, cell string) {
	c := *d
	c.ResetID = "rst-" + cell
	if EffectLead(c.ID) {
		c.ResetExtra = func() { effects.panel.Forget(c.ID) }
	}
	if c.IsSelect {
		c.SelectApply = p.picked[c.ID]
		c.SelectApply(c.SelectDef)
		adoptDescControl(c)
		return
	}
	c.LEDID, c.Apply = c.ID+"-led", p.turned[c.ID]
	if number := synth.Field(c.ID); number != nil {
		*number = c.Def
		then := c.Apply
		c.Apply = func(v float64) {
			*number = v
			if then != nil {
				then(v)
			}
		}
	}
	adoptDescControl(c)
}
