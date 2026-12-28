package ntsc

import (
	"bytes"
	"fmt"
	"math"
	"runtime"
	"testing"

	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videoscope"
)

// barColors are the bars of SMPTE 170M's annex A.6, in its order.
var barColors = [8][3]float64{{1, 1, 1}, {1, 1, 0}, {0, 1, 1}, {0, 1, 0}, {1, 0, 1}, {1, 0, 0}, {0, 0, 1}, {0, 0, 0}}

// barTable is a bar as a table of annex A.6 has it: its brightness, the color's size from
// peak to peak, the least and the most, and the phase.
type barTable struct{ luma, chroma, least, most, phase float64 }

// Tables A.1 and A.3.
var (
	bars100 = [8]barTable{
		{100, 0, 100, 100, 0}, {89.4550, 82.7567, 48.0767, 130.8333, 167.0812}, {72.3425, 116.9817, 13.8517, 130.8333, 283.4558},
		{61.7972, 109.2338, 7.1806, 116.4144, 240.7098}, {45.7025, 109.2338, -8.9144, 100.3194, 60.7098},
		{35.1575, 116.9817, -23.3333, 93.6483, 103.4558}, {18.0450, 82.7567, -23.3333, 59.4233, 347.0812}, {7.5, 0, 7.5, 7.5, 0},
	}
	bars75 = [8]barTable{
		{76.8750, 0, 76.8750, 76.8750, 0}, {68.9663, 62.0675, 37.9325, 100, 167.0812}, {56.1319, 87.7363, 12.2638, 100, 283.4558},
		{48.2231, 81.9253, 7.2605, 89.1858, 240.7098}, {36.1519, 81.9253, -4.8108, 77.1145, 60.7098},
		{28.2431, 87.7363, -15.6250, 72.1113, 103.4558}, {15.4088, 62.0675, -15.6250, 46.4425, 347.0812}, {7.5, 0, 7.5, 7.5, 0},
	}
)

// apart is how far two angles are, in degrees.
func apart(a, b float64) float64 { return math.Abs(math.Mod(a-b+900, 360) - 180) }

// The formula has the bars where the standard's own tables do, to their last places.
func TestCompositeHasTheBarsOfTheStandard(t *testing.T) {
	for _, set := range []struct {
		level float64
		bars  [8]barTable
	}{{1, bars100}, {0.75, bars75}} {
		for i, c := range barColors {
			at := func(degrees float64) float64 {
				return Composite(set.level*c[0], set.level*c[1], set.level*c[2], degrees*math.Pi/180)
			}
			luma, u, v := (at(0)+at(180))/2, (at(90)-at(270))/2, (at(0)-at(180))/2
			size := math.Hypot(u, v)
			phase := math.Atan2(v, u) * 180 / math.Pi
			want := set.bars[i]
			if math.Abs(luma-want.luma) > 0.001 || math.Abs(2*size-want.chroma) > 0.002 ||
				math.Abs(luma-size-want.least) > 0.002 || math.Abs(luma+size-want.most) > 0.002 || want.chroma > 0 && apart(phase, want.phase) > 0.001 {
				t.Errorf("bar %d at %v: %.4f, %.4f from %.4f to %.4f at %.4f, not %v", i, set.level, luma, 2*size, luma-size, luma+size, phase, want)
			}
		}
	}
}

// sentBars are the 75% bars after so many frames of a broadcast, and the broadcast.
func sentBars(s Settings, frames int) (*Broadcast, []byte) {
	const w, h = 640, 480
	f := testpattern.Draw(testpattern.Bars75, 0, w, h, nil)
	var b Broadcast
	var out []byte
	for i := range frames {
		out = b.Next(f.Pix, w, h, s.Step(uint64(i)))
	}
	return &b, out
}

func trap() Settings { s := Rest(); s.Decoder = DecodeTrap; return s }

// swing is the least and the most of a line's samples from one to another.
func swing(line []float32, from, to int) (least, most float64) {
	least, most = math.Inf(1), math.Inf(-1)
	for _, x := range line[from:to] {
		least, most = min(least, float64(x)), max(most, float64(x))
	}
	return least, most
}

