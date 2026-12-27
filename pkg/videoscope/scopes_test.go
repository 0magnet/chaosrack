package videoscope

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

func filled(w, h int, r, g, b byte) *videoin.Frame {
	f := &videoin.Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	for i := 0; i < len(f.Pix); i += 4 {
		copy(f.Pix[i:], []byte{r, g, b, 255})
	}
	return f
}

func pattern(p testpattern.Pattern, w, h int) *videoin.Frame {
	return testpattern.Draw(p, 0, w, h, nil)
}

// cellOf is the vectorscope's cell at a place on its face.
func cellOf(x, y float64) (int, int) {
	return int(math.Floor(VectorSize/2. + x*VectorSize/2)), int(math.Floor(VectorSize/2. - y*VectorSize/2))
}

func sum(cells []uint32) (n int) {
	for _, c := range cells {
		n += int(c)
	}
	return n
}

// TestBarsReachTheirTargets holds each bar to the cell that its target's middle is in,
// or the next, as the levels are whole numbers.
func TestBarsReachTheirTargets(t *testing.T) {
	for _, bars := range []struct {
		of    testpattern.Pattern
		level float64
	}{{testpattern.Bars75, 0.75}, {testpattern.Bars100, 1}} {
		for _, hd := range []bool{false, true} {
			var s Scopes
			set := Settings{HD: hd}
			s.Read(pattern(bars.of, 640, 480), set)
			lit := 0
			for _, c := range s.vector {
				if c > 0 {
					lit++
				}
			}
			if lit != 7 {
				t.Errorf("%s: %d places on the vectorscope, not the six colors and gray", bars.of.Name(), lit)
			}
			for _, to := range targets {
				x, y := set.Matrix().VectorAt(bars.level*to.color[0], bars.level*to.color[1], bars.level*to.color[2])
				cx, cy := cellOf(x, y)
				var near uint32
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						near += s.vector[(cy+dy)*VectorSize+cx+dx]
					}
				}
				if part := float64(near) / float64(s.counts); math.Abs(part-1./8) > 0.002 {
					t.Errorf("%s hd=%v: %s has %.3f of the picture at its target", bars.of.Name(), hd, to.name, part)
				}
			}
			if c := s.vector[VectorSize*VectorSize/2]; math.Abs(float64(c)/float64(s.counts)-2./8) > 0.002 {
				t.Errorf("white and black are not at the middle: %d of %d", c, s.counts)
			}
		}
	}
}

// TestMatrixHasTheStandardsValues checks the 10 bit values of SMPTE RP 219-1:2014
// Tables B.1, B.2 and B.6.
func TestMatrixHasTheStandardsValues(t *testing.T) {
	for _, c := range []struct {
		rgb        [3]float64
		luma, b, r int
	}{
		{[3]float64{.75, .75, 0}, 674, 176, 543}, {[3]float64{0, .75, .75}, 581, 589, 176}, {[3]float64{0, .75, 0}, 534, 253, 207},
		{[3]float64{.75, 0, .75}, 251, 771, 817}, {[3]float64{.75, 0, 0}, 204, 435, 848}, {[3]float64{0, 0, .75}, 111, 848, 481},
		{[3]float64{0, 1, 1}, 754, 615, 64}, {[3]float64{1, 1, 0}, 877, 64, 553}, {[3]float64{1, 0, 0}, 250, 409, 960},
	} {
		y, u, v := HD.YUV(c.rgb[0], c.rgb[1], c.rgb[2])
		got := [3]int{int(math.Round(64 + 876*y)), int(math.Round(512 + 896*u)), int(math.Round(512 + 896*v))}
		if got != [3]int{c.luma, c.b, c.r} {
			t.Errorf("%v is %v, and the standard has %d %d %d", c.rgb, got, c.luma, c.b, c.r)
		}
		r, g, b := HD.RGB(y, u, v)
		if math.Abs(r-c.rgb[0])+math.Abs(g-c.rgb[1])+math.Abs(b-c.rgb[2]) > 1e-9 {
			t.Errorf("%v comes back as %v %v %v", c.rgb, r, g, b)
		}
	}
}

