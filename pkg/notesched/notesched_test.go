package notesched

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// beats is a note on each of n beats at bpm, key 36 on the drums.
func beats(n int, bpm float64) []Note {
	var out []Note
	for i := range n {
		out = append(out, Note{Start: float64(i) * 60 / bpm, Dur: 0.1, Channel: DrumChannel, Key: 36, Velocity: 100})
	}
	return out
}

// drain asks t every step seconds from from to to, lookahead ahead, as a
// page's timer does, and is every note it hands out.
func drain(t *Transport, from, to, step, ahead float64) []Due {
	var out []Due
	for now := from; now < to; now += step {
		out = append(out, t.Due(now+ahead)...)
	}
	return out
}

func TestDueOnTimeWithLookahead(t *testing.T) {
	tr := New(beats(8, 120), 0)
	tr.Play(10)
	got := drain(tr, 10, 15, 0.025, 0.1)
	if len(got) != 8 {
		t.Fatalf("%d notes handed out, want 8", len(got))
	}
	for i, d := range got {
		if want := 10 + float64(i)*0.5; !near(d.At, want) {
			t.Errorf("note %d at %v, want %v", i, d.At, want)
		}
	}
	if tr.Playing() {
		t.Error("still playing past the end")
	}
}

// The ask can come at any jitter: each note is handed out once, at its
// time, however irregular the timer.
func TestDueJitter(t *testing.T) {
	tr := New(beats(16, 240), 0)
	tr.Play(0)
	seen := 0
	now := 0.0
	for i := 0; now < 5; i++ {
		now += 0.01 + 0.04*float64(i%7)/7 // 10 to 50 ms apart
		for _, d := range tr.Due(now + 0.12) {
			if want := float64(seen) * 0.25; !near(d.At, want) {
				t.Fatalf("note %d at %v, want %v", seen, d.At, want)
			}
			seen++
		}
	}
	if seen != 16 {
		t.Fatalf("%d notes, want 16", seen)
	}
}

func TestLoop(t *testing.T) {
	tr := New(beats(4, 120), 2) // a bar of four, two seconds
	tr.LoopSet(true)
	tr.Play(0)
	got := tr.Due(5.9)
	want := []float64{0, 0.5, 1, 1.5, 2, 2.5, 3, 3.5, 4, 4.5, 5, 5.5}
	if len(got) != len(want) {
		t.Fatalf("%d notes, want %d", len(got), len(want))
	}
	for i, d := range got {
		if !near(d.At, want[i]) {
			t.Errorf("note %d at %v, want %v", i, d.At, want[i])
		}
	}
	if !tr.Playing() || !near(tr.Position(5.9), 1.9) {
		t.Fatalf("playing %v at %v", tr.Playing(), tr.Position(5.9))
	}
}

func TestScaleAndSeek(t *testing.T) {
	tr := New(beats(8, 60), 0) // a note a second
	tr.ScaleSet(2, 0)
	tr.Play(0)
	got := tr.Due(1.9) // song seconds 0..3.8
	if len(got) != 4 || !near(got[3].At, 1.5) || !near(got[0].Dur, 0.05) {
		t.Fatalf("at twice the tempo: %+v", got)
	}
	tr.ScaleSet(1, 1.9) // song second 3.8, from clock 1.9
	got = tr.Due(2.5)
	if len(got) != 1 || !near(got[0].At, 2.1) || got[0].Start != 4 {
		t.Fatalf("back at one: %+v", got)
	}
	tr.Seek(6, 4)
	got = tr.Due(5.5)
	if len(got) != 2 || !near(got[0].At, 4) || !near(got[1].At, 5) {
		t.Fatalf("after a seek to 6 s: %+v", got)
	}
}

func TestPauseStopPlay(t *testing.T) {
	tr := New(beats(8, 60), 0)
	tr.Play(0)
	tr.Due(2.5)
	tr.Pause(2.5)
	if !near(tr.Position(100), 2.5) || tr.Playing() {
		t.Fatal("pause did not hold the position")
	}
	if got := tr.Due(100); len(got) != 0 {
		t.Fatalf("paused, it handed out %+v", got)
	}
	tr.Play(10) // carries on: the note at song second 3 is at clock 10.5
	got := tr.Due(10.6)
	if len(got) != 1 || !near(got[0].At, 10.5) {
		t.Fatalf("after play: %+v", got)
	}
	tr.Stop()
	if tr.Position(11) != 0 {
		t.Fatal("stop did not go back to the start")
	}
}

func TestClock(t *testing.T) {
	for sec, want := range map[float64]string{0: "0:00.0", 5.04: "0:05.0", 61.25: "1:01.3", 599.96: "10:00.0", -1: "0:00.0"} {
		if got := Clock(sec); got != want {
			t.Errorf("Clock(%v) = %q, want %q", sec, got, want)
		}
	}
}
