//go:build gio

// Package giopanel is an experimental preview of chaosrack's panel drawn
// natively with Gio (the 0magnet/gio fork progterm uses), not in a page.
//
// The atlas and the layout come from chaosrack's pkg/panelatlas, which the
// pure-Go chaosrack x11 preview draws from too. This package only puts the
// sprites on the GPU: each one is cut out of the atlas by a whole-pixel
// rectangle clip, because Gio stencils every path and frees a texture the
// frame it goes unused.
package giopanel

import (
	"image"

	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

// Panel draws a panelatlas.Panel with Gio.
type Panel struct {
	panel   *panelatlas.Panel
	atlas   *panelatlas.Atlas
	image   paint.ImageOp
	sprites []panelatlas.Sprite
}

// PanelNew is a Gio panel of p.
func PanelNew(p *panelatlas.Panel) *Panel { return &Panel{panel: p} }

// Draw draws the panel as it is at seconds, fitted into size pixels.
func (p *Panel) Draw(ops *op.Ops, size image.Point, seconds float64) {
	var a *panelatlas.Atlas
	p.sprites, a = p.panel.Layout(p.sprites[:0], size, seconds)
	if a != p.atlas {
		p.atlas, p.image = a, paint.NewImageOp(a.Image)
	}
	paint.ColorOp{Color: panelatlas.ColorBackground}.Add(ops)
	paint.PaintOp{}.Add(ops)
	for _, s := range p.sprites {
		cl := clip.Rect(s.Bounds()).Push(ops)
		shift := op.Offset(s.At.Sub(s.Source.Min)).Push(ops)
		p.image.Add(ops)
		paint.PaintOp{}.Add(ops)
		shift.Pop()
		cl.Pop()
	}
}
