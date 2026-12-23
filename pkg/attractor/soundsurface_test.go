package attractor

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// soundPlayed is model key after secs of keys.
func soundPlayed(t *testing.T, key string, secs float64, keys ...int) Figure {
	t.Helper()
	f := NewSoundFigure(key)
	if f == nil {
		t.Fatalf("%s is no sound figure", key)
	}
	var fig Figure
	for n := range int(secs * 60) {
		x := make([]float32, 800)
		for _, k := range keys {
			hz := 440 * math.Pow(2, float64(k-69)/12)
			for i := range x {
				x[i] += float32(0.15 * math.Sin(2*math.Pi*hz*float64(n*800+i)/48000))
			}
		}
		f.Hear([4][]float32{x, x, nil, nil}, 48000)
		fig = f.FigureNext(1.0 / 60)
	}
	return fig
}

// Every sound figure takes all its model's knobs and draws in silence, before
// it has heard anything and with a chord, within its reach or, struck, near it.
func TestSoundFigures(t *testing.T) {
	for _, key := range SoundFigures {
		f := NewSoundFigure(key)
		for _, k := range ModelOf(key).Knobs {
			for _, v := range []float32{k.Min, k.Max, k.Def} {
				if !f.Set(k.ID, v) {
					t.Errorf("%s does not take %s", key, k.ID)
				}
				fig := f.FigureNext(1.0 / 60)
				if len(fig.Points) == 0 {
					t.Errorf("%s at %s %v draws nothing", key, k.ID, v)
				}
			}
		}
		for name, fig := range map[string]Figure{
			"never heard": NewSoundFigure(key).FigureNext(1.0 / 60),
			"silence":     soundPlayed(t, key, 0.5),
			"a chord":     soundPlayed(t, key, 1, 60, 64, 67),
		} {
			if s := fig.Surface; s != nil {
				for _, v := range s.Verts {
					if math.IsNaN(float64(v)) || math.Abs(float64(v)) > 2*f.Reach() {
						t.Fatalf("%s, %s: a vertex at %v", key, name, v)
					}
				}
			}
			for _, p := range fig.Points {
				if r := math.Hypot(math.Hypot(p[0], p[1]), p[2]); math.IsNaN(r) || r > 1.25*f.Reach() {
					t.Fatalf("%s, %s: a point %v out of a reach of %v", key, name, r, f.Reach())
				}
			}
		}
	}
}

// painted is fig's surface as a GPU with no depth buffer draws it: the
// triangles in the order they are given.
func painted(fig Figure, o DrawOptions) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, o.Width, o.Height))
	tris, pic := SurfaceTriangles(fig, o)
	w, h := float32(pic.Rect.Dx()), float32(pic.Rect.Dy())
	for ; len(tris) >= 12; tris = tris[12:] {
		a, b, c := tris[0:4], tris[4:8], tris[8:12]
		det := (b[0]-a[0])*(c[1]-a[1]) - (c[0]-a[0])*(b[1]-a[1])
		if det == 0 {
			continue
		}
		for y := max(int(min(a[1], b[1], c[1])), 0); y <= min(int(max(a[1], b[1], c[1])), o.Height-1); y++ {
			for x := max(int(min(a[0], b[0], c[0])), 0); x <= min(int(max(a[0], b[0], c[0])), o.Width-1); x++ {
				px, py := float32(x)+0.5, float32(y)+0.5
				wb := ((px-a[0])*(c[1]-a[1]) - (c[0]-a[0])*(py-a[1])) / det
				wc := ((b[0]-a[0])*(py-a[1]) - (px-a[0])*(b[1]-a[1])) / det
				if wa := 1 - wb - wc; wa >= 0 && wb >= 0 && wc >= 0 {
					u, v := wa*a[2]+wb*b[2]+wc*c[2], wa*a[3]+wb*b[3]+wc*c[3]
					img.SetRGBA(x, y, pic.RGBAAt(min(int(u*w), int(w)-1), min(int((1-v)*h), int(h)-1)))
				}
			}
		}
	}
	return img
}

// The native window's GPU draws the triangles farthest first, with no depth
// buffer: nearly the picture the depth buffer gives.
func TestSurfacesPaintInOrder(t *testing.T) {
	for _, key := range SoundFigures {
		fig := soundPlayed(t, key, 1.2, 60, 64, 67)
		if fig.Surface == nil {
			continue
		}
		o := DrawOptions{Width: 300, Height: 300}
		deep, flat := DrawFigure(fig, 300, 300, o), painted(fig, o)
		shown, wrong := 0, 0
		for y := range 300 {
			for x := range 300 {
				p := flat.RGBAAt(x, y)
				if p.A == 0 {
					continue
				}
				shown++
				if q := deep.RGBAAt(x, y); far(p, q) {
					wrong++
				}
			}
		}
		t.Logf("%s: %d of %d pixels differ", key, wrong, shown)
		if shown < 1000 || wrong > shown/25 {
			t.Errorf("%s: %d of %d pixels differ", key, wrong, shown)
		}
	}
}

func far(p, q color.RGBA) bool {
	d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return d(p.R, q.R)+d(p.G, q.G)+d(p.B, q.B) > 90
}
