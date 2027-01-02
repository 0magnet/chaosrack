//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The page's half of the bank's pages (bankpages.go). The cells of every page stand in
// the bank's grid, and those of the page that is up are shown.

// bankPager shows them.
type bankPager struct {
	grid js.Value
	name js.Value       // the display of the MODEL cell's name
	own  map[string]int // how many positions each model's own cells take
	runs []bankPagerRun

	model       string
	page, count int
	built       bool // the TV's cells are there
	alone       bool // the bank is an input's (InputAlone)
	arena       []js.Func
	// source are the cells of SOURCE, KIND and TUNE, and pose the Inside module's.
	source, pose []js.Value
	// ask is the layer whose cells the bay of it asks for, and nil for the one chosen.
	ask *struct{ inner bool }
	// inner is the second MODEL cell, in KIND's place, and layer that of LAYER, in TUNE's.
	inner innerModelCell
	layer js.Value
}

// bankPagerRun is a homed module's run (homedmods_js.go).
type bankPagerRun struct {
	key    string
	at     int
	served []string
}

var bankPaging = bankPager{own: map[string]int{}, count: 1}

// spotted puts cell at position s of the bank, and says on it which page it is of.
func (b *bankPager) spotted(cell js.Value, s BankSpot) {
	if b.alone && s.Page >= 0 {
		s.Page += InputPageShift
	}
	place := strconv.Itoa(s.Page) + "." + strconv.Itoa(s.At)
	if cell.Call("getAttribute", "data-bank-spot").String() == place {
		return
	}
	cell.Call("setAttribute", "data-bank-spot", place)
	row, col := bankCell(s.At)
	at(cell, b.grid, row, 1, col, 1)
	cell.Call("setAttribute", "data-bank-page", s.Page)
}

// plan is what model has on its pages now.
func (b *bankPager) plan(model string) (p BankPlan, runs []string) {
	if b.alone {
		model = modelVideo.Key
	}
	posed := BankPosed(model)
	p = BankPlan{Own: max(b.own[model]-posed, 0), Posed: posed, Sourced: BankSourced(model), InsideLive: video.band == videodeck.BandModel, InsideLayer: insides.layer == InsideLayerInner}
	if b.alone {
		p.Own = 0
	}
	if b.ask != nil {
		p.InsideLayer = b.ask.inner
	}
	if p.Sourced {
		p.Inside = len(insides.own.placed)
	}
	for _, r := range b.runs {
		if m := homedModuleOf(r.key); m != nil && slices.Contains(r.served, model) {
			p.Runs = append(p.Runs, BankRun{At: r.at, Size: len(homedCells[r.key]), InPlay: m.applies(run.selectedMode)})
			if r.key == "spectro" && isSpectroSurface(model) { // they are all it has
				p.Runs[len(p.Runs)-1].At = p.Own
			}
			runs = append(runs, r.key)
		}
	}
	return p, runs
}

