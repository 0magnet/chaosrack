// Package ntsc is a television broadcast: a picture made into the composite
// signal of SMPTE 170M, sent over a channel that adds to it, and made into a
// picture again by a receiver that has only the signal to go by.
//
// Nothing here draws a fault. The channel has noise, an echo and a bandwidth. The
// receiver separates the sync from what reaches it, and its line and field
// oscillators follow that as far as they can. It takes its color from the burst. A
// picture that rolls, tears, or has the wrong hue is what comes of these.
//
// The levels and times are those of SMPTE 170M-2004, which Recommendation ITU-R
// BT.1700 has as its Part A, and are cited by its clauses. The receiver is no
// standard's. Its constants are this package's own, and each says so.
//
// The page runs it on the graphics card (Script) and a native rack on its processor
// (Broadcast). Both take the same numbers a frame (Settings.Step), and "uitool
// videochain" compares the two.
package ntsc

import "math"

// The levels of the signal in IRE units, of clause 12, table 1.
const (
	LevelWhite = 100.
	LevelSetup = 7.5 // black
	LevelSync  = -40.
	// LevelBurst is the burst's peak, half of its 40 from peak to peak.
	LevelBurst = 20.

	levelSpan = LevelWhite - LevelSetup // clause 10's 0.925
)

// The weights of the brightness, of clause 6.1, and the reductions of the two color
// signals, of annex A.3.
const (
	lumaRed, lumaGreen, lumaBlue = 0.299, 0.587, 0.114

	ReduceBlue = 0.492111 // of B-Y
	ReduceRed  = 0.877283 // of R-Y
)

// The rates, of clause 11.
const (
	Lines       = 525
	SubcarrierM = 5. * 63 / 88 // MHz
	LineHertz   = SubcarrierM * 1e6 * 2 / 455
	FrameHertz  = LineHertz / Lines
	FieldHertz  = 2 * FrameHertz
	// FrameSeconds is how long a frame of two fields takes.
	FrameSeconds = 1 / FrameHertz

	// LineSamples is how many samples there are to a line of 227.5 cycles of the
	// subcarrier, four to a cycle.
	LineSamples  = 910
	FrameSamples = LineSamples * Lines

	samplesMicro = 4 * SubcarrierM // in a microsecond
	halfSamples  = LineSamples / 2
	halves       = 2 * Lines
)

// The times in a line, in samples from its reference point, the middle of the sync's
// leading edge (clause 13.1, table 2, and table 3 for the vertical interval).
const (
	syncWide     = 4.70 * samplesMicro
	equalizeWide = 2.30 * samplesMicro
	broadWide    = halfSamples - syncWide // a serration of 4.70 is what is left of the half line
	burstFrom    = 19 * 4
	burstTo      = burstFrom + 9*4
	pictureFrom  = 9.20 * samplesMicro
	pictureTo    = LineSamples - 1.5*samplesMicro
	pictureWide  = pictureTo - pictureFrom

	// An edge is a raised cosine (clause 13.1), whose 10% to 90% is 0.5903 of it.
	raised    = 0.5903
	edgeWide  = 0.140 * samplesMicro / raised
	burstEdge = 0.300 * samplesMicro / raised
)

// The half lines of a field, from the first equalizing pulse (clause 13.3, table 3).
const (
	halfBroad     = 6  // where the vertical sync begins
	halfEqualizes = 12 // and ends
	halfBurst     = 18 // where the block of nine lines ends
	halfPicture   = 40 // and the 20 lines of blanking

	// Rows are the lines of the picture in a frame. The half line at the end of the
	// first field is one more, which a receiver's mask covers.
	Rows = 484
)

// fieldHalf is which half line of its field half line h of the frame is.
func fieldHalf(h int) int { return h % (halves / 2) }

// edge goes from 0 to 1 about 0, a raised cosine wide samples long.
func edge(t, wide float64) float64 {
	switch t /= wide; {
	case t <= -0.5:
		return 0
	case t >= 0.5:
		return 1
	}
	return 0.5 + 0.5*math.Sin(math.Pi*t)
}

func pulse(t, long, wide float64) float64 { return edge(t, wide) * (1 - edge(t-long, wide)) }

// syncAt is how much of the sync there is t samples into half line h.
func syncAt(h int, t float64) float64 {
	h = (h + halves) % halves
	switch q := fieldHalf(h); {
	case q >= halfBroad && q < halfEqualizes:
		return pulse(t, broadWide, edgeWide)
	case q < halfBurst:
		return pulse(t, equalizeWide, edgeWide)
	case h%2 == 0:
		return pulse(t, syncWide, edgeWide)
	}
	return 0
}

// burstSent reports whether line n of a frame, from 0, has a burst (clause 8.2).
func burstSent(n int) bool { return fieldHalf(2*n) >= halfBurst }

// burstLines are the lines that have one.
const burstLines = Lines - halfBurst

// pictureRow is the row of the picture that line n carries, -1 for none.
func pictureRow(n int) int {
	const second = (halves/2 + halfPicture + 1) / 2 // the first whole line of the second field
	switch {
	case n >= second:
		return 2*(n-second) + 1
	case n >= halfPicture/2 && 2*n < halves/2:
		return 2 * (n - halfPicture/2)
	}
	return -1
}

// Composite is the signal of a color, clause 10's N, in IRE units, where the
// subcarrier's phase is radians on from the reference, 180 degrees from the burst's.
func Composite(r, g, b, radians float64) float64 {
	y := lumaRed*r + lumaGreen*g + lumaBlue*b
	sin, cos := math.Sincos(radians)
	return LevelSetup + levelSpan*(y+ReduceBlue*(b-y)*sin+ReduceRed*(r-y)*cos)
}
