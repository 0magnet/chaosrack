package rackcanvas

import (
	"image"
	"strings"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// PanelPicture is a rack's panel drawn a frame at a time with no window, as
// the page docks it: for a video of it (chaosrack render).
type PanelPicture struct {
	surf   *controlsurface.Surface
	canvas *Canvas
	module string
}

// PanelPictureNew is the panel of rack with the module titled module at its
// top, or the panel's first with none.
func PanelPictureNew(rack controlsurface.Rack, module string) (*PanelPicture, error) {
	surf, err := controlsurface.New(rack)
	if err != nil {
		return nil, err
	}
	c := New(surf, false)
	c.chrome = panelAlone{}
	c.scrollbarOff = true
	return &PanelPicture{surf: surf, canvas: c, module: module}, nil
}

// Draw is the panel as the rack stands now, w by h pixels. The picture is the
// panel's own until it is drawn again.
func (p *PanelPicture) Draw(w, h int) (*image.RGBA, error) {
	if _, err := p.surf.Refresh(); err != nil {
		return nil, err
	}
	size := image.Pt(w, h)
	p.canvas.Draw(size, 1)
	redraw := false
	if i := p.moduleIndex(); i >= 0 {
		if box, ok := p.surf.Page.ModuleBox(i); ok {
			if y := box[1] * p.canvas.scale; y != p.canvas.offset[1] {
				p.canvas.offset[1], redraw = y, true
			}
		}
	}
	if redraw {
		p.canvas.Draw(size, 1)
	}
	if sc, ok := p.surf.Rack().(Screener); ok {
		if want := p.canvas.ScreenWants(); len(want) > 0 {
			imgs, err := sc.Canvases(p.surf.Picture.Gen, want)
			if err != nil {
				return nil, err
			}
			p.canvas.ScreensTake(imgs)
			p.canvas.Draw(size, 1)
		}
	}
	return p.canvas.Image, nil
}

// moduleIndex is the module asked for among the surface's, or -1.
func (p *PanelPicture) moduleIndex() int {
	for i := range p.surf.Layout.Modules {
		if p.module != "" && strings.EqualFold(p.surf.Layout.Modules[i].Title, p.module) {
			return i
		}
	}
	return -1
}

// panelAlone is the windows of a surface that is all panel.
type panelAlone struct{}

func (panelAlone) Areas(size image.Point) (scene, panel image.Rectangle) {
	return image.Rectangle{}, image.Rectangle{Max: size}
}
func (panelAlone) Events() <-chan ChromeEvent  { return nil }
func (panelAlone) InfoShow(racktui.ManualPage) {}
func (panelAlone) InfoHide()                   {}
func (panelAlone) EquationShow([]EquationLine) {}
func (panelAlone) TipShow(Tip)                 {}
func (panelAlone) EquationHide()               {}
func (panelAlone) PhoneSet(float64)            {}
func (panelAlone) Close()                      {}