// sync shows the page that is up of model's, after bankShow has shown its cells.
func (b *bankPager) sync(model string) {
	if !b.grid.Truthy() {
		return
	}
	layerViewShow()
	alone := InputAlone(model, inputs.at) && b.ask == nil
	sourced := BankSourced(model) || alone
	if sourced && !b.built && video.face.Truthy() {
		b.build()
	}
	if model != b.model || alone != b.alone {
		b.model, b.alone, b.page = model, alone, 0
	}
	plan, runs := b.plan(model)
	pages := plan.Pages()
	b.count = pages.Count
	b.page = min(b.page, b.count-1)

	extra := js.Global().Get("Array").New()
	if sourced && b.built {
		if len(pages.Own) > 0 { // all of them are of one layer
			own := b.grid.Call("querySelectorAll", `.bankcell[data-bank="`+model+`"]:not([data-bank-spot])`)
			for i := range own.Length() {
				own.Index(i).Call("setAttribute", "data-bank-page", pages.Own[0].Page)
			}
		}
		for i, s := range pages.Source {
			b.spotted(b.source[i], s)
			cell := b.source[i]
			if other, ok := map[string]js.Value{BankKind: b.inner.cell, BankTune: b.layer}[BankSourceControls[i]]; ok {
				b.spotted(other, s)
				if plan.InsideLive {
					cell = other
				}
			}
			extra.Call("push", cell)
			b.source[i].Get("classList").Call("toggle", "dormant", !BankSourceUses(video.band, BankSourceControls[i]))
		}
		for i, s := range pages.Pose {
			cell := b.pose[i]
			if BankPoseControls[i] == RuttColor {
				if cell = b.ownCell(model, RuttColor); !cell.Truthy() {
					continue
				}
			}
			b.spotted(cell, s)
			cell.Get("classList").Call("toggle", "dormant", !plan.InsideLive)
			extra.Call("push", cell)
		}
		for i, s := range pages.Inside {
			b.spotted(insides.own.placed[i], s)
			insides.own.placed[i].Get("classList").Call("toggle", "dormant", !plan.InsideLive)
			extra.Call("push", insides.own.placed[i])
		}
	}
	for i, spots := range pages.Runs {
		for k, c := range homedCells[runs[i]] {
			b.spotted(c, spots[k])
		}
	}
	spots := make([]any, 0, BankPagePositions+1)
	for at := range BankPagePositions {
		row, col := bankCell(at)
		spots = append(spots, row*100+col)
	}
	if sourced { // the knob there is the outer layer's
		row, col := bankCell(BankHeadSpot)
		spots = append(spots, row*100+col)
	}
	page := b.page
	if alone {
		page += InputPageShift
	}
	fastDOM().Call("bankPage", b.grid, page, spots, extra, sourced || b.count > 1 || isSpectroSurface(model),
		"Unassigned — "+modeLabel(model)+" has no control in this position.")
	if b.name.Truthy() && b.ask == nil {
		setDotText(b.name, BankPageName(b.page, b.count))
	}
}

// asked has show put page of a layer's cells up, for its own bay (layerbays_js.go), and
// says how many pages it has. The page that is up is as it was after.
func (b *bankPager) asked(inner bool, page int, show func()) (pages int) {
	was := b.page
	b.ask, b.page = &struct{ inner bool }{inner}, page
	show()
	pages = b.count
	b.ask, b.page = nil, was
	return pages
}

// ownCell is the cell of model's own knob id, or null where model has no such.
func (b *bankPager) ownCell(model, id string) js.Value {
	return b.grid.Call("querySelector", `.bankcell[data-bank="`+model+`"][data-param="`+id+`"]`)
}

// follow shows the bank again after something that says what is on its pages has changed.
func (b *bankPager) follow() {
	if b.grid.Truthy() && (BankSourced(b.model) || b.alone || b.count > 1) {
		syncBankCells()
	}
}

// turn puts the next page up, and after the last the first.
func (b *bankPager) turn() {
	if b.count < 2 {
		return
	}
	b.page = (b.page + 1) % b.count
	syncBankCells()
}

// show turns to the page that has the control id, and says at which address it then
// is, or "" where nothing was turned.
func (b *bankPager) show(id string) (address string) {
	if !b.grid.Truthy() {
		return ""
	}
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() {
		return ""
	}
	cell := el.Call("closest", "[data-bank-page]")
	if !cell.Truthy() || !b.grid.Call("contains", cell).Bool() {
		return ""
	}
	if cell.Call("getAttribute", "data-bank-page").String() == strconv.Itoa(BankNoPage) { // of the other layer
		if !insides.on {
			return ""
		}
		layer := InsideLayerInner
		if insides.innerKnobs() {
			layer = InsideLayerOuter
		}
		setSelect(InsideLayer, layer)
		address = b.addressOf(el)
	}
	page, err := strconv.Atoi(cell.Call("getAttribute", "data-bank-page").String())
	switch {
	case !b.alone || page < 0:
	case page >= InputPageShift:
		page -= InputPageShift
	default: // the scene's
		setSelect(InputSelect, InputScene)
		address = b.addressOf(el)
	}
	if err != nil || page == b.page || page < 0 || page >= b.count {
		return address
	}
	b.page = page
	syncBankCells()
	return b.addressOf(el)
}

// addressOf is the address of the cell that has el, as the rack now stands.
func (b *bankPager) addressOf(el js.Value) string {
	designate()
	if at := el.Call("closest", "[data-loc]"); at.Truthy() {
		return at.Call("getAttribute", "data-loc").String()
	}
	return ""
}

// pageTurn is the program of the 0 button of a MODEL cell: it turns the page, is lit
// while a page after the first is up, and is dead where there is one.
func pageTurn(p trioProgram, step func(dir int)) trioProgram {
	p.press = func(i int) {
		if i == 1 {
			bankPaging.turn()
			return
		}
		step(1 - i)
	}
	p.lits = func() []bool { return []bool{false, bankPaging.page > 0, false} }
	p.idle = func(i int) bool { return i == 1 && bankPaging.count < 2 }
	return p
}

