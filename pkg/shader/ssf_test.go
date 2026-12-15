package shader

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ssfScenes are the rack's own SSF scenes.
var ssfScenes = []string{"../../scenes/ssf/rings.synScene", "../../scenes/ssf/trails.synScene"}

func ssfParseFolder(t *testing.T, dir string) *Program {
	t.Helper()
	main := filepath.Join(dir, "main.glsl")
	src, err := os.ReadFile(main) //nolint:gosec // the rack's own scenes
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParseReadingVertex(main, src, os.ReadFile)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSSFControls(t *testing.T) {
	p := ssfParseFolder(t, ssfScenes[0])
	if p.Format != FormatSSF || p.Name != "Rings" {
		t.Fatalf("format %v, name %q", p.Format, p.Name)
	}
	want := map[string]struct {
		kind   ControlKind
		typ    string
		motion Motion
	}{
		"ring_count": {ControlFloat, "float", MotionSmooth},
		"tint":       {ControlColor, "vec3", MotionNone},
		"center":     {ControlPoint, "vec2", MotionNone},
		"spin":       {ControlFloat, "float", MotionSpeed},
		"flash":      {ControlEvent, "float", MotionBangSmooth},
		"look":       {ControlChoice, "float", MotionNone},
		"mirror":     {ControlBool, "float", MotionNone},
	}
	if len(p.Controls) != len(want) {
		t.Fatalf("%d controls, want %d", len(p.Controls), len(want))
	}
	for _, c := range p.Controls {
		w := want[c.Name]
		if c.Kind != w.kind || c.Type != w.typ || c.Motion != w.motion {
			t.Errorf("%s: %v %s %v, want %v %s %v", c.Name, c.Kind, c.Type, c.Motion, w.kind, w.typ, w.motion)
		}
	}
	tint := p.Controls[1]
	if tint.Color != [4]float64{0.2, 0.7, 1, 1} {
		t.Errorf("tint's DEF_COLOR read as %v", tint.Color)
	}
	look := p.Controls[5]
	if v := look.KnobValue([2]float64{1, 0}); v.F[0] != 2 || look.Choices[2] != "neon" {
		t.Errorf("look at its last choice gives %v (%q)", v.F, look.Choices)
	}
	if !strings.Contains(p.Passes[0].Fragment, "uniform vec3 tint;") || !strings.Contains(p.Passes[0].Fragment, "uniform float mirror;") {
		t.Error("an SSF control's uniform is not its own type")
	}
}

func TestSSFPassesAndScript(t *testing.T) {
	p := ssfParseFolder(t, ssfScenes[1])
	if len(p.Passes) != 2 || p.Passes[0].Target != "trail" || p.Passes[1].Target != "" || p.Passes[1].Index != 1 {
		t.Fatalf("passes %+v", p.Passes)
	}
	if len(p.Buffers) != 1 || !p.Buffers[0].Persistent || !p.Buffers[0].Float {
		t.Errorf("buffers %+v", p.Buffers)
	}
	if p.Script == "" {
		t.Fatal("script.js not read")
	}
	got := map[string]int{}
	for _, e := range p.Extras {
		got[e.Name] = e.Size
	}
	if got["dot_pos"] != 2 || got["dot_hue"] != 1 || got["trail_fade"] != 1 || len(got) != 3 {
		t.Errorf("the script's uniforms read as %v", got)
	}
}

func TestSSFArchive(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range []string{"main.glsl", "scene.json", "script.js"} {
		b, err := os.ReadFile(filepath.Join(ssfScenes[1], n)) //nolint:gosec // the rack's own scenes
		if err != nil {
			t.Fatal(err)
		}
		w, err := zw.Create("trails.synScene/" + n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	p, err := Parse("trails.zip", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Trails" || p.Script == "" || len(p.Passes) != 2 {
		t.Errorf("from a zip: %q, script %d bytes, %d passes", p.Name, len(p.Script), len(p.Passes))
	}
}

func TestSSFMainAlone(t *testing.T) {
	p, err := Parse("main.glsl", []byte("vec4 renderMain() { return vec4(_uv, syn_BassLevel, 1); }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != FormatSSF || len(p.Passes) != 1 {
		t.Errorf("format %v, %d passes", p.Format, len(p.Passes))
	}
	if _, err := Parse("scene.json", []byte(`{"TITLE": "x"}`)); err == nil {
		t.Error("a scene.json alone was read")
	}
}

func TestSSFCasts(t *testing.T) {
	cases := []struct{ in, want string }{
		{"float a = 1.0; float b = a * 2;", "float a = 1.0; float b = a * 2.0;"},
		{"vec2 u; u /= 5;", "vec2 u; u /= 5.0;"},
		{"float x = pow(sin(t), 2);", "float x = pow(sin(t), 2.0);"},
		{"float y = (sin(t) + 1) / 2;", "float y = (sin(t) + 1.0) / 2.0;"},
		{"int i = 3; float z = i / 2.0;", "int i = 3; float z = float(i) / 2.0;"},
		{"int i = 3; int j = i / 2;", "int i = 3; int j = i / 2;"},
		{"vec2 p; vec2 q = p * 2 - 1;", "vec2 p; vec2 q = p * 2.0 - 1.0;"},
		{"float k = 1.5f;", "float k = 1.5;"},
		{"int n; float m = mod(n, 2);", "int n; float m = mod(float(n), 2.0);"},
		{"float a; float c = clamp(a, 0, 1);", "float a; float c = clamp(a, 0.0, 1.0);"},
		{"int a; int c = clamp(a, 0, 1);", "int a; int c = clamp(a, 0, 1);"},
		{"int id; float f, g; id = f < g ? 0 : 1;", "int id; float f, g; id = f < g ? 0 : 1;"},
		{"float w; float h = w * i * 2;", "float w; float h = w * i * 2.0;"},
	}
	for _, c := range cases {
		got := ssfCasts(c.in, glslTypesOf(c.in, ssfLibrary, nil))
		if got != c.want {
			t.Errorf("%s\n got %s\nwant %s", c.in, got, c.want)
		}
	}
}

func TestSSFCompiles(t *testing.T) {
	g := glslang(t)
	for _, dir := range ssfScenes {
		p := ssfParseFolder(t, dir)
		errs, err := Check(p, g)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range errs {
			t.Errorf("%s: %v", dir, e)
		}
	}
	// Every SSF function, called once, compiles.
	main := `vec4 renderMain() {
	vec2 p = _uvc; float f = 0.5; vec3 c = vec3(f); vec4 c4 = vec4(c, 1.0);
	_uv2uvc(p); _uvc2uv(p);
	f += _scale(f, 0.0, 2.0) + _map(f, 0.0, 1.0, 2.0, 3.0) + _smin(f, 0.2, 0.1) + _rand(f) + _rand(p);
	f += _pulse(f, 0.5, 0.2) + _sqPulse(f, 0.5, 0.2) + _inRange(p) + _inRange(c, 0.0, 1.0) + _triWave(f, 2.0);
	f += _pixelate(f, 5.0) + _mix3(f, f, f, f) + _mix4(f, f, f, f, f) + _mix5(f, f, f, f, f, f) + _nsin(f) + _ncos(f) + _nclamp(f);
	f += _noise(f) + _noise(p) + _noise(c) + _fbm(f) + _fbm(p, 3.0) + _fbm(c) + _statelessContinuousChaotic(TIME);
	f += _hash11(f) + _hash12(p) + _hash13(c) + _hash21(f).x + _hash22(p).x + _hash23(c).x + _hash31(f).x + _hash32(p).x + _hash33(c).x;
	f += _hash41(f).x + _hash42(p).x + _hash43(c).x + _hash44(c4).x;
	p = _rotate(p, f) + _mirror(p) + _toPolar(p) + _toPolarTrue(p) + _toRect(p);
	c = _rgb2hsv(c) + _hsv2rgb(c) + _normalizeRGB(1.0, 2.0, 3.0) + _palette(f, c, c, c, c);
	c += _brightness(c, f) + _gamma(c, f) + _contrast(c, f) + _saturation(c, f) + _hueRotate(c, 90.0) + _invert(c, f);
	c += _grayscale(c) + _grayscale(c, f) + _dichrome(c, c, c) + _diChrome(c, c, c) + vec3(_luminance(c));
	c4 += _loadMedia() + _loadMedia(p) + _loadMedia(f) + _textureMedia(p) + _loadMediaAsMask() + _textureMediaAsMask(p);
	c4 += _edgeDetect(syn_FinalPass) + _edgeDetectSobel(syn_FinalPass, p) + _edgeDetectMedia() + _edgeDetectSobelMedia();
	c4 += _hBlurTiltShift(syn_FinalPass) + _vBlurTiltShift(syn_FinalPass, p, 4.0, 0.5);
	c4 += texture(syn_Spectrum, f) + texture(syn_LevelTrail, p.x) + _mouse + vec4(_click, f);
	f += syn_BPMSin4 + syn_BPMTri8 + syn_BeatTime + syn_Intensity + FRAMECOUNT + float(PASSINDEX) + syn_MediaType + PI;
	if (_isMediaActive()) f += 1;
	return c4 + vec4(c, f) + vec4(p, _muv + _muvc + _xy + RENDERSIZE);
}
`
	p, err := Parse("main.glsl", []byte(main))
	if err != nil {
		t.Fatal(err)
	}
	errs, err := Check(p, g)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range errs {
		t.Error(e)
	}
}

func TestSSFMotion(t *testing.T) {
	p := &Program{Controls: []Control{
		{Name: "s", Kind: ControlFloat, Max: 1, Motion: MotionSmooth, Rate: 0.5},
		{Name: "v", Kind: ControlFloat, Max: 1, Motion: MotionSpeed},
		{Name: "b", Kind: ControlEvent, Max: 1, Motion: MotionBang},
		{Name: "n", Kind: ControlEvent, Max: 1, Motion: MotionCounter},
	}}
	var m ControlMotion
	frame := func(s, v, b float64) []Value {
		vals := []Value{
			p.Controls[0].KnobValue([2]float64{s}), p.Controls[1].KnobValue([2]float64{v}),
			p.Controls[2].KnobValue([2]float64{b}), p.Controls[3].KnobValue([2]float64{b}),
		}
		m.Step(p, vals, 1.0/60)
		return vals
	}
	frame(0, 1, 0)
	v := frame(1, 1, 1)
	if v[0].F[0] != 0.5 {
		t.Errorf("smooth moved to %v, want half way", v[0].F[0])
	}
	if d := v[1].F[0] - 2.0/60; d > 1e-6 || d < -1e-6 {
		t.Errorf("speed ran to %v, want 2/60", v[1].F[0])
	}
	if v[2].F[0] != 1 || v[3].F[0] != 1 {
		t.Errorf("the bang and the counter read %v and %v on the press", v[2].F[0], v[3].F[0])
	}
	v = frame(1, 1, 1)
	if v[2].F[0] != 0 || v[3].F[0] != 1 {
		t.Errorf("held: the bang reads %v, the counter %v", v[2].F[0], v[3].F[0])
	}
	frame(1, 1, 0)
	if v = frame(1, 1, 1); v[3].F[0] != 2 {
		t.Errorf("the counter reads %v after two presses", v[3].F[0])
	}
}
