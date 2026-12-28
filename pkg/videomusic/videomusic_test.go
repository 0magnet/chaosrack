package videomusic

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

const testRate = 48000

// tone plays a sine to u: hertz and height for left and for right.
func tone(u *Unit, seconds, leftHz, left, rightHz, right float64) {
	n := int(seconds * testRate)
	l, r := make([]float32, n), make([]float32, n)
	for i := range n {
		t := float64(i) / testRate
		l[i] = float32(left * math.Sin(2*math.Pi*leftHz*t))
		r[i] = float32(right * math.Sin(2*math.Pi*rightHz*t))
	}
	u.Hear(l, r, testRate)
}

// Table I of the patent: the first count of each of its rows and the row's
// select line, which holds until the next.
func TestColorTapsAreTableOne(t *testing.T) {
	rows := []struct{ count, tap int }{
		{0b000000, 16}, {0b000010, 15}, {0b000100, 14}, {0b000110, 13},
		{0b001000, 12}, {0b001010, 11}, {0b001100, 10}, {0b001110, 9},
		{0b010000, 8}, {0b010100, 7}, {0b011000, 6}, {0b011100, 5},
		{0b100000, 4}, {0b101000, 3}, {0b110000, 2}, {0b111000, 1},
	}
	want := 0
	for count := range 64 {
		for _, r := range rows {
			if r.count == count {
				want = r.tap
			}
		}
		if got := ColorTap(count); got != want {
			t.Errorf("a count of %06b has tap %d, want %d", count, got, want)
		}
	}
	if ColorTap(64) != 16 {
		t.Error("the count does not roll over at 64")
	}
}

// Table I's approximate frequency ranges, and that it rolls over at 3840 Hz.
func TestFrequencyRanges(t *testing.T) {
	ranges := []struct {
		from, to float64
		tap      int
	}{
		{0, 120, 16}, {120, 240, 15}, {240, 360, 14}, {360, 480, 13}, {480, 600, 12}, {600, 720, 11},
		{720, 840, 10}, {840, 960, 9}, {960, 1200, 8}, {1200, 1440, 7}, {1440, 1680, 6}, {1680, 1920, 5},
		{1920, 2400, 4}, {2400, 2880, 3}, {2880, 3360, 2}, {3360, 3840, 1}, {3840, 3960, 16},
	}
	for _, r := range ranges {
		u := New()
		mid := (r.from + r.to) / 2
		tone(u, 0.3, mid, 0.8, mid, 0.8)
		for c, count := range u.Counts() {
			if got := ColorTap(count); got != r.tap {
				t.Errorf("%v Hz on channel %d: count %d, tap %d, want %d", mid, c, count, got, r.tap)
			}
		}
	}
}

// FIG. 6: each ramp counts from 1111 down to 0000 and up again, and the buttons
// put 1, 2, 3 and 5 whole pictures across and 1, 2 and 4 down. Of 8 down two are
// cut in half by the top and the bottom of the screen, as in the recording.
func TestArrays(t *testing.T) {
	for i, want := range ArraysAcross {
		lows := 0
		for clock := clockFrom + 1; clock < clockFrom+ClocksShown; clock++ {
			a, b := rampAcross(clock-1, i), rampAcross(clock, i)
			if a < b-1 || a > b+1 {
				t.Errorf("across %d jumps from %d to %d", want, a, b)
			}
			if a == 0 && b == 0 && rampTurn(clock-1, i) == clock {
				lows++
			}
		}
		if lows != want {
			t.Errorf("%d pictures across, want %d", lows, want)
		}
	}
	for i, want := range []int{1, 2, 4, 6} {
		lows, was := 0, 1
		for line := lineFrom; line < lineFrom+LinesShown; line++ {
			at := rampDown(line, i)
			if at == 0 && was != 0 {
				lows++
			}
			was = at
		}
		if lows != want {
			t.Errorf("%d pictures down, want %d", lows, want)
		}
	}
}

// still is a unit whose energies stand at left and right, with a field of them.
func still(shape Shape, left, right float64) *Unit {
	u := New()
	u.Shape = shape
	for line := range FieldLines {
		u.energies[0][line], u.energies[1][line] = left, right
	}
	u.channels[1].count = 63
	u.shown.scan(u)
	return u
}

