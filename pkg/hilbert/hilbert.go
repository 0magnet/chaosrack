// Package hilbert draws Hilbert's curve, one line that fills a square or a
// cube, with the pitches laid along it.
package hilbert

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

const (
	// OrderMaxSquare is the highest order drawn of the square's curve.
	OrderMaxSquare = 6
	// OrderMaxCube is the highest of the cube's.
	OrderMaxCube = 4
)

// Cells are the cells of a square or a cube in the curve's order, 2^order to a
// side and counted from 0. It begins in a corner and ends in the next one
// across.
func Cells(order int, cube bool) [][3]int {
	dims := 2
	if cube {
		dims = 3
	}
	out := make([][3]int, 1<<(dims*order))
	for i := range out {
		out[i] = cellAt(i, order, dims)
	}
	// Which way each axis goes depends on the order. Lay the first step
	// between the largest parts up, and the way from start to end across.
	axis := func(part int) int {
		a, b := out[len(out)>>dims*part-1], out[len(out)>>dims*part]
		for k := range dims {
			if a[k] != b[k] {
				return k
			}
		}
		return 0
	}
	up := axis(1)
	across, deep := 1-up, 2
	if cube {
		deep = axis(2)
		across = 3 - up - deep
	}
	for i, c := range out {
		out[i] = [3]int{c[across], c[up], c[deep]}
	}
	return out
}

// cellAt is J. Skilling's way from a place on the curve to its cell
// (Programming the Hilbert curve, AIP Conference Proceedings 707, 2004,
// pages 381 to 387).
func cellAt(i, order, dims int) (x [3]int) {
	for b := range order * dims {
		x[dims-1-b%dims] |= i >> b & 1 << (b / dims)
	}
	t := x[dims-1] >> 1
	for k := dims - 1; k > 0; k-- {
		x[k] ^= x[k-1]
	}
	x[0] ^= t
	for q := 2; q < 1<<order; q <<= 1 {
		low := q - 1
		for k := dims - 1; k >= 0; k-- {
			if x[k]&q != 0 {
				x[0] ^= low
				continue
			}
			t := (x[0] ^ x[k]) & low
			x[0] ^= t
			x[k] ^= t
		}
	}
	return x
}

// Bent are the curve's places, each a step of 1 from the last, with every step
// turned only part of the way from straight across to where it goes: a straight
// line at bend 0 and the curve at 1. A long line folds up only near the end of
// that turn, so bend slows down there. Their middle is at 0. It also returns half
// their size, along the axis they are longest on.
func Bent(cells [][3]int, bend float64) (out []beampath.Point, half float64) {
	out = make([]beampath.Point, len(cells))
	part := 1 - (1-bend)*(1-bend)*(1-bend)
	low, high := beampath.Point{}, beampath.Point{}
	for i := 1; i < len(cells); i++ {
		var way beampath.Point
		for k := range way {
			way[k] = float64(cells[i][k] - cells[i-1][k])
		}
		way = turned(way, part)
		for k := range way {
			out[i][k] = out[i-1][k] + way[k]
			low[k], high[k] = min(low[k], out[i][k]), max(high[k], out[i][k])
		}
	}
	for k := range low {
		half = max(half, (high[k]-low[k])/2)
	}
	for i := range out {
		for k := range low {
			out[i][k] -= (high[k] + low[k]) / 2
		}
	}
	return out, half
}

// turned is part of the turn from across to way, one of the six ways along the
// axes.
func turned(way beampath.Point, part float64) beampath.Point {
	if way[0] > 0.5 {
		return way
	}
	if way[0] < -0.5 { // half a turn, over the top
		sin, cos := math.Sincos(math.Pi * part)
		return beampath.Point{cos, sin}
	}
	sin, cos := math.Sincos(math.Pi / 2 * part)
	return beampath.Point{cos, sin * way[1], sin * way[2]}
}
