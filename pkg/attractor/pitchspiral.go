package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/acoustics"
)

// The Pitch Spiral: the spectrum wound on a helix, one turn to the octave.
//
// Pitch is two things at once, how high a note is and which note it is, and
// a helix has a direction for each: up for the height, and round for the
// note. M. W. Drobisch drew pitch so in 1855 and R. N. Shepard made it the
// model of how it is heard ("Geometrical approximations to the structure of
// musical pitch", Psychological Review 89, 1982). Every C is above the C
// below it, so a note and its octaves are a column, and the notes of a chord
// are the corners of a figure that is the same whatever key it is in, turned.
//
// The levels are acoustics.NoteAnalyzer's, which has as many of them in the
// bottom turn as in the top one. Shared by the page (pitchspiral_js.go) and
// a native rack.

const (
	// spiralSpine is the helix's radius, and spiralReach how far out of it
	// the loudest note stands.
	spiralSpine, spiralReach = 0.6, 0.4
	// spiralLinkFloor is how far under the loudest note one may be and still
	// be joined to it, dB.
	spiralLinkFloor = 24
	// SpiralLinkMax is the most notes joined.
	SpiralLinkMax = 8
	// spiralTurn is how many levels there are to an octave, one turn.
	spiralTurn = 12 * acoustics.NoteSteps
)

// PitchSpiral is the model: its analyzer, its levels and its knobs.
type PitchSpiral struct {
	analyzer *acoustics.NoteAnalyzer
	levels   []float64 // now
	held     []float64 // after the meter ballistics
	notes    []int

	// The knobs.
	chanF  float32 // which signal
	topF   float32 // dBFS at a spike's full length
	rangeF float32 // dB from there to no spike at all
	avgF   float32 // averaging, 0 = none
	linkF  float32 // how many notes are joined, 0 = none
	riseF  float32 // the height of a turn
}

// NewPitchSpiral is a Pitch Spiral at the page's defaults.
func NewPitchSpiral() *PitchSpiral {
	return &PitchSpiral{topF: -10, rangeF: 40, avgF: 2, linkF: 4, riseF: 0.22}
}

// PitchSpiralKnobs are the Pitch Spiral's knobs, by the page's ids.
var PitchSpiralKnobs = []string{"pitchspiral-chan", "pitchspiral-top", "pitchspiral-range", "pitchspiral-avg", "pitchspiral-link", "pitchspiral-rise"}

func (p *PitchSpiral) field(id string) *float32 {
	switch id {
	case "pitchspiral-chan":
		return &p.chanF
	case "pitchspiral-top":
		return &p.topF
	case "pitchspiral-range":
		return &p.rangeF
	case "pitchspiral-avg":
		return &p.avgF
	case "pitchspiral-link":
		return &p.linkF
	case "pitchspiral-rise":
		return &p.riseF
	}
	return nil
}

// Set turns knob id to v, reporting whether the Pitch Spiral has it.
func (p *PitchSpiral) Set(id string, v float32) bool {
	f := p.field(id)
	if f == nil {
		return false
	}
	*f = v
	return true
}

// Fold is l and r reduced to the signal the SRC knob picks.
func (p *PitchSpiral) Fold(l, r []float32) []float32 { return FoldChan(p.chanF, l, r) }

// Push takes in the next samples of the signal at rate sr.
func (p *PitchSpiral) Push(x []float32, sr int) {
	if p.analyzer == nil || p.analyzer.Rate() != sr {
		p.analyzer = acoustics.NewNoteAnalyzer(sr)
	}
	p.analyzer.Push(x)
}

// Advance reads the levels and moves the spikes toward them over frames of
// the page's 60 a second, up quicker than down, as the RTA's bars go.
func (p *PitchSpiral) Advance(frames float64) {
	if p.held == nil {
		p.levels, p.held = make([]float64, acoustics.NoteBins), make([]float64, acoustics.NoteBins)
		for i := range p.held {
			p.levels[i], p.held[i] = acoustics.NoteFloorDB, acoustics.NoteFloorDB
		}
	}
	if p.analyzer == nil {
		return
	}
	p.analyzer.Levels(p.levels)
	rise, fall := 1.0, 1.0
	if a := float64(p.avgF); a > 0 {
		rise = 1 - math.Pow(1-1/(1+a*0.5), frames)
		fall = 1 - math.Pow(1-1/(1+a*3), frames)
	}
	acoustics.RTASmooth(p.held, p.levels, rise, fall)
}

// rise is the height of one turn, held to the knob's own range.
func (p *PitchSpiral) rise() float64 { return min(max(float64(p.riseF), 0), 0.5) }

