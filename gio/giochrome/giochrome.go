//go:build gio && ((cgo && unix) || js)

// Package giochrome is the rack's windows in the Gio window, drawn with
// winbox-go's Gio renderer over the rack pkg/rackcanvas draws on the CPU:
// the window the panel sits in, titled with the build, docked to the bottom
// as the page opens it, and the Info and equation windows the page opens
// with winbox. The panel's window has a see-through body, so the rack
// drawn under it shows and takes the pointer there.
package giochrome

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0magnet/gio/font"
	"github.com/0magnet/gio/gpu/glimage"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/gio/widget"
	"github.com/0magnet/gio/widget/material"
	"github.com/0magnet/progterm/gioterm"
	"github.com/0magnet/progterm/glterm"
	winboxgio "github.com/0magnet/winbox-go/gio"
	"github.com/0magnet/winbox-go/wm"

	"github.com/0magnet/chaosrack/pkg/buildstamp"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The page's colors for these windows (pkg/attractor rackoverlay_js.go and
// panel.css .info-body, .eqview).
var (
	colorPanelBar   = color.NRGBA{R: 0x00, G: 0x66, B: 0xff, A: 0xff}
	colorInfoBody   = color.NRGBA{R: 0x0d, G: 0x10, B: 0x13, A: 0xff}
	colorInfoText   = color.NRGBA{R: 0xcf, G: 0xd6, B: 0xdd, A: 0xff}
	colorInfoHead   = color.NRGBA{R: 0x9f, G: 0xd0, B: 0xff, A: 0xff}
	colorEqLabel    = color.NRGBA{R: 0x88, G: 0xcc, B: 0xff, A: 0xff}
	colorEqField    = color.NRGBA{R: 0x0a, G: 0x14, B: 0x20, A: 0xff}
	colorEqBorder   = color.NRGBA{R: 0x33, G: 0x44, B: 0x55, A: 0xff}
	colorEqText     = color.NRGBA{R: 0xcc, G: 0xdd, B: 0xee, A: 0xff}
	colorEqSelected = color.NRGBA{R: 0x33, G: 0x55, B: 0x88, A: 0xff}
)

// panelHeader is the panel's bar, as tall as the page's.
const panelHeader = 20.0

// panelHeaderTouch is the panel's bar on a phone: tall enough to tap its
// buttons with a finger.
const panelHeaderTouch = 30.0

// touchFirst reports whether the chrome is on a phone or tablet, where touch
// is the pointer and there is no keyboard until one is asked for.
func touchFirst() bool { return runtime.GOOS == "android" || runtime.GOOS == "ios" }

// panelDockSize is how deep the page docks its panel across the top or
// the bottom of a window h tall: 560 CSS pixels, or 90% of a short window,
// in whole rows of its terminal and one more for the title (pkg/attractor
// layout_js.go dockSizeH, rackoverlay_js.go DockCells).
func panelDockSize(h float64) float64 {
	return (math.Round(min(560, 0.9*h)/pageTermCellH) + 1) * pageTermCellH
}

// Chrome is the windows over one tab's rack.
type Chrome struct {
	ts     tabSurface
	events chan rackcanvas.ChromeEvent

	mu    sync.Mutex
	desk  *winboxgio.Desktop
	panel *winboxgio.Window
	scale float64 // device pixels a Dp, at the last frame
	// What the rack was last told the areas are, in device pixels.
	scene, body image.Rectangle
	// Work from the rack's goroutine for the next frame.
	pending []func(gtx layout.Context)

	info     *winboxgio.Window
	infoPage racktui.ManualPage
	infoList widget.List

	equation *winboxgio.Window
	eqLines  []rackcanvas.EquationLine
	eqEdits  []*widget.Editor
	eqList   widget.List
	keysBack bool // an editor had the keys: give them back to the terminal
	// keyboardWanted is the KBD button pressed: bring up the on-screen
	// keyboard for the terminal at the next frame.
	keyboardWanted bool

	// frame is the part of the tab the page's rack takes (pageFrame), in Dp.
	frame wm.Rect
	// winH is the tab's height in Dp, and dockThick the panel's depth docked
	// as the chrome last set it, which a hand that resized it changed.
	winH, dockThick float64
	// tip is the tooltip the rack asked for, and when.
	tip      rackcanvas.Tip
	tipSince time.Time
	// front is what the Fore knob brings over the panel and where, and raised that
	// the panel is over it all the same (the ▤ button).
	front   glimage.Drawer
	frontAt image.Rectangle
	raised  bool
	// panelToggle is the page's ▤ button, bottom left, which hides and
	// shows the panel (pkg/attractor main.go mountPanelToggle).
	panelToggle widget.Clickable
	// toggleAlpha is the ▤ button's opacity now, and toggleAt the frame
	// that last moved it in a fade, zero when it is not fading.
	toggleAlpha float64
	toggleAt    time.Time
	// strip is the reaction strip (reactions.go).
	strip reactionStrip
	// search is the search for the panel's controls (search.go).
	search panelSearch
	drop   dropTarget
	floats floatPictures
	// phoneDepth is the panel's body depth, in Dp, the phone layout asked
	// for (PhoneSet), 0 when it is not on.
	phoneDepth float64
}

