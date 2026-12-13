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
