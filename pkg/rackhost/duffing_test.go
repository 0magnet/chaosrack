package rackhost

import "testing"

// The Duffing ring draws natively, and the Poincaré model after it draws its
// stroboscopic section.
func TestTheDuffingRingAndItsSectionDraw(t *testing.T) {
	const w, h = 200, 150
	r, c := idleRack(t, "duffing")
	watch(t, r, c, 0.2)
	img, err := r.Scene(w, h, 1)
	if err != nil {
		t.Fatal(err)
	}
	if n := litPixels(img.Px); n < 500 {
		t.Errorf("the Duffing ring lights %d pixels", n)
	}
	set(t, r, r.selector, "poincare")
	watch(t, r, c, 1)
	if r.analyzers.lastFlow != "duffing" {
		t.Fatalf("the section is of %q", r.analyzers.lastFlow)
	}
	if n := r.analyzers.sect.sect.Crossings(); n < 100 {
		t.Errorf("the section holds %d crossings", n)
	}
	img, err = r.Scene(w, h, 1)
	if err != nil {
		t.Fatal(err)
	}
	if n := litPixels(img.Px); n < 50 {
		t.Errorf("the section lights %d pixels", n)
	}
}
