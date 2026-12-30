//go:build js && wasm && !canvasonly

package cardwork

import (
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// Card is the graphics card, in a WebGL context of its own so that nothing it
// does is seen in the page's.
type Card struct {
	// GL is the context, once it is Ready.
	GL js.Value

	texture  js.Value
	programs map[string]*Program
	under    []*run     // what the card is at, the first given first
	free     []js.Value // buffers for the next
	bytes    js.Value
	frame    time.Time
	given    float64  // how much of this frame's share is given away
	none     bool     // there is no card, or it cannot do this
	target   js.Value // the framebuffer with texture
	staged   *Staged
	aside    js.Value // the extension that compiles without waiting
	clock    js.Value // and the one that says how long the card took
}

// Program is one of a card's.
type Program struct {
	// Where are its uniforms.
	Where map[string]js.Value

	name    string
	program js.Value
	shaders []js.Value
	ready   bool
	broken  bool
	points  float64 // how many it is given at a time
	most    float64 // and may be, 0 for Most
	runs    int     // how many it has been given
}

// run is points a card has been given.
type run struct {
	of     *Program
	count  int
	take   func(got []byte)
	done   func() // for one that nothing is taken of
	lost   func()
	buffer js.Value
	fence  js.Value
	query  js.Value // what it took the card
	timed  bool
	given  time.Time
}

const (
	// Most is how many points a run may have, and wide how wide the texture is
	// that they are run in.
	Most = wide * high
	wide = 512
	high = 512
	// first is how many a new program is given.
	first = 4096
	// Few is the least it is given at a time: with fewer it is not quicker, as the
	// slowest of them takes as long. share is its milliseconds of a frame.
	Few   = 4096
	share = 6.0
	// late is after how long it is given less, where it has no clock.
	late = 40 * time.Millisecond
	// timedAll is how many of a program's runs are timed, and timedSome that one of
	// so many is from then on: to ask for the time holds the page up.
	timedAll, timedSome = 12, 4
)

const vertex = `#version 300 es
void main() {
  gl_Position = vec4(vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2)) * 2.0 - 1.0, 0.0, 1.0);
}`

// Head begins a program. Its uniform grid is how many points there are across the
// whole and which is the first of this run, and at() is the pixel's: its column
// and its row from the top.
const Head = headAt + `out vec4 color;
`

const headAt = `#version 300 es
precision highp float;
precision highp int;
uniform vec2 grid;
vec2 at() {
  float i = grid.y + floor(gl_FragCoord.y) * min(grid.x, 512.0) + floor(gl_FragCoord.x);
  float row = floor((i + 0.5) / grid.x);
  return vec2(i - row * grid.x, row);
}
`

// Ready reports whether there is a card for it, and makes it ready.
func (d *Card) Ready() bool {
	if d.none || d.GL.Truthy() {
		return !d.none
	}
	d.none = true
	canvas := js.Undefined()
	if made := js.Global().Get("OffscreenCanvas"); made.Truthy() {
		canvas = made.New(1, 1)
	} else if doc := js.Global().Get("document"); doc.Truthy() {
		canvas = doc.Call("createElement", "canvas")
	}
	if !canvas.Truthy() {
		return false
	}
	gl := canvas.Call("getContext", "webgl2")
	if !gl.Truthy() || gl.Call("getParameter", gl.Get("MAX_FRAGMENT_UNIFORM_VECTORS")).Int() < 256 {
		return false
	}
	d.GL, d.none = gl, false
	d.aside = gl.Call("getExtension", "KHR_parallel_shader_compile")
	d.clock = gl.Call("getExtension", "EXT_disjoint_timer_query_webgl2")
	d.programs = map[string]*Program{}
	d.texture, d.target = gl.Call("createTexture"), gl.Call("createFramebuffer")
	gl.Call("bindTexture", gl.Get("TEXTURE_2D"), d.texture)
	gl.Call("texStorage2D", gl.Get("TEXTURE_2D"), 1, gl.Get("RGBA8"), wide, high)
	gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), d.target)
	gl.Call("framebufferTexture2D", gl.Get("FRAMEBUFFER"), gl.Get("COLOR_ATTACHMENT0"), gl.Get("TEXTURE_2D"), d.texture, 0)
	gl.Call("bindVertexArray", gl.Call("createVertexArray"))
	d.bytes = js.Global().Get("Uint8Array").New(4 * Most)
	return true
}

// Frame takes back what the card has done, and reports whether there still is
// one. It may be called many times a frame.
func (d *Card) Frame() bool {
	if !d.Ready() {
		return false
	}
	if d.GL.Call("isContextLost").Bool() {
		d.none = true
		for _, r := range d.under {
			if r.lost != nil {
				r.lost()
			}
		}
		d.under = nil
		return false
	}
	if now := time.Now(); now.Sub(d.frame) >= 2*time.Millisecond { // or it is the same one, for another cell of the Grid
		d.frame, d.given = now, 0
	}
	d.take()
	return true
}

// Spare is whether the card may be given more in this frame.
func (d *Card) Spare() bool { return d.given < 1 }

// Program is the one of that name, or nil while it is being compiled and where the
// card does not take it.
func (d *Card) Program(name string, source func() string) *Program {
	gl, p := d.GL, d.programs[name]
	if p == nil {
		p = &Program{name: name, program: gl.Call("createProgram"), points: first, Where: map[string]js.Value{}}
		d.programs[name] = p
		for _, part := range [2][2]string{{"VERTEX_SHADER", vertex}, {"FRAGMENT_SHADER", source()}} {
			shader := gl.Call("createShader", gl.Get(part[0]))
			gl.Call("shaderSource", shader, part[1])
			gl.Call("compileShader", shader)
			gl.Call("attachShader", p.program, shader)
			p.shaders = append(p.shaders, shader)
		}
		gl.Call("linkProgram", p.program)
	}
	switch {
	case p.broken:
		return nil
	case p.ready:
		return p
	case d.aside.Truthy() && !gl.Call("getProgramParameter", p.program, d.aside.Get("COMPLETION_STATUS_KHR")).Bool():
		return nil
	case !gl.Call("getProgramParameter", p.program, gl.Get("LINK_STATUS")).Bool():
		p.broken = true
		for _, shader := range p.shaders {
			js.Global().Get("console").Call("warn", "cardwork: "+name+": "+gl.Call("getShaderInfoLog", shader).String())
		}
		return nil
	}
	p.ready = true
	return p
}

