//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"runtime"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// gridRing is the points of a cell's own path, on the GPU as the ring trail
// keeps its (ring_js.go): a frame writes the points it ran and no others, so
// that sixteen trails cost about what one does.
type gridRing struct {
	pts    [][3]float32 // as the model has them, by slot
	head   int          // the slot written next, which holds the oldest point
	filled int
	fresh  int // how many of the newest are not on the GPU yet

	verts  []float32 // as drawn: fitted and centered, with the slot's share of the ring
	dwell  []float32
	mean   float32 // the mean step between points, for the dwell
	fit    GridPathFit
	center [3]float32
	even   bool

	few      bool // the points repeat a few places (GridCloudFew)
	distinct map[[3]float32]struct{}

	vbuf, dbuf, vao js.Value
	room            int // points the buffers have room for
}

// reset empties the ring and gives it n slots.
func (r *gridRing) reset(n int) {
	if len(r.pts) != n {
		// A last vertex repeats the first, so a line crosses the seam.
		r.pts, r.verts, r.dwell = make([][3]float32, n), make([]float32, (n+1)*4), make([]float32, n+1)
	}
	r.head, r.filled, r.fresh = 0, 0, 0
}

// put writes one point over the oldest.
func (r *gridRing) put(p [3]float32) {
	r.pts[r.head] = p
	r.head = (r.head + 1) % len(r.pts)
	r.filled = min(r.filled+1, len(r.pts))
	r.fresh = min(r.fresh+1, len(r.pts))
}

// newest is the point put k points ago.
func (r *gridRing) newest(k int) ([3]float32, bool) {
	if k >= r.filled {
		return [3]float32{}, false
	}
	size := len(r.pts)
	return r.pts[(r.head-1-k+2*size)%size], true
}

// bake works out the vertices of n slots from the one at.
func (r *gridRing) bake(at, n int) {
	size := len(r.pts)
	inv := float32(1) / float32(max(size-1, 1))
	for k := range n {
		i := (at + k) % size
		p := r.fit.At(r.pts[i])
		j := i * 4
		r.verts[j], r.verts[j+1], r.verts[j+2], r.verts[j+3] = p[0]-r.center[0], p[1]-r.center[1], p[2]-r.center[2], float32(i)*inv
	}
	copy(r.verts[size*4:], r.verts[:4])
	r.verts[size*4+3] = float32(size) * inv
}

// dwellSet sets the dwell of n slots from the one at, as uploadDwell does.
func (r *gridRing) dwellSet(at, n int) {
	size := len(r.pts)
	step := func(i int) float32 {
		a, b := (i+size-1)%size*4, i*4
		dx, dy, dz := r.verts[b]-r.verts[a], r.verts[b+1]-r.verts[a+1], r.verts[b+2]-r.verts[a+2]
		return float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
	}
	var total float32
	for k := range n {
		d := step((at + k) % size)
		r.dwell[(at+k)%size] = d
		total += d
	}
	if mean := total / float32(max(n, 1)); n == r.filled || r.mean <= 0 {
		r.mean = max(mean, 1e-6)
	} else {
		r.mean += (mean - r.mean) * 0.1
	}
	for k := range n {
		i := (at + k) % size
		if r.even {
			r.dwell[i] = 1
			continue
		}
		r.dwell[i] = min(max(r.mean/(r.dwell[i]+r.mean*0.15), 0.25), 1.8)
	}
	r.dwell[size] = r.dwell[0]
}