// Open is the chrome for the rack on ts. Give it to rackcanvas.ChromeOpenerSet.
func Open(ts *glterm.TabSurface) rackcanvas.Chrome { return open(ts) }

// tabSurface is what the chrome needs of a glterm.TabSurface.
type tabSurface interface {
	Size() (image.Point, float32)
	LayerSet(layer any)
	Redraw()
	Interrupt()
}

// open is Open on any tab surface.
func open(ts tabSurface) *Chrome {
	size, scale := ts.Size()
	if scale <= 0 {
		scale = 1
	}
	c := &Chrome{ts: ts, events: make(chan rackcanvas.ChromeEvent, 16), scale: float64(scale)}
	c.winH = float64(size.Y) / c.scale
	c.frame = pageFrame(float64(size.X)/c.scale, c.winH)
	c.desk = winboxgio.NewDesktop(c.frame.W, c.frame.H)
	c.desk.Theme.Shaper = shaper()
	c.panelOpen()
	ts.LayerSet(gioterm.SurfaceLayer(c.layout))
	return c
}

// panelOpen opens the controls' window, docked to the bottom, with the
// page's bar: its title, then DOCK and the edges, float, hide and full.
func (c *Chrome) panelOpen() {
	var w *winboxgio.Window
	dockTo := func(e wm.Edge) func() {
		return func() {
			if e == wm.EdgeNone {
				w.Undock()
				return
			}
			w.Dock(e, wm.Unit{})
		}
	}
	lit := func(e wm.Edge) func() bool { return func() bool { return w.Docked() == e && !w.Min } }
	header, buttons := panelHeader, []winboxgio.HeaderButton(nil)
	if touchFirst() {
		// A phone has no keys for Ctrl+C or the shortcuts: the bar brings up
		// the on-screen keyboard and stops the rack, and is tall enough to tap.
		header = panelHeaderTouch
		buttons = []winboxgio.HeaderButton{
			{Label: "KBD", Size: 11, Spacing: 1, OnPress: func() { c.keyboardWanted = true }},
			{Label: "■", Size: 15, OnPress: c.ts.Interrupt},
		}
	}
	w = c.desk.Open(&winboxgio.Options{
		Options: wm.Options{
			Title:     buildstamp.Title(""),
			Header:    header,
			Border:    0,
			Dock:      wm.EdgeBottom,
			DockSize:  wm.Px(panelDockSize(c.winH)),
			X:         wm.Pct(10),
			Y:         wm.Pct(30),
			Width:     wm.Pct(80),
			Height:    wm.Pct(60),
			MinWidth:  wm.Px(240),
			MinHeight: wm.Px(120),
			Class:     []string{"no-min", "no-max", "no-full", "no-close", "no-dock"},
		},
		Background:     colorPanelBar,
		BodySeeThrough: true,
		TitleSize:      13,
		HeaderButtons: append(buttons, []winboxgio.HeaderButton{
			c.searchButton(),
			{Label: "DOCK", Size: 10, Spacing: 1, Faint: true},
			{Label: "↑", OnPress: dockTo(wm.EdgeTop), Lit: lit(wm.EdgeTop)},
			{Label: "↓", OnPress: dockTo(wm.EdgeBottom), Lit: lit(wm.EdgeBottom)},
			{Label: "←", OnPress: dockTo(wm.EdgeLeft), Lit: lit(wm.EdgeLeft)},
			{Label: "→", OnPress: dockTo(wm.EdgeRight), Lit: lit(wm.EdgeRight)},
			{Icon: wm.PartMax, OnPress: dockTo(wm.EdgeNone), Lit: lit(wm.EdgeNone)},
			{Label: "–", Size: 15, OnPress: func() { panelHide(w) }},
			{Label: "□", Size: 15, OnPress: func() { panelFull(w) }},
		}...),
	})
	c.panel = w
	c.dockThick = w.DockThickness()
}

