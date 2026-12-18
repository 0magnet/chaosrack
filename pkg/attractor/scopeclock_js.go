//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"time"
)

// generateScopeClock walks the tour into the trace buffer (ClockTrace).
func generateScopeClock() {
	vertices := sim.vertBuf[:sim.steps*4]
	invN := float32(1) / float32(sim.steps-1)
	if !ClockTrace(clockNow(), sim.steps, func(i int, x, y float64) {
		j := i * 4
		vertices[j], vertices[j+1] = float32(x), float32(y)
		vertices[j+2] = 0 // a scope screen is flat; the pipeline is 3-D anyway
		vertices[j+3] = float32(i) * invN
	}) {
		return
	}
	gpu.uploadVerticesOnly(vertices, gpu.drawMode, sim.steps)
}

// clockZone is the browser's time zone as the clock last asked it.
var clockZone struct {
	loc   *time.Location
	asked time.Time
}

// clockNow is the time in the browser's own zone. time.Local is not to be
// relied on in a page: TinyGo's is UTC, and Go's is fixed at load, so a
// daylight saving change would go unseen. The zone is asked once a minute.
func clockNow() time.Time {
	now := time.Now()
	if clockZone.loc == nil || now.Sub(clockZone.asked) > time.Minute || now.Before(clockZone.asked) {
		off := -js.Global().Get("Date").New().Call("getTimezoneOffset").Int() * 60
		clockZone.loc, clockZone.asked = time.FixedZone("", off), now
	}
	return now.In(clockZone.loc)
}

func init() {
	registerGenerate("scopeclock", generateScopeClock)
}
