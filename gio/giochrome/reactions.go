//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"
	"image/color"

	"github.com/0magnet/gio/font"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/gio/widget"
	"github.com/0magnet/gio/widget/material"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// The page's reaction strip (pkg/attractor reactions_js.go), just above the panel's
// top left corner, or beside the ▤ button while the panel is hidden.

var (
	colorStripBack   = color.NRGBA{R: 0x12, G: 0x1b, B: 0x24, A: 0xd8}
	colorStripBorder = color.NRGBA{R: 0x2a, G: 0x3a, B: 0x4a, A: 0xff}
	colorStripButton = color.NRGBA{R: 0x1c, G: 0x2a, B: 0x36, A: 0xff}
	colorStripNote   = color.NRGBA{R: 0x0a, G: 0x10, B: 0x16, A: 0xff}
	colorStripInk    = color.NRGBA{R: 0xcc, G: 0xdd, B: 0xee, A: 0xff}
	colorStripHint   = color.NRGBA{R: 0x75, G: 0x7f, B: 0x8a, A: 0xff}
	colorStripFlash  = color.NRGBA{R: 0x33, G: 0x55, B: 0x88, A: 0xff}
)

const stripNoteWidth = unit.Dp(130)

// reactionStrip is the strip's buttons and its note.
type reactionStrip struct {
	shown   bool
	buttons [len(racklink.ReactionButtons)]widget.Clickable
	note    widget.Editor
}

// ReactionsShow is rackcanvas.ReactionStrip's.
func (c *Chrome) ReactionsShow(on bool) {
	c.later(func(layout.Context) {
		c.strip.shown = on
		c.strip.note.SingleLine, c.strip.note.Submit = true, true
		c.strip.note.MaxLen = racklink.ReactionNoteMax
	})
}

// reactionSend tells the rack of a press of kind, with the note, and empties the field.
func (c *Chrome) reactionSend(kind string) {
	c.send(rackcanvas.ChromeEvent{Reaction: &rackcanvas.ReactionPress{Kind: kind, Note: c.strip.note.Text()}})
	c.strip.note.SetText("")
}

// stripLayout draws the strip and takes its presses.
func (c *Chrome) stripLayout(gtx layout.Context) {
	s := &c.strip
	if !s.shown {
		return
	}
	for i := range s.buttons {
		for s.buttons[i].Clicked(gtx) {
			c.reactionSend(racklink.ReactionButtons[i].Kind)
			c.keysBack = true
		}
	}
	for {
		ev, ok := s.note.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			c.reactionSend(racklink.ReactionNote)
			c.keysBack = true
		}
	}
	sgtx := gtx
	sgtx.Constraints.Min = image.Point{}
	m := op.Record(gtx.Ops)
	d := layout.UniformInset(3).Layout(sgtx, c.stripRow)
	row := m.Stop()
	defer op.Offset(c.stripPlace(gtx, d.Size)).Push(gtx.Ops).Pop()
	r := image.Rectangle{Max: d.Size}
	paint.FillShape(gtx.Ops, colorStripBorder, clip.UniformRRect(r, gtx.Dp(5)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, colorStripBack, clip.UniformRRect(r.Inset(1), gtx.Dp(4)).Op(gtx.Ops))
	row.Add(gtx.Ops)
}

// stripPlace is the top left of a strip of size.
func (c *Chrome) stripPlace(gtx layout.Context, size image.Point) image.Point {
	if c.panel != nil && !c.panel.Hidden {
		if at := pxRect(c.inFrame(c.panel.Frame()), c.scale); at.Min.Y > gtx.Dp(30) {
			return image.Pt(at.Min.X+gtx.Dp(16), at.Min.Y-size.Y-gtx.Dp(2))
		}
	}
	return image.Pt(gtx.Dp(6+35+6), gtx.Constraints.Max.Y-gtx.Dp(6)-size.Y)
}

// stripRow is the buttons, then the note's field.
func (c *Chrome) stripRow(gtx layout.Context) layout.Dimensions {
	th := c.desk.Theme
	cells := make([]layout.FlexChild, 0, len(c.strip.buttons)+1)
	for i := range c.strip.buttons {
		cells = append(cells, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return c.strip.buttons[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					back := colorStripButton
					if c.strip.buttons[i].Pressed() {
						back = colorStripFlash
					}
					return stripBox(gtx, back, func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, 12, racklink.ReactionButtons[i].Label)
						lbl.Color, lbl.Font, lbl.MaxLines = colorStripInk, font.Font{Typeface: faceB612}, 1
						return lbl.Layout(gtx)
					})
				})
			})
		}))
	}
	cells = append(cells, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return stripBox(gtx, colorStripNote, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(stripNoteWidth)
			gtx.Constraints.Max.X = gtx.Constraints.Min.X
			ed := material.Editor(th, &c.strip.note, "note")
			ed.Color, ed.HintColor, ed.SelectionColor = colorStripInk, colorStripHint, colorEqSelected
			ed.TextSize, ed.Font = 12, font.Font{Typeface: faceB612}
			return ed.Layout(gtx)
		})
	}))
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, cells...)
}

// stripBox draws w in a bordered box on back.
func stripBox(gtx layout.Context, back color.NRGBA, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	d := layout.Inset{Top: 2, Bottom: 2, Left: 6, Right: 6}.Layout(gtx, w)
	face := m.Stop()
	r := image.Rectangle{Max: d.Size}
	paint.FillShape(gtx.Ops, colorStripBorder, clip.UniformRRect(r, gtx.Dp(3)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, back, clip.UniformRRect(r.Inset(1), gtx.Dp(2)).Op(gtx.Ops))
	face.Add(gtx.Ops)
	return d
}
