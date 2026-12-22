//go:build js && wasm && !canvasonly

package audiosrc

import "testing"

// The rack's signal kept is what was drained, from the clock's sample of
// its first.
func TestTheRackKeptIsWhatWasDrained(t *testing.T) {
	b := mixed(OscX, WaveSine, 1, 0)
	b.PaceTo(4800)
	b.PaceTo(9600)
	b.RecordStart(BusPointRack)
	l, _ := run(t, b, 4800)
	kl, kr, start, rate := b.RecordStop()
	if len(kl) != 4800 || energy(kr) != 0 || rate != 48000 {
		t.Fatalf("kept %d samples, right energy %.1f, rate %d", len(kl), energy(kr), rate)
	}
	if start != 4800 {
		t.Errorf("the first sample kept is at %d", start)
	}
	for k := range l {
		if l[k] != kl[k] {
			t.Fatalf("sample %d drained %g, kept %g", k, l[k], kl[k])
		}
	}
}

// A generator the rack's mix leaves out is made, and kept, while it is the
// point kept; the rack's signal stays silent.
func TestAGeneratorOutOfTheMixIsKept(t *testing.T) {
	b := mixed(OscY, WaveSine, 0, 0)
	b.RecordStart(BusPointGen + BusPoint(OscY))
	l, r := run(t, b, 4800)
	kl, kr, _, _ := b.RecordStop()
	if energy(l)+energy(r) != 0 {
		t.Error("the generator kept reached the rack's signal")
	}
	if energy(kl) == 0 || energy(kl) != energy(kr) {
		t.Errorf("the generator kept: left energy %.1f, right %.1f", energy(kl), energy(kr))
	}
}

// A send to modulation is kept as its pins mix it.
func TestTheModSendIsKept(t *testing.T) {
	b := mixed(OscZ, WaveSine, 0, 0)
	b.ModMix[1][InGen+OscZ] = 1
	b.RecordStart(BusPointMod)
	run(t, b, 4800)
	a, c, _, _ := b.RecordStop()
	if energy(a) != 0 || energy(c) == 0 {
		t.Errorf("Z on MOD B: A energy %.1f, B %.1f", energy(a), energy(c))
	}
	run(t, b, 4800)
	if a, _, _, _ := b.RecordStop(); a != nil {
		t.Error("the bus kept on after the stop")
	}
}

// A frame that takes more than one drain to make starts the recording at its
// first sample, not at the start of the last block.
func TestARecordingStartsAtItsFirstSample(t *testing.T) {
	b := mixed(OscX, WaveSine, 1, 0)
	b.PaceTo(4800)
	b.RecordStart(BusPointRack)
	b.PaceTo(14800)
	l, r := make([]float32, 4096), make([]float32, 4096)
	made := 0
	for n := 1; n > 0; made += n {
		n = b.DrainStereo(l, r)
	}
	kl, _, start, _ := b.RecordStop()
	if len(kl) != made || made != 10000 {
		t.Fatalf("kept %d of %d samples, want 10000", len(kl), made)
	}
	if start != 4800 {
		t.Errorf("the first sample kept is at %d, want 4800", start)
	}
}
