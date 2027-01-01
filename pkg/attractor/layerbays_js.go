//go:build js && wasm && !canvasonly

package attractor

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The bays of the layers (layerbays.go) on the page. Every cell in them is a face of one
// that bay 1 or the View has: it turns that control and follows it.

// layerBay is one of them.
type layerBay struct {
	LayerBay
	view, bank js.Value
	row, grid  js.Value
	built      bool
	stale      bool // put away, and not shown its cells since
	wanted     bool // shown them though it is put away
	// faces are the cells it has made, each of the cell of bay 1 at the same place in
	// from. Those of the model inside go with it, and are kept apart.
	lasting, passing layerFaces
	shown            []layerBayFace
	pairs            js.Value // those, each with the one it is of, for the page's half
	page, count      int
	arena            []js.Func
}

// layerBayFace is a cell and the one it is a face of.
type layerBayFace struct{ of, cell js.Value }

type layerFaces struct {
	all   []layerBayFace
	arena []js.Func
}

func (f *layerFaces) face(of js.Value) (cell js.Value, ok bool) {
	i := slices.IndexFunc(f.all, func(o layerBayFace) bool { return o.of.Equal(of) })
	if i < 0 {
		return js.Value{}, false
	}
	return f.all[i].cell, true
}

var layerBays []*layerBay

// layerBaysMount puts their modules on the page, empty: a bay that is away costs nothing.
func layerBaysMount(parent, before js.Value) {
	if audioRack || layerBays != nil {
		return
	}
	for _, l := range LayerBays {
		b := &layerBay{LayerBay: l}
		module := func(title, help string) js.Value {
			m := moduleEl("div", "sect", "")
			hdr := moduleEl("div", "sect-hdr", doc(help))
			hdr.Set("textContent", title)
			m.Call("appendChild", hdr)
			parent.Call("insertBefore", m, before)
			return m
		}
		b.view, b.bank = module(l.View, "layer-bay-view"), module(l.Model, "layer-bay-model")
		b.row, b.grid = moduleEl("div", "row vmrow vmaxrow on-inner", ""), moduleEl("div", "punit-grid catgrid catbank", "")
		b.view.Call("appendChild", b.row)
		b.bank.Call("appendChild", b.grid)
		layerBays = append(layerBays, b)
	}
}

// layerBaysBuild fills those that are wanted, and reports whether one was empty.
func layerBaysBuild(wanted func(section string) bool) (built bool) {
	for _, b := range layerBays {
		if !b.built && wanted(b.Section) {
			b.build()
			built = true
		}
	}
	return built
}

// layerBaysReady has those that are wanted built, shown and measured.
func layerBaysReady(wanted func(section string) bool) {
	built := layerBaysBuild(wanted)
	again := built
	for _, b := range layerBays {
		b.wanted = wanted(b.Section)
		again = again || b.wanted && b.stale
	}
	if again {
		syncBankCells()
	}
	for _, b := range layerBays {
		b.wanted = false
	}
	if built {
		quantizeModuleWidths()
	}
}

// layerBaysOn reports whether the saved order e has section on the rack.
func layerBaysOn(e BayEdit) func(section string) bool {
	return func(section string) bool {
		key := section + "#0"
		return slices.Contains(e.Keys, key) && !e.Away[key]
	}
}

// layerBaysSaved is layerBaysOn of the order that is kept, which the rack does not stand
// in yet as the page opens.
func layerBaysSaved() func(section string) bool {
	v, _ := lsGet(BayOrderKey)
	return layerBaysOn(bayEditOf(bayOrderDecode(v)))
}

func (b *layerBay) build() {
	knob := dom.Doc.Call("getElementById", "knob-x")
	if !knob.Truthy() {
		return
	}
	b.built, b.count = true, 1
	for _, title := range []string{b.View, b.Model} {
		delete(moduleWidthHighWater, strings.ToLower(title)) // as they were measured empty
	}
	dom.RebuildInto(&b.arena, func() {
		layerCells(b.row, b.Layer)
		pclock.onTick(b.follow)
	})
}

