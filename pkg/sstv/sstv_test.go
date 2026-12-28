package sstv

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const testRate = 48000

// testPicture has bars, a ramp, a circle and fine stripes.
func testPicture(wide, high int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, wide, high))
	bars := [8][3]byte{{230, 230, 230}, {220, 220, 20}, {20, 220, 220}, {20, 220, 20}, {220, 20, 220}, {220, 20, 20}, {20, 20, 220}, {20, 20, 20}}
	for y := range high {
		for x := range wide {
			c := bars[8*x/wide]
			switch v := float64(y) / float64(high); {
			case v > 0.85:
				g := byte(255 * x / wide) //nolint:gosec // at most 255
				c = [3]byte{g, g, g}
			case v > 0.5:
				u, w := float64(x)/float64(wide)-0.5, (v-0.67)*float64(high)/float64(wide)
				d := math.Hypot(u, w)
				c = [3]byte{byte(120 + 100*math.Cos(40*d)), byte(120 + 80*math.Sin(8*u)), byte(200 - 300*math.Abs(w))}
			}
			copy(m.Pix[m.PixOffset(x, y):], []byte{c[0], c[1], c[2], 255})
		}
	}
	return m
}

// sent is the sound of one picture in mode m played at speed, and a second after it.
func sent(m *Mode, speed float64) []float32 {
	s := Sender{Take: testPicture}
	s.Start(m)
	out := make([]float32, int((m.Seconds()/speed+0.5)*testRate))
	s.Next(out, speed/testRate)
	return append(out, make([]float32, testRate/2)...)
}

func noisy(sound []float32, amount float64) []float32 {
	rnd := rand.New(rand.NewSource(1)) //nolint:gosec // the same noise each time
	out := make([]float32, len(sound))
	for i, x := range sound {
		out[i] = x + float32(amount*rnd.NormFloat64())
	}
	return out
}

// hear gives r the sound a frame at a time.
func hear(r *Receiver, sound []float32) {
	for len(sound) > 0 {
		n := min(800, len(sound))
		r.Hear(sound[:n], testRate)
		sound = sound[n:]
	}
}

// apart is the mean difference of two pictures' colors, or brightness where gray.
func apart(a, b *image.RGBA, gray bool) float64 {
	if a == nil || a.Rect != b.Rect {
		return math.Inf(1)
	}
	sum, n := 0.0, 0
	for i := 0; i < len(a.Pix); i += 4 {
		p, q := a.Pix[i:], b.Pix[i:]
		if gray {
			sum += math.Abs(float64(p[0]) - luma(float64(q[0]), float64(q[1]), float64(q[2])))
			n++
			continue
		}
		for c := range 3 {
			sum += math.Abs(float64(p[c]) - float64(q[c]))
			n++
		}
	}
	return sum / float64(n)
}

func save(t *testing.T, name string, m *image.RGBA) {
	dir := os.Getenv("SSTV_PICTURES")
	if dir == "" || m == nil {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png")) //nolint:gosec // where the tester says
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck // a picture to look at
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
}

func TestEveryModeComesBack(t *testing.T) {
	for _, m := range Modes {
		t.Run(m.Key, func(t *testing.T) {
			t.Parallel()
			var r Receiver
			hear(&r, sent(m, 1))
			pix, _ := r.Picture()
			save(t, "clean-"+m.Key, pix)
			if r.Mode() != m {
				t.Fatalf("taken for %+v", r.Mode())
			}
			if _, on := r.Receiving(); on {
				t.Error("the picture has not ended")
			}
			off := apart(pix, testPicture(m.Wide, m.High), m.coding == codingGray)
			t.Logf("%s: %.2f apart, %.1f s", m.Key, off, m.Seconds())
			if off > 9 {
				t.Errorf("%.1f apart", off)
			}
		})
	}
}

// The numbers of the modes add up to the transmission times in the paper.
func TestSeconds(t *testing.T) {
	for key, want := range map[string]float64{
		"scottie1": 109.6, "scottie2": 71.1, "scottiedx": 268.9, "martin1": 114.3, "martin2": 58.06, "robot36": 36, "robot72": 72,
		"pd50": 49.7, "pd90": 90, "pd120": 126.1, "pd160": 160.9, "pd180": 187.1,
	} {
		if got := ModeOf(key).Seconds() - headerLong; math.Abs(got-want) > 0.1 {
			t.Errorf("%s takes %.2f s, not %.2f", key, got, want)
		}
	}
}

func TestReception(t *testing.T) {
	for _, c := range []struct {
		name, mode string
		speed      float64
		noise      float64
		from       float64 // seconds cut off at the front
		shift      float64
		set        func(*Receiver)
		most       float64
	}{
		{name: "noise", mode: "martin1", speed: 1, noise: 0.3, most: 25},
		{name: "much-noise", mode: "robot36", speed: 1, noise: 1, most: 70},
		{name: "fast", mode: "martin2", speed: 1.01, most: 12},
		{name: "slow", mode: "scottie1", speed: 0.985, most: 12},
		{name: "faster", mode: "robot36", speed: 1.05, most: 60},
		{name: "no-header", mode: "scottie2", speed: 1, from: headerLong - 0.1, most: 12},
		{name: "no-header-36", mode: "robot36", speed: 1, from: headerLong - 0.1, most: 12},
		{name: "no-header-pd", mode: "pd90", speed: 1, from: headerLong - 0.1, most: 12},
		{name: "no-header-m1", mode: "martin1", speed: 1, from: headerLong - 0.1, most: 12},
		{name: "forced", mode: "robot8", speed: 1, set: func(r *Receiver) { r.Forced = ModeOf("robot8") }, most: 12},
		{name: "forced-no-header", mode: "robot8", speed: 1, from: headerLong - 0.05, set: func(r *Receiver) { r.Forced = ModeOf("robot8") }, most: 60},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			m := ModeOf(c.mode)
			sound := sent(m, c.speed)[int(c.from*testRate):]
			if c.noise > 0 {
				sound = noisy(sound, c.noise)
			}
			var r Receiver
			if c.set != nil {
				c.set(&r)
			}
			hear(&r, sound)
			pix, _ := r.Picture()
			save(t, c.name, pix)
			if r.Mode() != m {
				t.Fatalf("taken for %+v", r.Mode())
			}
			off := apart(pix, testPicture(m.Wide, m.High), m.coding == codingGray)
			t.Logf("%s: %.2f apart", c.name, off)
			if off > c.most {
				t.Errorf("%.1f apart", off)
			}
		})
	}
}

