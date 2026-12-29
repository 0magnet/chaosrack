package attractor

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// Other settings for the running model: RANDOM gives it new ones, MUTATE moves
// those it has a little, and VARY fills the Grid with sixteen such moves to pick
// from. Mutate is that on either rack, MutateRack what it asks of one.

// The controls of it.
const (
	MutateAmountID = "mutate-amount"
	MutateSheetID  = "mutate-sheet"
	MutateRandomID = "mutate-random"
	MutateNearID   = "mutate-near"
	MutateTakeID   = "mutate-take"
	MutateBackID   = "mutate-back"
)

// MutateAmountKnob is AMOUNT, how far MUTATE moves a knob at most, in hundredths
// of its range.
var MutateAmountKnob = ControlDesc{ID: MutateAmountID, Label: "amount", Min: 1, Max: 50, Step: 1, Def: 10, PermaKey: "mta"}

// LinkMutateSheet says in a link that the grid's cells are variations.
const LinkMutateSheet = "mts"

// MutatePresses are its buttons, in the panel's order.
var MutatePresses = []ModulePress{
	{ID: MutateRandomID, Label: "random"},
	{ID: MutateNearID, Label: "mutate"},
	{ID: MutateTakeID, Label: "take"},
	{ID: MutateBackID, Label: "back"},
}

const (
	// mutateTries is how many settings are tried for one figure, and
	// mutateSheetTries for each cell of a sheet, all of them sharing the lot.
	mutateTries      = 16
	mutateSheetTries = 6
	// mutateFill is the share of the places another figure traces that this one
	// must to be taken at once, and mutateFillLeast how many it must fill at all.
	mutateFill      = 0.4
	mutateFillLeast = 8
	// mutateLap is how long a closed loop is to be for more than a plain one, as
	// Tryout.Lap says, and mutatePlain what a plain one is worth.
	mutateLap   = 10
	mutatePlain = 0.45
	// mutateReach is how many times larger or smaller than the figure it is to be
	// like another may be: a point not quite at rest is drawn as large as any.
	mutateReach = 6
	// mutateApart is how far from every cell before it, as TryoutShape.Apart says,
	// a figure must be to be taken at once.
	mutateApart = 0.12
	// mutateSpread is the standard deviation of a flow's or a map's new constants
	// about their defaults, as a share of the knob's range, and mutateNarrow what
	// each try multiplies it by: most of the range is dead.
	mutateSpread = 0.15
	mutateNarrow = 0.85
	// mutateLogRatio is how many times its least a knob's most must be for it to
	// be moved in ratios.
	mutateLogRatio = 20
	// mutateFitMost and mutateFitLeast are how large another figure may be, against
	// the one the view is fitted to, before it is far from fitting: past the first
	// it runs off the picture.
	mutateFitMost  = 1.3
	mutateFitLeast = 0.5
	// mutateSheetSize is VIEW-N's position for sixteen cells.
	mutateSheetSize = "4"
)

// MutateKnob is a knob RANDOM and MUTATE move.
type MutateKnob struct {
	ID                  string
	Def, Min, Max, Step float64
}

// ratios reports whether the knob is moved in ratios and not in steps.
func (k MutateKnob) ratios() bool { return k.Min > 0 && k.Max/k.Min >= mutateLogRatio }

// place is where v stands on the knob's travel, 0..1.
func (k MutateKnob) place(v float64) float64 {
	if k.ratios() {
		return math.Log(max(v, k.Min)/k.Min) / math.Log(k.Max/k.Min)
	}
	return (v - k.Min) / (k.Max - k.Min)
}

// at is the value at a place, on the knob's own steps: one between two is
// rounded by chance.
func (k MutateKnob) at(place float64, chance func() float64) float64 {
	place = min(max(place, 0), 1)
	v := k.Min + place*(k.Max-k.Min)
	if k.ratios() {
		v = k.Min * math.Pow(k.Max/k.Min, place)
	}
	if k.Step > 0 {
		v = k.Min + math.Floor((v-k.Min)/k.Step+chance())*k.Step
	}
	v, _ = strconv.ParseFloat(strconv.FormatFloat(min(v, k.Max), 'g', 6, 64), 64) //nolint:errcheck // a number just written
	return v
}

