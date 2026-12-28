//go:build js && wasm && !canvasonly

package basin

import (
	"math"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// Card runs the points of maps on the graphics card, some in every frame, in a
// WebGL context of its own so that nothing it does is seen in the page's.
type Card struct {
	gl, texture, boxes js.Value
	laws               map[string]*cardLaw
	under              []*cardRun // what the card is at, the first given first
	free               []js.Value // buffers for the next
	bytes              js.Value
	frame              time.Time
	given              float64  // how much of this frame's share is given away
	none               bool     // there is no card, or it cannot do this
	aside              js.Value // the extension that compiles without waiting
	clock              js.Value // and the one that says how long the card took
}

// cardLaw is a system's program.
type cardLaw struct {
	program js.Value
	shaders []js.Value
	where   map[string]js.Value // nil until it is ready
	broken  bool
	points  float64 // how many it is given at a time
}

// cardRun is points a card has been given.
type cardRun struct {
	chart  *Chart
	span   Span
	buffer js.Value
	fence  js.Value
	query  js.Value // what it took the card
	given  time.Time
}

const (
	// CardSide is how many points across a map is in the end where a card
	// makes it, and cardFirst how many are run at once to begin with.
	CardSide  = 512
	cardFirst = 64
	// cardWide is how wide the texture is that the points are run in, and
	// cardHigh how high.
	cardWide = 512
	cardHigh = 512
	// cardFew is the least it is given at a time: with fewer it is not quicker, as
	// the slowest of them takes as long. cardShare is its milliseconds of a frame.
	cardFew   = 4096
	cardShare = 6.0
	// cardAhead is how many runs of a map it may be given before the first is back.
	cardAhead = 2
	// cardLate is after how long it is given less, where it has no clock.
	cardLate = 40 * time.Millisecond
)

// Ready reports whether there is a card for it, and makes it ready.
func (d *Card) Ready() bool {
	if d.none || d.gl.Truthy() {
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
	d.gl, d.none = gl, false
	d.aside = gl.Call("getExtension", "KHR_parallel_shader_compile")
	d.clock = gl.Call("getExtension", "EXT_disjoint_timer_query_webgl2")
	d.laws = map[string]*cardLaw{}
	d.texture = gl.Call("createTexture")
	gl.Call("bindTexture", gl.Get("TEXTURE_2D"), d.texture)
	gl.Call("texStorage2D", gl.Get("TEXTURE_2D"), 1, gl.Get("RGBA8"), cardWide, cardHigh)
	gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), gl.Call("createFramebuffer"))
	gl.Call("framebufferTexture2D", gl.Get("FRAMEBUFFER"), gl.Get("COLOR_ATTACHMENT0"), gl.Get("TEXTURE_2D"), d.texture, 0)
	d.boxes = gl.Call("createTexture")
	at := gl.Get("TEXTURE_3D")
	gl.Call("bindTexture", at, d.boxes)
	gl.Call("texParameteri", at, gl.Get("TEXTURE_MIN_FILTER"), gl.Get("NEAREST"))
	gl.Call("texParameteri", at, gl.Get("TEXTURE_MAG_FILTER"), gl.Get("NEAREST"))
	gl.Call("texStorage3D", at, 1, gl.Get("R8UI"), boxesAcross, boxesAcross, boxesAcross*cardSets)
	gl.Call("bindVertexArray", gl.Call("createVertexArray"))
	d.bytes = js.Global().Get("Uint8Array").New(4 * cardWide * cardHigh)
	return true
}

// Settle is an Explorer's Settler: it takes back what the card has done, and
// gives it more of c.
func (d *Card) Settle(c *Chart) bool {
	if !d.Ready() {
		return false
	}
	if d.gl.Call("isContextLost").Bool() {
		d.lost()
		return false
	}
	d.frameNote()
	d.take()
	if c.Finished() || c.left == 0 || d.at(c) >= cardAhead {
		return true
	}
	law := d.law(c)
	if law == nil || !c.Known.fits() {
		return false
	}
	if d.given >= 1 {
		return true // the card has its share of this frame
	}
	if !c.Begun() && c.next == 0 {
		first := cardFirst
		for first > c.Side && first*first > 2*int(law.points) {
			first /= 2
		}
		c.round(first)
	}
	want := int(law.points)
	if want < c.left && c.Begun() {
		want = max(want/c.Side, 1) * c.Side
	} else if !c.Begun() {
		want = c.left // a whole map, however coarse, at once
	}
	s := c.Next(min(want, cardWide*cardHigh))
	d.given += float64(s.Count) / law.points
	d.give(c, law, s)
	return true
}

