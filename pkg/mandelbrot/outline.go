package mandelbrot

import (
	_ "embed" // the outline
	"encoding/binary"
	"slices"
)

// outlineTable is the upper half of the outline (outline_test.go writes it):
// how many places each sixth of the half turn has, and the places, across and
// up in parts of outlineUnit. The places are where lines from far away come
// near the set, each at an equal part of the way round as seen from there.
//
//go:embed outline.bin
var outlineTable []byte

const (
	outlineUnit = 1.0 / 12000
	// outlineParts is how many parts the way round is told apart in.
	outlineParts = 12
)

var outlineRead [][]complex128

// Outline is the edge of the set, from its cusp at the right counterclockwise
// round, in twelve parts that are equal as seen from far away. Each part begins
// where the one before ends.
func Outline() [][]complex128 {
	if outlineRead != nil {
		return outlineRead
	}
	const half = outlineParts / 2
	number := func(i int) int { return int(binary.LittleEndian.Uint16(outlineTable[2*i:])) }
	out := make([][]complex128, 0, outlineParts)
	at := half
	for part := range half {
		places := make([]complex128, number(part))
		for i := range places {
			// #nosec G115 -- the table holds signed numbers in 16 bits
			places[i] = complex(float64(int16(number(at)))*outlineUnit, float64(int16(number(at+1)))*outlineUnit)
			at += 2
		}
		out = append(out, places)
	}
	for i, places := range out[1:] { // each ends where the next begins
		out[i] = append(out[i], places[0])
	}
	for part := half - 1; part >= 0; part-- { // the lower half, mirrored
		places := make([]complex128, 0, len(out[part]))
		for _, c := range slices.Backward(out[part]) {
			places = append(places, complex(real(c), -imag(c)))
		}
		out = append(out, places)
	}
	outlineRead = out
	return out
}
