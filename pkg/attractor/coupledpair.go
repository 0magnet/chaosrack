package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/coupled"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// The Coupled Pair: two copies of one flow that listen to each other
// (pkg/coupled), as two beams, or as one of them against the other.

// modelCoupledPair is the Coupled Pair. Its knobs rebuild nothing: the pair
// runs on at what they say.
var modelCoupledPair = Model{
	Key: "coupled", Label: "Coupled Pair", Class: ClassParametric, Clocked: true, Silent: true, Native: NativeMoving,
	SoundFigure: soundFigureOf(newCoupledPair), Readouts: []string{"apart"},
	Colors: modelColors(3, 8), Opens: ModelOpening{Pose: [3]float64{10, 25, 0}, Links: true, Flat: "coupled-view"},
	Equation: coupledEquation,
	Knobs: []ModelKnob{
		coupledKnob(modelKnob("coupled-couple", "couple", 0, 0, coupled.CoupleMost, 0.01)),
		coupledKnob(modelDial("coupled-listen", "listen", 0, []string{"one", "both"}, nil)),
		coupledKnob(modelKnob("coupled-differ", "differ", 0.1, coupled.MismatchLeast, coupled.MismatchMost, 0.01)),
		coupledKnob(modelKnob("coupled-nudge", "nudge", 0, 0, 1, 0.01)),
		coupledKnob(modelDial("coupled-flow", "flow", 0,
			coupledFlowNames, []string{"lrnz", "rosl", "halv", "chua", "arnd"})),
		coupledKnob(modelDial("coupled-view", "view", 1, []string{"x of one against x of the other", "both figures"}, []string{"x1 x2", "two"})),
	},
}

// coupledFlowNames are wander.Flows' names, in their order.
var coupledFlowNames = []string{"Lorenz", "Rössler", "Halvorsen", "Chua", "Arneodo"}

func coupledKnob(k ModelKnob) ModelKnob {
	k.Quiet, k.Unswept = true, true
	return k
}

const (
	// coupledTurnsPerSecond is how fast the picture's pair runs at SPEED 1.
	coupledTurnsPerSecond = 2
	// coupledPlacesPerTurn is how finely it is drawn, and coupledTrailShare
	// how much of TRAIL is one beam's: 20000 is about eleven turns of each,
	// few enough to tell two lines on one attractor apart.
	coupledPlacesPerTurn = 256
	coupledTrailShare    = 7
	// coupledRunIn is how many turns it has run before it is first seen, so
	// that a link shows what its COUPLE does.
	coupledRunIn = 40
	// coupledSettles is how many frames it takes for a link's knobs to be set.
	coupledSettles = 3
	// The colors along the MAP of the first beam and of the second. On turbo
	// they are green and orange, and nearly white where both are.
	coupledFirstAge, coupledSecondAge = 0.32, 0.8
	// coupledCrossSize is how far x1 and x2 go on the screen.
	coupledCrossSize = 0.85
	// CoupledTurnsPerStep is how far Model Out's pair goes in what is one step
	// of another flow (SPD).
	CoupledTurnsPerStep = 1.0 / 128
)

// coupledPlace is where the two were at one moment.
type coupledPlace struct {
	at     [2][3]float64
	x1, x2 float64
}

// CoupledPair is the picture's pair and its trail.
type CoupledPair struct {
	set   coupled.Settings
	pair  coupled.Pair
	cross bool // the view is x1 against x2

	trail int
	speed float64
	owed  float64 // the part of a place run on but not yet taken
	ring  []coupledPlace
	head  int // where the oldest is

	path  beampath.Path
	shown int              // how many frames have been drawn, up to a few
	begun coupled.Settings // what it was run in at

	outline      [][3]float64
	outlineOf    int
	outlineCross bool
}

// newCoupledPair is the pair before its knobs are set.
func newCoupledPair() *CoupledPair { return &CoupledPair{trail: 20000, speed: 1} }