// mutateKept are the knobs, by how their ids end, that say how a figure is drawn
// or looked at, how loud it is or how it moves, and not which figure it is.
var mutateKept = []string{
	"-dim", "-lines", "-gain", "-win", "-smooth", "-view", "-roll", "-cap", "-cycle", "-steps", "-fat",
	"stereo-vg", "stereo-span", "stereo-lvl", "stereo-hyst", "stereo-hold", "stereo-tpos",
}

// mutateDrawn are the models drawn by a generator of their own whose settings
// make their figure.
var mutateDrawn = []string{"turtle", "lissajou", "graphicartist", "bounceball"}

const mutateHeard = "it is a picture of the sound, and its settings are how that is read"

// mutateRefusals are the models without a RANDOM and a MUTATE, and why.
var mutateRefusals = map[string]string{
	dynamics.CustomKey: "the letters of typed equations have no range that is known to be good",
	"bifurcation":      "it draws a constant's whole range already",
	"poincare":         "it draws another flow, whose settings are that flow's",
	"pong":             "it is a game",
	"waterfall":        mutateHeard,
	"pitchspiral":      mutateHeard,
	"ruttetra":         "it is a picture of the camera or the sound, and its settings are how that is read",
	"oscilloscope":     "it draws the camera, a model or the sound, and its settings are how it does",
	"colorcloud":       "it is a picture of the camera, and its settings are how that is read",
	"waveform3d":       "it is a picture of the camera, and its settings are how that is read",
}

const (
	mutateNone      = "it has no settings of its own that make another figure"
	mutateSheetNone = "there is one of it in the rack, so the cells of the Grid cannot have it at settings of their own"
)

// MutateKnobs are the knobs of model that RANDOM and MUTATE move: a flow's or a
// map's constants, and of any other model the quantities that make its figure.
// Selectors stay, and so does how a figure is drawn and moves.
func MutateKnobs(model string) (out []MutateKnob) {
	if mutateRefusals[model] != "" {
		return nil
	}
	add := func(id string, def, low, high, step float32) {
		k := MutateKnob{ID: id}
		for _, v := range []struct {
			to   *float64
			from float32
		}{{&k.Def, def}, {&k.Min, low}, {&k.Max, high}, {&k.Step, step}} {
			// As the knob has it in decimals, not as a float32 widened.
			*v.to, _ = strconv.ParseFloat(strconv.FormatFloat(float64(v.from), 'g', -1, 32), 64) //nolint:errcheck // a number just written
		}
		if k.Max > k.Min {
			out = append(out, k)
		}
	}
	if dynamics.HasFlow(model) || dynamics.IsMap(model) {
		for _, p := range dynamics.Constants(model) {
			if p.Label != "dt" {
				add(p.ID, p.Def, p.Min, p.Max, p.Step)
			}
		}
		return out
	}
	m := ModelOf(model)
	if m.Class != ClassGeometry && !m.Window && !slices.Contains(mutateDrawn, model) {
		return nil
	}
	for _, k := range m.Knobs {
		if len(k.Names) > 0 || k.Unswept || k.Unlinked ||
			slices.ContainsFunc(mutateKept, func(end string) bool { return strings.HasSuffix(k.ID, end) }) {
			continue
		}
		add(k.ID, k.Def, k.Min, k.Max, k.Step)
	}
	return out
}

// MutateRefusal is why RANDOM and MUTATE do nothing to model, "" for one they
// change.
func MutateRefusal(model string) string {
	if why := mutateRefusals[model]; why != "" {
		return why
	}
	if len(MutateKnobs(model)) == 0 {
		return mutateNone
	}
	return ""
}

// MutateSheetRefusal is why the Grid cannot show variations of model, "" for one
// it can.
func MutateSheetRefusal(model string) string {
	if why := MutateRefusal(model); why != "" {
		return why
	}
	if !slices.ContainsFunc(MutateKnobs(model), func(k MutateKnob) bool { return GridCellTakes(model, k.ID) }) {
		return mutateSheetNone
	}
	return ""
}

// MutateControlRefusal is why control id does nothing now, "" for one that does
// and for any other control. shared is the rack's model.
func MutateControlRefusal(id, shared string, cells *GridCells) string {
	model := cells.Model(cells.Cell(), shared)
	switch id {
	case MutateRandomID, MutateNearID:
		return MutateRefusal(model)
	case MutateTakeID:
		return MutateSheetRefusal(model)
	case MutateSheetID:
		return MutateSheetRefusal(shared)
	}
	return ""
}

