package linedraw

import (
	"errors"
	"image"
	"strconv"
)

// How a floating bubble is seen (Selmke, "Bubble optics", 2020).
const (
	FoamMeniscus  = 0.1  // the height of the water lifted at the rim, of the radius
	FoamHollow    = 0.1  // the depth of the hollow under it, of the radius
	FoamBendMax   = 0.03 // the most the two bend what is under them, of the frame
	FoamCapillary = 1.2  // the capillary length, in cells of a 128 cell tank
	FoamShine     = 0.25 // the share of the light the film's rim sends to the eye
)

// FoamReach is how far past its rim a bubble bends, in capillary lengths.
const FoamReach = 3

func glslFloat(v float64) string { return strconv.FormatFloat(v, 'f', 4, 64) }

// FoamTilt is GLSL: the water's tilt r pixels from the middle of a bubble rb across,
// a its capillary length and edge where its bend ends, all in pixels. Outside the
// bubble the meniscus falls off about as a K0 Bessel function does.
var FoamTilt = `float foamTilt(float r, float rb, float a, float edge) {
	if (r < rb) {
		float q = r / rb;
		return ` + glslFloat(FoamHollow) + ` * q / sqrt(max(1.0 - q * q, 0.05));
	}
	float h = ` + glslFloat(FoamMeniscus) + ` * min(rb / a, 1.0) * exp(-(r - rb) / a) * sqrt(rb / r);
	// Faded out at its end rather than cut off there.
	return -h * rb * (1.0 / a + 0.5 / r) * (1.0 - smoothstep(0.8, 1.0, r / edge));
}
`

const foamVertex = `#version 300 es
layout(location = 0) in vec4 aBubble; // x and y over the frame, diameter in pixels, risen
layout(location = 1) in vec2 aRound;  // radius and capillary length in pixels
out vec2 vRound;
out float vRisen;
out float vAcross;
void main() {
	gl_Position = vec4(aBubble.xy * 2.0 - 1.0, 0.0, 1.0);
	gl_PointSize = aBubble.z;
	vAcross = aBubble.z;
	vRisen = aBubble.w;
	vRound = aRound;
}
`

// gl_PointCoord counts down the target and the frame's textures have row 0 at the
// target's bottom, so both fragments turn it over.
var foamBendFragment = `#version 300 es
precision highp float;
uniform vec3 uGain; // tilt to bend across and down, over the most stored
in vec2 vRound;
in float vRisen;
in float vAcross;
out vec4 fragColor;
` + FoamTilt + `
void main() {
	vec2 pc = vec2(gl_PointCoord.x, 1.0 - gl_PointCoord.y) * 2.0 - 1.0;
	float edge = vAcross * 0.5;
	float r = length(pc) * edge;
	if (r > edge || r < 0.001) { discard; }
	vec2 b = clamp(normalize(pc) * uGain.xy * foamTilt(r, vRound.x, vRound.y, edge) * vRisen, -1.0, 1.0);
	fragColor = vec4(max(b.x, 0.0), max(-b.x, 0.0), max(b.y, 0.0), max(-b.y, 0.0));
}
`

const foamShineFragment = `#version 300 es
precision highp float;
uniform sampler2D uLines;
uniform sampler2D uAbove;
uniform int uAboveOK;
uniform vec3 uAboveAt;
uniform vec3 uBack;
uniform vec3 uSize;
uniform float uGain;
in float vRisen;
out vec4 fragColor;
vec3 light(vec3 c) { return all(lessThan(abs(c - uBack), vec3(0.5 / 255.0))) ? vec3(0.0) : c; }
vec3 at(vec2 p) {
	ivec2 q = ivec2(clamp(p, vec2(0.0), uSize.xy - 1.0));
	vec3 c = light(texelFetch(uLines, q, 0).rgb);
	return uAboveOK == 1 ? c + light(texelFetch(uAbove, q + ivec2(uAboveAt.xy), 0).rgb) : c;
}
void main() {
	vec2 pc = vec2(gl_PointCoord.x, 1.0 - gl_PointCoord.y) * 2.0 - 1.0;
	float d = length(pc);
	if (d > 1.0) { discard; }
	// The light on the film is the model round it, over a ring.
	vec3 sum = vec3(0.0);
	for (int i = 0; i < 8; i++) {
		float a = float(i) * 0.785398;
		sum += at(gl_FragCoord.xy + vec2(cos(a), sin(a)) * 18.0);
	}
	// Only edge-on, at the rim, does a film reflect enough to see.
	float rim = smoothstep(0.75, 0.95, d) * (1.0 - smoothstep(0.95, 1.0, d));
	fragColor = vec4(sum / 3.0 * rim * vRisen * uGain, 1.0);
}
`