// lit is the field as a picture, 0 dark, 1 left's color and 2 right's.
func (f *Field) lit() (out [FieldLines][LineClocks]int) {
	for _, r := range f.Runs {
		for clock := r.From; clock < r.To; clock++ {
			out[r.Line][clock] = r.Channel + 1
		}
	}
	return out
}

// FIG. 2 and 7: solid is either channel, the smaller one over the larger, hole
// is one without the other, and both are diamonds, whichever is the larger.
func TestSolidAndHole(t *testing.T) {
	for _, e := range [][2]float64{{9.5, 4.5}, {4.5, 9.5}} {
		solid, hole := still(ShapeSolid, e[0], e[1]).shown.lit(), still(ShapeHole, e[0], e[1]).shown.lit()
		outer, inner := 1, 2
		if e[1] > e[0] {
			outer, inner = 2, 1
		}
		for line := lineFrom; line < lineFrom+LinesShown; line++ {
			for clock := clockFrom; clock < clockFrom+ClocksShown; clock++ {
				steps := float64(rampDown(line, 0) + rampAcross(clock, 0))
				want, wantHole := 0, 0
				switch {
				case steps < min(e[0], e[1]):
					want = inner
				case steps < max(e[0], e[1]):
					want, wantHole = outer, outer
				}
				if solid[line][clock] != want || hole[line][clock] != wantHole {
					t.Fatalf("%v, line %d clock %d: solid %d and hole %d, want %d and %d", e, line, clock, solid[line][clock], hole[line][clock], want, wantHole)
				}
			}
		}
	}
}

// FIG. 7: an outline is on for seven clocks after each edge of the exclusive or,
// however large the picture is.
func TestRing(t *testing.T) {
	for _, e := range [][2]float64{{9.5, 4.5}, {8.5, 2.5}} {
		f := still(ShapeRing, e[0], e[1]).shown
		line := LineMiddle
		var from []int
		for _, r := range f.Runs {
			if r.Line == line {
				from = append(from, r.From)
				if r.To-r.From != ringClocks {
					t.Errorf("%v: an outline is %d clocks wide", e, r.To-r.From)
				}
			}
		}
		out, in := 8*(int(e[0])+1), 8*(int(e[1])+1)
		want := []int{ClockMiddle - out, ClockMiddle - in, ClockMiddle + in, ClockMiddle + out}
		if len(from) != 4 {
			t.Fatalf("%v: %d outlines on the middle line", e, len(from))
		}
		for i := range want {
			if from[i] != want[i] {
				t.Errorf("%v: outline %d begins at %d, want %d", e, i, from[i], want[i])
			}
		}
	}
}

// FIG. 9 and FIG. 10d: one channel alone has its color, and where both are on
// the last to turn on has it.
func TestColorSelect(t *testing.T) {
	var o objectLogic
	for i, c := range []struct {
		left, right bool
		want        int
	}{{true, false, 0}, {true, true, 1}, {false, true, 1}, {true, true, 0}, {true, false, 0}, {false, false, 0}, {false, true, 1}, {true, true, 0}} {
		o.clock(c.left, c.right, ShapeSolid)
		if o.channel != c.want {
			t.Errorf("clock %d: channel %d, want %d", i, o.channel, c.want)
		}
	}
}

// Two channels that are the same have a hole that takes everything away, and no
// outlines (FIG. 7, the exclusive or).
func TestAlikeChannelsLeaveNothing(t *testing.T) {
	for _, shape := range []Shape{ShapeHole, ShapeRing, ShapeOff} {
		if n := len(still(shape, 8, 8).shown.Runs); n != 0 {
			t.Errorf("shape %d of two alike has %d lit parts", shape, n)
		}
	}
	if len(still(ShapeSolid, 8, 8).shown.Runs) == 0 {
		t.Error("solid of two alike is dark")
	}
}