// MutateRack is what a rack does for Mutate.
type MutateRack interface {
	// Model is the rack's model, and Cells what the Grid's cells have.
	Model() string
	Cells() *GridCells
	// CellCount is how many cells the grid has.
	CellCount() int
	// CellSetting is every control that differs in cell i, its own model under
	// GridModelControl.
	CellSetting(i int) map[string]string
	// Shown is control id's value on the panel: with FOCUS on a cell, the cell's.
	Shown(id string) string
	// SetAll sets controls as a hand does: the grid's size, then the model, then
	// the rest.
	SetAll(set map[string]string)
	// SheetShow has the switch say whether the cells are variations.
	SheetShow(on bool)
	// CellsShow follows cells written anew: the figure of cell i starts again, or
	// with i below 0 of every cell.
	CellsShow(i int)
	// FigureStart starts the model's own figure again, and with frame has the
	// view fitted to it.
	FigureStart(frame bool)
	// StepKeep keeps a step for BACK.
	StepKeep(step GridBackStep)
	// Constants runs f with constants it may change.
	Constants(f func())
}

// GridModelControl is the control that holds the model, in a GridBackStep.
const GridModelControl = "mode-select"

// GridBackStep is what one press changed: the controls as they were, and with
// CellsKept what the cells had for themselves. A step of Mutate's has both, and
// Sheet, whether the cells were variations.
type GridBackStep struct {
	Set       map[string]string
	Cells     GridCells
	CellsKept bool
	Mutated   bool
	Sheet     bool
	grid      *GridBackStep // the grid the sheet took the place of
}

// Mutate is RANDOM, MUTATE and the sheet of variations.
type Mutate struct {
	// Chance is a number from 0 up to 1.
	Chance func() float64

	sheet bool
	// grid is the grid the sheet took the place of, nil for one a link opened.
	grid *GridBackStep
	// busy is set while the controls are turned by a press here.
	busy bool

	// usualOf is the model usual, the figure at its defaults, is of, and fitOf the
	// one fit is, what the view is fitted to.
	usualOf, fitOf string
	usual, fit     dynamics.Tryout
}

// Sheet reports whether the grid's cells are variations of the first.
func (m *Mutate) Sheet() bool { return m.sheet }

// Busy reports whether the controls are being turned by a press here.
func (m *Mutate) Busy() bool { return m.busy }

// SheetLinked is a link's grid, whose cells are as the link has them.
func (m *Mutate) SheetLinked(on bool) { m.sheet, m.grid = on, nil }

// FitForget is the view fitted anew, by whomever.
func (m *Mutate) FitForget() { m.fitOf = "" }

// mutateGridControls are the Grid's own controls, which the sheet sets.
var mutateGridControls = []string{"view-n", "sweep-p", "sweep2-p", "grid-ovl"}

// step is the rack as it is, for BACK, with the controls of set and the grid.
func (m *Mutate) step(r MutateRack, set map[string]string) GridBackStep {
	s := GridBackStep{Set: map[string]string{}, Cells: r.Cells().Copy(), Mutated: true, Sheet: m.sheet, grid: m.grid}
	ids := slices.Collect(maps.Keys(set))
	if _, ok := set[GridModelControl]; ok {
		ids = append(ids, GridCellColorIDs()...) // a model brings its colors
	}
	for _, k := range MutateKnobs(r.Model()) {
		ids = append(ids, k.ID)
	}
	for _, id := range append(ids, mutateGridControls...) {
		s.Set[id] = r.Shown(id)
	}
	return s
}

// Back puts a step of its own back.
func (m *Mutate) Back(r MutateRack, s GridBackStep) {
	defer m.work()()
	mutateFocusAll(r)
	mutateSetAll(r, s.Set)
	m.sheet, m.grid = s.Sheet, s.grid
	cells := s.Cells.Copy()
	cells.Focus = 0
	*r.Cells() = cells
	r.SheetShow(m.sheet)
	r.CellsShow(-1)
	r.FigureStart(false)
	if at := s.Cells.Focus; at > 0 {
		r.SetAll(map[string]string{"grid-focus": strconv.Itoa(at)})
	}
}

