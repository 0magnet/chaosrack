package attractor

import (
	"maps"
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// mutateBench is a rack of nothing but controls, for Mutate to turn.
type mutateBench struct {
	model  string
	values map[string]string
	cells  GridCells
	steps  []GridBackStep
	framed int
	mutate Mutate
}

func newMutateBench(model string, seed uint64) *mutateBench {
	return &mutateBench{model: model, mutate: Mutate{Chance: rand.New(rand.NewPCG(seed, 7)).Float64}, values: map[string]string{ //nolint:gosec // seeded for a test
		"view-n": "0", "sweep-p": "", "sweep2-p": "", "grid-ovl": "0", "grid-focus": "0", MutateAmountID: "10",
	}}
}

func (b *mutateBench) Model() string     { return b.model }
func (b *mutateBench) Cells() *GridCells { return &b.cells }
func (b *mutateBench) CellCount() int {
	n, _ := strconv.ParseFloat(b.values["view-n"], 32) //nolint:errcheck // a number the test set
	return GridCount(float32(n))
}

func (b *mutateBench) CellSetting(i int) map[string]string {
	set, _ := b.cells.Promote(GridSweep{Model: b.model}, i, b.CellCount(), 4)
	return set
}

func (b *mutateBench) Shown(id string) string {
	if id == GridModelControl {
		return b.model
	}
	if v, ok := b.cells.Own(b.cells.Cell(), id); ok {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	if v, ok := b.values[id]; ok {
		return v
	}
	for _, k := range MutateKnobs(b.model) {
		if k.ID == id {
			return strconv.FormatFloat(k.Def, 'f', -1, 64)
		}
	}
	for _, k := range ModelOf(b.model).Knobs {
		if k.ID == id {
			return strconv.FormatFloat(float64(k.Def), 'f', -1, 32)
		}
	}
	return ""
}

func (b *mutateBench) SetAll(set map[string]string) {
	for id, v := range set {
		if i := b.cells.Cell(); i >= 0 && GridCellTakes(b.model, id) {
			f, _ := strconv.ParseFloat(v, 64) //nolint:errcheck // a number just written
			b.cells.Set(i, id, f)
			continue
		}
		b.values[id] = v
		if id == "grid-focus" {
			b.cells.Focus, _ = strconv.Atoi(v) //nolint:errcheck // a position
		}
	}
}

func (b *mutateBench) SheetShow(bool)             {}
func (b *mutateBench) CellsShow(int)              {}
func (b *mutateBench) StepKeep(step GridBackStep) { b.steps = append(b.steps, step) }
func (b *mutateBench) Constants(f func())         { f() }
func (b *mutateBench) FigureStart(frame bool) {
	if frame {
		b.framed++
		b.mutate.FitForget()
	}
}

func (b *mutateBench) back(t *testing.T) {
	t.Helper()
	if len(b.steps) == 0 {
		t.Fatal("there is no step to go back")
	}
	last := b.steps[len(b.steps)-1]
	b.steps = b.steps[:len(b.steps)-1]
	b.mutate.Back(b, last)
}

func (b *mutateBench) now() map[string]float64 { return mutateShown(b, MutateKnobs(b.model)) }

// mutateModels are the models with a RANDOM.
func mutateModels(t *testing.T) (out []string) {
	t.Helper()
	for _, g := range modelGroups {
		for _, m := range g.Models {
			if MutateRefusal(m.Key) == "" {
				out = append(out, m.Key)
			}
		}
	}
	if len(out) < 60 {
		t.Fatalf("only %d models have a RANDOM", len(out))
	}
	return out
}

// Whatever is picked is on the knob's own steps and within its range, and of a
// flow or a map it is a figure.
func TestMutatePicksWithinTheKnobs(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("the same code as on the host, and slow here")
	}
	for _, model := range mutateModels(t) {
		b := newMutateBench(model, 3)
		knobs := MutateKnobs(model)
		for press := range 6 {
			was := b.now()
			if press%2 == 0 {
				b.mutate.Random(b)
			} else {
				b.mutate.Near(b, 0.1)
			}
			now, moved := b.now(), 0
			for _, k := range knobs {
				v := now[k.ID]
				if v < k.Min || v > k.Max || math.IsNaN(v) {
					t.Errorf("%s: %s is at %g, off its %g to %g", model, k.ID, v, k.Min, k.Max)
				}
				if at := (v - k.Min) / k.Step; math.Abs(at-math.Round(at)) > 1e-3 && v != k.Max {
					t.Errorf("%s: %s is at %g, between two steps of %g", model, k.ID, v, k.Step)
				}
				if v != was[k.ID] {
					moved++
				}
				if press%2 == 1 && math.Abs(k.place(v)-k.place(was[k.ID])) > 0.1+1.01*math.Max(k.Step/(k.Max-k.Min), math.Abs(k.place(k.Min+k.Step))) {
					t.Errorf("%s: MUTATE took %s from %g to %g, more than a tenth of its range", model, k.ID, was[k.ID], v)
				}
			}
			if moved == 0 && press == 0 {
				t.Errorf("%s: RANDOM changed nothing", model)
			}
			if dynamics.HasFlow(model) || dynamics.IsMap(model) {
				if got := b.mutate.tryout(b, model, now); !got.Kept || !got.Moving {
					t.Errorf("%s: press %d gave %v, which is %+v", model, press, now, got)
				}
			}
		}
	}
}

// The same seed gives the same settings, and another gives others.
func TestMutateIsSeeded(t *testing.T) {
	at := func(seed uint64) map[string]float64 {
		b := newMutateBench("rossler", seed)
		b.mutate.Random(b)
		return b.now()
	}
	if !maps.Equal(at(1), at(1)) {
		t.Error("one seed gave two settings")
	}
	if maps.Equal(at(1), at(2)) {
		t.Error("two seeds gave the same settings")
	}
}

func TestMutateLeavesTheConstantsAsTheyWere(t *testing.T) {
	p := dynamics.Constants("lorenz")[1]
	was := *p.Value
	b := newMutateBench("lorenz", 1)
	b.mutate.SheetSet(b, true, 0.1)
	if *p.Value != was {
		t.Errorf("the trials left %s at %g, it was at %g", p.ID, *p.Value, was)
	}
}

func TestMutateBackGoesAllTheWay(t *testing.T) {
	b := newMutateBench("rossler", 5)
	seen := []map[string]float64{b.now()}
	for i := range 5 {
		if i%2 == 0 {
			b.mutate.Random(b)
		} else {
			b.mutate.Near(b, 0.2)
		}
		seen = append(seen, b.now())
	}
	for i := len(seen) - 2; i >= 0; i-- {
		b.back(t)
		if got := b.now(); !maps.Equal(got, seen[i]) {
			t.Fatalf("back at press %d the settings are %v, they were %v", i, got, seen[i])
		}
	}
}

// The first cell is the parent, the rest are near it and unlike each other, and a
// cell that is taken is the first of the next.
func TestMutateSheet(t *testing.T) {
	b := newMutateBench("lorenz", 9)
	b.values["view-n"], b.values["sweep-p"] = "2", "lorenz-r"
	parent := b.now()
	b.mutate.SheetSet(b, true, 0.1)
	if !b.mutate.Sheet() || b.CellCount() != 16 || b.values["sweep-p"] != SweepNone {
		t.Fatalf("the sheet has %d cells and sweeps %q", b.CellCount(), b.values["sweep-p"])
	}
	if !maps.Equal(b.now(), parent) {
		t.Error("the sheet changed the settings it was made from")
	}
	seen := map[string]bool{}
	for i := range 16 {
		own := b.cells.Link("lorenz", 16, nil)
		if i == 0 && strings.HasPrefix(own, "A:") {
			t.Error("the first cell has settings of its own")
		}
		set := b.CellSetting(i)
		seen[set["lorenz-s"]+" "+set["lorenz-r"]+" "+set["lorenz-b"]] = true
	}
	if len(seen) != 16 {
		t.Errorf("%d of the 16 cells are different", len(seen))
	}

	want := parent
	for id, v := range b.CellSetting(5) {
		want[id], _ = strconv.ParseFloat(v, 64) //nolint:errcheck // a number
	}
	b.SetAll(map[string]string{"grid-focus": "6"})
	b.mutate.Take(b, b.cells.Cell(), 0.1)
	if got := b.now(); !maps.Equal(got, want) || b.cells.Focus != 0 {
		t.Errorf("cell F was %v, and taken the settings are %v with FOCUS %d", want, got, b.cells.Focus)
	}
	if _, own := b.cells.Own(0, "lorenz-r"); own {
		t.Error("the first cell of the next sheet has settings of its own")
	}
	b.mutate.SheetSet(b, false, 0.1)
	if b.values["view-n"] != "2" || b.values["sweep-p"] != "lorenz-r" || b.cells.Clearable(-1, "lorenz") {
		t.Errorf("switched off, the grid is %q sweeping %q with cells %q", b.values["view-n"], b.values["sweep-p"], b.cells.Link("lorenz", 4, nil))
	}
	if got := b.now(); !maps.Equal(got, want) {
		t.Errorf("switched off, the settings are %v, they were %v", got, want)
	}
	b.back(t)
	if !b.mutate.Sheet() || b.CellCount() != 16 || !b.cells.Clearable(-1, "lorenz") {
		t.Error("BACK did not bring the sheet back")
	}
	b.back(t)
	b.back(t)
	if b.mutate.Sheet() || b.values["view-n"] != "2" || !maps.Equal(b.now(), mutateShown(newMutateBench("lorenz", 1), MutateKnobs("lorenz"))) {
		t.Errorf("all the way back the grid is %q at %v", b.values["view-n"], b.now())
	}
}

// With FOCUS on a cell only that cell changes.
func TestMutateOneCell(t *testing.T) {
	b := newMutateBench("rossler", 2)
	b.values["view-n"] = "2"
	b.SetAll(map[string]string{"grid-focus": "3"})
	b.mutate.Random(b)
	if b.values["rossler-a"] != "" || !b.cells.Figure("rossler", 2) || b.cells.Figure("rossler", 1) {
		t.Errorf("RANDOM on cell C left the rack at %v and the cells at %q", b.values, b.cells.Link("rossler", 4, nil))
	}
}

// MUTATE and the sheet never frame the view, and what they pick stays within it.
// RANDOM does when the figure is of another size.
func TestMutateFramesOnlyAfterRandom(t *testing.T) {
	b := newMutateBench("chua", 4)
	b.mutate.SheetSet(b, true, 0.3)
	for i := range 12 {
		b.mutate.Take(b, 1+i%15, 0.3)
	}
	b.mutate.SheetSet(b, false, 0.3)
	for range 12 {
		b.mutate.Near(b, 0.3)
	}
	if b.framed != 0 {
		t.Errorf("MUTATE framed the view %d times", b.framed)
	}
	for range 20 {
		b.mutate.Random(b)
	}
	if b.framed == 0 || b.framed == 20 {
		t.Errorf("of 20 presses RANDOM framed the view %d times", b.framed)
	}
}

// What stays is how a figure is drawn and which one it is.
func TestMutateKnobsAreTheFigures(t *testing.T) {
	for _, model := range mutateModels(t) {
		for _, k := range MutateKnobs(model) {
			if k.ID == "" || k.Step <= 0 || k.Def < k.Min || k.Def > k.Max {
				t.Errorf("%s has %+v", model, k)
			}
			if _, steer := dynamics.SteerParam(k.ID); steer || strings.HasSuffix(k.ID, "-dt") || strings.HasSuffix(k.ID, "-form") {
				t.Errorf("%s: %s would be changed", model, k.ID)
			}
		}
	}
	for _, model := range []string{"custom", "pong", "sprottb", "bifurcation", "spectrogram", "stlfile", "desk"} {
		if MutateRefusal(model) == "" || MutateSheetRefusal(model) == "" {
			t.Errorf("%s has a RANDOM", model)
		}
	}
	if MutateRefusal("turtle") != "" || MutateSheetRefusal("turtle") == "" {
		t.Error("the turtle has a RANDOM, and no sheet as there is one of it")
	}
}

// A sheet marks every knob with fifteen cells, which has to fit over its readout.
func TestCellNamesAreShortForManyInARow(t *testing.T) {
	for _, c := range []struct{ picked, want string }{
		{"BD", "BD"}, {"ABC", "ABC"}, {"BCDEFGHIJKLMNOP", "B-P"}, {"ACDEFHIJ", "AC-FHIJ"}, {"", ""},
	} {
		got := gridCellNames(16, func(i int) bool { return strings.Contains(c.picked, GridCellName(i)) })
		if got != c.want {
			t.Errorf("%s is written %s, want %s", c.picked, got, c.want)
		}
	}
}