// The gain is the size, and each its own channel's.
func TestGainIsTheSize(t *testing.T) {
	size := func(left, right float64) [2]float64 {
		u := New()
		u.Gain, u.Contour = [2]float64{left, right}, [2]float64{1, 1}
		tone(u, 1, 340, 0.2, 340, 0.2)
		return [2]float64{u.channels[0].energy(), u.channels[1].energy()}
	}
	one, two := size(0.3, 0.3), size(0.6, 0.3)
	if math.Abs(two[0]/one[0]-2) > 0.05 || math.Abs(two[1]/one[1]-1) > 0.01 {
		t.Errorf("the energies went from %v to %v as the left gain doubled", one, two)
	}
	if off := size(0, 0); off[0] != 0 || off[1] != 0 {
		t.Errorf("with the gains at 0 the energies are %v", off)
	}
}

// The schematic's network, worked out by hand: 100/47 of a third at the middle,
// 339 Hz, and half of that power near 102 and 1120 Hz.
func TestDetectorBand(t *testing.T) {
	height := func(hz float64) float64 {
		var c channel
		c.tuned(testRate)
		top := 0.0
		for i := range testRate / 2 {
			c.hear(0.1*math.Sin(2*math.Pi*hz*float64(i)/testRate), 1, 1)
			if i > testRate/4 {
				top = max(top, c.kept)
			}
		}
		return top / 0.1
	}
	for _, c := range []struct{ hz, want float64 }{{338.6, 0.709}, {102.5, 0.709 / math.Sqrt2}, {1118, 0.709 / math.Sqrt2}} {
		if got := height(c.hz); math.Abs(got-c.want) > 0.015 {
			t.Errorf("%v Hz comes to %.3f, want %.3f", c.hz, got, c.want)
		}
	}
}

// CONTOUR is how long the energy is kept: by it the outline follows the wave
// (rough) or stays smooth from line to line.
func TestContourSmooths(t *testing.T) {
	rough := func(contour float64) float64 {
		u := New()
		u.Gain, u.Contour = [2]float64{0.3, 0.3}, [2]float64{contour, contour}
		tone(u, 1, 300, 0.2, 300, 0.2)
		sum := 0.0
		for line := 1; line < FieldLines; line++ {
			sum += math.Abs(u.shown.Energy[0][line] - u.shown.Energy[0][line-1])
		}
		return sum
	}
	low, mid, high := rough(0), rough(0.5), rough(1)
	if low < 3*mid || mid < 1.5*high {
		t.Errorf("the outline moves %.1f, %.1f and %.1f steps at a CONTOUR of 0, a half and 1", low, mid, high)
	}
}

// AUTO (FIG. 16): the seconds between pictures are about the button's, every
// shape and array comes up, and a chosen shape stays.
func TestAuto(t *testing.T) {
	const looks = 50000
	noise := uint32(1)
	random := func() int {
		noise ^= noise << 13
		noise ^= noise >> 17
		noise ^= noise << 5
		return int(noise >> 26)
	}
	for rate, want := range AutoSeconds {
		u := New()
		u.Shape, u.AutoRate = ShapeAuto, rate
		taken := 0
		shapes, arrays := map[Shape]bool{}, map[[2]int]bool{}
		for range looks {
			u.channels[0].count, u.counter, u.channels[1].count = random(), random(), random()
			due := u.auto.due
			u.auto.look(u)
			if due {
				taken++
			}
			shapes[u.auto.shape] = true
			arrays[[2]int{u.auto.across, u.auto.down}] = true
		}
		if got := looks * autoFields / FieldRate / float64(taken); math.Abs(got-float64(want)) > 0.25*float64(want) {
			t.Errorf("at %d s a new picture comes every %.2f s", want, got)
		}
		if len(shapes) != 3 || len(arrays) != 16 {
			t.Errorf("%d shapes and %d arrays came up", len(shapes), len(arrays))
		}
		u.AutoScan = ShapeRing
		u.shown.scan(u)
		if u.shown.Shape != ShapeRing {
			t.Errorf("AUTO kept to rings has shape %d", u.shown.Shape)
		}
	}
}

// FIG. 16's codes: 01 solid, 10 ring, 11 hole, 00 no change, then the arrays down
// and across.
func TestAutoRegister(t *testing.T) {
	var a autoScan
	for _, c := range []struct {
		register     uint
		shape        Shape
		down, across int
	}{{0b010000, ShapeSolid, 1, 1}, {0b100111, ShapeRing, 2, 5}, {0b111001, ShapeHole, 4, 2}, {0b001110, ShapeHole, 8, 3}} {
		a.take(c.register)
		if a.shape != c.shape || ArraysDown[a.down] != c.down || ArraysAcross[a.across] != c.across {
			t.Errorf("%06b is shape %d, %d down and %d across", c.register, a.shape, ArraysDown[a.down], ArraysAcross[a.across])
		}
	}
}

