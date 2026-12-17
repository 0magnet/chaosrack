package rackhost

import (
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// Narration an agent shows over the scene (pkg/rackmcp's caption_set), as
// the page draws it: plain letters on a soft dark band, faded out over
// captionFade once its time is up.

const (
	captionFade      = time.Second
	captionBandAlpha = 0.55
	captionHeight    = 0.055 // of the scene's height, at size 1
)

// captionState is the caption showing, with its own lock so a frame can
// draw it whatever else holds the rack's.
type captionState struct {
	mu    sync.Mutex
	shown racklink.Caption
	at    time.Time
	faces map[int]font.Face
}

// CaptionSet shows c over the scene, or clears the caption for empty text.
func (r *Rack) CaptionSet(c racklink.Caption) error {
	r.caption.mu.Lock()
	r.caption.shown, r.caption.at = c, time.Now()
	r.caption.mu.Unlock()
	return nil
}

// captionDraw paints the caption showing onto m.
func (r *Rack) captionDraw(m *rackpic.Image) {
	cs := &r.caption
	cs.mu.Lock()
	defer cs.mu.Unlock()
	c := cs.shown
	if c.Text == "" || m == nil || m.W < 16 || m.H < 16 {
		return
	}
	alpha := 1.0
	if c.Seconds > 0 {
		past := time.Since(cs.at) - time.Duration(c.Seconds*float64(time.Second))
		if past >= captionFade {
			return
		}
		if past > 0 {
			alpha = 1 - float64(past)/float64(captionFade)
		}
	}
	size := c.Size
	if size <= 0 {
		size = 1
	}
	face := cs.face(max(8, int(math.Round(float64(m.H)*captionHeight*size))))
	if face == nil {
		return
	}
	met := face.Metrics()
	lh := (met.Height * 5 / 4).Ceil()
	pad := lh * 2 / 5
	lines := captionLines(face, c.Text, m.W*9/10-2*pad)
	bw := 0
	for _, l := range lines {
		bw = max(bw, font.MeasureString(face, l).Ceil())
	}
	bw = min(bw+2*pad, m.W)
	bh := min(len(lines)*lh+pad, m.H)
	x0 := (m.W - bw) / 2
	var y0 int
	switch c.Position {
	case "top":
		y0 = m.H * 6 / 100
	case "middle":
		y0 = (m.H - bh) / 2
	default:
		y0 = m.H*94/100 - bh
	}
	y0 = max(0, y0)
	ink := image.NewAlpha(image.Rect(0, 0, bw, bh))
	d := font.Drawer{Dst: ink, Src: image.NewUniform(color.Alpha{255}), Face: face}
	for i, l := range lines {
		d.Dot = fixed.P((bw-font.MeasureString(face, l).Ceil())/2, pad/2+i*lh+met.Ascent.Ceil()+(lh-met.Height.Ceil())/2)
		d.DrawString(l)
	}
	dark := 1 - captionBandAlpha*alpha
	for y := range bh {
		if y0+y >= m.H {
			break
		}
		for x := range bw {
			t := float64(ink.Pix[y*ink.Stride+x]) / 255 * alpha
			o := 3 * ((y0+y)*m.W + x0 + x)
			for k := range 3 {
				v := float64(m.Px[o+k])*dark*(1-t) + 255*t
				m.Px[o+k] = uint8(min(255, v))
			}
		}
	}
}

// face is the caption's face at px pixels high, made once per size.
func (cs *captionState) face(px int) font.Face {
	if f, ok := cs.faces[px]; ok {
		return f
	}
	f, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(px), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	if cs.faces == nil {
		cs.faces = map[int]font.Face{}
	}
	cs.faces[px] = face
	return face
}

// captionLines wraps text at most pixels wide, keeping its own line breaks.
func captionLines(face font.Face, text string, most int) []string {
	var lines []string
	for para := range strings.SplitSeq(text, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			next := word
			if line != "" {
				next = line + " " + word
			}
			if line != "" && font.MeasureString(face, next).Ceil() > most {
				lines = append(lines, line)
				line = word
				continue
			}
			line = next
		}
		lines = append(lines, line)
	}
	return lines
}
