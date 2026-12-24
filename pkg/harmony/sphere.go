package harmony

import (
	"image"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Sphere is a planet that remembers a song: the sound now is wound round it as
// a bright ribbon, and the chords before it stay where they were, each in its
// lowest note's color, and fade.
//
// The ribbon is the Polar embedding's with the length left out: the sound now,
// a while before and twice that, as a direction, so that its timbre, its
// tuning and its noise show. The notes heard in it decide where it lies, its
// color and what is remembered. It starts where the lowest note does (sphereSound)
// and is as long as the notes take to come back together, so that a steady
// chord in tune closes and stands still. Each lowest note's chords are turned
// round the axis by its place in the circle of fifths, so that related ones lie
// close and none hides another. A sound with no note faces the viewer.
type Sphere struct {
	View     beampath.View // the side it is seen from, for its outline (beam.go)
	Listener *Listener
	Lag      float64 // how far back the embedding looks, in degrees of the lowest note's turn
	Wide     float64 // the ribbons' width, in degrees of the sphere
	Fade     float64 // seconds a chord is remembered
	Keep     int     // how many chords are
	Apart    float64 // degrees from a note's chords to those a fifth up
	Follow   float64 // how far the planet turns to face its chord, 0 to 1

	sound   sphereSound
	strange float64 // seconds of sound with no note in it
	quiet   float64 // and of silence since
	tone    float64 // how much the sound comes back to itself, as notes do, 0 to 1
	ending  bool    // the sound has just been cut off, within the ribbon

	low         int // the lowest note of the chord drawn
	octave      int // and its octave, from middle C's
	lowKey      int // the same as a MIDI key
	turns       int
	turn        float64 // the longitude at the front, in degrees
	on          [Classes]bool
	live        ribbon
	steady      ribbon // live as it was while its chord stood
	stood       float64
	steadyKeyed bool     // steady is of the rack's own keys, however short
	steadyLevel float64  // of its weakest note
	layers      []ribbon // the oldest first

	verts []float32
	faces []uint16
	pic   *image.RGBA
}

const (
	// LayersMax is the most chords a Sphere remembers.
	LayersMax = 16

	shell     = 0.945                             // the planet, under the ribbons
	liftFirst = 0.97                              // the oldest ribbon
	liftWhole = 0.06                              // from the oldest ribbon to the newest
	liftLive  = 0.025                             // along the newest, brightest and most often crossing itself
	liftOwn   = 0.7 * liftWhole / (LayersMax + 1) // along any other
	// ribbonBend is the most a piece of a ribbon bends, in radians. A piece
	// is flat and dips under the sphere by an eighth of its square, which has
	// to be less than the ribbons are apart, or they show through each other
	// in specks where they cross.
	ribbonBend = 0.05
	// surfaceMost is how many vertices all the ribbons may have together.
	surfaceMost = 60000
	memory      = 0.62 // how bright a chord is once it is only remembered
)

// An orbit's tilt, in radians: 25 degrees for middle C's octave, and so much
// more for each octave under it and less for each over it.
const (
	orbitTilt   = 25 * math.Pi / 180
	orbitOctave = 13 * math.Pi / 180
)

// NewSphere is a Sphere that has heard nothing.
func NewSphere() *Sphere {
	return &Sphere{Listener: NewListener(), Lag: 90, Wide: 3.5, Fade: 60, Keep: 12, Apart: 30, turns: 1, tone: 1}
}

// Hear takes the next samples of the signal, rate a second.
func (s *Sphere) Hear(x []float32, rate int) {
	s.Listener.Hear(x, rate)
	s.sound.hear(x, rate)
}

// Reach is how far the figure goes from its middle.
func (s *Sphere) Reach() float64 { return Size * (liftFirst + liftWhole + liftLive) }

// Advance moves the sphere on dt seconds.
func (s *Sphere) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	s.sound.starved += dt
	settled := s.Listener.Advance(dt)
	now := s.Listener.Chord()
	silent := now == ([Classes]bool{})
	if settled || silent {
		s.remember(settled && s.Listener.passed(s.stood))
	}
	for i := range s.layers {
		s.layers[i].light -= dt / min(max(s.Fade, 1), 600)
	}
	for len(s.layers) > 0 && (s.layers[0].light <= 0 || len(s.layers) > min(max(s.Keep, 0), LayersMax)) {
		s.layers = append(s.layers[:0], s.layers[1:]...)
	}
	notes := s.sounding()
	if notes && !s.tonal(dt) {
		notes, s.stood = false, 0 // not a chord to remember
	}
	if !notes {
		s.on = [Classes]bool{}
		if !s.noteless(dt) {
			s.live.light = max(s.live.light-dt/0.4, 0)
		}
		return
	}
	s.strange, s.quiet = 0, 0
	s.trace(dt, settled)
	if !silent && now == s.Listener.on {
		s.live.chord = now
		// Its notes fall away one after another, and the ribbon unwinds with
		// them. What is kept is how it was at its fullest.
		weakest := 1.0
		for c, on := range now {
			if on {
				weakest = min(weakest, s.Listener.Level[c])
			}
		}
		if s.stood == 0 {
			s.steadyLevel = 0
		}
		heard := s.steady.ideal && !s.live.ideal && weakest > 0.5
		if (weakest >= 0.97*s.steadyLevel || heard) && !s.ending {
			s.steady.keep(&s.live)
			s.steadyKeyed, s.steadyLevel = s.Listener.Keyed(), max(s.steadyLevel, weakest)
		}
		s.stood += dt
	}
}

