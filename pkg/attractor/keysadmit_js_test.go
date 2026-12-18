//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// fakeGainJS is a gain node whose param takes the calls a voice makes.
const fakeGainJS = `
const p = { value: 1, calls: [] };
for (const m of ["cancelScheduledValues", "setValueAtTime", "linearRampToValueAtTime", "setTargetAtTime"]) p[m] = function () { p.calls.push(m); };
return { gain: p };
`

func fakeVoice(start, end float64) *keyVoice {
	return &keyVoice{g: js.Global().Get("Function").New(fakeGainJS).Invoke(), start: start, end: end, midi: 60}
}

// A phrase handed to the audio clock whole sets many notes to start later:
// they take no voice from each other before they start, and a note past the
// most that sound at once takes one only from those sounding with it.
func TestVoicesCountOnlyWhileTheySound(t *testing.T) {
	old := keysSounding
	defer func() { keysSounding = old }()
	keysSounding = nil
	k := &keyboard{voices: map[int]*keyVoice{}, keyEls: map[int]js.Value{}}
	var first []*keyVoice
	for range keysynth.MaxVoices {
		v := fakeVoice(5, 6)
		first = append(first, v)
		k.admit(v, 1)
	}
	later := fakeVoice(10, 11)
	k.admit(later, 1)
	if len(keysSounding) != keysynth.MaxVoices+1 {
		t.Fatalf("%d sounding, want %d", len(keysSounding), keysynth.MaxVoices+1)
	}
	k.admit(fakeVoice(5.5, 7), 1)
	stolen := 0
	for _, v := range first {
		if v.released {
			stolen++
		}
	}
	if stolen != 1 || later.released || len(keysSounding) != keysynth.MaxVoices+1 {
		t.Errorf("%d of the notes sounding then let go, the later one let go %v, %d sounding", stolen, later.released, len(keysSounding))
	}
}

// Voices that run many sources give way before MaxVoices sound: their
// sources together stay within keysSourcesMost, the let-go ones first.
func TestVoicesGiveWayByTheirSources(t *testing.T) {
	old := keysSounding
	defer func() { keysSounding = old }()
	keysSounding = nil
	k := &keyboard{voices: map[int]*keyVoice{}, keyEls: map[int]js.Value{}}
	const cost = 14
	var all []*keyVoice
	for i := range 20 {
		v := fakeVoice(1, 9)
		v.cost = cost
		v.released = i%2 == 0
		all = append(all, v)
		k.admit(v, 1)
	}
	total, heldStolen := 0, 0
	for _, v := range keysSounding {
		total += v.cost
	}
	for i, v := range all {
		if i%2 == 1 && v.end < 9 {
			heldStolen++
		}
	}
	if total > keysSourcesMost {
		t.Errorf("%d sources sounding, more than %d", total, keysSourcesMost)
	}
	if n := len(keysSounding); n != keysSourcesMost/cost {
		t.Errorf("%d voices sounding, want %d", n, keysSourcesMost/cost)
	}
	if heldStolen > 0 && heldStolen > 20/2-keysSourcesMost/cost {
		t.Errorf("%d held voices gave way while let-go ones still sounded", heldStolen)
	}
}