func TestAxesLieWhereTheStandardsHaveThem(t *testing.T) {
	degrees := func(a float64) float64 { return math.Mod(a*180/math.Pi+360, 360) }
	if i, q := degrees(SD.AxisI()), degrees(SD.AxisQ()); math.Abs(i-123) > 0.3 || math.Abs(q-33) > 0.3 {
		t.Errorf("I is at %.1f and Q at %.1f degrees, not 123 and 33", i, q)
	}
	// SMPTE RP 219-1:2014 Tables B.5 and B.7, 12 bits.
	minusI := degrees(math.Atan2(1580-2048, 2448-2048))
	plusQ := degrees(math.Atan2(2425-2048, 2787-2048))
	if i, q := degrees(HD.AxisI()+math.Pi), degrees(HD.AxisQ()); math.Abs(i-minusI) > 0.3 || math.Abs(q-plusQ) > 0.3 {
		t.Errorf("-I is at %.1f and Q at %.1f degrees, not %.1f and %.1f", i, q, minusI, plusQ)
	}
	// And the bars' own -I and +Q fall on them.
	for _, m := range []*Matrix{&SD, &HD} {
		_, u, v := m.YUV(0, 63./255, 105./255)
		if off := degrees(math.Atan2(v, u) - m.AxisI() + math.Pi); min(off, 360-off) > 1.5 {
			t.Errorf("the bars' -I is %.1f degrees off the axis", off)
		}
	}
}

// TestRampIsAStraightDiagonal follows the ramp across the waveform.
func TestRampIsAStraightDiagonal(t *testing.T) {
	var s Scopes
	for _, w := range []int{256, 640, 1280, 1920} {
		s.Read(pattern(testpattern.Ramp, w, 360), Settings{})
		for x := range WaveformWide {
			var rows, n float64
			for y := range WaveformHigh {
				c := float64(s.wave[0][y*WaveformWide+x])
				rows, n = rows+c*float64(y), n+c
			}
			want := (1 - WaveformY((float64(x)+0.5)/WaveformWide)) / 2 * WaveformHigh
			if n == 0 || math.Abs(rows/n+0.5-want) > 1.1 {
				t.Fatalf("%d wide: column %d is at row %.1f, not %.1f", w, x, rows/n, want)
			}
		}
	}
}

func TestStepsLieOnTheLines(t *testing.T) {
	var s Scopes
	s.Read(pattern(testpattern.Steps, 660, 100), Settings{})
	for i := range 11 {
		x := (2*i + 1) * WaveformWide / 22
		row := int((1 - WaveformY(float64(i)/10)) / 2 * WaveformHigh)
		var near uint32
		for d := -1; d <= 1; d++ {
			near += s.wave[0][(row+d)*WaveformWide+x]
		}
		if near == 0 {
			t.Errorf("the gray at %d%% is not on its line", 10*i)
		}
	}
}

// TestHueTurnTurnsTheVectorscope turns the colors as the rack's hue knob does.
func TestHueTurnTurnsTheVectorscope(t *testing.T) {
	const degrees = 40.
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	at := func(r, g, b float64) (x, y float64) {
		var s Scopes
		s.Read(filled(16, 16, byte(math.Round(r*255)), byte(math.Round(g*255)), byte(math.Round(b*255))), Settings{Gain: 3})
		for i, n := range s.vector {
			if n > 0 {
				return float64(i%VectorSize - VectorSize/2), float64(VectorSize/2 - i/VectorSize)
			}
		}
		t.Fatal("nothing on the vectorscope")
		return 0, 0
	}
	for _, c := range [][3]float64{{0.6, 0.4, 0.4}, {0.4, 0.55, 0.45}, {0.5, 0.45, 0.6}} {
		y, u, v := SD.YUV(c[0], c[1], c[2])
		r, g, b := SD.RGB(y, u*cos-v*sin, u*sin+v*cos)
		x0, y0 := at(c[0], c[1], c[2])
		x1, y1 := at(r, g, b)
		if got := math.Hypot(x1-(x0*cos-y0*sin), y1-(x0*sin+y0*cos)); got > 2.5 {
			t.Errorf("%v turned by %v lands %.1f cells off", c, degrees, got)
		}
	}
}