// tonal reports whether the notes heard are notes, and not peaks in a noise: the
// sound is much the same again after the turns that bring them back together.
func (s *Sphere) tonal(dt float64) bool {
	h := &s.sound
	if s.Listener.Keyed() || h.rate == 0 {
		s.tone = 1
		return true
	}
	cycle := h.rate / keyHz(max(s.Listener.LowestKey, 0)) * float64(chordTurns(&s.Listener.on, max(s.Listener.Lowest, 0)))
	look := int(min(cycle, soundWindow*h.rate))
	if h.take(2*look+int(soundLook*h.rate)) > soundFloor {
		s.tone += (max(h.again(look), 0) - s.tone) * (1 - math.Exp(-dt/0.1))
	}
	return s.tone > 0.2
}

func (s *Sphere) sounding() bool {
	for _, on := range s.Listener.on {
		if on {
			return true
		}
	}
	return false
}

// remember keeps the chord that has just ended, in place of the same one
// played before, but not one that was only on the way to the next.
func (s *Sphere) remember(passed bool) {
	if s.stood > 0 && !passed && (s.stood >= passingTime || s.steadyKeyed) {
		old := s.steady.copied()
		old.light = 1
		kept := s.layers[:0]
		for _, l := range s.layers {
			if l.chord != old.chord || l.lowest != old.lowest || l.octave != old.octave {
				kept = append(kept, l)
			}
		}
		kept = append(kept, old)
		s.layers = kept
	}
	s.stood = 0
}

// The most turns of its lowest note a chord is wound for, and how far in
// semitones a note may be from its whole number of turns to that many.
const (
	turnsMost = 8
	turnsNear = 0.36
)

// chordTurns is the fewest turns of the lowest note in which each note of the
// chord makes nearly a whole number too, or the best of them: 4 for a major
// chord, where the notes make 4, 5 and 6.
func chordTurns(chord *[Classes]bool, lowest int) int {
	best, turns := math.Inf(1), 1
	for n := 1; n <= turnsMost; n++ {
		worst := 0.0
		for up := range Classes {
			if chord[(lowest+up)%Classes] {
				whole := float64(noteTurns(up, n)) / float64(n)
				worst = max(worst, math.Abs(Classes*math.Log2(whole)-float64(up)))
			}
		}
		if worst < best-1e-9 {
			best, turns = worst, n
		}
		if worst <= turnsNear {
			break
		}
	}
	return turns
}

// noteTurns is how many turns a note so many semitones up makes while the
// lowest makes n, to the nearest whole one.
func noteTurns(up, n int) int {
	return int(math.Round(math.Pow(2, float64(up)/Classes) * float64(n)))
}