// work marks the rack's controls as turned from here until what it returns runs.
func (m *Mutate) work() (done func()) {
	m.busy = true
	return func() { m.busy = false }
}

// mutateSetAll sets those of set that stand elsewhere: setting the grid's size or
// a sweep, even to what it is, has the panel built again.
func mutateSetAll(r MutateRack, set map[string]string) {
	differ := map[string]string{}
	model, chosen := set[GridModelControl]
	chosen = chosen && model != r.Model() // which turns other controls too
	for id, v := range set {
		if chosen || r.Shown(id) != v {
			differ[id] = v
		}
	}
	if len(differ) > 0 {
		r.SetAll(differ)
	}
}

func mutateFocusAll(r MutateRack) {
	if r.Cells().Focus > 0 {
		r.SetAll(map[string]string{"grid-focus": "0"})
	}
}

// Random gives the model new settings, or with FOCUS on a cell, that cell.
func (m *Mutate) Random(r MutateRack) { m.turn(r, 0) }

// Near moves the settings by up to amount, a share of each knob's range, or with
// FOCUS on a cell, that cell's.
func (m *Mutate) Near(r MutateRack, amount float64) { m.turn(r, max(amount, 1e-3)) }

// turn is Random with amount 0, and Near.
func (m *Mutate) turn(r MutateRack, amount float64) {
	shared, cells := r.Model(), r.Cells()
	i := cells.Cell()
	model := cells.Model(i, shared)
	knobs := MutateKnobs(model)
	if len(knobs) == 0 {
		return
	}
	alone := i >= 0 && slices.ContainsFunc(knobs, func(k MutateKnob) bool { return cells.Takes(i, shared, k.ID) })
	if !alone {
		defer m.work()()
		mutateFocusAll(r)
		model, knobs = shared, MutateKnobs(shared)
		if len(knobs) == 0 {
			return
		}
	}
	now := mutateShown(r, knobs)
	m.usualFind(r, model, knobs)
	if !alone {
		m.fitFind(r, model, now)
	}
	like := m.usual
	if amount > 0 {
		like = m.parentOf(r, model, now)
	}
	picks := m.picks(r, model, knobs, now, like, amount, 1)
	if len(picks) == 0 {
		return
	}
	set, found := picks[0].set, picks[0].figure
	step := m.step(r, nil)
	texts := mutateTexts(set)
	if alone {
		step = GridBackStep{Cells: cells.Copy(), CellsKept: true}
		r.SetAll(texts)
		r.CellsShow(i)
		r.StepKeep(step)
		return
	}
	r.SetAll(texts)
	r.FigureStart(amount == 0 && m.fitOf == model && !m.fits(found))
	if m.sheet {
		m.sheetFill(r, amount)
	}
	r.StepKeep(step)
}

// SheetSet turns the sheet of variations on, with the present settings for their
// parent, or off, which brings the grid back that was there before.
func (m *Mutate) SheetSet(r MutateRack, on bool, amount float64) {
	if on == m.sheet {
		return
	}
	if on && MutateSheetRefusal(r.Model()) != "" {
		r.SheetShow(false)
		return
	}
	if on {
		m.parentTake(r, map[string]string{}, amount)
		return
	}
	defer m.work()()
	mutateFocusAll(r)
	step := m.step(r, nil)
	m.sheetEnd(r)
	r.StepKeep(step)
}

// ModelChosen ends the sheet as the model is about to be changed by a hand.
func (m *Mutate) ModelChosen(r MutateRack) {
	m.fitOf = ""
	if m.sheet && !m.busy {
		defer m.work()()
		m.sheetEnd(r)
	}
}

// GridSized ends the sheet, and nothing else, when the grid is left with n cells
// that are too few for one.
func (m *Mutate) GridSized(r MutateRack, n int) {
	if m.sheet && !m.busy && n <= 1 {
		m.sheet, m.grid = false, nil
		r.SheetShow(false)
	}
}

