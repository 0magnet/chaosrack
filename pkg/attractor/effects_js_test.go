//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

func TestTheWobbulatorWorkletSoundsAsTheNativeRack(t *testing.T) {
	const rate, block = 48000.0, 128
	core := js.Global().Get("Function").New("o", "return new ("+wobbulatorCore+")(o)").Invoke(wobbulatorOptions(rate))
	w := NewWobbulator()
	w.SetBypass(true)
	native := [2]*FVFProcessor{w.Processor(rate), w.Processor(rate)}
	floats := js.Global().Get("Float32Array")
	outL, outR := floats.New(block), floats.New(block)
	settings := []func(){
		func() {}, func() { w.SetBypass(false) }, func() { w.Set("fvf-wave", 2) }, func() { w.Set("fvf-mod", 1); w.Set("fvf-gain", 3) },
		func() { w.Set("fvf-wave", 0); w.Set("fvf-mix", 0.4) }, func() { w.Set("fvf-offset", 700); w.Set("fvf-glide", 0.1) }, func() { w.SetBypass(true) },
	}
	for i := range 200 * len(settings) {
		if i%200 == 0 {
			settings[i/200]()
			core.Set("to", w.targets(rate))
		}
		l, r := effectsTone(440, i*block, block), effectsTone(311, i*block, block)
		core.Call("run", float32ArrayOf(l), float32ArrayOf(r), outL, outR)
		for j := range l {
			wantL, wantR := native[0].Process(l[j]), native[1].Process(r[j])
			if gotL, gotR := outL.Index(j).Float(), outR.Index(j).Float(); math.Abs(gotL-float64(wantL)) > 1e-5 || math.Abs(gotR-float64(wantR)) > 1e-5 {
				t.Fatalf("setting %d, sample %d is %g and %g, natively %g and %g", i/200, i*block+j, gotL, gotR, wantL, wantR)
			}
		}
	}
}

// The rack's signal goes through the effects while they are on everything, and
// the bus is let go of once they are not.
func TestTheRacksSignalGoesThroughTheEffects(t *testing.T) {
	b := aud.rackBus()
	was := *effects.Effects
	defer func() { *effects.Effects, b.Effect, effects.sound = was, nil, nil }()
	effects.Source, effects.Sound.Voicing = EffectsKeys, keysynth.Voicing{Drive: 1}
	effects.rackSignal()
	if b.Effect != nil {
		t.Fatal("the rack's signal is taken with SOURCE on the Keys")
	}
	effects.Source = EffectsAll
	effects.rackSignal()
	l, r := effectsTone(300, 0, 4096), effectsTone(300, 0, 4096)
	b.Effect(l, r)
	if l[4000] == effectsTone(300, 0, 4096)[4000] {
		t.Error("DRIVE left the rack's signal as it was")
	}
	effects.Sound.Voicing = keysynth.Voicing{}
	for i := 0; i < 40 && b.Effect != nil; i++ {
		b.Effect(l, r)
	}
	if b.Effect != nil {
		t.Error("the bus is still held with no effect up")
	}
}