// trace puts the ribbon where the notes sounding have it, and winds it of the
// sound itself. The notes say only where it lies, its color, and how much of
// the sound is once round: as many turns of the lowest note as bring the
// others back to where they were.
func (s *Sphere) trace(dt float64, settled bool) {
	l := s.Listener
	// The lowest note as a chord comes in, and not as it dies away.
	for c, on := range l.on {
		settled = settled || on && !s.on[c]
	}
	if settled {
		s.low, s.octave = max(l.Lowest, 0), (max(l.LowestKey, 0)-60+10*Classes)/Classes-10
		s.lowKey = max(l.LowestKey, 0)
	}
	// Without the notes dying away, which would wind it for a chord nobody
	// is playing.
	var sure [Classes]bool
	for c, on := range l.on {
		sure[c] = on && l.Level[c] > 0.5
	}
	if s.stood == 0 || slices.Max(l.Level[:]) >= s.steadyLevel/2 {
		s.turns = chordTurns(&sure, s.low)
	}
	if s.live.lowest == noNote {
		s.live.light = 0
	}
	s.on, s.live.lowest, s.live.octave = l.on, s.low, s.octave
	s.windNotes(settled)
	s.live.light += (1 - s.live.light) * (1 - math.Exp(-dt/0.06))
	if l.keys.down {
		s.live.light = 1
	}
	to := s.longitudeOf(s.low)
	to = s.turn + math.Remainder(to-s.turn, 360)
	s.turn += (to - s.turn) * (1 - math.Exp(-dt/followTime))
}

// windNotes winds the ribbon of the sound as it is now. fresh is for a chord
// just come in, which starts where all its notes are at their highest
// together, or as near as they come to that.
func (s *Sphere) windNotes(fresh bool) {
	h := &s.sound
	tilt := orbitTilt - orbitOctave*float64(min(max(s.octave, -4), 4))
	lagTurns := min(max(s.Lag, 10), 170) / 360
	rate := max(h.rate, 8000)
	hz := keyHz(s.lowKey)
	turn := rate / hz
	turns := float64(s.turns)
	turns *= max(math.Ceil(soundShort*rate/(turns*turn)), 1)
	turns = max(min(turns, math.Floor(soundWindow*rate/turn)), 1)
	rms := h.take(int((turns+4+2*lagTurns)*turn*1.05 + (soundBack+soundLook)*rate))
	if rms < soundFloor {
		if s.Listener.keys.down || s.live.light < 0.02 {
			signal, loud := s.pureTones()
			s.live.wound(signal, 0, float64(s.turns), lagTurns, loud, tilt)
			s.live.ideal = true
			s.ending = false
			h.shapeOf(signal, 0, float64(s.turns))
		}
		return
	}
	if fresh {
		signal, _ := s.pureTones()
		h.shapeOf(signal, 0, turns)
	}
	turn, begins, ok := h.period(hz)
	long, lag := turns*turn, lagTurns*turn
	newest := float64(len(h.near)-1) - long - lag
	var from float64
	if ok {
		// The newest place the lowest note is at its highest, or one a few
		// turns before.
		from = begins - math.Ceil((begins-newest)/turn)*turn
		from = h.begin(from, turn, long, max(newest-float64(s.turns)*turn-soundBack*rate, lag))
	} else {
		from = h.crossing(newest, long, max(newest-soundBack*rate, lag))
	}
	h.shapeOf(h.at, from, long)
	loud := h.levelAt(from, long)
	s.ending = rms < 0.7*loud
	s.live.wound(h.at, from, long, lag, loud, tilt)
	s.live.ideal = false
}

// pureTones is the chord as pure tones in whole-number ratios to its lowest
// note, by turns of that, and how loud it is: what a key's ribbon is until its
// sound is heard, and where a chord's ribbon starts.
func (s *Sphere) pureTones() (signal func(turn float64) float64, rms float64) {
	level := &s.Listener.Level
	return func(turn float64) float64 {
		sum := 0.0
		for up := range Classes {
			if v := level[(s.low+up)%Classes]; v > 1e-3 {
				sum += v * math.Cos(2*math.Pi*turn*float64(noteTurns(up, s.turns))/float64(s.turns))
			}
		}
		return sum
	}, math.Sqrt(sumSquares(level[:]) / 2)
}

func sumSquares(x []float64) (sum float64) {
	for _, v := range x {
		sum += v * v
	}
	return sum
}

