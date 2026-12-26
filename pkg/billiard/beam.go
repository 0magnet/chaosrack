package billiard

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// BouncesMax is the most of a Ball's Bounces.
	BouncesMax = 200
)

// Ball is a table with a ball's path on it, at a panel's knobs.
type Ball struct {
	Listener *harmony.Listener
	Table    Table
	Bend     float64 // the table's shape, 0 to 1
	Start    float64 // where across the table it starts, 0 to 1
	Aim      float64 // the way it goes first, in degrees from the right
	Bounces  int

	beampath.Fitting[ballFrame]

	made  ballMade
	run   Run
	wall  []Place
	cycle beampath.Cycle
	heard float64
}

type ballMade struct {
	table            Table
	bend, start, aim float64
	bounces          int
	made             bool
}

// NewBall is a Ball that has heard nothing.
func NewBall() *Ball {
	return &Ball{Listener: harmony.NewListener(), Table: TableEllipse, Bend: 0.5, Start: 0.3, Aim: 20, Bounces: 90}
}

// Hear takes the next samples of the signal, rate a second.
func (b *Ball) Hear(x []float32, rate int) { b.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (b *Ball) Press(held, struck []int) { b.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (b *Ball) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (b *Ball) Advance(dt float64) {
	b.roll()
	b.heard = heardNext(b.Listener, dt, b.heard)
}

// heardNext moves a Listener's levels on dt seconds, and is the highest of them.
// With no time gone it stays at heard.
func heardNext(l *harmony.Listener, dt, heard float64) float64 {
	if dt <= 0 {
		return heard
	}
	l.Advance(min(dt, 0.25))
	heard = 0
	for _, level := range l.Level {
		heard = max(heard, level)
	}
	return heard
}

// roll works the path out, if a knob has moved.
func (b *Ball) roll() {
	now := ballMade{
		min(max(b.Table, 0), TableCount-1), min(max(b.Bend, 0), 1), min(max(b.Start, 0), 1), b.Aim,
		min(max(b.Bounces, 1), BouncesMax), true,
	}
	if now == b.made {
		return
	}
	b.made = now
	sin, cos := math.Sincos(now.aim * math.Pi / 180)
	b.run = RunOf(now.table, now.bend, now.table.Inside(now.bend, now.start), Place{cos, sin}, now.bounces)
	b.wall = wallOf(now.table, now.bend)
	whole := frameOf(b.wall)
	way := make([]beampath.Point, len(b.run.Places))
	for i, p := range b.run.Places {
		way[i] = beampath.Point{p[0], p[1]}
	}
	b.cycle = cycleOf(way, b.run.Home, func(p beampath.Point) beampath.Point {
		p = whole.place(Place{p[0], p[1]})
		return beampath.Point{p[0] / frameSide, p[1] / frameSide}
	})
}

// Home is after how many bounces the ball is back where it began, going the
// same way, or 0 if it is not in the bounces drawn.
func (b *Ball) Home() int {
	b.roll()
	return b.run.Home
}

// wallPieces is how many pieces a round of a wall is drawn in.
const wallPieces = 240

// wallOf is the wall, the last place the first again.
func wallOf(t Table, bend float64) (out []Place) {
	if t == TableTriangle {
		c := Corners(bend)
		return []Place{c[0], c[1], c[2], c[0]}
	}
	a, high := halves(bend)
	for i := range wallPieces {
		angle := 2 * math.Pi * float64(i) / wallPieces
		sin, cos := math.Sincos(angle)
		switch t {
		case TableEllipse:
			out = append(out, Place{a * cos, high * sin})
		case TableStadium:
			end := straight(bend)
			if i > wallPieces/4 && i <= 3*wallPieces/4 {
				end = -end
			}
			if i == 3*wallPieces/4+1 || i == wallPieces/4+1 { // both ends of a straight wall
				out = append(out, Place{end, sinOf(i - 1)})
			}
			out = append(out, Place{end + cos, sin})
		default:
			r := EggWall(eggDepth(bend), angle)
			out = append(out, Place{r * cos, r * sin})
		}
	}
	return append(out, out[0])
}

func sinOf(i int) float64 { return math.Sin(2 * math.Pi * float64(i) / wallPieces) }

// ballFrame puts a table in the picture: its middle and its scale.
type ballFrame struct {
	mid   Place
	scale float64
}

const frameSide = Extent * 0.93

func frameOf(wall []Place) ballFrame {
	low, high := wall[0], wall[0]
	for _, p := range wall {
		for k := range p {
			low[k], high[k] = min(low[k], p[k]), max(high[k], p[k])
		}
	}
	f := ballFrame{mid: Place{(low[0] + high[0]) / 2, (low[1] + high[1]) / 2}}
	f.scale = 2 * frameSide / max(high[0]-low[0], high[1]-low[1])
	return f
}

func (f ballFrame) place(p Place) beampath.Point {
	return beampath.Point{f.scale * (p[0] - f.mid[0]), f.scale * (p[1] - f.mid[1])}
}

// The colors and the lights.
const (
	wallHue   = 0.55
	wallLight = 1.3
	ballHue   = 0.92
	restLight = 1.05
	underNote = 0.3
	noteLight = 1.9
)

// Beam puts the wall and the path now in path.
func (b *Ball) Beam(path *beampath.Path) {
	b.roll()
	frame := b.Held(b.made.table, func() ballFrame { return frameOf(b.wall) })
	path.Reset()
	for i, p := range b.wall {
		if i == 0 {
			path.Begin(frame.place(p), wallHue, wallLight)
		}
		path.To(frame.place(p), wallHue, wallLight)
	}
	rest := restLight + (underNote-restLight)*b.heard
	places, lit := b.run.Places, b.Listener.Level
	for i := 1; i < len(places); i++ {
		hue := 0.02 + 0.8*float64(i-1)/float64(max(len(places)-2, 1))
		path.Line(frame.place(places[i-1]), frame.place(places[i]), hue, rest+noteLight*lit[(i-1)%harmony.Classes])
	}
	path.Rest(frame.place(places[0]), Extent*0.018, ballHue, 2.2)
}

const (
	// cycleSpeed is how far the ball goes in a second at SPD 0, the triangle's
	// lower side and the circle's width being 2. Straight across the circle and
	// back is then 440 Hz.
	cycleSpeed = 1760
	// cycleStep is how far apart two places of the sound are at most, unless
	// there are cyclePlacesMax of them.
	cycleStep      = 0.03
	cyclePlacesMax = 1 << 14
)

// cycleOf is a path as a sound: where the ball is, at an even pace, each place
// as placed puts it. A path that comes home goes round, and any other goes back
// the way it came, as a ball turned round does.
func cycleOf(path []beampath.Point, home int, placed func(beampath.Point) beampath.Point) beampath.Cycle {
	way := append([]beampath.Point{}, path...)
	if home > 0 {
		way = append(way[:home+1], way[0])
	} else {
		for i := len(path) - 2; i >= 0; i-- {
			way = append(way, path[i])
		}
	}
	whole := 0.0
	for i := 1; i < len(way); i++ {
		whole += apart3(way[i], way[i-1])
	}
	if whole < 1e-6 {
		return beampath.Cycle{}
	}
	count := min(int(math.Ceil(whole/cycleStep)), cyclePlacesMax)
	out := beampath.Cycle{Hz: cycleSpeed / whole, Places: make([]beampath.Point, 0, count)}
	step, left := whole/float64(count), 0.0
	for i := 1; i < len(way) && len(out.Places) < count; i++ {
		a, b := way[i-1], way[i]
		long := apart3(a, b)
		for ; left < long && len(out.Places) < count; left += step {
			out.Places = append(out.Places, placed(along3(a, along3(b, a, -1), left/long)))
		}
		left -= long
	}
	return out
}

// Cycle is the ball's path as a sound, across on X and up on Y.
func (b *Ball) Cycle() beampath.Cycle {
	b.roll()
	return b.cycle
}