func TestOneLineIsSeenBesideAField(t *testing.T) {
	f := filled(640, 480, 128, 128, 128)
	for x := range 640 {
		copy(f.Pix[4*(200*640+x):], []byte{230, 230, 230, 255})
	}
	var s Scopes
	s.Read(f, Settings{})
	pix := s.PaintWaveform(nil, Look{Beam: 1, Color: [3]byte{0, 200, 0}})
	at := func(level float64) byte {
		row := int((1 - WaveformY(level)) / 2 * WaveformHigh)
		return pix[4*(row*WaveformWide+100)+1]
	}
	field, one := at(128./255), at(230./255)
	if field < 200 || one < 50 || one > field/2 {
		t.Errorf("the field is %d bright and one line of 480 is %d", field, one)
	}
	if dark := at(0.2); dark != 0 {
		t.Errorf("%d bright where there is nothing", dark)
	}
	s.Read(f, Settings{Line: 201})
	if s.counts != 640 || sum(s.wave[0]) != 640 {
		t.Errorf("one line has %d pixels", s.counts)
	}
	if s.wave[0][int((1-WaveformY(230./255))/2*WaveformHigh)*WaveformWide+3] == 0 {
		t.Error("line 201 is not the bright one")
	}
}

func TestParadeAndOverlayHaveEachColorsLevel(t *testing.T) {
	f := filled(300, 90, 255, 0, 0)
	var s Scopes
	top, bottom := int((1-WaveformY(1))/2*WaveformHigh), int((1-WaveformY(0))/2*WaveformHigh)
	s.Read(f, Settings{Show: ShowParade})
	for i, row := range []int{top, bottom, bottom} {
		if s.wave[0][row*WaveformWide+i*paradeWide+40] == 0 {
			t.Errorf("part %d of the parade is not at row %d", i, row)
		}
	}
	s.Read(f, Settings{Show: ShowOverlay})
	for i, row := range []int{top, bottom, bottom} {
		if s.wave[i][row*WaveformWide+40] == 0 {
			t.Errorf("color %d of the overlay is not at row %d", i, row)
		}
	}
	s.Read(f, Settings{})
	if sum(s.wave[1]) != 0 {
		t.Error("the overlay's counts are left over")
	}
}

func TestSeenThroughIsBlack(t *testing.T) {
	var s Scopes
	s.Read(&videoin.Frame{W: 8, H: 8, Pix: make([]byte, 256), Holes: true}, Settings{})
	if int(s.vector[VectorSize*VectorSize/2]) != s.counts || s.counts == 0 {
		t.Error("a picture that is all hole is not black")
	}
}

func TestTraceIsTheLine(t *testing.T) {
	f := pattern(testpattern.Bars75, 80, 10)
	got := Trace(f, 3, 0, &SD, nil)
	if len(got) != 80 || got[0] != 1 || math.Abs(float64(got[15])-0.75*0.886) > 0.003 || got[79] != 0 {
		t.Errorf("the trace of the bars is %v", got)
	}
	if red := Trace(f, 99, 1, &SD, got); red[15] != 191./255 || red[25] != 0 {
		t.Error("the red of yellow and of cyan are not 75% and none")
	}
}

func TestEmptyAndOddFrames(t *testing.T) {
	var s Scopes
	var c Cloud
	for _, f := range []*videoin.Frame{nil, {}, {W: 5, H: 0}, {W: 4, H: 4, Pix: []byte{1, 2}}} {
		s.Read(pattern(testpattern.Bars75, 32, 32), Settings{})
		s.Read(f, Settings{})
		if s.counts != 0 || sum(s.wave[0]) != 0 || sum(s.vector) != 0 {
			t.Errorf("%v has something on the scopes", f)
		}
		for _, p := range [][]byte{s.PaintWaveform(nil, Look{Beam: 1, Color: [3]byte{9, 9, 9}}), s.PaintVector(nil, Look{Beam: 1, Tinted: true}), s.PaintVector(nil, Look{Beam: 1})} {
			for i, v := range p {
				if v != 0 && i%4 != 3 {
					t.Fatal("a screen is lit with no picture")
				}
			}
		}
		c.ReadColors(f, Settings{}, 1)
		if len(c.Points) != 0 {
			t.Error("a cloud with no picture")
		}
		for shape := range ShapeCount {
			c.ReadWaveform(f, Settings{}, shape, 0.05)
			if len(c.Points) != 0 {
				t.Error("a waveform with no picture")
			}
		}
	}
}

