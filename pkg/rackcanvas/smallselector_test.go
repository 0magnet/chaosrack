package rackcanvas

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

const harmonyCell = "fx-pit-harm"

// smallSelectorBench is the panel with HARMONY's small knob as the page draws it,
// whether or not the catalog was recorded with it.
func smallSelectorBench(t *testing.T) (b *fingerBench, i int, knob, name [2]float64) {
	t.Helper()
	recorded, err := rackcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	cat, pic := *recorded, *recorded.Picture
	cat.Picture, pic.Items = &pic, append([]*rackpic.Item(nil), pic.Items...)
	box := pic.Ctls[harmonyCell]
	small, show := -1, -1
	for k, it := range pic.Items {
		if it == nil || !itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
			continue
		}
		switch it.Mark {
		case "stepknob":
			small = k
		case "ustep":
			show = k
		}
	}
	if small < 0 || show < 0 {
		t.Fatal("HARMONY has no small knob in the catalog")
	}
	if _, drawn := pic.Ctls[attractor.HarmonySourceID]; !drawn {
		// The page has the display's place with the mark, and the display after it.
		it := *pic.Items[show]
		pic.Items[show] = &rackpic.Item{X: it.X, Y: it.Y, W: it.W, H: it.H, Mark: it.Mark}
		it.Text, it.FontFace, it.DotPitch, it.DotChars, it.Mark = "pitch", "dmd", 1.44, 8, ""
		pic.Items = append(pic.Items, &it)
		pointer, angle := *pic.Items[small+1], controlhand.StopDeg(0, 2)
		pointer.Angle = &angle
		pic.Items[small+1] = &pointer
		k := pic.Items[small]
		ctls := map[string][4]float64{attractor.HarmonySourceID: {k.X, k.Y, k.W, k.H}}
		for id, at := range pic.Ctls {
			ctls[id] = at
		}
		pic.Ctls = ctls
		d := attractor.ModuleControl(attractor.HarmonySourceID)
		c := racktui.Control{Value: d.SelectDef}
		c.ID, c.Label, c.IsSelect, c.SelectDef, c.PermaKey = d.ID, d.Label, true, d.SelectDef, d.PermaKey
		for _, o := range d.Options {
			c.Options, c.Labels = append(c.Options, o.Value), append(c.Labels, o.Text)
		}
		cat.Controls = append(append([]racktui.Control(nil), cat.Controls...), c)
	}
	r, err := rackhost.NewOf(&cat)
	if err != nil {
		t.Fatal(err)
	}
	surf, err := controlsurface.New(r)
	if err != nil {
		t.Fatal(err)
	}
	c := New(surf, false)
	c.pageLook = true
	b = &fingerBench{T: t, c: c, size: image.Pt(1024, 700), at: time.Unix(1000, 0)}
	c.now = func() time.Time { return b.at }
	b.draw()
	top := c.pageToDevice(box[0], box[1], 0, 0).Min
	c.offset[0] += float64(top.X - 300)
	c.offset[1] += float64(top.Y - 300)
	b.draw()
	i, ok := surf.Index(attractor.HarmonySourceID)
	if !ok {
		t.Fatal("no control")
	}
	k, s := pic.Items[small], pic.Items[show]
	return b, i, middleOf(c.pageToDevice(k.X, k.Y, k.W, k.H)), middleOf(c.pageToDevice(s.X, s.Y, s.W, s.H))
}

// harmonyShown is what the display beside the small knob says, and where the knob
// points.
func harmonyShown(b *fingerBench) (text string, angle float64) {
	b.Helper()
	b.draw()
	box, items := b.c.surf.Picture.Ctls[harmonyCell], b.c.surf.Picture.Items
	for k, it := range items {
		if it == nil || !itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
			continue
		}
		if it.DotChars > 0 && it.Vertical == 0 && it.Y > box[1]+box[3]/2 {
			text = strings.TrimSpace(it.Text)
		}
		if it.Mark == "stepknob" && items[k+1].Angle != nil {
			angle = *items[k+1].Angle
		}
	}
	return text, angle
}

