package rackhost

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fillSecs is the next secs of the left speaker.
func fillSecs(r *Rack, secs float64) []float32 {
	n := int(secs * sampleRate)
	l, rt := make([]float32, n), make([]float32, n)
	for i := 0; i < n; i += 512 {
		r.Fill(l[i:min(i+512, n)], rt[i:min(i+512, n)])
	}
	return l
}

// TestAHandPlaysTheString plucks, strikes and bows it on the scene, and turns
// the view with PLAY off.
func TestAHandPlaysTheString(t *testing.T) {
	r := newRack(t)
	set(t, r, "mode-select", "string", "auto-rotate", "0")
	act := func(x, y float64, kind string) {
		t.Helper()
		if err := r.SceneAct(240, 160, 1, x, y, kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	level := func() float64 {
		l := fillSecs(r, 0.2)
		return float64(rms(l))
	}
	sceneDraw(t, r)
	pose := r.viewAngle
	act(100, 80, "down")
	act(110, 70, "move")
	act(110, 70, "up")
	sceneDraw(t, r)
	if r.viewAngle == pose || level() != 0 {
		t.Errorf("with PLAY off a drag does not just turn the view: %v to %v, level %v", pose, r.viewAngle, level())
	}
	for _, c := range []struct {
		play       string
		held, free bool // whether it sounds while held, and after
	}{{"1", false, true}, {"2", true, true}, {"3", true, true}} {
		set(t, r, "mode-select", "lorenz", "mode-select", "string", "auto-rotate", "0", "string-play", c.play)
		sceneDraw(t, r)
		pose := r.viewAngle
		act(100, 80, "down")
		act(100, 70, "move")
		if got := level() > 0.005; got != c.held {
			t.Errorf("PLAY %s: held it sounds: %v", c.play, got)
		}
		act(100, 70, "up")
		if got := level() > 0.005; got != c.free {
			t.Errorf("PLAY %s: let go it sounds: %v", c.play, got)
		}
		sceneDraw(t, r)
		if r.viewAngle != pose {
			t.Errorf("PLAY %s: the hand on the string turned the view", c.play)
		}
		fillSecs(r, 8)
		if got := level(); got > 1e-4 {
			t.Errorf("PLAY %s: %v still sounding 8 s later", c.play, got)
		}
	}
}

// TestFreezeASound plays a frozen saw an octave up.
func TestFreezeASound(t *testing.T) {
	r := newRack(t)
	set(t, r, "syn-preset", "saw", "mix-rl-ky", "1", "mix-rr-ky", "1")
	r.KeyPlay("z", true)
	fillSecs(r, 1)
	base := keysLit(r)[0]
	set(t, r, "syn-shape", "frozen", "syn-frz", "1")
	if r.value("syn-frz") != "1" || r.sound.keys.frozen == nil {
		t.Fatalf("nothing frozen: %v", r.SoundErr())
	}
	want := 440 * math.Exp2(float64(base-69)/12)
	if cents := 1200 * math.Log2(r.sound.keys.frozen.Hz/want); math.Abs(cents) > 5 {
		t.Errorf("the note is %.1f cents off", cents)
	}
	r.KeyPlay("z", false)
	fillSecs(r, 2)
	r.KeyPlay("z", true)
	fillSecs(r, 0.3)
	l := fillSecs(r, 1)
	if rms(l) < 0.01 {
		t.Error("the Keys do not play it")
	}
	// Let go, the note goes on, and the next is silent.
	set(t, r, "syn-frz", "0")
	if l := fillSecs(r, 0.2); rms(l) < 0.01 {
		t.Error("letting go cut the note")
	}
	r.KeyPlay("z", false)
	fillSecs(r, 2)
	r.KeyPlay("z", true)
	if l := fillSecs(r, 0.5); rms(l) != 0 {
		t.Error("it sounds with nothing frozen")
	}
	set(t, r, "syn-shape", "sine")
	if r.value("syn-frz") != "0" {
		t.Error("FREEZE is lit for no outline")
	}
}

// TestASoundTakeIsWhatTheSpeakersPlayed reads the file back.
func TestASoundTakeIsWhatTheSpeakersPlayed(t *testing.T) {
	r := newRack(t)
	dir := t.TempDir()
	r.SaveDirSet(dir)
	set(t, r, "syn-preset", "saw")
	press := func(id string) {
		r.remeasure(id)
	}
	press("rec-wav-btn")
	r.KeyPlay("z", true)
	l := fillSecs(r, 1)
	press("rec-stop-btn")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		names, _ := filepath.Glob(filepath.Join(dir, "*.wav")) //nolint:errcheck // the pattern is right
		if len(names) == 1 {
			b, err := os.ReadFile(names[0])
			if err != nil {
				t.Fatal(err)
			}
			if len(b) != 44+4*len(l) {
				time.Sleep(20 * time.Millisecond)
				continue
			}
			for i, v := range l {
				got := float64(int16(uint16(b[44+4*i])|uint16(b[45+4*i])<<8)) / 32768 //nolint:gosec // 16-bit PCM
				if math.Abs(got-float64(v)) > 1.0/32768 {
					t.Fatalf("sample %d is %v, the speakers played %v", i, got, v)
				}
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("no file was written")
}

// sharpest is the most x turns from one sample to the next, which a click does
// more than any wave here.
func sharpest(x []float32) float64 {
	most := 0.0
	for i := 2; i < len(x); i++ {
		most = math.Max(most, math.Abs(float64(x[i]-2*x[i-1]+x[i-2])))
	}
	return most
}

// TestAMovedBowDoesNotClick moves it along the string, lets it go, and touches
// the string again.
func TestAMovedBowDoesNotClick(t *testing.T) {
	r := newRack(t)
	set(t, r, "mode-select", "string", "auto-rotate", "0", "string-play", "2")
	sceneDraw(t, r)
	act := func(x float64, kind string) []float32 {
		t.Helper()
		if err := r.SceneAct(240, 160, 1, x, 80, kind, 0); err != nil {
			t.Fatal(err)
		}
		return fillSecs(r, 0.4)
	}
	plain := 0.0
	var moved []float32
	for i, x := range []float64{80, 90, 100, 130, 160} {
		kind := "move"
		if i == 0 {
			kind = "down"
		}
		moved = append(moved, act(x, kind)...)
		still := fillSecs(r, 0.2)
		plain = math.Max(plain, sharpest(still))
		moved = append(moved, still...)
	}
	moved = append(moved, act(160, "up")...)
	moved = append(moved, act(120, "down")...)
	if got := sharpest(moved); got > 1.3*plain {
		t.Errorf("it turns by %v, held still by %v", got, plain)
	}
}
