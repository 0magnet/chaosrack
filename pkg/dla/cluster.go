// Package dla grows clusters by diffusion-limited aggregation: one speck after
// another wanders about at random until it meets the cluster, and stays there
// (T. A. Witten and L. M. Sander, Physical Review Letters 47, 1981, page 1400).
package dla

import (
	"math"
	"time"
)

// Settings are what a Cluster grows from.
type Settings struct {
	Seed  int     // of Seeds
	Space bool    // it grows in space, and not in the plane
	Stick float64 // how likely a speck stays where it touches
	Wind  float64 // how much the specks are blown down, or up below 0
	Throw int     // another cluster of the same kind for each
}

// The Seeds.
const (
	SeedPoint = iota
	SeedLine
	SeedRing
	SeedShell // a ring, or a ball in space, that is grown into from its middle
)

// Seeds are the names of what it grows from.
var Seeds = []string{"point", "line", "ring", "from outside in"}

// CountMax is how many specks a cluster has at most.
const CountMax = 10000

// Cluster is specks that stick together, each 1 wide. It is grown a while at a
// time, and as it was at any count is its first specks alone.
type Cluster struct {
	// Want is how many specks it is to have. It can go on from fewer.
	Want int

	of     Settings
	specks []speck
	round  bool // it has got to the edge and grows no more
	far    float64
	chance chance

	walking bool
	at      vector

	seed  float64 // half the line, or the ring's radius
	edge  float64 // how far from the middle it may grow
	cells []grid
	level int     // of cells, that of the last look
	next  []int32 // of the specks in the same cell of the finest grid, 1 up, or 0

	sums []tally
}

// speck is one of them, and what it has stuck to.
type speck struct {
	at   vector
	on   int    // the speck it is on, or -1 for the seed
	from vector // where that is
	arm  int    // the speck on the seed that it goes back to
}

// tally is the first specks' places added up, and their squares.
type tally struct {
	place  vector
	square float64
}

const (
	// touching is how near two specks' middles are when they touch, and sure how much
	// nearer than that a wandering one is taken to be there.
	touching = 1.0
	sure     = 0.04
	// bounced is how far one is put back that does not stay.
	bounced = 1.0
	// windMost is how much of the wind there is a step of 1, at Wind 1.
	windMost = 0.25
	// stickLeast is the least of Stick.
	stickLeast = 0.1
)

// Begin has it be a new cluster of settings s.
func (c *Cluster) Begin(s Settings) {

	s.Stick = min(max(s.Stick, stickLeast), 1)
	s.Wind = min(max(s.Wind, -1), 1)
	shape := shapeOf(s)
	c.of, c.seed, c.edge = s, shape.seed, shape.edge
	c.specks, c.sums, c.next = c.specks[:0], c.sums[:0], c.next[:0]
	c.round, c.walking, c.far = false, false, c.seed
	if s.Seed == SeedPoint {
		c.far = 0
	}
	c.chance = chance(s.Throw*4 + s.Seed) //nolint:gosec // any number will do
	c.gridsMake()
}

// shape is how large a seed is and how far the cluster goes, in specks.
type shape struct{ seed, edge float64 }

func shapeOf(s Settings) shape {
	if s.Space {
		return [...]shape{{0, 50}, {32, 54}, {28, 50}, {30, 30}}[s.Seed]
	}
	return [...]shape{{0, 210}, {190, 270}, {90, 200}, {180, 180}}[s.Seed]
}

// Work grows it for about so long at most, up to Want specks, and reports whether it
// can grow no more.
func (c *Cluster) Work(budget time.Duration) bool {
	for began := time.Now(); ; {
		for range 64 {
			if c.round || len(c.specks) >= min(c.Want, CountMax) {
				return c.round || len(c.specks) >= CountMax
			}
			c.step()
		}
		if time.Since(began) >= budget {
			return false
		}
	}
}

// outward reports whether it grows from the seed out, with the specks coming from
// afar, and not from the middle.
func (c *Cluster) outward() bool { return c.of.Seed != SeedShell }

// step has a speck go as far at once as there is surely nothing in its way: to
// anywhere around that is as likely, which is just as if it had gone in tiny steps
// (M. E. Muller, Annals of Mathematical Statistics 27, 1956, page 569).
func (c *Cluster) step() {
	if !c.walking {
		c.walking = true
		c.at = c.start()
	}
	limit := c.far + 2*touching
	if c.outward() {
		if out := c.at.long(); out > limit+1e-9 && !c.comeBack(limit, out) {
			c.walking = false
			return
		}
	}
	free, on, from := c.free(c.at)
	if free > sure {
		c.leap(free)
		return
	}
	if c.of.Stick < 1 && c.chance.part() >= c.of.Stick {
		away := c.at.moved(from, -1)
		back := from.moved(away, (touching+bounced)/max(away.long(), 1e-9))
		if room, _, _ := c.free(back); room > 0 { // or it stays a while in its corner
			c.at = back
		}
		return
	}
	c.stay(on, from)
}

