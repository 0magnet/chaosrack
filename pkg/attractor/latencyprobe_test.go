package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

func TestClickNewestFindsThePulsesPeakAndPassesOverACutOne(t *testing.T) {
	loop := audiosrc.StimLoop(audiosrc.WavePulse, 48000)
	peak := 0
	for i, v := range loop {
		if v > loop[peak] {
			peak = i
		}
	}
	// Two and a bit loops: the window ends a few samples into the third
	// pulse's rise, which is cut and must be passed over.
	cut := peak / 2
	x := make([]float32, 0, 3*len(loop))
	for range 2 {
		x = append(x, loop...)
	}
	x = append(x, loop[:cut]...)
	want := len(x) - 1 - (len(loop) + peak)
	if got := ClickNewest(x); got != want {
		t.Errorf("newest click %d samples back, want %d", got, want)
	}
	if got := ClickNewest(make([]float32, 1000)); got != -1 {
		t.Errorf("silence gave %d, want -1", got)
	}
	if got := ClickNewest(loop[peak-10 : peak+10]); got != -1 {
		t.Errorf("a window inside one pulse gave %d, want -1", got)
	}
}