// Points is how many points p is best given at a time.
func (p *Program) Points() int { return int(p.points) }

// Use has p be the program that Set and Run are for.
func (d *Card) Use(p *Program) { d.GL.Call("useProgram", p.program) }

// At is where p's uniform is.
func (d *Card) At(p *Program, name string) js.Value {
	at, known := p.Where[name]
	if !known {
		at = d.GL.Call("getUniformLocation", p.program, name)
		p.Where[name] = at
	}
	return at
}

// Set sets a uniform of floats by the call for its kind.
func (d *Card) Set(p *Program, name, kind string, v ...float64) {
	if at := d.At(p, name); at.Truthy() && len(v) > 0 {
		f := make([]float32, len(v))
		for i := range v {
			f[i] = float32(v[i])
		}
		d.GL.Call(kind, at, glctx.SliceToTypedArray(f))
	}
}

// Run has p, which is in use, run count points of a grid side across, from the one
// numbered from. take is given its answers, or lost is called where the card is.
func (d *Card) Run(p *Program, side, from, count int, take func(got []byte), lost func()) {
	gl := d.GL
	r := &run{of: p, count: count, take: take, lost: lost}
	across, rows := d.draw(r, side, from, count)
	pack := gl.Get("PIXEL_PACK_BUFFER")
	if n := len(d.free); n > 0 {
		r.buffer, d.free = d.free[n-1], d.free[:n-1]
		gl.Call("bindBuffer", pack, r.buffer)
	} else {
		r.buffer = gl.Call("createBuffer")
		gl.Call("bindBuffer", pack, r.buffer)
	}
	gl.Call("bufferData", pack, 4*across*rows, gl.Get("STREAM_READ"))
	gl.Call("readPixels", 0, 0, across, rows, gl.Get("RGBA"), gl.Get("UNSIGNED_BYTE"), 0)
	d.send(r)
}

// draw has the card do r, points of a grid side across from the one numbered from,
// and says how many are across and up in the texture.
func (d *Card) draw(r *run, side, from, points int) (across, rows int) {
	gl, p := d.GL, r.of
	d.given += float64(r.count) / p.points
	across = min(side, wide)
	rows = (points + across - 1) / across
	d.Set(p, "grid", "uniform2fv", float64(side), float64(from))
	gl.Call("viewport", 0, 0, across, rows)
	r.given = time.Now()
	p.runs++
	r.timed = d.clock.Truthy() && (p.runs <= timedAll || p.runs%timedSome == 0)
	if r.timed {
		r.query = gl.Call("createQuery")
		gl.Call("beginQuery", d.clock.Get("TIME_ELAPSED_EXT"), r.query)
	}
	gl.Call("drawArrays", gl.Get("TRIANGLES"), 0, 3)
	if r.timed {
		gl.Call("endQuery", d.clock.Get("TIME_ELAPSED_EXT"))
	}
	return across, rows
}

// send has r be one of those that the card is at.
func (d *Card) send(r *run) {
	r.fence = d.GL.Call("fenceSync", d.GL.Get("SYNC_GPU_COMMANDS_COMPLETE"), 0)
	d.GL.Call("flush")
	d.under = append(d.under, r)
}

// take gives out what the card has finished.
func (d *Card) take() {
	gl := d.GL
	for len(d.under) > 0 {
		r := d.under[0]
		if gl.Call("getSyncParameter", r.fence, gl.Get("SYNC_STATUS")).Int() != gl.Get("SIGNALED").Int() {
			return
		}
		d.under = d.under[1:]
		if r.timed || !d.clock.Truthy() {
			d.pace(r)
		}
		gl.Call("deleteSync", r.fence)
		if r.take == nil {
			r.done() // it left what it did in the Staged's textures
			continue
		}
		got := make([]byte, 4*r.count)
		part := d.bytes.Call("subarray", 0, len(got))
		gl.Call("bindBuffer", gl.Get("PIXEL_PACK_BUFFER"), r.buffer)
		gl.Call("getBufferSubData", gl.Get("PIXEL_PACK_BUFFER"), 0, part)
		js.CopyBytesToGo(got, part)
		d.free = append(d.free, r.buffer)
		r.take(got)
	}
}

// pace has the next points be as many as the card runs in its share, going by r, or
// fewer where nothing says how long that took and it was not soon back.
func (d *Card) pace(r *run) {
	more := 1.25
	if time.Since(r.given) > late {
		more = 0.6
	}
	if gl := d.GL; r.query.Truthy() {
		if gl.Call("getQueryParameter", r.query, gl.Get("QUERY_RESULT_AVAILABLE")).Bool() && !gl.Call("getParameter", d.clock.Get("GPU_DISJOINT_EXT")).Bool() {
			took := gl.Call("getQueryParameter", r.query, gl.Get("QUERY_RESULT")).Float() * 1e-6
			more = float64(r.count) * share / max(took, 1e-3) / r.of.points
		}
		gl.Call("deleteQuery", r.query)
	}
	r.of.points = min(max(r.of.points*min(max(more, 0.4), 1.6), Few), max(Most, r.of.most))
}
