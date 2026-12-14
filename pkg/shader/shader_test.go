package shader

import (
	"strings"
	"testing"
)

const isfSample = `/*{
	"DESCRIPTION": "a test",
	"CREDIT": "nobody",
	"ISFVSN": "2",
	"CATEGORIES": ["Generator"],
	"INPUTS": [
		{"NAME": "amount", "TYPE": "float", "MIN": 0.0, "MAX": 2.0, "DEFAULT": 0.5},
		{"NAME": "invert", "TYPE": "bool", "DEFAULT": 1},
		{"NAME": "mode", "TYPE": "long", "VALUES": [0, 1, 2], "LABELS": ["a", "b", "c"], "DEFAULT": 1},
		{"NAME": "tint", "TYPE": "color", "DEFAULT": [1.0, 0.0, 0.0, 1.0]},
		{"NAME": "where", "TYPE": "point2D", "MIN": [0, 0], "MAX": [100, 50], "DEFAULT": [50, 25]},
		{"NAME": "inputImage", "TYPE": "image"},
		{"NAME": "wave", "TYPE": "audio"},
		{"NAME": "fft", "TYPE": "audioFFT"},
		{"NAME": "go", "TYPE": "event"},
	],
	"PASSES": [
		{"TARGET": "small", "WIDTH": "$WIDTH/2", "HEIGHT": "floor($HEIGHT/2)", "PERSISTENT": true, "FLOAT": true},
		{}
	]
}*/

varying vec2 nothing;

void main() {
	vec4 c = IMG_NORM_PIXEL(inputImage, isf_FragNormCoord);
	if (PASSINDEX == 0) {
		gl_FragColor = c * amount + texture2D(small, vv_FragNormCoord) + IMG_THIS_PIXEL(wave);
	} else {
		gl_FragColor = IMG_PIXEL(small, gl_FragCoord.xy) * tint + vec4(where / RENDERSIZE, float(mode), TIME);
		if (invert || go) gl_FragColor.rgb = 1.0 - gl_FragColor.rgb + IMG_THIS_NORM_PIXEL(fft).r;
	}
}
`

const shadertoySample = `// a Shadertoy shader
uniform vec3 iResolution;
void mainImage(out vec4 fragColor, in vec2 fragCoord) {
	vec2 uv = fragCoord / iResolution.xy;
	float s = texture(iChannel0, vec2(uv.x, 0.25)).x;
	fragColor = vec4(uv, s + 0.5 * sin(iTime) + float(iFrame) * 0.0 + iMouse.x * 0.0, 1.0);
}
`

const shadertoyJSONSample = `{"Shader": {"ver": "0.1", "info": {"name": "Two buffers", "username": "someone", "description": "a test"},
"renderpass": [
 {"inputs": [], "outputs": [], "code": "float wobble(float x) { return sin(x); }", "name": "Common", "type": "common"},
 {"inputs": [{"id": "4dXGR8", "channel": 0, "ctype": "buffer", "src": "/media/previz/buffer00.png"},
             {"id": "XsBSR3", "channel": 1, "ctype": "musicstream", "src": "/media/a/song.mp3"}],
  "outputs": [{"id": "4dXGR8", "channel": 0}],
  "code": "void mainImage(out vec4 c, in vec2 p) { c = texture(iChannel0, p / iResolution.xy) * 0.9 + wobble(iTime) * texture(iChannel1, vec2(0.1, 0.25)).x; }",
  "name": "Buffer A", "type": "buffer"},
 {"inputs": [{"id": "4dXGR8", "channel": 0, "ctype": "buffer"}, {"id": "XdX3Rn", "channel": 2, "ctype": "texture", "src": "/media/a/noise.png"}, {"id": 33, "channel": 3, "ctype": "keyboard"}],
  "outputs": [{"id": "4sXGR8", "channel": 0}],
  "code": "void mainImage(out vec4 c, in vec2 p) { c = texture(iChannel0, p / iChannelResolution[0].xy) + texture(iChannel2, p) * 0.0 + texture(iChannel3, p) * 0.0; }",
  "name": "Image", "type": "image"}
]}}`

