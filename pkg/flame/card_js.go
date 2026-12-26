//go:build js && wasm

package flame

import (
	"fmt"
	"math"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/shaderdraw"
)

// Card makes flames on the graphics card, with very many points at once, each
// playing the game by itself. Its counts and its light are the histogram's and the
// painter's (histogram.go), so the picture is the same one.
type Card struct {
	gl    js.Value
	state *shaderdraw.WebGL
	bare  js.Value // a vertex array with nothing in it: every place is by its number

	step, plot, widen, tone cardProgram

	places [LivePlaces]*cardPicture
	pace   pace
}

const (
	// cardWide and cardHigh are the model's own picture, and cardPoints and
	// cardPointsCell how many points a side of a square of them there are.
	cardWide, cardHigh = 1200, 800
	cardPoints         = 512
	cardPointsCell     = 256
	// cardEnough is how many steps a cell a picture is done after.
	cardEnough = 100
	// cardMapsMost is how many maps the shader has room for.
	cardMapsMost = 8
	// cardKept is how long a Grid cell's picture is kept with nobody looking, in
	// milliseconds.
	cardKept = 3000
	// cardSettle is how many steps points go from one flame to another before they are
	// counted.
	cardSettle = 6
	// cardAgain is how many times as many steps a picture has when it is lit again.
	cardAgain = 1.06
)

// cardProgram is a shader and where its uniforms are.
type cardProgram struct {
	program js.Value
	at      map[string]js.Value
}

// cardTarget is a texture of floats and what draws into it.
type cardTarget struct {
	texture, buffer js.Value
	w, h            int
}

// cardPicture is one flame on the card.
type cardPicture struct {
	made    asked
	points  [2]cardTarget // the points, and the same a step on
	side    int
	counts  [3]cardTarget // the cells, and those twice and four times as wide
	toned   cardTarget
	palette js.Value
	begun   bool // the points are on some flame
	fresh   bool // they are to be thrown down anew
	round   int
	hits    float64
	litAt   float64 // hits when it was last lit
	seen    float64 // the frame it was last asked for in
}

// WebGL 2's own numbers, from its specification.
const (
	cardRGBA32F     = 0x8814
	cardRGBA16F     = 0x881A
	cardRGBA8       = 0x8058
	cardFramebuffer = 0x8D40
	cardColor0      = 0x8CE0
	cardComplete    = 0x8CD5
	cardColorBuffer = 0x1800
)

// NewCard is a Card on gl, or nil if it cannot count in floats.
func NewCard(gl js.Value) *Card {
	if !gl.Call("getExtension", "EXT_color_buffer_float").Truthy() || !gl.Call("getExtension", "EXT_float_blend").Truthy() {
		return nil
	}
	c := &Card{gl: gl, state: shaderdraw.NewWebGL(gl), bare: gl.Call("createVertexArray")}
	for _, p := range []struct {
		to           *cardProgram
		vertex, frag string
		uniforms     string
	}{
		{&c.step, cardWholeVertex, cardStepFragment, "uPoints uRound uSteps uAffine uShift uBlend uTurns"},
		{&c.plot, cardPlotVertex, cardPlotFragment, "uPoints uPalette uSide uMid uScale"},
		{&c.widen, cardWholeVertex, cardWidenFragment, "uFrom"},
		{&c.tone, cardWholeVertex, cardToneFragment, "uFine uWide uWidest uMean uGamma uVibrancy"},
	} {
		program, log := c.build(p.vertex, p.frag)
		if log != "" {
			js.Global().Get("console").Call("warn", "flame: "+log)
			return nil
		}
		*p.to = cardProgram{program, map[string]js.Value{}}
		for u := range strings.FieldsSeq(p.uniforms) {
			p.to.at[u] = gl.Call("getUniformLocation", program, u)
		}
	}
	return c
}

// build is the program of two shaders, or what is wrong with them.
func (c *Card) build(vertex, fragment string) (js.Value, string) {
	gl, t := c.gl, &glctx.Types
	program := gl.Call("createProgram")
	for _, s := range []struct {
		kind   js.Value
		source string
	}{{t.VertexShader, vertex}, {t.FragmentShader, fragment}} {
		sh := gl.Call("createShader", s.kind)
		gl.Call("shaderSource", sh, s.source)
		gl.Call("compileShader", sh)
		if !gl.Call("getShaderParameter", sh, t.CompileStatus).Bool() {
			return js.Null(), gl.Call("getShaderInfoLog", sh).String()
		}
		gl.Call("attachShader", program, sh)
	}
	gl.Call("linkProgram", program)
	if !gl.Call("getProgramParameter", program, t.LinkStatus).Bool() {
		return js.Null(), gl.Call("getProgramInfoLog", program).String()
	}
	return program, ""
}