// sheetEnd puts the grid back that the sheet took the place of.
func (m *Mutate) sheetEnd(r MutateRack) {
	was := GridBackStep{Set: map[string]string{"view-n": "0"}}
	if m.grid != nil {
		was = *m.grid
	}
	m.sheet, m.grid = false, nil
	mutateFocusAll(r)
	*r.Cells() = was.Cells.Copy()
	r.Cells().Focus = 0
	set := map[string]string{}
	for _, id := range mutateGridControls {
		if v, ok := was.Set[id]; ok {
			set[id] = v
		}
	}
	mutateSetAll(r, set)
	r.SheetShow(false)
	r.CellsShow(-1)
}

// Take makes cell i the parent of the next variations, i below 0 the settings
// every cell has. Without a sheet it opens one.
func (m *Mutate) Take(r MutateRack, i int, amount float64) {
	set := map[string]string{}
	model := r.Model()
	if i >= 0 && r.CellCount() > 1 {
		model = r.Cells().Model(i, model)
		set = r.CellSetting(i)
	}
	if set == nil || MutateSheetRefusal(model) != "" {
		return
	}
	m.parentTake(r, set, amount)
}

// parentTake gives the rack the settings of set and fills the grid about them.
func (m *Mutate) parentTake(r MutateRack, set map[string]string, amount float64) {
	defer m.work()()
	mutateFocusAll(r)
	step := m.step(r, set)
	if !m.sheet {
		m.grid = &step
	}
	turned := false
	for id, v := range set {
		turned = turned || r.Shown(id) != v
	}
	size := map[string]string{}
	if !m.sheet || r.CellCount() <= 1 {
		size = map[string]string{"view-n": mutateSheetSize, "sweep-p": SweepNone, "sweep2-p": SweepNone, "grid-ovl": "0"}
	}
	*r.Cells() = GridCells{}
	mutateSetAll(r, size)
	mutateSetAll(r, set)
	if turned {
		r.FigureStart(false)
	}
	m.sheet = true
	m.sheetFill(r, amount)
	r.SheetShow(true)
	r.StepKeep(step)
}

// sheetFill gives every cell but the first settings near the shared ones, by up
// to amount. After RANDOM, whose amount is 0, they are the knob's.
func (m *Mutate) sheetFill(r MutateRack, amount float64) {
	if amount == 0 {
		v, _ := strconv.ParseFloat(r.Shown(MutateAmountID), 64) //nolint:errcheck // the least amount without the knob
		amount = MutateAmount(v)
	}
	model := r.Model()
	knobs := slices.DeleteFunc(MutateKnobs(model), func(k MutateKnob) bool { return !GridCellTakes(model, k.ID) })
	now := mutateShown(r, knobs)
	m.usualFind(r, model, knobs)
	m.fitFind(r, model, now)
	cells := GridCells{}
	picks := m.picks(r, model, knobs, now, m.parentOf(r, model, now), amount, min(r.CellCount(), GridMax)-1)
	for i, p := range picks { // a cell without one is the parent once more
		for id, v := range p.set {
			if v != now[id] {
				cells.Set(i+1, id, v)
			}
		}
	}
	*r.Cells() = cells
	r.CellsShow(-1)
}

// MutateAmount is the AMOUNT knob, a percentage, as a share of a knob's range.
func MutateAmount(knob float64) float64 { return min(max(knob, 1), 100) / 100 }

// mutatePick is settings, the figure they give, and what that is worth: apart is
// how far it is from the nearest figure picked, and full 1 for one as full as asked.
type mutatePick struct {
	set         map[string]float64
	figure      dynamics.Tryout
	apart, full float64
}

// parentOf is the figure at now that others are to be as full as. One fuller than
// the model's own asks no more of them than that, and one that is no figure nothing.
func (m *Mutate) parentOf(r MutateRack, model string, now map[string]float64) dynamics.Tryout {
	parent := m.tryout(r, model, now)
	if !parent.Kept || !parent.Moving {
		parent = m.usual
		parent.Moving = false
		return parent
	}
	parent.Traced = min(parent.Traced, m.usual.Traced)
	return parent
}