func TestTheSmallKnobOfHarmonyChoosesItsSource(t *testing.T) {
	b, i, knob, name := smallSelectorBench(t)
	want := func(what, v, text string) {
		t.Helper()
		got, angle := harmonyShown(b)
		at := 0
		if v == "1" {
			at = 1
		}
		if to := controlhand.StopDeg(at, 2); math.Abs(math.Mod(angle-to, 360)) > 0.5 {
			t.Errorf("%s: the knob points at %g, want %g", what, angle, to)
		}
		if b.c.surf.Controls[i].Value != v || got != text {
			t.Errorf("%s: it is at %s and says %q, want %s and %q", what, b.c.surf.Controls[i].Value, got, v, text)
		}
	}
	want("as it opens", "0", "pitch")
	wheel := func(at [2]float64, button glterm.Button) {
		b.c.Pointer(glterm.MouseEvent{X: float32(at[0]), Y: float32(at[1]), Button: button, Action: glterm.Press})
	}
	wheel(knob, glterm.WheelDown)
	want("a notch down", "1", "sound")
	wheel(knob, glterm.WheelDown)
	want("a notch past the end", "1", "sound")
	wheel(knob, glterm.WheelUp)
	want("a notch up", "0", "pitch")

	far := (controlhand.StepDragPx + 2) * b.c.baseScale
	b.mouse(glterm.Press, knob[0], knob[1])
	b.mouse(glterm.Move, knob[0], knob[1]+far)
	b.mouse(glterm.Release, knob[0], knob[1]+far)
	want("a drag down", "1", "sound")
	b.finger(glterm.Press, knob[0], knob[1])
	b.finger(glterm.Move, knob[0], knob[1]-far)
	b.finger(glterm.Release, knob[0], knob[1]-far)
	want("a finger's drag up", "0", "pitch")

	b.mouse(glterm.Press, name[0], name[1])
	b.mouse(glterm.Release, name[0], name[1])
	if b.c.list == nil || b.c.list.id != attractor.HarmonySourceID {
		t.Fatal("a click on the name opened no list of its places")
	}
	if got := strings.Join(b.listed(), " "); got != "pitch sound" {
		t.Errorf("the list has %q", got)
	}
}

// The big knob keeps its step of 1, and the ↺ below puts the small knob back.
func TestHarmonyKeepsItsStepWithoutAStepKnob(t *testing.T) {
	b, i, _, _ := smallSelectorBench(t)
	big, _ := b.c.surf.Index(harmonyCell)
	step := b.c.surf.Controls[big].Step
	b.c.set(i, "1")
	box := b.c.surf.Picture.Ctls[harmonyCell]
	for _, it := range b.c.surf.Picture.Items {
		if it != nil && it.Mark == "steprst" && itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
			at := middleOf(b.c.pageToDevice(it.X, it.Y, it.W, it.H))
			b.mouse(glterm.Press, at[0], at[1])
			b.mouse(glterm.Release, at[0], at[1])
		}
	}
	if text, _ := harmonyShown(b); b.c.surf.Controls[i].Value != "0" || text != "pitch" {
		t.Errorf("after its reset it is at %s and says %q", b.c.surf.Controls[i].Value, text)
	}
	if got := b.c.surf.Controls[big].Step; got != step || got != 1 {
		t.Errorf("HARMONY's step went from %g to %g", step, got)
	}
}

func TestTheRacksLinkSaysWhereTheHarmonyIsFrom(t *testing.T) {
	b, i, _, _ := smallSelectorBench(t)
	r := b.c.surf.Rack().(*rackhost.Rack)
	from := func() string { b.draw(); return b.c.surf.Controls[i].Value }
	load := func(link string) {
		t.Helper()
		if _, _, _, err := r.LinkLoad(link, false); err != nil {
			t.Fatal(err)
		}
	}
	load("#lorenz&zho=1&zhh=5&zht=2")
	if from() != "1" {
		t.Error("an old link does not sound as it did")
	}
	if got := r.LinkNow(); !strings.Contains(got, "&zhf=1") {
		t.Errorf("the link is %s", got)
	}
	b.c.set(i, "0")
	link := r.LinkNow()
	if !strings.Contains(link, "&zhf=0") {
		t.Errorf("the link is %s", link)
	}
	load("#" + link)
	if from() != "0" {
		t.Error("a new link does not come back")
	}
	load("#lorenz&zho=1&zhh=5")
	if from() != "0" || strings.Contains(r.LinkNow(), "zhf") {
		t.Errorf("with HARMONY alone it is at %s and the link is %s", from(), r.LinkNow())
	}
}
