package keysynth

import "math"

// Expression is how the notes answer the hand that plays them. All of it at
// 0 is a keyboard whose keys are switches.
type Expression struct {
	// Bend is how far every note is moved, in semitones, and Glide how many
	// seconds a note takes to slide to its pitch from the last one's.
	Bend, Glide float64
	// Touch is how much a softer strike dulls a note, and a key on the panel
	// tells where it is pressed, from 0 to 1.
	Touch float64
	// Press is what pressing a held key harder moves. Its voltage goes from
	// 0 to 1.
	Press SwayRoute
}

// PressVibrato is the destination that only pressing has: the LFO's wave on
// the pitch, up to pressVibratoCents either way.
const (
	PressVibrato      = "vibr"
	pressVibratoCents = 100
)

// PressDests and PressDestLabels are the destinations pressing has, and what
// is printed for them.
var (
	PressDests      = append([]string{PressVibrato}, LFODests...)
	PressDestLabels = append([]string{PressVibrato}, LFODestLabels...)
)

const (
	// BendGlide is the time constant a bend follows its wheel with.
	BendGlide = 0.008
	// PressGlide is the time constant the pressure follows its key with.
	PressGlide = 0.02
	// BendWheel is how far a MIDI pitch wheel bends, in semitones.
	BendWheel = 2
	// touchCents is how far a strike of no strength brings the filter down.
	touchCents = 4800
	// touchLeast is the velocity, from 0 to 1, at the top of a panel key.
	touchLeast = 0.2
	// glideChord is how close two strikes are one chord, in seconds.
	glideChord = 0.03
)

// PressVibratoCents is how far a note goes at pressure x with the LFO's wave
// at wave.
func (p *Params) PressVibratoCents(x, wave float64) float64 {
	if !p.Expression.Press.Moves(PressVibrato) {
		return 0
	}
	return x * p.Expression.Press.Depth * wave * pressVibratoCents
}

// PressFactor is what pressing multiplies the level or the FM's index by at
// pressure x. A key held lightly is as it is without it.
func (r SwayRoute) PressFactor(x float64) float64 { return 1 + x*r.Depth }

// TouchVelocity is the velocity gain of a key on the panel pressed at, from 0
// at its top to 1 at its foot.
func (e Expression) TouchVelocity(at float64) float64 {
	at = min(max(at, 0), 1)
	return math.Pow(1-e.Touch*(1-touchLeast)*(1-at), 1.5)
}

// TouchBright is how far a strike at velocity gain opens the filter, 1 for a
// full one.
func (e Expression) TouchBright(gain float64) float64 {
	if e.Touch == 0 || gain >= 1 {
		return 1
	}
	return CentsRatio(-touchCents * e.Touch * (1 - math.Pow(max(gain, 0), 1/1.5)))
}

// GlideNote is where the notes of one instrument slide from.
type GlideNote struct {
	last, from int
	at         float64
	some       bool
}

// Slide is a note's way to its own pitch: From cents off, Over seconds.
type Slide struct{ From, Over float64 }

// Struck is the slide of a note of midi struck at time t, over glide seconds.
// All the notes of a chord slide from the one before it.
func (g *GlideNote) Struck(midi int, t, glide float64) Slide {
	if !g.some {
		g.last = midi
	}
	if !g.some || math.Abs(t-g.at) > glideChord {
		g.from = g.last
	}
	g.last, g.at, g.some = midi, t, true
	if glide <= 0 || g.from == midi {
		return Slide{}
	}
	return Slide{float64(100 * (g.from - midi)), glide}
}

// Cents is how far off the note is t seconds after its strike.
func (s Slide) Cents(t float64) float64 {
	if t >= s.Over {
		return 0
	}
	return s.From * (1 - max(t, 0)/s.Over)
}

// PressPulled is the pressure on a panel key of the given height that is held
// and pulled down by from where it was pressed: all of it at half a key.
func PressPulled(by, height float64) float64 {
	if height <= 0 {
		return 0
	}
	return min(max(2*by/height, 0), 1)
}

// field is Params.Field for the hand's knobs.
func (e *Expression) field(id string) *float64 {
	switch id {
	case "syn-bend":
		return &e.Bend
	case "syn-glid":
		return &e.Glide
	case "syn-tch":
		return &e.Touch
	case "syn-atd":
		return &e.Press.Depth
	}
	return nil
}
