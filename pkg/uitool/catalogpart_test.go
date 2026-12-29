//go:build !js

package uitool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// fakeModel is a model of a fakeRack: the group it is in, and its knobs.
type fakeModel struct {
	key, group string
	knobs      []string
}

// fakeRack is a page to record: knobs are built when their model is first chosen,
// displays move at every look, and a bank is whole only once it was waited for.
type fakeRack struct {
	models []fakeModel // the MODEL knob's
	family []fakeModel // the fam-x dial's, on the first of them
	others []string    // the other module's knobs
	bay3   string      // what the third bay's manual says
	wide   float64     // the bank's knobs' width

	built  []string
	locs   map[string]string
	on     string
	held   string // the model whose knobs stand there: off leaves the last one's
	looks  int
	waited time.Duration
}

const fakeSel = "bay-visual-0-sel-all"

func (f *fakeRack) all() []fakeModel { return slices.Concat(f.models, f.family) }

// group is the keys of the models of a group, in order.
func (f *fakeRack) group(name string) (keys []string) {
	for _, m := range f.models {
		if m.group == name {
			keys = append(keys, m.key)
		}
	}
	return keys
}

func (f *fakeRack) model(key string) fakeModel {
	for _, m := range f.all() {
		if m.key == key {
			return m
		}
	}
	return fakeModel{}
}

func (f *fakeRack) choose(key string) {
	f.on, f.waited = key, 0
	if key != "" {
		f.held = key
	}
	for _, k := range f.model(key).knobs {
		if !slices.Contains(f.built, k) {
			f.built = append(f.built, k)
		}
	}
}

// wait is time for the page: it numbers the bank on show once it is idle.
func (f *fakeRack) wait(d time.Duration) {
	if f.waited += d; f.waited >= bankSettle {
		for i, k := range f.model(f.held).knobs {
			f.locs[k] = fmt.Sprintf("1.%d.1", i)
		}
	}
}

func (f *fakeRack) Modules() ([]racksurface.Item, int, error) {
	return []racksurface.Item{{Section: "visual", Slots: 2}, {Section: "mod", Slots: len(f.others)}}, 12, nil
}

func (f *fakeRack) Controls() ([]racktui.Control, error) {
	f.looks++
	ctl := func(id, module, value string) racktui.Control {
		return racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id, Module: module}, Value: value}
	}
	sel := ctl(fakeSel, "visual", f.on)
	sel.IsSelect = true
	for _, m := range f.models {
		sel.Options = append(sel.Options, m.key)
	}
	out := []racktui.Control{sel}
	if len(f.family) > 0 {
		fam := ctl("fam-x", bankModule, f.family[0].key)
		fam.IsSelect = true
		for _, m := range f.family {
			fam.Options = append(fam.Options, m.key)
		}
		out = append(out, fam)
	}
	for _, id := range f.built {
		c := ctl(id, bankModule, "1")
		if c.Loc = f.locs[id]; id == "weight" {
			c.Options = sel.Options // a list with every model in it
		}
		out = append(out, c)
	}
	for _, id := range f.others {
		out = append(out, ctl(id, "mod", "0"))
	}
	return append(out, ctl("view-angle-y", "view", fmt.Sprint(f.looks))), nil
}

func (f *fakeRack) Set(id, value string) error {
	if id != fakeSel && id != "fam-x" {
		return fmt.Errorf("no control %s", id)
	}
	f.choose(value)
	return nil
}