// FoamBubble is a bubble on the water's surface: where it floats over the frame, 0 to 1
// each way from the top left, its radius in the frame's heights and how far it has risen.
type FoamBubble struct{ X, Y, Radius, Risen float32 }

// Foam draws the bubbles on the water. Make one on the GL context and use it there.
type Foam struct {
	gl          GL
	bend, shine any
	locs        map[string]any
	va, buf     any
	verts       []float32
}

// FoamNew is a Foam on gl, with nothing made yet.
func FoamNew(gl GL) *Foam { return &Foam{gl: gl} }

// Init compiles the shaders, once.
func (fm *Foam) Init() error {
	if fm.shine != nil {
		return nil
	}
	g := fm.gl
	fm.locs = map[string]any{}
	program := func(fragment string, uniforms ...string) (any, error) {
		p, log, ok := g.ProgramNew(foamVertex, fragment)
		if !ok {
			return nil, errors.New("linedraw: the foam did not build: " + log)
		}
		for _, u := range uniforms {
			if loc, ok := g.UniformLocation(p, u); ok {
				fm.locs[u] = loc
			}
		}
		return p, nil
	}
	var err error
	if fm.bend, err = program(foamBendFragment, "uGain"); err != nil {
		return err
	}
	bendGain := fm.locs["uGain"]
	shine, err := program(foamShineFragment, "uLines", "uAbove", "uAboveOK", "uAboveAt", "uBack", "uSize", "uGain")
	if err != nil {
		return err
	}
	fm.locs["uBendGain"] = bendGain
	fm.shine, fm.va, fm.buf = shine, g.VertexArrayNew(), g.BufferNew()
	return nil
}

// fill puts bubbles in the vertex buffer for a frame of size, out to their bend's end or
// to their rim.
func (fm *Foam) fill(bubbles []FoamBubble, size image.Point, capillary float32, bent bool) {
	h := float32(size.Y)
	fm.verts = fm.verts[:0]
	for _, b := range bubbles {
		across := 2 * b.Radius * h
		if bent {
			across += 2 * FoamReach * capillary
		}
		fm.verts = append(fm.verts, b.X, b.Y, max(across, 2), b.Risen, b.Radius*h, capillary)
	}
	g := fm.gl
	g.VertexArrayBind(fm.va)
	g.ArrayData(fm.buf, fm.verts)
	g.AttribFloats(0, 4, 6, 0)
	g.AttribFloats(1, 2, 6, 4)
}

// BendDraw adds the bend of bubbles to the bound target of size: left, right, down and up
// in R, G, B and A. bend is how far a tilt of 1 bends, capillary its length in pixels.
func (fm *Foam) BendDraw(bubbles []FoamBubble, size image.Point, bend [2]float32, capillary float32) {
	g := fm.gl
	g.ProgramUse(fm.bend)
	g.Uniform3f(fm.locs["uBendGain"], bend[0]/FoamBendMax, bend[1]/FoamBendMax, 0)
	fm.fill(bubbles, size, capillary, true)
	g.BlendAdd(true) // touching bubbles' bends add
	g.DrawArrays(Points, 0, len(bubbles))
	g.BlendAdd(false)
	g.VertexArrayBind(nil)
}

// FoamLight is what the films shine by, on Back: the model under the water in texture unit
// 0, and with AboveOK what is above it in unit 1, further on by AboveAt.
type FoamLight struct {
	Back    [3]float32
	AboveOK bool
	AboveAt image.Point
}

// ShineDraw adds the films' rims to the bound target of size.
func (fm *Foam) ShineDraw(bubbles []FoamBubble, size image.Point, light FoamLight) {
	g := fm.gl
	g.ProgramUse(fm.shine)
	above := 0
	if light.AboveOK {
		above = 1
	}
	g.Uniform1i(fm.locs["uLines"], 0)
	g.Uniform1i(fm.locs["uAbove"], 1)
	g.Uniform1i(fm.locs["uAboveOK"], above)
	g.Uniform3f(fm.locs["uAboveAt"], float32(light.AboveAt.X), float32(light.AboveAt.Y), 0)
	g.Uniform3f(fm.locs["uBack"], light.Back[0], light.Back[1], light.Back[2])
	g.Uniform3f(fm.locs["uSize"], float32(size.X), float32(size.Y), 0)
	g.Uniform1f(fm.locs["uGain"], FoamShine)
	fm.fill(bubbles, size, 1, false)
	g.BlendAdd(true) // a film adds light
	g.DrawArrays(Points, 0, len(bubbles))
	g.BlendAdd(false)
	g.VertexArrayBind(nil)
}
