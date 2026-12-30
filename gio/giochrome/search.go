//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"
	"image/color"
	"strings"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/font"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/gio/widget"
	"github.com/0magnet/gio/widget/material"
	winboxgio "github.com/0magnet/winbox-go/gio"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// The page's search for the panel's controls (pkg/attractor panelsearch.js): the
// magnifying glass left of DOCK opens a field over the bar, with a list by it, and
// the Info window has a field over the whole manual.

// The colors of panel.css .cr-find.
var (
	colorFindField   = color.NRGBA{R: 0x07, G: 0x14, B: 0x27, A: 0xff}
	colorFindFocus   = color.NRGBA{R: 0xff, G: 0xb4, B: 0x00, A: 0xff}
	colorFindInk     = color.NRGBA{R: 0xe8, G: 0xf1, B: 0xfa, A: 0xff}
	colorFindHint    = color.NRGBA{R: 0x7f, G: 0x93, B: 0xa8, A: 0xff}
	colorFindList    = color.NRGBA{R: 0x0d, G: 0x13, B: 0x19, A: 0xff}
	colorFindBorder  = color.NRGBA{R: 0x35, G: 0x50, B: 0x6b, A: 0xff}
	colorFindChosen  = color.NRGBA{R: 0x1c, G: 0x3b, B: 0x5e, A: 0xff}
	colorFindLabel   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	colorFindModule  = color.NRGBA{R: 0x8f, G: 0xa3, B: 0xb6, A: 0xff}
	colorFindText    = color.NRGBA{R: 0xa3, G: 0xb0, B: 0xbc, A: 0xff}
	colorFindMessage = color.NRGBA{R: 0xff, G: 0xcf, B: 0x66, A: 0xff}
)

const (
	findMost     = 8  // rows of the bar's list
	findInfoMost = 60 // rows of the Info window's
)

// finder is a field, what it found, and what there is to say of it.
type finder struct {
	edit  widget.Editor
	rows  []panelsearch.Entry
	press []widget.Clickable
	list  widget.List
	at    int // the row Enter picks
	say   string
}

// panelSearch is the field in the panel's bar, the Info window's, and what they
// look through.
type panelSearch struct {
	index *panelsearch.Index // the panel's controls and the models
	all   *panelsearch.Index // and the rest of the manual
	bar   finder
	info  finder
	open  bool
	fresh bool // just opened: the field takes the keys at the next frame
	// glass is where the button was drawn, in the tab's pixels; empty when it was not.
	glass     image.Rectangle
	was       event.Tag // what had the keys
	elsewhere int       // the tag of a press beside the field
	over      int       // of one on the field or its list
}

// searchButton is the magnifying glass for the panel's bar.
func (c *Chrome) searchButton() winboxgio.HeaderButton {
	return winboxgio.HeaderButton{
		OnPress: c.searchToggle,
		Lit:     func() bool { return c.search.open },
		Draw: func(gtx layout.Context, at image.Rectangle) {
			// Down to its bar the panel has the ▤ button over this place.
			if c.panel != nil && c.panel.Min {
				return
			}
			c.search.glass = at.Add(pxRect(c.frame, c.scale).Min)
			glassDraw(gtx, at)
		},
	}
}

// glassDraw draws a magnifying glass in the middle of at.
func glassDraw(gtx layout.Context, at image.Rectangle) {
	side := float32(min(at.Dx(), at.Dy())) * 0.62
	o := f32.Pt(float32(at.Min.X+at.Max.X)/2-side/2, float32(at.Min.Y+at.Max.Y)/2-side/2)
	unitPt := func(x, y float32) f32.Point { return o.Add(f32.Pt(x*side, y*side)) }
	ring := image.Rectangle{Min: unitPt(0.06, 0.06).Round(), Max: unitPt(0.7, 0.7).Round()}
	white, wide := color.NRGBA{R: 255, G: 255, B: 255, A: 255}, max(1.4, side*0.14)
	paint.FillShape(gtx.Ops, white, clip.Stroke{Path: clip.Ellipse(ring).Path(gtx.Ops), Width: wide}.Op())
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(unitPt(0.62, 0.62))
	p.LineTo(unitPt(0.97, 0.97))
	paint.FillShape(gtx.Ops, white, clip.Stroke{Path: p.End(), Width: wide * 1.2}.Op())
}

// searchToggle opens the field, or closes it. Called with mu held, as every
// button of the bar is.
func (c *Chrome) searchToggle() {
	s := &c.search
	if s.open {
		c.searchClose()
		return
	}
	if c.panel != nil && c.panel.Min {
		return
	}
	s.open, s.fresh = true, true
	s.bar.clear()
	c.send(rackcanvas.ChromeEvent{SearchRead: true})
}