// layerBaysShow has them show the cells of their layers, show being what has bay 1 show
// one, with the page of it that is asked for. Bay 1 is left on the last of them.
func layerBaysShow(model string, show func(inner bool, page int) (pages int)) {
	for _, b := range layerBays {
		if !b.built {
			continue
		}
		if b.stale = !b.wanted && b.away(); b.stale {
			continue
		}
		inner := b.Layer == InsideLayerInner
		var said []LayerBayCell
		var cells []js.Value
		pages := 1
		for page := 0; page < pages; page++ {
			pages = show(inner, page)
			for _, c := range layerBayCells(bankPaging.grid) {
				if !inner || !slices.ContainsFunc(cells, c.cell.Equal) {
					said, cells = append(said, LayerBayCell{paramOf(c.cell), page, c.at, layerBayIdle(c.cell)}), append(cells, c.cell)
				}
			}
		}
		if b.count = pages; inner {
			b.count = 1
			if !insides.on || !BankSourced(model) {
				said, cells = nil, nil
			}
		}
		b.lay(cells, LayerBayPlaces(b.Layer, said))
	}
}

// layerBayIdle reports whether cell is a homed module's that is out of play.
func layerBayIdle(cell js.Value) bool {
	if !cell.Get("classList").Call("contains", "dormant").Bool() {
		return false
	}
	for _, cells := range homedCells {
		if slices.ContainsFunc(cells, cell.Equal) {
			return true
		}
	}
	return false
}

// layerBayPlaced is a cell of bay 1 and its position.
type layerBayPlaced struct {
	at   int
	cell js.Value
}

// layerBayCells are the cells that grid shows, down each column.
func layerBayCells(grid js.Value) (out []layerBayPlaced) {
	kids := grid.Get("children")
	for i := range kids.Length() {
		c := kids.Index(i)
		st := c.Get("style")
		if st.Get("display").String() == "none" || c.Get("classList").Call("contains", "bankblank").Bool() {
			continue
		}
		row, _ := strconv.Atoi(strings.Fields(st.Get("gridRowStart").String() + " 0")[0])    //nolint:errcheck // 0 is before all
		col, _ := strconv.Atoi(strings.Fields(st.Get("gridColumnStart").String() + " 0")[0]) //nolint:errcheck // as above
		out = append(out, layerBayPlaced{(col-1)*bankRows + row - 1, c})
	}
	slices.SortStableFunc(out, func(a, b layerBayPlaced) int { return cmp.Compare(a.at, b.at) })
	return out
}

// lay puts faces of cells at spots and shows those of the page that is up.
func (b *layerBay) lay(cells []js.Value, spots []BankSpot) {
	if slices.ContainsFunc(b.passing.all, func(f layerBayFace) bool { return !f.of.Get("isConnected").Bool() }) {
		for _, f := range b.passing.all {
			f.cell.Call("remove")
		}
		dom.RebuildInto(&b.passing.arena, func() {})
		b.passing.all = nil
	}
	for _, f := range b.shown {
		f.cell.Get("style").Set("display", "none")
	}
	b.shown = b.shown[:0]
	b.page = min(b.page, b.count-1)
	taken := map[int]bool{}
	for i, of := range cells {
		if spots[i].Page != b.page {
			continue
		}
		cell := b.faceOf(of)
		at(cell, b.grid, spots[i].At%bankRows+1, 1, spots[i].At/bankRows+1, 1)
		cell.Get("style").Set("display", "")
		cell.Get("classList").Call("toggle", "dormant", of.Get("classList").Call("contains", "dormant").Bool())
		b.shown = append(b.shown, layerBayFace{of, cell})
		taken[spots[i].At] = true
	}
	blanks := b.grid.Call("querySelectorAll", ":scope > .bankblank")
	for i := range LayerBayPositions {
		blank := blanks.Index(i)
		if !blank.Truthy() {
			if blank = bankPaging.grid.Call("querySelector", ".bankblank"); !blank.Truthy() {
				break
			}
			blank = blank.Call("cloneNode", true)
			blank.Call("removeAttribute", "data-bank-for")
			if l := blank.Call("querySelector", ".u-lbl"); l.Truthy() {
				setDotText(l, "") // the last that bay 1 showed there
			}
			blank.Set("title", doc("layer-bay-blank"))
			at(blank, b.grid, i%bankRows+1, 1, i/bankRows+1, 1)
		}
		display := ""
		if taken[i] {
			display = "none"
		}
		blank.Get("style").Set("display", display)
	}
	b.pairs = js.Global().Get("Array").New()
	for _, f := range b.shown {
		b.pairs.Call("push", f.of, f.cell)
	}
	syncTriosIn(b.grid, ".trio")
	fastDOM().Call("faceReads", b.pairs)
}

func (b *layerBay) turn() {
	if b.count > 1 {
		b.page = (b.page + 1) % b.count
		syncBankCells()
	}
}

// follow has the displays say what those they are of say. Most of those are written with
// no event.
func (b *layerBay) follow() {
	if !b.away() {
		fastDOM().Call("faceReads", b.pairs)
	}
}