func (f *fakeRack) SetEach(id string, values []string) error {
	for _, v := range values {
		if err := f.Set(id, v); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeRack) Picture() (*rackpic.Picture, error) {
	f.looks++
	black := 0
	p := &rackpic.Picture{Gen: f.looks, W: 1000, H: 900, Ctls: map[string][4]float64{fakeSel: {100, 210, 50, 50}}}
	// The model's name runs through its display.
	name := []rune(attractor.DisplayText(attractor.ModelLabel(f.on)) + "   ")
	text := string(name[:len(name)-3])
	if len(name) > 8+3 {
		shown := make([]rune, 8)
		for i := range shown {
			shown[i] = name[(f.looks+i)%len(name)]
		}
		text = strings.TrimRight(string(shown), " ")
	}
	p.Items = append(p.Items,
		&rackpic.Item{X: 110, Y: 220, W: 20, H: 10, Fill: &black, Text: text, FontFace: "dmd", DotChars: 8},
		&rackpic.Item{X: 60, Y: 10, W: 20, H: 10, Mark: "led lyap-led", Text: "+0.9/t"})
	// Its plain reading comes once it is measured, as lit dots in the display.
	if f.waited >= bankSettle {
		p.Items = append(p.Items, &rackpic.Item{X: 62, Y: 12, W: 8, H: 6, Mark: "mro"})
	}
	// The group's own selector points at the model.
	for i, m := range f.group(f.model(f.on).group) {
		if m == f.on {
			angle := float64(i)
			p.Items = append(p.Items, &rackpic.Item{X: 100, Y: 200, W: 9, H: 9, Angle: &angle})
		}
	}
	for i, k := range f.model(f.held).knobs {
		box := [4]float64{100 + 110*float64(i), 100, f.wide, 200}
		it := &rackpic.Item{X: box[0], Y: box[1], W: box[2], H: box[3], Text: k, Title: "knob of " + k}
		// The addresses come last, and a slow bank has no knobs at first.
		if f.waited >= bankSettle {
			it.Title = fmt.Sprintf("1.%d.1 · %s", i, it.Title)
		}
		if strings.HasSuffix(k, "slow") && f.waited <= bankSettle {
			continue
		}
		p.Items, p.Ctls[k] = append(p.Items, it), box
	}
	for range f.all() {
		p.Items = append(p.Items, nil) // where knobs not on show are
	}
	p.Items = append(p.Items, &rackpic.Item{X: 0, Y: 800, W: 40, H: 10, FontFace: "dseg", Text: fmt.Sprintf("%05.1f", float64(f.looks)), Title: "3.12.1.a · Timing / fps / LED readout"})
	for i, id := range f.others {
		box := [4]float64{50 * float64(i), 700, 40, 40}
		p.Items, p.Ctls[id] = append(p.Items, &rackpic.Item{X: box[0], Y: box[1], W: box[2], H: box[3], Text: id}), box
	}
	return p, nil
}

func (f *fakeRack) PictureWithin(box [4]float64) (*rackpic.Picture, error) {
	p, err := f.Picture()
	q := *p
	q.Items = nil
	for _, it := range p.Items {
		if it != nil && rackcatalog.InBank(it, box) {
			q.Items = append(q.Items, it)
		}
	}
	return &q, err
}

func (f *fakeRack) Manual(bay int) (racktui.ManualPage, error) {
	page := func(s string) (racktui.ManualPage, error) {
		return racktui.ManualPage{Mods: []manual.Module{{Name: s}}}, nil
	}
	switch bay {
	case 1:
		return page(fmt.Sprint("bank ", f.model(f.held).knobs))
	case 2:
		return page(fmt.Sprint("view ", len(f.model(f.held).knobs) > 1))
	case 3:
		return page(f.bay3)
	}
	return racktui.ManualPage{}, nil
}

// fakePage is a rack to record, after change.
func fakePage(change func(f *fakeRack)) *fakeRack {
	f := &fakeRack{
		models: []fakeModel{{"", "none", nil}, {"globe", "geometry", []string{"lon", "lat"}}, {"flame", "maps", []string{"weight", "gamma-slow", "vibrancy"}}, {"ruttetra", "picture", []string{"col", "src", "win"}}, {"sprotta", "flows", []string{"dt"}}},
		family: []fakeModel{{"sprotta", "flows", []string{"dt"}}, {"sprottb", "flows", []string{"dt", "b"}}},
		others: []string{"echo", "reverb"}, bay3: "the effects", wide: 100, locs: map[string]string{},
	}
	if change != nil {
		change(f)
	}
	f.choose("globe")
	return f
}

func fakeRecorder(f *fakeRack) *catalogRecorder {
	return &catalogRecorder{page: f, sleep: f.wait, tell: func(string, ...any) {}, spent: map[string]time.Duration{}}
}

func catalogText(t *testing.T, c *rackcatalog.Catalog) string {
	t.Helper()
	b, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A catalog made from the last one after a change is the one recorded whole, to
// the byte, and nothing but what changed was recorded for it.
func TestCatalogPartIsTheWhole(t *testing.T) {
	last, err := fakeRecorder(fakePage(nil)).whole()
	if err != nil {
		t.Fatal(err)
	}
	before := catalogText(t, last)
	for _, c := range []struct {
		name, models string
		recorded     int
		change       func(f *fakeRack)
	}{
		{"nothing", "ruttetra", 1, nil},
		{"a knob taken away", "ruttetra", 1, func(f *fakeRack) { f.models[3].knobs = []string{"src", "win"} }},
		{"a knob of the model it opens on", "globe", 2, func(f *fakeRack) { f.models[1].knobs = []string{"lon", "lat", "twist"} }},
		{"its only knob but one", "globe", 2, func(f *fakeRack) { f.models[1].knobs = []string{"lon"} }},
		{"one of a family", "sprottb", 1, func(f *fakeRack) { f.family[1].knobs = []string{"dt", "c"} }},
		{"a model not named", "ruttetra", 2, func(f *fakeRack) { f.models[2].knobs = []string{"weight", "vibrancy", "hue"} }},
		// The flame has a list of the models, and is beside it in its group.
		{"a new model", "mandelbrot", 4, func(f *fakeRack) {
			f.models = slices.Insert(f.models, 2, fakeModel{"mandelbrot", "maps", []string{"r"}})
		}},
		{"a new model next to off", "torus", 4, func(f *fakeRack) {
			f.models = slices.Insert(f.models, 1, fakeModel{"torus", "solids", []string{"tube"}})
		}},
		{"a model taken away", "ruttetra", 2, func(f *fakeRack) { f.models = slices.Delete(f.models, 3, 4) }},
	} {
		whole, err := fakeRecorder(fakePage(c.change)).whole()
		if err != nil {
			t.Fatal(c.name, err)
		}
		r := fakeRecorder(fakePage(c.change))
		part, err := r.part(last, strings.Split(c.models, ","))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if w, p := catalogText(t, whole), catalogText(t, part); w != p {
			t.Errorf("%s: the part is not the whole:\n%s\nand whole\n%s", c.name, p, w)
		}
		if r.recorded != c.recorded {
			t.Errorf("%s: %d banks recorded, want %d", c.name, r.recorded, c.recorded)
		}
		if catalogText(t, last) != before {
			t.Fatalf("%s: the last catalog was changed", c.name)
		}
	}
}

// A change to more than some models' banks is refused, with what it is.
func TestCatalogPartRefuses(t *testing.T) {
	last, err := fakeRecorder(fakePage(nil)).whole()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		why    string
		change func(f *fakeRack)
	}{
		{"the modules are others", func(f *fakeRack) { f.others = append(f.others, "chorus") }},
		{"the control delay of mod", func(f *fakeRack) { f.others[0] = "delay" }},
		{"the bank takes", func(f *fakeRack) { f.wide = 104 }},
		{"the bank takes", func(f *fakeRack) { f.models[3].knobs = append(f.models[3].knobs, "fourth") }},
		{"the control c is not as it was", func(f *fakeRack) { f.family[1].knobs = []string{"dt", "b", "c"} }},
		{"bay 3's page of the manual", func(f *fakeRack) { f.bay3 = "the effects, told again" }},
	} {
		if _, err := fakeRecorder(fakePage(c.change)).part(last, []string{"ruttetra"}); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("refused with %v, want one of %q", err, c.why)
		}
	}
	if _, err := fakeRecorder(fakePage(nil)).part(last, []string{"rutt"}); err == nil {
		t.Error("a model that is nowhere was taken")
	}
}

