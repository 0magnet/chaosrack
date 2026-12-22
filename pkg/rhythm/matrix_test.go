package rhythm

import "testing"

// The rows climb the pentatonic from the root on the bottom row, three
// octaves to the top.
func TestNoteOf(t *testing.T) {
	root := RootMidi(3)
	if root != 48 {
		t.Fatalf("root 3 is midi %d, want C3 (48)", root)
	}
	for _, c := range []struct{ row, want int }{
		{15, 48}, {14, 50}, {13, 52}, {12, 55}, {11, 57}, {10, 60}, {0, 84},
	} {
		if got := NoteOf(root, c.row); got != c.want {
			t.Errorf("row %d is %d, want %d", c.row, got, c.want)
		}
	}
}

// The loop takes a whole number of the preset's bars.
func TestLoopFor(t *testing.T) {
	for _, c := range []struct{ steps, beats, want int }{
		{16, 4, 16}, {16, 3, 12}, {64, 3, 48}, {32, 3, 24}, {12, 3, 12}, {16, 0, 16},
	} {
		if got := LoopFor(c.steps, c.beats); got != c.want {
			t.Errorf("LoopFor(%d, %d) = %d, want %d", c.steps, c.beats, got, c.want)
		}
	}
}

// A pad rings two columns, held between a fifth and a half of a second.
func TestPingSeconds(t *testing.T) {
	for _, c := range []struct{ step, want float64 }{
		{0.125, 0.25}, {0.05, 0.2}, {0.4, 0.5},
	} {
		if got := PingSeconds(c.step); got != c.want {
			t.Errorf("PingSeconds(%v) = %v, want %v", c.step, got, c.want)
		}
	}
}

// DECAY, ACCENT and SWING at their defaults leave a pad as it always was,
// and swing never moves a beat or the eighth between.
func TestPadKnobs(t *testing.T) {
	const step = 0.125
	if got := PadSeconds(step, 1); got != PingSeconds(step) {
		t.Errorf("decay 1 sounds %v, want %v", got, PingSeconds(step))
	}
	for c := range 8 {
		if PadGain(c, 0) != 1 || SwingDelay(c, SwingStraight, step) != 0 {
			t.Errorf("column %d is moved or louder with the knobs at rest", c)
		}
		if d := SwingDelay(c, 75, step); (c%2 == 0) != (d == 0) {
			t.Errorf("column %d is %v late", c, d)
		}
	}
	if PadGain(4, 0.5) != 1.5 || PadGain(5, 0.5) != 1 {
		t.Error("the accent is not on the beat alone")
	}
	if d := SwingDelay(1, 200.0/3, step); d < step/3-1e-9 || d > step/3+1e-9 {
		t.Errorf("triplet swing is %v late, want %v", d, step/3)
	}
}