// panelHide minimizes the panel to its bar, or brings it back.
func panelHide(w *winboxgio.Window) {
	if w.Min {
		w.Restore()
		return
	}
	w.Minimize()
}

// panelFull gives the panel the whole tab, or puts it back.
func panelFull(w *winboxgio.Window) {
	if w.Max {
		w.Restore()
		return
	}
	w.Maximize()
}

// Areas is rackcanvas.Chrome's: the model in the room the docked panel
// leaves, the panel in its window's body.
func (c *Chrome) Areas(image.Point) (scene, panel image.Rectangle) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.areasNow()
}

// areasNow are the areas as the windows are now. Called with mu held.
func (c *Chrome) areasNow() (scene, panel image.Rectangle) {
	m := c.desk.Manager
	scene = pxRect(c.inFrame(m.ContentBox()), c.scale)
	if p := c.panel; p != nil && !p.Min && !p.Hidden {
		panel = pxRect(c.inFrame(p.Body()), c.scale)
	}
	return scene, panel
}

// Events is rackcanvas.Chrome's.
func (c *Chrome) Events() <-chan rackcanvas.ChromeEvent { return c.events }

// send gives the rack e, or drops it when the rack is behind; a later frame
// says the same.
func (c *Chrome) send(e rackcanvas.ChromeEvent) {
	select {
	case c.events <- e:
	default:
	}
}

// later queues f for the next frame and asks for one.
func (c *Chrome) later(f func(gtx layout.Context)) {
	c.mu.Lock()
	c.pending = append(c.pending, f)
	c.mu.Unlock()
	c.ts.Redraw()
}

// InfoShow is rackcanvas.Chrome's.
func (c *Chrome) InfoShow(page racktui.ManualPage) {
	c.later(func(gtx layout.Context) {
		c.infoPage = page
		title := infoTitle(page)
		if c.info != nil && !c.info.Closed() {
			c.info.SetTitle(title)
			return
		}
		c.infoList.Axis = layout.Vertical
		c.info = c.desk.Open(&winboxgio.Options{
			Options: wm.Options{
				Title: title, X: wm.Px(20), Y: wm.Px(70), Width: wm.Px(520), Height: wm.Px(460),
				MinWidth: wm.Px(260), MinHeight: wm.Px(140),
				Class: []string{"no-dock"},
				OnClose: func(*wm.Window, bool) bool {
					c.send(rackcanvas.ChromeEvent{ID: "show-info", Value: "0"})
					return false
				},
			},
			BodyColor: colorInfoBody,
			Content:   c.infoLayout,
		})
	})
}

// InfoHide is rackcanvas.Chrome's.
func (c *Chrome) InfoHide() {
	c.later(func(gtx layout.Context) {
		if w := c.info; w != nil {
			c.info = nil
			w.OnClose = nil
			w.Close(true)
		}
	})
}

// infoTitle is the Info window's title as the page's (pkg/attractor
// infowindow_js.go infoTitle): the model on screen, or switched off the
// bay whose manual it shows.
func infoTitle(pg racktui.ManualPage) string {
	switch {
	case pg.Model != "":
		return pg.Model
	case pg.Bay > 0:
		return "Bay " + strconv.Itoa(pg.Bay) + " — manual"
	}
	return "model info"
}

// infoPara is one paragraph of the Info window, and how it is set.
type infoPara struct {
	text                 string
	title, head, address bool
}

