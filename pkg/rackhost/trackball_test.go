package rackhost

import (
	"math"
	"testing"
)

// The X, Y and Z angles taken out of a pose build the same pose again.
func TestEulerXYZBuildsThePoseAgain(t *testing.T) {
	for _, a := range [][3]float64{{0.3, 1.1, -2}, {2.5, -0.4, 0.9}, {0, math.Pi / 2, 0.7}, {1, -math.Pi / 2, 0}} {
		m := rotX(a[0]).mul(rotY(a[1])).mul(rotZ(a[2]))
		x, y, z := m.eulerXYZ()
		back := rotX(x).mul(rotY(y)).mul(rotZ(z))
		for i := range 3 {
			for j := range 3 {
				if math.Abs(back[i][j]-m[i][j]) > 1e-9 {
					t.Fatalf("%v came back as %v, %v, %v", a, x, y, z)
				}
			}
		}
	}
}

// A drag across the middle of the scene turns the model about the screen's
// upright axis, a hundredth of a turn a pixel as the page's, and one begun at
// the rim rolls it about the screen's normal.
func TestADragTurnsTheModelAsThePagesTrackball(t *testing.T) {
	const w, h = 400.0, 200.0
	b := trackballBegin(w, h, 1, 200, 100)
	if b.roll {
		t.Fatal("a drag from the middle rolls")
	}
	got := b.move(w, h, 1, 250, 100, [3]float64{})
	if math.Abs(got[1]-0.5) > 1e-9 || got[0] != 0 || got[2] != 0 {
		t.Errorf("50 pixels across turned the model to %v, want Y 0.5", got)
	}
	b = trackballBegin(w, h, 1, 390, 100)
	if !b.roll {
		t.Fatal("a drag from the rim tilts")
	}
	got = b.move(w, h, 1, 390, 110, [3]float64{})
	if got[0] != 0 || got[1] != 0 || got[2] == 0 {
		t.Errorf("a drag round the rim turned the model to %v, want Z only", got)
	}
}

// A drag on the scene turns the model's angles, and the View knobs' pointers
// follow them.
func TestADragOnTheSceneTurnsTheModel(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	before := r.scene.angle
	for _, a := range []struct {
		kind string
		x    float64
	}{{"down", 180}, {"move", 210}, {"move", 240}, {"up", 240}} {
		if err := r.SceneAct(400, 200, 1, a.x, 100, a.kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	turn := 0.0
	for i := range 3 {
		turn += math.Abs(math.Remainder(r.scene.angle[i]-before[i], 2*math.Pi))
	}
	if turn < 0.3 {
		t.Errorf("a 60 pixel drag turned the model from %v to %v", before, r.scene.angle)
	}
}
