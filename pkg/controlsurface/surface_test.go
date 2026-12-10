package controlsurface

import (
	"errors"
	"image"
	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// fakeRack is a rack of two modules in one bay: Gen, one slot, and Mix,
// two slots, beside it.
type fakeRack struct {
	ctls   []racktui.Control
	shown  map[string][4]float64
	gen    int
	full   bool
	set    map[string]string
	setErr error
}

func control(id, module, loc string, edit func(*racktui.Control)) racktui.Control {
	c := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id, Label: id, Module: module, Min: 0, Max: 100, Step: 1}, Value: "50", Loc: loc}
	if edit != nil {
		edit(&c)
	}
	return c
}

func fakeRackNew() *fakeRack {
	r := &fakeRack{shown: map[string][4]float64{}, gen: 1, set: map[string]string{}}
	r.ctls = []racktui.Control{
		control("freq", "Gen", "1.1.1", nil),
		control("lvl", "Gen", "1.1.2", nil),
		control("atk", "Gen", "1.1.2", nil),
		control("wave", "Gen", "1.1.3.b", func(c *racktui.Control) {
			c.IsSelect, c.Options, c.Labels, c.Value = true, []string{"off", "sin", "tri"}, []string{"off", "sine", "tri"}, "sin"
		}),
		control("run", "Gen", "1.1.3.a", func(c *racktui.Control) { c.IsSwitch, c.Value = true, "1" }),
		control("spare", "Gen", "", nil),
		control("hidden", "Gen", "", nil),
		control("a-lvl", "Mix", "1.3.1", nil),
		control("b-lvl", "Mix", "1.3.1", nil),
		control("mute", "Mix", "1.2.2.a", func(c *racktui.Control) { c.IsSwitch, c.Value = true, "0" }),
		control("solo", "Mix", "1.2.2.b", func(c *racktui.Control) { c.IsSwitch, c.Value = true, "1" }),
	}
	for _, row := range []string{"sl", "sr"} {
		for _, col := range []string{"g1", "g2", "g3", "g4", "mx", "my", "mz"} {
			r.ctls = append(r.ctls, control("mix-"+row+"-"+col, "Pins", "1.4.1", func(c *racktui.Control) {
				c.Label, c.Min, c.Max, c.Step, c.Value = "spk "+row+" "+col, -1, 1, 0.05, "0"
			}))
		}
	}
	for _, c := range r.ctls {
		if c.ID != "hidden" && c.ID != "b-lvl" {
			r.shown[c.ID] = [4]float64{}
		}
	}
	return r
}

func (r *fakeRack) Modules() ([]racksurface.Item, int, error) {
	return []racksurface.Item{
		{Key: "gen", Title: "Gen", Slots: 1, Section: "gen"},
		{Key: "mix", Title: "Mix", Slots: 2, Section: "gen"},
		{Key: "pins", Title: "Pins", Slots: 3, Section: "mixer"},
	}, 12, nil
}

func (r *fakeRack) Controls() ([]racktui.Control, error) {
	return append([]racktui.Control(nil), r.ctls...), nil
}

func (r *fakeRack) Set(id, value string) error {
	if r.setErr != nil {
		return r.setErr
	}
	for i := range r.ctls {
		if r.ctls[i].ID == id {
			r.ctls[i].Value = value
			r.set[id] = value
			return nil
		}
	}
	return errors.New("no control " + id)
}

func (r *fakeRack) picture() *rackpic.Picture {
	return &rackpic.Picture{Gen: r.gen, Ctls: r.shown}
}

func (r *fakeRack) Picture() (*rackpic.Picture, error) { return r.picture(), nil }

func (r *fakeRack) PictureChanges(gen int) (*rackpic.Patch, error) {
	if r.full {
		r.full = false
		r.gen++
		return &rackpic.Patch{Gen: r.gen, Full: r.picture()}, nil
	}
	return &rackpic.Patch{Gen: r.gen}, nil
}