// infoParas is what the Info window says: the model's description while
// one is on screen, and switched off the bay's manual, each module by name
// and range, what it is, then each control by address with its tooltip, as
// the page's writeInfo and moduleManualHTML (pkg/attractor infomanual_js.go).
func infoParas(pg racktui.ManualPage) []infoPara {
	var paras []infoPara
	if pg.Model != "" {
		for _, p := range strings.Split(pg.ModelText, "\n") {
			if strings.TrimSpace(p) != "" {
				paras = append(paras, infoPara{text: p})
			}
		}
		return paras
	}
	paras = append(paras, infoPara{text: pg.Title, title: true})
	for _, m := range pg.Mods {
		head := strings.ToUpper(m.Name)
		if m.Range != "" {
			head += "  " + m.Range
		}
		paras = append(paras, infoPara{text: head, head: true})
		if m.About != "" {
			paras = append(paras, infoPara{text: m.About})
		}
		said := map[string]string{}
		for _, cell := range m.Cells {
			tip := cell.Tip
			if at, ok := said[cell.Tip]; ok {
				tip = "As " + at + "."
			} else {
				said[cell.Tip] = cell.Loc
			}
			paras = append(paras, infoPara{text: cell.Loc, address: true}, infoPara{text: tip})
		}
	}
	return paras
}

// infoLayout is the Info window's body, as the page's .info-body sets it.
func (c *Chrome) infoLayout(gtx layout.Context) layout.Dimensions {
	th := c.desk.Theme
	paras := infoParas(c.infoPage)
	inset := layout.Inset{Top: 10, Bottom: 10, Left: 14, Right: 14}
	return c.infoSearchLayout(gtx, func(gtx layout.Context) layout.Dimensions {
		return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return material.List(th, &c.infoList).Layout(gtx, len(paras), func(gtx layout.Context, i int) layout.Dimensions {
				p := paras[i]
				lbl := material.Label(th, unit.Sp(13), p.text)
				lbl.Color = colorInfoText
				lbl.Font = font.Font{Typeface: faceB612}
				lbl.LineHeightScale = 1.6
				top, bottom := unit.Dp(0), unit.Dp(8)
				switch {
				case p.title:
					lbl.TextSize = 15
					lbl.Font.Weight = font.Bold
				case p.head:
					lbl.TextSize = 12
					lbl.Color = colorInfoHead
					top = 14
				case p.address:
					lbl.TextSize = 12
					lbl.Color = colorInfoHead
					bottom = 2
				}
				return layout.Inset{Top: top, Bottom: bottom}.Layout(gtx, lbl.Layout)
			})
		})
	})
}

// EquationShow is rackcanvas.Chrome's.
func (c *Chrome) EquationShow(lines []rackcanvas.EquationLine) {
	c.later(func(gtx layout.Context) {
		c.equationSet(gtx, lines)
		if c.equation != nil && !c.equation.Closed() {
			return
		}
		c.eqList.Axis = layout.Vertical
		c.equation = c.desk.Open(&winboxgio.Options{
			Options: wm.Options{
				Title: "Equation", X: wm.Px(24), Y: wm.Px(24), Width: wm.Px(330), Height: wm.Px(180),
				MinWidth: wm.Px(220), MinHeight: wm.Px(110),
				Class: []string{"no-full", "no-dock"},
			},
			BodyColor: colorInfoBody,
			Content:   c.equationLayout,
		})
	})
}

// EquationHide is rackcanvas.Chrome's.
func (c *Chrome) EquationHide() {
	c.later(func(gtx layout.Context) {
		if w := c.equation; w != nil {
			c.equation = nil
			w.Close(true)
			c.keysBack = true
		}
	})
}

// equationSet takes the lines the rack has now. A line being typed in keeps
// what was typed.
func (c *Chrome) equationSet(gtx layout.Context, lines []rackcanvas.EquationLine) {
	edits := make([]*widget.Editor, len(lines))
	for i, l := range lines {
		var e *widget.Editor
		for j, old := range c.eqLines {
			if old.ID == l.ID {
				e = c.eqEdits[j]
			}
		}
		if e == nil {
			e = &widget.Editor{SingleLine: true, Submit: true}
		}
		if e.Text() != l.Text && !gtx.Focused(e) {
			e.SetText(l.Text)
		}
		edits[i] = e
	}
	c.eqLines, c.eqEdits = lines, edits
}

