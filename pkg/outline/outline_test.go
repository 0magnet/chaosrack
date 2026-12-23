package outline

import (
	"math"
	"math/cmplx"
	"strings"
	"testing"
)

func circle(n int) []Point {
	out := make([]Point, n)
	for i := range out {
		s, c := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		out[i] = Point{c, s, 0}
	}
	return out
}

var square = []Point{{1, 1, 0}, {-1, 1, 0}, {-1, -1, 0}, {1, -1, 0}}

func TestACircleIsOnePureTone(t *testing.T) {
	c := CycleSampled(circle(400))
	l := c.Loudness()
	m := l.Mix(Facing)
	for i := range 100 {
		at := float64(i) / 100
		x, y := m.Of(c.At(at))
		if s, cs := math.Sincos(2 * math.Pi * at); math.Abs(x-cs) > 1e-9 || math.Abs(y-s) > 1e-9 {
			t.Fatalf("at %v the circle is at %v, %v", at, x, y)
		}
	}
}

// Gone round at an even speed, a square's left is flat, down, flat and up, a
// trapezoid, whose series has the odd harmonics alone, falling as 1/k².
func TestASquareHasATrapezoidsHarmonics(t *testing.T) {
	c, ok := CyclePolygon(square)
	if !ok {
		t.Fatal("no cycle")
	}
	first := cmplx.Abs(c.Harmonics[0][0])
	if want := 8 * math.Sqrt2 / (math.Pi * math.Pi); math.Abs(first-want) > 1e-9 {
		t.Errorf("the first harmonic is %v, want %v", first, want)
	}
	for k := 1; k <= 31; k++ {
		want := 0.0
		if k%2 == 1 {
			want = 1 / float64(k*k)
		}
		for axis := range 2 {
			if got := cmplx.Abs(c.Harmonics[k-1][axis]) / first; math.Abs(got-want) > 1e-9 {
				t.Errorf("harmonic %d on axis %d is %v of the first, want %v", k, axis, got, want)
			}
		}
	}
	for i := range 4 {
		p, q := c.At(float64(i)/4), square[i]
		if distance(p, q) > 0.01 {
			t.Errorf("corner %d is at %v, want %v", i, p, q)
		}
	}
}

func turnZ(deg float64) [3][3]float64 {
	s, c := math.Sincos(deg * math.Pi / 180)
	return [3][3]float64{{c, -s, 0}, {s, c, 0}, {0, 0, 1}}
}

func TestAQuarterTurnSwapsTheSides(t *testing.T) {
	c := CycleSampled([]Point{{2, 0, 0}, {1, 1, 1}, {0, 0.5, 0}, {-1, 0.2, 1}, {-2, -1, 0}, {0, -0.3, 2}, {1, 0, 0}})
	l := c.Loudness()
	before, after := l.Mix(Facing), l.Mix(turnZ(90))
	for i := range 50 {
		p := c.At(float64(i) / 50)
		x0, y0 := before.Of(p)
		x1, y1 := after.Of(p)
		if math.Abs(x1+y0) > 1e-9 || math.Abs(y1-x0) > 1e-9 {
			t.Fatalf("turned, %v, %v became %v, %v", x0, y0, x1, y1)
		}
	}
}

func TestRouteGoesAlongEveryLine(t *testing.T) {
	cube := []Point{{0, 0, 0}, {1, 0, 0}, {1, 1, 0}, {0, 1, 0}, {0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 1}}
	edges := []uint16{0, 1, 1, 2, 2, 3, 3, 0, 4, 5, 5, 6, 6, 7, 7, 4, 0, 4, 1, 5, 2, 6, 3, 7}
	walk, err := Route(cube, edges)
	if err != nil {
		t.Fatal(err)
	}
	// Eight corners of three lines each: four lines are gone along twice.
	if len(walk) != 16 {
		t.Errorf("the walk is %d lines, want 16", len(walk))
	}
	gone := map[[2]Point]bool{}
	for i, p := range walk {
		q := walk[(i+1)%len(walk)]
		if math.Abs(distance(p, q)-1) > 1e-9 {
			t.Errorf("step %d is no line of the cube", i)
		}
		gone[[2]Point{p, q}], gone[[2]Point{q, p}] = true, true
	}
	if len(gone) != 24 {
		t.Errorf("%d of 12 lines gone along", len(gone)/2)
	}
	if _, err := Route(append(cube, Point{5, 5, 5}, Point{6, 5, 5}), append(edges, 8, 9)); err == nil || !strings.Contains(err.Error(), "2 separate pieces") {
		t.Errorf("two pieces give %v", err)
	}
	if _, err := Route(cube, nil); err == nil {
		t.Error("no lines are played")
	}
}

