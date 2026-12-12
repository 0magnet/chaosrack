//go:build js

package eventloop

import "syscall/js"

// Yield waits for the browser's event loop to run once.
func Yield() {
	ch := make(chan struct{})
	var f js.Func
	f = js.FuncOf(func(js.Value, []js.Value) any {
		f.Release()
		close(ch)
		return nil
	})
	js.Global().Call("setTimeout", f, 0)
	<-ch
}