// lost gives up the card, and has what it was at be run again.
func (d *Card) lost() {
	d.none = true
	for _, r := range d.under {
		r.chart.round(r.span.Side)
	}
	d.under = nil
}

// frameNote sees a frame come.
func (d *Card) frameNote() {
	now := time.Now()
	if now.Sub(d.frame) < 2*time.Millisecond {
		return // the same one, another cell of the Grid
	}
	d.frame, d.given = now, 0
}

// at is how many runs of c the card is at.
func (d *Card) at(c *Chart) (n int) {
	for _, r := range d.under {
		if r.chart == c {
			n++
		}
	}
	return n
}

// law is the program for c's system, or nil while it is being compiled and
// where the card does not take it.
func (d *Card) law(c *Chart) *cardLaw {
	name, gl := SystemOf(c.View).Name, d.gl
	law := d.laws[name]
	if law == nil {
		law = &cardLaw{program: gl.Call("createProgram"), points: cardFirst * cardFirst}
		d.laws[name] = law
		for _, part := range [2][2]string{{"VERTEX_SHADER", cardVertex}, {"FRAGMENT_SHADER", cardHead + cardLawOf(SystemOf(c.View)) + cardMain}} {
			shader := gl.Call("createShader", gl.Get(part[0]))
			gl.Call("shaderSource", shader, part[1])
			gl.Call("compileShader", shader)
			gl.Call("attachShader", law.program, shader)
			law.shaders = append(law.shaders, shader)
		}
		gl.Call("linkProgram", law.program)
	}
	switch {
	case law.broken:
		return nil
	case law.where != nil:
		return law
	case d.aside.Truthy() && !gl.Call("getProgramParameter", law.program, d.aside.Get("COMPLETION_STATUS_KHR")).Bool():
		return nil
	case !gl.Call("getProgramParameter", law.program, gl.Get("LINK_STATUS")).Bool():
		law.broken = true
		for _, shader := range law.shaders {
			js.Global().Get("console").Call("warn", "basin: "+name+": "+gl.Call("getShaderInfoLog", shader).String())
		}
		return nil
	}
	law.where = map[string]js.Value{}
	for _, u := range []string{"grid", "view", "slice", "from", "k", "ticks", "unit", "far", "places", "place", "near", "sets", "low", "per", "setEnd", "boxes", "drive"} {
		law.where[u] = gl.Call("getUniformLocation", law.program, u)
	}
	return law
}

// fits reports whether there is room on a card for all the ends.
func (e *Ends) fits() bool {
	places, sets := 0, 0
	for _, end := range e.List {
		if end.Kind == EndSet {
			sets++
		} else {
			places += len(end.Places)
		}
	}
	return places <= cardPlaces && sets <= cardSets
}

// give has the card run s of c.
func (d *Card) give(c *Chart, law *cardLaw, s Span) {
	gl, known, system := d.gl, c.Known, SystemOf(c.View)
	gl.Call("useProgram", law.program)
	set := func(name, kind string, v ...float64) {
		if at := law.where[name]; at.Truthy() && len(v) > 0 {
			f := make([]float32, len(v))
			for i := range v {
				f[i] = float32(v[i])
			}
			gl.Call(kind, at, glctx.SliceToTypedArray(f))
		}
	}
	slice := system.Slice.At(c.View.Slice)
	a, b := system.A.At(c.View.A), system.B.At(c.View.B)
	midX, midY := c.View.Place(0, 0)
	set("view", "uniform3fv", midX, midY, system.Half*math.Pow(2, -c.View.Zoom))
	set("slice", "uniform1fv", slice)
	set("from", "uniform1fv", system.From)
	set("k", "uniform2fv", a, b)
	gl.Call("uniform1i", law.where["ticks"], system.Ticks)
	set("unit", "uniform4fv", known.unit[:]...)
	set("far", "uniform1fv", min(system.Far*system.Far, 1e37))
	var place, near, low, per, ends []float64
	for i, end := range known.List {
		if end.Kind != EndSet {
			for _, p := range end.Places {
				place, near = append(place, p[:]...), append(near, 1/end.near, float64(i))
			}
			continue
		}
		gl.Call("bindTexture", gl.Get("TEXTURE_3D"), d.boxes)
		gl.Call("pixelStorei", gl.Get("UNPACK_ALIGNMENT"), 1)
		filled := js.Global().Get("Uint8Array").New(boxesAcross * boxesAcross * boxesAcross)
		js.CopyBytesToJS(filled, end.boxes.texels())
		gl.Call("texSubImage3D", gl.Get("TEXTURE_3D"), 0, 0, 0, boxesAcross*len(ends), boxesAcross, boxesAcross, boxesAcross,
			gl.Get("RED_INTEGER"), gl.Get("UNSIGNED_BYTE"), filled)
		low, per, ends = append(low, end.boxes.low[:3]...), append(per, end.boxes.per[:3]...), append(ends, float64(i))
	}
	gl.Call("uniform1i", law.where["places"], len(place)/4)
	set("place", "uniform4fv", place...)
	set("near", "uniform2fv", near...)
	gl.Call("uniform1i", law.where["sets"], len(ends))
	set("low", "uniform3fv", low...)
	set("per", "uniform3fv", per...)
	set("setEnd", "uniform1fv", ends...)
	gl.Call("uniform1i", law.where["boxes"], 0)
	if driven, ok := known.law.(*duffing); ok {
		set("drive", "uniform1fv", driven.push[:]...)
	}

	// The points one after another along the texture's rows.
	across := min(c.Side, cardWide)
	rows := (s.Count + across - 1) / across
	set("grid", "uniform2fv", float64(c.Side), float64(s.From))
	gl.Call("viewport", 0, 0, across, rows)
	r := &cardRun{chart: c, span: s, given: time.Now()}
	if d.clock.Truthy() {
		r.query = gl.Call("createQuery")
		gl.Call("beginQuery", d.clock.Get("TIME_ELAPSED_EXT"), r.query)
	}
	gl.Call("drawArrays", gl.Get("TRIANGLES"), 0, 3)
	if d.clock.Truthy() {
		gl.Call("endQuery", d.clock.Get("TIME_ELAPSED_EXT"))
	}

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
	r.fence = gl.Call("fenceSync", gl.Get("SYNC_GPU_COMMANDS_COMPLETE"), 0)
	gl.Call("flush")
	d.under = append(d.under, r)
}

