package rasterview

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

// The brush leaves what one that writes all of itself at every step does.
func TestTheBrushLeavesWhatAWholeOneDoes(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a picture's lines
	for wide := 1; wide <= 7; wide++ {
		at := image.Rect(-9, 5, 71, 65)
		got, want := image.NewRGBA(at), image.NewRGBA(at)
		b := brushOf(got, wide)
		x, y := 20, 30
		for step := range 6000 {
			switch {
			case step%97 == 0: // the next line starts elsewhere, off the picture too
				x, y = r.IntN(120)-30, r.IntN(100)-15
			case step%5 != 0: // and some steps stay on the pixel
				x, y = x+r.IntN(3)-1, y+r.IntN(3)-1
			case step%11 == 0:
				x, y = x+r.IntN(2*wide+1)-wide, y+r.IntN(2*wide+1)-wide
			}
			c := [3]float32{r.Float32() * 1.2, r.Float32(), r.Float32() - 0.1}
			b.put(x, y, c)
			px := color.RGBA{uint8(clamp01(c[0]) * 255), uint8(clamp01(c[1]) * 255), uint8(clamp01(c[2]) * 255), 255}
			for by := y - (wide-1)/2; by < y-(wide-1)/2+wide; by++ {
				for bx := x - (wide-1)/2; bx < x-(wide-1)/2+wide; bx++ {
					if (image.Point{X: bx, Y: by}).In(at) {
						want.SetRGBA(bx, by, px)
					}
				}
			}
		}
		b.lift()
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Errorf("a brush %d wide leaves another picture", wide)
		}
	}
}

func BenchmarkThickPath(b *testing.B) {
	const n = 50000
	r := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // a picture's lines
	v := make([]float32, 0, 3*n)
	x, y := float32(0), float32(0)
	for range n {
		x, y = min(max(x+r.Float32()*0.04-0.02, -1), 1), min(max(y+r.Float32()*0.04-0.02, -1), 1)
		v = append(v, x, y, 0)
	}
	idx := make([]uint16, 0, 2*n)
	for i := range n - 1 {
		idx = append(idx, uint16(i), uint16(i+1)) //nolint:gosec // under 65536
	}
	dst := image.NewRGBA(image.Rect(0, 0, 1280, 960))
	for b.Loop() {
		View{LineWidth: 4}.RenderColors(dst, v, idx, Gradient{}, nil, nil)
	}
}