func surfaceOfFake(t *testing.T) (*Surface, *fakeRack) {
	t.Helper()
	r := fakeRackNew()
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	return s, r
}

// cellOf is the cell control id is in, or -1.
func cellOf(s *Surface, id string) int {
	i, ok := s.Index(id)
	if !ok {
		return -1
	}
	for ci, c := range s.Layout.Cells {
		for _, m := range c.Members {
			if m == i {
				return ci
			}
		}
	}
	return -1
}

func TestAControlSitsAtItsAddressInItsModule(t *testing.T) {
	s, _ := surfaceOfFake(t)
	gen, mix := s.Layout.Modules[0], s.Layout.Modules[1]
	if gen.Title != "Gen" || mix.Title != "Mix" {
		t.Fatalf("modules %q and %q", gen.Title, mix.Title)
	}
	if mix.Rect.Min.X != gen.Rect.Max.X || mix.Rect.Min.Y != gen.Rect.Min.Y {
		t.Errorf("Mix at %v is not beside Gen at %v in its bay", mix.Rect, gen.Rect)
	}
	freq, lvl := s.Layout.Cells[cellOf(s, "freq")].Rect, s.Layout.Cells[cellOf(s, "lvl")].Rect
	if lvl.Min.X != freq.Min.X || lvl.Min.Y != freq.Min.Y+RowHeight {
		t.Errorf("lvl (row 2) at %v is not under freq (row 1) at %v", lvl, freq)
	}
	if cellOf(s, "lvl") != cellOf(s, "atk") {
		t.Error("lvl and atk share an address and not a cell")
	}
	// Mix starts at the bay's column 2, so its column 3 is its own second.
	a := s.Layout.Cells[cellOf(s, "a-lvl")].Rect
	if a.Min.X-mix.Rect.Min.X != SlotWidth+(SlotWidth-a.Dx())/2 || a.Min.Y != freq.Min.Y {
		t.Errorf("a-lvl (1.3.1) at %v, Mix at %v", a, mix.Rect)
	}
	for _, c := range s.Layout.Cells {
		if !c.Rect.In(s.Layout.Modules[c.Module].Rect) {
			t.Errorf("cell %v leaves its module %v", c.Rect, s.Layout.Modules[c.Module].Rect)
		}
	}
}

func TestAControlWithNoAddressTakesAFreeCellUnlessThePageHidesIt(t *testing.T) {
	s, _ := surfaceOfFake(t)
	spare := cellOf(s, "spare")
	if spare < 0 {
		t.Fatal("spare is on show and was left off")
	}
	if got := s.Layout.Cells[spare].Rect; got.Min.Y != s.Layout.Cells[cellOf(s, "freq")].Rect.Min.Y+3*RowHeight {
		t.Errorf("spare at %v, want a fourth row under Gen's three", got)
	}
	if cellOf(s, "hidden") >= 0 {
		t.Error("hidden is not on show and has no address, and was placed")
	}
}

func TestSwitchesSharingACellAreLampsInLetterOrder(t *testing.T) {
	s, _ := surfaceOfFake(t)
	c := s.Layout.Cells[cellOf(s, "mute")]
	if c.Kind != CellLamps || len(c.Members) != 2 || s.Controls[c.Members[0]].ID != "mute" {
		t.Errorf("mute's cell %+v, want lamps mute then solo", c)
	}
	if k := s.Layout.Cells[cellOf(s, "run")].Kind; k != CellDial {
		t.Errorf("run shares its cell with a selector and is drawn as %d", k)
	}
	wave := s.Layout.Cells[cellOf(s, "wave")]
	if s.Controls[wave.Members[0]].ID != "run" {
		t.Error("1.1.3.a comes after 1.1.3.b")
	}
}

