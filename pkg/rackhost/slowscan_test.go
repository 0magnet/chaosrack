package rackhost

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/sstv"
)

// slowScanRack is a rack at the controls pairs whose speakers play as its clock goes.
func slowScanRack(t *testing.T, pairs ...string) (r *Rack, play func(seconds float64)) {
	t.Helper()
	r = newRack(t)
	if _, ok := r.byID[attractor.SlowScanSend]; !ok {
		t.Skip("the catalog is from before the Slow scan")
	}
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	set(t, r, pairs...)
	scenePicture(t, r, 80, 60)
	left, right := make([]float32, sampleRate/10), make([]float32, sampleRate/10)
	return r, func(seconds float64) {
		for range int(10 * seconds) {
			r.Fill(left, right)
			now = now.Add(time.Second / 10)
			r.mu.Lock()
			r.slowScanSync()
			r.mu.Unlock()
		}
	}
}

// apart is the mean difference of the two pictures' brightness.
func apart(a, b *image.RGBA) float64 {
	sum, n := 0.0, 0
	for y := range a.Rect.Dy() {
		for x := range a.Rect.Dx() {
			p, q := a.RGBAAt(x, y), b.RGBAAt(x, y)
			sum += math.Abs(float64(p.R)+float64(p.G)+float64(p.B)-float64(q.R)-float64(q.G)-float64(q.B)) / 3
			n++
		}
	}
	return sum / float64(n)
}

// What SEND sends comes back through the Mixer and the effects as a picture, and an
// effect on the sound is a fault of the picture.
func TestSlowScanGoesThroughTheRacksSound(t *testing.T) {
	received := func(pairs ...string) (*image.RGBA, *image.RGBA) {
		r, play := slowScanRack(t, append([]string{videoBand, "TEST", videoPower, "1"}, pairs...)...)
		set(t, r, attractor.SlowScanSend, "robot8")
		scenePicture(t, r, 80, 60) // it has the rack listen
		r.sound.mu.Lock()
		sent := r.sound.slow.pic
		r.sound.mu.Unlock()
		play(9.4)
		r.mu.Lock()
		defer r.mu.Unlock()
		if m := r.slow.Mode(); m == nil || m.Key != "robot8" {
			t.Fatalf("with %v the mode is %v", pairs, m)
		}
		return sent, r.slowScanPicture()
	}
	sent, clean := received()
	gray := image.NewRGBA(sent.Rect)
	for i := 0; i < len(sent.Pix); i += 4 {
		y := byte(0.299*float64(sent.Pix[i]) + 0.587*float64(sent.Pix[i+1]) + 0.114*float64(sent.Pix[i+2]))
		copy(gray.Pix[i:], []byte{y, y, y, 255})
	}
	if d := apart(gray, clean); d > 8 {
		t.Errorf("the picture came back %.1f levels off", d)
	}
	_, crushed := received("fx-cru-on", "1", "fx-cru-rate", "7000")
	if d := apart(clean, crushed); d < 5 {
		t.Errorf("a crushed sound makes a picture only %.1f levels off", d)
	}
}

// At its rest it makes no sound and listens to nothing.
func TestSlowScanRests(t *testing.T) {
	r, play := slowScanRack(t)
	play(1)
	if r.slow.listening || r.slow.read != 0 || r.sound.slow.sounding() {
		t.Error("it works as the rack opens")
	}
	set(t, r, attractor.SlowScanSend, "robot8")
	r.sound.mu.Lock()
	heard := r.sound.heard()
	r.sound.mu.Unlock()
	if !heard {
		t.Error("the picture sent is not heard")
	}
	set(t, r, attractor.SlowScanSend, "off")
	play(1)
	if r.sound.slow.sounding() || r.slow.listening {
		t.Error("it goes on after SEND is off")
	}
}

// Each picture is one of what the Video bay has on as it begins.
func TestSlowScanTakesANewPicture(t *testing.T) {
	r, play := slowScanRack(t, videoBand, "TEST", videoPower, "1", attractor.SlowScanSend, "robot8")
	pic := func() *image.RGBA {
		r.sound.mu.Lock()
		defer r.sound.mu.Unlock()
		return r.sound.slow.pic
	}
	first := pic()
	if m := sstv.ModeOf("robot8"); first.Rect.Dx() != m.Wide || first.Rect.Dy() != m.High {
		t.Errorf("the picture is %v", first.Rect)
	}
	r.mu.Lock()
	r.press("btn video-next")
	r.mu.Unlock()
	scenePicture(t, r, 80, 60)
	play(1)
	if apart(first, pic()) == 0 {
		t.Error("the next picture is the one of before")
	}
}