// take puts what the card has finished in its maps.
func (d *Card) take() {
	gl := d.gl
	for len(d.under) > 0 {
		r := d.under[0]
		if gl.Call("getSyncParameter", r.fence, gl.Get("SYNC_STATUS")).Int() != gl.Get("SIGNALED").Int() {
			return
		}
		d.under = d.under[1:]
		d.share(r, d.laws[SystemOf(r.chart.View).Name])
		gl.Call("deleteSync", r.fence)
		got := make([]byte, 4*r.span.Count)
		part := d.bytes.Call("subarray", 0, len(got))
		gl.Call("bindBuffer", gl.Get("PIXEL_PACK_BUFFER"), r.buffer)
		gl.Call("getBufferSubData", gl.Get("PIXEL_PACK_BUFFER"), 0, part)
		js.CopyBytesToGo(got, part)
		d.free = append(d.free, r.buffer)
		ends, ticks := make([]uint8, r.span.Count), make([]float32, r.span.Count)
		long := float32(SystemOf(r.chart.View).Ticks) / 65535
		for i := range ends {
			ends[i] = got[4*i]
			ticks[i] = long * (256*float32(got[4*i+1]) + float32(got[4*i+2]))
		}
		r.chart.Put(r.span, ends, ticks)
	}
}

// share has the next points be as many as the card runs in cardShare, going by r,
// or fewer where nothing says how long that took and it was not soon back.
func (d *Card) share(r *cardRun, law *cardLaw) {
	more := 1.25
	if time.Since(r.given) > cardLate {
		more = 0.6
	}
	if gl := d.gl; r.query.Truthy() {
		if gl.Call("getQueryParameter", r.query, gl.Get("QUERY_RESULT_AVAILABLE")).Bool() && !gl.Call("getParameter", d.clock.Get("GPU_DISJOINT_EXT")).Bool() {
			took := gl.Call("getQueryParameter", r.query, gl.Get("QUERY_RESULT")).Float() * 1e-6
			more = float64(r.span.Count) * cardShare / max(took, 1e-3) / law.points
		}
		gl.Call("deleteQuery", r.query)
	}
	law.points = min(max(law.points*min(max(more, 0.4), 1.6), cardFew), cardWide*cardHigh)
}

// texels are b as a texture has them, a byte a box.
func (b *boxes) texels() []byte {
	out := make([]byte, boxesAcross*boxesAcross*boxesAcross)
	for x := range b.across[0] {
		for y := range b.across[1] {
			for z := range b.across[2] {
				i := (x*b.across[1]+y)*b.across[2] + z
				if b.marked[i/64]&(1<<(i%64)) != 0 {
					out[(z*boxesAcross+y)*boxesAcross+x] = 1
				}
			}
		}
	}
	return out
}