func TestPinsAreAGridOfDestinationsBySources(t *testing.T) {
	s, _ := surfaceOfFake(t)
	c := s.Layout.Cells[cellOf(s, "mix-sl-g1")]
	if c.Kind != CellPins || c.Pins == nil {
		t.Fatalf("the pins' cell is %d", c.Kind)
	}
	g := c.Pins
	if len(g.RowNames) != 2 || g.RowNames[0] != "spk sl" || len(g.ColumnNames) != 7 || g.ColumnNames[4] != "mx" {
		t.Errorf("rows %q, columns %q", g.RowNames, g.ColumnNames)
	}
	if i := g.At[1][2]; s.Controls[i].ID != "mix-sr-g3" {
		t.Errorf("row 2 column 3 is %s", s.Controls[i].ID)
	}
	x := c.Rect.Min.X + PinLabelW + 2*PinPitch + 1
	y := c.Rect.Min.Y + PinPitch + PinPitch + 1
	if r, col, ok := g.PinAt(c.Rect.Min.X, c.Rect.Min.Y, x, y); !ok || r != 1 || col != 2 {
		t.Errorf("PinAt the third pin of the second row = %d %d %v", r, col, ok)
	}
	if _, _, ok := g.PinAt(c.Rect.Min.X, c.Rect.Min.Y, c.Rect.Min.X+1, y); ok {
		t.Error("a pin under the row names")
	}
}

func TestACellOfSeveralShowsOneAtATimeAndCycles(t *testing.T) {
	s, _ := surfaceOfFake(t)
	ci := cellOf(s, "lvl")
	if n, at := s.ShownCount(ci); n != 2 || at != 0 || s.Controls[s.Shown(ci)].ID != "lvl" {
		t.Fatalf("lvl's cell shows %d of %d, %s", at, n, s.Controls[s.Shown(ci)].ID)
	}
	s.Cycle(ci, 1)
	if id := s.Controls[s.Shown(ci)].ID; id != "atk" {
		t.Errorf("after one press it shows %s", id)
	}
	s.Cycle(ci, 1)
	if id := s.Controls[s.Shown(ci)].ID; id != "lvl" {
		t.Errorf("after two presses it shows %s", id)
	}
	s.Cycle(ci, -1)
	if id := s.Controls[s.Shown(ci)].ID; id != "atk" {
		t.Errorf("one press back from lvl shows %s", id)
	}
	// b-lvl is not on show: a-lvl's cell has nothing to take turns with.
	if n, _ := s.ShownCount(cellOf(s, "a-lvl")); n != 1 {
		t.Errorf("a-lvl's cell takes turns among %d", n)
	}
}

func TestSettingAControlReachesTheRackAndShowsAtOnce(t *testing.T) {
	s, r := surfaceOfFake(t)
	i, _ := s.Index("freq")
	if err := s.Set(i, "75"); err != nil {
		t.Fatal(err)
	}
	if r.set["freq"] != "75" || s.Controls[i].Value != "75" {
		t.Errorf("the rack has %q and the surface %q", r.set["freq"], s.Controls[i].Value)
	}
	r.setErr = errors.New("refused")
	if err := s.Set(i, "80"); err == nil || s.Controls[i].Value != "75" {
		t.Errorf("a refused value: err %v, value %q", err, s.Controls[i].Value)
	}
}

func TestRefreshSeesTheRacksValuesAndANewBank(t *testing.T) {
	s, r := surfaceOfFake(t)
	if changed, err := s.Refresh(); err != nil || changed {
		t.Fatalf("an unchanged rack: changed %v, err %v", changed, err)
	}
	r.ctls[0].Value = "12"
	if changed, err := s.Refresh(); err != nil || !changed || s.Controls[0].Value != "12" {
		t.Errorf("a value the rack moved by itself: changed %v, err %v, %q", changed, err, s.Controls[0].Value)
	}
	// The bank is reprogrammed: b-lvl is on show and a-lvl is not.
	delete(r.shown, "a-lvl")
	r.shown["b-lvl"] = [4]float64{}
	r.full = true
	if changed, err := s.Refresh(); err != nil || !changed {
		t.Error("a new bank is not a change")
	}
	if ci := cellOf(s, "a-lvl"); s.Controls[s.Shown(ci)].ID != "b-lvl" {
		t.Errorf("the reprogrammed cell shows %s", s.Controls[s.Shown(ci)].ID)
	}
}