// searchClose takes the field away and gives the keys back.
func (c *Chrome) searchClose() {
	c.search.open = false
	c.search.bar.clear()
	c.keysBack = true
}

func (f *finder) clear() {
	f.edit.SetText("")
	f.edit.SingleLine, f.edit.Submit = true, true
	f.rows, f.say, f.at = nil, "", 0
}

// SearchTake is rackcanvas.SearchField's.
func (c *Chrome) SearchTake(entries []panelsearch.Entry) {
	all := panelsearch.IndexNew(entries)
	index := all.Before(panelsearch.Passage)
	c.later(func(layout.Context) {
		s := &c.search
		s.all, s.index = all, index
		s.bar.find(s.index, findMost)
		s.info.find(s.all, findInfoMost)
	})
}

// find fills f's rows with what of index has the words typed in it.
func (f *finder) find(index *panelsearch.Index, most int) {
	f.rows, f.say, f.at = nil, "", 0
	f.list.Axis = layout.Vertical
	f.list.Position = layout.Position{}
	words := f.edit.Text()
	if index == nil || strings.TrimSpace(words) == "" {
		return
	}
	f.rowsSet(index.Find(words, most))
	if len(f.rows) == 0 {
		f.say = "nothing has these words"
	}
}

func (f *finder) rowsSet(rows []panelsearch.Entry) {
	f.rows, f.at = rows, 0
	if len(f.press) < len(rows) {
		f.press = make([]widget.Clickable, len(rows))
	}
}

// choose makes row i the one Enter picks, and brings it into the list's view.
func (f *finder) choose(i int) {
	f.at = max(0, min(i, len(f.rows)-1))
	if p := f.list.Position; f.at < p.First || p.Count > 0 && f.at >= p.First+p.Count-1 {
		f.list.ScrollTo(max(0, f.at-max(0, p.Count-2)))
	}
}

// pick goes to f's row i, or says what stands in the way. It reports whether it went.
func (c *Chrome) pick(f *finder, i int) bool {
	if i < 0 || i >= len(f.rows) {
		return false
	}
	e := f.rows[i]
	switch {
	case e.Kind == panelsearch.Model:
	case e.Owner != "":
		f.rowsSet([]panelsearch.Entry{attractor.PanelSearchOwner(e)})
		f.say = attractor.PanelSearchOwnerSays(e)
		return false
	case e.Address == "":
		f.say = attractor.PanelSearchAwaySays(e)
		return false
	default:
		c.panelBring()
	}
	c.send(rackcanvas.ChromeEvent{SearchPicked: &e})
	return true
}

// panelBring shows the panel where it is hidden, down to its bar or behind the model.
func (c *Chrome) panelBring() {
	p := c.panel
	if p == nil {
		return
	}
	c.raised = c.raised || p.Hidden || c.frontShown()
	p.Hidden = false
	if p.Min {
		p.Restore()
	}
}

// searchKeys takes the bar's field's keys and presses. It goes before the windows,
// which take Escape.
func (c *Chrome) searchKeys(gtx layout.Context) {
	s := &c.search
	if !s.open {
		return
	}
	f := &s.bar
	for {
		ev, ok := gtx.Event(
			key.Filter{Focus: &f.edit, Name: key.NameEscape},
			key.Filter{Focus: &f.edit, Name: key.NameUpArrow},
			key.Filter{Focus: &f.edit, Name: key.NameDownArrow})
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		switch e.Name {
		case key.NameEscape:
			c.searchClose()
			return
		case key.NameUpArrow:
			f.choose(f.at - 1)
		case key.NameDownArrow:
			f.choose(f.at + 1)
		default:
		}
	}
	if picked := c.finderUpdate(gtx, f, s.index, findMost); picked {
		c.searchClose()
	}
}

// finderUpdate takes f's typing, Enter and the presses of its rows, and reports
// whether one was gone to.
func (c *Chrome) finderUpdate(gtx layout.Context, f *finder, index *panelsearch.Index, most int) bool {
	for {
		ev, ok := f.edit.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.ChangeEvent:
			if index == nil {
				c.send(rackcanvas.ChromeEvent{SearchRead: true})
			}
			f.find(index, most)
		case widget.SubmitEvent:
			if c.pick(f, f.at) {
				return true
			}
		}
	}
	for i := range f.rows {
		if f.press[i].Clicked(gtx) {
			if c.pick(f, i) {
				return true
			}
			gtx.Execute(key.FocusCmd{Tag: &f.edit})
			break
		}
	}
	return false
}