// Every line has its sync, its burst and its levels where clause 13 and table 1 have
// them, as an oscilloscope would show it.
func TestTheSignalHasTheStandardsLevels(t *testing.T) {
	b, _ := sentBars(trap(), 1)
	line := func(n int) []float32 { return b.sent[n*LineSamples:][:LineSamples] }
	near := func(what string, got, want, by float64) {
		t.Helper()
		if math.Abs(got-want) > by {
			t.Errorf("%s is %.3f, not %.3f", what, got, want)
		}
	}
	one := line(100)
	least, most := swing(one, 5, 60)
	near("the sync's floor", least, -40, 0.01)
	near("the sync's top", most, -40, 0.01)
	least, most = swing(one, burstFrom+8, burstTo-8)
	near("the burst's least", least, -20, 0.01)
	near("the burst's most", most, 20, 0.01)
	least, most = swing(one, 120, 128)
	near("the back porch", least, 0, 0.01)
	near("the back porch", most, 0, 0.01)
	least, most = swing(one, 893, 906)
	near("the front porch", least, 0, 0.01)
	near("the front porch", most, 0, 0.01)
	near("the middle of the sync's edge", float64(one[0]), -20, 0.01)
	// How long the sync is at its half, in microseconds.
	for i := range one[:100] {
		if one[i] < -20 && one[i+1] >= -20 {
			near("the sync's length", (float64(i)+float64((-20-one[i])/(one[i+1]-one[i])))/samplesMicro, 4.7, 0.01)
		}
	}
	// The EBU's bars: white at 100% and the colors at 75%, black last. The samples are on
	// the axes of the color, so the size is that of two neighbors.
	for i, want := range bars75 {
		if i == 0 {
			want = bars100[0]
		}
		at := int(pictureFrom + (float64(i)+0.5)*pictureWide/8)
		x := one[at-2 : at+3]
		luma := float64(x[0]+x[1]+x[2]+x[3]) / 4
		p := b.step.phase(100, at-2)
		var u, v float64
		for k := range 4 {
			u += float64(x[k]*quarter[(p+k)&3]) / 2
			v += float64(x[k]*quarter[(p+k+1)&3]) / 2
		}
		near("a bar's brightness", luma, want.luma, 0.2)
		near("a bar's color", 2*math.Hypot(u, v), want.chroma, 0.3)
		if phase := math.Atan2(v, u) * 180 / math.Pi; want.chroma > 0 && apart(phase, want.phase) > 0.2 {
			t.Errorf("bar %d is at %.2f degrees, not %.2f", i, phase, want.phase)
		}
	}
	// The block of nine lines has no burst, and the sync is on for most of three.
	for n, want := range map[int]float64{0: 2 * 2.3, 3: 2 * 27.1, 6: 2 * 2.3, 9: 4.7, 100: 4.7} {
		low := 0.
		for _, x := range line(n) {
			low += min(float64(x), 0) / LevelSync
		}
		if n < 9 {
			near(fmt.Sprintf("the length of line %d's sync", n), low/samplesMicro, want, 0.15)
			if _, most := swing(line(n), 0, 130); most > 0.01 {
				t.Errorf("line %d has a burst", n)
			}
		}
	}
}

// The subcarrier turns half round from a line to the next and from a frame to the next
// (clause 11.2's 227.5 cycles), so in a flat field each sample is the other way up.
func TestTheSubcarrierTurnsOverWithEachLine(t *testing.T) {
	red := bytes.Repeat([]byte{191, 0, 0, 255}, 8*8)
	var b Broadcast
	b.Next(red, 8, 8, trap().Step(0))
	first := append([]float32(nil), b.sent...)
	b.Next(red, 8, 8, trap().Step(1))
	mean := LevelSetup + levelSpan*lumaRed*191/255
	for _, i := range []int{300, 301, 302, 303} {
		one, below, next := float64(first[100*LineSamples+i])-mean, float64(first[101*LineSamples+i])-mean, float64(b.sent[100*LineSamples+i])-mean
		if math.Abs(one+below) > 0.01 || math.Abs(one+next) > 0.01 || math.Abs(one) < 5 {
			t.Errorf("sample %d is %.3f off its brightness, %.3f in the next line and %.3f in the next frame", i, one, below, next)
		}
	}
	burst := func(n int) float64 { return float64(first[n*LineSamples+burstFrom+9]) }
	if burst(100) != -burst(101) || math.Abs(burst(100)) < 19.9 {
		t.Errorf("the burst is %.2f, and %.2f a line on", burst(100), burst(101))
	}
}

// colorAt is the middle of a bar half way down a 640 by 480 picture, over 9 by 9 pixels.
func colorAt(pix []byte, x int) (c [3]float64) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			for k := range c {
				c[k] += float64(pix[4*((240+dy)*640+x+dx)+k]) / 255 / 81
			}
		}
	}
	return c
}

