//go:build js && wasm && !canvasonly

package audiosrc

import "testing"

// Paced, the generators are made up to the clock's sample and no further,
// however much is asked for.
func TestAPacedBusMakesUpToTheClock(t *testing.T) {
	b := mixed(OscX, WaveSine, 1, 1)
	b.PaceTo(48000)
	l, r := make([]float32, 4096), make([]float32, 4096)
	if n := b.DrainStereo(l, r); n != 0 {
		t.Fatalf("drained %d at the clock's first sample, want 0", n)
	}
	b.PaceTo(48000 + 800)
	if n := b.DrainStereo(l, r); n != 800 {
		t.Fatalf("drained %d a frame of 800 samples on, want 800", n)
	}
	if n := b.DrainStereo(l, r); n != 0 {
		t.Fatalf("drained %d more in the same frame, want 0", n)
	}
	// A clock a second away is a stall: the signal is put at it.
	b.PaceTo(48000 + 800 + 48000)
	if n := b.DrainStereo(l, r); n != 0 {
		t.Fatalf("drained %d after a jump, want 0", n)
	}
}

// A generator whose speaker starts on a sample plays its loop from that
// sample, and the windows show what was drained.
func TestARestartedGeneratorPlaysItsLoopFromItsSample(t *testing.T) {
	b := mixed(OscX, WavePulse, 1, 1)
	loop := StimLoop(WavePulse, b.SampleRate())
	b.PaceTo(0)
	b.Restart(OscX, 300)
	b.PaceTo(2000)
	l, r := make([]float32, 4096), make([]float32, 4096)
	if n := b.DrainStereo(l, r); n != 2000 {
		t.Fatalf("drained %d, want 2000", n)
	}
	for k := 300; k < 2000; k++ {
		if l[k] != loop[k-300] {
			t.Fatalf("sample %d is %.4f, want the loop's %d, %.4f", k, l[k], k-300, loop[k-300])
		}
	}
	w := b.Window(1000)
	for k := range 1000 {
		if w.L[k] != l[1000+k] {
			t.Fatalf("window sample %d is %.4f, want what was drained, %.4f", k, w.L[k], l[1000+k])
		}
	}
	g := make([]float32, 500)
	if !b.GenWindow(OscX, g) || g[499] != l[1999] {
		t.Error("Gen X's window is not what it put in the mix")
	}
	b.ShownBack(100)
	w = b.Window(1000)
	if w.L[999] != l[1899] {
		t.Errorf("held back 100, the window ends on %.4f, want %.4f", w.L[999], l[1899])
	}
}