// draw puts what is new on the GPU and draws the ring as mode: a line from its
// oldest point to its newest, or its points.
func (r *gridRing) draw(mode js.Value, line bool, fit GridPathFit) {
	size := len(r.pts)
	if r.filled < 2 {
		return
	}
	if beam.capturing { // drawn by the lattice: recorded, oldest point first
		out := make([]float32, r.filled*4)
		for k := range r.filled {
			p := fit.At(r.pts[(r.head-r.filled+k+size)%size])
			copy(out[k*4:], []float32{p[0], p[1], p[2], float32(k) / float32(size-1)})
		}
		gpu.uploadVerticesOnly(out, mode, r.filled)
		return
	}
	gl := glctx.GL
	n := r.fresh
	if r.fit != fit || r.center != sim.centerOffset || r.even != gpu.dwell.even || r.room != size {
		r.fit, r.center, r.even = fit, sim.centerOffset, gpu.dwell.even
		n = r.filled
	}
	at := (r.head - n + size) % size
	r.bake(at, n)
	r.dwellSet(at, n)
	r.fresh = 0
	if !r.vbuf.Truthy() {
		r.vbuf, r.dbuf = gl.Call("createBuffer"), gl.Call("createBuffer")
		r.vao = gridPathLayout(r.vbuf, r.dbuf)
	}
	glctx.VertexArrayBind(r.vao)
	gpu.traceArray = r.vao
	if r.room != size {
		gl.Call("bindBuffer", glctx.Types.ArrayBuffer, r.vbuf)
		gl.Call("bufferData", glctx.Types.ArrayBuffer, (size+1)*16, glctx.Types.DynamicDraw)
		gl.Call("bindBuffer", glctx.Types.ArrayBuffer, r.dbuf)
		gl.Call("bufferData", glctx.Types.ArrayBuffer, (size+1)*4, glctx.Types.DynamicDraw)
		r.room = size
	}
	send := func(from, count int) {
		paths.send(r.vbuf, r.verts[from*4:(from+count)*4], from*16)
		paths.send(r.dbuf, r.dwell[from:from+count], from*4)
	}
	if at+n <= size {
		send(at, n)
	} else {
		send(at, size-at)
		send(0, at+n-size)
	}
	send(size, 1)
	runtime.KeepAlive(r)

	shown := r.filled
	if style.trailModFrac < 0.999 && shown > 2 {
		shown = max(int(float32(shown)*style.trailModFrac), 2)
	}
	if r.few {
		shown = min(shown, gridCloudFewDrawn)
	}
	if !line {
		gpu.u.trailHead.set1f(0) // as the shared cloud is colored
	} else {
		gpu.u.trailHead.set1f(float32(r.head) / float32(max(size-1, 1)))
	}
	first := (r.head - shown + size) % size
	if first+shown <= size {
		gpu.traceDraw(mode, first, shown)
		return
	}
	seam := 0
	if line {
		seam = 1
	}
	if count := size - first + seam; count > 1 || !line {
		gpu.traceDraw(mode, first, count)
	}
	if count := first + shown - size; count > 1 || !line {
		gpu.traceDraw(mode, 0, count)
	}
}

// gridPathLayout is the trail's vertex layout over buffers of a path's own.
func gridPathLayout(verts, dwell js.Value) js.Value {
	gl := glctx.GL
	vao := glctx.VertexArrayCreate()
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, verts)
	gl.Call("vertexAttribPointer", gpu.aPosition, 3, glctx.Types.Float, false, 16, 0)
	gl.Call("enableVertexAttribArray", gpu.aPosition)
	gl.Call("vertexAttribPointer", gpu.aTrailT, 1, glctx.Types.Float, false, 16, 12)
	gl.Call("enableVertexAttribArray", gpu.aTrailT)
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, dwell)
	gl.Call("vertexAttribPointer", gpu.aDwell, 1, glctx.Types.Float, false, 0, 0)
	gl.Call("enableVertexAttribArray", gpu.aDwell)
	return vao
}

// send writes part of a GL buffer from the byte at.
func (g *gridPaths) send(buf js.Value, part []float32, at int) {
	if len(part) == 0 {
		return
	}
	if len(part) > g.jsRoom {
		g.jsRoom = max(len(part), 4096)
		g.jsBytes = js.Global().Get("Uint8Array").New(g.jsRoom * 4)
	}
	bytes := g.jsBytes.Call("subarray", 0, len(part)*4)
	js.CopyBytesToJS(bytes, glctx.Bytes(part))
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, buf)
	glctx.GL.Call("bufferSubData", glctx.Types.ArrayBuffer, at, bytes)
}
