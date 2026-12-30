package rackhost

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// With BEHIND's B on, the Colors module, MODEL and the bank are the backdrop's,
// the model keeps its own, and off again each has what it was given.
func TestBackEditsTheBackdropsColors(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz", "auto-rotate", "0", "pause-sw", "1", "gradient-source", "1", "gradient-colors", "6", "edit-back", "1")
	if panelAt(t, r, "edit-back") != "0" {
		t.Error("B is on with nothing behind")
	}
	set(t, r, "bg-visual", "terminal")
	own := scenePicture(t, r, 160, 100).Px
	for same, tries := 0, 0; same < 10 && tries < 200; tries++ { // until the shell has said its prompt
		time.Sleep(20 * time.Millisecond)
		if now := scenePicture(t, r, 160, 100).Px; bytes.Equal(own, now) {
			same++
		} else {
			own, same = now, 0
		}
	}
	link := r.LinkNow()

	set(t, r, "edit-back", "1")
	if at := panelAt(t, r, "gradient-source"); at != "5" {
		t.Errorf("the backdrop's SRC is %q, not off", at)
	}
	if at := panelAt(t, r, r.selector); at != "terminal" {
		t.Errorf("MODEL shows %q", at)
	}
	r.mu.Lock()
	bank, model := r.grid.hand.panelOf, r.model()
	r.mu.Unlock()
	if bank != "terminal" || model != "lorenz" {
		t.Errorf("the bank is of %q and the model %q", bank, model)
	}
	if got := scenePicture(t, r, 160, 100).Px; !bytes.Equal(own, got) {
		t.Error("looking at the backdrop's colors changed the picture")
	}
	if now := r.LinkNow(); now != link {
		t.Errorf("the link is %q, was %q", now, link)
	}

	set(t, r, "gradient-source", "0", "gradient-colors", "8")
	if got := scenePicture(t, r, 160, 100).Px; bytes.Equal(own, got) {
		t.Error("the terminal behind keeps its colors")
	}
	set(t, r, r.selector, "globe")
	if at := panelAt(t, r, r.selector); at != "terminal" {
		t.Errorf("MODEL took %q for a backdrop", at)
	}
	set(t, r, r.selector, "desk")
	if v := r.value("bg-visual"); v != "desk" {
		t.Errorf("MODEL on the desk leaves %q behind", v)
	}
	set(t, r, "bg-visual", "terminal", "edit-back", "0")
	if a, b, m := panelAt(t, r, "gradient-source"), panelAt(t, r, "gradient-colors"), panelAt(t, r, r.selector); a != "1" || b != "6" || m != "lorenz" {
		t.Errorf("the model is back with SRC %s, MAP %s and MODEL %s", a, b, m)
	}
	link = r.LinkNow()
	if !strings.Contains(link, "&"+attractor.LinkBackPalette+"=0_8_") {
		t.Errorf("the link %q has no palette of the backdrop", link)
	}
	set(t, r, "edit-back", "1", "bg-visual", "")
	if panelAt(t, r, "edit-back") != "0" || panelAt(t, r, r.selector) != "lorenz" {
		t.Error("the panel is still on a backdrop that is gone")
	}
	if _, skipped, _, err := r.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatal(err, skipped)
	}
	r.mu.Lock()
	p := r.backPalette()
	r.mu.Unlock()
	if p.Source != 0 || p.Colors != 8 || p.Top != attractor.DefaultBackPalette.Top {
		t.Errorf("the link brings back %+v", p)
	}
}

// A backdrop spectrogram is in its own map, heat until it is set, whatever the
// model is in.
func TestTheSpectrogramBehindHasItsOwnMap(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz", "gradient-colors", "2")
	r.mu.Lock()
	defer r.mu.Unlock()
	if m := r.backPalette().Map(); m.Colors != attractor.DefaultBackPalette.Colors || m.Colors == r.mapNow().Colors {
		t.Errorf("behind is map %d, the model %d", m.Colors, r.mapNow().Colors)
	}
}