func (b *layerBay) away() bool { return b.grid.Call("closest", "."+bayAwayCls).Truthy() }

// faceOf is the bay's cell for the cell of, made the first time.
func (b *layerBay) faceOf(of js.Value) js.Value {
	set := &b.lasting
	if slices.ContainsFunc(insides.own.placed, of.Equal) {
		set = &b.passing
	}
	if cell, ok := set.face(of); ok {
		return cell
	}
	var cell js.Value
	was := dom.SetAltArena(&set.arena)
	switch {
	case of.Get("classList").Call("contains", "catcell").Bool():
		cell = b.modelFace(of)
	case of.Call("querySelector", "select:not(.ledpick)").Truthy():
		cell = b.settingFace(of)
	default:
		cell = b.dialFace(of)
	}
	dom.SetAltArena(was)
	set.all = append(set.all, layerBayFace{of, cell})
	return cell
}

// start is a cell for the cell of, with its name and its help.
func (b *layerBay) start(of js.Value, param string) (cell, top js.Value) {
	cell = moduleEl("div", "punit", of.Get("title").String())
	if param != "" {
		cell.Call("setAttribute", "data-param", param)
		cell.Call("setAttribute", "data-face", param)
	}
	top = moduleAppend(cell, "punit-top")
	l := moduleEl("span", "u-lbl", "")
	if name := of.Call("querySelector", ".u-lbl, .plabel"); name.Truthy() {
		l.Set("textContent", name.Get("textContent"))
	}
	top.Call("appendChild", l)
	b.grid.Call("appendChild", cell)
	return cell, top
}

// resetOf gives cell the reset that of has.
func resetOf(cell, of js.Value) {
	theirs := of.Call("querySelector", ".rst:not(.steprst):not([disabled])")
	if !theirs.Truthy() {
		return
	}
	rst := moduleEl("button", "rst", theirs.Get("title").String())
	rst.Set("textContent", "↺")
	dom.On(rst, "click", func(js.Value, []js.Value) any { theirs.Call("click"); return nil })
	cell.Call("appendChild", rst)
}

func paramOf(cell js.Value) string {
	if id := cell.Call("getAttribute", "data-param"); id.Truthy() {
		return id.String()
	}
	return ""
}

// selectFace is a select that stands where sel does and turns it.
func selectFace(sel js.Value, key string) js.Value {
	face := dom.Doc.Call("createElement", "select")
	face.Set("title", sel.Get("title"))
	face.Get("style").Set("display", "none")
	if sel.Call("hasAttribute", "data-endless").Bool() {
		face.Call("setAttribute", "data-endless", "")
	}
	copied := func() {
		if list := sel.Get("innerHTML"); !face.Get("innerHTML").Equal(list) {
			face.Set("innerHTML", list)
		}
		face.Set("selectedIndex", sel.Get("selectedIndex"))
	}
	copied()
	following := false
	onShown(sel, key, func() {
		if following {
			return
		}
		following = true
		copied()
		dom.Fire(face, "change")
		following = false
	})
	dom.On(face, "change", func(js.Value, []js.Value) any {
		if !following {
			following = true
			sel.Set("selectedIndex", face.Get("selectedIndex"))
			dom.Fire(sel, "change")
			copied()
			following = false
		}
		return nil
	})
	return face
}

// settingFace is a cell for the selector of has.
func (b *layerBay) settingFace(of js.Value) js.Value {
	sel := of.Call("querySelector", "select:not(.ledpick)")
	param := paramOf(of)
	cell, _ := b.start(of, param)
	face := selectFace(sel, b.Section)
	holder := moduleAppend(cell, "knobhold")
	cell.Call("appendChild", face)
	selectorReadoutBy(holder, face, func() string { return selectorSays(param, face) })
	resetOf(cell, of)
	standardCell(cell)
	return cell
}

// selectorSays is what the display of a cell for param says, sel being its selector.
func selectorSays(param string, sel js.Value) string {
	at := sel.Get("selectedIndex").Int()
	for _, names := range [][]string{settingNames[param], paramRingLabels[param]} {
		if at >= 0 && at < len(names) {
			return names[at]
		}
	}
	if param == BankTune {
		return video.tuneReadout()
	}
	if o := sel.Get("selectedOptions"); o.Truthy() && o.Length() > 0 {
		return displayText(o.Index(0).Get("textContent").String())
	}
	return ""
}