// Reach is how far the figure can go from its middle: what it is framed to.
func (p *PitchSpiral) Reach() float64 {
	return math.Hypot(spiralSpine+spiralReach, p.rise()*acoustics.NoteOctaves/2)
}

// at is level i's place at radius r: up by the pitch, and round by the note,
// C toward the viewer.
func (p *PitchSpiral) at(i int, r float64) (x, y, z float32) {
	turn := float64(i) / spiralTurn
	s, c := math.Sincos(2 * math.Pi * turn)
	return float32(r * s), float32(p.rise() * (turn - acoustics.NoteOctaves/2.0)), float32(r * c)
}

// tip is how far out level i's spike goes.
func (p *PitchSpiral) tip(i int) float64 {
	span := max(float64(p.rangeF), 1)
	return spiralSpine + spiralReach*min(max((p.held[i]-float64(p.topF))/span+1, 0), 1)
}

// spiralAge is level i's note as the trail attribute the gradient reads,
// C at 0 and round to C at 1.
func spiralAge(i int) float32 { return float32(i%spiralTurn) / spiralTurn }

// eachSegment hands put the ends of each line in order: the helix, a spike
// for each level, the line along their tips, and the joined notes.
func (p *PitchSpiral) eachSegment(put func(x, y, z, age float32)) {
	if p.held == nil {
		p.Advance(1)
	}
	end := func(i int, r, age float64) {
		x, y, z := p.at(i, r)
		put(x, y, z, float32(age))
	}
	for i := 1; i < len(p.held); i++ {
		age := float64(spiralAge(i - 1))
		end(i-1, spiralSpine, age)
		end(i, spiralSpine, age)
	}
	for i := range p.held {
		if r := p.tip(i); r > spiralSpine {
			end(i, spiralSpine, float64(spiralAge(i)))
			end(i, r, float64(spiralAge(i)))
		}
	}
	// The spikes' tips joined to their neighbors', so a note is a peak with a
	// shape and not a spray of lines.
	for i := 1; i < len(p.held); i++ {
		if a, b := p.tip(i-1), p.tip(i); a > spiralSpine || b > spiralSpine {
			age := float64(spiralAge(i - 1))
			end(i-1, a, age)
			end(i, b, age)
		}
	}
	notes := p.linked()
	for k, i := range notes {
		j := notes[(k+1)%len(notes)]
		if len(notes) < 2 || len(notes) == 2 && k == 1 {
			break
		}
		// Half in each note's color, rather than round the hues between them.
		ax, ay, az := p.at(i, p.tip(i))
		bx, by, bz := p.at(j, p.tip(j))
		mx, my, mz := (ax+bx)/2, (ay+by)/2, (az+bz)/2
		put(ax, ay, az, spiralAge(i))
		put(mx, my, mz, spiralAge(i))
		put(mx, my, mz, spiralAge(j))
		put(bx, by, bz, spiralAge(j))
	}
}

// linked are the notes LINK joins, lowest first: the loudest, less the ones
// that are only another's overtones.
func (p *PitchSpiral) linked() []int {
	most := int(min(max(p.linkF, 0), SpiralLinkMax) + 0.5)
	if most == 0 {
		return nil
	}
	p.notes = acoustics.NotePeaks(p.notes[:0], p.held, spiralLinkFloor, acoustics.NoteBins)
	kept := p.notes[:0]
	for _, i := range p.notes {
		if p.tip(i) > spiralSpine && !p.overtone(i, kept) {
			kept = append(kept, i)
		}
	}
	for len(kept) > most {
		quiet := 0
		for k := range kept {
			if p.held[kept[k]] < p.held[kept[quiet]] {
				quiet = k
			}
		}
		kept = append(kept[:quiet], kept[quiet+1:]...)
	}
	p.notes = kept
	return kept
}

// overtone reports whether level i sits at the 2nd to 6th harmonic of one of
// the louder notes under it.
func (p *PitchSpiral) overtone(i int, under []int) bool {
	for _, j := range under {
		if p.held[i] > p.held[j]-3 {
			continue
		}
		for h := 2; h <= 6; h++ {
			if d := i - j - int(math.Round(spiralTurn*math.Log2(float64(h)))); d >= -1 && d <= 1 {
				return true
			}
		}
	}
	return false
}

// Figure is the spiral as line segments, which a native rack draws.
func (p *PitchSpiral) Figure() Figure {
	f := Figure{Kind: FigureLines}
	p.eachSegment(func(x, y, z, age float32) {
		f.Edges = append(f.Edges, uint16(len(f.Points))) //nolint:gosec // (287 + 288 + 287 + 16) lines × 2 ends
		f.Points = append(f.Points, [3]float64{float64(x), float64(y), float64(z)})
		f.Ages = append(f.Ages, age)
	})
	return f
}
