package rackphone

import "testing"

// Auto lays out a narrow upright screen as a phone, and nothing else.
func TestOnByShape(t *testing.T) {
	for _, c := range []struct {
		w, h float64
		c    Choice
		want bool
	}{
		{390, 844, ChoiceAuto, true},
		{844, 390, ChoiceAuto, false},
		{1920, 1080, ChoiceAuto, false},
		{700, 1000, ChoiceAuto, false},
		{390, 844, ChoiceRack, false},
		{1920, 1080, ChoicePhone, true},
	} {
		if got := On(c.c, c.w, c.h); got != c.want {
			t.Errorf("%v at %vx%v: %v, want %v", c.c, c.w, c.h, got, c.want)
		}
	}
	if ChoiceOf("junk") != ChoiceAuto || ChoiceOf("rack") != ChoiceRack {
		t.Error("a kept choice read wrong")
	}
}

// The areas stack without gaps and fill the screen.
func TestAreasStack(t *testing.T) {
	a := AreasOf(390, 844, true)
	if a.Model.H < ModelMin || a.Tabs.Y != a.Model.H || a.Module.Y != a.Tabs.Y+TabsHeight || a.Module.Y+a.Module.H != 844 {
		t.Fatalf("areas %+v", a)
	}
	if a.PanelHeight() != 844-a.Model.H {
		t.Errorf("panel %v deep", a.PanelHeight())
	}
}

// A swipe left goes on, right goes back, and a mostly downward drag is a
// scroll, not a swipe.
func TestSwipe(t *testing.T) {
	if Swipe(-80, 10) != 1 || Swipe(80, -10) != -1 || Swipe(80, 70) != 0 || Swipe(20, 0) != 0 {
		t.Error("swipes read wrong")
	}
	one := func(int) int { return 1 }
	if Step(Spot{0, 0}, 5, one, -1) != (Spot{0, 0}) || Step(Spot{4, 0}, 5, one, 1) != (Spot{4, 0}) || Step(Spot{2, 0}, 5, one, 1) != (Spot{3, 0}) {
		t.Error("steps not held at the ends")
	}
}

// Tabs scroll to keep the current one in the strip.
func TestTabsKeepTheCurrentInView(t *testing.T) {
	const w, n = 390.0, 20
	for cur := range n {
		x, tw := TabsSpan(cur, n, cur, w)
		if x < 0 || x+tw > w+0.001 {
			t.Fatalf("tab %d at %v..%v, out of the strip", cur, x, x+tw)
		}
		if TabAt(x+tw/2, n, cur, w) != cur {
			t.Fatalf("tab %d not found at its middle", cur)
		}
	}
	if _, tw := TabsSpan(0, 2, 0, w); tw != w/2 {
		t.Errorf("two tabs %v wide, want half the strip", tw)
	}
}

// With the model hidden the tabs are at the top and the module fills the
// rest.
func TestAreasWithoutTheModel(t *testing.T) {
	a := AreasOf(390, 844, false)
	if a.Model.H != 0 || a.Tabs.Y != 0 || a.PanelHeight() != 844 {
		t.Fatalf("areas %+v", a)
	}
}

// A narrow module fills the width, magnified at most ScaleMax; a wide one
// is shown a few whole slots a page, each slot at least SlotMin wide, the
// last page ending at the module's end.
func TestPagesKeepSlotsWide(t *testing.T) {
	if p := PagesOf(130, 1, 390); p.Scale != ScaleMax || len(p.Starts) != 1 {
		t.Errorf("one slot: %+v", p)
	}
	if p := PagesOf(260, 2, 390); p.Scale != 1.5 || len(p.Starts) != 1 {
		t.Errorf("two slots: %+v", p)
	}
	const slot = 142.0
	p := PagesOf(10*slot, 10, 390)
	if len(p.Starts) != 4 || p.Width != 3*slot {
		t.Fatalf("ten slots: %+v", p)
	}
	if got := p.Scale * slot; got < SlotMin {
		t.Errorf("a slot %v wide, want at least %v", got, SlotMin)
	}
	if p.Width*p.Scale != 390 {
		t.Errorf("a page %v wide, want the screen's 390", p.Width*p.Scale)
	}
	want := []float64{0, 3 * slot, 6 * slot, 7 * slot}
	for i, s := range p.Starts {
		if s != want[i] {
			t.Errorf("page %d at %v, want %v", i, s, want[i])
		}
	}
	if p := PagesOf(0, 0, 390); p.Scale != 1 || len(p.Starts) != 1 {
		t.Errorf("no module: %+v", p)
	}
}

// Swipes go through a module's pages, then on to the next module's first,
// and back to the one before's last.
func TestStepThroughPages(t *testing.T) {
	pages := func(i int) int { return []int{1, 3, 2}[i] }
	s := Spot{}
	var got []Spot
	for range 7 {
		s = Step(s, 3, pages, 1)
		got = append(got, s)
	}
	want := []Spot{{1, 0}, {1, 1}, {1, 2}, {2, 0}, {2, 1}, {2, 1}, {2, 1}}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("forward %v, want %v", got, want)
		}
	}
	if b := Step(Spot{2, 0}, 3, pages, -1); b != (Spot{1, 2}) {
		t.Errorf("back from {2 0} to %v, want the last page of module 1", b)
	}
	if TabTitle("Keys", 1, 4) != "Keys 2/4" || TabTitle("View", 0, 1) != "View" {
		t.Error("tab titles wrong")
	}
}

func TestPageAt(t *testing.T) {
	p := PagesOf(1000, 10, 360) // three slots a page, the last overlapping
	for _, c := range []struct {
		x    float64
		want int
	}{{0, 0}, {299, 0}, {301, 1}, {899, 2}, {950, 3}, {1200, 3}} {
		if got := p.PageAt(c.x); got != c.want {
			t.Errorf("%v is on page %d, want %d", c.x, got, c.want)
		}
	}
}