// With nothing the matter the bars come back as they went, by either decoder: on the
// waveform at their levels, and on the vectorscope in their boxes, which a studio has
// within 2.5 degrees and 2.5 IRE units.
func TestTheBarsComeBack(t *testing.T) {
	for _, d := range []Decoder{DecodeTrap, DecodeComb} {
		s := Rest()
		s.Decoder = d
		_, out := sentBars(s, 3)
		for i, c := range barColors {
			level := 0.75
			if i == 0 {
				level = 1
			}
			got := colorAt(out, 40+80*i)
			y, u, v := videoscope.SD.YUV(got[0], got[1], got[2])
			wantY, wantU, wantV := videoscope.SD.YUV(level*c[0], level*c[1], level*c[2])
			if math.Abs(y-wantY) > 0.01 {
				t.Errorf("decoder %d: bar %d is at %.1f%% on the waveform, not %.1f", d, i, 100*y, 100*wantY)
			}
			if math.Hypot(u-wantU, v-wantV) > 0.01 {
				t.Errorf("decoder %d: bar %d is at %.3f, %.3f on the vectorscope, not %.3f, %.3f", d, i, u, v, wantU, wantV)
			}
		}
	}
}

// A burst so many degrees off turns every color by as much, and none of the grays.
func TestTheBurstsPhaseIsTheHue(t *testing.T) {
	for _, tint := range []float64{-40, 15, 90, 180} {
		s := trap()
		s.Tint = tint
		b, _ := sentBars(s, 2)
		shown := make([][3]float32, 640)
		b.paint(shown, 100, 1)
		cos, sin := b.turn()
		for i, want := range bars75 {
			got := shown[int((float64(i)+0.5)*640/8)]
			u, v := float64(got[1]*cos+got[2]*sin), float64(got[2]*cos-got[1]*sin)
			size := levelSpan * math.Hypot(u, v)
			if math.Abs(2*size-want.chroma) > 0.5 {
				t.Errorf("at %v degrees bar %d has a color of %.2f IRE, not %.2f", tint, i, 2*size, want.chroma)
			}
			if phase := math.Atan2(v, u) * 180 / math.Pi; want.chroma > 0 && apart(phase, want.phase+tint) > 0.3 {
				t.Errorf("at %v degrees bar %d is at %.2f, not %.2f", tint, i, phase, want.phase+tint)
			}
		}
		if got := math.Atan2(float64(b.burst[1]), float64(b.burst[0])) * 180 / math.Pi; apart(got, 180-tint) > 0.05 {
			t.Errorf("the burst is at %.2f degrees, not %.2f", got, 180-tint)
		}
	}
}

// off is how the line oscillator stands to the sync over the lines of a picture: the
// middle, and how far from it any is.
func (r *receiver) off() (middle, wide float64) {
	least, most := math.Inf(1), math.Inf(-1)
	for _, o := range r.lines[30:260] {
		least, most = min(least, float64(o.late)), max(most, float64(o.late))
	}
	return (least + most) / 2, (most - least) / 2
}

// The line oscillator is held as far as its loop reaches, standing a little to a side,
// and past that it runs free. It takes hold again from nearer than that.
func TestTheLineOscillatorHoldsWithinItsRange(t *testing.T) {
	hold := (loopQuick + loopSlow) * comparatorEnd / LineSamples * LineHertz
	f := testpattern.Draw(testpattern.Bars75, 0, 640, 480, nil)
	for _, c := range []struct {
		hertz float64
		held  bool
	}{{0, true}, {0.9 * hold, true}, {-0.9 * hold, true}, {1.1 * hold, false}, {-1.1 * hold, false}, {HorizontalHoldMost, false}} {
		s := trap()
		var b Broadcast
		for i := range 24 { // turned there bit by bit
			s.HorizontalHold = c.hertz * min(float64(i)/20, 1)
			b.Next(f.Pix, f.W, f.H, s.Step(uint64(i)))
		}
		middle, wide := b.off()
		if held := wide < 2; held != c.held {
			t.Errorf("%.0f Hz off: held is %v, %.1f samples wide", c.hertz, held, wide)
		} else if want := LineSamples * (LineHertz/(LineHertz+c.hertz) - 1) / (loopQuick + loopSlow); held && math.Abs(middle-want) > 2 {
			t.Errorf("%.0f Hz off it stands %.2f samples late, not %.2f", c.hertz, middle, want)
		}
		if c.held {
			continue
		}
		s.HorizontalHold = math.Copysign(330, c.hertz)
		for i := range 6 {
			b.Next(f.Pix, f.W, f.H, s.Step(uint64(i)))
		}
		if _, wide := b.off(); wide > 2 {
			t.Errorf("from %.0f Hz back to %.0f it is not held again", c.hertz, s.HorizontalHold)
		}
	}
	b, _ := sentBars(trap(), 2)
	if middle, wide := b.off(); math.Abs(middle) > 0.1 || wide > 0.1 {
		t.Errorf("at rest it is %.3f samples late, by %.3f", middle, wide)
	}
	if hold < 480 || hold > 540 {
		t.Errorf("it holds to %.0f Hz, which the manual has as 500", hold)
	}
}