// layout is the layer gioterm draws over the tab each frame: the windows,
// and the news for the rack when the panel's area moved.
func (c *Chrome) layout(gtx layout.Context, keys event.Tag) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := float64(gtx.Metric.PxPerDp); s > 0 {
		c.scale = s
	}
	pending := c.pending
	c.pending = nil
	for _, f := range pending {
		f(gtx)
	}
	if c.info != nil && c.info.Closed() {
		c.info = nil
	}
	if c.equation != nil && c.equation.Closed() {
		c.equation, c.keysBack = nil, true
	}
	size := gtx.Constraints.Max
	c.frame = pageFrame(float64(size.X)/c.scale, float64(size.Y)/c.scale)
	c.dockFollow(float64(size.Y) / c.scale)
	at := pxRect(c.frame, c.scale)
	shift := op.Offset(at.Min).Push(gtx.Ops)
	dgtx := gtx
	dgtx.Constraints = layout.Exact(at.Size())
	c.searchKeys(gtx)
	c.search.glass = image.Rectangle{}
	c.desk.Layout(dgtx)
	shift.Pop()
	c.frontLayout(gtx)
	c.stripLayout(gtx)
	c.panelToggleLayout(gtx)
	c.searchLayout(gtx)
	c.floatsLayout(gtx, keys)
	c.tipLayout(gtx)
	c.dropLayout(gtx)

	// Keys typed into an equation go back to the terminal, and so to the
	// rack, once its window is left.
	typing := false
	for _, e := range c.eqEdits {
		typing = typing || gtx.Focused(e)
	}
	left := gtx.Focused(&c.search.info.edit) && (c.info == nil || !c.info.Focused)
	if (typing && (c.equation == nil || !c.equation.Focused)) || (c.keysBack && !typing) || (!c.strip.shown && gtx.Focused(&c.strip.note)) || left {
		to := keys
		if c.keysBack && c.search.was != nil {
			to = c.search.was
		}
		gtx.Execute(key.FocusCmd{Tag: to})
	}
	if c.keysBack = false; !c.search.open {
		c.search.was = nil
	}
	if c.keyboardWanted {
		// The terminal takes the keys, so Ctrl+C and the rack's keys reach it.
		gtx.Execute(key.FocusCmd{Tag: keys})
		gtx.Execute(key.SoftKeyboardCmd{Show: true})
		c.keyboardWanted = false
	}

	if scene, body := c.areasNow(); scene != c.scene || body != c.body {
		c.scene, c.body = scene, body
		c.send(rackcanvas.ChromeEvent{})
	}
}

// equationLayout is the equation window's body: a line a row, its name in
// the page's blue and its text in a field. Enter sets the line.
func (c *Chrome) equationLayout(gtx layout.Context) layout.Dimensions {
	th := c.desk.Theme
	for i, e := range c.eqEdits {
		for {
			ev, ok := e.Update(gtx)
			if !ok {
				break
			}
			if _, ok := ev.(widget.SubmitEvent); ok && i < len(c.eqLines) {
				c.send(rackcanvas.ChromeEvent{ID: c.eqLines[i].ID, Value: e.Text()})
			}
		}
	}
	inset := layout.UniformInset(8)
	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(th, &c.eqList).Layout(gtx, len(c.eqLines), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Inset{Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return c.equationRow(gtx, i)
			})
		})
	})
}

// equationRow is line i: its label, then its field.
func (c *Chrome) equationRow(gtx layout.Context, i int) layout.Dimensions {
	th := c.desk.Theme
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(56)
			lbl := material.Label(th, unit.Sp(12), c.eqLines[i].Label)
			lbl.Color = colorEqLabel
			lbl.Font = font.Font{Typeface: faceB612}
			return lbl.Layout(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return fieldLayout(gtx, func(gtx layout.Context) layout.Dimensions {
				ed := material.Editor(th, c.eqEdits[i], "")
				ed.Color = colorEqText
				ed.SelectionColor = colorEqSelected
				ed.TextSize = 12
				ed.Font = font.Font{Typeface: faceB612}
				return ed.Layout(gtx)
			})
		}),
	)
}

