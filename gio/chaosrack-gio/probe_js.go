//go:build gio && js

package main

import (
	"net/url"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// probeServe has window.rackprobe(line) answer what the rack in the window is
// asked, as a promise, on a page opened with ?probe: `chaosrack uitool hands`.
func probeServe() <-chan rackcanvas.ProbeRequest {
	q, err := url.ParseQuery(strings.TrimPrefix(js.Global().Get("location").Get("search").String(), "?"))
	if err != nil || !q.Has("probe") {
		return nil
	}
	asked := make(chan rackcanvas.ProbeRequest)
	js.Global().Set("rackprobe", js.FuncOf(func(_ js.Value, a []js.Value) any {
		line := a[0].String()
		return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, p []js.Value) any {
			resolve := p[0]
			go func() {
				answer := make(chan string, 1)
				asked <- rackcanvas.ProbeRequest{Line: line, Answer: answer}
				resolve.Invoke(<-answer)
			}()
			return nil
		}))
	}))
	return asked
}