// The field oscillator holds while it is a little slow, and the picture's top is where
// it belongs. Otherwise the picture rolls, up for one that is slow and down for a fast.
func TestTheFieldOscillatorHoldsWithinItsRange(t *testing.T) {
	top := func(b *Broadcast) float64 { return float64(b.lines[halfPicture/2].field) }
	for _, c := range []struct {
		hertz float64
		held  bool
	}{{0, true}, {-3.5, true}, {3.3, true}, {3.6, false}, {5, false}, {-4.2, false}, {-6, false}} {
		s := trap()
		s.VerticalHold = c.hertz
		b, _ := sentBars(s, 8)
		at := top(b)
		b.Next(testpattern.Draw(testpattern.Bars75, 0, 640, 480, nil).Pix, 640, 480, s.Step(8))
		if held := math.Abs(top(b)-fieldTop) < 0.01 && math.Abs(at-fieldTop) < 0.01; held != c.held {
			t.Errorf("%.1f Hz from its middle: held is %v, the top at %.3f and then %.3f", c.hertz, held, at, top(b))
		}
		if c.held && len(b.sweeps) != 3 {
			t.Errorf("%.1f Hz: %d sweeps of the screen in a frame", c.hertz, len(b.sweeps))
		}
	}
}

// Held, the second field's lines lie halfway between the first's.
func TestTheFieldsInterlace(t *testing.T) {
	b, _ := sentBars(trap(), 2)
	one, two := b.lines[halfPicture/2].field, b.lines[(halves/2+halfPicture+1)/2].field
	if off := two - one; math.Abs(float64(off)-0.5) > 0.005 {
		t.Errorf("the second field's first line is %.3f lines on, not 0.5", off)
	}
}

// An echo comes with a sync of its own, as much weaker and as much later.
func TestAGhostHasItsOwnSync(t *testing.T) {
	s := trap()
	s.Ghost, s.Delay = 0.4, 10
	b, out := sentBars(s, 3)
	at := 100*LineSamples + int(math.Round((10+2.35)*samplesMicro))
	if got, want := float64(b.arrived[at]), (float64(b.sent[at])+0.4*LevelSync)/1.4; math.Abs(got-want) > 0.3 {
		t.Errorf("the echo's sync is at %.2f IRE, not %.2f", got, want)
	}
	// The white bar begins again 10 microseconds on, over the cyan one.
	late := 10 * samplesMicro / pictureWide * 640
	before, after := colorAt(out, int(late)-12), colorAt(out, int(late)+12)
	if after[1]-before[1] < 0.2 {
		t.Errorf("green goes from %.2f to %.2f where the ghost begins", before[1], after[1])
	}
	// It pulls the lines to its side, by less than a hundredth of one, and does not tear them.
	if middle, wide := b.off(); middle < 0 || middle > LineSamples/100 || wide > 3 {
		t.Errorf("the ghost has the line oscillator at %.1f, by %.1f", middle, wide)
	}
}

// The gain control keeps the picture as bright as it was under an echo, either way up:
// where the echo is of the same brightness nothing changes.
func TestAGhostKeepsTheLevels(t *testing.T) {
	for _, ghost := range []float64{-0.4, 0.4, GhostMost} {
		s := trap()
		s.Ghost, s.Delay = ghost, 1
		b, _ := sentBars(s, 3)
		// The middles of the sync and of the white bar.
		for at, want := range map[int]float64{40: LevelSync, 200: LevelWhite} {
			if got := float64(b.arrived[100*LineSamples+at]); math.Abs(got-want) > 0.5 {
				t.Errorf("with a ghost of %v sample %d is at %.2f IRE, not %.2f", ghost, at, got, want)
			}
		}
	}
}