// target makes a texture to draw into, of floats or of a picture's bytes.
func (c *Card) target(w, h int, format int) cardTarget {
	gl, t := c.gl, &glctx.Types
	out := cardTarget{gl.Call("createTexture"), gl.Call("createFramebuffer"), w, h}
	gl.Call("bindTexture", t.Texture2D, out.texture)
	gl.Call("texStorage2D", t.Texture2D, 1, format, w, h)
	filter := t.Nearest
	if format != cardRGBA32F {
		filter = t.Linear
	}
	gl.Call("texParameteri", t.Texture2D, t.TextureMinFilter, filter)
	gl.Call("texParameteri", t.Texture2D, t.TextureMagFilter, filter)
	gl.Call("texParameteri", t.Texture2D, t.TextureWrapS, t.ClampToEdge)
	gl.Call("texParameteri", t.Texture2D, t.TextureWrapT, t.ClampToEdge)
	gl.Call("bindFramebuffer", cardFramebuffer, out.buffer)
	gl.Call("framebufferTexture2D", cardFramebuffer, cardColor0, t.Texture2D, out.texture, 0)
	return out
}

// picture makes the room for the picture at a place.
func (c *Card) picture(place int) *cardPicture {
	w, h, side := cardWide, cardHigh, cardPoints
	if place > 0 {
		w, h, side = cellWide, cellHigh, cardPointsCell
	}
	p := &cardPicture{side: side}
	for i := range p.points {
		p.points[i] = c.target(side, side, cardRGBA32F)
	}
	p.counts = [3]cardTarget{c.target(w, h, cardRGBA32F), c.target(w/2, h/2, cardRGBA16F), c.target(w/4, h/4, cardRGBA16F)}
	p.toned = c.target(w, h, cardRGBA8)
	p.palette = c.target(paletteSteps, 1, cardRGBA8).texture
	return p
}

// drop gives back the room of the picture at a place.
func (c *Card) drop(place int) {
	p := c.places[place]
	for _, t := range append(append(p.points[:], p.counts[:]...), p.toned) {
		c.gl.Call("deleteFramebuffer", t.buffer)
		c.gl.Call("deleteTexture", t.texture)
	}
	c.gl.Call("deleteTexture", p.palette)
	c.places[place] = nil
}

// Show is the texture of the picture at a place, of shape in light, a frame further
// on: now is the frame's time in milliseconds, and asked again in one frame it stands.
// Its first row is the bottom one.
func (c *Card) Show(place int, shape Shape, light *Light, now float64) js.Value {
	if c.pace.frame(now) {
		for i, p := range c.places[1:] {
			if p != nil && now-p.seen > cardKept {
				c.drop(1 + i)
			}
		}
	}
	place = min(max(place, 0), LivePlaces-1)
	p := c.places[place]
	want := asked{shape, *light}
	fresh := p == nil || p.made != want
	if !fresh && (p.seen == now || p.hits >= p.enough()) {
		p.seen = now
		return p.toned.texture
	}
	c.state.Begin()
	defer c.state.End()
	if p == nil {
		p = c.picture(place)
		c.places[place] = p
	}
	p.seen = now
	c.gl.Call("bindVertexArray", c.bare)
	g := gameOf(shape)
	if fresh {
		c.anew(p, want)
	}
	c.play(p, &g, c.pace.share())
	if fresh || p.hits >= p.litAt*cardAgain || p.hits >= p.enough() {
		c.light(p)
	}
	return p.toned.texture
}

func (p *cardPicture) enough() float64 {
	return cardEnough * float64(p.counts[0].w*p.counts[0].h)
}

// Done reports whether nothing is left to do for the picture at a place.
func (c *Card) Done(place int) bool {
	p := c.places[place]
	return p != nil && p.hits >= p.enough()
}

