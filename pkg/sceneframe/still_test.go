package sceneframe

import (
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

func lineFrame() *Frame {
	return &Frame{Size: image.Pt(9, 9), Cells: []Cell{{
		At: image.Rect(0, 0, 9, 9),
		Lines: rasterview.Lines{
			Segments: []float32{1, 2, 3, 4, 5, 6},
			Models:   []rasterview.Model{{Mesh: linedraw.Mesh{Vertices: []float32{1, 2, 3}}}},
		},
	}}}
}

func TestAFrameOfTheSameLinesIsStill(t *testing.T) {
	if f := lineFrame(); !f.Still(lineFrame()) || f.Still(nil) {
		t.Error("the same lines are not still, or the first frame is")
	}
	for name, change := range map[string]func(*Frame){
		"size":      func(f *Frame) { f.Size.X++ },
		"ground":    func(f *Frame) { f.Background[1]++ },
		"tint":      func(f *Frame) { f.Tint[2] = 1 },
		"place":     func(f *Frame) { f.Cells[0].At.Max.X-- },
		"a segment": func(f *Frame) { f.Cells[0].Lines.Segments[3]++ },
		"a point":   func(f *Frame) { f.Cells[0].Lines.Points = []float32{1} },
		"the width": func(f *Frame) { f.Cells[0].Lines.Width = 2 },
		"the mesh":  func(f *Frame) { f.Cells[0].Lines.Models[0].Mesh.Vertices[0]++ },
		"the pose":  func(f *Frame) { f.Cells[0].Lines.Models[0].Uniforms.M[3] = 1 },
		"a cell":    func(f *Frame) { f.Cells = append(f.Cells, Cell{}) },
		"glow":      func(f *Frame) { f.Glow = 0.5 },
		"persist":   func(f *Frame) { f.Persist = true },
		"the tube":  func(f *Frame) { f.Phosphor = &Phosphor{} },
		"water":     func(f *Frame) { f.Water = &Water{} },
		"shader":    func(f *Frame) { f.Shader = &Shader{} },
		"a take":    func(f *Frame) { f.Capture = func(*image.RGBA) {} },
		"backdrop":  func(f *Frame) { f.Backdrop = &image.RGBA{} },
		"the front": func(f *Frame) { f.Front = lineFrame() },
		"its place": func(f *Frame) { f.FrontAt.X = 3 },
		"over":      func(f *Frame) { f.FrontOver = true },
		"a picture": func(f *Frame) { f.Cells[0].Quads = []Quad{{}} },
	} {
		f := lineFrame()
		change(f)
		if f.Still(lineFrame()) || lineFrame().Still(f) {
			t.Errorf("%s changes and the frame is still", name)
		}
	}
}

func TestAFrameWithTheSameNoteIsStill(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 2, 2))
	noted := func(p *image.RGBA) *Frame {
		f := lineFrame()
		f.Cells = append(f.Cells, Cell{Quads: []Quad{{Pic: p, Note: true}}})
		return f
	}
	if !noted(pic).Still(noted(pic)) {
		t.Error("the same note is not still")
	}
	if noted(pic).Still(noted(image.NewRGBA(pic.Rect))) || noted(pic).Still(lineFrame()) {
		t.Error("another note, or none before, is still")
	}
}