// fieldLayout draws w in a field as the page's .eqview: a dark ground, a
// one pixel border and a little padding.
func fieldLayout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	pad := layout.Inset{Top: 3, Bottom: 3, Left: 5, Right: 5}
	m := op.Record(gtx.Ops)
	d := pad.Layout(gtx, w)
	call := m.Stop()
	r := image.Rectangle{Max: d.Size}
	paint.FillShape(gtx.Ops, colorEqBorder, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, colorEqField, clip.Rect(r.Inset(1)).Op())
	call.Add(gtx.Ops)
	return d
}

// Close is rackcanvas.Chrome's: the layer leaves the tab.
func (c *Chrome) Close() { c.ts.LayerSet(nil) }

// pxRect is r, in Dp, in device pixels at scale.
func pxRect(r wm.Rect, scale float64) image.Rectangle {
	return image.Rect(int(r.X*scale+0.5), int(r.Y*scale+0.5), int((r.X+r.W)*scale+0.5), int((r.Y+r.H)*scale+0.5))
}

// The page's rack lives in its terminal's screen (xterm.js in a 2px
// padding, fitted by its FitAddon, which leaves a scrollbar's room at the
// right): whole cells of 15px monospace, 9.0433 by 20 CSS pixels as Brave
// measures them. Its windows dock to that screen, not to the window.
const (
	pageTermPad       = 2.0
	pageTermScrollbar = 15.0
	pageTermCellW     = 9.0433
	pageTermCellH     = 20.0
)

// pageFrame is the page terminal's screen in a tab w by h Dp.
func pageFrame(w, h float64) wm.Rect {
	cols := math.Floor((w - 2*pageTermPad - pageTermScrollbar) / pageTermCellW)
	rows := math.Floor(h / pageTermCellH)
	return wm.Rect{X: pageTermPad, Y: pageTermPad, W: max(pageTermCellW, cols*pageTermCellW), H: max(pageTermCellH, rows*pageTermCellH)}
}

// inFrame is r, a rectangle of the windows, in the tab.
func (c *Chrome) inFrame(r wm.Rect) wm.Rect {
	r.X += c.frame.X
	r.Y += c.frame.Y
	return r
}

// The browser's tooltip, as Brave draws a title: dark words on white in a
// grey line, under the pointer, after a moment still.
var (
	colorTipBack   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	colorTipBorder = color.NRGBA{R: 0x76, G: 0x76, B: 0x76, A: 0xff}
	colorTipText   = color.NRGBA{R: 0x22, G: 0x22, B: 0x22, A: 0xff}
)

// tipWait is how long the pointer rests before a title shows.
const tipWait = 600 * time.Millisecond

// TipShow is rackcanvas.Chrome's.
func (c *Chrome) TipShow(t rackcanvas.Tip) {
	c.later(func(gtx layout.Context) {
		if t != c.tip {
			c.tip, c.tipSince = t, gtx.Now
		}
	})
}

// tipLayout draws the tooltip, once the pointer has rested, below and right
// of where it hangs from, kept inside the tab.
func (c *Chrome) tipLayout(gtx layout.Context) {
	t := c.tip
	if t.Text == "" {
		return
	}
	if !t.Now {
		if at := c.tipSince.Add(tipWait); gtx.Now.Before(at) {
			gtx.Execute(op.InvalidateCmd{At: at})
			return
		}
	}
	th := c.desk.Theme
	m := op.Record(gtx.Ops)
	tgtx := gtx
	tgtx.Constraints = layout.Constraints{Max: image.Pt(min(gtx.Dp(420), gtx.Constraints.Max.X), gtx.Constraints.Max.Y)}
	d := layout.Inset{Top: 3, Bottom: 3, Left: 6, Right: 6}.Layout(tgtx, func(gtx layout.Context) layout.Dimensions {
		lbl := material.Label(th, unit.Sp(12), t.Text)
		lbl.Color = colorTipText
		return lbl.Layout(gtx)
	})
	call := m.Stop()
	size := gtx.Constraints.Max
	at := t.At.Add(image.Pt(gtx.Dp(2), gtx.Dp(20)))
	if t.Now {
		at = t.At.Add(image.Pt(0, gtx.Dp(2)))
	}
	at.X = max(0, min(at.X, size.X-d.Size.X-1))
	if at.Y+d.Size.Y > size.Y {
		at.Y = max(0, t.At.Y-d.Size.Y-gtx.Dp(4))
	}
	shift := op.Offset(at).Push(gtx.Ops)
	r := image.Rectangle{Max: d.Size}
	paint.FillShape(gtx.Ops, colorTipBorder, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, colorTipBack, clip.Rect(r.Inset(1)).Op())
	call.Add(gtx.Ops)
	shift.Pop()
}

