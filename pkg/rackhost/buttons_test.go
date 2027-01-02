package rackhost

import (
	"context"
	"maps"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// notPressed are the parts drawn as buttons are that only show something.
var notPressed = []string{"Gate lamp — ", "Tuned — ", "chord — the lowest note held", "Fine trim — ", "RR — ", "DET — ", "LAM — ", "Machine re-kicks", " — ", "The beam's circuit frequency"}

// buttonLike reports whether it is a button or a switch by its size and its title.
func buttonLike(it *rackpic.Item) bool {
	if it == nil || it.Fill == nil || it.W > 60 || it.H > 25 || it.W < 9 || it.H < 9 ||
		!strings.Contains(it.Title, " — ") || strings.Contains(it.Title, " / ") || strings.Contains(it.Title, "attractor parameter") {
		return false
	}
	title := it.Title
	if _, after, ok := strings.Cut(title, " · "); ok {
		title = after
	}
	return !slices.ContainsFunc(notPressed, func(p string) bool { return strings.HasPrefix(title, p) })
}

// buttonTaken reports whether a press at the middle of it is one of the rack's: a mark,
// or a control no larger than about it.
func (r *Rack) buttonTaken(it *rackpic.Item) bool {
	x, y := it.X+it.W/2, it.Y+it.H/2
	if _, _, option := r.optionAt(x, y); option || r.markAt(x, y) != "" || r.handAt(x, y) != "" {
		return true
	}
	b, ok := r.pic.Ctls[r.controlAt(x, y)]
	return ok && b[2]*b[3] < 3*it.W*it.H
}

// Every button drawn on the panel is one the rack takes, whatever the model: one the
// catalog has no mark for would do nothing, or step the knob beside it.
func TestEveryButtonIsTaken(t *testing.T) {
	r := presetRack(t, mapStore{})
	r.StationsSet(buttonPlayer{})
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := map[string]bool{}
	try := func(model string, items []*rackpic.Item) {
		for _, it := range items {
			if buttonLike(it) && !seen[it.Title] {
				seen[it.Title] = true
				if !r.buttonTaken(it) {
					t.Errorf("under %q nothing takes a press on %q", model, it.Title)
				}
			}
		}
	}
	try("", r.pic.Items[:r.outside])
	for i, model := range slices.Sorted(maps.Keys(r.cat.Banks)) {
		if i%32 == 0 {
			runtime.GC() // under js/wasm nothing else would, and it ran out of memory once
		}
		if slices.ContainsFunc(r.cat.Banks[model].Items, func(it *rackpic.Item) bool { return buttonLike(it) && !seen[it.Title] }) {
			r.useBank(model)
			try(model, r.pic.Items[r.outside:])
		}
	}
}

// buttonPlayer plays no station, and is there for the keys that play one.
type buttonPlayer struct{}

func (buttonPlayer) Open(string, bool) StationPlaying { return nil }
func (buttonPlayer) Missing() error                   { return nil }
func (buttonPlayer) Tracks(context.Context, string) ([]StationTrack, error) {
	return nil, nil
}
