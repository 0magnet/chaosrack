package dla

import (
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// tree is a cluster as a beam draws it: each speck a line to the one it is on, the
// longest way through every fork in one go.
type tree struct {
	Cluster
	vertices, lights []float32
	places           []int32 // the speck of each, or -1 on the seed

	shown, color int // how many specks there are in it, and of which color
	under        []int32
	thick, child []int32
	beside       []int32
	forks        []int32

	cycle beampath.Cycle
	heard int // how many specks are in it
}

func (t *tree) Begin(of Settings) {
	t.Cluster.Begin(of)
	t.shown, t.heard = -1, 0
}

func (t *tree) Work(budget time.Duration) bool { return t.Cluster.Work(budget) }

// scale is how large a speck is in the picture.
func (t *tree) scale() float64 { return reach / t.edge }

// fork finds how the first n specks hang together: how many are on each in all, and
// the one that has the most of them.
func (t *tree) fork(n int) {
	t.under = cleared(t.under, n)
	t.thick, t.child, t.beside = cleared(t.thick, n), cleared(t.child, n), cleared(t.beside, n)
	// Every speck is on one that was there before it, so that this is whole in one go.
	for i := n - 1; i >= 0; i-- {
		t.under[i]++
		on := t.specks[i].on
		if on < 0 {
			continue
		}
		t.under[on] += t.under[i]
		t.beside[i], t.child[on] = t.child[on], int32(i+1) //nolint:gosec // CountMax at most
		if most := t.thick[on]; most == 0 || t.under[i] >= t.under[most-1] {
			t.thick[on] = int32(i + 1) //nolint:gosec // CountMax at most
		}
	}
}

// paint makes the path of the first n specks, if that is not the one there is.
func (t *tree) paint(n, color int) {
	if t.shown == n && t.color == color {
		return
	}
	t.shown, t.color = n, color
	t.vertices, t.lights, t.places = t.vertices[:0], t.lights[:0], t.places[:0]
	t.fork(n)
	t.seedDraw()
	scale := t.scale()
	add := func(at vector, hue, light float64, i int) {
		t.vertices = append(t.vertices, float32(at[0]*scale), float32(at[1]*scale), float32(at[2]*scale), float32(hue))
		t.lights = append(t.lights, float32(light))
		t.places = append(t.places, int32(i)) //nolint:gosec // CountMax at most
	}
	most := math.Log(float64(max(n, 2)))
	rest := restLight / (1 + float64(n)/crowd)
	if t.of.Space {
		rest *= spaceLight
	}
	for root := range n {
		if t.specks[root].on >= 0 {
			continue
		}
		t.forks = append(t.forks[:0], int32(root)) //nolint:gosec // CountMax at most
		for len(t.forks) > 0 {
			i := int(t.forks[len(t.forks)-1])
			t.forks = t.forks[:len(t.forks)-1]
			for first := true; ; first = false {
				s := &t.specks[i]
				share := math.Log(float64(t.under[i])) / most
				hue := 0.0
				switch color {
				case ColorTime:
					hue = math.Pow(float64(i)/CountMax, timeBend)
				case ColorArm:
					_, hue = math.Modf(float64(s.arm+1) * goldenPart)
				case ColorFlow:
					hue = share
				}
				hue = hueFrom + hueWide*hue
				if first {
					// Dark before the way there too, or it would be seen fading.
					if n := len(t.vertices); n > 0 {
						t.vertices = append(t.vertices, t.vertices[n-4:n]...)
						t.lights, t.places = append(t.lights, 0), append(t.places, -1)
					}
					add(s.from, hue, 0, i)
				}
				add(s.at, hue, rest*(twigLight+(1-twigLight)*share), i)
				thick := t.thick[i]
				for c := t.child[i]; c > 0; c = t.beside[c-1] {
					if c != thick {
						t.forks = append(t.forks, c-1)
					}
				}
				if thick == 0 {
					break
				}
				i = int(thick - 1)
			}
		}
	}
}

// seedDraw puts the seed in the path.
func (t *tree) seedDraw() {
	line := func(n int, at func(part float64) vector) {
		for i := range n + 1 {
			p, light := at(float64(i)/float64(n)).times(t.scale()), float32(seedLight)
			if i == 0 {
				light = 0
			}
			t.vertices = append(t.vertices, float32(p[0]), float32(p[1]), float32(p[2]), hueFrom)
			t.lights, t.places = append(t.lights, light), append(t.places, -1)
		}
	}
	round := func(a, b int) {
		line(128, func(part float64) (v vector) {
			sin, cos := math.Sincos(2 * math.Pi * part)
			v[a], v[b] = t.seed*cos, t.seed*sin
			return v
		})
	}
	switch t.of.Seed {
	case SeedLine:
		line(1, func(part float64) vector { return vector{t.seed * (2*part - 1)} })
	case SeedRing, SeedShell:
		round(0, 1)
		if t.of.Seed == SeedShell && t.of.Space {
			round(0, 2)
			round(1, 2)
		}
	}
}

const (
	// soundPlaces is how many places a round of the sound has, and soundHz how often
	// a second it goes round at SPD 0.
	soundPlaces = 2048
	soundHz     = 55
	// soundSpecks is how many specks are heard at most, for there to be a place for
	// each on the way out and on the way back.
	soundSpecks = 1000
)

// listen is the sound of the first want specks, if they are there.
func (t *tree) listen(want int) (beampath.Cycle, bool) {
	want = min(want, soundSpecks)
	if len(t.specks) < want && !t.round {
		return beampath.Cycle{}, false
	}
	if t.heard != want {
		t.heard = want
		t.cycle = t.sound(min(want, len(t.specks)))
	}
	return t.cycle, true
}

// sound is the way out along every branch and back, from the seed to the seed.
func (t *tree) sound(n int) beampath.Cycle {
	if n == 0 {
		return beampath.Cycle{}
	}
	t.shown = -1 // for it takes the forks
	t.fork(n)
	way := make([]vector, 0, 2*n+2)
	for root := range n {
		if t.specks[root].on >= 0 {
			continue
		}
		way = append(way, t.specks[root].from)
		for i := root; i >= 0; {
			if t.under[i] > 0 {
				way, t.under[i] = append(way, t.specks[i].at), 0
			}
			if c := t.child[i]; c > 0 {
				t.child[i] = t.beside[c-1]
				i = int(c - 1)
				continue
			}
			way = append(way, t.specks[i].from)
			i = t.specks[i].on
		}
	}
	out := beampath.Cycle{Hz: soundHz, Places: make([]beampath.Point, soundPlaces)}
	scale := t.scale()
	for k := range out.Places {
		at := float64(k) * float64(len(way)) / soundPlaces
		i := int(at)
		a, b := way[i], way[(i+1)%len(way)]
		for j := range a {
			out.Places[k][j] = (a[j] + (at-float64(i))*(b[j]-a[j])) * scale
		}
	}
	return out.Fitted()
}
