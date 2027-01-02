package rackhost

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The pages of the model bank (attractor/bankpages.go) on this rack. The catalog has the
// cells of each model as the rack opens, so a page is put together from those of other
// places: a face of a TV's control is its own cell drawn again here, and a knob of the
// model inside is that model's from its own bank.

// bankInside is the second MODEL cell, which picks the model that is the picture.
const bankInside = "bank-inside"

// bankFaceMark ends the id of the bank's face of another module's control.
const bankFaceMark = "@bank"

// bankPager is the page that is up and what its cells follow.
type bankPager struct {
	model       string
	page, count int
	made        string // what the bank was last put together for
	routed      string // insideRouted as the Mod matrix last had it
	mirrors     []bankMirror
	insideOf    map[string][]string // the models that have each knob of those inside
}

// bankMirror is an item of a face, which looks as the item of that it copies.
type bankMirror struct {
	face, of int
	seen     *rackpic.Item
	dx, dy   float64
	place    string
}

// bankFaceOf is the control that id is the bank's face of, or id.
func bankFaceOf(id string) string { return strings.TrimSuffix(id, bankFaceMark) }

// bankOnly reports whether id is no control of the rack but a cell of the bank that
// turns others.
func bankOnly(id string) bool {
	return id == bankInside || strings.HasSuffix(id, bankFaceMark) || strings.HasSuffix(id, layerFaceMark)
}

// knobKind is the control whose way of turning and reading knob id has: of a knob of the
// model inside, the rack's of that model.
func knobKind(id string) string {
	id, _ = layerFaceOf(bankFaceOf(id))
	if of := attractor.InsideKnobOf(id); of != "" {
		return of
	}
	return id
}

// ringOf is knob id's ring, or that of its cell in the catalog while the bank has another
// page up.
func (r *Rack) ringOf(id string) (ledRing, bool) {
	if rg, ok := r.rings[id]; ok {
		return rg, true
	}
	model := r.paging.model
	if of := r.paging.insideOf[id]; len(of) > 0 {
		model = of[0]
	}
	b := r.cat.Banks[model]
	if b == nil {
		return ledRing{}, false
	}
	box, ok := b.Ctls[knobKind(id)]
	if !ok {
		return ledRing{}, false
	}
	among := make([]int, len(b.Items))
	for i := range among {
		among[i] = i
	}
	return ringAmong(b.Items, box, among)
}

// headed reports whether id is a selector whose models stand under categories.
func (r *Rack) headed(id string) bool { return id != "" && (id == r.selector || id == bankInside) }

// bankControls adds the faces and the knobs of every model that can be inside. Called
// once, as the rack is made.
func (r *Rack) bankControls() {
	r.paging = bankPager{count: 1, insideOf: map[string][]string{}}
	if _, ok := r.byID[attractor.InsideModel]; !ok {
		return
	}
	models := attractor.InsideModels("")
	all := racktui.Control{Options: models, Value: models[0], PUnit: true, ControlInfo: controlspec.ControlInfo{
		ID: bankInside, Label: "inside", IsSelect: true, SelectDef: models[0], Module: modelModule}}
	for _, m := range models {
		all.Labels = append(all.Labels, r.modelName(m))
		for _, k := range attractor.InsideKnobs(m) {
			of, c := attractor.InsideKnobOf(k.ID), racktui.Control{PUnit: true}
			if i, ok := r.byID[of]; ok {
				c = r.ctls[i]
			} else {
				c.ControlInfo = controlspec.ControlInfo{Label: k.Label, Min: float64(k.Min), Max: float64(k.Max), Step: float64(k.Step)}
			}
			c.ID, c.Module, c.PermaKey, c.Loc = k.ID, modelModule, "", ""
			if c.IsSelect {
				c.Value = defaultOf(&c)
			} else {
				c.Def = r.defaultWritten(of, k.Def)
				c.Value = strconv.FormatFloat(c.Def, 'f', -1, 64)
			}
			if s, ok := r.settings[of]; ok {
				r.settings[k.ID] = s
			}
			r.addControl(c)
			r.calib[k.ID] = c.Value
			r.paging.insideOf[k.ID] = append(r.paging.insideOf[k.ID], m)
		}
	}
	r.addControl(all)
	r.bankColorControl()
	for _, id := range append(slices.Clone(attractor.BankSourceControls), attractor.BankPoseControls...) {
		if id == attractor.RuttColor {
			continue // its own cell
		}
		r.addControl(racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id + bankFaceMark}})
	}
}