// anew empties p for another flame.
func (c *Card) anew(p *cardPicture, want asked) {
	gl, t := c.gl, &glctx.Types
	if p.hits == 0 || p.made.light.Palette != want.light.Palette {
		colors := make([]byte, 0, paletteSteps*4)
		for _, rgb := range want.light.Palette {
			for _, v := range rgb {
				colors = append(colors, uint8(min(max(v, 0), 1)*255+0.5))
			}
			colors = append(colors, 255)
		}
		gl.Call("activeTexture", t.Texture0)
		gl.Call("bindTexture", t.Texture2D, p.palette)
		gl.Call("texSubImage2D", t.Texture2D, 0, 0, 0, paletteSteps, 1, t.RGBA, t.UnsignedByte, glctx.SliceToTypedArray(colors))
	}
	// The points go on from where they are, near where the new flame has them, and to
	// the same throws as before.
	p.made, p.fresh, p.round, p.hits, p.litAt = want, !p.begun, 0, 0, 0
	gl.Call("bindFramebuffer", cardFramebuffer, p.counts[0].buffer)
	gl.Call("clearBufferfv", cardColorBuffer, 0, js.ValueOf([]any{0, 0, 0, 0}))
}

// into has the next draw go into t.
func (c *Card) into(t *cardTarget) {
	c.gl.Call("bindFramebuffer", cardFramebuffer, t.buffer)
	c.gl.Call("viewport", 0, 0, t.w, t.h)
}

// from binds texture to unit for the program in use.
func (c *Card) from(p *cardProgram, uniform string, unit int, texture js.Value) {
	c.gl.Call("activeTexture", glctx.Types.Texture0.Int()+unit)
	c.gl.Call("bindTexture", glctx.Types.Texture2D, texture)
	c.gl.Call("uniform1i", p.at[uniform], unit)
}

// play takes every point of p rounds steps on, and counts where each comes to.
func (c *Card) play(p *cardPicture, g *game, rounds int) {
	gl, t := c.gl, &glctx.Types
	gl.Call("useProgram", c.step.program)
	c.game(g)
	gl.Call("useProgram", c.plot.program)
	gl.Call("uniform1i", c.plot.at["uSide"], p.side)
	gl.Call("uniform2f", c.plot.at["uMid"], g.x, g.y)
	gl.Call("uniform2f", c.plot.at["uScale"], g.scale/HalfWide, g.scale/HalfHigh)
	c.from(&c.plot, "uPalette", 1, p.palette)
	for range rounds {
		steps, anew := 1, 0
		switch {
		case p.fresh:
			steps, anew = walkerDropped+1, 1
			p.fresh, p.begun = false, true
		case p.round == 0:
			steps = cardSettle
		}
		gl.Call("useProgram", c.step.program)
		c.from(&c.step, "uPoints", 0, p.points[0].texture)
		gl.Call("uniform2i", c.step.at["uSteps"], steps, anew)
		gl.Call("uniform1i", c.step.at["uRound"], p.round)
		c.into(&p.points[1])
		gl.Call("drawArrays", t.Triangles, 0, 3)
		p.points[0], p.points[1] = p.points[1], p.points[0]
		p.round++

		gl.Call("useProgram", c.plot.program)
		c.from(&c.plot, "uPoints", 0, p.points[0].texture)
		c.into(&p.counts[0])
		gl.Call("enable", t.Blend)
		gl.Call("blendEquation", t.FuncAdd)
		gl.Call("blendFunc", t.One, t.One)
		gl.Call("drawArrays", t.Points, 0, p.side*p.side)
		gl.Call("disable", t.Blend)
		p.hits += float64(p.side * p.side)
	}
	gl.Call("blendFunc", t.SrcAlpha, t.OneMinusSrcAlpha)
}

// game gives the step's program g.
func (c *Card) game(g *game) {
	var affine, shift [cardMapsMost * 4]float32
	var blend [cardMapsMost * variationCount]float32
	for i := range cardMapsMost {
		s := &g.steps[min(i, len(g.steps)-1)]
		copy(affine[4*i:], []float32{float32(s.a), float32(s.b), float32(s.d), float32(s.e)})
		copy(shift[4*i:], []float32{float32(s.c), float32(s.f), float32(s.color), float32(s.below)})
		for _, t := range s.terms {
			blend[i*int(variationCount)+int(t.v)] = float32(t.much)
		}
	}
	gl := c.gl
	gl.Call("uniform4fv", c.step.at["uAffine"], glctx.SliceToTypedArray(affine[:]))
	gl.Call("uniform4fv", c.step.at["uShift"], glctx.SliceToTypedArray(shift[:]))
	gl.Call("uniform4fv", c.step.at["uBlend"], glctx.SliceToTypedArray(blend[:]))
	gl.Call("uniform4f", c.step.at["uTurns"], g.rounds[0], g.rounds[1], g.times, g.part)
}