// Every bank of the committed catalog, taken out and recorded again as it is,
// goes back where it was: the merge changes nothing of a real rack's.
func TestCatalogMergePutsRealBanksBack(t *testing.T) {
	cat, err := rackcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	cat = catalogClone(cat)
	catalogStill(cat)
	want := catalogText(t, cat)
	o := &catalogOpened{mods: cat.Modules, perRow: cat.SlotsPerRow, ctls: cat.Controls, pic: cat.Picture, man: cat.Manual, sel: catalogSelector(cat.Controls)}
	offered := slices.Collect(maps.Keys(cat.Banks))
	for _, m := range []string{"ruttetra", o.sel.Value, "sprottd", "takens", ""} {
		was := cat.Banks[m]
		pages := slices.Clone(cat.Manual)
		for bay, pg := range was.Manual {
			pages[bay-1] = pg
		}
		b := &catalogBanks{ctls: cat.Controls, pics: map[string]*rackpic.Picture{m: {Items: was.Items, Ctls: was.Ctls}}, mans: map[string][][]manual.Module{m: pages}}
		got, err := catalogMerged(cat, o, b, offered)
		if err != nil {
			t.Fatalf("%q: %v", m, err)
		}
		got.From = cat.From
		if catalogText(t, got) != want {
			t.Errorf("%q: the catalog is not as it was", m)
		}
	}
}

