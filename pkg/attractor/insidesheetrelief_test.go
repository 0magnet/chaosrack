package attractor

import (
	"image/color"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// sheetScan is a scan of so many lines that blanks nothing.
func sheetScan(lines int) videoin.RuttEtra {
	return videoin.RuttEtra{Lines: lines, Displace: 1, Contrast: 1}
}

// insideSheetMusic plays s seconds of notes that come and go, and has seen look at it after
// each frame.
func insideSheetMusic(t *testing.T, model string, seconds float64, seen func(s *InsideSheet)) {
	t.Helper()
	g := NewInsideModel(model)
	const frames = 60
	x, at := make([]float32, insideTestRate/frames), 0
	f := &GridModelFrame{Seconds: 1. / frames, Rate: insideTestRate, Trail: 2, Steps: 1, Scale: 1}
	for range int(seconds * frames) {
		for i := range x {
			now := float64(at) / insideTestRate
			hz := 300 * math.Pow(2, float64(int(now*9)*7%40)/12)
			x[i] = float32(0.6 * math.Exp(-14*math.Mod(now, 1./9)) * (math.Sin(2*math.Pi*hz*now) + 0.4*math.Sin(2*math.Pi*3.1*hz*now)))
			at++
		}
		f.Fresh = [4][]float32{x, x, nil, nil}
		g.Set(InsideKnob(model))
		g.Hear(f)
		g.Sheet().Listen(f.Seconds)
		seen(g.Sheet())
	}
}

// What a column of the spectrogram lifts a line by is the same from where it comes in to
// where it goes out.
func TestTheReliefOfTheSpectrogramMovesAlongUnchanged(t *testing.T) {
	for _, lines := range []int{4, 60, 170, 240} {
		type place struct {
			line, col int
		}
		heights := map[place]float32{}
		var l videoin.RuttEtraLines
		crossed, lit := 0, 0
		insideSheetMusic(t, modelSpectrogram.Key, 17, func(s *InsideSheet) {
			s.Scan(sheetScan(lines), false, &l)
			for i := 0; i < len(l.Vertices); i += 3 {
				u := (l.Vertices[i]/l.Aspect + 1) / 2
				if u <= 0 || u >= 1 {
					continue // the ends, which stay where they are
				}
				at := place{int((1 - l.Vertices[i+1]) / 2 * float32(lines)), int(math.Round(float64(u*insideSheetWide))) + s.count}
				z := l.Vertices[i+2]
				if was, had := heights[at]; had && was != z {
					t.Fatalf("with %d lines, line %d has %v where it had %v, %v of the way across", lines, at.line, z, was, u)
				}
				if heights[at] = z; z > 0 {
					lit++
				}
				if u < 0.02 {
					crossed++
				}
			}
		})
		if crossed == 0 || lit == 0 {
			t.Errorf("with %d lines %d points went all the way across and %d stood out", lines, crossed, lit)
		}
	}
}

// A tone of one column and one row lifts its line all the way to the top, however many
// lines there are and wherever it is.
func TestAPeakOfOneColumnKeepsItsHeight(t *testing.T) {
	for _, lines := range []int{60, 240} {
		s := newInsideSheet(modelSpectrogram.Key)
		s.rolling()
		col := make([]byte, 4*insideSheetHigh)
		col[4*137] = 255
		s.scroll([][]byte{col})
		dark := make([]byte, len(col))
		for k := range insideSheetWide - 1 {
			s.scroll([][]byte{dark})
			high, points := float32(-1), 0
			l := s.Scan(sheetScan(lines), false, nil)
			for i := 0; i < len(l.Vertices); i += 3 {
				if z := l.Vertices[i+2]; z > -0.5 && l.Vertices[i] > -l.Aspect && l.Vertices[i] < l.Aspect {
					high = max(high, z)
					points++
				}
			}
			if k > 6 && k < insideSheetWide-8 && (high != 0.5 || points != 1) {
				t.Fatalf("%d columns on, %d lines have %d points as high as %v", k, lines, points, high)
			}
		}
	}
}

// The lines reach from edge to edge of the picture, and none is lit where it is blanked.
func TestTheReliefFillsThePicture(t *testing.T) {
	for model := range insideSheetReaders {
		insideSheetMusic(t, model, 0.5, func(s *InsideSheet) {
			l := s.Scan(sheetScan(60), false, nil)
			low, high := float32(0), float32(0)
			for i := 0; i < len(l.Vertices); i += 3 {
				low, high = min(low, l.Vertices[i]), max(high, l.Vertices[i])
			}
			if low != -l.Aspect || high != l.Aspect {
				t.Fatalf("the lines of %s go from %v to %v of %v", model, low, high, l.Aspect)
			}
			if n := len(l.Vertices) / 3; n > math.MaxUint16+1 || len(l.Colors) != n || len(l.Indices) != 2*(n-60) {
				t.Fatalf("%s has %d points, %d colors and %d ends", model, n, len(l.Colors), len(l.Indices))
			}
		})
	}
}

// The relief is of the levels: every MAP gives the same one, in its own colors.
func TestTheReliefIsTheSameOnEveryMap(t *testing.T) {
	for model := range insideSheetReaders {
		s := insideSheetPlayed(t, model, 1, 440, 0.5)
		for _, deep := range []bool{false, true} {
			first := s.Scan(sheetScan(60), deep, nil)
			for colors := 2; colors < colormap.First+colormap.Len(); colors++ {
				for _, reverse := range []bool{false, true} {
					g := rasterview.DefaultGradient()
					g.Colors, g.Reverse, g.Shift = colors, reverse, 0.3
					s.ColorsSet(g)
					l := s.Scan(sheetScan(60), deep, nil)
					for i, v := range l.Vertices {
						if v != first.Vertices[i] {
							t.Fatalf("%s on MAP %d has %v where it opens with %v", model, colors, v, first.Vertices[i])
						}
					}
				}
			}
		}
	}
}

// MAP colors all of the picture, what is on it already too, and the lines the same.
func TestTheMapColorsTheSheet(t *testing.T) {
	s := insideSheetPlayed(t, modelSpectrogram.Key, 2, 3000, 0.5)
	if _, opens := InsideColors(modelSpectrogram.Key); opens != colormap.First {
		t.Fatalf("the spectrogram opens on MAP %d and not on heat", opens)
	}
	for _, colors := range []int{colormap.First, colormap.First + 3} { // heat, turbo
		g := rasterview.DefaultGradient()
		g.Colors = colors
		s.ColorsSet(g)
		pic := s.SurfaceNext(0).Pic
		index, _ := colormap.Index(colors)
		seen := map[uint8]bool{}
		for i, level := range s.levels {
			want := color.RGBAModel.Convert(colormap.At(index, float64(level)/255)).(color.RGBA) //nolint:errcheck // the model's own
			for a, v := range [3]uint8{want.R, want.G, want.B} {
				if got := pic.Pix[4*i+a]; math.Abs(float64(got)-float64(v)) > 2 {
					t.Fatalf("level %d is %v on MAP %d, want %v", level, pic.Pix[4*i:4*i+3], colors, want)
				}
			}
			seen[level] = true
		}
		if len(seen) < 20 {
			t.Errorf("only %d levels are on it", len(seen))
		}
		l := s.Scan(sheetScan(60), false, nil)
		for i, c := range l.Colors {
			level := int(math.Round(float64(l.Vertices[3*i+2]+0.5) * 255))
			if c[0] != float32(s.colors.table[level][0])/255 && l.Vertices[3*i] > -l.Aspect {
				t.Fatalf("a point at level %d is colored %v", level, c)
			}
		}
	}
}

// Without a colormap the analyzers but the spectrogram have the color they have by
// themselves, and where they draw nothing is black on every one.
func TestTheSheetsHaveTheirOwnColor(t *testing.T) {
	for model, want := range map[string][3]float32{modelRTA.Key: ScopeGreen, modelTransfer.Key: ScopeGreen, modelRecurrence.Key: {1, 1, 1}} {
		s := newInsideSheet(model)
		for a, v := range want {
			if got := s.colors.table[255][a]; got != uint8(255*v+0.5) {
				t.Errorf("%s opens in %v", model, s.colors.table[255])
			}
		}
		g := rasterview.DefaultGradient()
		g.Colors = colormap.First + 4 // viridis, which begins with a purple
		s.ColorsSet(g)
		if dark := s.colors.table[0] == [4]uint8{0, 0, 0, 255}; dark != insideSheetDrawn(model) {
			t.Errorf("the ground of %s is %v", model, s.colors.table[0])
		}
	}
}

func BenchmarkInsideSheetScan(b *testing.B) {
	for _, model := range []string{modelSpectrogram.Key, modelRTA.Key} {
		s := newInsideSheet(model)
		if model == modelSpectrogram.Key {
			s.rolling()
		}
		col := make([]byte, 4*insideSheetHigh)
		for i := range col {
			col[i] = byte(i * 7)
		}
		for _, lines := range []int{60, 240} {
			b.Run(model+map[int]string{60: " 60", 240: " 240"}[lines], func(b *testing.B) {
				var l videoin.RuttEtraLines
				b.ReportAllocs()
				for b.Loop() {
					if s.rolls {
						s.scroll([][]byte{col})
					}
					s.Scan(sheetScan(lines), false, &l)
				}
			})
		}
	}
}