// dockFollow docks the panel as deep as the page would in a tab winH Dp
// tall, when the tab's height changed and no hand has resized the dock.
func (c *Chrome) dockFollow(winH float64) {
	p := c.panel
	if winH == c.winH || p == nil || c.phoneDepth > 0 {
		return
	}
	c.winH = winH
	if e := p.Docked(); e.Vertical() && p.DockThickness() == c.dockThick {
		c.desk.Manager.SetViewport(c.frame.W, c.frame.H)
		p.Dock(e, wm.Px(panelDockSize(winH)))
		c.dockThick = p.DockThickness()
	}
}

// The ▤ button as the page styles it: #222 with a #555 line and #ccc ink,
// 3px round, all at opacity 0.55, 6px in from the bottom left.
var (
	colorToggleBack   = color.NRGBA{R: 0x22, G: 0x22, B: 0x22, A: 255}
	colorToggleBorder = color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255}
	colorToggleInk    = color.NRGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 255}
)

// toggleOpacity is the ▤ button's opacity while it shows, and toggleFade
// how long it takes to fade in or out (pkg/attractor panel.css).
const (
	toggleOpacity = 0.55
	toggleFade    = 250 * time.Millisecond
)

// toggleZone is the corner, in Dp, that shows the ▤ button while the panel
// is hidden, and that a tap in brings the panel back.
var toggleZone = image.Pt(72, 56)

// panelToggleLayout draws the ▤ button and hides or shows the panel when
// it is pressed. While the panel is hidden the button is invisible until
// the pointer is over its corner, so nothing but the picture is left.
func (c *Chrome) panelToggleLayout(gtx layout.Context) {
	if c.panelToggle.Clicked(gtx) && c.panel != nil {
		c.panelTogglePress()
	}
	hidden := c.panel == nil || c.panel.Hidden
	want := toggleOpacity
	if hidden && !c.panelToggle.Hovered() {
		want = 0
	}
	c.toggleFadeStep(gtx, want)
	size := image.Pt(gtx.Dp(35), gtx.Dp(25))
	pad := gtx.Dp(6)
	// Hidden, the button takes the whole corner, so a finger with no
	// pointer to hover finds it too.
	zone := size.Add(image.Pt(2*pad, 2*pad))
	if hidden {
		zone = image.Pt(max(zone.X, gtx.Dp(unit.Dp(toggleZone.X))), max(zone.Y, gtx.Dp(unit.Dp(toggleZone.Y))))
	}
	shift := op.Offset(image.Pt(0, gtx.Constraints.Max.Y-zone.Y)).Push(gtx.Ops)
	defer shift.Pop()
	bgtx := gtx
	bgtx.Constraints = layout.Exact(zone)
	alpha := uint8(255 * c.toggleAlpha)
	c.panelToggle.Layout(bgtx, func(gtx layout.Context) layout.Dimensions {
		if alpha == 0 {
			return layout.Dimensions{Size: zone}
		}
		face := op.Offset(image.Pt(pad, zone.Y-pad-size.Y)).Push(gtx.Ops)
		defer face.Pop()
		r := image.Rectangle{Max: size}
		rad := gtx.Dp(3)
		paint.FillShape(gtx.Ops, withAlpha(colorToggleBorder, alpha), clip.UniformRRect(r, rad).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, withAlpha(colorToggleBack, alpha), clip.UniformRRect(r.Inset(gtx.Dp(1)), max(0, rad-gtx.Dp(1))).Op(gtx.Ops))
		// ▤: a square with lines across it, as the browser's fallback face
		// draws it 14px high.
		ink := withAlpha(colorToggleInk, alpha)
		side := gtx.Dp(9)
		sq := image.Rectangle{Min: image.Pt((size.X-side)/2, (size.Y-side)/2)}
		sq.Max = sq.Min.Add(image.Pt(side, side))
		line := max(1, gtx.Dp(1))
		for _, b := range []image.Rectangle{
			{Min: sq.Min, Max: image.Pt(sq.Max.X, sq.Min.Y+line)},
			{Min: image.Pt(sq.Min.X, sq.Max.Y-line), Max: sq.Max},
			{Min: sq.Min, Max: image.Pt(sq.Min.X+line, sq.Max.Y)},
			{Min: image.Pt(sq.Max.X-line, sq.Min.Y), Max: sq.Max},
		} {
			paint.FillShape(gtx.Ops, ink, clip.Rect(b).Op())
		}
		for k := 1; k <= 3; k++ {
			y := sq.Min.Y + k*side/4
			paint.FillShape(gtx.Ops, ink, clip.Rect(image.Rect(sq.Min.X+line, y, sq.Max.X-line, y+line)).Op())
		}
		return layout.Dimensions{Size: zone}
	})
}

