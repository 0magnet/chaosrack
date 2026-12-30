package attractor

import (
	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The colors of a flat picture inside (insidesheet.go), a level each. They are apart from
// the levels, so that another MAP colors what is there already.

// insideSheetColors are the 256 of a gradient.
type insideSheetColors struct {
	of    rasterview.Gradient
	table [256][4]uint8
}

// insideSheetGradient is how model opens.
func insideSheetGradient(model string) rasterview.Gradient {
	g := rasterview.DefaultGradient()
	_, g.Colors = InsideColors(model)
	return g
}

// insideSheetDrawn reports whether model is lines on black, and not levels everywhere.
func insideSheetDrawn(model string) bool {
	return model == modelRTA.Key || model == modelTransfer.Key
}

// ColorsSet colors the levels by g, whatever its source: they have no other place on a
// ramp. All but the spectrogram have one color of their own on a MAP that is no colormap,
// as they do by themselves.
func (s *InsideSheet) ColorsSet(g rasterview.Gradient) {
	g.Source, g.Phase, g.Camera = 2, 0, nil // Z is the level
	if s.colors.table[0][3] != 0 && g == s.colors.of {
		return
	}
	s.colors.of = g
	drawn := insideSheetDrawn(s.model)
	_, mapped := colormap.Index(g.Colors)
	for i := range s.colors.table {
		t := float32(i) / 255
		c := g.ColorAt(t, t, t, [3]float32{}, [3]float32{1, 1, 1}, t)
		switch {
		case drawn && i == 0:
			c = [3]float32{}
		case mapped || s.model == modelSpectrogram.Key:
		case drawn:
			c = ScopeGreen
		default:
			c = [3]float32{t, t, t}
		}
		for a, v := range c {
			s.colors.table[i][a] = uint8(255*clamp01(v) + 0.5)
		}
		s.colors.table[i][3] = 255
	}
	s.leveled()
}

// leveled has the whole picture be painted anew from its levels, when it is next seen.
func (s *InsideSheet) leveled() {
	s.stale = insideSheetWide
	s.changes++
}

// painted paints what of the picture is not of the levels: the newest columns, or all.
func (s *InsideSheet) painted() {
	if s.stale == 0 {
		return
	}
	s.surface.PicChange++
	s.surface.PicRows = [2]int{}
	from, to := 0, len(s.levels)
	if first := s.head - s.stale; s.rolls && s.stale < insideSheetWide {
		switch {
		case first >= 0:
			from, to = first*insideSheetHigh, s.head*insideSheetHigh
			s.surface.PicRows = [2]int{first, s.head}
		case s.head == 0:
			from = (first + insideSheetWide) * insideSheetHigh
			s.surface.PicRows = [2]int{first + insideSheetWide, insideSheetWide}
		default:
			s.paint((first+insideSheetWide)*insideSheetHigh, to)
			to = s.head * insideSheetHigh
		}
	}
	s.paint(from, to)
	if s.stale = 0; s.rolls {
		s.facesRolled()
	}
}

// paint colors the levels from one to before another.
func (s *InsideSheet) paint(from, to int) {
	pix := s.surface.Pic.Pix[4*from : 4*to]
	for i, v := range s.levels[from:to] {
		*(*[4]uint8)(pix[4*i:]) = s.colors.table[v]
	}
}
