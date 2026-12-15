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
	a := AreasOf(390, 844)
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
	if Step(0, 5, -1) != 0 || Step(4, 5, 1) != 4 || Step(2, 5, 1) != 3 {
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

func TestFit(t *testing.T) {
	if Fit(130, 390) != 3 || Fit(260, 390) != 1.5 || Fit(0, 390) != 1 {
		t.Error("fit wrong")
	}
}
