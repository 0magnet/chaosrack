package videochain

import (
	"math"
	"slices"
	"testing"
)

const testW, testH = 96, 54

// testPicture is a red disk on green with a white bar, at moved pixels across.
func testPicture(moved int) []byte {
	pix := make([]byte, 4*testW*testH)
	for y := range testH {
		for x := range testW {
			c := [3]byte{20, 160, 40}
			if dx, dy := x-30-moved, y-27; dx*dx+dy*dy < 150 {
				c = [3]byte{220, 30, 40}
			}
			if x > 70 && x < 76 {
				c = [3]byte{250, 250, 250}
			}
			copy(pix[4*(y*testW+x):], c[:])
			pix[4*(y*testW+x)+3] = 255
		}
	}
	return pix
}

func set(pairs ...float64) *Settings {
	s := &Settings{}
	s.Knobs[FeedbackGain], s.Knobs[TrailsTime], s.Knobs[EdgesGain], s.Knobs[MirrorFold], s.Knobs[KeyWide] = 0.9, 0.5, 2, 1, 0.35
	for i := 0; i+1 < len(pairs); i += 2 {
		s.Knobs[int(pairs[i])] = pairs[i+1]
	}
	return s
}

func at(pix []byte, x, y int) [4]byte { return [4]byte(pix[4*(y*testW+x) : 4*(y*testW+x)+4]) }

func brightness(pix []byte) (sum float64) {
	for i := 0; i < len(pix); i += 4 {
		sum += lumaR*float64(pix[i]) + lumaG*float64(pix[i+1]) + lumaB*float64(pix[i+2])
	}
	return sum / float64(len(pix)/4) / 255
}

func apart(a, b []byte) (most int) {
	for i := range a {
		most = max(most, int(a[i])-int(b[i]), int(b[i])-int(a[i]))
	}
	return most
}

func TestNothingOnLeavesThePicture(t *testing.T) {
	var c Chain
	s, pix := set(), testPicture(0)
	if s.Up() {
		t.Fatal("the effects are on as they open")
	}
	if d := apart(c.Next(pix, testW, testH, s.Step(1./30, testW, testH), true), pix); d != 0 {
		t.Errorf("the picture is %d of 255 off", d)
	}
}

func TestMirrorAndKaleidoscope(t *testing.T) {
	var c Chain
	out := c.Next(testPicture(0), testW, testH, set(MirrorOn, 1).Step(0, testW, testH), true)
	for y := range testH {
		for x := range testW / 2 {
			if a, b := at(out, x, y), at(out, testW-1-x, y); apart(a[:], b[:]) > 1 {
				t.Fatalf("left and right differ at %d, %d: %v and %v", x, y, a, b)
			}
		}
	}
	// With four mirrors a square's quarter turn is the same picture.
	const n = 64
	pix := make([]byte, 4*n*n)
	for i := range pix {
		pix[i] = byte(i * i / 7 % 256)
	}
	out = c.Next(pix, n, n, set(MirrorOn, 1, MirrorFold, 4).Step(0, n, n), true)
	for y := range n {
		for x := range n {
			a, b := out[4*(y*n+x):], out[4*(x*n+n-1-y):]
			if apart(a[:4], b[:4]) > 3 {
				t.Fatalf("a quarter turn differs at %d, %d: %v and %v", x, y, a[:4], b[:4])
			}
		}
	}
}

func TestKeyTakesItsColorOut(t *testing.T) {
	var c Chain
	out := c.Next(testPicture(0), testW, testH, set(KeyOn, 1, KeyHue, 120).Step(0, testW, testH), true)
	if green := at(out, 5, 5); green != [4]byte{} {
		t.Errorf("the green is left as %v", green)
	}
	if red := at(out, 30, 27); red != [4]byte{220, 30, 40, 255} {
		t.Errorf("the red is %v", red)
	}
	if white := at(out, 73, 27); white != [4]byte{250, 250, 250, 255} {
		t.Errorf("the white is %v", white)
	}
}

