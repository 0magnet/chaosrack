package shader

import (
	"strings"
	"testing"
)

func TestGLSL1NamesRenamesOnlyTheShadersOwn(t *testing.T) {
	body := `float sign(vec2 a, vec2 b, vec2 c) { return sign(a.x - b.x) * c.y; }
float round(float x) { return floor(x + 0.5); }
void main() { float s = sign(p, q, r) + sign(1.0) + round(2.4) + length; }`
	got := glsl1Names(body, []string{"length"})
	for _, want := range []string{
		"float rack_sign(vec2 a, vec2 b, vec2 c)", // the shader's, by its three arguments
		"return sign(a.x - b.x)",                  // the built-in's one
		"rack_sign(p, q, r) + sign(1.0)",
		"float rack_round(float x)", "rack_round(2.4)", // GLSL ES 3.00's own name
		"+ rack_length;", // an input
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestGLSL1GlobalsMoveIntoMainKeepingLines(t *testing.T) {
	body := "const float k = 2.0;\nfloat d = min(progress,\n\t1.0 - progress);\nvoid main() {\n\tgl_FragColor = vec4(d * k);\n}\n"
	got := glsl1Globals(body)
	if strings.Count(got, "\n") != strings.Count(body, "\n") {
		t.Errorf("lines moved:\n%s", got)
	}
	for _, want := range []string{"const float k = 2.0;", "float d ", "void main() { d = min(progress, 1.0 - progress);"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "d = min(progress,\n") {
		t.Errorf("the value stayed where it was:\n%s", got)
	}
}

func TestShadertoyTakesTheVSCodeExtensionsFiles(t *testing.T) {
	src := "#iChannel0 \"file://song.mp3\"\nuniform vec2 iResolution;\nvoid main() {\n\tgl_FragColor = texture2D(iChannel0, gl_FragCoord.xy / iResolution.xy);\n}\n"
	p, err := Parse("old.glsl", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != FormatShadertoy || len(p.Passes) != 1 {
		t.Fatalf("read as %v with %d passes", p.Format, len(p.Passes))
	}
	f := p.Passes[0].Fragment
	if strings.Contains(f, "#iChannel0") || strings.Contains(f, "mainImage(c") || !strings.Contains(f, "rackFragColor = texture(iChannel0") {
		t.Errorf("not turned into a main of its own:\n%s", f)
	}
	if !strings.Contains(strings.Join(p.Notes, "\n"), `#iChannel0 "file://song.mp3" is not loaded`) {
		t.Errorf("notes %q", p.Notes)
	}
	checkCompiles(t, p)
}

// checkCompiles compiles p's passes where glslangValidator is installed.
func checkCompiles(t *testing.T, p *Program) {
	t.Helper()
	g := Validator()
	if g == "" {
		return
	}
	errs, err := Check(p, g)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range errs {
		t.Error(e)
	}
}

func TestGLSL1CastsWriteTheFloatsGLSL120Implies(t *testing.T) {
	body := `float f(float x) { if (x > 1.0) return 0; return 1.0; }
int g(int n) { return 0; }
void main() {
	int n = 3;
	float k = 2;
	bool a = bars > 0 && 1 < bars && bars - 1 > 0.5 && n > 0;
	bool b = int(floor(k)) == endx;
	float c = bars * 2 + v.x * 2 + bars > 2 * n;
}`
	got := glsl1Casts(body, []string{"bars", "endx"})
	for _, want := range []string{
		"return 0.0;", "int g(int n) { return 0; }", "float k = 2.0;",
		"bars > 0.0 &&", "1.0 < bars", "bars - 1.0 > 0.5", "n > 0;",
		"float(int(floor(k))) == endx",
		"bars * 2.0 + v.x * 2 +", "2 * n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestISFVertexShaderRunsAtEachPixel(t *testing.T) {
	fs := `/*{"ISFVSN": "2", "INPUTS": [{"NAME": "amt", "TYPE": "float"}], "PASSES": [{"TARGET": "last", "PERSISTENT": true}, {}]}*/
#if __VERSION__ <= 120
varying vec2 left_coord;
#else
in vec2 left_coord;
#endif
void main() {
	gl_FragColor = IMG_NORM_PIXEL(last, left_coord) * amt;
}
`
	vs := `out vec2 left_coord;
out vec2 spare;
void main() {
	isf_vertShaderInit();
	left_coord = isf_FragNormCoord - vec2(1.0 / RENDERSIZE.x, 0.0);
	spare = left_coord;
}
`
	p, err := Parse("life.fs", []byte(fs))
	if err != nil {
		t.Fatal(err)
	}
	if !p.VertexWanted {
		t.Error("read alone, it does not ask for its vertex shader")
	}
	p, err = ParseWithVertex("life.fs", []byte(fs), []byte(vs))
	if err != nil {
		t.Fatal(err)
	}
	if p.VertexWanted || len(p.Notes) != 0 {
		t.Errorf("wanted %v, notes %q", p.VertexWanted, p.Notes)
	}
	f := p.Passes[0].Fragment
	for _, want := range []string{"void main() { rack_vertexMain();", "void rack_vertexMain() {", "vec2 spare;", "life.vs"} {
		if !strings.Contains(f+p.Passes[0].Sources[sourceVertex], want) {
			t.Errorf("no %q in\n%s", want, f)
		}
	}
	if strings.Contains(f, "isf_vertShaderInit") {
		t.Errorf("isf_vertShaderInit left in:\n%s", f)
	}
	checkCompiles(t, p)
}

func TestShadertoySelfChannelIsTheLastFrame(t *testing.T) {
	src := "#iChannel0 \"self\"\nvoid mainImage(out vec4 c, in vec2 p) {\n\tc = texture(iChannel0, p / iResolution.xy) * 0.9 + texture(iChannel1, vec2(0.0));\n}\n"
	p, err := Parse("swirl.glsl", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Texture{}
	for _, b := range p.Passes[0].Bindings {
		got[b.Uniform] = b.Texture
	}
	if got["iChannel0"] != TextureLastFrame || got["iChannel1"] != TextureSound {
		t.Errorf("bindings %v", got)
	}
	if strings.Contains(p.Passes[0].Fragment, "#iChannel0") {
		t.Errorf("the line is left in:\n%s", p.Passes[0].Fragment)
	}
	checkCompiles(t, p)
}