// light makes the picture of p's counts.
func (c *Card) light(p *cardPicture) {
	gl, t := c.gl, &glctx.Types
	gl.Call("useProgram", c.widen.program)
	for i := range 2 {
		c.from(&c.widen, "uFrom", 0, p.counts[i].texture)
		c.into(&p.counts[i+1])
		gl.Call("drawArrays", t.Triangles, 0, 3)
	}
	gl.Call("useProgram", c.tone.program)
	for i, u := range []string{"uFine", "uWide", "uWidest"} {
		c.from(&c.tone, u, i, p.counts[i].texture)
	}
	gl.Call("uniform1f", c.tone.at["uMean"], p.hits/float64(p.counts[0].w*p.counts[0].h))
	gl.Call("uniform1f", c.tone.at["uGamma"], 1/max(p.made.light.Gamma, 0.1))
	gl.Call("uniform1f", c.tone.at["uVibrancy"], min(max(p.made.light.Vibrancy, 0), 1))
	c.into(&p.toned)
	gl.Call("drawArrays", t.Triangles, 0, 3)
	p.litAt = p.hits
}

// cardWholeVertex covers what is drawn into with one triangle.
const cardWholeVertex = `#version 300 es
void main() {
	gl_Position = vec4(vec2(gl_VertexID & 1, gl_VertexID >> 1) * 4.0 - 1.0, 0.0, 1.0);
}`

const cardHead = `#version 300 es
precision highp float;
precision highp int;
precision highp sampler2D;
`

// cardStepFragment is walker.next (flame.go) for the point each pixel is: x, y, its
// color, and the steps it has still to drop.
var cardStepFragment = cardHead + fmt.Sprintf(`
uniform sampler2D uPoints;
uniform int uRound;
uniform ivec2 uSteps; // how many, and whether the points are thrown down first
uniform vec4 uAffine[%[1]d], uShift[%[1]d], uBlend[%[1]d * 3], uTurns;
out vec4 point;
const float PI = 3.14159265358979;

// Mark Jarzynski and Marc Olano, "Hash Functions for GPU Rendering", Journal of
// Computer Graphics Techniques 9(3), 2020: pcg3d.
uvec3 chance(uvec3 v) {
	v = v * 1664525u + 1013904223u;
	v.x += v.y * v.z; v.y += v.z * v.x; v.z += v.x * v.y;
	v ^= v >> 16u;
	v.x += v.y * v.z; v.y += v.z * v.x; v.z += v.x * v.y;
	return v;
}
float part(uint r) { return float(r >> 8u) / 16777216.0; }

vec2 varied(int m, vec2 p, bool coin) {
	vec4 a = uBlend[3 * m], b = uBlend[3 * m + 1], c = uBlend[3 * m + 2];
	float rr = dot(p, p) + 1e-12, r = sqrt(rr);
	vec2 to = a.x * p, n = p / r;
	if (a.y != 0.0) to += a.y * sin(p);
	if (a.z != 0.0) to += a.z * p / rr;
	if (a.w != 0.0) { float s = sin(rr), k = cos(rr); to += a.w * vec2(p.x * s - p.y * k, p.x * k + p.y * s); }
	if (b.x != 0.0) to += b.x * vec2((p.x - p.y) * (p.x + p.y), 2.0 * p.x * p.y) / r;
	if (b.y != 0.0) { float s = sin(r), k = cos(r); to += b.y * r * vec2(n.x * k + n.y * s, n.y * k + n.x * s); }
	if (b.z != 0.0) { float t = atan(p.x, p.y) * r; to += b.z * r * vec2(sin(t), -cos(t)); }
	if (b.w != 0.0) to += b.w * atan(p.x, p.y) / PI * vec2(sin(PI * r), cos(PI * r));
	if (c.x != 0.0) to += c.x * vec2(n.y + sin(r), n.x - cos(r)) / r;
	if (c.y != 0.0) to += c.y * vec2(n.x * cos(r), n.y * sin(r));
	if (c.z != 0.0) {
		vec2 h = sqrt(max(vec2(r + p.y, r - p.y), 0.0) / 2.0) * vec2(1.0, p.x < 0.0 ? -1.0 : 1.0);
		to += c.z * (coin ? -h : h);
	}
	if (c.w != 0.0) to += c.w * 4.0 / (rr + 4.0) * p;
	return to;
}

vec4 begun(uvec3 r) { return vec4(part(r.x) * 2.0 - 1.0, part(r.y) * 2.0 - 1.0, part(r.z), %[2]d.0); }

void main() {
	uvec2 at = uvec2(gl_FragCoord.xy);
	vec4 p = uSteps.y == 1 ? begun(chance(uvec3(at, 0xffffu))) : texelFetch(uPoints, ivec2(at), 0);
	for (int i = 0; i < uSteps.x; i++) {
		uvec3 r = chance(uvec3(at, uint(uRound * 32 + i)));
		float pick = part(r.x);
		int m = 0;
		while (m < %[1]d - 1 && pick >= uShift[m].w) m++;
		vec4 a = uAffine[m], s = uShift[m];
		vec2 q = varied(m, vec2(dot(a.xy, p.xy), dot(a.zw, p.xy)) + s.xy, (r.z & 1u) != 0u);
		float n = float(r.z >> 17u) / 32768.0 < uTurns.w ? uTurns.y : uTurns.x;
		float k = floor(part(r.y) * n * uTurns.z);
		float t = 2.0 * PI * (mod(k, n) / n + floor(k / n) / uTurns.z);
		vec2 turn = vec2(sin(t), cos(t));
		p = vec4(q.x * turn.y - q.y * turn.x, q.x * turn.x + q.y * turn.y, (p.z + s.z) / 2.0, max(p.w - 1.0, 0.0));
		if (!(abs(p.x) < 1e8 && abs(p.y) < 1e8)) p = begun(r);
	}
	point = p;
}`, cardMapsMost, walkerDropped)

