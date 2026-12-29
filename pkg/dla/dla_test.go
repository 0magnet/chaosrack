package dla

import (
	"hash/fnv"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

const whole = time.Duration(math.MaxInt64)

func clusterOf(s Settings, want int) *Cluster {
	c := &Cluster{Want: want}
	c.Begin(s)
	c.Work(whole)
	return c
}

// Clusters from a point have the dimension that is known, 1.71 in the plane and 2.5
// in space (N. E. Bowler and R. C. Ball, https://arxiv.org/abs/cond-mat/0404650).
func TestDimension(t *testing.T) {
	for _, c := range []struct {
		space      bool
		want, near float64
	}{{false, 1.71, 0.05}, {true, 2.5, 0.08}} {
		sum, n := 0.0, 5
		for i := range n {
			sum += clusterOf(Settings{Space: c.space, Stick: 1, Throw: i}, CountMax).Dimension(CountMax)
		}
		if d := sum / float64(n); math.Abs(d-c.want) > c.near {
			t.Errorf("space %v: the dimension is %.3f, not %.2f", c.space, d, c.want)
		}
	}
}

// every is each seed in the plane and in space, with and without wind.
func every(do func(Settings)) {
	for seed := range Seeds {
		for _, space := range []bool{false, true} {
			for _, k := range [][2]float64{{1, 0}, {0.3, 0}, {1, 1}, {1, -0.2}} {
				do(Settings{Seed: seed, Space: space, Stick: k[0], Wind: k[1], Throw: 3})
			}
		}
	}
}

// Every speck touches the one before it that it is on, or the seed, and none is in
// another.
func TestClustersHangTogether(t *testing.T) {
	every(func(s Settings) {
		c := clusterOf(s, 1200)
		if len(c.specks) < 500 {
			t.Errorf("%+v has %d specks", s, len(c.specks))
		}
		for i, p := range c.specks {
			if p.on >= i {
				t.Fatalf("%+v: speck %d is on %d, which came later", s, i, p.on)
			}
			from := c.seedNear(p.from)
			if p.on >= 0 {
				from = c.specks[p.on].at
			}
			if from.moved(p.from, -1).long() > 1e-9 {
				t.Fatalf("%+v: speck %d is not on what it says", s, i)
			}
			if d := p.at.moved(p.from, -1).long(); math.Abs(d-touching) > 1e-9 {
				t.Fatalf("%+v: speck %d is %g from the one it is on", s, i, d)
			}
			if !s.Space && p.at[2] != 0 {
				t.Fatalf("%+v: speck %d has left the plane", s, i)
			}
			for j := range i {
				if d := p.at.moved(c.specks[j].at, -1).long(); d < touching-0.1 {
					t.Fatalf("%+v: specks %d and %d are %.3f apart", s, i, j, d)
				}
			}
		}
	})
}

// A cluster is the same each time, also grown in pieces or first to fewer specks,
// and the same on every machine: this runs as wasm too.
func TestSameClusterEverywhere(t *testing.T) {
	sum := fnv.New64a()
	every(func(s Settings) {
		c := clusterOf(s, 1200)
		again := &Cluster{Want: 100}
		again.Begin(s)
		for range 2000 {
			again.Work(0)
		}
		again.Want = 1200
		for len(again.specks) < len(c.specks) {
			again.Work(0)
		}
		if !slices.Equal(c.specks, again.specks) {
			t.Errorf("%+v is another in pieces", s)
		}
		for _, p := range c.specks {
			for _, v := range p.at {
				bits := math.Float64bits(v + 0) // for there to be one 0
				for k := range 8 {
					sum.Write([]byte{byte(bits >> (8 * k))}) //nolint:errcheck,gosec // it has none
				}
			}
		}
	})
	const want = uint64(0x9133ec04571af61)
	if got := sum.Sum64(); got != want {
		t.Errorf("the clusters are others than they were: %#x", got)
	}
}

// A speck from afar first comes as near as the limit where Poisson's kernel says: on
// average as far toward where it was as the limit is of its distance, and in space it
// comes at all so often.
func TestComeBack(t *testing.T) {
	for _, space := range []bool{false, true} {
		for _, part := range []float64{0.2, 0.5, 0.9} {
			c := &Cluster{of: Settings{Space: space}, chance: 7}
			const tries, limit = 60000, 10.0
			back, along := 0, 0.0
			for range tries {
				c.at = vector{0, limit / part}
				if !c.comeBack(limit, limit/part) {
					continue
				}
				if d := c.at.long(); math.Abs(d-limit) > 1e-6 {
					t.Fatalf("it came back %g from the middle", d)
				}
				back++
				along += c.at[1] / limit
			}
			often := 1.0
			if space {
				often = part
			}
			if got := float64(back) / tries; math.Abs(got-often) > 0.015 {
				t.Errorf("space %v: from %g away %.3f come back, not %.3f", space, 1/part, got, often)
			}
			if got := along / float64(back); math.Abs(got-part) > 0.015 {
				t.Errorf("space %v: they come back %.3f toward where they were, not %.3f", space, got, part)
			}
		}
	}
}

// power is e to the x where it is asked for.
func TestPower(t *testing.T) {
	for x := -2.0; x <= 0; x += 0.01 {
		if got := power(x); math.Abs(got-math.Exp(x)) > 1e-7 {
			t.Fatalf("e to the %.2f is %g, not %g", x, got, math.Exp(x))
		}
	}
}

// Fewer specks are the first of the same cluster, and a loud signal brings the rest
// and leaves as it came.
func TestGrowAndFeed(t *testing.T) {
	g := NewGrowth()
	g.Settle()
	var path beampath.Path
	at := func(grow int, feed, heard float64) (int, []float32) {
		g.Grow, g.Feed, g.heard = grow, feed, heard
		path.Reset()
		g.Beam(&path)
		return g.Count(), slices.Clone(path.Vertices)
	}
	n, first := at(500, 0, 0)
	if n != 500 {
		t.Fatalf("there are %d specks, not 500", n)
	}
	sound := g.Cycle()
	at(3000, 0, 0)
	if _, again := at(500, 0, 0); !slices.Equal(first, again) {
		t.Error("500 specks are others after 3000")
	}
	if n, _ := at(500, 0.1, 1); n != 500+950 {
		t.Errorf("a tenth fed there are %d", n)
	}
	g.Listener.Level[0] = 1
	if n, _ := at(500, 0, 1); n != 500 {
		t.Errorf("with FEED at 0 there are %d", n)
	}
	if !slices.Equal(g.Cycle().Places, sound.Places) {
		t.Error("what is fed is in the sound")
	}
}

// Every setting is inside the picture, and so is its sound.
func TestInsideThePicture(t *testing.T) {
	every(func(s Settings) {
		g := NewGrowth()
		g.Settle()
		s.Stick, s.Wind = 7*s.Stick-6, 12*s.Wind
		g.Of, g.Color = s, s.Seed%3
		var path beampath.Path
		g.Beam(&path)
		for i, v := range path.Vertices {
			if !(math.Abs(float64(v)) <= Extent) {
				t.Fatalf("%+v has %v at %d", s, v, i)
			}
		}
		if len(g.Cycle().Places) != soundPlaces {
			t.Errorf("%+v makes no sound", s)
		}
	})
}