// noteless draws a sound that has no note the Listener knows, such as speech or
// a drum: on a ring of its own that faces the viewer, in the outline's color.
// It reports whether there is one to draw.
func (s *Sphere) noteless(dt float64) bool {
	h := &s.sound
	if h.rate == 0 || s.Listener.Keyed() {
		return false
	}
	if h.loud() < noteFloor {
		if s.quiet += dt; s.quiet > 1 {
			s.strange, s.tone = 0, 1
		}
		return false
	}
	s.quiet = 0
	// A note takes a moment to be known for one.
	if s.strange += dt; s.strange < noteWait {
		return false
	}
	look := int((soundLook + soundBack) * h.rate)
	h.take(look)
	quarter := h.quarter(dt)
	lag := quarter * min(max(s.Lag, 10), 170) / 90
	long := min(max(16*quarter, 0.008*h.rate), 0.02*h.rate)
	newest := float64(look-1) - long - lag
	from := h.crossing(newest, long, max(newest-0.02*h.rate, lag))
	h.shapeOf(h.at, from, long)
	if s.live.lowest != noNote {
		s.live.light = 0
	}
	s.live.lowest, s.live.octave, s.live.ideal, s.live.chord = noNote, 0, false, [Classes]bool{}
	s.live.wound(h.at, from, long, lag, h.levelAt(from, long), math.Pi/2)
	s.live.light += (1 - s.live.light) * (1 - math.Exp(-dt/0.03))
	return true
}

const (
	noteFloor = 0.002 // the RMS a sound with no note is drawn from
	noteWait  = 0.12  // seconds it sounds first
)

// longitudeOf is where the front of note low's chords is, in degrees: by its
// place in the circle of fifths.
func (s *Sphere) longitudeOf(low int) float64 {
	if low == noNote {
		return 0
	}
	fifths := low * 7 % Classes
	if fifths > Classes/2 {
		fifths -= Classes
	}
	return float64(fifths) * s.Apart
}

// The sphere's picture: a band for each note's color, one for the planet and one
// for a sound with no note,
// dark to light across and from edge to edge of a ribbon up.
const (
	bandHigh  = 12
	bandWide  = 64
	planet    = Classes
	strangers = Classes + 1 // a sound with no note
	latitudes = 32
	longitude = 64
)

func bandAt(band int, light, across float64) (u, v float32) {
	x := 1 + min(max(light, 0), 1)*(bandWide-2)
	y := float64(band*bandHigh) + 1 + across*(bandHigh-2)
	return float32(x / bandWide), float32(1 - y/((Classes+2)*bandHigh))
}

func (s *Sphere) paint() {
	s.pic = image.NewRGBA(image.Rect(0, 0, bandWide, (Classes+2)*bandHigh))
	ground := [3]float64{0.05, 0.06, 0.1}
	for band := range Classes + 2 {
		for y := range bandHigh {
			for x := range bandWide {
				light := min(max((float64(x)-0.5)/(bandWide-2), 0), 1)
				across := math.Abs(min(max((float64(y)-0.5)/(bandHigh-2), 0), 1)*2 - 1)
				var c [3]float64
				if band == planet {
					for a := range c {
						c[a] = ground[a] * (0.25 + 2.2*light)
					}
				} else {
					hue := [3]float64{0.8, 0.85, 0.9}
					if band < Classes {
						hue = noteColor(band)
					}
					core := max(1-across*1.6, 0) * light * light
					body := light * (1 - 0.55*across*across)
					for a := range c {
						v := ground[a]*(1-light) + hue[a]*body
						c[a] = v + (1-v)*0.6*core
					}
				}
				o := s.pic.PixOffset(x, band*bandHigh+y)
				for a := range c {
					s.pic.Pix[o+a] = uint8(min(max(c[a], 0), 1) * 255)
				}
				s.pic.Pix[o+3] = 255
			}
		}
	}
}

func (s *Sphere) vertex(p [3]float64, r float64, u, v float32) uint16 {
	s.verts = append(s.verts, float32(Size*r*p[0]), float32(Size*r*p[1]), float32(Size*r*p[2]), u, v)
	return uint16(len(s.verts)/5 - 1) //nolint:gosec // 17 ribbons and a globe are under 20000
}

// Surface is the sphere now.
func (s *Sphere) Surface() *rasterview.Surface {
	if s.pic == nil {
		s.paint()
	}
	s.verts, s.faces = s.verts[:0], s.faces[:0]
	s.globe()
	for i := range s.layers {
		s.wind(&s.layers[i], memory*min(s.layers[i].light, 1), liftFirst+liftWhole*float64(i)/(LayersMax+1), liftOwn, 0.75)
	}
	s.wind(&s.live, s.live.light, liftFirst+liftWhole*LayersMax/(LayersMax+1), liftLive, 1)
	return &rasterview.Surface{Verts: s.verts, Faces: s.faces, Pic: s.pic}
}