// panelTogglePress brings the panel back, if it is hidden or the model is over it,
// and hides it otherwise, as the page's button does.
func (c *Chrome) panelTogglePress() {
	c.raised = c.panel.Hidden || c.front != nil && !c.raised
	c.panel.Hidden = !c.raised
	c.send(rackcanvas.ChromeEvent{})
}

// FrontSet is scenelayer.Fronted's: img, a glimage.Drawer or nil, is painted over
// the panel.
func (c *Chrome) FrontSet(img any, at image.Rectangle) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.front, _ = img.(glimage.Drawer)
	c.frontAt = at
}

// FrontShown is rackcanvas.Fronted's.
func (c *Chrome) FrontShown() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.frontShown()
}

func (c *Chrome) frontShown() bool {
	return c.front != nil && !c.raised && c.panel != nil && !c.panel.Hidden
}

// frontLayout paints the front of the model over the panel's window.
func (c *Chrome) frontLayout(gtx layout.Context) {
	if !c.frontShown() {
		return
	}
	over := pxRect(c.inFrame(c.panel.Frame()), c.scale).Intersect(c.frontAt)
	if over.Empty() {
		return
	}
	defer clip.Rect(over).Push(gtx.Ops).Pop()
	defer op.Offset(c.frontAt.Min).Push(gtx.Ops).Pop()
	pic := glimage.ImageOp(c.frontAt.Size(), c.front)
	pic.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// toggleFadeStep moves the ▤ button's opacity toward want, at a rate that
// takes toggleFade end to end, and asks for frames until it gets there.
func (c *Chrome) toggleFadeStep(gtx layout.Context, want float64) {
	if c.toggleAlpha == want {
		c.toggleAt = time.Time{}
		return
	}
	step := 0.0
	if !c.toggleAt.IsZero() {
		step = toggleOpacity * float64(gtx.Now.Sub(c.toggleAt)) / float64(toggleFade)
	}
	c.toggleAt = gtx.Now
	if want > c.toggleAlpha {
		c.toggleAlpha = min(want, c.toggleAlpha+step)
	} else {
		c.toggleAlpha = max(want, c.toggleAlpha-step)
	}
	gtx.Execute(op.InvalidateCmd{})
}

// withAlpha is col at alpha.
func withAlpha(col color.NRGBA, alpha uint8) color.NRGBA {
	col.A = alpha
	return col
}

// PhoneSet is rackcanvas.Chrome's: the panel docked along the bottom,
// depth Dp of it under its bar, for the phone layout; 0 docks it as the
// page would again.
func (c *Chrome) PhoneSet(depth float64) {
	c.later(func(layout.Context) {
		p := c.panel
		if p == nil || depth == c.phoneDepth {
			return
		}
		c.phoneDepth = depth
		thick := panelDockSize(c.winH)
		if depth > 0 {
			bar := panelHeader
			if touchFirst() {
				bar = panelHeaderTouch
			}
			thick = min(depth+bar, c.winH)
		}
		c.desk.Manager.SetViewport(c.frame.W, c.frame.H)
		p.Min, p.Hidden = false, false
		p.Dock(wm.EdgeBottom, wm.Px(thick))
		c.dockThick = p.DockThickness()
	})
}