func TestCatalogStillIsStill(t *testing.T) {
	for text, want := range map[string]string{"015.82": "00.00", "15.82": "00.00", "103.45": "00.00", "060.0": "000.0", "1016.7": "000.0"} {
		if got := readingAtRest(text); got != want {
			t.Errorf("%q rests at %q, want %q", text, got, want)
		}
	}
	for text, want := range map[string]string{"ouble Co": "Double C", "ver   Do": "Double C", "Double C": "Double C", "Sprott A": "Sprott A"} {
		if got := nameAtRest(text, "Double Cover", 8); got != want {
			t.Errorf("%q rests at %q, want %q", text, got, want)
		}
	}
	cat, err := rackcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	once := catalogClone(cat)
	catalogStill(once)
	twice := catalogClone(once)
	catalogStill(twice)
	var a, b bytes.Buffer
	if err := once.Encode(&a); err != nil {
		t.Fatal(err)
	}
	if err := twice.Encode(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Error("a catalog at rest is not at rest")
	}
}

// SWEEP's positions and tooltip are of the flow chosen before Bifurcation, so a
// new flow at the end of the list changed them, and a part was refused.
func TestCatalogStillForgetsTheFlowSwept(t *testing.T) {
	after := func(flow string, constants ...string) string {
		cat := &rackcatalog.Catalog{
			Picture:  &rackpic.Picture{},
			Controls: []racktui.Control{{ControlInfo: controlspec.ControlInfo{ID: sweepID, IsSelect: true}, Options: constants, Labels: constants}},
			Banks: map[string]*rackcatalog.Bank{"bifurcation": {Manual: map[int][]manual.Module{
				1: {{Name: "Model", Cells: []manual.Cell{{Loc: "1.3.2", Tip: "SWEEP " + flow, Keys: []string{sweepID + "-cell", sweepID}}}}},
			}}},
		}
		catalogStill(cat)
		return catalogText(t, cat)
	}
	if a, b := after("Custom equation"), after("Lorenz", "dt", "σ", "ρ", "β"); a != b {
		t.Errorf("the flow before Bifurcation is still told:\n%s\n%s", a, b)
	}
}