// searchLayout draws the bar's field, left of the glass, and its list on the side
// of it with more room.
func (c *Chrome) searchLayout(gtx layout.Context) {
	s := &c.search
	if !s.open {
		return
	}
	if s.glass.Empty() || c.panel == nil || c.panel.Hidden {
		c.searchClose()
		return
	}
	size := gtx.Constraints.Max
	bar := pxRect(c.inFrame(c.panel.Frame()), c.scale)
	wide := min(gtx.Dp(320), s.glass.Min.X-max(0, bar.Min.X)-gtx.Dp(6))
	x := s.glass.Min.X - wide - gtx.Dp(3)
	// A bar with no room left of the glass has the field beside it.
	beside := wide < gtx.Dp(120)
	if beside {
		wide = min(gtx.Dp(320), size.X-gtx.Dp(8))
		x = max(gtx.Dp(4), min(bar.Min.X, size.X-wide-gtx.Dp(4)))
	}
	fgtx := gtx
	fgtx.Constraints = layout.Constraints{Min: image.Pt(wide, 0), Max: image.Pt(wide, size.Y)}
	m := op.Record(gtx.Ops)
	d := c.findField(fgtx, &s.bar, "find a control")
	drawn := m.Stop()
	y := max(0, (s.glass.Min.Y+s.glass.Max.Y-d.Size.Y)/2)
	if beside {
		if y = s.glass.Min.Y - d.Size.Y - gtx.Dp(3); y < 0 {
			y = s.glass.Max.Y + gtx.Dp(3)
		}
	}
	field := image.Rectangle{Max: d.Size}.Add(image.Pt(x, y))

	// A press beside an empty field closes it and goes on to what is there.
	whole := clip.Rect{Max: size}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.elsewhere)
	pass.Pop()
	whole.Pop()
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.elsewhere, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && !e.Position.Round().In(s.glass) && strings.TrimSpace(s.bar.edit.Text()) == "" {
			c.searchClose()
			return
		}
	}
	c.searchBlock(gtx, field)
	at := op.Offset(field.Min).Push(gtx.Ops)
	drawn.Add(gtx.Ops)
	at.Pop()
	if s.fresh {
		s.fresh = false
		s.was = c.keysHolder(gtx)
		gtx.Execute(key.FocusCmd{Tag: &s.bar.edit})
	}
	c.searchList(gtx, field)
}

// searchBlock keeps the pointer over r from what is under it.
func (c *Chrome) searchBlock(gtx layout.Context, r image.Rectangle) {
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &c.search.over)
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &c.search.over, Kinds: pointer.Press | pointer.Release | pointer.Drag}); !ok {
			return
		}
	}
}

// searchList draws what the bar's field found, by field.
func (c *Chrome) searchList(gtx layout.Context, field image.Rectangle) {
	f := &c.search.bar
	if len(f.rows) == 0 && f.say == "" {
		return
	}
	size, gap := gtx.Constraints.Max, gtx.Dp(2)
	under, over := size.Y-field.Max.Y-2*gap, field.Min.Y-2*gap
	down := under >= gtx.Dp(220) || under >= over
	wide := min(gtx.Dp(460), size.X-gtx.Dp(8))
	lgtx := gtx
	lgtx.Constraints = layout.Constraints{Min: image.Pt(wide, 0), Max: image.Pt(wide, max(gtx.Dp(60), over))}
	if down {
		lgtx.Constraints.Max.Y = max(gtx.Dp(60), under)
	}
	m := op.Record(gtx.Ops)
	d := layout.UniformInset(1).Layout(lgtx, func(gtx layout.Context) layout.Dimensions { return c.findRows(gtx, f, false) })
	rows := m.Stop()
	r := image.Rectangle{Max: d.Size}.Add(image.Pt(max(gtx.Dp(4), min(field.Min.X, size.X-wide-gtx.Dp(4))), field.Max.Y+gap))
	if !down {
		r = r.Add(image.Pt(0, field.Min.Y-gap-d.Size.Y-r.Min.Y))
	}
	paint.FillShape(gtx.Ops, colorFindBorder, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, colorFindList, clip.Rect(r.Inset(1)).Op())
	c.searchBlock(gtx, r)
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	rows.Add(gtx.Ops)
}

// findField is f's field.
func (c *Chrome) findField(gtx layout.Context, f *finder, hint string) layout.Dimensions {
	wide := gtx.Constraints.Max.X
	m := op.Record(gtx.Ops)
	d := layout.Inset{Top: 2, Bottom: 2, Left: 7, Right: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		ed := material.Editor(c.desk.Theme, &f.edit, hint)
		ed.Color, ed.HintColor, ed.SelectionColor = colorFindInk, colorFindHint, colorEqSelected
		ed.TextSize, ed.Font = 13, font.Font{Typeface: faceB612}
		return ed.Layout(gtx)
	})
	text := m.Stop()
	r := image.Rectangle{Max: image.Pt(wide, d.Size.Y)}
	edge := colorPanelBar
	if gtx.Focused(&f.edit) {
		edge = colorFindFocus
	}
	paint.FillShape(gtx.Ops, edge, clip.UniformRRect(r, gtx.Dp(3)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, colorFindField, clip.UniformRRect(r.Inset(1), gtx.Dp(2)).Op(gtx.Ops))
	text.Add(gtx.Ops)
	return layout.Dimensions{Size: r.Max}
}