// homedModuleOf is the homed module by its key, or nil.
func homedModuleOf(key string) *homedModule {
	i := slices.IndexFunc(homedModules, func(m homedModule) bool { return m.key == key })
	if i < 0 {
		return nil
	}
	return &homedModules[i]
}

// build makes the cells of the TV's knobs. Each is a face of the control the TV has: it
// has no id, turns that control, and follows it.
func (b *bankPager) build() {
	b.built = true
	b.arena = nil
	dom.RebuildInto(&b.arena, func() {
		optioned := func(sel js.Value) func() string {
			return func() string {
				if o := sel.Get("selectedOptions"); o.Truthy() && o.Length() > 0 {
					return displayText(o.Index(0).Get("textContent").String())
				}
				return ""
			}
		}
		for _, id := range BankSourceControls {
			sel := dom.Doc.Call("getElementById", id)
			name, label := optioned(sel), "source"
			switch id {
			case BankKind:
				label = "kind"
			case BankTune:
				label, name = "tune", video.tuneReadout
			}
			b.source = append(b.source, b.selectorFace(sel, label, name))
		}
		b.inner.build(b.grid)
		layer := dom.Doc.Call("getElementById", InsideLayer)
		b.layer = b.selectorFace(layer, "layer", optioned(layer))
		for _, id := range BankPoseControls {
			d := moduleInside.control(id)
			if d == nil {
				b.pose = append(b.pose, js.Null())
				continue
			}
			if d.IsSelect {
				sel := dom.Doc.Call("getElementById", id)
				b.pose = append(b.pose, b.selectorFace(sel, d.Label, optioned(sel)))
				continue
			}
			b.pose = append(b.pose, b.knobFace(d))
		}
	})
	wireTrios()
}

// face is the start of a cell for the control el, whose own cell it explains itself as.
func (b *bankPager) face(el js.Value, label string) (cell, top js.Value) {
	cell = moduleEl("div", "punit bankextra", "")
	if of := el.Call("closest", ".punit"); of.Truthy() {
		cell.Set("title", of.Get("title"))
	}
	cell.Call("setAttribute", "data-param", el.Get("id"))
	cell.Call("setAttribute", "data-face", el.Get("id"))
	top = moduleAppend(cell, "punit-top")
	l := moduleEl("span", "u-lbl", "")
	l.Set("textContent", label)
	top.Call("appendChild", l)
	b.grid.Call("appendChild", cell)
	return cell, top
}

// faceReset gives cell the reset of control id, which presses the one that is there.
func faceReset(cell js.Value, id string) {
	of := dom.Doc.Call("getElementById", "rst-"+id)
	rst := moduleEl("button", "rst", "")
	rst.Set("title", of.Get("title"))
	rst.Set("textContent", "↺")
	resetsNote(rst, id)
	dom.On(rst, "click", func(js.Value, []js.Value) any {
		of.Call("click")
		return nil
	})
	cell.Call("appendChild", rst)
}

// selectorFace is a cell for selector sel, whose setting name says.
func (b *bankPager) selectorFace(sel js.Value, label string, name func() string) js.Value {
	cell, _ := b.face(sel, label)
	mirror := dom.Doc.Call("createElement", "select")
	mirror.Set("title", sel.Get("title"))
	mirror.Get("style").Set("display", "none")
	copied := func() {
		if list := sel.Get("innerHTML"); !mirror.Get("innerHTML").Equal(list) {
			mirror.Set("innerHTML", list)
		}
		mirror.Set("selectedIndex", sel.Get("selectedIndex"))
	}
	copied()
	holder := moduleAppend(cell, "knobhold")
	cell.Call("appendChild", mirror)
	selectorReadoutBy(holder, mirror, name)
	following := false
	onShown(sel, "bankface", func() {
		copied()
		following = true
		dom.Fire(mirror, "change")
		following = false
	})
	dom.On(mirror, "change", func(js.Value, []js.Value) any {
		if !following {
			sel.Set("selectedIndex", mirror.Get("selectedIndex"))
			dom.Fire(sel, "change")
		}
		return nil
	})
	faceReset(cell, sel.Get("id").String())
	standardCell(cell)
	return cell
}