func TestTheCatalogRackIsOnTheSurfaceOnceEach(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Layout.Modules) < 30 {
		t.Fatalf("%d modules", len(s.Layout.Modules))
	}
	placed := map[int]int{}
	for ci, c := range s.Layout.Cells {
		if !c.Rect.In(s.Layout.Modules[c.Module].Rect) {
			t.Errorf("cell %v leaves %s at %v", c.Rect, s.Layout.Modules[c.Module].Title, s.Layout.Modules[c.Module].Rect)
		}
		for cj := ci + 1; cj < len(s.Layout.Cells); cj++ {
			if c.Rect.Overlaps(s.Layout.Cells[cj].Rect) {
				t.Errorf("cells %v and %v overlap", c.Rect, s.Layout.Cells[cj].Rect)
			}
		}
		for _, m := range c.Members {
			placed[m]++
		}
	}
	for id := range s.onShow {
		i, ok := s.Index(id)
		if ok && placed[i] != 1 {
			t.Errorf("%s is on show and placed %d times", id, placed[i])
		}
	}
	if !image.Rect(0, 0, s.Layout.Size.X, s.Layout.Size.Y).Eq(image.Rect(0, 0, 12*SlotWidth, s.Layout.Size.Y)) {
		t.Errorf("the surface is %v wide, want 12 slots", s.Layout.Size)
	}
	mixer := s.Layout.Cells[cellOf(s, "mix-sl-g1")]
	if mixer.Kind != CellPins || len(mixer.Pins.RowNames) != 6 || mixer.Pins.RowNames[0] != "spk L" || mixer.Pins.ColumnNames[0] != "cl" {
		t.Errorf("the Mixer is %d with rows %q", mixer.Kind, mixer.Pins.RowNames)
	}
}

func TestTurningAKnobOnTheSurfaceTurnsTheRacksControl(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	i, ok := s.Index("gen-x-lvl")
	if !ok {
		t.Fatal("no gen-x-lvl")
	}
	c := s.Controls[i]
	v := Dragged(&c, Turn(&c), 0, -DragTravel/10, false)
	if err := s.Set(i, v); err != nil {
		t.Fatal(err)
	}
	ctls, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	for _, rc := range ctls {
		if rc.ID == "gen-x-lvl" {
			want, err1 := strconv.ParseFloat(c.Value, 64)
			got, err2 := strconv.ParseFloat(rc.Value, 64)
			if err1 != nil || err2 != nil {
				t.Fatalf("values %q and %q", c.Value, rc.Value)
			}
			if got != want+10 {
				t.Errorf("the rack's gen-x-lvl is %v after turning it up a tenth from %v", got, want)
			}
		}
	}
}

func TestACellLeadsWithThePagesBiggestPart(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"gen-x-lvl", "gen-x-wave"} {
		if got := s.Controls[s.Shown(cellOf(s, want))].ID; got != want {
			t.Errorf("%s's cell leads with %s", want, got)
		}
	}
}

func TestPinsTakeThePagesOrder(t *testing.T) {
	r := fakeRackNew()
	// The page puts g4 first and the sr row on top.
	for id := range r.shown {
		var x, y float64
		switch {
		case id == "mix-sl-g4" || id == "mix-sr-g4":
			x = 1
		case len(id) > 7 && id[:4] == "mix-":
			x = 10
		}
		if len(id) > 6 && id[:6] == "mix-sr" {
			y = 1
		} else {
			y = 5
		}
		r.shown[id] = [4]float64{x, y, 1, 1}
	}
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	g := s.Layout.Cells[cellOf(s, "mix-sl-g1")].Pins
	if g.RowNames[0] != "spk sr" || g.ColumnNames[0] != "g4" || g.ColumnNames[1] != "g1" {
		t.Errorf("rows %q, columns %q", g.RowNames, g.ColumnNames)
	}
}