// Snow is as strong as its knob says, and enough of it has the oscillators lose the sync
// and the receiver give up the color.
func TestSnowBreaksTheLock(t *testing.T) {
	spread := 0.
	for _, snow := range []float64{5, SnowMost} {
		s := trap()
		s.Snow = snow
		b, _ := sentBars(s, 6)
		sum, n := 0., 0
		for line := 30; line < 250; line++ {
			for i := 10; i < 55; i++ { // the floor of the sync
				off := float64(b.arrived[line*LineSamples+i]) - LevelSync
				sum += off * off
				n++
			}
		}
		if rms := math.Sqrt(sum / float64(n)); math.Abs(rms/snow-1) > 0.05 {
			t.Errorf("at %v the noise is %.2f IRE RMS", snow, rms)
		}
		_, wide := b.off()
		t.Logf("at %v: the lines lie within %.1f samples, the color at %.2f", snow, wide, b.color)
		if snow == 5 && (wide > 4 || b.color < 0.99) || snow == SnowMost && (wide < 10*spread || b.color > 0.5) {
			t.Errorf("at %v IRE the lines are %.1f samples about, and the color at %.2f", snow, wide, b.color)
		}
		spread = wide
	}
}

// Without its high frequencies a signal has no burst, and the receiver shows no color.
func TestANarrowChannelLosesTheColor(t *testing.T) {
	s := trap()
	s.Cutoff = 2
	b, out := sentBars(s, 2)
	if c := colorAt(out, 120); b.color > 0.01 || math.Abs(c[0]-c[2]) > 0.02 {
		t.Errorf("the color is at %.2f, and yellow is %.2f", b.color, c)
	}
}

// The noise is a normal one's, near enough.
func TestNoise(t *testing.T) {
	var sum, square float64
	const n = 1 << 20
	for i := range uint32(n) {
		x := float64(noise(i))
		sum += x
		square += x * x
	}
	if mean, rms := sum/n, math.Sqrt(square/n); math.Abs(mean) > 0.005 || math.Abs(rms-1) > 0.005 {
		t.Errorf("its mean is %.4f and its RMS %.4f", mean, rms)
	}
}

// At rest there is no broadcast, wherever the echo's delay stands.
func TestAtRestNothingIsUp(t *testing.T) {
	s := Rest()
	if s.Delay = 12; s.Up() {
		t.Error("up at rest")
	}
	for i, set := range []func(*Settings){
		func(s *Settings) { s.Decoder = DecodeTrap }, func(s *Settings) { s.Snow = 1 }, func(s *Settings) { s.Ghost = -0.1 }, func(s *Settings) { s.HorizontalHold = 10 },
		func(s *Settings) { s.VerticalHold = 1 }, func(s *Settings) { s.Tint = 1 }, func(s *Settings) { s.Color = 0.9 }, func(s *Settings) { s.Cutoff = 4 },
	} {
		s := Rest()
		set(&s)
		if !s.Up() {
			t.Errorf("knob %d turned, and it is not up", i)
		}
	}
}

func BenchmarkBroadcast(b *testing.B) {
	f := testpattern.Draw(testpattern.Bars75, 0, 640, 480, nil)
	s := trap()
	s.Snow, s.Ghost = 10, 0.3
	var set Broadcast
	for i := range b.N {
		set.Next(f.Pix, f.W, f.H, s.Step(uint64(i)))
	}
}

// At 60 pictures a second every other one has a frame, more or less, and at 10 each has.
func TestFramesGoByAtTheirRate(t *testing.T) {
	for _, c := range []struct{ rate, want float64 }{{60, 299.7}, {144, 299.7}, {10, 100}} {
		var a Air
		whole := 0.
		for i := range int(10 * c.rate) {
			if since, another := a.Next(5 + float64(i)/c.rate); another {
				whole += since
			}
		}
		if got := float64(a.Frame); math.Abs(got-c.want) > 2 {
			t.Errorf("at %g a second %g frames go by in 10 s", c.rate, got)
		}
		if math.Abs(whole-10) > 0.15 {
			t.Errorf("at %g a second the frames take %g s of 10", c.rate, whole)
		}
	}
}

// Where there is one processor what else goes on there has its turns, and the picture is
// the same.
func TestThePictureIsTheSameWithPauses(t *testing.T) {
	_, whole := sentBars(trap(), 1)
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	pauses := 0
	b := Broadcast{Pause: func() { pauses++ }}
	f := testpattern.Draw(testpattern.Bars75, 0, 640, 480, nil)
	if !bytes.Equal(b.Next(f.Pix, 640, 480, trap().Step(0)), whole) || pauses < 100 {
		t.Errorf("another picture, or only %d pauses", pauses)
	}
}