// findRows lists what f found under what there is to say, each with all the manual
// says of it with whole.
func (c *Chrome) findRows(gtx layout.Context, f *finder, whole bool) layout.Dimensions {
	first := 0
	if f.say != "" {
		first = 1
	}
	f.list.Axis = layout.Vertical
	return f.list.Layout(gtx, first+len(f.rows), func(gtx layout.Context, i int) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		if i < first {
			return layout.Inset{Top: 5, Bottom: 5, Left: 8, Right: 8}.Layout(gtx, c.findLabel(f.say, 12, colorFindMessage, 0))
		}
		i -= first
		return f.press[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			m := op.Record(gtx.Ops)
			d := layout.Inset{Top: 4, Bottom: 4, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return c.findRow(gtx, f.rows[i], whole)
			})
			row := m.Stop()
			d.Size.X = gtx.Constraints.Max.X
			if !whole && i == f.at || f.press[i].Hovered() {
				paint.FillShape(gtx.Ops, colorFindChosen, clip.Rect{Max: d.Size}.Op())
			}
			row.Add(gtx.Ops)
			return d
		})
	})
}

// findRow is one entry: its address, label and module, and under them the manual.
func (c *Chrome) findRow(gtx layout.Context, e panelsearch.Entry, whole bool) layout.Dimensions {
	address, label, module, text, lines := e.Address, e.Label, e.Module, attractor.PanelSearchHint(e), 1
	if address == "" {
		address = "–"
	}
	if e.Kind == panelsearch.Model {
		address = "MODEL"
	}
	if label == "" {
		label = e.ID
	}
	if e.OwnerLabel != "" {
		module = "on " + e.OwnerLabel
	}
	if whole && e.Kind != panelsearch.Model { // a model has pages of it
		text, lines = e.Text, 0
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(66)
					return c.findLabel(address, 12, colorFindFocus, 1)(gtx)
				}),
				layout.Flexed(1, c.findLabel(label, 12, colorFindLabel, 1)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = 0
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(170))
					return layout.Inset{Left: 8}.Layout(gtx, c.findLabel(module, 12, colorFindModule, 1))
				}))
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if text == "" {
				return layout.Dimensions{}
			}
			return c.findLabel(text, 11, colorFindText, lines)(gtx)
		}))
}

// findLabel is text in the page's face, cut at lines of it, 0 for all.
func (c *Chrome) findLabel(text string, size unit.Sp, ink color.NRGBA, lines int) layout.Widget {
	lbl := material.Label(c.desk.Theme, size, text)
	lbl.Color, lbl.Font, lbl.MaxLines = ink, font.Font{Typeface: faceB612}, lines
	return lbl.Layout
}

// infoSearchLayout is the Info window's body: a field over the whole manual, and
// under it rest, or what was found while words are in the field.
func (c *Chrome) infoSearchLayout(gtx layout.Context, rest layout.Widget) layout.Dimensions {
	f := &c.search.info
	f.edit.SingleLine, f.edit.Submit = true, true
	if c.finderUpdate(gtx, f, c.search.all, findInfoMost) {
		c.keysBack = true
		if c.infoCovering() {
			c.info.Close(false)
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Bottom: 2, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return c.findField(gtx, f, "find in the manual")
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if len(f.rows) == 0 && f.say == "" {
				return rest(gtx)
			}
			return layout.Inset{Top: 4, Left: 6, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return c.findRows(gtx, f, true)
			})
		}))
}

// infoCovering reports whether the Info window lies over most of the panel's width,
// as on a phone, so that what it went to could not be seen.
func (c *Chrome) infoCovering() bool {
	if c.info == nil || c.panel == nil {
		return false
	}
	i, p := c.info.Frame(), c.panel.Frame()
	wide := min(i.X+i.W, p.X+p.W) - max(i.X, p.X)
	return i.Y+i.H > p.Y+c.panel.Header && wide > p.W/2
}

// keysHolder is the field of these windows that has the keys, or nil.
func (c *Chrome) keysHolder(gtx layout.Context) event.Tag {
	fields := []*widget.Editor{&c.strip.note, &c.search.info.edit}
	for _, e := range append(fields, c.eqEdits...) {
		if gtx.Focused(e) {
			return e
		}
	}
	return nil
}