// Two moving tones have AUTO change its picture by itself.
func TestAutoRunsOnSound(t *testing.T) {
	u := New()
	u.Shape = ShapeAuto
	arrays := map[[2]int]bool{}
	for i := range 200 {
		tone(u, 0.1, 300+37*float64(i%23), 0.3, 500+61*float64(i%17), 0.3)
		arrays[[2]int{u.shown.Across, u.shown.Down}] = true
	}
	if len(arrays) < 4 {
		t.Errorf("%d arrays in 20 seconds of sound", len(arrays))
	}
}

// Silence is dark, also when the samples stop, and AUTO stands still in it.
func TestSilence(t *testing.T) {
	u := New()
	u.Shape = ShapeAuto
	tone(u, 1, 440, 0.4, 700, 0.4)
	if len(u.Shown().Runs) == 0 {
		t.Fatal("a tone is dark")
	}
	for range 60 {
		u.Advance(1.0 / 60)
	}
	was := u.auto
	for range 1200 {
		u.Advance(1.0 / 60)
	}
	if len(u.Shown().Runs) != 0 || u.auto != was {
		t.Errorf("in silence %d parts are lit, and AUTO went from %+v to %+v", len(u.Shown().Runs), was, u.auto)
	}
}

// The beam draws what the field has, flat at DEPTH 0, within the screen, and a
// line's hue goes out from the middle without a jump that is seen.
func TestBeam(t *testing.T) {
	for _, shape := range []Shape{ShapeSolid, ShapeHole, ShapeRing} {
		for across := range 4 {
			u := still(shape, 12.5, 7.5)
			u.Across, u.Down = across, 1
			for _, depth := range []float64{0, 1} {
				u.Depth = depth
				u.shown.scan(u)
				var path beampath.Path
				u.Beam(&path)
				drawn, want := 0.0, 0
				for _, r := range u.shown.Runs {
					want += r.To - r.From
				}
				for i := 1; i < path.Len(); i++ {
					a, b := path.Vertices[4*i-4:4*i], path.Vertices[4*i:4*i+4]
					if path.Lights[i-1] == 0 && path.Lights[i] == 0 {
						continue
					}
					drawn += float64(b[0] - a[0])
					if a[1] != b[1] || b[0] < a[0] || depth == 0 && b[2] != 0 {
						t.Fatalf("shape %d: lit from %v to %v", shape, a, b)
					}
					if step := math.Abs(float64(b[3] - a[3])); a[0] != b[0] && step > 15.0*huePerStep/360+1e-5 {
						t.Fatalf("shape %d: the hue goes from %v to %v", shape, a[3], b[3])
					}
				}
				for i := range path.Len() {
					if v := path.Vertices[4*i:]; math.Abs(float64(v[0])) > HalfWide+1e-5 || v[3] < 0 || v[3] > 1 {
						t.Fatalf("shape %d: a place at %v", shape, v[:4])
					}
				}
				if got := drawn * ClocksShown / (2 * HalfWide); math.Abs(got-float64(want)) > 0.05 {
					t.Errorf("shape %d, %d across: %v clocks drawn, want %d", shape, ArraysAcross[across], got, want)
				}
			}
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	u := New()
	u.Shape, u.Across, u.Down = ShapeRing, 3, 3
	var path beampath.Path
	for b.Loop() {
		tone(u, 1.0/60, 440, 0.3, 700, 0.3)
		u.Beam(&path)
	}
	b.ReportMetric(float64(path.Len()), "places")
}

// A slow machine's frames are longer than the samples they bring. The sound
// has to show all the same.
func TestSlowFrames(t *testing.T) {
	u := New()
	for frame := range 10 {
		tone(u, 0.08, 440, 0.5, 700, 0.5)
		u.Advance(0.5)
		if frame > 1 && len(u.Shown().Runs) == 0 {
			t.Fatalf("frame %d of half a second is dark", frame)
		}
	}
}
