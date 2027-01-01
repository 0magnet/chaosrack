package rackhost

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// sourcedRack is a rack with model on the screen and inner the TV's picture.
func sourcedRack(t *testing.T, model, inner string) *Rack {
	t.Helper()
	r := insideRack(t, inner)
	set(t, r, r.selector, model)
	bankLook(t, r)
	return r
}

// innerLayer turns LAYER of r to the model inside.
func innerLayer(t *testing.T, r *Rack) *Rack {
	t.Helper()
	set(t, r, attractor.InsideLayer, attractor.InsideLayerInner)
	bankLook(t, r)
	return r
}

// bankLook reads the panel, which brings the bank up to now.
func bankLook(t *testing.T, r *Rack) *rackpic.Picture {
	t.Helper()
	p, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// bankHas are the bank's positions, in order, with the control that stands at each, "-"
// for an unassigned one and "" for one with nothing on it that says what it is.
func bankHas(r *Rack, p *rackpic.Picture) []string {
	out := make([]string, attractor.BankPagePositions)
	for at := range out {
		box, _ := r.bankSpot(at)
		for id, b := range p.Ctls {
			if boxesSame(b, box) {
				out[at] = id
			}
		}
		for _, it := range p.Items[r.outside:] {
			if it != nil && inside(it, box) && strings.Contains(it.Title, "Unassigned") {
				if out[at] != "" {
					out[at] += " and "
				}
				out[at] += "-"
			}
		}
	}
	return out
}

func faces(ids ...string) (out []string) {
	for _, id := range ids {
		out = append(out, id+bankFaceMark)
	}
	return out
}

// bankSays is the text of the display of the MODEL cell's name.
func bankSays(r *Rack) string {
	head, _ := r.bankHead()
	for _, it := range r.pic.Items[r.outside:] {
		if it != nil && it.Vertical != 0 && it.FontFace == "dmd" && inside(it, head) {
			return it.Text
		}
	}
	return ""
}

// The bank with Video on the screen has the TV's SOURCE first, then KIND and TUNE where
// SOURCE has them. With it on MODEL a second MODEL cell is in KIND's place, LAYER and the
// turn of that model stand last, and on its layer are its place in the picture and its knobs.
func TestTheBankOfVideoHasTheSourceControls(t *testing.T) {
	r := sourcedRack(t, "video", "lorenz")
	head := []string{videoBand + bankFaceMark, bankInside}
	last := faces(attractor.InsideLayer, attractor.InsideX, attractor.InsideY, attractor.InsideZ)
	knobs := append(faces(attractor.InsideFrame, attractor.InsidePosX, attractor.InsidePosY),
		"inside-lorenz-dt", "inside-lorenz-s", "inside-lorenz-r", "inside-lorenz-b", "inside-lorenz-intg")
	for layer, want := range map[string][]string{
		attractor.InsideLayerOuter: append(slices.Clone(head), "-", "-"),
		attractor.InsideLayerInner: append(slices.Clone(head), knobs...),
	} {
		set(t, r, attractor.InsideLayer, layer)
		got := bankHas(r, bankLook(t, r))
		if !slices.Equal(got[:len(want)], want) {
			t.Errorf("on %s the bank has\n%q, want\n%q", layer, got[:len(want)], want)
		}
		if end := got[len(got)-len(last):]; !slices.Equal(end, last) {
			t.Errorf("on %s the last positions are %q, want %q", layer, end, last)
		}
	}
	innerLayer(t, r)
	zoom, _ := r.bankSpot(attractor.BankHeadSpot)
	if box := r.pic.Ctls[attractor.InsideSize+bankFaceMark]; !boxesSame(box, zoom) {
		t.Errorf("ZOOM stands at %v, want %v", box, zoom)
	}
	if says := bankSays(r); says != "model" {
		t.Errorf("a bank of one page is named %q", says)
	}
	for source, want := range map[string][]string{
		videodeck.BandCamera: {videoBand + bankFaceMark, "-", "-", "-"},
	} {
		set(t, r, videoBand, source)
		if got := bankHas(r, bankLook(t, r)); !slices.Equal(got[:4], want) {
			t.Errorf("with SOURCE on %s the bank has %q, want %q", source, got[:4], want)
		}
	}
}

// KIND and TUNE are there once the rack has stations, on the sources that use them.
func TestTheBankOfVideoHasTheStationsKnobs(t *testing.T) {
	r, _ := televisionOn(t)
	set(t, r, r.selector, "video")
	source, kind, tune := videoBand+bankFaceMark, videoKindOf+bankFaceMark, videoTune+bankFaceMark
	for _, c := range []struct {
		band string
		want []string
	}{
		{videodeck.BandTest, []string{source, "-", tune, "-"}},
		{videodeck.BandTV, []string{source, kind, tune, "-"}},
	} {
		set(t, r, videoBand, c.band)
		if got := bankHas(r, bankLook(t, r)); !slices.Equal(got[:4], c.want) {
			t.Errorf("with SOURCE on %s the bank has %q, want %q", c.band, got[:4], c.want)
		}
	}
}

// The 0 button turns the knobs of the model inside alone, from either MODEL cell, and
// again brings the first page back.
func TestTheBankOfRuttEtraTurnsTheInnerKnobsAlone(t *testing.T) {
	r := innerLayer(t, sourcedRack(t, "ruttetra", "stereo"))
	var knobs []string
	for _, k := range attractor.InsideKnobs("stereo") {
		if attractor.InsideKnobPlaced(k.ID) {
			knobs = append(knobs, k.ID)
		}
	}
	turned := func(id string) bool { return id == "-" || slices.Contains(knobs, id) }
	first := bankHas(r, bankLook(t, r))
	at := slices.Index(first, knobs[0])
	if want := faces(attractor.InsideSize, attractor.InsidePosX, attractor.InsidePosY); at != len(want) || !slices.Equal(first[:at], want) || slices.ContainsFunc(first, func(id string) bool { return strings.HasPrefix(id, "rutt-") }) {
		t.Fatalf("the first page is %q", first)
	}
	if says := bankSays(r); says != "pg 1/2" {
		t.Errorf("the first page is named %q", says)
	}
	last := knobs[len(knobs)-1]
	set(t, r, last, "0.5")
	was := r.value(last)
	turn := func(cell string) {
		r.mu.Lock()
		defer r.mu.Unlock()
		if !r.press("set " + cell + "=" + attractor.SelectPage) {
			t.Fatalf("the 0 button of %s did nothing", cell)
		}
	}
	for _, cell := range []string{r.selector, bankInside} {
		turn(cell)
		second := bankHas(r, bankLook(t, r))
		for i := range first {
			if first[i] != second[i] && !(turned(first[i]) && turned(second[i])) {
				t.Errorf("position %d has %q, and %q on the second page", i, first[i], second[i])
			}
		}
		if second[at] == first[at] || !slices.Contains(second, last) {
			t.Errorf("the second page is\n%q, the first\n%q", second, first)
		}
		if says := bankSays(r); says != "pg 2/2" {
			t.Errorf("the second page is named %q", says)
		}
		if v := r.value(last); v != was {
			t.Errorf("a knob whose page came up stands at %s", v)
		}
		turn(cell)
		if again := bankHas(r, bankLook(t, r)); !slices.Equal(again, first) {
			t.Errorf("back on the first page the bank has\n%q, had\n%q", again, first)
		}
	}
	set(t, r, attractor.InsideLayer, attractor.InsideLayerOuter)
	for at, want := range map[string]string{"0": "model", "1": "lines"} {
		set(t, r, attractor.RuttColor, at)
		bankLook(t, r)
		if ro, ok := r.reads[attractor.RuttColor]; !ok || r.pic.Items[ro.item].Text != want {
			t.Errorf("the display of COLOR at %s does not say %s", at, want)
		}
	}
	set(t, r, attractor.InsideModel, "lorenz")
	innerLayer(t, r)
	if says := bankSays(r); says != "model" {
		t.Errorf("with a model whose knobs fit the bank is named %q", says)
	}
}

// A model that fits has its bank as the catalog does, and a 0 button that does nothing.
func TestABankOfOnePageIsAsItWas(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz")
	p := bankLook(t, r)
	for i, was := range r.cat.Banks["lorenz"].Items {
		if it := p.Items[r.outside+i]; was != nil && was.Mark != "" && it != nil && (it.X != was.X || it.Y != was.Y || it.Mark != was.Mark) {
			t.Fatalf("item %d of the bank is %q at %v, %v, and the catalog's %q at %v, %v", i, it.Mark, it.X, it.Y, was.Mark, was.X, was.Y)
		}
	}
	for _, it := range p.Items[r.outside:] {
		if it != nil && r.pageButton(it.Mark) && it.Opacity != bankDeadLight {
			t.Error("the 0 button is not dark")
		}
	}
	model := r.value(r.selector)
	r.mu.Lock()
	r.press("set " + r.selector + "=" + attractor.SelectPage)
	r.mu.Unlock()
	if r.value(r.selector) != model || r.paging.page != 0 {
		t.Error("the dead button turned something")
	}
}

// A face and the control it is of are one: each follows the other, on its displays, its
// ring and its pointer.
func TestAFaceIsTheControlItIsOf(t *testing.T) {
	r := innerLayer(t, sourcedRack(t, "video", "globe"))
	texts := func(id string) (out []string) {
		box := r.pic.Ctls[id]
		for _, i := range cellItems(r.pic.Items, box) {
			it := r.pic.Items[i]
			text := it.Text
			if it.Angle != nil {
				text += strconv.FormatFloat(*it.Angle, 'f', 1, 64)
			}
			if it.Glow != nil {
				text += " lit"
			}
			out = append(out, text)
		}
		return out
	}
	for _, c := range []struct{ turned, id, to string }{
		{attractor.InsideX, attractor.InsideX, "37"},
		{attractor.InsideX + bankFaceMark, attractor.InsideX, "-90"},
		{attractor.InsideFrame + bankFaceMark, attractor.InsideFrame, r.ctls[r.byID[attractor.InsideFrame]].Options[1]},
	} {
		if err := r.Set(c.turned, c.to); err != nil {
			t.Fatal(err)
		}
		if got := r.value(c.id); got != c.to {
			t.Errorf("%s turned to %s has %s at %s", c.turned, c.to, c.id, got)
		}
		if _, err := r.PictureChanges(r.pic.Gen); err != nil {
			t.Fatal(err)
		}
		if of, face := texts(c.id), texts(c.id+bankFaceMark); !slices.Equal(of, face) || len(of) < 10 {
			t.Errorf("%s shows\n%q and its face\n%q", c.id, of, face)
		}
	}
	all, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(all, func(c racktui.Control) bool { return bankOnly(c.ID) }) {
		t.Error("the list of controls has a face in it")
	}
}

// The second MODEL cell picks the model that is the picture, by its category and its
// buttons too, and names it.
func TestTheSecondModelCellPicksThePicture(t *testing.T) {
	r := sourcedRack(t, "video", "globe")
	says := func() (category, name string) {
		m := r.modelAt[bankInside]
		return r.pic.Items[m.category].Text, r.pic.Items[m.name].Text
	}
	if err := r.Set(bankInside, "lorenz"); err != nil {
		t.Fatal(err)
	}
	bankLook(t, r)
	if v := r.value(attractor.InsideModel); v != "lorenz" {
		t.Fatalf("the module's MODEL is at %s", v)
	}
	if category, name := says(); category != "Classics" || name != "Lorenz" {
		t.Errorf("it says %q, %q", category, name)
	}
	models := attractor.InsideModels("")
	for step, want := range map[string]string{attractor.SelectNext: models[slices.Index(models, "lorenz")+1], attractor.SelectPrevious: "lorenz"} {
		_ = want
		r.mu.Lock()
		r.press("set " + bankInside + "=" + step)
		r.mu.Unlock()
		bankLook(t, r)
	}
	if v := r.value(attractor.InsideModel); v != "lorenz" {
		t.Errorf("a step on and one back come to %s", v)
	}
	if headings := r.OptionHeadings(bankInside); len(headings) != len(models) || !slices.Contains(headings, "Classics") {
		t.Errorf("its list has headings %q", headings)
	}
}

// The knobs of the model inside are its own: they turn the picture and not the model on
// the screen, are in a link, go back with Reset All, and are at their defaults on another
// model.
func TestTheKnobsOfTheModelInside(t *testing.T) {
	r := sourcedRack(t, "video", "lorenz")
	shown := r.value("lorenz-r")
	set(t, r, "inside-lorenz-r", "99.5")
	if r.value("lorenz-r") != shown {
		t.Error("the model on the screen was turned")
	}
	r.mu.Lock()
	if got := r.videoIn.inside.knob(r)("lorenz-r"); got != 99.5 {
		t.Errorf("the picture has it at %v", got)
	}
	r.mu.Unlock()
	link := r.LinkNow()
	if !strings.Contains(link, "&ip.r=99.5") {
		t.Fatalf("the link is %s", link)
	}
	other := newRack(t)
	insideControls(other)
	if _, skipped, _, err := other.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	if v := other.value("inside-lorenz-r"); v != "99.5" {
		t.Errorf("the link puts it at %s", v)
	}
	if err := other.Set("inside-globe-twist", "1"); err == nil {
		t.Error("a knob of a model that is not inside was turned")
	}
	if err := other.ResetAll(); err != nil {
		t.Fatal(err)
	}
	if v := other.value("inside-lorenz-r"); v != other.calib["inside-lorenz-r"] {
		t.Errorf("Reset All leaves it at %s", v)
	}
	set(t, r, attractor.InsideModel, "globe", attractor.InsideModel, "lorenz")
	if v := r.value("inside-lorenz-r"); v != r.calib["inside-lorenz-r"] {
		t.Errorf("chosen again the model has it at %s", v)
	}
}

// A route turns a knob of the model inside, and the matrix has a row for each.
func TestARouteTurnsAKnobInside(t *testing.T) {
	r := sourcedRack(t, "video", "lorenz")
	if row := r.modRow("inside-lorenz-r"); row < 0 {
		t.Error("the Mod matrix has no row for it")
	}
	if err := r.Route("inside-lorenz-r", "st~0~0.5"); err != nil {
		t.Fatal(err)
	}
	if link := r.LinkNow(); !strings.Contains(link, "m.inside-lorenz-r=") {
		t.Errorf("the link is %s", link)
	}
	set(t, r, attractor.InsideModel, "globe")
	bankLook(t, r)
	if _, still := r.mod.routes["inside-lorenz-r"]; still || r.modRow("inside-lorenz-r") >= 0 {
		t.Error("the route outlived the model")
	}
	if at, _ := r.modDestAt("inside-globe-twist"); at < 0 {
		t.Error("the matrix has no row for the next model's")
	}
}

// Every model that can be inside has a cell for each knob of its own, that says where the
// knob stands and turns it.
func TestEveryModelInsideHasItsKnobs(t *testing.T) {
	r, alone := innerLayer(t, sourcedRack(t, "video", "globe")), newRack(t)
	for _, model := range attractor.InsideModels("") {
		set(t, r, attractor.InsideModel, model)
		shown := map[string]bool{}
		bankLook(t, r)
		for range r.paging.count {
			for id := range r.inBank {
				_, read := r.reads[id]
				shown[id] = shown[id] || read || r.ctls[r.byID[id]].IsSwitch
			}
			r.mu.Lock()
			r.bankTurn()
			r.mu.Unlock()
		}
		for _, k := range attractor.InsideKnobs(model) {
			if !attractor.InsideKnobPlaced(k.ID) {
				continue
			}
			if read, has := shown[k.ID]; !has {
				t.Errorf("%s: %s has no cell", model, k.ID)
			} else if !read {
				of := attractor.InsideKnobOf(k.ID)
				set(t, alone, alone.selector, model)
				if _, read = alone.reads[of]; read {
					t.Errorf("%s: the display of %s was not found, and that of %s was", model, k.ID, of)
				}
			}
		}
		if r.paging.page != 0 {
			t.Errorf("%s: after its last page the bank has page %d", model, r.paging.page)
		}
	}
}

// A knob that several models have turns with each of them inside, and has one default.
func TestAKnobOfSeveralModelsInsideTurnsWithEach(t *testing.T) {
	r := insideRack(t, "stereo")
	def := map[string]float32{}
	for _, model := range attractor.InsideModels("") {
		for _, k := range attractor.InsideKnobs(model) {
			if was, has := def[k.ID]; has && was != k.Def {
				t.Errorf("%s of %s is %v as it opens, and %v elsewhere", k.ID, model, k.Def, was)
			}
			def[k.ID] = k.Def
		}
	}
	shared := 0
	for id, of := range r.paging.insideOf {
		if len(of) < 2 || shared > 20 {
			continue
		}
		shared++
		for _, model := range of {
			set(t, r, attractor.InsideModel, model)
			if r.insideKnobRefused(id) {
				t.Errorf("%s is refused with %s inside", id, model)
			}
		}
	}
	if shared == 0 {
		t.Error("no two models share a knob")
	}
}

// With the spectrogram inside the rack's own knobs of it are in the bank, as the page has
// them lit there.
func TestTheSpectrogramInsideHasTheRacksKnobs(t *testing.T) {
	r := innerLayer(t, sourcedRack(t, "video", "spectrogram"))
	if _, shown := bankLook(t, r).Ctls["spect-win"]; !shown {
		t.Error("the spectrogram's window is not in the bank")
	}
}
