package keysynth

import (
	"math"
	"slices"
)

// Stereo is what puts the notes left and right: a chorus and a slow pan on
// all of them together, and a fan, which gives each note of a chord a place
// of its own. Chorus, Pan and Fan are how much, from 0, off, to 1, and the
// rates are in turns a second.
//
// The sound is kept as a middle and a side, the left being their sum and the
// right their difference. The chorus is a copy of the middle, a few
// milliseconds late and slowly drifting, on the side alone: left and right
// then differ, and their sum is the notes as they were, with no holes in it.
// The pan turns the whole picture, which keeps its size and its shape.
type Stereo struct {
	Chorus, ChorusRate float64
	Pan, PanRate       float64
	Fan                float64
}

// The chorus's copy at CHOR 1, against the notes; how late it is on average,
// the furthest it drifts either way, in seconds, and the most that drifting
// bends its pitch, in cents, which has a fast one drift less far.
const (
	StereoChorusWet      = 0.7
	StereoChorusSeconds  = 0.012
	StereoChorusDrift    = 0.004
	StereoChorusCentsMax = 8
)

// How far the fan sets the outermost notes from the middle and how far the
// pan swings, at 1, in radians, where a quarter of pi is one speaker alone.
// At this much, a note loses 0.9 dB with left and right played as one.
const (
	StereoFanAngle = 0.45
	StereoPanAngle = 0.45
)

// StereoGlide is the time constant, in seconds, the amounts follow their
// knobs with, and a held note goes to its new place in a chord.
const StereoGlide = 0.03

// Moving reports whether the chorus or the pan is up.
func (p Stereo) Moving() bool { return p.Chorus > 0 || p.Pan > 0 }

// ChorusDrift is how far the chorus's copy drifts either way, in seconds.
func (p Stereo) ChorusDrift() float64 {
	bend := math.Pow(2, StereoChorusCentsMax/1200.0) - 1
	return min(StereoChorusDrift, bend/(2*math.Pi*max(p.ChorusRate, 1e-3)))
}

// PanSwing is how far the pan swings either way, in radians: less with the
// notes fanned out, so that none goes past a speaker.
func (p Stereo) PanSwing() float64 {
	return min(p.Pan*StereoPanAngle, math.Pi/4-p.Fan*StereoFanAngle)
}

// FanPlaces is the place in the fan of each of the notes held together, from
// -1, the right, to 1, the left: the lowest on the left and the highest on
// the right, as on a piano, the rest evenly between, and one alone in the
// middle.
func FanPlaces(midis []int) []float64 {
	order := slices.Clone(midis)
	slices.Sort(order)
	order = slices.Compact(order)
	out := make([]float64, len(midis))
	if len(order) < 2 {
		return out
	}
	for i, m := range midis {
		k, _ := slices.BinarySearch(order, m)
		out[i] = 1 - 2*float64(k)/float64(len(order)-1)
	}
	return out
}

// The delay is read between its samples through a sinc of StereoTaps taps
// under a Kaiser window of StereoKaiser, from a table of StereoPhases steps
// a sample, so the moving copy keeps its highs and has no images.
const (
	StereoTaps   = 16
	StereoPhases = 512
	StereoKaiser = 8
)

// stereoSinc is the table: StereoPhases+1 rows of StereoTaps.
var stereoSinc = stereoSincTable()

// besselI0 is the modified Bessel function the Kaiser window is made of.
func besselI0(x float64) float64 {
	sum, term := 1.0, 1.0
	for k := 1.0; k < 40; k++ {
		term *= (x / 2 / k) * (x / 2 / k)
		sum += term
	}
	return sum
}

func stereoSincTable() []float64 {
	const half = StereoTaps / 2
	out := make([]float64, 0, (StereoPhases+1)*StereoTaps)
	for ph := range StereoPhases + 1 {
		row, sum := [StereoTaps]float64{}, 0.0
		for i := range row {
			x := float64(i-half+1) - float64(ph)/StereoPhases
			y := 1.0
			if x != 0 {
				y = math.Sin(math.Pi*x) / (math.Pi * x)
			}
			u := x / half
			row[i] = y * besselI0(StereoKaiser*math.Sqrt(max(1-u*u, 0)))
			sum += row[i]
		}
		for _, y := range row {
			out = append(out, y/sum)
		}
	}
	return out
}

// StereoSound is the chorus and the pan sounding. The page runs the same
// steps in its audio thread (attractor's keysstereo_js.go).
type StereoSound struct {
	sr   float64
	line []float64
	at   int
	// filled is how many samples the line has taken since it was last at
	// rest: the copy waits until all it reaches back to is there.
	filled, reach int
	wet, drift    float64
	swing         float64
	chorusPh      float64
	panPh         float64
	glide         float64
	quiet         int
}

