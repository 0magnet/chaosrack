package effectchain

import "math"

const (
	grainsMost        = 24  // how many are heard at once
	grainsBackSeconds = 1.5 // how far back SPRY reaches at 1
	grainsLongest     = 0.3 // seconds: SIZE at its top
	grainsSeed        = 20261225
)

// grains are short pieces of what has just been heard, from places by chance,
// each swelling and fading, many over each other.
type grains struct {
	l, r   *line
	grains [grainsMost]grain
	luck   chance
	due    float64 // samples until the next
}

type grain struct {
	at, size  int // where in it, and how long it is, 0 for one that is over
	late, run float64
	toL, toR  float64
}

func newGrains(rate float64) *grains {
	// A grain an octave up starts its whole length further back.
	size := int((grainsBackSeconds+2*grainsLongest)*rate) + 8
	return &grains{l: newLine(size), r: newLine(size)}
}

func (g *grains) start(_ *block) {
	g.l.clear()
	g.r.clear()
	for i := range g.grains {
		g.grains[i].size = 0
	}
	g.luck.seed = grainsSeed
	g.due = 0
}

func (g *grains) run(b *block) {
	density := max(b.now[GrainsDensity], 0.5)
	// As many as are heard at once add up as sounds unlike each other do.
	gain := 1.4 / math.Sqrt(max(1, density*b.now[GrainsSize]/1000))
	for i := range b.n {
		g.l.put(b.l[i])
		g.r.put(b.r[i])
		g.due--
		if g.due <= 0 {
			g.due += b.rate / density * (0.5 + g.luck.next())
			g.begin(b)
		}
		l := 0.0
		r := 0.0
		for k := range g.grains {
			p := &g.grains[k]
			if p.at >= p.size {
				continue
			}
			w := float64(p.at) / float64(p.size)
			w = 4 * w * (1 - w)
			w *= w
			l += w * p.toL * g.l.read(p.late)
			r += w * p.toR * g.r.read(p.late)
			p.late += 1 - p.run
			p.at++
		}
		mix := b.at(GrainsMix, i)
		b.l[i] += mix * (gain*l - b.l[i])
		b.r[i] += mix * (gain*r - b.r[i])
	}
}

// begin has a grain that is over begin again somewhere else.
func (g *grains) begin(b *block) {
	for k := range g.grains {
		p := &g.grains[k]
		if p.at < p.size {
			continue
		}
		p.at = 0
		p.size = int(b.now[GrainsSize] / 1000 * b.rate)
		p.run = semitones(b.now[GrainsTune])
		p.late = 3 + max(0, p.run-1)*float64(p.size) + g.luck.next()*b.now[GrainsSpray]*grainsBackSeconds*b.rate
		side := math.Pi / 2 * (0.5 + b.now[GrainsWidth]*(g.luck.next()-0.5))
		p.toL = math.Sqrt2 * math.Cos(side)
		p.toR = math.Sqrt2 * math.Sin(side)
		return
	}
}