// globe is the planet, lit from the upper left.
func (s *Sphere) globe() {
	for i := range latitudes + 1 {
		sp, cp := math.Sincos(math.Pi * float64(i) / latitudes)
		for j := range longitude + 1 {
			st, ct := math.Sincos(2 * math.Pi * float64(j) / longitude)
			p := [3]float64{sp * st, cp, sp * ct}
			light := 0.5 + 0.5*(-0.4*p[0]+0.6*p[1]+0.69*p[2])
			u, v := bandAt(planet, light, 0.5)
			k := s.vertex(p, shell, u, v)
			if i > 0 && j > 0 {
				w := uint16(longitude + 1)
				s.faces = append(s.faces, k-1, k-w-1, k, k, k-w-1, k-w)
			}
		}
	}
}

// wind lays r on the sphere from radius out, rising by lift along it, wide of
// the ribbons' width.
func (s *Sphere) wind(r *ribbon, light, out, lift, wide float64) {
	if light < 0.02 || len(r.at) < 2 {
		return
	}
	// Held to the knob's range: a wide ribbon is cut into strips, and the vertices
	// are counted in 16 bits.
	half := min(max(s.Wide, 0), 12) * math.Pi / 360 * wide
	sin, cos := math.Sincos((s.longitudeOf(r.lowest) - s.turn*min(max(s.Follow, 0), 1)) * math.Pi / 180)
	at := func(i int) [3]float64 {
		p := &r.at[min(max(i, 0), len(r.at)-1)]
		return [3]float64{p[0]*cos + p[2]*sin, p[1], p[2]*cos - p[0]*sin}
	}
	strips := 1 + int(half/ribbonBend) // side by side, a wide ribbon's
	band := r.lowest
	if band == noNote {
		band = strangers
	}
	first := true
	lay := func(p, a, b [3]float64, bright, along float64) {
		dir := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
		side := [3]float64{p[1]*dir[2] - p[2]*dir[1], p[2]*dir[0] - p[0]*dir[2], p[0]*dir[1] - p[1]*dir[0]}
		if long := math.Sqrt(side[0]*side[0] + side[1]*side[1] + side[2]*side[2]); long > 1e-9 {
			for k := range side {
				side[k] *= half * (0.35 + 0.65*bright) / long
			}
		}
		// Each winding a little over the one before, where they cross.
		r0 := out + lift*along
		lit := light * (0.25 + 0.75*bright)
		row := uint16(strips + 1) //nolint:gosec // a ribbon is a few strips wide
		for c := range row {
			f := float64(c) / float64(strips)
			w := 1 - 2*f
			// Its edges are as far out as its middle would be.
			out := r0 / math.Sqrt(1+w*w*(side[0]*side[0]+side[1]*side[1]+side[2]*side[2]))
			u, v := bandAt(band, lit, f)
			k := s.vertex([3]float64{p[0] + w*side[0], p[1] + w*side[1], p[2] + w*side[2]}, out, u, v)
			if !first && c > 0 {
				s.faces = append(s.faces, k-row-1, k-row, k-1, k-row, k, k-1)
			}
		}
		first = false
	}
	// All the ribbons there can be have to fit in 16 bits.
	most := float64(surfaceMost) / float64((LayersMax+1)*(strips+1))
	every := 1 + int(float64(len(r.at))/(0.4*most))
	long, last := 0.0, len(r.at)-1
	for i := 0; i < last; i += every {
		long += arc(r.at[i], r.at[min(i+every, last)])
	}
	bend := max(ribbonBend, long/(0.6*most))
	for i := 0; i < len(r.at); i += every {
		p, b := at(i), at(i+every)
		lay(p, at(i-every), b, r.bright[i], float64(i)/float64(last))
		// Round the planet and not through it, where the ribbon hurries.
		far := arc(p, b)
		parts := min(int(far/bend), 60)
		if parts < 1 || far > 3.1 {
			continue
		}
		for k := 1; k <= parts; k++ {
			u := float64(k) / float64(parts+1)
			lay(between(p, b, far, u), p, b, r.bright[i]+(r.bright[min(i+every, last)]-r.bright[i])*u, (float64(i)+u*float64(every))/float64(last))
		}
	}
}