func FuzzSizes(f *testing.F) {
	f.Add(1, 1, 0, 0, 0., byte(3))
	f.Add(1280, 3, 1, 2, 8., byte(200))
	f.Add(3, 1280, 2, 7000, 0.3, byte(255))
	f.Add(257, 129, 0, -4, math.NaN(), byte(0))
	f.Fuzz(func(t *testing.T, w, h, show, line int, gain float64, seed byte) {
		w, h = min(max(w, -1), 2000), min(max(h, -1), 2000)
		if w*h > 1<<20 {
			t.Skip()
		}
		p := &videoin.Frame{W: w, H: h, Pix: make([]byte, 4*max(w, 0)*max(h, 0))}
		x := uint32(seed) + 1
		for i := range p.Pix {
			x = x*1664525 + 1013904223
			p.Pix[i] = byte(x >> 24)
		}
		var s Scopes
		set := Settings{Show: Show(show), Line: line, HD: seed&1 == 1, Gain: gain}
		s.Read(p, set)
		on := sum(s.wave[0])
		if set.Show == ShowParade {
			on /= 3
		}
		if on != s.counts || w > 0 && h > 0 && s.counts == 0 || sum(s.vector) > s.counts {
			t.Errorf("%d by %d: %d pixels read, %d on the waveform, %d on the vectorscope", w, h, s.counts, on, sum(s.vector))
		}
		s.PaintWaveform(nil, Look{Beam: 1})
		s.PaintVector(nil, Look{Beam: gain, Tinted: true})
		var c Cloud
		c.ReadColors(p, set, 1)
		most := len(c.cells)
		for shape := range ShapeCount {
			if len(c.Points) != 3*len(c.Colors) || len(c.Colors) != len(c.Lights) || len(c.Lights) > most {
				t.Errorf("%d by %d: %d points, %d colors, %d lights", w, h, len(c.Points)/3, len(c.Colors), len(c.Lights))
			}
			c.ReadWaveform(p, set, shape, 0.1)
			most = timeSheets * cloudSamples / 4
		}
	})
}

func TestCloudFromAboveIsTheVectorscope(t *testing.T) {
	var c Cloud
	c.ReadColors(pattern(testpattern.Bars100, 640, 480), Settings{}, 0)
	if len(c.Lights) != 8 {
		t.Fatalf("%d points for eight bars", len(c.Lights))
	}
	for i, color := range c.Colors {
		p := c.Points[3*i:]
		y, u, v := SD.YUV(float64(color[0]), float64(color[1]), float64(color[2]))
		if math.Abs(float64(p[0])-2*u) > 1e-6 || math.Abs(float64(p[1])-(2*y-1)) > 1e-6 || math.Abs(float64(p[2])+2*v) > 1e-6 {
			t.Errorf("%v is at %v", color, p[:3])
		}
		r, g, b := SD.ColorAt(float64(p[0]), float64(p[1]), float64(p[2]), 1)
		if math.Abs(r-float64(color[0]))+math.Abs(g-float64(color[1]))+math.Abs(b-float64(color[2])) > 1e-5 {
			t.Errorf("%v is %v %v %v by its place", color, r, g, b)
		}
		corner := false
		for cage := SD.Cage(1); len(cage) > 0; cage = cage[3:] {
			corner = corner || cage[0] == p[0] && cage[1] == p[1] && cage[2] == p[2]
		}
		if !corner {
			t.Errorf("%v is at no corner of the cage", color)
		}
	}
	if n := len(SD.Cage(1)); n != 72 {
		t.Errorf("the cage has %d numbers, not 12 edges", n)
	}
}

func TestWaveformCloudStandsWithAStillPicture(t *testing.T) {
	var c Cloud
	f := pattern(testpattern.BarsSMPTE, 160, 120)
	for range 80 {
		c.ReadWaveform(f, Settings{}, ShapeTime, 1./30)
	}
	was := append([]float32(nil), c.Points...)
	c.ReadWaveform(f, Settings{}, ShapeTime, 1./30)
	if len(was) != len(c.Points) || len(was) == 0 {
		t.Fatalf("%d points, then %d", len(was), len(c.Points))
	}
	for i, x := range was {
		if x != c.Points[i] {
			t.Fatal("a still picture's waveforms move")
		}
	}
}

func TestReadingAndPaintingMakeNoGarbage(t *testing.T) {
	var s Scopes
	var c Cloud
	f := pattern(testpattern.Hues, 640, 360)
	var a, b []byte
	frame := func() {
		for show := range ShowCount {
			s.Read(f, Settings{Show: show, Gain: 2})
			a, b = s.PaintWaveform(a, Look{Beam: 1}), s.PaintVector(b, Look{Beam: 1, Tinted: true})
		}
		c.ReadColors(f, Settings{}, 1)
		for shape := range ShapeCount {
			c.ReadWaveform(f, Settings{}, shape, 0.1)
		}
	}
	for range 30 {
		frame()
	}
	if n := testing.AllocsPerRun(5, frame); n > 0 {
		t.Errorf("%v allocations a frame", n)
	}
}

