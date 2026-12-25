//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// keyFinger is one finger on the piano keys, or the mouse: the key it holds,
// which a glissando takes along.
type keyFinger struct {
	note int // the key held, or -1
	// x, y and t are where and when it was last seen, which the glide to the
	// next event is walked from.
	x, y, t float64
	downY   float64 // where it went down, which the pressure is pulled from
	level   float64 // and how hard, which a glissando goes on at
	press   float64 // the pressure it puts on its key
}

// land puts the finger at p down on key midi.
func (k *keyboard) land(f *keyFinger, midi int, el, p js.Value) {
	f.x, f.y = p.Get("clientX").Float(), p.Get("clientY").Float()
	f.t = js.Global().Get("performance").Call("now").Float() / 1000
	f.downY, f.level = f.y, hand.strikeLevel(el, f.y)
	f.note = midi
	k.noteOnAt(midi, 0, f.level)
}

// lift takes the finger off its key, which sounds on under any other on it.
func (k *keyboard) lift(f *keyFinger) {
	note := f.note
	f.note, f.press = -1, 0
	if note >= 0 && !k.fingered(note) {
		k.noteOff(note)
	}
	k.pressFingers()
}

// slide takes the finger to p, and pulls on the key it is then on.
func (k *keyboard) slide(f *keyFinger, p js.Value) {
	k.glide(p.Get("clientX").Float(), p.Get("clientY").Float(), f)
	if x, ok := hand.pulled(k.keyEls[f.note], f.downY, p); ok {
		f.press = x
		k.pressFingers()
	}
}

// fingered is whether a finger or the mouse holds key midi.
func (k *keyboard) fingered(midi int) bool {
	if k.mouse.note == midi {
		return true
	}
	for _, f := range k.fingers {
		if f.note == midi {
			return true
		}
	}
	return false
}

// pressFingers puts the hardest finger's pressure on the keys, which have one.
func (k *keyboard) pressFingers() {
	most := k.mouse.press
	for _, f := range k.fingers {
		most = max(most, f.press)
	}
	if most != hand.force {
		hand.pressSet(most)
	}
}

// touchesChanged calls do for each finger the touch event e is about.
func touchesChanged(e js.Value, do func(id int, t js.Value)) {
	ts := e.Get("changedTouches")
	for i := range ts.Length() {
		do(ts.Index(i).Get("identifier").Int(), ts.Index(i))
	}
}

// wireKeyFingers has bed played by touch, each finger a note of its own. A
// touch's moves and its end go to the key it began on, wherever it is by
// then, and come up from there.
func (k *keyboard) wireKeyFingers(bed js.Value) {
	dom.On(bed, "touchstart", func(_ js.Value, a []js.Value) any {
		touchesChanged(a[0], func(id int, t js.Value) {
			midi, el, ok := keyOf(t.Get("target"))
			if !ok {
				return
			}
			a[0].Call("preventDefault")
			keyboardTake(true)
			if f := k.fingers[id]; f != nil { // its end was never heard
				k.lift(f)
			}
			f := &keyFinger{note: -1}
			k.fingers[id] = f
			k.land(f, midi, el, t)
		})
		return nil
	})
	dom.On(bed, "touchmove", func(_ js.Value, a []js.Value) any {
		touchesChanged(a[0], func(id int, t js.Value) {
			if f := k.fingers[id]; f != nil && f.note >= 0 {
				a[0].Call("preventDefault")
				k.slide(f, t)
			}
		})
		return nil
	})
	for _, ev := range []string{"touchend", "touchcancel"} {
		dom.On(bed, ev, func(_ js.Value, a []js.Value) any {
			touchesChanged(a[0], func(id int, _ js.Value) {
				if f := k.fingers[id]; f != nil {
					delete(k.fingers, id)
					k.lift(f)
				}
			})
			return nil
		})
	}
}