// picks finds up to count settings of knobs whose figures are worth showing: new
// ones with amount 0, or some near now. Those as full as like and unlike each other
// are taken as they come. When the tries are used up the best of the rest follow.
func (m *Mutate) picks(r MutateRack, model string, knobs []MutateKnob, now map[string]float64, like dynamics.Tryout, amount float64, count int) (out []mutatePick) {
	free := !dynamics.HasFlow(model) && !dynamics.IsMap(model)
	tries := mutateTries
	if count > 1 {
		tries = mutateSheetTries * count
		if free {
			tries /= 3 // few of its settings are bad, and some take long to draw
		}
	}
	var rest []mutatePick
	seen := map[string]bool{mutateKey(knobs, now): true}
	for drawn, dead := 0, 0; (tries > 0 || len(out)+len(rest) < count) && len(out) < count && drawn < mutateTries*count; drawn++ {
		p := mutatePick{apart: 1}
		narrow := math.Pow(mutateNarrow, float64(dead))
		if !like.Moving {
			narrow = 1 // nearer the parent there is less to find
		}
		if amount > 0 {
			p.set = m.near(knobs, now, amount*narrow)
		} else {
			p.set = m.anew(knobs, narrow, free)
		}
		key := mutateKey(knobs, p.set)
		if seen[key] {
			continue
		}
		seen[key] = true
		if m.usual.Reach == 0 {
			out = append(out, p) // nothing to judge it by without a sound
			continue
		}
		tries--
		p.figure = m.tryout(r, model, p.set)
		plain := like.Lap == 0 && p.figure.Lap > 0 && (p.figure.Lap < mutateLap || 2*p.figure.Filled < like.Filled)
		dead++
		if !p.figure.Kept || !p.figure.Moving || p.figure.Filled < min(mutateFillLeast, m.usual.Filled) ||
			!free && (p.figure.Reach > mutateReach*like.Reach || p.figure.Reach*mutateReach < like.Reach) {
			continue
		}
		p.full = min(1, float64(p.figure.Traced)/max(1, mutateFill*float64(like.Traced)))
		if plain {
			p.full = min(p.full, mutatePlain)
		} else {
			dead = 0
		}
		if amount > 0 && m.fitOf == model && !m.fits(p.figure) {
			p.full *= 0.8 // it would run off the picture, or be lost in it
		}
		if count > 1 {
			p.apart = mutateApartOf(&p.figure, &like, free)
			for i := range out {
				p.apart = min(p.apart, mutateApartOf(&p.figure, &out[i].figure, free))
			}
		}
		if p.full >= 1 && p.apart >= mutateApart {
			out = append(out, p)
			for i := range rest {
				rest[i].apart = min(rest[i].apart, mutateApartOf(&rest[i].figure, &p.figure, free))
			}
			continue
		}
		rest = append(rest, p)
	}
	for len(out) < count && len(rest) > 0 {
		best := 0
		for i := range rest {
			if rest[i].worth() > rest[best].worth() {
				best = i
			}
		}
		p := rest[best]
		out, rest = append(out, p), slices.Delete(rest, best, best+1)
		for i := range rest {
			rest[i].apart = min(rest[i].apart, mutateApartOf(&rest[i].figure, &p.figure, free))
		}
	}
	return out
}

// worth orders the picks that are not as good as asked. Past mutateApart figures
// are different, and it is the fuller that is better.
func (p *mutatePick) worth() float64 {
	return (min(p.apart, mutateApart) + 0.01) * p.full * p.full * p.full
}

// mutateApartOf is how unlike two figures are. A cell shows a flow or a map in a box
// of its own, and with sized the size counts too.
func mutateApartOf(a, b *dynamics.Tryout, sized bool) float64 {
	apart := a.Shape.Apart(&b.Shape)
	if sized && a.Reach > 0 && b.Reach > 0 {
		apart = max(apart, math.Abs(math.Log(a.Reach/b.Reach)))
	}
	return apart
}

// anew is new settings: all over the range for a figure that has one everywhere,
// about the defaults for a flow or a map.
func (m *Mutate) anew(knobs []MutateKnob, narrow float64, free bool) map[string]float64 {
	set := map[string]float64{}
	for _, k := range knobs {
		place := m.Chance()
		if !free {
			// The mean of a few of them is near enough to a normal deviate.
			sum := -6.0
			for range 12 {
				sum += m.Chance()
			}
			place = k.place(k.Def) + sum*mutateSpread*narrow
		}
		set[k.ID] = k.at(place, m.Chance)
	}
	return set
}

