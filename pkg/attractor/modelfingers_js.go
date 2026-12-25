//go:build js && wasm && !canvasonly

package attractor

import "syscall/js"

// modelFingers are the fingers put down on the model, by touch: one on the
// piano or on a knob meanwhile is not the model's.
type modelFingers map[int]bool

func (m modelFingers) land(e js.Value) {
	if e.Get("touches").Length() == e.Get("changedTouches").Length() {
		clear(m) // no other is down
	}
	touchesChanged(e, func(id int, _ js.Value) { m[id] = true })
}

// lift reports whether any that left was the model's.
func (m modelFingers) lift(e js.Value) bool {
	was := len(m)
	touchesChanged(e, func(id int, _ js.Value) { delete(m, id) })
	return len(m) != was
}

// of are e's touches that are the model's.
func (m modelFingers) of(e js.Value) js.Value {
	all, own := e.Get("touches"), js.Global().Get("Array").New()
	for i := range all.Length() {
		if m[all.Index(i).Get("identifier").Int()] {
			own.Call("push", all.Index(i))
		}
	}
	return own
}