// NewCoupledPair is the pair at the model's defaults.
func NewCoupledPair() *CoupledPair {
	p := newCoupledPair()
	for _, k := range modelCoupledPair.Knobs {
		p.Set(k.ID, k.Def)
	}
	return p
}

// coupledSet turns knob id of s to v, reporting whether it is one of the
// pair's own.
func coupledSet(s *coupled.Settings, id string, v float32) bool {
	switch id {
	case "coupled-couple":
		s.Couple = float64(v)
	case "coupled-listen":
		s.Mutual = v > 0.5
	case "coupled-differ":
		s.Mismatch = float64(v)
	case "coupled-nudge":
		s.Nudge = float64(v)
	case "coupled-flow":
		s.Flow = knobInt(float64(v))
	default:
		return false
	}
	return true
}

// Set turns knob id to v, reporting whether the pair has it.
func (p *CoupledPair) Set(id string, v float32) bool {
	if id == "coupled-view" {
		p.cross = v < 0.5
		return true
	}
	return coupledSet(&p.set, id, v)
}

// Pace sets TRAIL, and SPEED as how many times as fast it runs.
func (p *CoupledPair) Pace(trail int, speed float64) { p.trail, p.speed = trail, speed }

// Hear takes no sound: it draws its own.
func (p *CoupledPair) Hear([4][]float32, int) {}

// Reach is how far the figure goes from its middle.
func (p *CoupledPair) Reach() float64 { return 1.2 }

// Apart is how far apart the two are, as a share of the attractor's width.
func (p *CoupledPair) Apart() float64 { return p.pair.Apart() }

// take runs the pair on by one place of the trail.
func (p *CoupledPair) take() {
	p.pair.Advance(1.0 / coupledPlacesPerTurn)
	o := &p.ring[p.head]
	o.at = p.pair.Places()
	o.x1, o.x2 = p.pair.Across()
	p.head = (p.head + 1) % len(p.ring)
}

// trailKeep makes the trail n places long, keeping the newest it has. What a
// longer one has not run yet stands where the oldest is.
func (p *CoupledPair) trailKeep(n int) {
	was := len(p.ring)
	if was == n {
		return
	}
	ring := make([]coupledPlace, n)
	for i := range ring {
		if was > 0 {
			ring[i] = p.ring[(p.head+max(was-n+i, 0))%was]
		}
	}
	p.ring, p.head = ring, 0
	if was == 0 {
		p.pair.Advance(coupledRunIn)
		for range n {
			p.take()
		}
	}
}

// Next is the beam's path dt seconds after the last.
func (p *CoupledPair) Next(dt float64) *beampath.Path {
	if p.shown < coupledSettles && p.set != p.begun {
		// A link's knobs come a moment after the model: run it in at them.
		p.pair, p.ring, p.begun = coupled.Pair{}, nil, p.set
	}
	p.shown = min(p.shown+1, coupledSettles)
	p.pair.Set(p.set)
	p.trailKeep(max(p.trail/coupledTrailShare, 2))
	p.owed += max(dt, 0) * p.speed * coupledTurnsPerSecond * coupledPlacesPerTurn
	for ; p.owed >= 1; p.owed-- {
		p.take()
	}
	p.path.Reset()
	n := len(p.ring)
	draw := func(age func(i int) float64, at func(o *coupledPlace) beampath.Point) {
		for i := range n {
			o := &p.ring[(p.head+i)%n]
			if i == 0 {
				p.path.Begin(at(o), age(i), 1)
				continue
			}
			p.path.To(at(o), age(i), 1)
		}
	}
	if p.cross {
		draw(func(i int) float64 {
			return coupledFirstAge + (coupledSecondAge-coupledFirstAge)*float64(i)/float64(n-1)
		}, func(o *coupledPlace) beampath.Point {
			return beampath.Point{coupledCrossSize * o.x1, coupledCrossSize * o.x2}
		})
		return &p.path
	}
	for i, age := range [2]float64{coupledFirstAge, coupledSecondAge} {
		draw(func(int) float64 { return age }, func(o *coupledPlace) beampath.Point { return o.at[i] })
	}
	return &p.path
}

