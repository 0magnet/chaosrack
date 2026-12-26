package rackhost

import (
	"slices"
	"testing"
)

// keysLit is the keys of r that are sounding.
func keysLit(r *Rack) []int {
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	var out []int
	for m, on := range r.sound.keys.lit() {
		if on {
			out = append(out, m)
		}
	}
	slices.Sort(out)
	return out
}

func sceneDraw(t *testing.T, r *Rack) {
	t.Helper()
	if _, err := r.Scene(240, 160, 1); err != nil {
		t.Fatal(err)
	}
}

// TestOneKeyPlaysAChord has the torus's helper on, then another model on show.
func TestOneKeyPlaysAChord(t *testing.T) {
	r := newRack(t)
	set(t, r, "mode-select", "harmony", "harmony-chord", "1", "harmony-key", "7", "auto-rotate", "0")
	key := func(down bool) []int {
		r.KeyPlay("z", down)
		loopRun(r.sound, 0.05)
		return keysLit(r)
	}
	sceneDraw(t, r)
	first := key(true)
	if len(first) != 3 || first[2]-first[0] != 7 && first[2]-first[0] != 6 {
		t.Errorf("one key sounds %v", first)
	}
	if left := key(false); len(left) != 0 {
		t.Errorf("%v still held", left)
	}
	set(t, r, "mode-select", "lorenz")
	sceneDraw(t, r)
	if got := key(true); len(got) != 1 {
		t.Errorf("with no torus on show one key sounds %v", got)
	}
}

// TestAHandWalksTheTorus drags over the torus with PLAY on, and off.
func TestAHandWalksTheTorus(t *testing.T) {
	r := newRack(t)
	set(t, r, "mode-select", "harmony", "harmony-play", "1", "auto-rotate", "0")
	sceneDraw(t, r)
	act := func(x, y float64, kind string) []int {
		if err := r.SceneAct(240, 160, 1, x, y, kind, 0); err != nil {
			t.Fatal(err)
		}
		loopRun(r.sound, 0.05)
		return keysLit(r)
	}
	pose := r.viewAngle
	var chords [][]int
	for i := range 40 {
		kind := "move"
		if i == 0 {
			kind = "down"
		}
		if notes := act(90+1.5*float64(i), 110, kind); len(notes) > 0 && (len(chords) == 0 || !slices.Equal(notes, chords[len(chords)-1])) {
			chords = append(chords, notes)
		}
	}
	if len(chords) < 2 {
		t.Errorf("a drag over the torus played %v", chords)
	}
	if left := act(150, 110, "up"); len(left) != 0 {
		t.Errorf("%v still held", left)
	}
	sceneDraw(t, r)
	if r.viewAngle != pose {
		t.Error("playing turned the torus")
	}
	act(4, 4, "down") // beside it
	act(20, 9, "move")
	act(20, 9, "up")
	sceneDraw(t, r)
	if r.viewAngle == pose {
		t.Error("a drag beside the torus did not turn it")
	}
	pose = r.viewAngle
	set(t, r, "harmony-play", "0")
	sceneDraw(t, r)
	if notes := act(120, 110, "down"); len(notes) != 0 {
		t.Errorf("with PLAY off a press plays %v", notes)
	}
	act(130, 115, "move")
	act(130, 115, "up")
	sceneDraw(t, r)
	if r.viewAngle == pose {
		t.Error("with PLAY off a drag did not turn the torus")
	}
}

// TestAHandPicksABasin presses on the map, drags over its edge and turns it.
func TestAHandPicksABasin(t *testing.T) {
	r := newRack(t)
	set(t, r, "mode-select", "basins", "auto-rotate", "0")
	sceneDraw(t, r)
	act := func(x, y float64, kind string) {
		if err := r.SceneAct(240, 160, 1, x, y, kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	point := func() [2]float64 {
		r.mu.Lock()
		defer r.mu.Unlock()
		return [2]float64{r.number("basins-x"), r.number("basins-y")}
	}
	pose := r.viewAngle
	act(120, 80, "down")
	if p := point(); max(p[0], -p[0], p[1], -p[1]) > 0.02 {
		t.Errorf("a press in the middle picks %v", p)
	}
	act(140, 70, "move")
	if p := point(); p[0] < 0.1 || p[1] < 0.05 {
		t.Errorf("a drag to the right and up picks %v", p)
	}
	act(239, 80, "move")
	if p := point(); p[0] != 1 {
		t.Errorf("a drag over the edge picks %v", p)
	}
	act(239, 80, "up")
	sceneDraw(t, r)
	if r.viewAngle != pose {
		t.Error("picking turned the map")
	}
	was := point()
	set(t, r, "basins-hand", "1")
	act(120, 80, "down")
	act(150, 90, "move")
	act(150, 90, "up")
	if p := point(); p != was {
		t.Errorf("a hand that turns picked %v", p)
	}
}