// photo is a picture of many colors that neighbors share, as a film's are.
func photo(w, h int) *videoin.Frame {
	f := &videoin.Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	x := uint32(1)
	for i := range w * h {
		px, py := float64(i%w)/float64(w), float64(i/w)/float64(h)
		x = x*1664525 + 1013904223
		for c := range 3 {
			f.Pix[4*i+c] = byte(110 + 60*math.Sin(7*px+3*py+float64(c)) + 50*math.Sin(23*py*px+float64(2*c)) + float64(x>>(24+c)&15))
		}
		f.Pix[4*i+3] = 255
	}
	return f
}

func BenchmarkFrame(b *testing.B) {
	for _, size := range [][2]int{{256, 192}, {640, 480}, {1280, 720}} {
		f := photo(size[0], size[1])
		for show, name := range []string{"luma", "parade", "overlay"} {
			b.Run(videoSize(size)+"/"+name, func(b *testing.B) {
				var s Scopes
				var p, q []byte
				for b.Loop() {
					s.Read(f, Settings{Show: Show(show)})
					p = s.PaintWaveform(p, Look{Beam: 1, Color: [3]byte{90, 255, 130}})
					q = s.PaintVector(q, Look{Beam: 1, Tinted: true})
				}
			})
		}
		b.Run(videoSize(size)+"/read", func(b *testing.B) {
			var s Scopes
			for b.Loop() {
				s.Read(f, Settings{})
			}
		})
	}
}

func videoSize(s [2]int) string {
	return map[int]string{256: "256x192", 640: "640x480", 1280: "1280x720"}[s[0]]
}

func BenchmarkCloud(b *testing.B) {
	f := photo(640, 480)
	for shape, name := range []string{"lines", "parade", "time", "colors"} {
		b.Run(name, func(b *testing.B) {
			var c Cloud
			for b.Loop() {
				if shape == int(ShapeCount) {
					c.ReadColors(f, Settings{}, 1)
				} else {
					c.ReadWaveform(f, Settings{}, Shape(shape), 0.034)
				}
			}
			b.ReportMetric(float64(len(c.Lights)), "points")
		})
	}
}

func TestWaysAreFaintLinesFromBarToBar(t *testing.T) {
	var c Cloud
	c.ReadColors(pattern(testpattern.Bars100, 640, 480), Settings{}, 1)
	if len(c.Lights) < 7*waySteps {
		t.Fatalf("%d points for eight bars and the ways between", len(c.Lights))
	}
	var bars, ways float32
	for i, color := range c.Colors {
		if min(color[0], 1-color[0])+min(color[1], 1-color[1])+min(color[2], 1-color[2]) < 0.03 {
			bars = max(bars, c.Lights[i])
		} else {
			ways = max(ways, c.Lights[i])
		}
	}
	if ways < 0.02 || ways > bars*0.6 {
		t.Errorf("the ways are up to %.2f bright and the bars %.2f", ways, bars)
	}
}

func TestVectorscopeHasTheColorOfItsPlace(t *testing.T) {
	var s Scopes
	s.Read(filled(40, 30, 255, 0, 0), Settings{})
	x, y := cellOf(SD.VectorAt(1, 0, 0))
	at := 4 * (y*VectorSize + x)
	if p := s.PaintVector(nil, Look{Beam: 1, Tinted: true})[at:]; p[0] < 250 || p[1] > 60 || p[2] > 60 {
		t.Errorf("red is %v", p[:3])
	}
	if p := s.PaintVector(nil, Look{Beam: 0.01, Color: [3]byte{0, 200, 0}})[at:]; p[0] != 0 || p[1] < 60 || p[1] > 200 {
		t.Errorf("a weak green beam is %v", p[:3])
	}
	if p := s.PaintVector(nil, Look{})[at:]; p[0]|p[1]|p[2] != 0 {
		t.Errorf("no beam is %v", p[:3])
	}
}

