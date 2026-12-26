package flame

import (
	"image"
	"testing"
)

func benchPlayed(bend float64, v Variation, hits int) *histogram {
	s := ShapeDefault()
	s.Bend, s.Variation = bend, v
	g, h, w := gameOf(s), &histogram{half: [2]float64{HalfWide, HalfHigh}}, newWalker()
	h.fine.sized(960, 640)
	h.play(&w, &g, &[PaletteSteps][3]float32{}, hits)
	return h
}

func BenchmarkPlayLinear(b *testing.B) { benchPlayed(0, 0, b.N) }
func BenchmarkPlaySwirl(b *testing.B)  { benchPlayed(0.5, Swirl, b.N) }
func BenchmarkPlayHeart(b *testing.B)  { benchPlayed(0.5, Heart, b.N) }
func BenchmarkPlayJulia(b *testing.B)  { benchPlayed(0.5, Julia, b.N) }

func benchPaint(b *testing.B, hits int, whole bool) {
	h := benchPlayed(0.5, Swirl, hits)
	b.ResetTimer()
	for range b.N {
		var p painter
		w, high := p.begin(h, &Light{Gamma: 2, Vibrancy: 1}, whole)
		p.rows(image.NewRGBA(image.Rect(0, 0, w, high)), 0, high)
	}
}

func BenchmarkPaintFew(b *testing.B)  { benchPaint(b, 100_000, false) }
func BenchmarkPaintSome(b *testing.B) { benchPaint(b, 2_000_000, true) }
func BenchmarkPaintMany(b *testing.B) { benchPaint(b, 40_000_000, true) }
