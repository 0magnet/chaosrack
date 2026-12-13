package scene

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/0magnet/chaosrack/pkg/shader"
)

// hearShader hears sig a frame at a time at fps and returns each frame's
// measures, copied.
func hearShader(sig []float32, rate, fps int) []shader.Sound {
	h := NewShaderHearing(rate)
	n := rate / fps
	var out []shader.Sound
	for at := 0; at+n <= len(sig); at += n {
		out = append(out, *h.Hear(sig[at:at+n], sig[at:at+n], float64(n)/float64(rate)))
	}
	return out
}

// hats is secs seconds of short noise bursts at bpm at 48 kHz: high, with no
// bass.
func hats(bpm, secs float64) []float32 {
	const rate = 48000
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a test signal
	out := make([]float32, int(secs*float64(rate)))
	period := 60 / bpm
	var prev float64
	for i := range out {
		t := float64(i) / float64(rate)
		since := math.Mod(t, period)
		x := r.Float64()*2 - 1
		hp := x - prev // a first difference leaves the highs
		prev = x
		out[i] = float32(0.6 * hp * math.Exp(-since*60))
	}
	return out
}

func TestShaderHearingIsStillInSilence(t *testing.T) {
	for _, s := range hearShader(make([]float32, 48000*3), 48000, 60) {
		if s.Level != 0 || s.Hits != 0 || s.Bands[0].Hits != 0 || s.Fade > 0 {
			t.Fatalf("silence measured level %v hits %v bass hits %v fade %v", s.Level, s.Hits, s.Bands[0].Hits, s.Fade)
		}
	}
}

func TestShaderHearingPutsAKickInTheBass(t *testing.T) {
	ss := hearShader(clicks(120, 6, 44100), 44100, 60)
	var bass float64
	for _, s := range ss[60:] {
		bass = max(bass, s.Bands[0].Hits)
	}
	if bass < 0.5 {
		t.Errorf("a 60 Hz thump gave bass hits of at most %.2f", bass)
	}
	last := ss[len(ss)-1]
	if last.Bands[0].Time <= last.Bands[3].Time {
		t.Errorf("the bass clock %.2f ran no faster than the high one %.2f", last.Bands[0].Time, last.Bands[3].Time)
	}
	if math.Abs(last.BPM-120) > 3 {
		t.Errorf("found %.1f BPM, want 120", last.BPM)
	}
	if last.Fade < 0.8 {
		t.Errorf("six seconds of sound faded in only to %.2f", last.Fade)
	}
}

func TestShaderHearingPutsHatsInTheHighs(t *testing.T) {
	ss := hearShader(hats(120, 6), 48000, 60)
	var high float64
	for _, s := range ss[60:] {
		high = max(high, s.Bands[3].Hits)
	}
	if high < 0.5 {
		t.Errorf("noise bursts gave high hits of at most %.2f", high)
	}
}

func TestShaderHearingRows(t *testing.T) {
	const rate = 48000
	sig := make([]float32, rate)
	for i := range sig {
		sig[i] = float32(0.5 * math.Sin(2*math.Pi*1000*float64(i)/rate))
	}
	ss := hearShader(sig, rate, 30)
	s := ss[len(ss)-1]
	// 1 kHz in a 2048 window at 48 kHz is bin 1000/48000*2048, about 43.
	top := 0
	for i, v := range s.Raw {
		if v > s.Raw[top] {
			top = i
		}
	}
	if top < 41 || top > 45 {
		t.Errorf("a 1 kHz sine peaks at bin %d of the raw row, want about 43", top)
	}
	var lo, hi float32 = 1, 0
	for _, v := range s.Wave {
		lo, hi = min(lo, v), max(hi, v)
	}
	if lo > 0.3 || hi < 0.7 {
		t.Errorf("the waveform row of a sine at half scale spans %.2f to %.2f", lo, hi)
	}
}