// A receiver on its own clock draws a tape that runs fast leaning, and one that
// follows the pulses upright.
func TestFreeLeans(t *testing.T) {
	m := ModeOf("martin2")
	sound := sent(m, 1.004)
	var held, free Receiver
	free.Free = true
	hear(&held, sound)
	hear(&free, sound)
	a, _ := held.Picture()
	b, _ := free.Picture()
	save(t, "leaning", b)
	want := testPicture(m.Wide, m.High)
	if x, y := apart(a, want, false), apart(b, want, false); y < 3*x {
		t.Errorf("held is %.1f apart and free %.1f", x, y)
	}
}

func TestNothingOfNoise(t *testing.T) {
	var r Receiver
	hear(&r, noisy(make([]float32, 60*testRate), 0.3))
	if pix, _ := r.Picture(); pix != nil {
		t.Errorf("a picture in %s of noise alone", r.Mode().Name)
	}
	hear(&r, make([]float32, testRate))
}

// TestRecordings draws the 48000 Hz mono float sounds in SSTV_RECORDINGS, which are
// not here since not all may be passed on.
func TestRecordings(t *testing.T) {
	names, err := filepath.Glob(filepath.Join(os.Getenv("SSTV_RECORDINGS"), "*.f32"))
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SSTV_RECORDINGS") == "" {
		t.Skip("no SSTV_RECORDINGS")
	}
	for _, name := range names {
		b, err := os.ReadFile(name) //nolint:gosec // where the tester says
		if err != nil {
			t.Fatal(err)
		}
		sound := make([]float32, len(b)/4)
		for i := range sound {
			sound[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
		}
		var r Receiver
		began := time.Now()
		hear(&r, sound)
		took := time.Since(began)
		pix, _ := r.Picture()
		base := filepath.Base(name)
		if pix == nil {
			t.Logf("%s: nothing", base)
			continue
		}
		save(t, "rec-"+base, pix)
		t.Logf("%s: %s, header %v, %+.0f Hz, %.2f ms a second of sound; %s", base, r.Mode().Name, r.headed, r.Offset(),
			1000*took.Seconds()/(float64(len(sound))/testRate), fmt.Sprintf("line %.3f ms", 1000*r.period/r.sound.second))
	}
}

func BenchmarkReceive(b *testing.B) {
	sound := sent(ModeOf("robot36"), 1)
	b.ResetTimer()
	for range b.N {
		var r Receiver
		hear(&r, sound)
	}
	b.ReportMetric(float64(b.Elapsed().Milliseconds())/float64(b.N)/(float64(len(sound))/testRate), "ms/s")
}

// A picture goes on after a gap in the sound, a few lines short.
func TestGap(t *testing.T) {
	for _, key := range []string{"robot36", "martin2", "pd50"} {
		m := ModeOf(key)
		sound := sent(m, 1)
		at := len(sound) / 2
		var r Receiver
		hear(&r, append(append([]float32(nil), sound[:at]...), sound[at+int(0.71*testRate):]...))
		pix, _ := r.Picture()
		save(t, "gap-"+key, pix)
		want := testPicture(m.Wide, m.High)
		lost := int(math.Round(0.71/m.line)) * m.rows
		from := image.Rect(0, m.High*6/10, m.Wide, m.High*9/10)
		sum := 0.0
		for y := from.Min.Y; y < from.Max.Y; y++ {
			p, q := pix.RGBAAt(m.Wide/3, y), want.RGBAAt(m.Wide/3, y+lost)
			sum += math.Abs(float64(p.G) - float64(q.G))
		}
		if off := sum / float64(from.Dy()); r.Mode() != m || off > 25 {
			t.Errorf("%s: after a gap the picture is %.1f apart", key, off)
		}
	}
}

func BenchmarkSend(b *testing.B) {
	s := Sender{Take: testPicture}
	s.Start(ModeOf("martin1"))
	out := make([]float32, testRate)
	for b.Loop() {
		s.Next(out, 1./testRate)
	}
	b.ReportMetric(float64(b.Elapsed().Milliseconds())/float64(b.N), "ms/s")
}
