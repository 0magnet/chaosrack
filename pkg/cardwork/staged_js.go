//go:build js && wasm && !canvasonly

package cardwork

import (
	"strconv"
	"syscall/js"
)

// Staged is where a card keeps points that take many times a frame's share: each
// has a few floats, which one stage of the work after another reads and writes.
type Staged struct {
	card   *Card
	sets   [2][StagedTextures]js.Value
	target [2]js.Value
	now    int // the set last written
	under  int // how many stages are given and not done
}

const (
	// StagedTextures is how many textures of four floats a point has, and stagedHigh
	// how many rows there is room for.
	StagedTextures = 3
	stagedHigh     = high / 4
	// stagedAhead is how many stages the card may be given before the first is done.
	stagedAhead = 3
	// stagedLoad is the most points a stage's work is counted as, however light.
	stagedLoad = 1 << 28
)

// StagedHead begins a program of a stage after Head, in the place of its color:
// it reads the point's floats with stage(0) to stage(2) and writes them to next0 to
// next2.
var StagedHead = func() string {
	head := headAt
	for i := range StagedTextures {
		n := strconv.Itoa(i)
		head += "layout(location = " + n + ") out vec4 next" + n + ";\n"
	}
	return head + StagedRead
}()

// StagedRead is what a program needs to read what the stages have left, after Head.
const StagedRead = `
uniform highp sampler2D set0;
uniform highp sampler2D set1;
uniform highp sampler2D set2;
vec4 stage(int i) {
  ivec2 p = ivec2(gl_FragCoord.xy);
  return i == 0 ? texelFetch(set0, p, 0) : i == 1 ? texelFetch(set1, p, 0) : texelFetch(set2, p, 0);
}
`

// StagedMost is how many points of a grid side across there is room for.
func StagedMost(side int) int { return min(side, wide) * stagedHigh }

// Staged is the card's, or nil where it has no textures of floats to write to.
func (d *Card) Staged() *Staged {
	if !d.Ready() || d.staged != nil {
		return d.staged
	}
	gl := d.GL
	if !gl.Call("getExtension", "EXT_color_buffer_float").Truthy() {
		return nil
	}
	s := &Staged{card: d}
	list := js.Global().Get("Array").New()
	for k := range StagedTextures {
		list.Call("push", gl.Get("COLOR_ATTACHMENT0").Int()+k)
	}
	whole := true
	for i := range s.sets {
		s.target[i] = gl.Call("createFramebuffer")
		gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), s.target[i])
		for k := range s.sets[i] {
			t := gl.Call("createTexture")
			s.sets[i][k] = t
			gl.Call("bindTexture", gl.Get("TEXTURE_2D"), t)
			gl.Call("texStorage2D", gl.Get("TEXTURE_2D"), 1, gl.Get("RGBA32F"), wide, stagedHigh)
			gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get("TEXTURE_MIN_FILTER"), gl.Get("NEAREST"))
			gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get("TEXTURE_MAG_FILTER"), gl.Get("NEAREST"))
			gl.Call("framebufferTexture2D", gl.Get("FRAMEBUFFER"), gl.Get("COLOR_ATTACHMENT0").Int()+k, gl.Get("TEXTURE_2D"), t, 0)
		}
		gl.Call("drawBuffers", list)
		whole = whole && gl.Call("checkFramebufferStatus", gl.Get("FRAMEBUFFER")).Equal(gl.Get("FRAMEBUFFER_COMPLETE"))
	}
	gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), d.target)
	if whole {
		d.staged = s
	}
	return d.staged
}

// Spare is whether a stage may be given now.
func (s *Staged) Spare() bool { return s.card.Spare() && s.under < stagedAhead }

// Read has p, which is in use, read what the last stage has left, and Use it is after.
func (s *Staged) Read(p *Program) {
	gl := s.card.GL
	for k, t := range s.sets[s.now] {
		unit := 1 + k
		gl.Call("activeTexture", gl.Get("TEXTURE0").Int()+unit)
		gl.Call("bindTexture", gl.Get("TEXTURE_2D"), t)
		gl.Call("uniform1i", s.card.At(p, "set"+strconv.Itoa(k)), unit)
	}
	gl.Call("activeTexture", gl.Get("TEXTURE0"))
}

// Steps is how many steps of p's work, each for count points, a stage best has.
func (s *Staged) Steps(p *Program, count int) int {
	p.most = stagedLoad
	return max(int(p.points)/count, 1)
}

// Stage has p, which is in use, do so many steps of its work for count points of a
// grid side across, from the one numbered from.
func (s *Staged) Stage(p *Program, side, from, count, steps int) {
	d := s.card
	s.Read(p)
	next := 1 - s.now
	d.GL.Call("bindFramebuffer", d.GL.Get("FRAMEBUFFER"), s.target[next])
	r := &run{of: p, count: count * steps}
	s.under++
	r.done = func() { s.under-- }
	r.lost = r.done
	d.draw(r, side, from, count)
	d.GL.Call("bindFramebuffer", d.GL.Get("FRAMEBUFFER"), d.target)
	d.send(r)
	s.now = next
}
