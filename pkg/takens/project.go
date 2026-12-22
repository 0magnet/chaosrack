package takens

import "math"

// Which part of the delay vector is on the screen.
//
// The vector is (s(t), s(t−τ), s(t−2τ), …) for as many delays as the signal
// needs, and the screen has three axes. Three delays need nothing said. With
// four or five, either three of them are drawn and the rest left out, or the
// whole vector is turned through the axes nobody can see and the first three
// of what comes round are drawn, so that a crossing which is only a crossing
// in the shadow comes apart as it turns.

// DimMax is the most delays the vector holds. The dimension readout
// (EmbeddingDimension) looks further, but past five the picture is all
// shadow.
const DimMax = 5

// Axes are the threes of delays that can be drawn, by how many τ back each
// is: first the usual one, then those that reach back a third delay, then
// those that reach a fourth.
var Axes = [10][3]int{
	{0, 1, 2},
	{0, 1, 3}, {0, 2, 3}, {1, 2, 3},
	{0, 1, 4}, {0, 2, 4}, {0, 3, 4}, {1, 2, 4}, {1, 3, 4}, {2, 3, 4},
}

// AxesNames name them by those numbers.
var AxesNames = []string{"0 1 2", "0 1 3", "0 2 3", "1 2 3", "0 1 4", "0 2 4", "0 3 4", "1 2 4", "1 3 4", "2 3 4"}

// Projection is how a delay vector of Dim delays is brought down to three.
type Projection struct {
	Dim   int
	Drawn [3]int  // the delays drawn while the angle is 0
	Angle float64 // how far the vector is turned out of them, in radians
}

// Project is the projection of dim delays drawing Axes[axes], turned by
// angle. A dim too small for the axes is raised to hold them.
func Project(dim, axes float32, angle float64) Projection {
	p := Projection{Drawn: Axes[within(axes, 0, len(Axes)-1)], Angle: angle}
	p.Dim = max(within(dim, 3, DimMax), p.Drawn[2]+1)
	return p
}

// within is a knob read as an index from lo to hi. The range is checked
// before the conversion, which has no defined value outside it.
func within(v float32, lo, hi int) int {
	if !(v > float32(lo)) { // false for NaN
		return lo
	}
	if v >= float32(hi) {
		return hi
	}
	return int(v + 0.5)
}

// Lags is how many delays back the vector reaches.
func (p Projection) Lags() int { return p.Dim - 1 }

// Turned reports whether what is drawn mixes the delays: false while each
// axis is one of them.
func (p Projection) Turned() bool { return p.Angle != 0 && p.Dim > 3 }

// Matrix is each drawn axis as a sum of the delays.
func (p Projection) Matrix() (m [3][DimMax]float32) {
	var full [DimMax][DimMax]float64
	for i := range full {
		full[i][i] = 1
	}
	var hidden []int
	for d := range p.Dim {
		if d != p.Drawn[0] && d != p.Drawn[1] && d != p.Drawn[2] {
			hidden = append(hidden, d)
		}
	}
	if p.Turned() {
		// Each drawn axis is turned into a hidden one, at rates in the golden
		// ratio so that the three never come round together and the view does
		// not repeat.
		rate := 1.0
		for i, a := range p.Drawn {
			h := hidden[i%len(hidden)]
			s, c := math.Sincos(p.Angle * rate)
			for k := range full[a] {
				full[a][k], full[h][k] = c*full[a][k]+s*full[h][k], c*full[h][k]-s*full[a][k]
			}
			rate /= math.Phi
		}
	}
	for i, a := range p.Drawn {
		for k := range m[i] {
			m[i][k] = float32(full[a][k])
		}
	}
	return m
}

// Point brings the delay vector v down to the three drawn axes.
func (p Projection) Point(m *[3][DimMax]float32, v *[DimMax]float32) (out [3]float32) {
	for i := range out {
		for d := range p.Dim {
			out[i] += m[i][d] * v[d]
		}
	}
	return out
}

// Turning is a projection's angle as it turns.
type Turning struct {
	angle  float64
	lastMs float64
}

// Step turns it on to nowMs at rate degrees a second, and returns the angle
// in radians. At a rate of 0 it goes back to 0, the three delays themselves.
func (t *Turning) Step(rate float32, nowMs float64) float64 {
	// A tab that was hidden comes back where it was, not turned by the time
	// it was away.
	dt := min(max(nowMs-t.lastMs, 0), 100)
	t.lastMs = nowMs
	if !(rate > 0 || rate < 0) {
		t.angle = 0
		return 0
	}
	t.angle += float64(rate) * math.Pi / 180 * dt / 1000
	return t.angle
}