// near is now with each knob moved by up to amount of its range, one of them at
// least by a step.
func (m *Mutate) near(knobs []MutateKnob, now map[string]float64, amount float64) map[string]float64 {
	set, moved := map[string]float64{}, false
	for _, k := range knobs {
		set[k.ID] = k.at(k.place(now[k.ID])+amount*(2*m.Chance()-1), m.Chance)
		moved = moved || set[k.ID] != now[k.ID]
	}
	if !moved {
		k := knobs[min(int(m.Chance()*float64(len(knobs))), len(knobs)-1)]
		by := k.Step
		if m.Chance() < 0.5 {
			by = -by
		}
		if v := now[k.ID] + by; v < k.Min || v > k.Max {
			by = -by
		}
		set[k.ID] = min(max(now[k.ID]+by, k.Min), k.Max)
	}
	return set
}

// tryout is what model draws at set, with no Reach when only a sound would tell.
func (m *Mutate) tryout(r MutateRack, model string, set map[string]float64) (t dynamics.Tryout) {
	if dynamics.HasFlow(model) || dynamics.IsMap(model) {
		r.Constants(func() {
			var undo []func()
			for _, p := range dynamics.Constants(model) {
				if v, ok := set[p.ID]; ok {
					at, was := p.Value, *p.Value
					undo = append(undo, func() { *at = was })
					*at = float32(v)
				}
			}
			t = dynamics.TryoutOf(model)
			for _, f := range undo {
				f()
			}
		})
		return t
	}
	value := func(id string) float64 {
		if v, ok := set[id]; ok {
			return v
		}
		v, _ := strconv.ParseFloat(r.Shown(id), 64) //nolint:errcheck // none is 0, as a rack has it
		return v
	}
	if fig, ok := ShapeFigure(model, value, 0); ok {
		return dynamics.TryoutPoints(fig.Points)
	}
	if !gridModelSound(model) {
		return t
	}
	// Many of these stand in silence, which is a figure to judge.
	fig := NewGridModel(model).Next(&GridModelFrame{Rate: 48000, Trail: 2000, Steps: 1, Scale: 1, Cells: 1,
		Window: func(n int) (left, right []float32) { return make([]float32, n), make([]float32, n) }}, value)
	return dynamics.TryoutPoints(fig.Points)
}

// usualFind has usual be model's at its defaults.
func (m *Mutate) usualFind(r MutateRack, model string, knobs []MutateKnob) {
	if m.usualOf == model {
		return
	}
	set := map[string]float64{}
	for _, k := range knobs {
		set[k.ID] = k.Def
	}
	m.usual = m.tryout(r, model, set)
	m.usualOf = model
}

// fitFind has fit be what the view is fitted to: the figure at now, unless it is
// known from before.
func (m *Mutate) fitFind(r MutateRack, model string, now map[string]float64) {
	if m.fitOf == model {
		return
	}
	if t := m.tryout(r, model, now); t.Kept && t.Reach > 0 {
		m.fit, m.fitOf = t, model
	}
}

// fits reports whether a figure that is t is near enough in size and place to the
// one the view is fitted to.
func (m *Mutate) fits(t dynamics.Tryout) bool {
	var away float64
	for a := range 3 {
		away += (t.Mid[a] - m.fit.Mid[a]) * (t.Mid[a] - m.fit.Mid[a])
	}
	return t.Reach <= mutateFitMost*m.fit.Reach && t.Reach >= mutateFitLeast*m.fit.Reach && math.Sqrt(away) <= m.fit.Reach/2
}

// mutateShown is what the panel has knobs at.
func mutateShown(r MutateRack, knobs []MutateKnob) map[string]float64 {
	now := map[string]float64{}
	for _, k := range knobs {
		v, err := strconv.ParseFloat(r.Shown(k.ID), 64)
		if err != nil {
			v = k.Def
		}
		now[k.ID] = v
	}
	return now
}

func mutateTexts(set map[string]float64) map[string]string {
	out := map[string]string{}
	for id, v := range set {
		out[id] = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return out
}

// mutateKey is set as one text, to know it again by.
func mutateKey(knobs []MutateKnob, set map[string]float64) string {
	var b strings.Builder
	for _, k := range knobs {
		b.WriteString(strconv.FormatFloat(set[k.ID], 'g', 6, 64) + " ")
	}
	return b.String()
}