const cardPlotVertex = cardHead + `
uniform sampler2D uPoints, uPalette;
uniform int uSide;
uniform vec2 uMid, uScale;
out vec3 color;
void main() {
	vec4 p = texelFetch(uPoints, ivec2(gl_VertexID % uSide, gl_VertexID / uSide), 0);
	vec2 at = (p.xy - uMid) * uScale;
	gl_Position = p.w > 0.0 || any(greaterThan(abs(at), vec2(1.0))) ? vec4(2.0, 2.0, 2.0, 1.0) : vec4(at, 0.0, 1.0);
	gl_PointSize = 1.0;
	color = texelFetch(uPalette, ivec2(int(p.z * 255.0 + 0.5) & 255, 0), 0).rgb;
}`

const cardPlotFragment = cardHead + `
in vec3 color;
out vec4 hit;
void main() { hit = vec4(color, 1.0); }`

const cardWidenFragment = cardHead + `
uniform sampler2D uFrom;
out vec4 sum;
void main() {
	ivec2 at = ivec2(gl_FragCoord.xy) * 2;
	sum = texelFetch(uFrom, at, 0) + texelFetch(uFrom, at + ivec2(1, 0), 0)
		+ texelFetch(uFrom, at + ivec2(0, 1), 0) + texelFetch(uFrom, at + ivec2(1, 1), 0);
	sum *= min(4096.0 / max(sum.w, 1.0), 1.0); // half floats go no further than 65504
}`

// cardToneFragment is painter.rows and what that calls (histogram.go).
var cardToneFragment = cardHead + fmt.Sprintf(`
uniform sampler2D uFine, uWide, uWidest;
uniform float uMean, uGamma, uVibrancy;
out vec4 light;
const float FEW = %.1f, FROM = %.1f, WHOLE = %.8f, EDGE = %.4f;

vec4 shared(vec4 c, vec4 w) {
	float own = min(max(c.w, w.w / 4.0) / FEW, 1.0);
	return c * own + w * (1.0 - own) / 4.0;
}

void main() {
	vec2 at = gl_FragCoord.xy / vec2(textureSize(uFine, 0));
	vec4 c = texelFetch(uFine, ivec2(gl_FragCoord.xy), 0);
	if (c.w < FEW) {
		vec4 w = texture(uWide, at);
		if (w.w < FEW) w = shared(w, texture(uWidest, at));
		c = shared(c, w);
	}
	light = vec4(0.0);
	if (c.w <= 0.0) return;
	float lit = min(log(1.0 + FROM * c.w / uMean) / WHOLE, 1.0);
	vec2 off = at * 2.0 - 1.0;
	off *= off;
	lit *= smoothstep(0.0, 1.0, (1.0 - sqrt(sqrt(dot(off, off)))) / (1.0 - EDGE));
	vec3 own = c.rgb / c.w;
	vec3 to = min(mix(pow(own * lit, vec3(uGamma)), own * pow(lit, uGamma), uVibrancy), 1.0);
	light = vec4(to, max(to.r, max(to.g, to.b)));
}`, float64(fewHits), logFrom, math.Log1p(logFrom*logFull), edgeFrom)
