package attractor

import (
	"math"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// varietyModels are flows and maps with a full figure of their own.
var varietyModels = []string{
	"lorenz", "rossler", "aizawa", "thomas", "halvorsen", "chua", "dadras", "burkeshaw",
	"clifford", "dejong", "hopalong",
}

// varietyRun is a run of model with the constants of set, longer than the one a
// pick is judged by and apart from it.
func varietyRun(model string, set map[string]float64) (run [][3]float64) {
	for _, p := range dynamics.Constants(model) {
		if v, ok := set[p.ID]; ok {
			at, was := p.Value, *p.Value
			*at = float32(v)
			defer func() { *at = was }()
		}
	}
	m, mapped := dynamics.MapFor(model)
	if !mapped {
		return dynamics.Trajectory(model, dynamics.TrajectoryOptions{Transient: 60, Duration: 120, MaxPoints: 3000, Free: true})
	}
	p := m.Start(1, 7) // a map that settles takes thousands of iterates to a few points
	for i := range 23000 {
		p[0], p[1], p[2] = m.Step(p[0], p[1], p[2])
		if i >= 20000 && dynamics.Bounded(p[0], p[1], p[2]) {
			run = append(run, p)
		}
	}
	return run
}

// varietyFramed is run in a box of its own, half its diagonal being 1.
func varietyFramed(run [][3]float64) (out [][3]float64) {
	if len(run) == 0 {
		return nil
	}
	low, high := run[0], run[0]
	for _, p := range run {
		for a := range 3 {
			low[a], high[a] = min(low[a], p[a]), max(high[a], p[a])
		}
	}
	reach := varietyApart(low, high) / 2
	for _, p := range run {
		for a := range 3 {
			p[a] = (p[a] - (low[a]+high[a])/2) / reach
		}
		out = append(out, p)
	}
	return out
}

func varietyApart(a, b [3]float64) float64 {
	return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
}

// varietyPlain reports whether run, framed, is one closed loop gone round again and
// again, or for a map a few dots or a thin line.
func varietyPlain(run [][3]float64, mapped bool) bool {
	if mapped {
		places := map[[3]int]bool{}
		for _, p := range run {
			places[[3]int{int(p[0] * 16), int(p[1] * 16), int(p[2] * 16)}] = true
		}
		return len(places) < 110
	}
	for lap := 8; lap < len(run)/2; lap++ {
		way := 0.0
		for i := range lap {
			way += varietyApart(run[i], run[i+1])
		}
		if way > 10 {
			return false
		}
		closed := true
		for i := 0; i+lap < len(run) && closed; i += 7 {
			closed = varietyApart(run[i], run[i+lap]) < 0.02+varietyApart(run[i], run[i+1])
		}
		if closed && way > 2 {
			return true
		}
	}
	return false
}

// varietyAlike is how far the points of two framed runs are from the other run in
// the mean.
func varietyAlike(a, b [][3]float64) float64 {
	sum, n := 0.0, 0
	for _, pair := range [2][2][][3]float64{{a, b}, {b, a}} {
		for i := 0; i < len(pair[0]); i += 11 {
			nearest := math.Inf(1)
			for j := 0; j < len(pair[1]); j += 2 {
				x, y, z := pair[0][i][0]-pair[1][j][0], pair[0][i][1]-pair[1][j][1], pair[0][i][2]-pair[1][j][2]
				nearest = min(nearest, x*x+y*y+z*z)
			}
			sum, n = sum+math.Sqrt(nearest), n+1
		}
	}
	return sum / float64(max(n, 1))
}

const varietyDuplicate = 0.035

// varietySheet counts the cells of a sheet of model that are plain loops, and those
// that are nearly the same as an earlier one.
func varietySheet(t *testing.T, model string, seed uint64, amount float64) (plain, twins, short int, took time.Duration) {
	t.Helper()
	b := newMutateBench(model, seed)
	start := time.Now()
	b.mutate.SheetSet(b, true, amount)
	took = time.Since(start)
	var runs [][][3]float64
	for i := range 16 {
		set := b.now()
		own := b.CellSetting(i)
		for id, v := range own {
			if _, ok := set[id]; ok {
				set[id] = varietyNumber(v)
			}
		}
		if i > 0 && len(own) == 0 {
			short++
		}
		run := varietyFramed(varietyRun(model, set))
		if varietyPlain(run, dynamics.IsMap(model)) {
			plain++
		}
		for _, other := range runs {
			if varietyAlike(run, other) < varietyDuplicate {
				twins++
				break
			}
		}
		runs = append(runs, run)
	}
	return plain, twins, short, took
}

func varietyNumber(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64) //nolint:errcheck // a number the rack wrote
	return v
}

// A sheet is for choosing between figures. Before picks were compared, and loops
// told from the rest, these sheets had 34 loops and 86 twins of their 176 cells at
// AMOUNT 10, and 49 and 81 at 30.
func TestMutateSheetHasFiguresToChooseFrom(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("the same code as on the host, and slow here")
	}
	for _, c := range []struct {
		amount               float64
		plainMost, twinsMost int
	}{{0.1, 18, 82}, {0.3, 20, 62}} {
		plains, twins := 0, 0
		for _, model := range varietyModels {
			plain, twin, short, took := varietySheet(t, model, 1, c.amount)
			t.Logf("%-10s at %.1f: %2d plain loops, %2d twins, in %v", model, c.amount, plain, twin, took.Round(time.Millisecond))
			if short > 0 {
				t.Errorf("%s at %.1f: %d cells are the parent once more", model, c.amount, short)
			}
			plains, twins = plains+plain, twins+twin
		}
		t.Logf("at %.1f together %d plain loops and %d twins", c.amount, plains, twins)
		if plains > c.plainMost || twins > c.twinsMost {
			t.Errorf("at %.1f there are %d plain loops and %d twins, wanted at most %d and %d", c.amount, plains, twins, c.plainMost, c.twinsMost)
		}
	}
}

// A parent that is a plain loop, a map whose own figure is a thin line, and settings
// at which nothing moves have full sheets as well.
func TestMutateSheetOfAPlainParent(t *testing.T) {
	for _, c := range []struct {
		model string
		set   map[string]string
	}{
		{"rossler", map[string]string{"rossler-a": "0.2", "rossler-b": "0.2", "rossler-c": "2.5"}},
		{"henon", nil}, {"standardmap", nil},
		{"lorenz", map[string]string{"lorenz-r": "20"}},
	} {
		b := newMutateBench(c.model, 1)
		for id, v := range c.set {
			if b.Shown(id) == "" {
				t.Fatalf("%s has no knob %s", c.model, id)
			}
			b.values[id] = v
		}
		b.mutate.SheetSet(b, true, 0.1)
		for i := 1; i < 16; i++ {
			if !b.cells.Figure(c.model, i) {
				t.Errorf("%s at %v: cell %s is the parent once more", c.model, c.set, GridCellName(i))
			}
		}
	}
}