// bankColorControl adds the Rutt-Etra's COLOR, which the page that a catalog is recorded
// from has on its second page, as one of its SRC's kind.
func (r *Rack) bankColorControl() {
	i, ok := r.byID[attractor.RuttSource]
	if !ok {
		return
	}
	c := r.ctls[i]
	s := attractor.SettingOf(attractor.RuttColor)
	c.ID, c.Label, c.PermaKey, c.Loc = attractor.RuttColor, "color", "", ""
	c.Labels, c.Value, c.Def = slices.Clone(s.Names), c.Options[0], 0
	r.settings[c.ID] = s
	r.calib[c.ID] = c.Value
	r.addControl(c)
}

// bankColorCell puts its cell at position at, made from SRC's.
func (r *Rack) bankColorCell(m *bankMade, at int) {
	of := r.cat.Banks["ruttetra"]
	if of == nil {
		return
	}
	from, ok := of.Ctls[attractor.RuttSource]
	if !ok {
		return
	}
	src, c := r.ctls[r.byID[attractor.RuttSource]], r.ctls[r.byID[attractor.RuttColor]]
	said := r.displayed(&src, r.calib[attractor.RuttSource])
	n := len(r.copied(m, of.Items, from, at, attractor.RuttColor))
	m.marksRenamed(n, func(id string) string {
		if id == attractor.RuttSource {
			return attractor.RuttColor
		}
		return id
	})
	for _, it := range m.items[len(m.items)-n:] {
		if it.FontFace == "dmd" {
			switch {
			case it.Vertical != 0:
				it.Text = "color"
			case it.Text == said:
				it.Text = c.Labels[0]
			}
		}
		place, rest, titled := strings.Cut(it.Title, " · ")
		switch {
		case !titled:
		case strings.HasPrefix(rest, "Reset"):
			it.Title = place + " · " + manual.Text("rst-"+attractor.RuttColor)
		default:
			it.Title = place + " · " + manual.Text("p."+attractor.RuttColor)
		}
	}
}

// defaultWritten is def as the control id has it, which has it in decimals.
func (r *Rack) defaultWritten(id string, def float32) float64 {
	if i, ok := r.byID[id]; ok && float32(r.ctls[i].Def) == def {
		return r.ctls[i].Def
	}
	v, _ := strconv.ParseFloat(strconv.FormatFloat(float64(def), 'g', -1, 32), 64) //nolint:errcheck // it was a number
	return v
}

// insideModel is the model that is the picture, or the one that would be.
func (r *Rack) insideModel() string {
	if m := r.videoIn.inside.model; m != "" {
		return m
	}
	return attractor.InsideModels("")[0]
}

// insideKnobRefused reports whether id is a knob of a model that is not inside now.
func (r *Rack) insideKnobRefused(id string) bool {
	of := r.paging.insideOf[id]
	return len(of) > 0 && !slices.Contains(of, r.insideModel())
}

// insideKnobsReset puts every knob of the model inside back. Called with r.mu held.
func (r *Rack) insideKnobsReset() {
	for _, k := range attractor.InsideKnobs(r.insideModel()) {
		if i, ok := r.byID[k.ID]; ok {
			c := &r.ctls[i]
			c.Value = r.calib[k.ID]
			c.Step = r.stepBuilt(k.ID, c.Step)
			r.turn(c)
		}
	}
}

// insideKnobsLeave is the model inside about to be another: its knobs go back and the
// routes to them away.
func (r *Rack) insideKnobsLeave() {
	r.insideKnobsReset()
	for _, k := range attractor.InsideKnobs(r.insideModel()) {
		delete(r.mod.routes, k.ID)
	}
}

