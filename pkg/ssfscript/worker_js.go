//go:build js && wasm && !canvasonly

package ssfscript

import (
	"errors"
	"sync"
	"syscall/js"
	"time"
)

// workerBudget is how long a frame of a script may run on the page before
// its Worker is stopped.
const workerBudget = 2 * time.Second

// sandbox takes from the Worker what a scene's script has no use for:
// the network and starting more workers. A Worker has no DOM.
const sandbox = `
(function () {
  var names = ["fetch", "XMLHttpRequest", "WebSocket", "EventSource", "importScripts",
    "indexedDB", "caches", "Worker", "SharedWorker", "BroadcastChannel", "WebTransport"];
  for (var i = 0; i < names.length; i++) {
    try {
      Object.defineProperty(self, names[i], { value: undefined, writable: false, configurable: false });
    } catch (e) {
      try { self[names[i]] = undefined; } catch (e2) {}
    }
  }
})();
`

// answer posts each frame's result back, the API's step called on what
// the page sends.
const answer = `
(function (post, step) {
  self.onmessage = function (e) {
    var r;
    try {
      r = step(e.data.dt, e.data.g);
    } catch (x) {
      r = JSON.stringify({ u: {}, c: [], p: ["script.js: " + x] });
    }
    post(r);
  };
})(self.postMessage.bind(self), __ssfStepBound);
`

// workerEngine runs a script in a Web Worker, a frame at a time: a frame
// is sent when the last has come back, and its result read the next.
type workerEngine struct {
	w       js.Value
	url     js.Value
	onMsg   js.Func
	onErr   js.Func
	mu      sync.Mutex
	pending bool
	sentAt  time.Time
	got     string
	fresh   bool
	err     error
}

func newEngine(src string) (engine, error) {
	blob := js.Global().Get("Blob")
	if !blob.Truthy() || !js.Global().Get("Worker").Truthy() {
		return nil, errors.New("script.js needs Web Workers, which this browser does not have")
	}
	b := blob.New([]any{source(sandbox + "\n" + answer + "\n" + src)}, map[string]any{"type": "text/javascript"})
	url := js.Global().Get("URL").Call("createObjectURL", b)
	e := &workerEngine{url: url}
	e.w = js.Global().Get("Worker").New(url)
	e.onMsg = js.FuncOf(func(_ js.Value, a []js.Value) any {
		e.mu.Lock()
		e.got, e.fresh, e.pending = a[0].Get("data").String(), true, false
		e.mu.Unlock()
		return nil
	})
	e.onErr = js.FuncOf(func(_ js.Value, a []js.Value) any {
		msg := "script.js failed"
		if m := a[0].Get("message"); m.Truthy() {
			msg = "script.js: " + m.String()
		}
		a[0].Call("preventDefault")
		e.mu.Lock()
		e.err = errors.New(msg)
		e.mu.Unlock()
		return nil
	})
	e.w.Call("addEventListener", "message", e.onMsg)
	e.w.Call("addEventListener", "error", e.onErr)
	return e, nil
}

func (e *workerEngine) step(dt float64, globals string) (Result, bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.err != nil {
		return Result{}, false, e.err
	}
	if e.pending && time.Since(e.sentAt) > workerBudget {
		e.err = errors.New("script.js took too long: stopped")
		e.w.Call("terminate")
		return Result{}, false, e.err
	}
	var r Result
	ok := false
	if e.fresh {
		e.fresh = false
		var err error
		if r, err = resultParse(e.got); err != nil {
			return Result{}, false, err
		}
		ok = true
	}
	if !e.pending {
		e.pending, e.sentAt = true, time.Now()
		e.w.Call("postMessage", map[string]any{"dt": dt, "g": globals})
	}
	return r, ok, nil
}

func (e *workerEngine) close() {
	e.w.Call("terminate")
	js.Global().Get("URL").Call("revokeObjectURL", e.url)
	e.onMsg.Release()
	e.onErr.Release()
}

// resultParse reads a frame's result as api.js writes it, through the
// browser's JSON rather than encoding/json, which TinyGo's reflection
// makes slow.
func resultParse(s string) (Result, error) {
	var r Result
	var err error
	func() {
		defer func() {
			if p := recover(); p != nil {
				err = errors.New("script.js gave back what is not its result")
			}
		}()
		o := js.Global().Get("JSON").Call("parse", s)
		u := o.Get("u")
		keys := js.Global().Get("Object").Call("keys", u)
		if keys.Length() > 0 {
			r.Uniforms = map[string][]float64{}
		}
		for i := range keys.Length() {
			k := keys.Index(i).String()
			r.Uniforms[k] = floats(u.Get(k))
		}
		c := o.Get("c")
		for i := range c.Length() {
			x := c.Index(i)
			r.Controls = append(r.Controls, Change{
				Op: x.Get("op").String(), Name: x.Get("n").String(), Values: floats(x.Get("v")),
				Dimension: x.Get("d").Int(), Bank: x.Get("b").String(),
			})
		}
		p := o.Get("p")
		for i := range p.Length() {
			r.Prints = append(r.Prints, p.Index(i).String())
		}
	}()
	return r, err
}

func floats(v js.Value) []float64 {
	out := make([]float64, v.Length())
	for i := range out {
		if x := v.Index(i); x.Type() == js.TypeNumber {
			out[i] = x.Float()
		}
	}
	return out
}
