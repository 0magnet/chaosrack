package attractor

import (
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Rutt-Etra with HEIGHT on color: each point stands out as far as its color is up the
// ramp, so that the relief is the colors' and moves with them.

// RuttPastWindow is how many samples of the sound its color now is read from.
const RuttPastWindow = 1 << 13

// ruttPastSlots is how many of the newest slots of the color table are now.
const ruttPastSlots = 4

// RuttPast is what a color source of sound has said, one value for each STEP, for the
// lines to be the moments of: the newest is the lowest.
type RuttPast struct {
	color  AudioColor
	source int
	values [videoin.RuttEtraLinesMax + 2]float32
	newest int
	phase  float32 // how far the next one has come, in steps
	now    float32
}

// RuttMoment is the sound of a frame: its newest samples, and what the rack makes of them.
type RuttMoment struct {
	Source          int // SRC
	Left, Right     []float32
	Rate            int
	Centroid, Level float32
	Locked          bool // RANGE is held
	Seconds         float64
}

// Hear takes a frame's sound.
func (p *RuttPast) Hear(m RuttMoment, knob func(id string) float64) {
	fresh := p.source != m.Source || p.color.hi == 0
	if fresh {
		p.source, p.color, p.phase = m.Source, NewAudioColor(), 0
	}
	if len(m.Left) == 0 {
		m.Left, m.Right = nil, nil
	}
	p.color.Fill(m.Source, m.Left, m.Left, m.Right, m.Rate, m.Centroid, m.Level, m.Locked, float32(m.Seconds*60))
	p.now = 0
	for _, v := range p.color.lut[audioColorLUTSize-ruttPastSlots:] {
		p.now += v / ruttPastSlots
	}
	if fresh {
		for i := range p.values {
			p.values[i] = p.now
		}
		return
	}
	step := max(knob(RuttStep)/1000, 1e-3)
	for p.phase += float32(m.Seconds / step); p.phase >= 1; p.phase-- {
		p.newest = (p.newest + 1) % len(p.values)
		p.values[p.newest] = p.now
	}
}

// at is what it was steps ago.
func (p *RuttPast) at(steps float32) float32 {
	const n = videoin.RuttEtraLinesMax + 2
	back := steps - p.phase
	if back < 0 {
		return p.now + (p.values[p.newest]-p.now)*steps/max(p.phase, 1e-6)
	}
	whole := min(int(back), n-2)
	a, b := p.values[(p.newest-whole+n)%n], p.values[(p.newest-whole-1+2*n)%n]
	return a + (b-a)*min(back-float32(whole), 1)
}

// RuttRise lifts the lines by the color that SRC, at src, and g give them. A line is a
// moment to the sources that follow time, the lowest the newest.
func RuttRise(knob func(id string) float64, src int, g rasterview.Gradient, past *RuttPast) func(videoin.RuttEtraPoint) (height, place float32) {
	listens, lines := RuttListens(knob), float32(RuttEtraOf(knob).Lines)
	contrast := float32(knob(RuttContrast))
	if contrast <= 0 {
		contrast = 1
	}
	return func(p videoin.RuttEtraPoint) (height, place float32) {
		switch {
		case src == GradientSourceOff:
			return 0.5, 0
		case src == 0:
			place = p.U
		case src == 1:
			place = 1 - p.V
		case src == gradientSourceTrail:
			place = 1 - p.V
		case RuttNoted(src, listens):
			place = p.Hue
		case IsAudioSource(src):
			place = past.at((1 - p.V) * lines)
		default: // Z, which is the brightness: its contrast is on already
			return g.Place(p.Bright), p.Bright
		}
		height = (g.Place(place)-0.5)*contrast + 0.5
		return min(max(height, 0), 1), place
	}
}