// bankSourceUses is attractor.BankSourceUses, with the windows that TUNE lists here.
func bankSourceUses(source, id string) bool {
	return attractor.BankSourceUses(source, id) || id == attractor.BankTune && source == videodeck.BandScreen
}

// bankPlan is what model has on its pages now, and its bank with the runs that the
// catalog has no cells of there.
func (r *Rack) bankPlan(model string, b *rackcatalog.Bank) (p attractor.BankPlan, run []string) {
	alone := r.inputAlone(model)
	p.Sourced = attractor.BankSourced(model) || alone
	if _, ok := r.byID[attractor.InsideModel]; !ok || !p.Sourced {
		return attractor.BankPlan{}, nil
	}
	p.InsideLive = r.value(videoBand) == videodeck.BandModel
	p.InsideLayer = r.value(attractor.InsideLayer) == attractor.InsideLayerInner
	p.Posed = attractor.BankPosed(model)
	for at := range attractor.BankPagePositions {
		if box, ok := r.bankSpot(at); ok && !alone && bankOwn(b, box) {
			p.Own = at + 1
		}
	}
	for _, k := range attractor.InsideKnobs(r.insideModel()) {
		if attractor.InsideKnobPlaced(k.ID) {
			p.Inside++
		}
	}
	if p.InsideLive && attractor.InsideKnobsShared(r.insideModel()) {
		if at, ids := r.bankRunOf(r.insideModel()); len(ids) > 0 {
			run = ids
			p.Runs = []attractor.BankRun{{At: at, Size: len(ids), InPlay: true}}
		}
	}
	return p, run
}

// bankOwn reports whether bank b has a knob of its model's own in box.
func bankOwn(b *rackcatalog.Bank, box [4]float64) bool {
	for id, at := range b.Ctls {
		if boxesSame(at, box) && !strings.HasPrefix(id, attractor.VideoControls) && !strings.HasPrefix(id, attractor.InsideKnobPrefix) && id != attractor.RuttColor {
			return true
		}
	}
	return false
}

// bankRunOf is where the knobs of model stand in its own bank, one after another, and
// their ids.
func (r *Rack) bankRunOf(model string) (at int, ids []string) {
	b := r.cat.Banks[model]
	if b == nil {
		return 0, nil
	}
	for s := range attractor.BankPagePositions {
		box, _ := r.bankSpot(s)
		for id, has := range b.Ctls {
			if boxesSame(has, box) && slices.ContainsFunc(attractor.ModelOf(model).Knobs, func(k attractor.ModelKnob) bool { return k.ID == id }) {
				if len(ids) == 0 {
					at = s
				}
				ids = append(ids, id)
			}
		}
	}
	return at, ids
}

func boxesSame(a, b [4]float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 2 {
			return false
		}
	}
	return true
}

// bankColumnPitch and bankRowPitch are how far a cell of the bank is from the next, in
// widths and heights of a cell.
const (
	bankColumnPitch = 136.14 / 111
	bankRowPitch    = 1
)

// bankSpot is the place of position at of the bank, counted as attractor.BankSpot has it.
func (r *Rack) bankSpot(at int) (box [4]float64, ok bool) {
	head, ok := r.bankHead()
	row, column := attractor.BankSpotPlace(at)
	return [4]float64{head[0] + float64(column-1)*bankColumnPitch*head[2], head[1] + float64(row-1)*bankRowPitch*head[3], head[2], head[3]}, ok
}

// bankHead is the place of the MODEL cell.
func (r *Rack) bankHead() (box [4]float64, ok bool) {
	for _, model := range []string{r.model(), attractor.InsideGroups[0].Models[0]} {
		if b := r.cat.Banks[model]; b != nil {
			if box, ok = b.Ctls[r.selector]; ok {
				return box, true
			}
		}
	}
	return box, false
}

