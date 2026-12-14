package shaderdraw

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/shader"
)

// recordGL is a GL that keeps what it is asked to do: each draw as the
// framebuffer drawn into and the program drawn with.
type recordGL struct {
	n      int
	fbTex  map[string]string
	bound  string
	prog   string
	draws  []string
	failOn string
}

func (g *recordGL) name(kind string) string { g.n++; return fmt.Sprintf("%s%d", kind, g.n) }

func (g *recordGL) ProgramNew(fragment string) (any, string, bool) {
	if g.failOn != "" && strings.Contains(fragment, g.failOn) {
		return nil, "ERROR: 2:3: 'nope' : undeclared identifier", false
	}
	return g.name("prog"), "", true
}
func (g *recordGL) ProgramDelete(any)                                 {}
func (g *recordGL) ProgramUse(p any)                                  { g.prog = p.(string) }
func (g *recordGL) UniformLocation(any, string) (any, bool)           { return 0, true }
func (g *recordGL) Uniform1f(any, float32)                            {}
func (g *recordGL) Uniform1i(any, int)                                {}
func (g *recordGL) Uniform2f(any, float32, float32)                   {}
func (g *recordGL) Uniform3f(any, float32, float32, float32)          {}
func (g *recordGL) Uniform4f(any, float32, float32, float32, float32) {}
func (g *recordGL) TextureNew(int, int, bool) any                     { return g.name("tex") }
func (g *recordGL) TextureUpload(any, int, int, []byte)               {}
func (g *recordGL) TextureDelete(any)                                 {}
func (g *recordGL) TextureBind(int, any)                              {}
func (g *recordGL) FramebufferNew(t any) any {
	fb := g.name("fb")
	g.fbTex[fb] = t.(string)
	return fb
}
func (g *recordGL) FramebufferDelete(any) {}
func (g *recordGL) DrawInto(fb any, _, _ int) {
	g.bound = "out"
	if fb != nil {
		g.bound = fb.(string)
	}
}
func (g *recordGL) Clear()             {}
func (g *recordGL) Fullscreen()        { g.draws = append(g.draws, g.prog+">"+g.bound) }
func (g *recordGL) FloatTargets() bool { return true }

// twoPasses draws a buffer and then the frame from it.
var twoPasses = "/*{\n" + `
	"CHAOSRACK": "1",
	"PASSES": [{"TARGET": "trail", "PERSISTENT": true}, {}]
}*/
void main() { fragColor = texture(trail, vec2(0.5)); }
`

func TestDrawRunsPassesInOrderAndShowsTheLast(t *testing.T) {
	gl := &recordGL{fbTex: map[string]string{}}
	d := New(gl)
	p, err := shader.Parse("two.fs", []byte(twoPasses))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.ProgramSet(p); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		gl.draws = nil
		if err := d.Draw(&shader.Frame{}, nil, 64, 32, 1); err != nil {
			t.Fatal(err)
		}
		if len(gl.draws) != 3 {
			t.Fatalf("draws %v: want the buffer pass, the image pass and the copy", gl.draws)
		}
		buf, img, out := gl.draws[0], gl.draws[1], gl.draws[2]
		bufProg, _, _ := strings.Cut(buf, ">")
		imgProg, _, _ := strings.Cut(img, ">")
		if bufProg == imgProg {
			t.Errorf("both passes drew with one program: %v", gl.draws)
		}
		if !strings.HasSuffix(out, ">out") || strings.HasSuffix(img, ">out") {
			t.Errorf("only the copy is to draw into the output: %v", gl.draws)
		}
	}
}

func TestProgramSetKeepsTheLastWhenOneFails(t *testing.T) {
	gl := &recordGL{fbTex: map[string]string{}}
	d := New(gl)
	good, err := shader.Bundled("plasma")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.ProgramSet(good); err != nil {
		t.Fatal(err)
	}
	gl.failOn = "nope"
	bad, err := shader.Parse("bad.fs", []byte("/*{\"CHAOSRACK\": \"1\"}*/\nvoid main() {\n\tfragColor = vec4(nope);\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	err = d.ProgramSet(bad)
	var ce *shader.CompileError
	if !errors.As(err, &ce) || !strings.Contains(ce.Log, "bad.fs line 3:") {
		t.Errorf("error %v: want bad.fs line 3", err)
	}
	if d.Program() != good {
		t.Error("a program that failed replaced the one drawing")
	}
}

func TestAResizeKeepsAPersistentBuffer(t *testing.T) {
	gl := &recordGL{fbTex: map[string]string{}}
	d := New(gl)
	p, err := shader.Parse("two.fs", []byte(twoPasses))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.ProgramSet(p); err != nil {
		t.Fatal(err)
	}
	if err := d.Draw(&shader.Frame{}, nil, 64, 32, 1); err != nil {
		t.Fatal(err)
	}
	gl.draws = nil
	if err := d.Draw(&shader.Frame{}, nil, 128, 64, 1); err != nil {
		t.Fatal(err)
	}
	// The old buffer copied into both new ones, then the passes and the copy out.
	if len(gl.draws) != 5 || !strings.HasPrefix(gl.draws[0], d.copy.(string)+">") || !strings.HasPrefix(gl.draws[1], d.copy.(string)+">") {
		t.Errorf("draws %v: want the buffer copied into its two new targets first", gl.draws)
	}
	if b := d.bufs["trail"]; b.t[0].size.X != 128 || b.t[1].size.X != 128 {
		t.Errorf("buffer sizes %v %v", b.t[0].size, b.t[1].size)
	}
}
