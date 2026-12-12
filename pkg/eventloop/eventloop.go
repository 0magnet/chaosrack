// Package eventloop lets a busy goroutine give a browser's event loop its
// turn.
//
// Go on js/wasm returns to the browser only once every goroutine is blocked,
// and a timer that is already due does not block. Loops on tickers whose work
// takes longer than their periods (the rack's frames, scopes and model on a
// slow machine) then keep the page's one thread for ever, and the page
// freezes: no input, no drawing. A loop that calls Yield once a turn waits
// for the browser between turns. See the Go runtime's handleEvent and
// beforeIdle (runtime/lock_js.go).
package eventloop