// bankAddress is the address of position at.
func (r *Rack) bankAddress(at int) string {
	head := ""
	if i, ok := r.byID[r.selector]; ok {
		head = r.ctls[i].Loc
	}
	f := strings.Split(head, ".")
	if len(f) != 3 {
		return head
	}
	row, column := attractor.BankSpotPlace(at)
	first, _ := strconv.Atoi(f[1]) //nolint:errcheck // an address is of numbers
	return f[0] + "." + strconv.Itoa(first+column-1) + "." + strconv.Itoa(row)
}

// cellMargin is how far a cell's lamps and displays reach beyond its box.
const cellMargin = 12

// cellItems are those of items, by place, that make up the cell in box.
func cellItems(items []*rackpic.Item, box [4]float64) (in []int) {
	for i, it := range items {
		if it != nil && it.X >= box[0]-cellMargin && it.X+it.W <= box[0]+box[2]+cellMargin && it.Y >= box[1]-2 && it.Y+it.H <= box[1]+box[3]+2 {
			in = append(in, i)
		}
	}
	return in
}

// itemMoved is a copy of it dx, dy on, at address place.
func itemMoved(it *rackpic.Item, dx, dy float64, place string) *rackpic.Item {
	cp := *it
	cp.X, cp.Y = it.X+dx, it.Y+dy
	if _, rest, titled := strings.Cut(it.Title, " · "); titled {
		cp.Title = place + " · " + rest
	}
	return &cp
}

// bankMade is the bank being put together.
type bankMade struct {
	items []*rackpic.Item
	ctls  map[string][4]float64
}

// clear takes away what is in box.
func (m *bankMade) clear(box [4]float64) {
	in := cellItems(m.items, box)
	for k := len(in) - 1; k >= 0; k-- {
		m.items = slices.Delete(m.items, in[k], in[k]+1)
	}
	maps.DeleteFunc(m.ctls, func(_ string, at [4]float64) bool { return boxesSame(at, box) })
}

// copied puts the cell that items has in from at position at, as id, and says which of
// them are in it, in order.
func (r *Rack) copied(m *bankMade, items []*rackpic.Item, from [4]float64, at int, id string) (in []int) {
	box, _ := r.bankSpot(at)
	m.clear(box)
	in = cellItems(items, from)
	place := r.bankAddress(at)
	for _, i := range in {
		m.items = append(m.items, itemMoved(items[i], box[0]-from[0], box[1]-from[1], place))
	}
	if id != "" {
		m.ctls[id] = box
		if i, ok := r.byID[id]; ok && (bankOnly(id) || len(r.paging.insideOf[id]) > 0 || id == attractor.RuttColor) {
			r.ctls[i].Loc = place
		}
	}
	return in
}

// marksRenamed has the cell's last n items turn the knobs of the model inside.
func (m *bankMade) marksRenamed(n int, rename func(id string) string) {
	for _, it := range m.items[len(m.items)-n:] {
		f := strings.Fields(it.Mark)
		for i := range f {
			if i == 0 {
				continue
			}
			id, value, sets := strings.Cut(f[i], "=")
			if f[i] = rename(id); sets {
				f[i] += "=" + value
			}
		}
		if len(f) > 1 {
			it.Mark = strings.Join(f, " ")
		}
	}
}