// The exponent on the monitor kept a recording from ever coming to rest on a
// loaded machine. A knob's reading of the same form is not live.
func TestExponentOnTheMonitorIsAtRest(t *testing.T) {
	for _, c := range []struct {
		it   rackpic.Item
		want string
	}{
		{rackpic.Item{Text: "+0.21"}, "--"},
		{rackpic.Item{Text: "-12.05"}, "--"},
		{rackpic.Item{Text: "+0.21", DotChars: 8}, "+0.21"},
		{rackpic.Item{Text: "+0.21", Title: "1.2.1 · twist"}, "+0.21"},
	} {
		if got := itemStill(&c.it, "sprottmore", [4]float64{}).Text; got != c.want {
			t.Errorf("%+v rests at %q, want %q", c.it, got, c.want)
		}
	}
}

// Pages that share the models give the catalog one page gives, to the byte.
func TestCatalogOfSeveralPagesIsThatOfOne(t *testing.T) {
	more := func(f *fakeRack) {
		for i := range 3 * bankRun {
			f.models = append(f.models, fakeModel{fmt.Sprint("extra", i), "maps", []string{fmt.Sprint("k", i%5), "gamma-slow"}})
			f.family = append(f.family, fakeModel{fmt.Sprint("sprott-", i), "flows", []string{"dt", fmt.Sprint("k", i%7)}})
		}
	}
	one, err := fakeRecorder(fakePage(more)).whole()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{2, 3} {
		var pages []*catalogRecorder
		for range n {
			pages = append(pages, fakeRecorder(fakePage(more)))
		}
		got, err := catalogWhole(pages)
		if err != nil {
			t.Fatal(err)
		}
		if catalogText(t, got) != catalogText(t, one) {
			t.Errorf("the catalog of %d pages is another", n)
		}
		for i, r := range pages {
			if r.recorded == 0 || r.recorded == len(one.Banks) {
				t.Errorf("page %d of %d recorded %d of %d banks", i+1, n, r.recorded, len(one.Banks))
			}
		}
	}
}

// restlessRack is a rack whose bank of one model keeps moving for a number of looks.
type restlessRack struct {
	*fakeRack
	model string
	moves int
}

func (f *restlessRack) PictureWithin(box [4]float64) (*rackpic.Picture, error) {
	p, err := f.fakeRack.PictureWithin(box)
	if f.on == f.model && f.moves > 0 {
		f.moves--
		p.Items = append(p.Items, &rackpic.Item{X: 100, Y: 100, W: 9, H: 9, Text: fmt.Sprint("moving ", f.moves)})
	}
	return p, err
}

// A bank that keeps moving is recorded after the others, and one that never rests
// does not lose them.
func TestCatalogLooksAgainAtABankThatMoves(t *testing.T) {
	want, err := fakeRecorder(fakePage(nil)).whole()
	if err != nil {
		t.Fatal(err)
	}
	for _, model := range []string{"flame", "sprottb"} {
		page := &restlessRack{fakePage(nil), model, 100}
		r := fakeRecorder(page.fakeRack)
		r.page = page
		if got, err := r.whole(); err != nil || catalogText(t, got) != catalogText(t, want) {
			t.Errorf("%s: with a bank that moved for a while: %v", model, err)
		}
		page = &restlessRack{fakePage(nil), model, 1 << 30}
		r = fakeRecorder(page.fakeRack)
		r.page = page
		got, err := r.whole()
		if err == nil || !strings.Contains(err.Error(), model) || got == nil {
			t.Fatalf("%s: with one that never rests: %v", model, err)
		}
		if got.Banks[model] != nil || len(got.Banks) != len(want.Banks)-1 {
			t.Errorf("%s: %d banks are left, want %d", model, len(got.Banks), len(want.Banks)-1)
		}
	}
}

// The MODEL display has the name of the first of a set for all of it.
func TestTheNameOfASetIsAtRest(t *testing.T) {
	for _, shown := range []string{"Sprott-J", "ott-Jafa", "ri   Spr"} {
		if got := namesAtRest(shown, "neamahshukur", 8); got != "Sprott-J" {
			t.Errorf("%q is at rest as %q", shown, got)
		}
	}
}