// knobFace is a cell for knob d of the Inside module.
func (b *bankPager) knobFace(d *ControlDesc) js.Value {
	slider := dom.Doc.Call("getElementById", d.ID)
	shown := dom.Doc.Call("getElementById", d.ID+"-led")
	of := slider.Call("closest", ".punit")
	cell, top := b.face(slider, d.Label)
	cell.Call("setAttribute", "data-stops", "")
	readout := moduleEl("input", "numin u-val", d.help())
	readout.Set("type", "text")
	readout.Set("inputmode", "decimal")
	readout.Set("value", shown.Get("value"))
	top.Call("appendChild", readout)
	faceReads(slider, shown, readout)
	wheelNudge(readout, slider, d.Step, d.Min, d.Max)

	first := knobRefresh[d.ID]
	cell.Call("appendChild", makeKnob(slider, js.Undefined(), AngleRate(d.ID) == "", false, true))
	second := knobRefresh[d.ID]
	knobRefresh[d.ID] = func() {
		if first != nil {
			first()
		}
		second()
	}
	faceReset(cell, d.ID)
	if AngleRate(d.ID) != "" {
		angleCell(cell, slider)
		rate, led := dom.Doc.Call("getElementById", d.Inner.ID), dom.Doc.Call("getElementById", d.Inner.ID+"-led")
		said := moduleEl("input", "numin u-step", d.Inner.help())
		said.Set("type", "text")
		said.Set("inputmode", "decimal")
		said.Set("value", led.Get("value"))
		faceReads(rate, led, said)
		wheelNudge(said, rate, d.Inner.Step, d.Inner.Min, d.Inner.Max)
		rateRow(cell, d.Inner, rate, said)
		angleFaces[d.ID] = append(angleFaces[d.ID], readout)
		standardCell(cell)
		return cell
	}
	cell.Call("appendChild", buildStepField(slider, d.Label))
	if theirs := of.Call("querySelector", ".u-step"); theirs.Truthy() {
		stepsJoin(theirs, cell.Call("querySelector", ".u-step"))
	}
	standardCell(cell)
	return cell
}

// faceReads has readout say what shown does of slider, and take what is typed in it.
func faceReads(slider, shown, readout js.Value) {
	dom.On(slider, "input", func(js.Value, []js.Value) any {
		readout.Set("value", shown.Get("value"))
		return nil
	})
	dom.On(readout, "change", func(js.Value, []js.Value) any {
		shown.Set("value", readout.Get("value"))
		dom.Fire(shown, "change")
		return nil
	})
}

// stepsJoin has two step readouts of one knob say the same.
func stepsJoin(a, b js.Value) {
	joining := false
	join := func(from, to js.Value) {
		dom.On(from, "input", func(js.Value, []js.Value) any {
			if !joining {
				joining = true
				to.Set("value", from.Get("value"))
				dom.Fire(to, "input")
				joining = false
			}
			return nil
		})
	}
	join(a, b)
	join(b, a)
}

// innerModelCell is the second MODEL cell, which picks the model that is the picture as
// the first does the one on the screen. It turns the TV's KIND and TUNE, and follows
// them.
type innerModelCell struct {
	cell, category, sel, list js.Value
	last                      map[string]string // each category's model that was on last
	filled                    string            // the category whose models sel has
	following                 bool
}

// The ids of its selectors, which are no controls of the rack: KIND and TUNE are.
const (
	innerModelID     = "bank-inside"
	innerCategoryID  = BankInside
	innerModelListID = innerModelID + "-all"
)

