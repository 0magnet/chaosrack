package keysynth

import (
	"math"
	"slices"
)

// Tuning is how far the notes are moved from equal temperament towards a
// scale of exact ratios, and what the ratios are measured from.
type Tuning struct {
	// Amount is 0 for equal temperament and 1 for the scale's own ratios.
	Amount float64
	Scale  string
	// Root is the key the ratios are measured from, one of TuningRoots, or
	// TuningChord.
	Root string
}

// TuningChord measures the ratios from the lowest note held.
const TuningChord = "chord"

// TuningRoots are the root selector's positions, in order: the chord, then
// the twelve keys from C.
var TuningRoots = []string{TuningChord, "c", "cs", "d", "ds", "e", "f", "fs", "g", "gs", "a", "as", "b"}

// The scales.
const (
	TuningJust5        = "5lim"
	TuningPythagorean  = "pyth"
	TuningJust7        = "7lim"
	TuningMeantone     = "mean"
	TuningHarmonics    = "harm"
	TuningSuperJust    = "supr"
	TuningWellTuned    = "lmy"
	TuningWerckmeister = "wrk3"
)

// TuningScales are the scale selector's positions, in order. New ones go at
// the end, where they leave the numbers of the others alone.
var TuningScales = []string{TuningJust5, TuningPythagorean, TuningJust7, TuningMeantone,
	TuningHarmonics, TuningSuperJust, TuningWellTuned, TuningWerckmeister}

// tuningRatios are the scales, the twelve notes up from the root. The .scl
// files are of the Scala scale archive of the Huygens-Fokker Foundation
// (https://www.huygens-fokker.org/docs/scales.zip).
var tuningRatios = map[string][12]float64{
	// duodene.scl: Ellis's Duodene, in his translation of Helmholtz, On the
	// Sensations of Tone.
	TuningJust5: {1, 16. / 15, 9. / 8, 6. / 5, 5. / 4, 4. / 3, 45. / 32, 3. / 2, 8. / 5, 5. / 3, 9. / 5, 15. / 8},
	// zwolle.scl: Henri Arnaut de Zwolle, a chain of pure fifths.
	TuningPythagorean: {1, 256. / 243, 9. / 8, 32. / 27, 81. / 64, 4. / 3, 1024. / 729, 3. / 2, 128. / 81, 27. / 16, 16. / 9, 243. / 128},
	// highschool1.scl: First 12-note Highschool scale.
	TuningJust7: {1, 21. / 20, 9. / 8, 6. / 5, 5. / 4, 4. / 3, 7. / 5, 3. / 2, 8. / 5, 5. / 3, 7. / 4, 15. / 8},
	// meanquar.scl is Pietro Aaron's (1523), a chain of fifths of 5^(1/4).
	// Here the chain runs from five fifths under the root to six over it, so
	// that the minor sixth is a pure 8/5.
	TuningMeantone: tuningChain(math.Pow(5, 0.25), -5, 6),
	// carlos_harm.scl: Wendy Carlos's harmonic scale, twelve of the harmonics
	// 16 to 32.
	TuningHarmonics: {1, 17. / 16, 18. / 16, 19. / 16, 20. / 16, 21. / 16, 22. / 16, 24. / 16, 26. / 16, 27. / 16, 28. / 16, 30. / 16},
	// carlos_super.scl: Carlos Super Just.
	TuningSuperJust: {1, 17. / 16, 9. / 8, 6. / 5, 5. / 4, 4. / 3, 11. / 8, 3. / 2, 13. / 8, 5. / 3, 7. / 4, 15. / 8},
	// young-lm_piano.scl, and Kyle Gann (https://www.kylegann.com/wtp.html), who
	// says why two keys sound lower than the one before.
	TuningWellTuned: {1, 567. / 512, 9. / 8, 147. / 128, 21. / 16, 1323. / 1024, 189. / 128, 3. / 2, 49. / 32, 7. / 4, 441. / 256, 63. / 32},
	// werck3.scl, with its cents as the roots they stand for: the fifths C-G,
	// G-D, D-A and B-F sharp are a quarter of the Pythagorean comma narrow.
	TuningWerckmeister: {1, 256. / 243, 64 * math.Sqrt2 / 81, 32. / 27, 256 * math.Pow(2, 0.25) / 243, 4. / 3, 1024. / 729,
		8 * math.Pow(2, 0.75) / 9, 128. / 81, 1024 * math.Pow(2, 0.25) / 729, 16. / 9, 128 * math.Pow(2, 0.25) / 81},
}

// tuningChain is the scale of a chain of fifths, from fifth number lo to hi
// counted from the root, folded into one octave.
func tuningChain(fifth float64, lo, hi int) (out [12]float64) {
	for n := lo; n <= hi; n++ {
		r := math.Pow(fifth, float64(n))
		out[((n*7)%12+12)%12] = r / math.Exp2(math.Floor(math.Log2(r)+1e-9))
	}
	return out
}