func TestScriptHasTheSameSizes(t *testing.T) {
	want := fmt.Sprintf("const waveWide = %d, waveHigh = %d, side = %d, paradeWide = %d, samplesMost = %d;", WaveformWide, WaveformHigh, VectorSize, paradeWide, samplesMost)
	if !strings.Contains(Script, want) {
		t.Errorf("the script has not %q", want)
	}
	set := Settings{HD: true, Line: 7, Gain: 2}
	step := set.Step(Look{Beam: 0.5}, Look{Beam: 2, Tinted: true})
	if step[1] != 7 || step[12] != 1 || step[3] != 0.5 || step[15] != 2 || step[16] != 1 || math.Abs(float64(step[2])-2*VectorSize/1.4) > 1e-3 {
		t.Errorf("a step is %v", step)
	}
}

// TestKnobsMoveTheTraces has gain, position and turn put a color where they say, on
// either way of counting, and what leaves the screen be left out.
func TestKnobsMoveTheTraces(t *testing.T) {
	top := func(s *Scopes) int {
		for i, n := range s.wave[0][:WaveformWide*WaveformHigh] {
			if n > 0 {
				return i / WaveformWide
			}
		}
		return -1
	}
	row := func(level float64) int { return int(math.Floor((levelTop - 255*level) / levelsRow)) }
	f := filled(64, 48, 51, 51, 51) // 20%
	for _, show := range []Show{ShowLuma, ShowParade, ShowOverlay} {
		var s Scopes
		for _, c := range []struct{ gain, position, at float64 }{{0, 0, 0.2}, {2, 0, 0.4}, {0.5, 0, 0.1}, {5, -0.5, 0.5}, {1, 0.7, 0.9}} {
			s.Read(f, Settings{Show: show, WaveGain: c.gain, WavePosition: c.position})
			if got, want := top(&s), row(c.at); got < want-1 || got > want+1 {
				t.Errorf("show %d: 20%% at gain %v and position %v is in row %d, not %d", show, c.gain, c.position, got, want)
			}
		}
		for _, off := range []Settings{{WaveGain: 5, WavePosition: 1}, {WaveGain: 0.1, WavePosition: -1}} {
			off.Show = show
			s.Read(f, off)
			if top(&s) != -1 {
				t.Errorf("show %d: what is off the screen is in row %d", show, top(&s))
			}
		}
	}
	red := filled(64, 48, 255, 0, 0)
	x, y := SD.VectorAt(1, 0, 0)
	for _, turn := range []float64{0, 90, -45, 180} {
		var s Scopes
		s.Read(red, Settings{Turn: turn, Gain: 0.8})
		sin, cos := math.Sincos(turn * math.Pi / 180)
		cx, cy := cellOf(0.8*(x*cos-y*sin), 0.8*(x*sin+y*cos))
		var near uint32
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				near += s.vector[(cy+dy)*VectorSize+cx+dx]
			}
		}
		if near == 0 {
			t.Errorf("red turned by %v is not at %d, %d", turn, cx, cy)
		}
		if p := s.PaintVector(nil, Look{Beam: 1, Tinted: true})[4*(cy*VectorSize+cx):]; p[0] < 200 || p[1] > 90 || p[2] > 90 {
			t.Errorf("red turned by %v is tinted %v", turn, p[:3])
		}
	}
}

// TestOlderWaveformsAreFewerAndDimmer has a still picture's depth not be a plain block.
func TestOlderWaveformsAreFewerAndDimmer(t *testing.T) {
	var c Cloud
	f := photo(160, 120)
	for range 80 {
		c.ReadWaveform(f, Settings{}, ShapeTime, 1./30)
	}
	points, light := map[float32]int{}, map[float32]float32{}
	for i, l := range c.Lights {
		z := c.Points[3*i+2]
		points[z]++
		light[z] = max(light[z], l)
	}
	if len(points) != timeSheets {
		t.Fatalf("%d sheets", len(points))
	}
	if points[-1]*3 > points[1] || light[-1] > 0.3*light[1] {
		t.Errorf("the oldest has %d points as bright as %v, and the newest %d and %v", points[-1], light[-1], points[1], light[1])
	}
	wide := testpattern.Draw(testpattern.Ramp, 0, 640, 100, nil)
	for shape := range ShapeCount {
		c = Cloud{}
		c.ReadWaveform(wide, Settings{}, shape, 0)
		for i := 0; i < len(c.Points); i += 3 {
			if x := c.Points[i]; x < -WaveformHalfWide || x > WaveformHalfWide {
				t.Fatalf("shape %d: a wide picture's waveform goes to %v", shape, x)
			}
		}
	}
}
