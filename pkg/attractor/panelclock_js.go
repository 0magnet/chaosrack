//go:build js && wasm && !canvasonly

package attractor

// pclock is the page's panel clock, advanced by renderLoop.
var pclock panelClock