// Cents is how far midi is moved from equal temperament with the ratios
// measured from the note chord, or from the key Root says when it says one.
// The root itself stays where equal temperament has it.
func (t Tuning) Cents(midi, chord int) float64 {
	if t.Amount == 0 {
		return 0
	}
	ratios, ok := tuningRatios[t.Scale]
	if !ok {
		ratios = tuningRatios[TuningJust5]
	}
	if i := slices.Index(TuningRoots, t.Root); i > 0 {
		chord = i - 1
	}
	step := ((midi-chord)%12 + 12) % 12
	return t.Amount * (1200*math.Log2(ratios[step]) - float64(100*step))
}

// Hz is midi's pitch in the tuning, with the ratios measured from chord as
// Cents measures them. Every note number the synth sounds becomes a
// frequency by Cents.
func (t Tuning) Hz(midi, chord int) float64 { return Hz(midi) * CentsRatio(t.Cents(midi, chord)) }

// TuningGlideSeconds is how long a sounding note takes to its new pitch when
// what it is measured from changes: too short to hear as a slide, long
// enough not to click.
const TuningGlideSeconds = 0.06

// TuningGlide is a straight move from From to To cents in Over seconds from
// time At. Joined says that the move before it was still under way, and ends
// at At.
type TuningGlide struct {
	At, From, To, Over float64
	Joined             bool
}

// tuningChange is a note measured from the root chord from time at on.
type tuningChange struct {
	at    float64
	chord int
}

// TuningCourse is one note's tuning as it sounds: what it is measured from
// and when that changes, and the glides that makes.
type TuningCourse struct {
	midi    int
	start   float64
	changes []tuningChange
	glides  []TuningGlide
}

// TuningCourseOf is the course of a note of midi that starts at start.
func TuningCourseOf(midi int, start float64) TuningCourse {
	return TuningCourse{midi: midi, start: start}
}

// Glides is the glides still to be followed, for a source that joins the note.
func (c *TuningCourse) Glides() []TuningGlide { return c.glides }

// Cents is how far from equal temperament the note is at time t.
func (c *TuningCourse) Cents(t float64) float64 {
	for i := len(c.glides) - 1; i >= 0; i-- {
		if c.glides[i].At <= t || i == 0 {
			return c.glides[i].cents(t)
		}
	}
	return 0
}

func (g TuningGlide) cents(t float64) float64 {
	switch {
	case t >= g.At+g.Over:
		return g.To
	case t <= g.At:
		return g.From
	}
	return g.From + (g.To-g.From)*(t-g.At)/g.Over
}

// ChordSet measures the note from chord from time at on, now being the time,
// and answers the glides from at on, none when its pitch does not change.
func (c *TuningCourse) ChordSet(t Tuning, chord int, at, now float64) []TuningGlide {
	at = max(at, c.start)
	i := len(c.changes)
	for i > 0 && c.changes[i-1].at >= at {
		i--
	}
	j := i
	for j < len(c.changes) && c.changes[j].at == at {
		j++
	}
	c.changes = slices.Replace(c.changes, i, j, tuningChange{at, chord})
	return c.Retune(t, at, now)
}

// Retune has the note follow t from time at on, now being the time, and
// answers the glides from at on, none when its pitch does not change.
func (c *TuningCourse) Retune(t Tuning, at, now float64) []TuningGlide {
	c.forget(now)
	at = max(at, c.start)
	from := c.Cents(at)
	joined := false
	kept := len(c.glides)
	for kept > 0 && c.glides[kept-1].At >= at {
		kept--
	}
	was := c.glides[kept:]
	moves := false
	for _, g := range was {
		moves = moves || g.From != g.To || g.To != 0
	}
	c.glides = slices.Clone(c.glides[:kept])
	add := func(at, to float64) {
		over := TuningGlideSeconds
		if at <= c.start {
			from, over = to, 0
		}
		if n := len(c.glides); n > 0 {
			joined = c.glides[n-1].cut(at)
		}
		moves = moves || from != to || joined || (over == 0 && to != 0)
		c.glides = append(c.glides, TuningGlide{At: at, From: from, To: to, Over: over, Joined: joined})
	}
	for i, ch := range c.changes {
		switch {
		case i+1 < len(c.changes) && c.changes[i+1].at <= at:
			continue
		case ch.at <= at:
			add(at, t.Cents(c.midi, ch.chord))
		default:
			from = c.Cents(ch.at)
			add(ch.at, t.Cents(c.midi, ch.chord))
		}
	}
	if !moves {
		return nil
	}
	return c.glides[kept:]
}

// cut ends the glide at time at, where it is then, and reports whether it
// was still under way.
func (g *TuningGlide) cut(at float64) bool {
	if at >= g.At+g.Over {
		return false
	}
	g.To, g.Over = g.cents(at), at-g.At
	return true
}

// forget drops what is over and done with by time now.
func (c *TuningCourse) forget(now float64) {
	for len(c.changes) > 1 && c.changes[1].at <= now {
		c.changes = c.changes[1:]
	}
	for len(c.glides) > 1 && c.glides[1].At <= now {
		c.glides = c.glides[1:]
	}
}
