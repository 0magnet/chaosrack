package basin

import (
	"hash/fnv"
	"math"
	"testing"
	"time"
)

const densityCells = densitySide * densitySide

// densityCounted is d after so many turns of its walks.
func densityCounted(v View, turns int) *density {
	d := newDensity(v)
	for i := range turns {
		d.turn(&d.walks[i%densityWalks], true)
	}
	return d
}

// densityCoarse is a map of the sums in blocks, as parts of them all.
func densityCoarse(sums []uint32, across int) []float64 {
	out, all := make([]float64, across*across), 0.0
	for i, v := range sums {
		out[i/densitySide*across/densitySide*across+i%densitySide*across/densitySide] += float64(v)
		all += float64(v)
	}
	for i := range out {
		out[i] /= all
	}
	return out
}

// The walks add up what c picked evenly from all over do, each counting for one,
// on the whole map and near.
func TestDensityIsThatOfEvenPicks(t *testing.T) {
	for _, c := range []struct {
		name  string
		view  View
		turns int
		picks int
		apart float64
	}{
		{"buddhabrot", View{A: 3}, 4000, 3e6, 0.01},
		{"antibuddhabrot", View{A: 2}, 2000, 1e6, 0.01},
		{"shipbrot", View{A: 3}, 4000, 3e6, 0.01},
		{"buddhabrot", View{A: 3, MidY: 0.55, Zoom: densityNear}, 8000, 2e7, 0.04},
	} {
		c.view.System = systemAt(c.name)
		walked := newDensity(c.view)
		walked.whole = c.turns
		walked.work(time.Now(), time.Hour)
		even := newDensity(c.view)
		chance, way := densityWalk{chance: 7}, densityWay{}
		for range c.picks {
			way.re, way.im = 2*chance.within(), 2*chance.within()
			even.follow(&way)
			even.count(&way, 1, true)
		}
		a, b := densityCoarse(walked.sums, 20), densityCoarse(even.sums, 20)
		apart := 0.0
		for i := range a {
			apart += math.Abs(a[i]-b[i]) / 2
		}
		t.Logf("%s at zoom %v: %.4f of it is elsewhere", c.name, c.view.Zoom, apart)
		if apart > c.apart {
			t.Errorf("%s at zoom %v: %.4f of it is elsewhere", c.name, c.view.Zoom, apart)
		}
	}
}

// A way that is known: c = i goes to -1 + i, -i, and round between them for ever,
// and is seen upright, on both sides of the middle.
func TestDensityFollowsAWay(t *testing.T) {
	d := newDensity(View{System: systemAt("antibuddhabrot")})
	way := densityWay{im: 1}
	d.follow(&way)
	if n := len(way.cells) + (way.rounds-1)*way.round; way.round != 4 || n != 2*d.limit {
		t.Fatalf("%d places and %d of a round, not %d", n, way.round, 2*d.limit)
	}
	for i, want := range [][2]float64{{1, 0}, {-1, 0}, {1, 1}, {-1, 1}, {-1, 0}, {1, 0}, {1, 1}, {-1, 1}} {
		if way.cells[i] != d.cell(want[0], want[1]) {
			t.Errorf("place %d is in cell %d", i, way.cells[i])
		}
	}
	d.kind = DensityLeaves
	d.follow(&way)
	if len(way.cells) != 0 {
		t.Error("what stays is counted as leaving")
	}
	way = densityWay{re: 0.5} // 0.5, 0.75, and then below the map
	d.follow(&way)
	if len(way.cells) != 4 {
		t.Errorf("%d places on the map, not 2 on each side", len(way.cells))
	}
}

// The even spread has eight around the set for one elsewhere, and says so.
func TestDensityPicksWeighAlike(t *testing.T) {
	d := newDensity(View{System: DensityFirst})
	var in, out float64
	for i := range 400000 {
		w := &d.walks[i%densityWalks]
		much := float64(d.pick(w))
		if w.new.re >= -2 && w.new.re < 0.75 && w.new.im < 1.24675 {
			in += much
		} else {
			out += much
		}
	}
	if got, want := in/(in+out), 24.0/7/8; math.Abs(got-want) > 2e-3 {
		t.Errorf("%.4f of it is around the set, not %.4f", got, want)
	}
}

// The same sums on every machine, and with any number of cores.
func TestDensitySumsAgreeAcrossBuilds(t *testing.T) {
	for _, c := range []struct {
		name string
		view View
		want uint64
	}{
		{"buddhabrot", View{A: 5}, 2900181373866440133},
		{"nebulabrot", View{A: 6, MidX: 0.1, Zoom: 3.35}, 304269029233349958},
		{"antibuddhabrot", View{A: 5}, 14534757306141779337},
		{"shipbrot", View{A: 5}, 17882802682447482066},
	} {
		c.view.System = systemAt(c.name)
		d := densityCounted(c.view, 12*densityWalks)
		sum := fnv.New64a()
		for _, v := range d.sums {
			_, _ = sum.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)}) //nolint:gosec // its bytes
		}
		if got := sum.Sum64(); got != c.want {
			t.Errorf("%s: %d", c.name, got)
		}
		many := newDensity(c.view)
		for many.turns < 12*densityWalks {
			many.work(time.Now(), time.Nanosecond)
		}
		for i, v := range many.sums {
			if v != d.sums[i] {
				t.Fatalf("%s: with more cores cell %d is another", c.name, i)
			}
		}
	}
}

// The sum goes on while its picture is turned, colored or picked on, and rests
// when it is whole.
func TestDensityGoesOnAndRests(t *testing.T) {
	e := NewExplorer()
	e.View = View{System: DensityFirst, A: 3}
	e.Advance(1.0 / 60)
	c := e.Chart()
	if !c.Begun() || c.Finished() {
		t.Fatal("the first frame has no whole picture, or the last one already")
	}
	for range 3 {
		e.Shade, e.Solid, e.X = e.Shade-0.1, !e.Solid, e.X-0.1
		e.Surface()
		turns := c.sum.turns
		e.Advance(1.0 / 60)
		if e.Chart() != c || c.sum.turns < turns {
			t.Fatal("it began anew")
		}
	}
	e.Finish()
	change := c.Change
	e.Advance(1.0 / 60)
	if !c.Finished() || c.Change != change || c.sum.turns != densityTurns {
		t.Error("it does not rest")
	}
	bright := 0
	for _, v := range c.Ticks {
		if v == 1 {
			bright++
		}
	}
	if bright == 0 || bright > densityCells/100 {
		t.Errorf("%d cells are as bright as can be", bright)
	}
}

// BenchmarkDensityTurn is a turn of one walk, which the page takes in a frame many
// times.
func BenchmarkDensityTurn(b *testing.B) {
	for i := DensityFirst; i < len(Systems); i++ {
		b.Run(Systems[i].Name, func(b *testing.B) {
			d := newDensity(View{System: i, A: 5})
			for n := 0; b.Loop(); n++ {
				d.turn(&d.walks[n%densityWalks], true)
			}
			b.ReportMetric(float64(d.hits.Load())/float64(b.N), "places/op")
		})
	}
}
