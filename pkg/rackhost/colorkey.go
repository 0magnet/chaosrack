package rackhost

import (
	"image"
	"image/color"
	"image/draw"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// MAP's K, the color key (attractor's colorkey.go): what the trace's colors
// mean, at the top left of the scene. It is for the viewer and in no take.

// The key's bar: where it starts, how long and how high it is, and the frame
// width below which the key shrinks with the frame.
const (
	colorKeyPad     = 8
	colorKeyBarY    = 18
	colorKeyBarHigh = 8
	colorKeyBarWide = attractor.ColorKeyWide - 2*colorKeyPad
	colorKeyFull    = 2 * attractor.ColorKeyWide
)

// colorKeyShown is what a key's picture shows.
type colorKeyShown struct {
	key   attractor.ColorKey
	bar   [colorKeyBarWide][3]uint8
	width int
}

// colorKeyDrawn is the last key drawn, so an unchanged one is not drawn again.
type colorKeyDrawn struct {
	shown colorKeyShown
	pic   *image.RGBA
}

// colorKeyShare is the key's size on a frame w wide, 1 being the page's.
func colorKeyShare(w int) float64 { return min(float64(w)/colorKeyFull, 1) }

// colorKeyAt is where the key is on a frame w wide.
func colorKeyAt(w int) image.Rectangle {
	k := colorKeyShare(w)
	at := int(attractor.ColorKeyMargin * k)
	return image.Rect(0, 0, int(attractor.ColorKeyWide*k), int(attractor.ColorKeyHigh*k)).Add(image.Pt(at, at))
}

// colorKeyPicture is the key for a w by h frame, on a see-through ground, or
// nil with none to show.
func (r *Rack) colorKeyPicture(w, h int) *image.RGBA {
	size := colorKeyAt(w)
	if size.Dy() < 4 || size.Max.Y > h {
		return nil
	}
	r.scene.mu.Lock()
	g := r.scene.gradient
	r.scene.mu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	model, src := r.model(), int(r.number("gradient-source"))
	knob, table := r.number, &r.color.tables[0]
	if r.insideColored() && attractor.InsideSourced(src, r.videoChannelColors() != nil) {
		n := &r.videoIn.inside
		model, knob, table = n.model, n.knob(r), &r.color.tables[n.colorStage()]
		g.Phase = n.rainbow.turn(0, r.sound.now())
	}
	_, tube := r.tubePhosphor()
	if r.value("color-key-sw") != "1" || tube || g.Colors <= 1 || !attractor.ColorKeyed(model) {
		return nil
	}
	key, ok := attractor.ColorKeyFor(src, model, attractor.ColorKeyAxes(model, knob), table)
	if !ok {
		return nil
	}
	shown := colorKeyShown{key: key, width: size.Dx()}
	g.Source = rasterview.SourceTrail // colored by the place along the bar
	for x := range shown.bar {
		c := g.ColorAt(0, 0, 0, [3]float32{}, [3]float32{}, float32(x)/(colorKeyBarWide-1))
		for i, v := range c {
			shown.bar[x][i] = uint8(min(max(v, 0), 1)*255 + 0.5)
		}
	}
	if r.colorKey.pic == nil || r.colorKey.shown != shown {
		r.colorKey = colorKeyDrawn{shown: shown, pic: shown.draw(size.Size(), colorKeyShare(w))}
	}
	return r.colorKey.pic
}

// draw is the key as a picture size large, share of its full size.
func (s *colorKeyShown) draw(size image.Point, share float64) *image.RGBA {
	m := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(m, m.Rect, image.NewUniform(color.RGBA{A: 140}), image.Point{}, draw.Src)
	left, long := int(colorKeyPad*share), int(colorKeyBarWide*share)
	top := int(colorKeyBarY * share)
	for x := range long {
		c := s.bar[x*colorKeyBarWide/long]
		for y := top; y < top+max(int(colorKeyBarHigh*share), 1); y++ {
			m.SetRGBA(left+x, y, color.RGBA{c[0], c[1], c[2], 255})
		}
	}
	if share < 0.8 {
		return m // too small to read
	}
	colorKeyMu.Lock()
	defer colorKeyMu.Unlock()
	faces := colorKeyFaces()
	if faces[0] == nil || faces[1] == nil {
		return m
	}
	title, small := color.RGBA{0xcf, 0xd8, 0xe3, 255}, color.RGBA{0x9f, 0xb3, 0xc8, 255}
	colorKeyWrite(m, faces[0], title, s.key.Title, left, int(4*share), 0)
	under := int(30 * share)
	colorKeyWrite(m, faces[1], small, s.key.Lo, left, under, 0)
	colorKeyWrite(m, faces[1], small, s.key.Mid, size.X/2, under, 0.5)
	colorKeyWrite(m, faces[1], small, s.key.Hi, size.X-left, under, 1)
	return m
}

// colorKeyWrite writes text with its top at y and the given share of its
// width left of x.
func colorKeyWrite(m *image.RGBA, face font.Face, ink color.RGBA, text string, x, y int, left float64) {
	d := font.Drawer{Dst: m, Src: image.NewUniform(ink), Face: face}
	x -= int(float64(d.MeasureString(text).Ceil()) * left)
	d.Dot = fixed.P(x, y+face.Metrics().Ascent.Round())
	d.DrawString(text)
}

// colorKeyMu guards the faces, which are not safe to share.
var colorKeyMu sync.Mutex

// colorKeyFaces are the title's face and the labels'.
var colorKeyFaces = sync.OnceValue(func() (faces [2]font.Face) {
	f, err := opentype.Parse(gomono.TTF)
	if err != nil {
		return faces
	}
	for i, px := range []float64{11, 10} {
		if face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: px, DPI: 72, Hinting: font.HintingFull}); err == nil {
			faces[i] = face
		}
	}
	return faces
})

// colorKeyDraw draws the key over m.
func (r *Rack) colorKeyDraw(m *rackpic.Image) {
	pic := r.colorKeyPicture(m.W, m.H)
	if pic == nil {
		return
	}
	notePicture(m, pic, colorKeyAt(m.W).Min)
}

// notePicture lays pic, whose colors its alpha is in already, over m with its corner at at.
func notePicture(m *rackpic.Image, pic *image.RGBA, at image.Point) {
	for y := range pic.Rect.Dy() {
		for x := range pic.Rect.Dx() {
			c := pic.Pix[pic.PixOffset(x, y):]
			o := m.Px[3*((at.Y+y)*m.W+at.X+x):]
			for i := range 3 {
				o[i] = c[i] + uint8(int(o[i])*(255-int(c[3]))/255) //nolint:gosec // 0 to 255
			}
		}
	}
}