// leap has the speck go free far, or less where the wind would turn on the way.
func (c *Cluster) leap(free float64) {
	wind := float64(c.of.Wind * windMost)
	if blown := math.Abs(wind); float64(blown*free) > 1 {
		free = 1 / blown
	}
	c.at = c.at.moved(c.chance.wayBlown(c.of.Space, vector{0, -float64(wind * free), 0}), free)
}

// start is where a speck comes in: anywhere on a ring or a ball just round the
// cluster, more of them from where the wind comes the more there is.
func (c *Cluster) start() vector {
	if !c.outward() {
		return vector{}
	}
	limit := c.far + 2*touching
	v := c.chance.way(c.of.Space)
	if blown := math.Abs(float64(c.of.Wind*windMost) * limit); c.chance.part() < blown/(1+blown) {
		// As many over each part of the way across the wind, as rain comes.
		x, z := 2*c.chance.part()-1, 0.0
		for c.of.Space {
			if z = 2*c.chance.part() - 1; float64(x*x)+float64(z*z) <= 1 {
				break
			}
			x = 2*c.chance.part() - 1
		}
		v = vector{x, math.Sqrt(max(1-float64(x*x)-float64(z*z), 0)), z}
		if c.of.Wind < 0 {
			v[1] = -v[1]
		}
	}
	return v.times(limit)
}

// comeBack has a speck that is out far from the middle be where it first is limit far
// again, and reports whether it ever is. Without wind that is known: Poisson's
// kernel says how likely each place is.
func (c *Cluster) comeBack(limit, out float64) bool {
	if c.of.Wind != 0 {
		if out > 2*limit+20 {
			return false
		}
		c.leap(max(out-limit, 0.5))
		return true
	}
	part := limit / out // where the speck is, turned inside out, for a ring of 1
	toward := c.at.times(1 / out)
	if !c.of.Space {
		// A turn of the ring that brings the middle there takes every place on it to one
		// as likely as it should be: (u + p) / (1 + p u) for u anywhere on it.
		u := c.chance.way(false)
		x, y := u[0]+part, u[1]
		p, q := 1+float64(part*u[0]), float64(part*u[1])
		d := float64(p*p) + float64(q*q)
		cos, sin := (float64(x*p)+float64(y*q))/d, (float64(y*p)-float64(x*q))/d
		c.at = vector{
			float64(limit * (float64(toward[0]*cos) - float64(toward[1]*sin))),
			float64(limit * (float64(toward[1]*cos) + float64(toward[0]*sin))),
		}
		return true
	}
	if c.chance.part() >= part {
		return false // it is gone for good, as most are in space
	}
	near, away := 1/(1-part+1e-12), 1/(1+part)
	far := 1 / (away + float64(c.chance.part()*(near-away)))
	cos := min(max((1+float64(part*part)-float64(far*far))/(2*part), -1), 1)
	aside := c.chance.way(true)
	aside = aside.moved(toward, -aside.dot(toward))
	c.at = toward.times(float64(limit*cos)).moved(aside, float64(limit*math.Sqrt(max(1-float64(cos*cos), 0)))/max(aside.long(), 1e-9))
	return true
}

// stay adds the speck to the cluster, touching what it met.
func (c *Cluster) stay(on int, from vector) {
	away := c.at.moved(from, -1)
	at := from.moved(away, touching/max(away.long(), 1e-9))
	n := len(c.specks)
	arm := n
	if on >= 0 {
		arm = c.specks[on].arm
	}
	c.specks = append(c.specks, speck{at, on, from, arm})
	c.walking = false
	sum := tally{at, at.dot(at)}
	if n > 0 {
		was := c.sums[n-1]
		sum = tally{was.place.moved(at, 1), was.square + sum.square}
	}
	c.sums = append(c.sums, sum)
	c.gridsAdd(n, at)
	out := at.long()
	if c.outward() {
		c.far = max(c.far, out)
		c.round = out >= c.edge
	} else {
		c.round = out <= 2*touching
	}
}

// Radius is the root of the mean square of how far the first n specks are from their
// middle, their radius of gyration.
func (c *Cluster) Radius(n int) float64 {
	n = min(n, len(c.sums))
	if n < 1 {
		return 0
	}
	s := c.sums[n-1]
	mean := s.place.times(1 / float64(n))
	return math.Sqrt(max(s.square/float64(n)-mean.dot(mean), 0))
}

// Dimension is that of the first n specks, by how their radius grew over the last
// four fifths of them, or 0 where they are too few to say.
func (c *Cluster) Dimension(n int) float64 {
	const parts, few = 12, 200
	if n = min(n, len(c.sums)); n < few {
		return 0
	}
	var x, y, xx, xy float64
	for i := range parts {
		m := int(float64(n) * math.Pow(5, -float64(i)/(parts-1)))
		u, v := math.Log(c.Radius(m)), math.Log(float64(m))
		x, y, xx, xy = x+u, y+v, xx+u*u, xy+u*v
	}
	return (parts*xy - x*y) / (parts*xx - x*x)
}
