package rackhost

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// The cells of the Colors module go dark where they do nothing, as the page's do.
func TestTheColorCellsGoDark(t *testing.T) {
	r := newRack(t)
	says := func(id string) string {
		r.mu.Lock()
		defer r.mu.Unlock()
		ro, ok := r.reads[id]
		if !ok {
			t.Fatalf("%s has no display", id)
		}
		light, _ := r.cellLight(id)
		if it := r.pic.Items[ro.item]; light > 0 && (it.Text == "" || it.TextGlow == nil) || light == 0 && it.TextGlow != nil {
			t.Errorf("%s has the light %v and shows %q, glowing: %v", id, light, it.Text, it.TextGlow != nil)
		}
		label := ""
		for _, it := range r.pic.Items {
			if it != nil && it.Vertical != 0 && it.FontFace == "dmd" && inside(it, r.pic.Ctls[id]) && it.TextGlow != nil {
				label = it.Text
			}
		}
		if want := strings.ToLower(r.ctls[r.byID[id]].Label); light > 0 && label != want || light == 0 && label != "" {
			t.Errorf("with the light %v the name of %s is %q", light, id, label)
		}
		if light > 0 {
			return "lit"
		}
		return "dark"
	}
	for _, c := range []struct {
		model, src, colors                  string
		source, palette, period, shiftLight string
	}{
		{"lorenz", "2", "2", "lit", "lit", "dark", "lit"},
		{"lorenz", "2", "5", "lit", "lit", "lit", "lit"},
		{"lorenz", "5", "2", "lit", "dark", "dark", "dark"},
		{"spectrogram", "2", "5", "dark", "lit", "lit", "lit"},
	} {
		set(t, r, r.selector, c.model, "gradient-source", c.src, "gradient-colors", c.colors)
		got := [4]string{says("gradient-source"), says("gradient-colors"), says("rainbow-freq"), says("palette-shift")}
		if want := [4]string{c.source, c.palette, c.period, c.shiftLight}; got != want {
			t.Errorf("%s with SRC %s and MAP %s: %v, want %v", c.model, c.src, c.colors, got, want)
		}
	}
	set(t, r, r.selector, "lorenz", "gradient-source", "2", "phosphor", "1")
	if says("gradient-source") != "dark" || says("gradient-colors") != "dark" {
		t.Error("a phosphor leaves SRC or MAP lit")
	}
}

// A monitor draws the pictures of a frame the GPU drew, under its lines.
func TestAMonitorDrawsAPicture(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := range 40 * 40 {
		c := color.RGBA{R: 200, A: 255} // the left half; the right is blue
		if i%40 >= 20 {
			c = color.RGBA{B: 200, A: 255}
		}
		pic.SetRGBA(i%40, i/40, c)
	}
	for name, q := range map[string]sceneframe.Quad{
		"flat":      {Pic: pic, BL: [2]float32{0, 100}, BR: [2]float32{200, 100}},
		"scrolled":  {Pic: pic, BL: [2]float32{0, 100}, BR: [2]float32{200, 100}, Shift: 0.5},
		"triangles": {Pic: pic, Triangles: []float32{0, 100, 0, 0, 200, 100, 1, 0, 0, 0, 0, 1, 0, 0, 0, 1, 200, 100, 1, 0, 200, 0, 1, 1}},
	} {
		f := &sceneframe.Frame{Size: image.Pt(200, 100), Cells: []sceneframe.Cell{{At: image.Rect(0, 0, 200, 100), Quads: []sceneframe.Quad{q}}}}
		m := image.NewRGBA(image.Rect(0, 0, 50, 50))
		var mr monitorRaster
		mr.draw(m, f, image.Rectangle{Max: f.Size})
		left, right := m.RGBAAt(5, 25), m.RGBAAt(45, 25)
		if name == "scrolled" {
			left, right = right, left
		}
		if left.R != 200 || left.B != 0 || right.B != 200 || right.R != 0 {
			t.Errorf("%s: %v and %v", name, left, right)
		}
		if above := m.RGBAAt(25, 5); above.A != 0 {
			t.Errorf("%s: drawn past the frame: %v", name, above)
		}
	}
}

func BenchmarkMonitorPicture(b *testing.B) {
	pic := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	q := sceneframe.Quad{Pic: pic, BL: [2]float32{0, 1000}, BR: [2]float32{1900, 1000}}
	m := image.NewRGBA(image.Rect(0, 0, 230, 250))
	for b.Loop() {
		q.Raster(m, 0.12, image.Pt(0, 60))
	}
}
