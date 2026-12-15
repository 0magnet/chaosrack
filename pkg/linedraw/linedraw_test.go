package linedraw

import (
	"math"
	"strings"
	"testing"
)

// recordingGL is a GL that keeps what is drawn and the buffers' contents.
type recordingGL struct {
	bufs    map[int][]float32
	next    int
	draws   []string
	uniform map[string]bool
}

func newRecordingGL() *recordingGL {
	return &recordingGL{bufs: map[int][]float32{}, uniform: map[string]bool{}}
}

func (g *recordingGL) ProgramNew(v, f string) (any, string, bool) { return 1, "", true }
func (g *recordingGL) ProgramDelete(any)                          {}
func (g *recordingGL) ProgramUse(any)                             {}
func (g *recordingGL) UniformLocation(_ any, n string) (any, bool) {
	src := VertexShader + FragmentShader
	declared := strings.Contains(src, " "+n+";") || strings.Contains(src, " "+n+"[")
	return n, declared
}
func (g *recordingGL) Uniform1f(l any, _ float32)             { g.uniform[l.(string)] = true }
func (g *recordingGL) Uniform1i(l any, _ int)                 { g.uniform[l.(string)] = true }
func (g *recordingGL) Uniform3f(l any, _, _, _ float32)       { g.uniform[l.(string)] = true }
func (g *recordingGL) UniformMatrix4(l any, _ *[16]float32)   { g.uniform[l.(string)] = true }
func (g *recordingGL) BufferNew() any                         { g.next++; return g.next }
func (g *recordingGL) BufferDelete(any)                       {}
func (g *recordingGL) ArrayData(b any, v []float32)           { g.bufs[b.(int)] = append([]float32(nil), v...) }
func (g *recordingGL) ArrayAlloc(b any, n int)                { g.bufs[b.(int)] = make([]float32, n) }
func (g *recordingGL) ArraySubData(b any, o int, v []float32) { copy(g.bufs[b.(int)][o:], v) }
func (g *recordingGL) IndexData(any, []uint16)                {}
func (g *recordingGL) VertexArrayNew() any                    { g.next++; return g.next }
func (g *recordingGL) VertexArrayDelete(any)                  {}
func (g *recordingGL) VertexArrayBind(any)                    {}
func (g *recordingGL) AttribFloats(_, _, _, _ int)            {}
func (g *recordingGL) DrawArrays(m Mode, first, count int) {
	g.draws = append(g.draws, "arrays "+itoa(int(m))+" "+itoa(first)+" "+itoa(count))
}
func (g *recordingGL) DrawElements(m Mode, count int) {
	g.draws = append(g.draws, "elements "+itoa(int(m))+" "+itoa(count))
}
func (g *recordingGL) TextureNew() any                     { return 1 }
func (g *recordingGL) TextureDelete(any)                   {}
func (g *recordingGL) TextureUpload(any, int, int, []byte) {}
func (g *recordingGL) TextureBind(int, any)                {}
func (g *recordingGL) BlendAdd(bool)                       {}