// bankPaged is the bank of model with the page that is up of it, out of b. It says in
// r.paging what its faces follow, by places from the bank's first item.
func (r *Rack) bankPaged(model string, b *rackcatalog.Bank) *rackcatalog.Bank {
	pg := &r.paging
	if model != pg.model {
		pg.model, pg.page = model, 0
	}
	pg.mirrors = nil
	plan, run := r.bankPlan(model, b)
	pages := plan.Pages()
	pg.count = pages.Count
	pg.page = min(pg.page, pg.count-1)
	pg.made = r.bankWanted(model)
	head, ok := r.bankHead()
	if !ok {
		return b
	}
	if !plan.Sourced {
		return &rackcatalog.Bank{Items: r.bankPageShown(slices.Clone(b.Items), head), Ctls: b.Ctls, Manual: b.Manual}
	}
	m := &bankMade{items: slices.Clone(b.Items), ctls: maps.Clone(b.Ctls)}
	blank := r.bankBlank(b)
	inner := plan.InsideLive && plan.InsideLayer
	for at := attractor.BankHeadSpot; at < attractor.BankPagePositions; at++ {
		if at < plan.Own && !inner {
			continue
		}
		box, _ := r.bankSpot(at)
		m.clear(box)
		for _, it := range blank {
			m.items = append(m.items, itemMoved(it, box[0]-head[0], box[1]-head[1], r.bankAddress(at)))
		}
	}
	face := func(id string, at int) {
		from, ok := r.outsideBox[id]
		if !ok {
			return
		}
		for _, of := range r.copied(m, r.pic.Items[:r.outside], from, at, id+bankFaceMark) {
			box, _ := r.bankSpot(at)
			pg.mirrors = append(pg.mirrors, bankMirror{of: of, seen: r.pic.Items[of], dx: box[0] - from[0], dy: box[1] - from[1], place: r.bankAddress(at)})
		}
	}
	source := r.value(videoBand)
	for i, s := range pages.Source {
		id := attractor.BankSourceControls[i]
		switch {
		case !s.On(pg.page):
		case id == attractor.BankKind && plan.InsideLive:
			r.bankInsideCell(m, s.At)
		case id == attractor.BankTune && plan.InsideLive:
			face(attractor.InsideLayer, s.At)
		case bankSourceUses(source, id):
			face(id, s.At)
		}
	}
	if plan.InsideLive {
		for i, s := range pages.Pose {
			switch id := attractor.BankPoseControls[i]; {
			case !s.On(pg.page):
			case id != attractor.RuttColor:
				face(id, s.At)
			default:
				r.bankColorCell(m, s.At)
			}
		}
		r.bankInsideKnobs(m, pages.Inside)
		if len(run) > 0 {
			of := r.cat.Banks[r.insideModel()]
			for i, id := range run {
				if s := pages.Runs[0][i]; s.On(pg.page) {
					r.copied(m, of.Items, of.Ctls[id], s.At, id)
				}
			}
		}
	}
	// The faces' items are found again by where they stand: a later cell may have taken
	// one away from before them.
	r.bankMirrorsPlace(m)
	return &rackcatalog.Bank{Items: r.bankPageShown(m.items, head), Ctls: m.ctls, Manual: b.Manual}
}

// bankMirrorsPlace finds each mirror's item among those of m.
func (r *Rack) bankMirrorsPlace(m *bankMade) {
	next := 0
	for k := range r.paging.mirrors {
		mi := &r.paging.mirrors[k]
		mi.face = -1
		for i := next; i < len(m.items); i++ {
			it := m.items[i]
			if it.X == mi.seen.X+mi.dx && it.Y == mi.seen.Y+mi.dy && it.W == mi.seen.W && it.Mark == mi.seen.Mark && it.Text == mi.seen.Text {
				mi.face, next = r.outside+i, i+1
				break
			}
		}
	}
	r.paging.mirrors = slices.DeleteFunc(r.paging.mirrors, func(mi bankMirror) bool { return mi.face < 0 })
}

// bankInsideCell puts the second MODEL cell at position at.
func (r *Rack) bankInsideCell(m *bankMade, at int) {
	inner := r.insideModel()
	of := r.cat.Banks[inner]
	if of == nil {
		return
	}
	from, ok := of.Ctls[r.selector]
	if !ok {
		return
	}
	n := len(r.copied(m, of.Items, from, at, bankInside))
	m.marksRenamed(n, func(id string) string {
		if id == r.selector {
			return bankInside
		}
		return id
	})
	for _, it := range m.items[len(m.items)-n:] {
		if it.Vertical != 0 && it.FontFace == "dmd" {
			it.Text = "inside"
		}
	}
	c := &r.ctls[r.byID[bankInside]]
	c.Value = inner
}