// dialFace is a cell for the knob of has.
func (b *layerBay) dialFace(of js.Value) js.Value {
	slider := of.Call("querySelector", "input[type=range]")
	cell, top := b.start(of, paramOf(of))
	if !slider.Truthy() {
		standardCell(cell)
		return cell
	}
	spec := specOf(slider)
	if of.Call("hasAttribute", "data-stops").Bool() {
		cell.Call("setAttribute", "data-stops", "")
	}
	if shown := of.Call("querySelector", ".u-val"); shown.Truthy() {
		readout := moduleEl("input", "numin u-val", shown.Get("title").String())
		readout.Set("type", "text")
		readout.Set("inputmode", "decimal")
		readout.Set("value", shown.Get("value"))
		top.Call("appendChild", readout)
		dom.On(readout, "change", func(js.Value, []js.Value) any {
			shown.Set("value", readout.Get("value"))
			dom.Fire(shown, "change")
			return nil
		})
		wheelNudge(readout, slider, spec.step, spec.lo, spec.hi)
	}
	cell.Call("appendChild", knobAgain(slider, func() js.Value { return makeKnob(slider, js.Undefined(), true, false, true) }))
	id := slider.Get("id").String()
	if turning, endless := turnSpecs[id]; endless {
		if dial := cell.Call("querySelector", ".value-dial"); dial.Truthy() {
			fullRing(dial, turning)
		}
		knobRefresh[id]()
	}
	resetOf(cell, of)
	if theirs := of.Call("querySelector", ".u-step:not([disabled])"); theirs.Truthy() {
		cell.Call("appendChild", buildStepField(slider, of.Call("querySelector", ".u-lbl, .plabel").Get("textContent").String()))
		stepsJoin(theirs, cell.Call("querySelector", ".u-step"))
	}
	standardCell(cell)
	return cell
}

// knobAgain makes a further knob of slider's, and has both turn when it does.
func knobAgain(slider js.Value, build func() js.Value) js.Value {
	id := slider.Get("id").String()
	first := knobRefresh[id]
	k := build()
	if second := knobRefresh[id]; first != nil && second != nil {
		knobRefresh[id] = func() { first(); second() }
	}
	return k
}

// modelFace is a MODEL cell, for the one of is: its three selectors are faces of its.
func (b *layerBay) modelFace(of js.Value) js.Value {
	param := paramOf(of)
	theirs := of.Call("querySelectorAll", ":scope > select")
	category, sel, list := theirs.Index(0), theirs.Index(1), theirs.Index(2)
	mine := "layer-bay-" + b.Layer + "-" + param
	cell, _ := b.start(of, mine)
	cell.Get("classList").Call("add", "catcell")
	cell.Call("setAttribute", "data-no-drag", "")
	hers := func(s js.Value, name string) js.Value {
		f := selectFace(s, b.Section+name)
		f.Set("id", mine+name)
		return f
	}
	// The list first, so that the models of a category are there before the knob asks.
	l, m, c := hers(list, "-all"), hers(sel, "-sel"), hers(category, "-cat")
	settingNames[mine] = settingNames[param]
	selOverflow[mine+"-sel"] = func(dir int) { selOverflow[sel.Get("id").String()](dir) }
	trioPrograms[mine] = trioProgram{
		help: trioPrograms[param].help,
		press: func(i int) {
			if i == 1 {
				b.turn()
				return
			}
			selStep(m, 1-i, false)
		},
		lits: func() []bool { return []bool{false, b.page > 0, false} },
		idle: func(i int) bool { return i == 1 && b.count < 2 },
	}
	trioDrivenBy = nil
	shaft := knobShafts[param]
	turn := func() smallKnobTurn { return optionTurn{m} }
	knobShafts[mine] = knobShaft{sel: m, list: l, help: shaft.help, turn: turn}
	cell.Call("appendChild", c)
	resetOf(cell, of)
	bankPosition(cell)
	knobCapShow(cell, category.Get("title").String())
	cell.Call("appendChild", m)
	cell.Call("appendChild", l)
	displayTapAdd(cell.Call("querySelector", ".punit-top .ledpickwrap"), c)
	smallSelector{sel: m, list: l, help: shaft.help, resetHelp: doc("bay-model-first"),
		reset: func() { stepSelect(mine+"-sel", 0) }, turn: turn}.mount(cell)
	everyModelListMount(cell, l)
	return cell
}

// layerBayAway is the first such bay that e has put away, or "".
func layerBayAway(e BayEdit) string {
	for _, b := range slices.Backward(LayerBays) {
		if key := b.Section + "#0"; e.Away[key] {
			return key
		}
	}
	return ""
}
