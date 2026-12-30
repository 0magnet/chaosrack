package sceneframe

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Still reports whether f, drawn after before, leaves the picture as it is: the same
// lines and notes in the same places, and nothing that runs on by itself or wants the picture.
func (f *Frame) Still(before *Frame) bool {
	if before == nil || !f.linesAlone() || !before.linesAlone() {
		return false
	}
	return f.Size == before.Size && f.Background == before.Background && f.Tint == before.Tint && f.Backdrop == before.Backdrop &&
		f.FrontAt == before.FrontAt && f.FrontOver == before.FrontOver && slices.EqualFunc(f.Cells, before.Cells, cellSame) &&
		(f.Front == nil && before.Front == nil || f.Front != nil && f.Front.Still(before.Front))
}

func cellSame(a, b Cell) bool {
	return a.At == b.At && linesSame(&a.Lines, &b.Lines) && slices.EqualFunc(a.Quads, b.Quads, noteSame)
}

// linesAlone reports whether f is lines and notes on a plain ground or a backdrop, each frame drawn afresh.
func (f *Frame) linesAlone() bool {
	if f.Image != nil || f.Glow != 0 || f.Persist || f.Shader != nil || f.Water != nil ||
		f.Phosphor != nil || f.Capture != nil || f.Take != nil || f.Crossfade != nil || f.ModelPersist != nil {
		return false
	}
	return !slices.ContainsFunc(f.Cells, func(c Cell) bool {
		return len(c.Skin) > 0 || slices.ContainsFunc(c.Quads, func(q Quad) bool { return !q.Note })
	})
}

func noteSame(a, b Quad) bool {
	return a.Pic == b.Pic && a.BL == b.BL && a.BR == b.BR && a.TL == b.TL
}

func linesSame(a, b *rasterview.Lines) bool {
	return a.Size == b.Size && a.Width == b.Width && a.Halo == b.Halo &&
		slices.Equal(a.Segments, b.Segments) && slices.Equal(a.Points, b.Points) &&
		slices.EqualFunc(a.Models, b.Models, modelSame)
}

func modelSame(a, b rasterview.Model) bool {
	return a.Uniforms == b.Uniforms && a.Segments == b.Segments && a.Points == b.Points && a.Width == b.Width &&
		meshSame(&a.Mesh, &b.Mesh)
}

func meshSame(a, b *linedraw.Mesh) bool {
	return a.Points == b.Points && a.Strip == b.Strip && a.Stride == b.Stride &&
		slices.Equal(a.Vertices, b.Vertices) && slices.Equal(a.Ages, b.Ages) &&
		slices.Equal(a.Lights, b.Lights) && slices.Equal(a.Indices, b.Indices)
}
