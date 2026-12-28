package rackhost

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/vector"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/videoin"
	"github.com/0magnet/chaosrack/pkg/videoscope"
)

// The Video scopes on this rack: what pkg/videoscope reads of the camera's newest frame
// with the effects on it, painted as the page paints it.

// videoScopeBank is the scopes, and the pictures they last painted.
type videoScopeBank struct {
	scopes   videoscope.Scopes
	of       *videoin.Frame
	as       attractor.VideoScopeSettings
	painted  [2][]byte
	screens  [3]videoScopeScreen
	pictures int // counts the frames read
}

// videoScopeScreen is one screen as it was last painted, and its graticule.
type videoScopeScreen struct {
	m, graticule *image.RGBA
	picture      int
	mark         int // where the place played is, as attractor has it
	parade, hd   bool
}

// videoScopesRead has the scopes be of the newest frame, and is that frame, nil with
// none. Called with r.mu held.
func (r *Rack) videoScopesRead() *videoin.Frame {
	b, f := &r.videoScopes, r.camFrame()
	s := attractor.VideoScopeSettingsFrom(r.number, r.value)
	if f != nil {
		s = s.Of(f.H)
	}
	if f == b.of && s == b.as {
		return f
	}
	b.of, b.as = f, s
	b.pictures++
	if f != nil {
		b.scopes.Read(f, s.Settings)
		b.painted[0], b.painted[1] = b.scopes.PaintWaveform(b.painted[0], s.Waveform), b.scopes.PaintVector(b.painted[1], s.Vector)
	}
	return f
}

// videoScopeScreen is screen i w by h with what draw puts on its glass, as it was if
// neither the picture nor a knob is another.
func (r *Rack) videoScopeScreen(i, w, h int, draw func(b *videoScopeBank, s *videoScopeScreen, f *videoin.Frame)) *image.RGBA {
	b, f := &r.videoScopes, r.videoScopesRead()
	s := &b.screens[i]
	sized := s.m != nil && s.m.Rect.Dx() == w && s.m.Rect.Dy() == h
	mark := 0
	if at, on := r.drawnSoundAt(); on && i == 2 {
		mark = 1 + int(at*float64(w))
	}
	if sized && s.picture == b.pictures && s.mark == mark {
		return s.m
	}
	if !sized {
		s.m, s.graticule = image.NewRGBA(image.Rect(0, 0, w, h)), nil
	}
	s.picture, s.mark = b.pictures, mark
	fillRGBA(s.m, attractor.VideoScopeGlass, 1)
	draw(b, s, f)
	return s.m
}

func (r *Rack) videoWaveformFrame(w, h int) *image.RGBA {
	return r.videoScopeScreen(0, w, h, func(b *videoScopeBank, s *videoScopeScreen, f *videoin.Frame) {
		if f != nil {
			videoScopeTrace(s.m, s.m.Rect, b.painted[0], videoscope.WaveformWide, videoscope.WaveformHigh)
		}
		if parade := b.as.Show == videoscope.ShowParade; s.graticule == nil || s.parade != parade {
			s.parade = parade
			s.graticule = videoScopeGraticule(s.m.Rect, s.m.Rect, videoscope.GraticuleWaveform(parade))
		}
		draw.Draw(s.m, s.m.Rect, s.graticule, image.Point{}, draw.Over)
	})
}

func (r *Rack) videoVectorFrame(w, h int) *image.RGBA {
	return r.videoScopeScreen(1, w, h, func(b *videoScopeBank, s *videoScopeScreen, f *videoin.Frame) {
		side := min(w, h)
		round := image.Rect(0, 0, side, side).Add(image.Pt((w-side)/2, (h-side)/2))
		if f != nil {
			videoScopeTrace(s.m, round, b.painted[1], videoscope.VectorSize, videoscope.VectorSize)
		}
		if s.graticule == nil || s.hd != b.as.HD {
			s.hd = b.as.HD
			s.graticule = videoScopeGraticule(s.m.Rect, round, videoscope.GraticuleVector(b.as.Matrix()))
		}
		draw.Draw(s.m, s.m.Rect, s.graticule, image.Point{}, draw.Over)
	})
}

// videoLineFrame is the picture, with the line that is read marked and the place that is
// played.
func (r *Rack) videoLineFrame(w, h int) *image.RGBA {
	return r.videoScopeScreen(2, w, h, func(b *videoScopeBank, s *videoScopeScreen, f *videoin.Frame) {
		at := s.m.Rect
		if f != nil {
			x, y, dw, dh := attractor.VideoScopeFit(f.W, f.H, float64(w), float64(h))
			at = image.Rect(int(x), int(y), int(x+dw), int(y+dh))
		}
		if at.Empty() {
			return
		}
		if f != nil {
			videoLinePaint(s.m, at, f, b.as.Line)
		}
		if s.mark > 0 {
			x := at.Min.X + (s.mark-1)*at.Dx()/w
			draw.Draw(s.m, image.Rect(x, at.Min.Y, x+1, at.Max.Y).Intersect(at), image.NewUniform(attractor.VideoScopeMark), image.Point{}, draw.Over)
		}
	})
}

