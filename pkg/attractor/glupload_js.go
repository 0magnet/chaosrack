//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"runtime"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
)

func (r *renderer) updateGradientRange(vertices []float32) {
	stride := r.stride
	if !r.ready || len(vertices) < stride {
		return
	}
	minX := float32(math.MaxFloat32)
	maxX := float32(-math.MaxFloat32)
	minY := float32(math.MaxFloat32)
	maxY := float32(-math.MaxFloat32)
	minZ := float32(math.MaxFloat32)
	maxZ := float32(-math.MaxFloat32)
	// Stop on the last full vertex; otherwise vertices[i+1] / [i+2]
	// index past the slice end when len(vertices) isn't a multiple
	// of stride (happens transiently while a buffer is repopulated).
	for i := 0; i+2 < len(vertices); i += stride {
		if vertices[i] < minX {
			minX = vertices[i]
		}
		if vertices[i] > maxX {
			maxX = vertices[i]
		}
		if vertices[i+1] < minY {
			minY = vertices[i+1]
		}
		if vertices[i+1] > maxY {
			maxY = vertices[i+1]
		}
		if vertices[i+2] < minZ {
			minZ = vertices[i+2]
		}
		if vertices[i+2] > maxZ {
			maxZ = vertices[i+2]
		}
	}
	r.gradientRange = [6]float32{minX, maxX, minY, maxY, minZ, maxZ}
	r.gradientRangeSend()
}

// gradientRangeSend writes the gradient's extents to the program.
func (r *renderer) gradientRangeSend() {
	if !r.ready {
		return
	}
	for i, u := range [...]js.Value{r.u.minX, r.u.maxX, r.u.minY, r.u.maxY, r.u.minZ, r.u.maxZ} {
		glctx.GL.Call("uniform1f", u, float64(r.gradientRange[i]))
	}
}

// centerWarm is warmCenter's run ahead: whether a frame being generated is
// one of its, and the sum and count of the vertices they made.
var centerWarm struct {
	on  bool
	sum [3]float64
	n   int
}

// centerWarmFrames and centerWarmBudget bound warmCenter: the frames the
// center is the mean of, and the time it may take to make them.
const (
	centerWarmFrames = 30
	centerWarmBudget = 12 * time.Millisecond
)

// warmCenter finds where a model that has just appeared is centered before
// its first frame is drawn, by running its generator ahead for up to
// centerWarmFrames frames, measuring and drawing none of them.
//
// It used to be found while the model was on screen: for the first thirty
// frames the center was each frame's own trail's mean, and a trail is a
// different stretch of the attractor every frame, so the figure shook from
// side to side until the center was frozen — at one frame's mean, which is
// not the attractor's. Run ahead, the center is the mean of all of those
// frames at once, and the figure is still from its first frame. The model
// is that much further along its trajectory, past its transient, which it
// would have spent those frames on anyway. Bounded in time, so a slow model
// (the equation engine) does not stall the switch: it takes what it made.
func warmCenter(gen func()) {
	centerWarm.on, centerWarm.sum, centerWarm.n = true, [3]float64{}, 0
	start := time.Now()
	for k := 0; k < centerWarmFrames && (k < 2 || time.Since(start) < centerWarmBudget); k++ {
		gen()
		// A model that finds its own center (the hyperchaotic Sprott cases,
		// the turtle) has: its answer stands.
		if sim.centerReady {
			centerWarm.on = false
			return
		}
	}
	centerWarm.on = false
	if centerWarm.n > 0 {
		if inv := 1 / float64(centerWarm.n); !sim.centerHeld {
			sim.centerOffset = [3]float32{float32(centerWarm.sum[0] * inv), float32(centerWarm.sum[1] * inv), float32(centerWarm.sum[2] * inv)}
		}
		sim.centerReady, sim.centerHeld = true, true
		return
	}
	// Nothing came through uploadVerticesOnly: centered the old way, and
	// not run ahead again.
	sim.centerWarmup = 1
}

