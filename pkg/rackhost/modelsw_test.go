package rackhost

import (
	"testing"
)

// legends is what the head's switch legends say now.
func legends(t *testing.T, r *Rack) [3]string {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	var out [3]string
	for i, id := range []string{"model-sw-0", "model-sw-1", "model-sw-2"} {
		j, ok := r.legendItem[id]
		if !ok {
			t.Fatalf("no legend found for %s", id)
		}
		out[i] = r.pic.Items[j].Text
	}
	return out
}

// The head's switches say what they do for the model on show.
func TestTheSwitchLegendsFollowTheModel(t *testing.T) {
	r, _ := idleRack(t, "pong")
	if got := legends(t, r); got != [3]string{"rset", "", ""} {
		t.Errorf("Pong's switches read %q", got)
	}
	set(t, r, r.selector, "globe")
	if got := legends(t, r); got != [3]string{} {
		t.Errorf("a globe's switches read %q", got)
	}
}

// Pong's rset is momentary: it restarts the game and springs back.
func TestPongsResetSpringsBack(t *testing.T) {
	r, c := idleRack(t, "pong")
	looks(t, r, c, 0.2)
	set(t, r, "model-sw-0", "1")
	if r.value("model-sw-0") != "0" {
		t.Error("rset stayed down")
	}
}

// A model switch the model has no use for is faded as the page fades it,
// and shown whole again when a model takes it.
func TestAnUnusedModelSwitchIsFaded(t *testing.T) {
	r := newRack(t)
	box := r.pic.Ctls["model-sw-2"]
	opacities := func() (out []float64) {
		for _, it := range r.pic.Items {
			if it != nil && inside(it, box) {
				out = append(out, it.Opacity)
			}
		}
		return out
	}
	r.modelSwitchFade("model-sw-2", true)
	for _, op := range opacities() {
		if op != modelSwitchFadedOpacity {
			t.Fatalf("faded: %v", opacities())
		}
	}
	r.modelSwitchFade("model-sw-2", false)
	for _, op := range opacities() {
		if op != 0 {
			t.Fatalf("whole: %v", opacities())
		}
	}
}
