// Package oscilloscope is an oscilloscope in two parts that know nothing of each other's
// source: the Signal that steers its beam, and the Tube the beam draws on.
//
// Lengths are in halves of the height of the graticule, from its middle, up and to the
// right.
package oscilloscope

import (
	"math"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// HalfWide is where the graticule ends to the right.
const HalfWide = float64(scope.DivX) / scope.DivY

// Place is one place the beam goes to, and how bright it is there: 0 is off.
type Place struct{ X, Y, Light float32 }

// PlaceNumbers is how many numbers a Place is.
const PlaceNumbers = 3

// Signal is the places the beam goes to, one after another in straight lines.
type Signal []Place

// Numbers are the same bytes as numbers, for a graphics card.
func (s Signal) Numbers() []float32 {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice(&s[0].X, PlaceNumbers*len(s)) //nolint:gosec // a Place is three of them
}

// The most lines of a raster, and places of a line.
const (
	RasterLines = 192
	rasterSteps = 256
)

// PictureHalf is half the height of a picture of that shape on the tube, as large as the
// graticule holds it.
func PictureHalf(aspect float64) float64 { return min(1, HalfWide/max(aspect, 1e-6)) }

// Raster adds the picture f, line by line, the beam as bright as the picture is there and
// off on its way back.
func (s Signal) Raster(f *videoin.Frame) Signal {
	if f == nil || f.W < 2 || f.H < 1 || len(f.Pix) < 4*f.W*f.H {
		return s
	}
	rows, cols := min(f.H, RasterLines), min(f.W, rasterSteps)
	aspect := float64(f.W) / float64(f.H)
	high := PictureHalf(aspect)
	wide := high * aspect
	for row := range rows {
		top, foot := row*f.H/rows, (row+1)*f.H/rows
		y := float32(high * (1 - 2*(float64(row)+0.5)/float64(rows)))
		s = append(s, Place{X: float32(-wide), Y: y})
		was, held := Place{}, 0 // the last place looked at, and how many like it are left out
		for col := range cols {
			x := float32(wide * (2*float64(col)/float64(cols-1) - 1))
			now := Place{x, y, brightness(f, col*f.W/cols, (col+1)*f.W/cols, top, foot)}
			switch {
			case col > 0 && now.Light == was.Light && (now.Light == 0 || held < alike):
				held++
			case held > 0:
				s, held = append(s, was, now), 0
			default:
				s = append(s, now)
			}
			was = now
		}
		if held > 0 {
			s = append(s, was)
		}
		s = append(s, Place{X: float32(wide), Y: y})
	}
	return s
}

// alike is after how many places of one brightness the beam is told where it is all the
// same, so that a bend shows on it. Where it is dark no bend shows.
const alike = 3

// RasterApart is how far apart the lines of Raster are.
func RasterApart(f *videoin.Frame) float64 {
	if f == nil || f.H < 1 {
		return 0
	}
	return 2 * PictureHalf(float64(f.W)/float64(f.H)) / float64(min(f.H, RasterLines))
}

// brightness is that of a piece of the picture, 0 to 1. Of a large one it looks at some
// pixels only.
func brightness(f *videoin.Frame, left, right, top, foot int) float32 {
	const looks = 3
	across, down := (right-left)/looks+1, (foot-top)/looks+1
	sum, n := 0, 0
	for y := top; y < foot; y += down {
		for x := left; x < right; x += across {
			p := f.Pix[4*(y*f.W+x):][:3]
			sum += 299*int(p[0]) + 587*int(p[1]) + 114*int(p[2])
			n++
		}
	}
	return float32(sum) / float32(max(n, 1)*255*1000)
}

// stepLong is the longest straight piece, so that a bend shows on it.
const stepLong = 0.04

// To adds the way from the last place to x and y, the beam as bright as light at its end.
func (s Signal) To(x, y, light float32) Signal {
	if n := len(s); n > 0 && (light > 0 || s[n-1].Light > 0) {
		from := s[n-1]
		dx, dy, more := x-from.X, y-from.Y, light-from.Light
		steps := min(math.Hypot(float64(dx), float64(dy))/stepLong, 100)
		for i := 1; i < int(math.Ceil(steps)); i++ {
			k := float32(float64(i) / math.Ceil(steps))
			s = append(s, Place{from.X + k*dx, from.Y + k*dy, from.Light + k*more})
		}
	}
	return append(s, Place{x, y, light})
}

// Jump has the beam go to x and y while it is off, and come on there.
func (s Signal) Jump(x, y, light float32) Signal {
	if n := len(s); n > 0 && s[n-1].Light > 0 {
		s = append(s, Place{X: s[n-1].X, Y: s[n-1].Y})
	}
	return append(s, Place{X: x, Y: y}, Place{x, y, light})
}

// dotHalf is half the length of the stroke that a dot is.
const dotHalf = 0.001

// Dot adds a spot at x and y.
func (s Signal) Dot(x, y, light float32) Signal {
	s = s.Jump(x-dotHalf, y, light)
	return append(s, Place{x + dotHalf, y, light})
}
