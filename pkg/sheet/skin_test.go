package sheet

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/geom"
)

func flatSheet(trim float64) Sheet {
	return Sheet{At: func(u, v float64) Point { return Point{4 * (u - 0.5), v - 0.5, 0} }, Along: 8, Across: 8, Fine: 1, Trim: trim}
}

func area(s geom.Skin) (sum float64) {
	for t := s.Triangles; len(t) >= 3; t = t[3:] {
		a, b, c := skinAt(&s, t[0]), skinAt(&s, t[1]), skinAt(&s, t[2])
		sum += math.Abs((b[0]-a[0])*(c[1]-a[1])-(c[0]-a[0])*(b[1]-a[1])) / 2
	}
	return sum
}

func TestSkinCoversTheSheet(t *testing.T) {
	var out geom.Skin
	flatSheet(0).SkinWrapped(&out)
	if got := area(out); math.Abs(got-4) > 1e-6 {
		t.Errorf("the skin covers %g, want 4", got)
	}
	// Four times as long as it is high takes the 16:9 picture twice.
	most := float32(0)
	for v := out.Vertices; len(v) > 0; v = v[5:] {
		most = max(most, v[3])
	}
	if most != 2 {
		t.Errorf("the picture is there %g times, want 2", most)
	}
}

func TestSkinIsTrimmedAtTheRim(t *testing.T) {
	var out geom.Skin
	s := flatSheet(0.4)
	s.SkinWrapped(&out)
	for _, n := range out.Triangles {
		p := skinAt(&out, n)
		if r := math.Hypot(p[0], p[1]); r > 0.4001 {
			t.Fatalf("a corner is %g out, past the rim", r)
		}
		// The picture stays where it was on what is left.
		if got, want := float64(out.Vertices[5*int(n)+4]), p[1]+0.5; math.Abs(got-want) > 1e-5 {
			t.Fatalf("v is %g at y %g, want %g", got, p[1], want)
		}
	}
	if got, want := area(out), math.Pi*0.16; math.Abs(got-want) > 0.01 {
		t.Errorf("the disk covers %g, want %g", got, want)
	}
}