// bankInsideKnobs puts the knobs of the model inside where spots has them.
func (r *Rack) bankInsideKnobs(m *bankMade, spots []attractor.BankSpot) {
	inner := r.insideModel()
	of := r.cat.Banks[inner]
	if of == nil {
		return
	}
	at := 0
	for _, k := range attractor.InsideKnobs(inner) {
		if !attractor.InsideKnobPlaced(k.ID) {
			continue
		}
		s, id := spots[at], attractor.InsideKnobOf(k.ID)
		at++
		from, ok := of.Ctls[id]
		if !s.On(r.paging.page) || !ok {
			continue
		}
		n := len(r.copied(m, of.Items, from, s.At, k.ID))
		m.marksRenamed(n, func(id string) string {
			if _, one := r.byID[attractor.InsideKnobPrefix+id]; one {
				return attractor.InsideKnobPrefix + id
			}
			return id
		})
	}
}

// bankBlank is a position of b with nothing in it, drawn where the MODEL cell is. The
// first two of the last column are looked at too, as a page may be full.
func (r *Rack) bankBlank(b *rackcatalog.Bank) (blank []*rackpic.Item) {
	head, _ := r.bankHead()
	for at := attractor.BankPagePositions + 1; at >= 0; at-- {
		box, _ := r.bankSpot(at)
		in := cellItems(b.Items, box)
		if !slices.ContainsFunc(in, func(i int) bool { return strings.Contains(b.Items[i].Title, "Unassigned") }) {
			continue
		}
		for _, i := range in {
			blank = append(blank, itemMoved(b.Items[i], head[0]-box[0], head[1]-box[1], ""))
		}
		return blank
	}
	return nil
}

// bankDeadLight is how much of its light a button that does nothing keeps (panel.css
// .trio-dead).
const bankDeadLight = 0.55

// bankPageShown has the MODEL cell in items, which are its own, say which page is up: on
// the display of its name, and by the lamp of the button that turns it.
func (r *Rack) bankPageShown(items []*rackpic.Item, head [4]float64) []*rackpic.Item {
	pg := &r.paging
	dead, lit := pg.count < 2, pg.page > 0
	button := func(at int, letter bool) {
		it := *items[at]
		it.Opacity = 0
		if dead {
			it.Opacity = bankDeadLight
		}
		if letter {
			ink := bankButtonInk
			it.Ink, it.TextGlow = &ink, nil
			if lit {
				look := attractor.LEDColors[r.ledColorIndex()]
				col, glow := hexColor(look.Col), hexColor(look.Glow)
				it.Ink, it.TextGlow = &col, &glow
			}
		}
		items[at] = &it
	}
	for i, it := range items {
		switch {
		case it == nil:
		case it.Vertical != 0 && it.FontFace == "dmd" && inside(it, head):
			cp := *it
			cp.Text = attractor.BankPageName(pg.page, pg.count)
			items[i] = &cp
		case r.pageButton(it.Mark):
			button(i, false)
			if i+1 < len(items) && items[i+1] != nil && items[i+1].Text != "" {
				button(i+1, true)
			}
		}
	}
	return items
}

// bankButtonInk is the letter of a button that is not lit (panel.css .trio-lamp).
const bankButtonInk = 0x8d959c

// pageButton reports whether mark is of the button that turns the page. An older catalog
// has it as the one that chose the first model of the category.
func (r *Rack) pageButton(mark string) bool {
	f := strings.Fields(mark)
	if len(f) != 2 || f[0] != "set" {
		return false
	}
	id, value, _ := strings.Cut(f[1], "=")
	return r.headed(id) && (value == attractor.SelectPage || value == attractor.SelectFirst)
}

// bankTurn puts the next page up, and after the last the first. Called with r.mu held.
func (r *Rack) bankTurn() {
	r.bankFollow()
	if r.paging.count < 2 {
		return
	}
	r.paging.page = (r.paging.page + 1) % r.paging.count
	r.useBank(r.paging.model)
}