// vertRoomMake makes the arrays a frame's vertices are uploaded from, n
// floats long.
func (r *renderer) vertRoomMake(n int) {
	r.vertRoom = n
	r.vertU8 = js.Global().Get("Uint8Array").New(n * 4)
	r.vertF32 = js.Global().Get("Float32Array").New(r.vertU8.Get("buffer"), 0, n)
}

// uploadVerticesOnly uploads vertex data and draws with drawArrays (no index buffer).
// Subtracts a stable centerOffset (computed once on mode change) so rotations work naturally.
// Uses persistent JS typed arrays for zero per-frame JS allocation.
func (r *renderer) uploadVerticesOnly(vertices []float32, drawMode js.Value, count int) {
	r.lights = r.lightsNext
	r.ownColors, r.ownColorsNext = r.ownColorsNext, false
	n := len(vertices) / 4
	// A frame of warmCenter's: measured, not drawn.
	if centerWarm.on {
		for i := 0; i < len(vertices); i += 4 {
			centerWarm.sum[0] += float64(vertices[i])
			centerWarm.sum[1] += float64(vertices[i+1])
			centerWarm.sum[2] += float64(vertices[i+2])
		}
		centerWarm.n += n
		return
	}
	if n > 0 {
		// A model warmCenter could not run ahead: centered on each frame's
		// trail until it settles, as before.
		if sim.centerHeld {
			sim.centerReady = true
		}
		if !sim.centerReady {
			sim.centerWarmup++
			var cx, cy, cz float32
			for i := 0; i < len(vertices); i += 4 {
				cx += vertices[i]
				cy += vertices[i+1]
				cz += vertices[i+2]
			}
			inv := 1.0 / float32(n)
			sim.centerOffset = [3]float32{cx * inv, cy * inv, cz * inv}
			if sim.centerWarmup >= 30 {
				sim.centerReady, sim.centerHeld = true, true
			}
		}
		for i := 0; i < len(vertices); i += 4 {
			vertices[i] -= sim.centerOffset[0]
			vertices[i+1] -= sim.centerOffset[1]
			vertices[i+2] -= sim.centerOffset[2]
		}
	}
	// The beam draws this frame (beammode_js.go): the figure is recorded for it,
	// and not drawn whole.
	if beam.capturing {
		r.verts = vertices
		r.uploadSeq++
		r.stride = 4
		r.lastTrace.mode, r.lastTrace.first, r.lastTrace.n, r.lastTrace.ok = drawMode, 0, count, count > 1
		return
	}
	r.verts = vertices
	r.uploadSeq++
	r.stride = 4
	// The buffer no longer holds a static mesh: the next static draw has to
	// upload its own again. Without this, Custom switched from surface to flow
	// and back redrew "the cached surface" out of a buffer the trail had since
	// overwritten, and nothing came back.
	r.staticDirty = true
	glctx.VertexArrayBind(r.vaoTrail)
	r.traceArray = r.vaoTrail
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, r.vbuf)
	if len(vertices) > r.vertRoom { // a figure larger than the trail
		r.vertRoomMake(len(vertices) * 5 / 4)
	}
	js.CopyBytesToJS(r.vertU8, glctx.Bytes(vertices))
	runtime.KeepAlive(vertices)
	glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, r.vertF32, glctx.Types.StaticDraw)
	gpu.uploadDwell(vertices, n)
	r.u.trailHead.set1f(0) // scan frames are head-less (ring mode sets its own)
	// Audio-modulated trail length: draw only the most-recent frac·count points
	// (a shorter line-strip tail) — no buffer realloc. frac==1 draws it all.
	first := 0
	drawN := count
	if style.trailModFrac < 0.999 && count > 2 {
		drawN = max(int(float32(count)*style.trailModFrac), 2)
		first = count - drawN
	}
	r.lastDrawn = drawN
	r.lastTrace.mode, r.lastTrace.first, r.lastTrace.n, r.lastTrace.ok = drawMode, first, drawN, true
	r.traceDraw(drawMode, first, drawN)
}