func TestParseISF(t *testing.T) {
	p, err := Parse("sample.fs", []byte(isfSample))
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != FormatISF || p.Description != "a test" || p.Credit != "nobody" {
		t.Errorf("format %v, description %q, credit %q", p.Format, p.Description, p.Credit)
	}
	kinds := map[string]ControlKind{}
	for _, c := range p.Controls {
		kinds[c.Name] = c.Kind
	}
	want := map[string]ControlKind{"amount": ControlFloat, "invert": ControlBool, "mode": ControlChoice, "tint": ControlColor, "where": ControlPoint, "go": ControlEvent}
	for n, k := range want {
		if kinds[n] != k {
			t.Errorf("control %s is %v, want %v", n, kinds[n], k)
		}
	}
	if len(p.Controls) != len(want) {
		t.Errorf("%d controls, want %d", len(p.Controls), len(want))
	}
	if len(p.Passes) != 2 || p.Passes[0].Target != "small" || p.Passes[1].Index != 1 {
		t.Fatalf("passes %+v", p.Passes)
	}
	b := p.Buffers[0]
	if !b.Persistent || !b.Float {
		t.Errorf("buffer %+v is not persistent and float", b)
	}
	w, h, err := BufferSize(b, 640, 361, nil)
	if fw, fh, err := BufferSize(Buffer{Name: "whole"}, 640, 361, nil); err != nil || fw != 640 || fh != 361 {
		t.Errorf("a buffer with no size is %dx%d of a 640x361 frame", fw, fh)
	}
	if err != nil || w != 320 || h != 180 {
		t.Errorf("half of 640x361 is %dx%d (%v)", w, h, err)
	}
	f := p.Passes[0].Fragment
	for _, s := range []string{"rackFragColor =", "texture(small", "uniform sampler2D inputImage;", "uniform vec4 tint;", "uniform int mode;"} {
		if !strings.Contains(f, s) {
			t.Errorf("the pass does not have %q", s)
		}
	}
	for _, s := range []string{"gl_FragColor", "texture2D", "varying"} {
		if _, body, _ := strings.Cut(f, "#line 1 2"); strings.Contains(body, s) {
			t.Errorf("the pass still has %q", s)
		}
	}
	tex := map[string]Texture{}
	for _, bd := range p.Passes[0].Bindings {
		tex[bd.Uniform] = bd.Texture
	}
	if tex["inputImage"] != TextureHistory || tex["wave"] != TextureWave || tex["fft"] != TextureSpectrum || tex["small"] != TextureBuffer {
		t.Errorf("bindings %v", tex)
	}
	if len(p.Notes) == 0 {
		t.Error("no note says the image input and the varying are not what they were")
	}
}

func TestParseShadertoy(t *testing.T) {
	p, err := Parse("toy.glsl", []byte(shadertoySample))
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != FormatShadertoy || len(p.Passes) != 1 {
		t.Fatalf("format %v with %d passes", p.Format, len(p.Passes))
	}
	f := p.Passes[0].Fragment
	if strings.Contains(f, "uniform vec3 iResolution") {
		t.Error("the shader's own iResolution declaration was kept")
	}
	if !strings.Contains(f, "mainImage(c, gl_FragCoord.xy)") {
		t.Error("no caller of mainImage")
	}
	if b := p.Passes[0].Bindings[0]; b.Uniform != "iChannel0" || b.Texture != TextureSound || b.Channel != 0 {
		t.Errorf("iChannel0 is bound to %+v", b)
	}
}

func TestParseShadertoyJSON(t *testing.T) {
	p, err := Parse("two.json", []byte(shadertoyJSONSample))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Two buffers" || p.Credit != "someone" || len(p.Passes) != 2 || len(p.Buffers) != 1 {
		t.Fatalf("%q by %q, %d passes, %d buffers", p.Name, p.Credit, len(p.Passes), len(p.Buffers))
	}
	if p.Passes[0].Target != "bufferA" || !p.Buffers[0].Persistent {
		t.Errorf("buffer A pass %+v, buffer %+v", p.Passes[0], p.Buffers[0])
	}
	a := p.Passes[0].Bindings
	if a[0].Texture != TextureBuffer || a[0].Buffer != "bufferA" || a[1].Texture != TextureSound {
		t.Errorf("buffer A's channels %+v", a)
	}
	img := p.Passes[1].Bindings
	if img[0].Buffer != "bufferA" || img[1].Texture != TextureHistory || img[2].Texture != TextureNone {
		t.Errorf("the image's channels %+v", img)
	}
	if !strings.Contains(p.Passes[1].Fragment, "float wobble") {
		t.Error("the common text is not in the image pass")
	}
}

func TestParseRefusesWhatIsNotAShader(t *testing.T) {
	if _, err := Parse("x.glsl", []byte("void main() {}")); err == nil {
		t.Error("a plain main with no header was taken")
	}
	if _, err := Parse("x.fs", []byte("/*{ \"INPUTS\": [ }*/")); err == nil {
		t.Error("a broken header was taken")
	}
}

func TestBundledParse(t *testing.T) {
	for _, n := range BundledNames {
		p, err := Bundled(n)
		if err != nil {
			t.Fatal(err)
		}
		if p.Format != FormatNative || p.Name == "" || len(p.Controls) == 0 {
			t.Errorf("%s: format %v, name %q, %d controls", n, p.Format, p.Name, len(p.Controls))
		}
		if slots, left := KnobSlots(p.Controls); len(left) > 0 || len(slots) > KnobCount {
			t.Errorf("%s: controls without a knob: %v", n, left)
		}
	}
}

