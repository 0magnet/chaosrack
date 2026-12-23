//go:build js && wasm && !canvasonly

package attractor

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A link holds every knob of the sound figures and of the Rutt-Etra that has
// been turned, and none that has not.
func TestSoundFigureKnobsAreInTheLink(t *testing.T) {
	was := run.selectedMode
	defer func() { run.selectedMode = was }()
	for _, key := range append([]string{"ruttetra"}, SoundFigures...) {
		run.selectedMode = key
		if len(attractorParams[key]) < len(ModelOf(key).Knobs) {
			t.Errorf("%s has %d of its %d knobs", key, len(attractorParams[key]), len(ModelOf(key).Knobs))
		}
		for _, p := range attractorParams[key] {
			before := *p.Value
			*p.Value = p.Max
			if before == p.Max {
				*p.Value = p.Min
			}
			want := "&p." + paramKey(p.ID) + "=" + permaFmt(*p.Value)
			var b strings.Builder
			writeParams(&b)
			if !strings.Contains(b.String()+"&", want+"&") {
				t.Errorf("%s: %q is not in the link %q", key, want, b.String())
			}
			*p.Value = before
			b.Reset()
			writeParams(&b)
			if strings.Contains(b.String(), "&p."+paramKey(p.ID)+"=") {
				t.Errorf("%s: %s at rest is in the link %q", key, p.ID, b.String())
			}
		}
	}
}

// SPREAD on puts the Keys on every row it deals to, and off puts back what
// the rack starts with.
func TestSpreadPins(t *testing.T) {
	before := pinsCopied()
	defer func() {
		for row := range before {
			copy(mixer.pin[row], before[row])
		}
	}()
	ky := mixSrcIndex("ky")
	mixSpreadSet(true)
	for c := range mixSpread.bus {
		if mixer.pin[mixSpreadRow(c)][ky] != 1 {
			t.Errorf("SPREAD left the Keys off row %d", c)
		}
	}
	mixSpreadSet(false)
	if !reflect.DeepEqual(pinsCopied(), before) {
		t.Errorf("SPREAD off left the pins at %v, not %v", mixer.pin, before)
	}
}

// pinsCopied is the Mixer's pins as they are now.
func pinsCopied() [][]float32 {
	var out [][]float32
	for _, row := range mixer.pin {
		out = append(out, slices.Clone(row))
	}
	return out
}