func (r *renderer) uploadDwell(vertices []float32, n int) {
	if n < 2 {
		return
	}
	if len(r.dwell.buf) != n {
		r.dwell.buf = make([]float32, n)
		r.dwell.u8 = js.Global().Get("Uint8Array").New(n * 4)
		r.dwell.f32 = js.Global().Get("Float32Array").New(r.dwell.u8.Get("buffer"), 0, n)
	}
	if len(r.lights) == n {
		for i, light := range r.lights {
			r.dwell.buf[i] = linedraw.LightDwell(light)
		}
		r.sendDwell()
		return
	}
	if r.dwell.even {
		for i := range r.dwell.buf {
			r.dwell.buf[i] = 1
		}
		r.sendDwell()
		return
	}
	// mean step distance (squared math avoided: one sqrt per point)
	var total float32
	for i := 1; i < n; i++ {
		a, b := (i-1)*4, i*4
		dx := vertices[b] - vertices[a]
		dy := vertices[b+1] - vertices[a+1]
		dz := vertices[b+2] - vertices[a+2]
		d := float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
		r.dwell.buf[i] = d
		total += d
	}
	mean := total / float32(n-1)
	if mean <= 0 {
		mean = 1e-6
	}
	r.dwell.buf[0] = 1
	for i := 1; i < n; i++ {
		w := mean / (r.dwell.buf[i] + mean*0.15) // 1.0 at mean speed, ≤~6.7 when parked
		if w > 1.8 {
			w = 1.8
		} else if w < 0.25 {
			w = 0.25
		}
		r.dwell.buf[i] = w
	}
	r.sendDwell()
}

// sendDwell puts the dwell on the GPU.
func (r *renderer) sendDwell() {
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, r.dwell.gl)
	js.CopyBytesToJS(r.dwell.u8, glctx.Bytes(r.dwell.buf))
	glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, r.dwell.f32, glctx.Types.DynamicDraw)
}

// uploadBuffersIndexed uploads and draws with drawElements.
// Uses packed stride-0 (xyz only), with the trail attribute off.
//
// Only does the full upload (bufferData with
// fresh SliceToTypedArray allocations) when gpu.staticDirty is set
// — i.e. on mode change, param change, or Reset. For all other
// frames we go straight to drawElements with the still-bound
// buffers, eliminating the per-frame CPU cost of regenerating the
// JS typed arrays and pushing identical data to the GPU.
func (r *renderer) uploadBuffersIndexed(vertices []float32, indices []uint16, drawMode js.Value) {
	r.lights = nil
	if beam.capturing { // recorded for the beam, as uploadVerticesOnly does
		r.verts, r.indices = vertices, indices
		r.uploadSeq++
		r.stride = 3
		r.staticDirty = true
		return
	}
	if r.staticDirty {
		r.verts = vertices
		r.indices = indices
		r.uploadSeq++
		r.stride = 3
		r.bindStatic()
		glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, r.vbuf)
		glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, glctx.SliceToTypedArray(r.verts), glctx.Types.StaticDraw)
		glctx.GL.Call("bufferData", glctx.Types.ElementArrayBuffer, glctx.SliceToTypedArray(r.indices), glctx.Types.StaticDraw)
		r.staticDirty = false
	} else {
		r.bindStatic()
	}
	r.indexMode = drawMode
	r.traceDrawElements(drawMode, len(r.indices))
}

