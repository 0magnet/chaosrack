//go:build !js

package scene

import (
	"fmt"
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// PanelPaint draws a rack's panel, w by h pixels, as it stands now.
type PanelPaint func(w, h int) (*image.RGBA, error)

// PanelPaintNew makes the painter of r's panel, with module at its top.
type PanelPaintNew func(r *rackhost.Rack, module string) (PanelPaint, error)

// panelRise is the panel coming up under a scene in a render.
type panelRise struct {
	paintNew PanelPaintNew
	paint    PanelPaint
	padded   []byte
}

// PanelPaintSet has the player draw the panel of the bottom layer's rack where
// the scene brings it up (scenekit.RackRise). Without it the scene is drawn
// alone.
func (p *Player) PanelPaintSet(paintNew PanelPaintNew) { p.panel.paintNew = paintNew }

// panelCovers is how many rows of the frame the panel covers at RackUp up.
func (p *Player) panelCovers(up float64) int {
	if p.plan.Rack == nil || p.panel.paintNew == nil || up <= 0 {
		return 0
	}
	return int(math.Round(min(up, 1) * float64(RackPanelDepth(p.opt.Width, p.opt.Height))))
}

// above is img, drawn in the room over the panel, as a whole frame, black where
// the panel is.
func (v *panelRise) above(img *rackpic.Image, size int) []byte {
	if len(img.Px) == size {
		return img.Px
	}
	if len(v.padded) != size {
		v.padded = make([]byte, size)
	}
	clear(v.padded[copy(v.padded, img.Px):])
	return v.padded
}

// panelDraw lays the panel over the lowest covers rows of px.
func (p *Player) panelDraw(px []byte, covers int, up float64) error {
	if covers <= 0 {
		return nil
	}
	if p.panel.paint == nil {
		paint, err := p.panel.paintNew(p.layers[0].o.Rack(), p.plan.Rack.Module)
		if err != nil {
			return fmt.Errorf("the panel: %w", err)
		}
		p.panel.paint = paint
	}
	w, h := p.opt.Width, p.opt.Height
	depth := RackPanelDepth(w, h)
	img, err := p.panel.paint(w, depth)
	if err != nil {
		return fmt.Errorf("the panel: %w", err)
	}
	shade := RackShade(up) * float64(depth)
	for y := range covers {
		lit := 1.0
		if below := float64(covers-y) - 0.5; below < shade {
			lit = below / shade
		}
		row, src := px[(h-covers+y)*w*3:], img.Pix[y*img.Stride:]
		for x := range w {
			for c := range 3 {
				row[x*3+c] = byte(lit * float64(src[x*4+c]))
			}
		}
	}
	return nil
}