// bankWanted is what the bank of model is put together for, by which it is made again
// when that is another.
func (r *Rack) bankWanted(model string) string {
	want := model + "|" + strconv.Itoa(r.paging.page)
	if alone := r.inputAlone(model); alone || attractor.BankSourced(model) {
		_, tuned := r.outsideBox[videoTune] // made once the rack is given a player
		want += "|" + r.value(videoBand) + "|" + r.insideModel() + "|" + strconv.FormatBool(tuned) + "|" + strconv.FormatBool(r.layerInner()) + "|" + strconv.FormatBool(alone)
	}
	return want
}

// insideRouted is the model whose knobs as the picture the Mod matrix has, or "".
func (r *Rack) insideRouted() string {
	if r.value(videoBand) != videodeck.BandModel {
		return ""
	}
	return r.insideModel()
}

// bankFollow brings the bank up to what its pages show now, and the faces to the
// controls they are of. Called with r.mu held, before the panel is read.
func (r *Rack) bankFollow() {
	pg := &r.paging
	if pg.model == "" {
		return
	}
	if r.bankWanted(pg.model) != pg.made {
		r.useBank(pg.model)
	} else if r.insideRouted() != pg.routed {
		r.modRetarget(pg.model)
	}
	pg.routed = r.insideRouted()
	for k := range pg.mirrors {
		mi := &pg.mirrors[k]
		if now := r.pic.Items[mi.of]; now != mi.seen && now != nil {
			mi.seen = now
			r.setItemAlways(mi.face, itemMoved(now, mi.dx, mi.dy, mi.place))
		}
	}
	r.bankFacesTake()
	if r.layerShown {
		r.layerShow()
	}
}

// bankFacesTake gives the faces what the controls they are of hold.
func (r *Rack) bankFacesTake() {
	for id := range r.inBank {
		of := bankFaceOf(id)
		if of == id {
			continue
		}
		i, ok := r.byID[of]
		if !ok {
			continue
		}
		c := &r.ctls[r.byID[id]]
		loc := c.Loc
		*c = r.ctls[i]
		c.ID, c.Loc, c.PermaKey = id, loc, ""
	}
}

// bankFacesFind finds the faces' displays and rings, which stand where those of the
// controls they are of do.
func (r *Rack) bankFacesFind() {
	at := make(map[int]int, len(r.paging.mirrors))
	for _, mi := range r.paging.mirrors {
		at[mi.of] = mi.face
	}
	r.bankFacesTake()
	for id := range r.inBank {
		of := bankFaceOf(id)
		if of == id {
			continue
		}
		if ro, ok := r.reads[of]; ok {
			if face, has := at[ro.item]; has {
				ro.item = face
				r.reads[id] = ro
			}
		}
		if rg, ok := r.rings[of]; ok {
			rg.leds = slices.Clone(rg.leds)
			for i, led := range rg.leds {
				if face, has := at[led]; has {
					rg.leds[i] = face
				} else {
					rg.leds[i] = -1
				}
			}
			r.rings[id] = rg
		}
	}
}

// insideKnobsSay writes the knobs of the model inside that are off their defaults into a
// link, with a model inside.
func (r *Rack) insideKnobsSay(say func(key, value string)) {
	if !r.videoIn.inside.on {
		return
	}
	inner := r.insideModel()
	for _, k := range attractor.InsideKnobs(inner) {
		if v := r.value(k.ID); !linkSame(v, r.calib[k.ID]) {
			say(attractor.InsideKnobKey(inner, k.ID), v)
		}
	}
}

// insideKnobLinked is the knob of the model inside that key of a link is.
func (r *Rack) insideKnobLinked(key string) (id string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	inner := r.insideModel()
	for _, k := range attractor.InsideKnobs(inner) {
		if attractor.InsideKnobKey(inner, k.ID) == key {
			return k.ID, true
		}
	}
	return "", false
}

// routeAnywhere reports whether a route can turn knob id with no row of the Mod matrix on
// it: one of the effects, or of the model inside.
func (r *Rack) routeAnywhere(id string) bool {
	return attractor.EffectsKnob(id) ||
		slices.ContainsFunc(attractor.InsideKnobRoutes(r.insideModel()).Knobs, func(k attractor.ModelKnob) bool { return k.ID == id })
}