func (c *innerModelCell) build(grid js.Value) {
	c.last = map[string]string{}
	c.cell = moduleEl("div", "punit catcell bankextra", doc("bank-inside-cell"))
	c.cell.Call("setAttribute", "data-no-drag", "")
	c.cell.Call("setAttribute", "data-param", innerCategoryID)
	top := moduleAppend(c.cell, "punit-top")
	label := moduleEl("span", "u-lbl", "")
	label.Set("textContent", "inside")
	top.Call("appendChild", label)
	hidden := func(id, help string) js.Value {
		sel := moduleEl("select", "", help)
		sel.Set("id", id)
		sel.Get("style").Set("display", "none")
		return sel
	}
	c.category = hidden(innerCategoryID, doc("bank-inside-category"))
	c.category.Call("setAttribute", "data-endless", "")
	c.sel = hidden(innerModelID, doc("bank-inside-model"))
	c.list = hidden(innerModelListID, doc("bank-inside-all"))
	var names []string
	for _, g := range InsideGroups {
		optionAdd(c.category, g.Label, g.Label)
		names = append(names, categoryDisplayName(g.Label))
		under := dom.Doc.Call("createElement", "optgroup")
		under.Set("label", g.Label)
		for _, m := range g.Models {
			optionAdd(under, m, modeLabel(m))
		}
		c.list.Call("appendChild", under)
	}
	settingNames[innerCategoryID] = names
	grid.Call("appendChild", c.cell)
	c.follow()

	step := func(dir int) { selStep(c.sel, dir, false) }
	trioPrograms[innerCategoryID] = pageTurn(trioProgram{
		help: []string{doc("trio.bank-inside=0"), doc("trio.bay-model=1"), doc("trio.bank-inside=2")},
	}, step)
	c.cell.Call("appendChild", c.category)
	turn := func() smallKnobTurn { return optionTurn{c.sel} }
	knobShafts[innerCategoryID] = knobShaft{sel: c.sel, list: c.list, help: doc("bank-inside-knob"), turn: turn}
	resetButton(c.cell, c.list, "model", func() { c.choose(InsideGroups[0].Models[0]) })
	bankPosition(c.cell)
	knobCapShow(c.cell, doc("bank-inside-category"))
	c.cell.Call("appendChild", c.sel)
	c.cell.Call("appendChild", c.list)
	displayTapAdd(c.cell.Call("querySelector", ".punit-top .ledpickwrap"), c.category)
	smallSelector{
		sel: c.sel, list: c.list, help: doc("bank-inside-knob"), resetHelp: doc("bay-model-first"),
		reset: func() { stepSelect(innerModelID, 0) },
		turn:  turn,
	}.mount(c.cell)
	everyModelListMount(c.cell, c.list)

	onShown(video.list, "bankinside", c.follow)
	dom.On(c.category, "change", func(js.Value, []js.Value) any {
		if g := c.category.Get("value").String(); !c.following {
			m := c.last[g]
			if m == "" {
				m = InsideModels(g)[0]
			}
			c.choose(m)
		}
		return nil
	})
	for _, sel := range []js.Value{c.sel, c.list} {
		dom.On(sel, "change", func(js.Value, []js.Value) any {
			if !c.following {
				c.choose(sel.Get("value").String())
			}
			return nil
		})
	}
	selOverflow[innerModelID] = func(dir int) {
		at := c.category.Get("selectedIndex").Int()
		models := InsideGroups[(at+dir+len(InsideGroups))%len(InsideGroups)].Models
		if dir > 0 {
			c.choose(models[0])
		} else {
			c.choose(models[len(models)-1])
		}
	}
}

// choose turns KIND to model's category and TUNE to model, which is on once TUNE rests.
func (c *innerModelCell) choose(model string) {
	if video.band != videodeck.BandModel {
		return
	}
	if g := InsideCategory(model); video.kind.Get("value").String() != g {
		video.setQuietly(video.kind, g)
		video.show()
	}
	video.dial(slices.IndexFunc(video.clips(), func(v videoClip) bool { return v.url == model }))
}

// follow has the cell stand at the model TUNE does.
func (c *innerModelCell) follow() {
	model := insides.tuned()
	if model == "" || c.following {
		return
	}
	c.following = true
	defer func() { c.following = false }()
	g := InsideCategory(model)
	c.last[g] = model
	if c.filled != g {
		c.filled = g
		c.sel.Set("innerHTML", "")
		for _, m := range InsideModels(g) {
			optionAdd(c.sel, m, modeLabel(m))
		}
	}
	c.category.Set("value", g)
	c.sel.Set("value", model)
	c.list.Set("value", model)
	for _, sel := range []js.Value{c.category, c.sel, c.list} {
		dom.Fire(sel, "change")
	}
}

// tuned is the model TUNE stands at with SOURCE on MODEL, or else the one that is on.
func (n *insideRack) tuned() string {
	if video.band == videodeck.BandModel {
		if at, clips := video.list.Get("selectedIndex").Int(), video.clips(); at >= 0 && at < len(clips) {
			return clips[at].url
		}
	}
	if n.model != "" {
		return n.model
	}
	return InsideGroups[0].Models[0]
}
