package harmony

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rasterview"
)

func torusHear(t *Torus, seconds float64, sound []float32) {
	const block = 48000 / 60
	for i := range int(seconds * 60) {
		from := (i * block) % (len(sound) - block)
		t.Listener.Hear(sound[from:from+block], 48000)
		t.Advance(1.0 / 60)
	}
}

func surfaceFinite(t *testing.T, name string, s *rasterview.Surface, reach float64) {
	t.Helper()
	if len(s.Verts)%5 != 0 || len(s.Faces)%3 != 0 || len(s.Faces) == 0 || s.Pic == nil {
		t.Fatalf("%s: %d floats, %d indices", name, len(s.Verts), len(s.Faces))
	}
	for i := 0; i < len(s.Verts); i += 5 {
		x, y, z := float64(s.Verts[i]), float64(s.Verts[i+1]), float64(s.Verts[i+2])
		if r := math.Hypot(math.Hypot(x, y), z); math.IsNaN(r) || r > reach {
			t.Fatalf("%s: a point %v out, past the reach of %v", name, r, reach)
		}
		if u, v := float64(s.Verts[i+3]), float64(s.Verts[i+4]); math.IsNaN(u+v) || min(u, v) < 0 || max(u, v) > 1 {
			t.Fatalf("%s: texture place %v, %v", name, u, v)
		}
	}
	for _, f := range s.Faces {
		if int(f) >= len(s.Verts)/5 {
			t.Fatalf("%s: a triangle of a point there is not", name)
		}
	}
}

// Every note has a place of its own, and its thirds and fifth are a step away.
func TestTorusPlaces(t *testing.T) {
	seen := map[[2]float64]int{}
	for p := range Classes {
		at := placeOf(p)
		if q, taken := seen[at]; taken {
			t.Errorf("notes %d and %d are both at %v", p, q, at)
		}
		seen[at] = p
		for _, iv := range intervals {
			want := [2]float64{at[0] + iv.step[0], at[1] + iv.step[1]}
			to := nearest(placeOf((p+iv.up)%Classes), want)
			if math.Hypot(to[0]-want[0], to[1]-want[1]) > 1e-9 {
				t.Errorf("note %d up %d is at %v, not a step of %v away", p, iv.up, to, iv.step)
			}
		}
	}
}

func TestTorusSilence(t *testing.T) {
	torus := NewTorus()
	torusHear(torus, 1, make([]float32, 48000))
	surfaceFinite(t, "silence", torus.Surface(), torus.Reach())
	if len(torus.stops) != 0 {
		t.Errorf("silence made a path of %d chords", len(torus.stops))
	}
}

// A chord is one triangle, and faces the front once it has been held.
func TestTorusTurnsToItsChord(t *testing.T) {
	still := len(NewTorus().Surface().Faces)
	torus := NewTorus()
	torus.Follow = 1
	torusHear(torus, 1.5, piano(0, 48000, 0.1, 60, 64, 67))
	s := torus.Surface()
	surfaceFinite(t, "C major", s, torus.Reach())
	if got := (len(s.Faces) - still) / 3; got != 64 {
		t.Errorf("C major lights %d small triangles, not the 64 of one chord", got)
	}
	to := torus.stops[len(torus.stops)-1]
	if d := math.Hypot(torus.turn[0]-to[0], torus.turn[1]-to[1]); d > 0.1 {
		t.Errorf("the torus is %v steps from its chord", d)
	}
	torus.Follow = 0
	torusHear(torus, 1.5, piano(0, 48000, 0.1, 60, 64, 67))
	if d := math.Hypot(torus.turn[0], torus.turn[1]); d > 0.1 {
		t.Errorf("not following, the torus is %v steps from rest", d)
	}
}

// A progression is a path, and silence fades it.
func TestTorusPath(t *testing.T) {
	torus := NewTorus()
	torusHear(torus, 1, piano(0, 48000, 0.1, 60, 64, 67))
	torusHear(torus, 1, piano(0, 48000, 0.1, 57, 60, 64))
	torusHear(torus, 1, piano(0, 48000, 0.1, 53, 57, 60))
	if len(torus.stops) != 3 {
		t.Fatalf("three chords made %d stops", len(torus.stops))
	}
	surfaceFinite(t, "path", torus.Surface(), torus.Reach())
	torusHear(torus, fadeTime+2, make([]float32, 48000))
	if torus.fading != 0 {
		t.Errorf("after silence %v of the path is left", torus.fading)
	}
}

func BenchmarkTorus(b *testing.B) {
	torus := NewTorus()
	torusHear(torus, 1, piano(0, 48000, 0.1, 60, 64, 67, 70))
	for b.Loop() {
		torus.Advance(1.0 / 60)
		torus.Surface()
	}
}

func BenchmarkListener(b *testing.B) {
	l, sound := NewListener(), piano(0, 48000, 0.1, 60, 64, 67, 70)
	for i := 0; b.Loop(); i++ {
		from := i % 60 * 735
		l.Hear(sound[from:from+735], 48000)
		l.Advance(1.0 / 60)
	}
}

// The outline holds every note's disc and the path at any turn, so that a view
// filled with it cuts nothing off.
func TestTorusOutline(t *testing.T) {
	torus := NewTorus()
	for i := range Classes {
		torus.Listener.Level[i] = 1
	}
	for _, fat := range []float64{0.2, 0.52, 0.8} {
		torus.Fat = fat
		high, wide := 0.0, 0.0
		for _, p := range torus.Outline() {
			high, wide = max(high, math.Abs(p[1])), max(wide, math.Abs(p[0]))
		}
		for k := range 24 {
			torus.turn = [2]float64{float64(k) / 6, float64(k) / 8}
			s := torus.Surface()
			for i := 0; i < len(s.Verts); i += 5 {
				if x, y := math.Abs(float64(s.Verts[i])), math.Abs(float64(s.Verts[i+1])); y > high*1.01 || x > wide*1.01 {
					t.Fatalf("fat %v: a point at %v, %v, past the outline's %v, %v", fat, x, y, wide, high)
				}
			}
		}
	}
}

// The outline is made again only when it is another, and then as a new slice,
// which is how those who measure it know.
func TestOutlineIsKeptUntilItChanges(t *testing.T) {
	torus := NewTorus()
	was := torus.Outline()
	torus.turn = [2]float64{1, 2}
	torus.Listener.Level[3] = 1
	if now := torus.Outline(); &now[0] != &was[0] {
		t.Error("made again with nothing of it changed")
	}
	for name, change := range map[string]func(){"tube": func() { torus.Fat = 0.7 }, "look": func() { torus.Beamed = !torus.Beamed }} {
		was = torus.Outline()
		change()
		if &torus.Outline()[0] == &was[0] {
			t.Errorf("another %s has the old outline", name)
		}
	}
}