func TestColorTurnsAsBrightAsItWas(t *testing.T) {
	var c Chain
	pix := testPicture(0)
	for hue := -180.0; hue <= 180; hue += 30 {
		out := c.Next(pix, testW, testH, set(ColorOn, 1, ColorHue, hue).Step(0, testW, testH), true)
		if a, b := brightness(pix), brightness(out); math.Abs(a-b) > 0.004 {
			t.Errorf("turned %g°, the brightness goes from %g to %g", hue, a, b)
		}
		if white := at(out, 73, 27); apart(white[:], []byte{250, 250, 250, 255}) > 1 {
			t.Errorf("turned %g°, white is %v", hue, white)
		}
	}
	red := at(c.Next(pix, testW, testH, set(ColorOn, 1, ColorHue, 120).Step(0, testW, testH), true), 30, 27)
	if red[1] <= red[0] || red[1] <= red[2] {
		t.Errorf("red turned 120° is %v, not green", red)
	}
}

func TestEdgesAreAtTheEdges(t *testing.T) {
	var c Chain
	out := c.Next(testPicture(0), testW, testH, set(EdgesOn, 1).Step(0, testW, testH), true)
	if flat := at(out, 5, 5); flat != [4]byte{0, 0, 0, 255} {
		t.Errorf("where nothing changes it is %v", flat)
	}
	if edge := at(out, 71, 27); edge[0] < 200 {
		t.Errorf("the white bar's edge is %v", edge)
	}
}

// Every effect on and turned up, on a moving picture for a minute: no brighter
// than the picture gets, and no color where there is no number.
func TestItNeverRunsAway(t *testing.T) {
	loud := set(FeedbackOn, 1, FeedbackGain, 0.98, FeedbackZoom, 1, FeedbackTurn, 90, FeedbackHue, 360, TrailsOn, 1, TrailsTime, 5, TrailsHue, -300)
	for name, s := range map[string]*Settings{
		"feedback and trails": loud,
		"all":                 set(MirrorOn, 1, MirrorFold, 6, KeyOn, 1, KeyHue, 120, ColorOn, 1, ColorHue, 90, ColorSplit, 1, EdgesOn, 1, EdgesMix, 1, FeedbackOn, 1, FeedbackGain, 0.98, FeedbackHue, 360, TrailsOn, 1, TrailsTime, 5),
	} {
		var c Chain
		early := 0.0
		for i := range 1800 {
			out := c.Next(testPicture(i%60), testW, testH, s.Step(1./30, testW, testH), true)
			switch b := brightness(out); i {
			case 300:
				early = b
			case 1799:
				if b > early*1.1+0.02 || b > 0.9 {
					t.Errorf("%s: it goes from %.3f bright to %.3f", name, early, b)
				}
			}
		}
		for _, x := range c.kept[0] {
			if !(x >= -1e-4 && x <= 1.0001) {
				t.Fatalf("%s: a pixel is %g", name, x)
			}
		}
	}
}

// Of a picture that is gone nothing is left, and soon.
func TestItDiesOut(t *testing.T) {
	var c Chain
	s := set(FeedbackOn, 1, FeedbackGain, 0.95, FeedbackZoom, 0.2, TrailsOn, 1, TrailsTime, 0.5, TrailsHue, 60)
	for i := range 60 {
		c.Next(testPicture(i), testW, testH, s.Step(1./30, testW, testH), true)
	}
	black := make([]byte, 4*testW*testH)
	var out []byte
	for range 300 {
		out = c.Next(black, testW, testH, s.Step(1./30, testW, testH), true)
	}
	if b := brightness(out); b != 0 {
		t.Errorf("ten seconds later it is still %g bright", b)
	}
}

func TestItGoesByTimeAndNotByPictures(t *testing.T) {
	s := set(FeedbackOn, 1, FeedbackZoom, 1, FeedbackTurn, 30, TrailsOn, 1)
	after := func(rate int) []byte {
		var c Chain
		c.Next(testPicture(0), testW, testH, s.Step(1, testW, testH), true)
		black := make([]byte, 4*testW*testH)
		var out []byte
		for range rate / 2 {
			out = c.Next(black, testW, testH, s.Step(1/float64(rate), testW, testH), true)
		}
		return out
	}
	slow, fast := brightness(after(30)), brightness(after(60))
	if slow < 0.02 || math.Abs(slow-fast) > 0.15*slow {
		t.Errorf("half a second on it is %.4f bright at 30 pictures a second and %.4f at 60", slow, fast)
	}
}