func TestAFrozenOutlineReadsBack(t *testing.T) {
	c, _ := CyclePolygon([]Point{{1, 0, 0}, {0, 1, 0.5}, {-1, 0, 0}, {0, -1, -0.5}, {0.5, 0.2, 0}})
	s := c.Encode()
	t.Logf("%d letters: %s", len(s), s)
	if len(s) > CodeLettersMost {
		t.Errorf("%d letters, more than %d", len(s), CodeLettersMost)
	}
	back, err := Decode(s)
	if err != nil {
		t.Fatal(err)
	}
	a, b := c.Loudness(), back.Loudness()
	ma, mb := a.Mix(Facing), b.Mix(Facing)
	worst := 0.0
	for i := range 200 {
		x0, y0 := ma.Of(c.At(float64(i) / 200))
		x1, y1 := mb.Of(back.At(float64(i) / 200))
		worst = max(worst, math.Hypot(x0-x1, y0-y1))
	}
	if worst > 0.03 {
		t.Errorf("read back it is %v off", worst)
	}
	if again := back.Encode(); again != s {
		t.Errorf("read back it is written %q", again)
	}
	for _, bad := range []string{"", "x", "1.", "1.3", "1.3AB!", s[:len(s)-1], "1.2AAB", "1.3" + strings.Repeat("_", 300)} {
		if _, err := Decode(bad); err == nil {
			t.Errorf("%q reads", bad)
		}
	}
}

// chordHeard is notes on the axes as the embeddings draw them: each a sum of
// delayed sines.
func chordHeard(rate float64, n int, hz ...float64) []Point {
	out := make([]Point, n)
	for i := range out {
		at := float64(i) / rate
		for k, f := range hz {
			for a := range 3 {
				out[i][a] += math.Sin(2*math.Pi*f*(at-0.0007*float64(a)) + float64(k))
			}
		}
	}
	return out
}

func TestAFrozenChordIsItsNotes(t *testing.T) {
	const rate = 48000
	c4 := 261.6256
	et := func(semitones float64) float64 { return c4 * math.Pow(2, semitones/12) }
	for _, k := range []struct {
		name     string
		hz       []float64
		want     string
		note     int
		centsMin float64
		centsMax float64
	}{
		{"one note", []float64{c4}, "1", 1, 0, 0.1},
		{"an exact major", []float64{c4, c4 * 5 / 4, c4 * 3 / 2}, "4-5-6", 4, 0, 0.1},
		{"a tempered major", []float64{c4, et(4), et(7)}, "4-5-6", 4, 5, 16},
		{"an exact minor", []float64{c4, c4 * 6 / 5, c4 * 3 / 2}, "10-12-15", 10, 0, 0.1},
		{"an octave", []float64{c4, 2 * c4}, "1-2", 1, 0, 0.1},
	} {
		c, closing, err := Heard(chordHeard(rate, 14400, k.hz...), rate)
		if err != nil {
			t.Errorf("%s: %v", k.name, err)
			continue
		}
		t.Logf("%s: %s, %.2f ms, %.1f cents, %d letters", k.name, c.Name(), 1000*closing.Seconds, closing.Cents, len(c.Encode()))
		if c.Name() != k.want || c.Note != k.note {
			t.Errorf("%s is %s with the key on %d, want %s on %d", k.name, c.Name(), c.Note, k.want, k.note)
		}
		if closing.Cents < k.centsMin || closing.Cents > k.centsMax {
			t.Errorf("%s was moved %.2f cents, want %v to %v", k.name, closing.Cents, k.centsMin, k.centsMax)
		}
	}
}

// A page's tap now and then skips a render quantum and has the next one
// silent. Wherever that falls, the frozen chord has its three notes.
func TestAGapInTheSoundLosesNoNote(t *testing.T) {
	const rate, quantum = 48000, 128
	c4 := 130.8128
	whole := chordHeard(rate, 14400+quantum, c4, c4*math.Pow(2, 4./12), c4*math.Pow(2, 7./12))
	for at := 300; at < 14000; at += 700 {
		x := append(append([]Point{}, whole[:at]...), whole[at+quantum:]...)
		clear(x[min(at+quantum, len(x)):min(at+2*quantum, len(x))])
		c, _, err := Heard(x, rate)
		if err != nil {
			t.Errorf("a gap at %d: %v", at, err)
			continue
		}
		if c.Name() != "4-5-6" || c.Note != 4 {
			t.Errorf("a gap at %d gives %s with the key on %d", at, c.Name(), c.Note)
		}
		each, _ := c.strengths()
		if a, b := each[3], each[5]; math.Abs(a/b-1) > 0.3 || math.Abs(each[4]/a-1) > 0.3 {
			t.Errorf("a gap at %d leaves the notes at %.2f, %.2f and %.2f", at, a, each[4], b)
		}
	}
}

func TestNoiseAndSilenceAreNoOutline(t *testing.T) {
	if _, _, err := Heard(make([]Point, 14400), 48000); err != ErrHeardSilent {
		t.Errorf("silence gives %v", err)
	}
	noise, seed := make([]Point, 14400), uint32(1)
	for i := range noise {
		for a := range 3 {
			seed ^= seed << 13
			seed ^= seed >> 17
			seed ^= seed << 5
			noise[i][a] = float64(seed)/math.MaxUint32 - 0.5
		}
	}
	if _, _, err := Heard(noise, 48000); err != ErrHeardOpen {
		t.Errorf("noise gives %v", err)
	}
}
