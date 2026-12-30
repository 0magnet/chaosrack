//go:build gio && js

package main

import "syscall/js"

// keyboardFollowsMouse gives the window the keys once a mouse is over it, as the
// page has them. Gio reads them from a textarea that only the terminal focused. A
// finger is left out, whose device would bring up its keyboard.
func keyboardFollowsMouse() {
	doc := js.Global().Get("document")
	doc.Call("addEventListener", "pointermove", js.FuncOf(func(_ js.Value, a []js.Value) any {
		e := a[0]
		if e.Get("pointerType").String() != "mouse" || !doc.Get("activeElement").Equal(doc.Get("body")) ||
			e.Get("target").Get("tagName").String() != "CANVAS" {
			return nil
		}
		if keys := e.Get("target").Get("parentNode").Call("querySelector", "textarea"); keys.Truthy() {
			keys.Call("focus", map[string]any{"preventScroll": true})
		}
		return nil
	}))
}