func TestPausedItStands(t *testing.T) {
	var c Chain
	s := set(FeedbackOn, 1, FeedbackZoom, 2, TrailsOn, 1)
	var out []byte
	for i := range 20 {
		out = c.Next(testPicture(i), testW, testH, s.Step(1./30, testW, testH), true)
	}
	for range 10 {
		if d := apart(c.Next(testPicture(19), testW, testH, s.Step(1./30, testW, testH), false), out); d != 0 {
			t.Fatalf("it moves by %d while it is paused", d)
		}
	}
}

func TestSeconds(t *testing.T) {
	var s Seconds
	for i, want := range []struct {
		place, seconds float64
		another        bool
	}{{5, secondsFirst, true}, {5, 0, false}, {5.04, 0.04, true}, {60, secondsFirst, true}, {2, secondsFirst, true}} {
		if got, another := s.Next(want.place); math.Abs(got-want.seconds) > 1e-9 || another != want.another {
			t.Errorf("%d: %g, %v, want %g, %v", i, got, another, want.seconds, want.another)
		}
	}
}

func BenchmarkChain(b *testing.B) {
	const w, h = 640, 480
	pix := make([]byte, 4*w*h)
	for i := range pix {
		pix[i] = byte(i / 5 % 256)
	}
	mirror, key := []float64{MirrorOn, 1, MirrorFold, 6}, []float64{KeyOn, 1, KeyHue, 120}
	color, edges := []float64{ColorOn, 1, ColorHue, 90, ColorSplit, 0.3}, []float64{EdgesOn, 1, EdgesMix, 1}
	feedback := []float64{FeedbackOn, 1, FeedbackZoom, 1, FeedbackHue, 90}
	trails := []float64{TrailsOn, 1, TrailsHue, 90}
	for _, one := range []struct {
		name  string
		knobs []float64
	}{
		{"mirror", mirror}, {"key", key}, {"color", color}, {"edges", edges}, {"feedback", feedback}, {"trails", trails},
		{"all", slices.Concat(mirror, key, color, edges, feedback, trails)},
	} {
		b.Run(one.name, func(b *testing.B) {
			var c Chain
			s := set(one.knobs...)
			for b.Loop() {
				c.Next(pix, w, h, s.Step(1./30, w, h), true)
			}
		})
	}
}

// The feedback and the trail go on over a still picture until they stand, and
// StillSeconds is long enough for that at any setting.
func TestAStillPicturesFeedbackGrowsAndComesToRest(t *testing.T) {
	const fps = 30
	pix := testPicture(0)
	for name, s := range map[string]*Settings{
		"as it opens":     set(FeedbackOn, 1, FeedbackGain, 0.93, FeedbackZoom, 1, FeedbackTurn, 15),
		"turned up":       set(FeedbackOn, 1, FeedbackGain, 0.98, FeedbackZoom, 0.4, FeedbackTurn, 90, FeedbackHue, 200),
		"with long trail": set(FeedbackOn, 1, FeedbackGain, 0.9, FeedbackZoom, 1, TrailsOn, 1, TrailsTime, 2, TrailsHue, 40),
	} {
		var c Chain
		step := s.Step(1./fps, testW, testH)
		first := c.Next(pix, testW, testH, step, true)
		for range int(s.StillSeconds() * fps) {
			c.Next(pix, testW, testH, step, true)
		}
		rested := c.Next(pix, testW, testH, step, true)
		if d := apart(first, rested); d < 40 {
			t.Errorf("%s: the still picture's feedback stands still from the first, %d of 255", name, d)
		}
		for range 2 * fps {
			c.Next(pix, testW, testH, step, true)
		}
		if d := apart(rested, c.Next(pix, testW, testH, step, true)); d > 2 {
			t.Errorf("%s: after %.1f s it still moves by %d of 255", name, s.StillSeconds(), d)
		}
	}
	if s := set(EdgesOn, 1); s.StillSeconds() > 0.2 {
		t.Errorf("with nothing to remember it runs for %g s", s.StillSeconds())
	}
}
