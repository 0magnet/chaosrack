package rackhost

import (
	"math"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// drawnSoundRack is a rack on the test bars at the controls pairs, whose speakers play as
// its clock goes; play is the loudness of the rack's sound over seconds.
func drawnSoundRack(t *testing.T, pairs ...string) (r *Rack, play func(seconds float64) float64) {
	t.Helper()
	r = newRack(t)
	if _, ok := r.byID[attractor.DrawnSoundPlay]; !ok {
		t.Skip("the catalog is from before the Drawn sound")
	}
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	set(t, r, append([]string{videoBand, "TEST", videoPower, "1"}, pairs...)...)
	scenePicture(t, r, 80, 60)
	left, right := make([]float32, sampleRate/20), make([]float32, sampleRate/20)
	return r, func(seconds float64) float64 {
		sum, n := 0., 0
		for range int(20 * seconds) {
			r.Fill(left, right)
			for _, x := range left {
				sum += float64(x) * float64(x)
				n++
			}
			now = now.Add(time.Second / 20)
			r.mu.Lock()
			r.drawnSoundSync()
			r.mu.Unlock()
		}
		return math.Sqrt(sum / float64(n))
	}
}

func drawnSoundPlace(r *Rack) (float64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.drawnSoundAt()
}

func TestDrawnSoundRests(t *testing.T) {
	r, play := drawnSoundRack(t)
	still := play(1)
	if _, on := drawnSoundPlace(r); on || r.sound.drawn.player != nil {
		t.Error("it works as the rack opens")
	}
	set(t, r, attractor.DrawnSoundPlay, "scan")
	if heard := play(1); heard < still+0.01 {
		t.Errorf("the test bars are played %.4f loud, and %.4f is there without", heard, still)
	}
	set(t, r, attractor.DrawnSoundPlay, "off")
	play(0.2)
	if gone := play(1); r.sound.drawn.sounding() || math.Abs(gone-still) > 1e-3 {
		t.Errorf("after PLAY is off there is %.4f, and there was %.4f", gone, still)
	}
}

func TestDrawnSoundGoesAcrossThePicture(t *testing.T) {
	r, play := drawnSoundRack(t, "drawn-time", "0", attractor.DrawnSoundPlay, "scan")
	from, _ := drawnSoundPlace(r)
	play(0.5)
	if to, _ := drawnSoundPlace(r); math.Abs(math.Mod(to-from+1, 1)-0.5) > 0.03 {
		t.Errorf("half of a pass of a second goes from %.3f to %.3f", from, to)
	}
	set(t, r, attractor.DrawnSoundPlay, "off", attractor.DrawnSoundPlay, "hold", "drawn-pos", "30")
	play(1)
	if at, _ := drawnSoundPlace(r); math.Abs(at-0.3) > 0.001 {
		t.Errorf("held at 30 it is at %.3f", at)
	}
	shot := r.videoLineFrame(200, 150)
	marks := 0
	for x := range 200 {
		if c := shot.RGBAAt(x, 75); c.R == attractor.VideoScopeMark.R && c.G == attractor.VideoScopeMark.G && c.B == attractor.VideoScopeMark.B {
			marks++
		}
	}
	if marks != 1 {
		t.Errorf("the place played is marked %d times on the picture", marks)
	}
}

// With PLAY at beat a pass begins on the bar.
func TestDrawnSoundKeepsTheBeat(t *testing.T) {
	r, play := drawnSoundRack(t, "drawn-time", "0.3", "tm-clock", "1", attractor.DrawnSoundPlay, "beat")
	play(5.3)
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	c := r.sound.mat.clockNow()
	if !c.Running {
		t.Fatal("the clock does not run")
	}
	bars := c.Beats / float64(c.PerBar)
	if off := math.Abs(bars - math.Floor(bars) - r.sound.drawn.player.Run()); min(off, 1-off) > 0.03 {
		t.Errorf("the pass is at %.3f where the bar is at %.3f", r.sound.drawn.player.Run(), bars-math.Floor(bars))
	}
}

func TestDrawnSoundIsOnTheModMatrixWhileItPlays(t *testing.T) {
	r, _ := drawnSoundRack(t)
	rows := func() (n int) {
		for _, d := range r.mod.dests {
			if attractor.DrawnSoundControl(d.id) {
				n++
			}
		}
		return n
	}
	if rows() != 0 {
		t.Error("it has rows while it is off")
	}
	set(t, r, attractor.DrawnSoundPlay, "hold")
	if rows() != 6 {
		t.Errorf("it has %d rows", rows())
	}
}

// LOW and HIGH are written in hertz as the page writes them, without zeros in front.
func TestDrawnSoundReadsInHertz(t *testing.T) {
	r, _ := drawnSoundRack(t)
	set(t, r, "drawn-low", "0", "drawn-high", "48")
	for id, want := range map[string]string{"drawn-low": "   27.50", "drawn-high": "   440.0"} {
		if got := r.pic.Items[r.reads[id].item].Text; got != want {
			t.Errorf("%s says %q, want %q", id, got, want)
		}
	}
}
