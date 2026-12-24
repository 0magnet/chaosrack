package mandelbrot

import (
	"encoding/binary"
	"math"
	"math/cmplx"
	"os"
	"testing"
)

// angleWhole is a whole turn in the units an angle is counted in, so that
// doubling one is exact.
const angleWhole = uint64(3) << 60

// outlineNear is how near the set the outline is.
const outlineNear = 0.0008

// setDistance is about how far a c outside the set is from it (at most twice,
// at least half, by Koebe's quarter theorem).
func setDistance(c complex128) float64 {
	z, dz := complex(0, 0), complex(0, 0)
	for range 20000 {
		z, dz = z*z+c, 2*z*dz+1
		if a := cmplx.Abs(z); a > 1e8 {
			return a * math.Log(a) / cmplx.Abs(dz)
		}
	}
	return 0
}

// outlineAt follows the line of an angle from far away until it is near the
// set.
func outlineAt(angle uint64) complex128 {
	c := cmplx.Rect(8, 2*math.Pi*float64(angle)/float64(angleWhole))
	const pieces = 8 // to a halving of the potential
	for s := pieces; s < 90*pieces; s++ {
		potential := math.Log(8) * math.Pow(2, 1-float64(s)/pieces)
		steps, turned := 1, angle
		for potential < math.Log(1e4) {
			potential *= 2
			turned = turned * 2 % angleWhole
			steps++
		}
		want := cmplx.Rect(math.Exp(potential), 2*math.Pi*float64(turned)/float64(angleWhole))
		for range 6 {
			z, dz := complex(0, 0), complex(0, 0)
			for range steps {
				z, dz = z*z+c, 2*z*dz+1
			}
			c -= (z - want) / dz
		}
		if setDistance(c) < outlineNear {
			break
		}
	}
	return c
}

// outlineThinned leaves out the places a straight line passes within far of.
func outlineThinned(in []complex128, far float64) []complex128 {
	if len(in) < 3 {
		return in
	}
	a, b := in[0], in[len(in)-1]
	most, at := 0.0, 0
	for i := 1; i < len(in)-1; i++ {
		d := cmplx.Abs(in[i] - a)
		if long := cmplx.Abs(b - a); long > 0 {
			along := min(max(real((in[i]-a)*cmplx.Conj(b-a))/(long*long), 0), 1)
			d = cmplx.Abs(in[i] - a - complex(along, 0)*(b-a))
		}
		if d > most {
			most, at = d, i
		}
	}
	if most <= far {
		return []complex128{a, b}
	}
	left := outlineThinned(in[:at+1], far)
	return append(left[:len(left)-1:len(left)-1], outlineThinned(in[at:], far)...)
}

// MANDELBROT_WRITE=1 go test ./pkg/mandelbrot -run OutlineWrite writes the
// table.
func TestOutlineWrite(t *testing.T) {
	if os.Getenv("MANDELBROT_WRITE") == "" {
		t.Skip("MANDELBROT_WRITE is not set")
	}
	var counts, places []byte
	for part := range uint64(outlineParts / 2) {
		from, to := angleWhole/outlineParts*part, angleWhole/outlineParts*(part+1)
		var fill func(a, b uint64, ca, cb complex128) []complex128
		fill = func(a, b uint64, ca, cb complex128) []complex128 {
			if cmplx.Abs(cb-ca) < 0.004 || b-a < 1<<16 {
				return []complex128{ca}
			}
			mid := a + (b-a)/2
			cm := outlineAt(mid)
			return append(fill(a, mid, ca, cm), fill(mid, b, cm, cb)...)
		}
		last := outlineAt(to)
		way := outlineThinned(append(fill(from, to, outlineAt(from), last), last), 0.0012)
		if part < outlineParts/2-1 {
			way = way[:len(way)-1]
		}
		t.Logf("part %d: %d places", part, len(way))
		counts = binary.LittleEndian.AppendUint16(counts, uint16(len(way))) //nolint:gosec // some hundreds
		for _, c := range way {
			for _, v := range []float64{real(c), max(imag(c), 0)} {
				places = binary.LittleEndian.AppendUint16(places, uint16(int16(math.Round(v/outlineUnit)))) //nolint:gosec // signed numbers in 16 bits, as Outline reads them
			}
		}
	}
	if err := os.WriteFile("outline.bin", append(counts, places...), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Every place of the outline is hard by the set, and the outline goes once
// round it: round points of the set and round none beside it.
func TestOutlineIsTheSetsEdge(t *testing.T) {
	var whole []complex128
	for i, part := range Outline() {
		next := Outline()[(i+1)%outlineParts]
		if part[len(part)-1] != next[0] {
			t.Errorf("part %d ends at %v and the next begins at %v", i, part[len(part)-1], next[0])
		}
		whole = append(whole, part[:len(part)-1]...)
	}
	for _, c := range whole {
		if d := setDistance(c); d > 4*outlineNear {
			t.Errorf("%v is about %v from the set", c, d)
		}
	}
	wound := func(c complex128) int {
		turn := 0.0
		for i, a := range whole {
			turn += cmplx.Phase((whole[(i+1)%len(whole)] - c) / (a - c))
		}
		return int(math.Round(turn / (2 * math.Pi)))
	}
	for _, w := range []struct {
		c    complex128
		want int
	}{{0, 1}, {-1, 1}, {-0.12 + 0.74i, 1}, {-1.755, 1}, {0.24, 1}, {0.3, 0}, {-0.76 + 0.12i, 0}, {-2.1, 0}, {0.1 + 0.9i, 0}} {
		if got := wound(w.c); got != w.want {
			t.Errorf("it goes round %v %d times, want %d", w.c, got, w.want)
		}
	}
}

// The twelfths begin where the lines from far away do that are known to end at
// a named place: the cusp, the root of the period 2 bulb and the far tip. They
// come near the first two only slowly.
func TestOutlineTwelfths(t *testing.T) {
	for part, want := range map[int]complex128{0: 0.25, 4: -0.75, 6: -2, 8: -0.75} {
		if got := Outline()[part][0]; cmplx.Abs(got-want) > 0.07 {
			t.Errorf("part %d begins at %v, want %v", part, got, want)
		}
	}
}