// staticGeomCached reports that the geometry already on the GPU is still what
// this frame wants, and draws it.
//
// The static models — the polyhedra, sphere, torus, globe, magnetosphere and a
// loaded STL — are a fixed mesh built from knob values, and every control that
// feeds one sets gpu.staticDirty when it moves. uploadBuffersIndexed has always
// known that, and skipped the upload while the flag was clear. What it could
// not skip was the build: the generators handed it a freshly computed mesh on
// every frame and it threw all of them away but the first.
//
// That was the larger half of the cost. Building the globe's mesh is several
// thousand sin/cos and a few thousand appends, sixty times a second, to produce
// bytes identical to the ones already in the buffer. Under TinyGo's collector
// it was also most of the garbage in the program: profiling the browser put
// 45% of all allocation in globe.generate alone, and the collector then stopped
// the frame for 66-100ms about every 400ms to sweep up after it, which is
// exactly the stutter that could be seen.
//
// So the generators now ask this first and return if the answer is yes.
func (r *renderer) staticGeomCached(drawMode js.Value) bool {
	if r.staticDirty || beam.capturing {
		return false
	}
	r.bindStatic()
	r.indexMode = drawMode
	r.traceDrawElements(drawMode, len(r.indices))
	return true
}

// bindStatic points the trace program at the static mesh: packed xyz with
// its indices, the trail and dwell attributes constant. Again on every draw
// rather than once an upload, because the passes drawn between bind arrays
// of their own.
func (r *renderer) bindStatic() {
	r.lights = nil
	glctx.VertexArrayBind(r.vaoStatic)
}

// setGradientRange sets the gradient's normalizing extents directly, for
// geometry whose bounds are known BY CONSTRUCTION rather than found by
// scanning it.
//
// updateGradientRange scans the vertex buffer, and its doc comment says why it
// is only called on a mode or parameter change: it is an O(n) pass over up to
// twenty thousand points and it is not per-frame work. That is fine for a model
// whose shape is settled by the time the mode is entered, and wrong for one
// built from live audio — the scan runs on the PREVIOUS model's vertices,
// because the new mode has not drawn yet, and the gradient then normalizes the
// new geometry against the old one's bounds. A waterfall entered from an
// attractor was colored across whatever slice of the colormap its coordinates
// happened to fall in inside the attractor's range, which is how six distinct
// colormaps all came out looking like one flat tint.
//
// A surface with known bounds does not need the scan at all. centerOffset is
// subtracted because uploadVerticesOnly subtracts it from the vertices, so the
// bounds have to move with them or they describe a figure that is no longer
// where it was.
func (r *renderer) setGradientRange(minX, maxX, minY, maxY, minZ, maxZ float32) {
	if !r.ready {
		return
	}
	c := &sim.centerOffset
	r.gradientRange = [6]float32{minX - c[0], maxX - c[0], minY - c[1], maxY - c[1], minZ - c[2], maxZ - c[2]}
	r.gradientRangeSend()
}

// uploadPath uploads and draws a beam's path as one line, each vertex as bright
// as lights says: the brighter lines are over the dimmer, as on a tube, and
// where it is blanked nothing is drawn.
func (r *renderer) uploadPath(vertices, lights []float32) {
	r.lightsNext = lights
	r.uploadVerticesOnly(vertices, glctx.Types.LineStrip, len(lights))
	r.lightsNext = nil
}

// blendMax is GL's MAX blend equation.
const blendMax = 0x8008

// litBegin has what is drawn next stand out where it is brighter than what is
// there, whichever is nearer, for a path with lights or points with colors of their own;
// the answer undoes it.
func (r *renderer) litBegin() func() {
	if r.lights == nil && !r.ownColors {
		return func() {}
	}
	gl := glctx.GL
	gl.Call("disable", glctx.Types.DepthTest)
	gl.Call("enable", glctx.Types.Blend)
	gl.Call("blendEquation", blendMax)
	return func() {
		gl.Call("blendEquation", glctx.Types.FuncAdd)
		gl.Call("disable", glctx.Types.Blend)
		gl.Call("enable", glctx.Types.DepthTest)
	}
}