func TestSizeExpressions(t *testing.T) {
	for expr, want := range map[string]int{
		"": 640, "128": 128, "$WIDTH/4": 160, "$HEIGHT * 2": 960, "max($WIDTH, $HEIGHT) / 2": 320,
		"floor($WIDTH / 3.0)": 213, "($WIDTH + $HEIGHT) / $amount": 560, "-5": 1,
	} {
		got, err := sizeEval(expr, 640, 640, 480, map[string]float64{"amount": 2})
		if err != nil || got != want {
			t.Errorf("%q is %d (%v), want %d", expr, got, err, want)
		}
	}
	for _, bad := range []string{"$NOPE", "2 +", "foo(2)", "(1"} {
		if _, err := sizeEval(bad, 640, 640, 480, nil); err == nil {
			t.Errorf("%q was read", bad)
		}
	}
}

func TestKnobs(t *testing.T) {
	cs := []Control{
		{Name: "f", Kind: ControlFloat, Min: -1, Max: 3, Default: 1},
		{Name: "c", Kind: ControlChoice, Values: []int{2, 4, 8}, Choices: []string{"two", "four", "eight"}, Default: 4},
		{Name: "p", Kind: ControlPoint, PointMax: [2]float64{10, 20}, Point: [2]float64{5, 5}},
		{Name: "col", Kind: ControlColor, Color: [4]float64{0, 0, 1, 1}},
	}
	if d := cs[0].KnobDefault(0); d != 0.5 {
		t.Errorf("float default knob %v", d)
	}
	if v := cs[0].KnobValue([2]float64{1, 0}).F[0]; v != 3 {
		t.Errorf("float at full is %v", v)
	}
	if d := cs[1].KnobDefault(0); d != 0.5 {
		t.Errorf("choice default knob %v", d)
	}
	if v := cs[1].KnobValue([2]float64{1, 0}); v.I != 8 || cs[1].KnobText(0, 1) != "eight" {
		t.Errorf("choice at full is %v, %q", v.I, cs[1].KnobText(0, 1))
	}
	if v := cs[2].KnobValue([2]float64{0.5, 0.25}).F; v[0] != 5 || v[1] != 5 {
		t.Errorf("point %v", v)
	}
	if v := cs[3].DefaultValue().F; v[2] < 0.99 || v[0] > 0.01 {
		t.Errorf("blue came back as %v", v)
	}
	slots, left := KnobSlots(cs)
	if len(slots) != 5 || len(left) != 0 || slots[3] != (KnobSlot{Control: 2, Axis: 1}) {
		t.Errorf("slots %v, left %v", slots, left)
	}
}

func TestPassesCompile(t *testing.T) {
	g := glslang(t)
	srcs := map[string]string{"sample.fs": isfSample, "toy.glsl": shadertoySample, "two.json": shadertoyJSONSample}
	for _, n := range BundledNames {
		b, err := BundledSource(n)
		if err != nil {
			t.Fatal(err)
		}
		srcs[n+".fs"] = string(b)
	}
	for name, src := range srcs {
		p, err := Parse(name, []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		errs, err := Check(p, g)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range errs {
			t.Errorf("%s: %v", name, e)
		}
	}
}

func TestErrorLinesAreTheFile(t *testing.T) {
	g := glslang(t)
	src := strings.Replace(shadertoySample, "float s = ", "float s = nope + ", 1)
	p, err := Parse("toy.glsl", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	errs, err := Check(p, g)
	if err != nil {
		t.Fatal(err)
	}
	if len(errs) != 1 {
		t.Fatalf("a shader naming nope gave %d errors", len(errs))
	}
	if got := errs[0].Error(); !strings.Contains(got, "toy.glsl line 5:") {
		t.Errorf("the error is not at toy.glsl line 5:\n%s", got)
	}
}

// glslang is glslangValidator, or a skip where it is not installed.
func glslang(t *testing.T) string {
	t.Helper()
	g := Validator()
	if g == "" {
		t.Skip("glslangValidator is not installed")
	}
	return g
}

func TestPointerIsShadertoysMouse(t *testing.T) {
	var p Pointer
	if m := p.Mouse(); m != [4]float64{} {
		t.Errorf("before a press %v", m)
	}
	p.Press(10, 20, 100, 50)
	if m := p.Mouse(); m != [4]float64{10, 20, 10, 20} {
		t.Errorf("on the press %v", m)
	}
	p.Move(30, 40, 100, 50)
	if m := p.Mouse(); m != [4]float64{30, 40, 10, -20} {
		t.Errorf("held %v", m)
	}
	cs := []Control{{Name: "amt"}, {Name: "center", Kind: ControlPoint}}
	if kx, ky, x, y, ok := p.PointKnobs(cs); !ok || kx != 1 || ky != 2 || x != 0.3 || y != 0.8 {
		t.Errorf("point knobs %d %d at %g %g, %v", kx, ky, x, y, ok)
	}
	p.Release()
	p.Move(90, 90, 100, 50)
	if m := p.Mouse(); m != [4]float64{30, 40, -10, -20} {
		t.Errorf("let go %v", m)
	}
	if _, _, _, _, ok := p.PointKnobs(cs); ok {
		t.Error("let go, it still moves the point")
	}
}