// videoLinePaint puts f in at, and if line is one, what is not that line darker.
func videoLinePaint(m *image.RGBA, at image.Rectangle, f *videoin.Frame, of int) {
	draw.Draw(m, at, videoin.Cover(f, at.Dx(), at.Dy()), image.Point{}, draw.Over)
	if of == 0 {
		return
	}
	line := at.Min.Y + int(attractor.VideoScopeLineY(of, f.H)*float64(at.Dy()))
	mark := image.Rect(at.Min.X, line, at.Max.X, line+1)
	for _, shade := range []image.Rectangle{image.Rect(at.Min.X, at.Min.Y, at.Max.X, line-1), image.Rect(at.Min.X, line+2, at.Max.X, at.Max.Y)} {
		draw.Draw(m, shade.Intersect(at), image.NewUniform(attractor.VideoScopeShade), image.Point{}, draw.Over)
	}
	draw.Draw(m, mark, image.NewUniform(attractor.VideoScopeMark), image.Point{}, draw.Over)
}

// videoScopeTrace adds a painted scope, wide by high, to the glass in at.
func videoScopeTrace(m *image.RGBA, at image.Rectangle, painted []byte, wide, high int) {
	at = at.Intersect(m.Rect)
	for y := range at.Dy() {
		fy := min(max((float64(y)+0.5)*float64(high)/float64(at.Dy())-0.5, 0), float64(high-1))
		y0 := int(fy)
		y1, ty := min(y0+1, high-1), int(256*(fy-float64(y0)))
		row := m.Pix[m.PixOffset(at.Min.X, at.Min.Y+y):]
		for x := range at.Dx() {
			fx := min(max((float64(x)+0.5)*float64(wide)/float64(at.Dx())-0.5, 0), float64(wide-1))
			x0 := int(fx)
			x1, tx := min(x0+1, wide-1), int(256*(fx-float64(x0)))
			a, b := painted[4*(y0*wide+x0):], painted[4*(y0*wide+x1):]
			c, d := painted[4*(y1*wide+x0):], painted[4*(y1*wide+x1):]
			for i := range 3 {
				up := int(a[i])*(256-tx) + int(b[i])*tx
				down := int(c[i])*(256-tx) + int(d[i])*tx
				row[4*x+i] = uint8(min(int(row[4*x+i])+(up*(256-ty)+down*ty)>>16, 255)) //nolint:gosec // it is at most 255
			}
		}
	}
}

// videoScopeGraticule is g on a screen's size, in its part at.
func videoScopeGraticule(size, at image.Rectangle, g videoscope.Graticule) *image.RGBA {
	m := image.NewRGBA(size)
	place := func(x, y float32) [2]float64 {
		return [2]float64{
			float64(at.Min.X) + float64(at.Dx())*(1+float64(x))/2,
			float64(at.Min.Y) + float64(at.Dy())*(1-float64(y))/2,
		}
	}
	pen := vector.NewRasterizer(size.Dx(), size.Dy())
	for _, weight := range []scope.Weight{scope.WeightTick, scope.WeightDiv, scope.WeightAxis} {
		pen.Reset(size.Dx(), size.Dy())
		for _, l := range g.Lines {
			if l.W == weight {
				videoScopeLine(pen, place(l.X0, l.Y0), place(l.X1, l.Y1))
			}
		}
		pen.Draw(m, size, image.NewUniform(attractor.VideoScopeInks[weight]), image.Point{})
	}
	ink := attractor.VideoScopeInk
	for _, mark := range g.Marks {
		p := place(mark.X, mark.Y)
		drawText(m, int(p[0])-7*len(mark.Text)/2, int(p[1])-6, mark.Text, color.RGBA{ink.R, ink.G, ink.B, 255}, float64(ink.A)/255)
	}
	return m
}

// videoScopeLine adds a line a pixel wide to pen.
func videoScopeLine(pen *vector.Rasterizer, a, b [2]float64) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	long := max(math.Hypot(dx, dy), 1e-6)
	x, y := -dy/long/2, dx/long/2
	pen.MoveTo(float32(a[0]+x), float32(a[1]+y))
	pen.LineTo(float32(b[0]+x), float32(b[1]+y))
	pen.LineTo(float32(b[0]-x), float32(b[1]-y))
	pen.LineTo(float32(a[0]-x), float32(a[1]-y))
	pen.ClosePath()
}