// NewStereoSound is a chorus and a pan at rest, at sr samples a second.
func NewStereoSound(sr float64) *StereoSound {
	reach := StereoReach(sr)
	return &StereoSound{sr: sr, reach: reach, glide: StereoGlideStep(sr), quiet: math.MaxInt32}
}

// Resting reports whether p leaves the sound as it is: both amounts are 0
// and have arrived there.
func (s *StereoSound) Resting(p Stereo) bool {
	return !p.Moving() && s.wet == 0 && s.swing == 0
}

// Ringing reports whether the copy of something put in is still to come.
func (s *StereoSound) Ringing() bool { return s.wet != 0 && s.quiet < s.reach }

// stereoToward moves x a step towards to, and onto it once it is inaudibly
// close.
func stereoToward(x, to, step float64) float64 {
	x += (to - x) * step
	if math.Abs(to-x) < 1e-7 {
		return to
	}
	return x
}

// Run puts the chorus and the pan on the sound in mid and side. At rest it
// touches neither.
func (s *StereoSound) Run(p Stereo, mid, side []float32) {
	if s.Resting(p) {
		s.filled, s.quiet = 0, math.MaxInt32
		return
	}
	if s.line == nil {
		s.line = make([]float64, s.reach+1)
	}
	drift, swing := p.ChorusDrift()*s.sr, p.PanSwing()
	if s.filled == 0 {
		s.drift = drift
	}
	n := len(s.line)
	for i, x := range mid {
		m, d := float64(x), float64(side[i])
		if x != 0 {
			s.quiet = 0
		} else if s.quiet < math.MaxInt32 {
			s.quiet++
		}
		s.line[s.at] = m
		wet := 0.0
		if s.filled >= s.reach {
			wet = p.Chorus * StereoChorusWet
		} else {
			s.filled++
		}
		s.wet = stereoToward(s.wet, wet, s.glide)
		s.drift = stereoToward(s.drift, drift, s.glide)
		s.swing = stereoToward(s.swing, swing, s.glide)
		if s.wet != 0 {
			late := StereoChorusSeconds*s.sr + s.drift*math.Sin(2*math.Pi*s.chorusPh)
			gain := 1 / math.Sqrt(math.Sqrt(1+s.wet*s.wet))
			d = gain * (d + s.wet*s.read(late))
			m *= gain
		}
		if s.swing != 0 {
			sn, cs := math.Sincos(s.swing * math.Sin(2*math.Pi*s.panPh))
			m, d = cs*m-sn*d, sn*m+cs*d
		}
		mid[i], side[i] = float32(m), float32(d)
		s.at = (s.at + 1) % n
		s.chorusPh = stereoTurn(s.chorusPh + p.ChorusRate/s.sr)
		s.panPh = stereoTurn(s.panPh + p.PanRate/s.sr)
	}
}

// stereoTurn is a phase brought back into its turn.
func stereoTurn(ph float64) float64 { return ph - math.Floor(ph) }

// read is the line late samples before the newest, between its samples.
func (s *StereoSound) read(late float64) float64 {
	n := len(s.line)
	whole := math.Floor(late)
	ph := (late - whole) * StereoPhases
	row := int(ph)
	f := ph - float64(row)
	i := s.at - int(whole) + StereoTaps/2 - 1
	y := 0.0
	for k := range StereoTaps {
		c := stereoSinc[row*StereoTaps+k]
		c += (stereoSinc[(row+1)*StereoTaps+k] - c) * f
		y += c * s.line[((i-k)%n+n)%n]
	}
	return y
}

// StereoSinc is the table the chorus's delay is read through, a row of
// StereoTaps for each of StereoPhases steps and one more.
func StereoSinc() []float32 {
	out := make([]float32, len(stereoSinc))
	for i, y := range stereoSinc {
		out[i] = float32(y)
	}
	return out
}

// StereoReach is how many samples back the delay may be read, at sr a second.
func StereoReach(sr float64) int {
	return int(math.Ceil((StereoChorusSeconds+StereoChorusDrift)*sr)) + StereoTaps
}

// StereoGlideStep is how far an amount goes towards its knob every sample.
func StereoGlideStep(sr float64) float64 { return 1 - math.Exp(-1/(StereoGlide*sr)) }

// field is Params.Field for the stereo's knobs.
func (p *Stereo) field(id string) *float64 {
	switch id {
	case "syn-chor":
		return &p.Chorus
	case "syn-crat":
		return &p.ChorusRate
	case "syn-pan":
		return &p.Pan
	case "syn-prat":
		return &p.PanRate
	case "syn-fan":
		return &p.Fan
	}
	return nil
}
