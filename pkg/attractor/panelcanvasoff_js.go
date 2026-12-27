//go:build js && wasm && !canvasonly && !hybrid

package attractor

// panelCanvasStart reports that this page's panel is its elements, painted by
// the browser. The hybrid build's draws them (panelcanvas_js.go).
func panelCanvasStart() bool { return false }
