package rackcanvas

import (
	"image"
	"testing"

	"github.com/0magnet/progterm/glterm"
)

func optionSheetBench(t *testing.T, finger bool) *OptionSheet {
	t.Helper()
	l := OptionSheetList{Chosen: 1, Finger: finger, Near: [4]float64{700, 500, 40, 20}, Window: [2]float64{800, 600}, Scale: 2,
		Labels: []string{"off", "saw", "saw", ""}, Headings: []string{"", "waves", "waves", "waves"}}
	s, err := OptionSheetNew(l)
	if err != nil {
		t.Fatal(err)
	}
	if s.Draw() == nil {
		t.Fatal("the list was not drawn")
	}
	return s
}

// The list stays in the window, and a tap chooses by place, not by name.
func TestOptionSheetChoosesByPlace(t *testing.T) {
	for _, finger := range []bool{false, true} {
		s := optionSheetBench(t, finger)
		r := s.Rect()
		if r.Empty() || !r.In(image.Rect(0, 0, 1600, 1200)) {
			t.Fatalf("the list is at %v", r)
		}
		if s.Draw() != nil {
			t.Error("a list that did not change was drawn again")
		}
		rows := s.canvas.list.rows
		last := rows[len(rows)-2] // the second saw
		opened := s.canvas.list.openedAt
		s.canvas.list.openedAt = opened.Add(-2 * listDeafFor)
		e := glterm.MouseEvent{X: float32(r.Min.X + 20), Y: float32(r.Min.Y + last.y + last.h/2), Button: glterm.ButtonLeft, Action: glterm.Press}
		if finger {
			e.Mods = ModFinger
		}
		s.Pointer(e)
		if _, closed := s.Closed(); closed {
			t.Fatal("a press chose before it was let go")
		}
		e.Action = glterm.Release
		s.Pointer(e)
		if option, closed := s.Closed(); !closed || option != 2 {
			t.Errorf("chose %d, closed %v, want 2", option, closed)
		}
	}
}

// Escape and a press outside choose nothing.
func TestOptionSheetLeavesItAsItWas(t *testing.T) {
	s := optionSheetBench(t, false)
	s.Key(glterm.KeyDown)
	s.Key(glterm.KeyEscape)
	if option, closed := s.Closed(); !closed || option != -1 {
		t.Errorf("Escape gave %d, closed %v", option, closed)
	}
	s = optionSheetBench(t, true)
	s.Pointer(glterm.MouseEvent{X: 2, Y: 2, Button: glterm.ButtonLeft, Action: glterm.Press, Mods: ModFinger})
	if option, closed := s.Closed(); !closed || option != -1 {
		t.Errorf("a press outside gave %d, closed %v", option, closed)
	}
	s = optionSheetBench(t, false)
	s.Key(glterm.KeyDown)
	s.Key(glterm.KeyEnter)
	if option, closed := s.Closed(); !closed || option != 2 {
		t.Errorf("down and Enter gave %d, closed %v", option, closed)
	}
}
