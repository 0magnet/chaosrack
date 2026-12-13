package hearing

import (
	"math"
	"testing"
)

// clicks is secs seconds of a decaying 60 Hz thump at bpm, at rate.
func clicks(bpm, secs float64, rate int) []float32 {
	out := make([]float32, int(secs*float64(rate)))
	period := 60 / bpm
	for i := range out {
		t := float64(i) / float64(rate)
		since := math.Mod(t, period)
		out[i] = float32(0.8 * math.Sin(2*math.Pi*60*t) * math.Exp(-since*20))
	}
	return out
}

// feed hears sig a frame at a time at fps, and returns the beat tracker and
// each frame's bass hits.
func feed(sig []float32, fps int) (*BeatTracker, []float64) {
	const rate = 48000
	ls, bt := NewListener(rate, 0, 0), &BeatTracker{}
	var hits []float64
	n := rate / fps
	for at := 0; at+n <= len(sig); at += n {
		s := ls.Hear(sig[at:at+n], sig[at:at+n], float64(n)/float64(rate))
		bt.Next(ls.TakeOnsets(), float64(n)/float64(rate))
		hits = append(hits, s.Band(s.Hits, 0, 1))
	}
	return bt, hits
}

func TestBeatTrackerFindsTheTempo(t *testing.T) {
	for _, bpm := range []float64{90, 128, 174} {
		bt, _ := feed(clicks(bpm, 10, 48000), 30)
		b := bt.Beat()
		if math.Abs(b.BPM-bpm) > 2 || b.Confidence < 0.5 {
			t.Errorf("%v BPM: found %.1f at confidence %.2f", bpm, b.BPM, b.Confidence)
		}
		// Ten seconds at bpm is that many beats, give or take the one a
		// detected beat cannot place.
		if want := 10 * bpm / 60; math.Abs(b.Count-want) > 1.5 {
			t.Errorf("%v BPM: counted %.1f beats in 10 s, want about %.1f", bpm, b.Count, want)
		}
	}
}

func TestBeatTrackerIsSureOfNothingInSilence(t *testing.T) {
	bt, _ := feed(make([]float32, 48000*6), 30)
	if b := bt.Beat(); b.Confidence != 0 || b.BPM != 0 {
		t.Errorf("silence gave %.1f BPM at confidence %.2f", b.BPM, b.Confidence)
	}
}

func TestHitsComeOnTheThumpsOnly(t *testing.T) {
	_, hits := feed(clicks(120, 4, 48000), 60)
	// 120 BPM at 60 fps is a thump every 30 frames.
	var on, off float64
	for f := 60; f < len(hits); f++ {
		switch f % 30 {
		case 0, 1:
			on = max(on, hits[f])
		case 15:
			off = max(off, hits[f])
		}
	}
	if on < 0.5 || off > 0.2 {
		t.Errorf("hits on the thumps reach %.2f, halfway between %.2f", on, off)
	}
}

func TestGridBeatCountsFromTheOffset(t *testing.T) {
	b := GridBeat(120, 0.25, 1.25, 0.05)
	if b.Count != 2 || b.On != 1 || b.Confidence != 1 {
		t.Errorf("120 BPM from 0.25 s, at 1.25 s: %+v", b)
	}
	if b := GridBeat(120, 0, 1.1, 0.05); b.On >= 1 || b.On <= 0 {
		t.Errorf("a tenth of a second after a beat, On = %v", b.On)
	}
}

// TestBeatIsTheSameAtAnyFrameRate tracks the same thumps at 20 and at 60
// frames a second: the onsets are measured on their own hop, not a frame's.
func TestBeatIsTheSameAtAnyFrameRate(t *testing.T) {
	sig := clicks(140, 10, 48000)
	var bpms []float64
	for _, fps := range []int{20, 60} {
		bt, _ := feed(sig, fps)
		bpms = append(bpms, bt.Beat().BPM)
	}
	if math.Abs(bpms[0]-bpms[1]) > 0.5 || math.Abs(bpms[0]-140) > 1 {
		t.Errorf("140 BPM at 20 and 60 fps: %.2f and %.2f", bpms[0], bpms[1])
	}
}