// FigureNext is the figure dt seconds after the last.
func (p *CoupledPair) FigureNext(dt float64) Figure { return pathFigure(p.Next(dt)) }

// Outline is how far round the attractor goes that both run on, or the square
// of x1 against x2, which holds the view still while the two run.
func (p *CoupledPair) Outline() [][3]float64 {
	if p.outline != nil && p.outlineOf == p.set.Flow && p.outlineCross == p.cross {
		return p.outline
	}
	p.outline, p.outlineOf, p.outlineCross = p.outline[:0:0], p.set.Flow, p.cross
	if p.cross {
		const e = coupledCrossSize
		p.outline = [][3]float64{{e, e}, {-e, e}, {e, -e}, {-e, -e}}
		return p.outline
	}
	var free coupled.Pair
	free.Set(coupled.Settings{Flow: p.set.Flow})
	for range 1500 {
		free.Advance(1.0 / 16)
		p.outline = append(p.outline, free.Places()[0])
	}
	return p.outline
}

// coupledEquation is what the Equation module says of the pair.
func coupledEquation(k []float64) [4][2]string {
	flow := min(max(knobInt(k[4]), 0), len(wander.Flows)-1)
	exponent := coupled.Exponents[flow]
	number := func(x float64) string { return strconv.FormatFloat(x, 'f', 3, 64) }
	lines := [4][2]string{
		{"a", "da/dt = f(a)"},
		{"b", "db/dt = f(b) + K(a - b)"},
		{"f", coupledFlowNames[flow]},
		{"K", number(exponent*k[0]) + ", in step past " + number(exponent)},
	}
	if k[1] > 0.5 {
		lines[0][1], lines[1][1] = "da/dt = f(a) + K(b - a)/2", "db/dt = f(b) + K(a - b)/2"
	}
	return lines
}

// coupledApartText is how far apart the two are, in hundredths of the
// attractor's width.
func coupledApartText(apart float64) string {
	x := 100 * apart
	if x < 9.95 {
		return strconv.FormatFloat(x, 'f', 2, 64)
	}
	return strconv.FormatFloat(x, 'f', 1, 64)
}

// CoupledVoice is Model Out's pair: x of the first, x of the second, and half
// their difference, which falls silent as they fall into step.
type CoupledVoice struct {
	set     coupled.Settings
	pair    coupled.Pair
	level   keysynth.LevelGlide
	started bool
}

// Follow has it play at o's knobs.
func (v *CoupledVoice) Follow(o *CoupledVoice) { v.set = o.set }

// Set turns knob id of the pair to v.
func (v *CoupledVoice) Set(id string, x float32) { coupledSet(&v.set, id, x) }

// Render fills out[c][:n] at level (0 to 1) of full scale, the flows going
// steps steps a sample, at rate samples a second.
func (v *CoupledVoice) Render(out *[3][]float32, n int, steps, level, rate float64) {
	v.pair.Set(v.set)
	share := keysynth.LevelGlideShare(rate, keysynth.LevelGlideSeconds)
	if !v.started {
		// It comes up from nothing, without a click.
		v.started = true
		v.level.Next(0, share)
	}
	for i := range n {
		v.pair.Advance(steps * CoupledTurnsPerStep)
		a, b := v.pair.Across()
		g := v.level.Next(level, share)
		a, b = coupledClip(a*g), coupledClip(b*g)
		out[0][i], out[1][i], out[2][i] = float32(a), float32(b), float32((a-b)/2)
	}
}

// coupledClip rounds off what goes past full scale, as one thrown off the
// attractor by a nudge does.
func coupledClip(x float64) float64 { return max(-1, min(1, x)) }
