package controlsurface

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/racktui"
)

// readerRack is a fakeRack that reads its controls into storage it is given.
type readerRack struct {
	*fakeRack
	given int
}

func (r *readerRack) ControlsInto(into []racktui.Control) ([]racktui.Control, error) {
	if cap(into) > 0 {
		r.given++
	}
	return append(into[:0], r.ctls...), nil
}

func TestTheControlsAreReadIntoTheReadingBefore(t *testing.T) {
	r := &readerRack{fakeRack: fakeRackNew()}
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	refreshed := func(want bool) {
		t.Helper()
		if changed, err := s.Refresh(); err != nil || changed != want {
			t.Errorf("changed %v, %v, want %v", changed, err, want)
		}
	}
	for range 3 {
		refreshed(false)
	}
	for _, v := range []string{"60", "70", "80"} {
		r.ctls[0].Value = v
		refreshed(true)
		if got := s.Controls[0].Value; got != v {
			t.Errorf("reads %s, want %s", got, v)
		}
		refreshed(false)
	}
	r.ctls[1].ID = "lvl2"
	refreshed(true)
	if i, ok := s.byID["lvl2"]; !ok || i != 1 {
		t.Error("a control of a new name is not found")
	}
	if r.given == 0 {
		t.Error("no storage is given back")
	}
}
