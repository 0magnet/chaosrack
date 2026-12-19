//go:build js && wasm

package scenemask

import (
	"math"
	"syscall/js"
	"testing"
)

// The GLSL twin of Level, drawn by the browser's WebGL 2 into a float
// framebuffer and read back, against Level at every pixel. Under Node
// there is no WebGL and it skips; make test-browser runs it.

const glslTestVertex = `#version 300 es
void main() {
  vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
  gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}`

const glslTestFragment = `#version 300 es
precision highp float;
precision highp int;
out vec4 fragColor;
` + GLSL + `
void main() {
  vec2 p = vec2(gl_FragCoord.x, uMaskSize.y - gl_FragCoord.y);
  fragColor = vec4(maskLevel(p), 0.0, 0.0, 1.0);
}`

func TestGLSLDrawsTheLevelsLevelDoes(t *testing.T) {
	doc := js.Global().Get("document")
	if doc.IsUndefined() {
		t.Skip("no document: run under a browser (make test-browser)")
	}
	const w, h = 160, 90
	canvas := doc.Call("createElement", "canvas")
	gl := canvas.Call("getContext", "webgl2")
	if gl.IsNull() {
		t.Skip("no WebGL 2")
	}
	if gl.Call("getExtension", "EXT_color_buffer_float").IsNull() {
		t.Skip("no float framebuffer")
	}
	prog := glslTestProgram(t, gl)
	gl.Call("useProgram", prog)

	target := gl.Call("createTexture")
	gl.Call("bindTexture", gl.Get("TEXTURE_2D"), target)
	gl.Call("texImage2D", gl.Get("TEXTURE_2D"), 0, gl.Get("R32F"), w, h, 0, gl.Get("RED"), gl.Get("FLOAT"), nil)
	fb := gl.Call("createFramebuffer")
	gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), fb)
	gl.Call("framebufferTexture2D", gl.Get("FRAMEBUFFER"), gl.Get("COLOR_ATTACHMENT0"), gl.Get("TEXTURE_2D"), target, 0)
	gl.Call("viewport", 0, 0, w, h)

	img := testImage()
	imgTex := gl.Call("createTexture")
	gl.Call("activeTexture", gl.Get("TEXTURE1"))
	gl.Call("bindTexture", gl.Get("TEXTURE_2D"), imgTex)
	px := js.Global().Get("Uint8Array").New(len(img.Gray) * 4)
	js.CopyBytesToJS(px, img.RGBA())
	gl.Call("texImage2D", gl.Get("TEXTURE_2D"), 0, gl.Get("RGBA"), img.W, img.H, 0, gl.Get("RGBA"), gl.Get("UNSIGNED_BYTE"), px)
	for _, p := range []string{"TEXTURE_MIN_FILTER", "TEXTURE_MAG_FILTER"} {
		gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get(p), gl.Get("LINEAR"))
	}
	for _, p := range []string{"TEXTURE_WRAP_S", "TEXTURE_WRAP_T"} {
		gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get(p), gl.Get("CLAMP_TO_EDGE"))
	}
	gl.Call("uniform1i", gl.Call("getUniformLocation", prog, "uMaskImage"), 1)

	loc := func(name string) js.Value { return gl.Call("getUniformLocation", prog, name) }
	set := UniformSetter{
		Int:    func(name string, v int32) { gl.Call("uniform1i", loc(name), v) },
		Float:  func(name string, v float32) { gl.Call("uniform1f", loc(name), v) },
		Float2: func(name string, a, b float32) { gl.Call("uniform2f", loc(name), a, b) },
	}
	read := js.Global().Get("Float32Array").New(w * h)
	got := make([]float32, w*h)
	for _, m := range testMasks() {
		u := UniformsOf(m, w, h)
		u.Set(set, 0.5)
		gl.Call("drawArrays", gl.Get("TRIANGLES"), 0, 3)
		gl.Call("readPixels", 0, 0, w, h, gl.Get("RED"), gl.Get("FLOAT"), read)
		for i := range got {
			got[i] = float32(read.Index(i).Float())
		}
		tol := float32(2e-3)
		if m.Shape == "image" {
			tol = 6e-3 // a GPU weighs its linear samples to a few bits
		}
		edges, worst := 0, float32(0)
		for row := range h {
			y := h - 1 - row
			for x := range w {
				fx, fy := float32(x)+0.5, float32(y)+0.5
				want := u.Level(fx, fy, img)
				d := float32(math.Abs(float64(got[row*w+x] - want)))
				if d <= tol {
					continue
				}
				if levelSteps(&u, fx, fy, img) {
					edges++ // a step falls within the pixel: either side is right
					continue
				}
				worst = max(worst, d)
				if worst == d {
					t.Errorf("%+v at %d,%d: GLSL %v, Go %v", m, x, y, got[row*w+x], want)
				}
			}
		}
		if edges > w*h/20 {
			t.Errorf("%+v: %d of %d pixels differ at a step", m, edges, w*h)
		}
		t.Logf("%-14s %d pixels differ at a step", m.Shape, edges)
	}
}

// levelSteps is whether the level jumps within a small step of x, y,
// where float32 on two machines may fall either side.
func levelSteps(u *Uniforms, x, y float32, img *Image) bool {
	l := u.Level(x, y, img)
	for _, d := range [][2]float32{{-0.05, 0}, {0.05, 0}, {0, -0.05}, {0, 0.05}} {
		if math.Abs(float64(u.Level(x+d[0], y+d[1], img)-l)) > 0.02 {
			return true
		}
	}
	return false
}

func glslTestProgram(t *testing.T, gl js.Value) js.Value {
	t.Helper()
	compile := func(kind, src string) js.Value {
		s := gl.Call("createShader", gl.Get(kind))
		gl.Call("shaderSource", s, src)
		gl.Call("compileShader", s)
		if !gl.Call("getShaderParameter", s, gl.Get("COMPILE_STATUS")).Bool() {
			t.Fatalf("%s: %s", kind, gl.Call("getShaderInfoLog", s).String())
		}
		return s
	}
	p := gl.Call("createProgram")
	gl.Call("attachShader", p, compile("VERTEX_SHADER", glslTestVertex))
	gl.Call("attachShader", p, compile("FRAGMENT_SHADER", glslTestFragment))
	gl.Call("linkProgram", p)
	if !gl.Call("getProgramParameter", p, gl.Get("LINK_STATUS")).Bool() {
		t.Fatalf("link: %s", gl.Call("getProgramInfoLog", p).String())
	}
	return p
}