func itoa(i int) string {
	if i < 0 {
		return "-" + itoa(-i)
	}
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

// Every uniform the Drawer sets is one the shaders declare, so a rename in
// the page's source cannot leave a front end setting nothing.
func TestUniformsAreDeclared(t *testing.T) {
	g := newRecordingGL()
	d := New(g)
	if err := d.Init(); err != nil {
		t.Fatal(err)
	}
	u := UniformsDefault()
	u.Colors = 6 // a colormap, so the palette is bound
	d.UniformsSet(&u)
	for _, n := range uniformNames {
		if !g.uniform[n] {
			t.Errorf("%s is not declared in the shaders, or not set", n)
		}
	}
}

func TestMeshDrawsLinesAndPoints(t *testing.T) {
	g := newRecordingGL()
	d := New(g)
	if err := d.Init(); err != nil {
		t.Fatal(err)
	}
	d.MeshDraw(&Mesh{Vertices: []float32{0, 0, 0, 1, 0, 0, 1, 1, 0}, Indices: []uint16{0, 1, 1, 2}})
	d.MeshDraw(&Mesh{Vertices: []float32{0, 0, 0, 1, 0, 0, 1, 1, 0}, Points: [2]int{1, 9}})
	want := []string{"elements 1 4", "arrays 0 1 2"}
	if strings.Join(g.draws, "|") != strings.Join(want, "|") {
		t.Fatalf("draws %q, want %q", g.draws, want)
	}
	// Ages default to the vertex's order.
	if got := g.bufs[d.vbuf.(int)][MeshVertex+3]; got != 0.5 {
		t.Fatalf("middle vertex's trail place %v, want 0.5", got)
	}
}

func TestRingHoldsAtMostCap(t *testing.T) {
	g := newRecordingGL()
	r := Ring{Cap: 10}
	m := &Mesh{Vertices: make([]float32, 3*4), Indices: []uint16{0, 1, 1, 2, 2, 3}}
	from := 0
	for i := range 7 {
		var v []float32
		v, from = SegmentsAppend(nil, m, Identity(), float32(i), from, 3)
		r.Push(g, Lines, v)
		if r.Len() > r.Cap {
			t.Fatalf("push %d: %d vertices in a ring of %d", i, r.Len(), r.Cap)
		}
		total := 0
		for _, s := range r.Spans(-1) {
			if s[0] < 0 || s[0]+s[1] > r.Cap {
				t.Fatalf("push %d: span %v outside the ring", i, s)
			}
			total += s[1]
		}
		if total != r.Len() {
			t.Fatalf("push %d: spans cover %d of %d", i, total, r.Len())
		}
	}
	if len(g.bufs[r.buf.(int)]) != r.Cap*MeshVertex {
		t.Fatalf("buffer of %d floats, want %d", len(g.bufs[r.buf.(int)]), r.Cap*MeshVertex)
	}
	if len(r.pushes) > r.Cap/6+1 {
		t.Fatalf("%d push notes kept for a ring of %d", len(r.pushes), r.Cap)
	}
}

// Only what was traced after since is drawn, and lines are whole.
func TestRingSpansByAge(t *testing.T) {
	g := newRecordingGL()
	r := Ring{Cap: 8}
	line := func(birth float32) []float32 {
		return []float32{0, 0, 0, 0, 1, birth, 1, 0, 0, 1, 1, birth}
	}
	for i := range 5 {
		r.Push(g, Lines, line(float32(i)))
	}
	// Births 1 to 4 are held (8 slots), newest at slots 0-1 after the wrap.
	// Births 3 and 4: slots 6-7 and, after the wrap, 0-1.
	if got := r.Spans(2.5); len(got) != 2 || got[0] != [2]int{6, 2} || got[1] != [2]int{0, 2} {
		t.Fatalf("spans after 2.5: %v", got)
	}
	r.Draw(g, 2.5)
	if strings.Join(g.draws, "|") != "arrays 1 6 2|arrays 1 0 2" {
		t.Fatalf("draws %q", g.draws)
	}
	if got := r.Spans(10); got != nil {
		t.Fatalf("spans after the newest: %v", got)
	}
}

func near(a, b [3]float32) bool {
	for i := range 3 {
		if math.Abs(float64(a[i]-b[i])) > 1e-4 {
			return false
		}
	}
	return true
}

// A line traced in the model, kept in the ring, lands where the live
// model draws it under the same view; turning the view afterwards turns
// the kept line as it turns the model: rigidly.
func TestRingIsModelSpace(t *testing.T) {
	p := [3]float32{0.3, -0.7, 1.1}
	m := &Mesh{Vertices: []float32{p[0], p[1], p[2], 0, 0, 0}, Indices: []uint16{0, 1}}
	kept, _ := SegmentsAppend(nil, m, Identity(), 0, 0, 1)
	stored := [3]float32{kept[0], kept[1], kept[2]}
	for _, view := range [][3]float64{{0, 0, 0}, {0.4, 1.2, -2}, {3, -1, 0.5}} {
		v := Rotation(view[0], view[1], view[2])
		lx, ly, lz := Apply(v, p[0], p[1], p[2])
		rx, ry, rz := Apply(v, stored[0], stored[1], stored[2])
		if !near([3]float32{lx, ly, lz}, [3]float32{rx, ry, rz}) {
			t.Fatalf("view %v: kept line at %v %v %v, model at %v %v %v", view, rx, ry, rz, lx, ly, lz)
		}
	}
}

// With the sweep on, the model turns inside the persistence frame (S) and
// a drag turns the view (V): the live model is drawn at V·S, a line kept
// at S·p and drawn at V. They meet on the frame they are traced, and a
// later sweep moves the model on without moving what was kept.
func TestSweepAndViewSplit(t *testing.T) {
	p := [3]float32{1.5, 0, 0.5}
	m := &Mesh{Vertices: []float32{p[0], p[1], p[2], 0, 0, 0}, Indices: []uint16{0, 1}}
	s := Rotation(0.3, 0.9, 0)
	v := Rotation(-0.5, 0.2, 1)
	kept, _ := SegmentsAppend(nil, m, s, 0, 0, 1)
	live := Mul(v, s)
	lx, ly, lz := Apply(live, p[0], p[1], p[2])
	kx, ky, kz := Apply(v, kept[0], kept[1], kept[2])
	if !near([3]float32{lx, ly, lz}, [3]float32{kx, ky, kz}) {
		t.Fatal("the kept line and the live model part on the frame it is traced")
	}
	s2 := Rotation(0.3, 1.4, 0)
	lx2, ly2, lz2 := Apply(Mul(v, s2), p[0], p[1], p[2])
	kx2, ky2, kz2 := Apply(v, kept[0], kept[1], kept[2])
	if near([3]float32{lx2, ly2, lz2}, [3]float32{lx, ly, lz}) {
		t.Fatal("the sweep did not move the live model")
	}
	if !near([3]float32{kx2, ky2, kz2}, [3]float32{kx, ky, kz}) {
		t.Fatal("the sweep moved a kept line")
	}
}

func TestProjectionMatchesRasterview(t *testing.T) {
	// rasterview: x' = cx + (x·d + PanX)·r/aspect, y' = cy − (y·d + PanY)·r.
	f := Frame{W: 640, H: 400, Scale: 150, Aspect: 1.25, Dist: 6, PanX: 0.2, PanY: -0.4, Down: true}
	pr := Projection(f)
	for _, q := range [][3]float32{{0, 0, 0}, {1, -0.5, 2}, {-1.2, 0.8, -3}} {
		d := f.Dist / (f.Dist - float64(q[2]))
		wantX := float64(f.W)/2 + (float64(q[0])*d+f.PanX)*f.Scale/f.Aspect
		wantY := float64(f.H)/2 - (float64(q[1])*d+f.PanY)*f.Scale
		cx, cy, _ := Apply(pr, q[0], q[1], q[2])
		gotX := (float64(cx) + 1) / 2 * float64(f.W)
		gotY := (float64(cy) + 1) / 2 * float64(f.H)
		if math.Abs(gotX-wantX) > 1e-2 || math.Abs(gotY-wantY) > 1e-2 {
			t.Fatalf("%v at %.3f %.3f, rasterview puts it at %.3f %.3f", q, gotX, gotY, wantX, wantY)
		}
	}
}

func TestPushBudget(t *testing.T) {
	if got := PushBudget(RingCapDefault, 10, 1.0/60); got != RingCapDefault/2/600 {
		t.Fatalf("budget %d", got)
	}
	if got := PushBudget(1000, 100, 1.0/60); got != 64 {
		t.Fatalf("budget floor %d", got)
	}
}
