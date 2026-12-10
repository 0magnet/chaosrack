//go:build cgo && !js

package giosurface

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strings"
	"time"

	"github.com/0magnet/gio/app"
	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/font"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/text"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/gio/widget"

	"github.com/0magnet/chaosrack/gio/controlsurface"
	"github.com/0magnet/chaosrack/pkg/framestats"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

// Run opens a window on the rack and runs it until the window is closed or
// Q is pressed, then exits the process. It must be called from the main
// goroutine, which Gio's app.Main takes over.
func Run(rack controlsurface.Rack, opt Options) {
	surf, err := controlsurface.New(rack)
	if err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
		os.Exit(1)
	}
	if opt.RefreshEvery <= 0 {
		opt.RefreshEvery = 50 * time.Millisecond
	}
	if opt.Title == "" {
		opt.Title = "chaosrack"
	}
	w := new(app.Window)
	w.Option(app.Title(opt.Title), app.Size(unit.Dp(surf.Layout.Size.X+16), unit.Dp(900)))
	rw := &rackWindow{
		win:          w,
		surf:         &surfaceLocked{surf: surf},
		opt:          opt,
		shaper:       shaperNew(),
		legends:      legendsOf(surf),
		zoom:         1,
		hover:        -1,
		hoverControl: -1,
		scene:        &sceneFrame{},
		sceneOn:      opt.Scene != nil,
	}
	done := make(chan struct{})
	go refreshRun(rw.surf, opt.RefreshEvery, w, done)
	if opt.Scene != nil {
		go sceneRun(opt.Scene, rw.scene, w, done)
	}
	go func() {
		err := rw.loop()
		close(done)
		if err != nil {
			fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

// rackWindow is the window's state: where the view is over the surface,
// what the pointer is doing, and what is drawn with.
type rackWindow struct {
	win     *app.Window
	surf    *surfaceLocked
	opt     Options
	shaper  *text.Shaper
	legends []panelatlas.Control

	atlas      *panelatlas.Atlas
	atlasImage paint.ImageOp
	sprites    []panelatlas.Sprite

	zoom   float64
	offset f32.Point // the surface's point at the rack area's top left, in device pixels
	scale  float64   // device pixels a logical pixel, zoom included
	rack   image.Rectangle
	hover  int // the cell under the pointer, or -1
	// hoverControl is the lamp or pin under the pointer, or -1.
	hoverControl int

	drag dragState

	scene      *sceneFrame
	sceneOn    bool
	sceneImage paint.ImageOp
	sceneSize  image.Point
	sceneRect  image.Rectangle
}

// dragState is a press held: on a control, which it turns, or on the
// panel, which it pans.
type dragState struct {
	active   bool
	pan      bool
	moved    bool
	cell     int
	control  int
	from     float64 // the knob's turn at the press
	start    f32.Point
	startOff f32.Point
}

func (rw *rackWindow) loop() error {
	var (
		ops     op.Ops
		started = time.Now()
		stats   framestats.Recorder
	)
	for {
		switch e := rw.win.Event().(type) {
		case *app.ClosingEvent:
			// The title bar's close button. The fork asks before it closes,
			// and closes only once the loop moves on, so leave now.
			return nil
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if rw.keys(gtx) {
				return nil
			}
			if rw.opt.BenchSeconds > 0 {
				stats.Frame(e.Now)
				if stats.Done(e.Now, rw.opt.BenchSeconds) {
					_, err := fmt.Fprintln(rw.opt.BenchOutput, stats.Report("gio-rack").JSON())
					return err
				}
			}
			rw.frame(gtx, time.Since(started))
			if rw.opt.BenchSeconds > 0 {
				gtx.Execute(op.InvalidateCmd{})
			}
			e.Frame(gtx.Ops)
		}
	}
}

// keys takes the window's keys, and reports Q.
func (rw *rackWindow) keys(gtx layout.Context) bool {
	filters := []event.Filter{
		key.Filter{Name: "Q"}, key.Filter{Name: "M"},
		key.Filter{Name: "+", Optional: key.ModShift}, key.Filter{Name: "="}, key.Filter{Name: "-"}, key.Filter{Name: "0"},
		key.Filter{Name: key.NameUpArrow}, key.Filter{Name: key.NameDownArrow},
		key.Filter{Name: key.NameLeftArrow}, key.Filter{Name: key.NameRightArrow},
		key.Filter{Name: key.NamePageUp}, key.Filter{Name: key.NamePageDown}, key.Filter{Name: key.NameHome},
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return false
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		step := float32(40 * rw.scale)
		page := float32(rw.rack.Dy()) * 0.9
		switch ke.Name {
		case "Q":
			return true
		case "M":
			rw.sceneOn = !rw.sceneOn && rw.opt.Scene != nil
		case "+", "=":
			rw.zoomTo(rw.zoom*1.25, f32.Point{})
		case "-":
			rw.zoomTo(rw.zoom/1.25, f32.Point{})
		case "0":
			rw.zoomTo(1, f32.Point{})
		case key.NameUpArrow:
			rw.offset.Y -= step
		case key.NameDownArrow:
			rw.offset.Y += step
		case key.NameLeftArrow:
			rw.offset.X -= step
		case key.NameRightArrow:
			rw.offset.X += step
		case key.NamePageUp:
			rw.offset.Y -= page
		case key.NamePageDown:
			rw.offset.Y += page
		case key.NameHome:
			rw.offset = f32.Point{}
		}
	}
}

// zoomTo sets the zoom, keeping the surface's point under at, in the rack
// area's pixels, where it is.
func (rw *rackWindow) zoomTo(z float64, at f32.Point) {
	z = max(0.5, min(3, z))
	k := float32(z / rw.zoom)
	rw.offset = rw.offset.Add(at).Mul(k).Sub(at)
	rw.zoom = z
}

// frame lays out and draws one frame.
func (rw *rackWindow) frame(gtx layout.Context, _ time.Duration) {
	size := gtx.Constraints.Max
	rw.scale = float64(gtx.Metric.PxPerDp) * rw.zoom
	if rw.atlas == nil || rw.atlas.Scale != rw.scale {
		rw.atlas = panelatlas.AtlasMake(rw.scale, rw.legends)
		rw.atlasImage = paint.NewImageOp(rw.atlas.Image)
	}
	paint.ColorOp{Color: panelatlas.ColorBackground}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)

	statusH := gtx.Dp(20)
	top := 0
	rw.sceneRect = image.Rectangle{}
	if rw.sceneOn {
		h := max(gtx.Dp(120), size.Y*35/100)
		rw.sceneRect = image.Rect(0, 0, size.X, h)
		top = h
	}
	rw.rack = image.Rect(0, top, size.X, size.Y-statusH)

	rw.surf.mu.Lock()
	defer rw.surf.mu.Unlock()
	surf := rw.surf.surf

	rw.pointer(gtx, surf)
	rw.clampOffset(surf)
	if rw.sceneOn {
		rw.drawScene(gtx)
	}
	rw.drawRack(gtx, surf)
	rw.drawStatus(gtx, surf, image.Rect(0, size.Y-statusH, size.X, size.Y))
}

// clampOffset keeps the view over the surface, and a surface narrower
// than the window in its middle.
func (rw *rackWindow) clampOffset(surf *controlsurface.Surface) {
	content := f32.Pt(float32(float64(surf.Layout.Size.X+16)*rw.scale), float32(float64(surf.Layout.Size.Y+16)*rw.scale))
	maxX := max(0, content.X-float32(rw.rack.Dx()))
	maxY := max(0, content.Y-float32(rw.rack.Dy()))
	rw.offset.X = max(0, min(maxX, rw.offset.X))
	if content.X < float32(rw.rack.Dx()) {
		// Narrower than the window: in the middle of it.
		rw.offset.X = (content.X - float32(rw.rack.Dx())) / 2
	}
	rw.offset.Y = max(0, min(maxY, rw.offset.Y))
}

// toSurface is a point of the rack area, in device pixels, on the surface
// in logical pixels.
func (rw *rackWindow) toSurface(p f32.Point) image.Point {
	q := p.Add(rw.offset)
	return image.Pt(int(math.Floor(float64(q.X)/rw.scale))-8, int(math.Floor(float64(q.Y)/rw.scale))-8)
}

// toDevice is a rectangle of the surface in the rack area's device pixels.
func (rw *rackWindow) toDevice(r image.Rectangle) image.Rectangle {
	s := rw.scale
	ox, oy := float64(rw.offset.X), float64(rw.offset.Y)
	f := func(v int, o float64) int { return int(math.Round(float64(v+8)*s - o)) }
	return image.Rect(f(r.Min.X, ox), f(r.Min.Y, oy), f(r.Max.X, ox), f(r.Max.Y, oy))
}

func fillRect(ops *op.Ops, r image.Rectangle, c color.NRGBA) {
	paint.FillShape(ops, c, clip.Rect(r).Op())
}

// label writes s with its top left at at, in device pixels.
func (rw *rackWindow) label(gtx layout.Context, at image.Point, size unit.Sp, c color.NRGBA, s string, weight font.Weight) {
	defer op.Offset(at).Push(gtx.Ops).Pop()
	m := op.Record(gtx.Ops)
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	material := m.Stop()
	gtx.Constraints = layout.Constraints{Max: image.Pt(1<<16, 1<<16)}
	widget.Label{MaxLines: 1}.Layout(gtx, rw.shaper, font.Font{Weight: weight}, size, s, material)
}

func (rw *rackWindow) drawScene(gtx layout.Context) {
	r := rw.sceneRect
	f := rw.scene
	f.mu.Lock()
	// Half the pane's pixels: the model is drawn on the CPU, and drawn
	// again every frame.
	f.want = image.Pt(r.Dx()/2, r.Dy()/2)
	if f.fresh {
		rw.sceneImage = paint.NewImageOp(f.img)
		rw.sceneSize = f.img.Rect.Size()
		f.fresh = false
	}
	msg := f.err
	f.mu.Unlock()
	fillRect(gtx.Ops, r, color.NRGBA{A: 255})
	if rw.sceneSize.X > 0 {
		cl := clip.Rect(r).Push(gtx.Ops)
		sx := float32(r.Dx()) / float32(rw.sceneSize.X)
		sy := float32(r.Dy()) / float32(rw.sceneSize.Y)
		t := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(sx, sy)).Offset(f32.Pt(float32(r.Min.X), float32(r.Min.Y)))).Push(gtx.Ops)
		rw.sceneImage.Filter = paint.FilterLinear
		rw.sceneImage.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		t.Pop()
		cl.Pop()
	}
	if msg != "" {
		rw.label(gtx, r.Min.Add(image.Pt(8, 8)), 12, colorTitle, "scene: "+msg, font.Normal)
	}
}

// drawRack draws the part of the surface in view.
func (rw *rackWindow) drawRack(gtx layout.Context, surf *controlsurface.Surface) {
	area := clip.Rect(rw.rack).Push(gtx.Ops)
	defer area.Pop()
	shift := op.Offset(rw.rack.Min).Push(gtx.Ops)
	defer shift.Pop()
	view := image.Rectangle{Max: rw.rack.Size()}
	sp := unit.Sp(11 * rw.zoom)

	for _, s := range surf.Layout.Sections {
		r := rw.toDevice(s.Rect)
		if r.Overlaps(view) {
			rw.label(gtx, r.Min.Add(image.Pt(int(4*rw.scale), int(2*rw.scale))), sp, colorSilkscreen, s.Name, font.Bold)
		}
	}
	for _, m := range surf.Layout.Modules {
		r := rw.toDevice(m.Rect)
		if !r.Overlaps(view) {
			continue
		}
		fillRect(gtx.Ops, r, colorPlateEdge)
		fillRect(gtx.Ops, r.Inset(max(1, int(rw.scale))), colorPlate)
		rw.label(gtx, r.Min.Add(image.Pt(int(6*rw.scale), int(2*rw.scale))), sp, colorTitle, strings.ToUpper(m.Title), font.Bold)
	}
	rw.sprites = rw.sprites[:0]
	type overlay struct {
		r image.Rectangle
		c color.NRGBA
	}
	var overlays []overlay
	var texts []func()
	for ci, c := range surf.Layout.Cells {
		r := rw.toDevice(c.Rect)
		if !r.Overlaps(view) {
			continue
		}
		x, y := float64(c.Rect.Min.X+8)-float64(rw.offset.X)/rw.scale, float64(c.Rect.Min.Y+8)-float64(rw.offset.Y)/rw.scale
		switch c.Kind {
		case controlsurface.CellDial:
			rw.sprites = rw.dialSprites(rw.sprites, surf, ci, x, y)
			if n, at := surf.ShownCount(ci); n > 1 {
				for k := range n {
					d := image.Rect(r.Min.X+int(float64(4+5*k)*rw.scale), r.Max.Y-int(3*rw.scale), r.Min.X+int(float64(7+5*k)*rw.scale), r.Max.Y-int(1*rw.scale))
					col := colorPlateEdge
					if k == at {
						col = colorActive
					}
					overlays = append(overlays, overlay{d, col})
				}
			}
		case controlsurface.CellLamps:
			for k, i := range c.Members {
				ctl := &surf.Controls[i]
				ly := y + float64(k*controlsurface.LampPitch) + 2
				rw.sprites = append(rw.sprites, rw.atlas.PinSprite(x+2, ly, controlsurface.SwitchOn(ctl)))
				at := rw.toDevicePoint(image.Pt(c.Rect.Min.X+14, c.Rect.Min.Y+k*controlsurface.LampPitch))
				name := strings.ToLower(ctl.Label)
				texts = append(texts, func() {
					cl := clip.Rect(r).Push(gtx.Ops)
					rw.label(gtx, at, unit.Sp(9*rw.zoom), colorSilkscreen, name, font.Normal)
					cl.Pop()
				})
			}
		case controlsurface.CellPins:
			g := c.Pins
			for row := range g.RowNames {
				at := rw.toDevicePoint(image.Pt(c.Rect.Min.X, c.Rect.Min.Y+(row+1)*controlsurface.PinPitch))
				name := g.RowNames[row]
				texts = append(texts, func() { rw.label(gtx, at, unit.Sp(9*rw.zoom), colorSilkscreen, name, font.Normal) })
				for col, i := range g.At[row] {
					if i < 0 {
						continue
					}
					px := x + float64(controlsurface.PinLabelW+col*controlsurface.PinPitch)
					py := y + float64((row+1)*controlsurface.PinPitch)
					rw.sprites = append(rw.sprites, rw.atlas.PinSprite(px, py, controlsurface.SwitchOn(&surf.Controls[i])))
				}
			}
			for col, name := range g.ColumnNames {
				at := rw.toDevicePoint(image.Pt(c.Rect.Min.X+controlsurface.PinLabelW+col*controlsurface.PinPitch-1, c.Rect.Min.Y))
				texts = append(texts, func() { rw.label(gtx, at, unit.Sp(8*rw.zoom), colorSilkscreen, name, font.Normal) })
			}
		}
		if ci == rw.hover && !rw.drag.active {
			overlays = append(overlays, overlay{r, colorHover})
		}
		if rw.drag.active && !rw.drag.pan && ci == rw.drag.cell {
			overlays = append(overlays, overlay{r, colorActive})
		}
	}
	for _, s := range rw.sprites {
		cl := clip.Rect(s.Bounds()).Push(gtx.Ops)
		t := op.Offset(s.At.Sub(s.Source.Min)).Push(gtx.Ops)
		rw.atlasImage.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		t.Pop()
		cl.Pop()
	}
	for _, t := range texts {
		t()
	}
	for _, o := range overlays {
		if o.c == colorHover || o.c == colorActive && o.r.Dx() > int(10*rw.scale) {
			frame(gtx.Ops, o.r, max(1, int(rw.scale)), o.c)
			continue
		}
		fillRect(gtx.Ops, o.r, o.c)
	}
	rw.drawScrollbars(gtx, surf)
}

// frame outlines r, w pixels wide, inside it.
func frame(ops *op.Ops, r image.Rectangle, w int, c color.NRGBA) {
	fillRect(ops, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+w), c)
	fillRect(ops, image.Rect(r.Min.X, r.Max.Y-w, r.Max.X, r.Max.Y), c)
	fillRect(ops, image.Rect(r.Min.X, r.Min.Y+w, r.Min.X+w, r.Max.Y-w), c)
	fillRect(ops, image.Rect(r.Max.X-w, r.Min.Y+w, r.Max.X, r.Max.Y-w), c)
}

// dialSprites appends a dial cell's sprites, its top left at x, y logical
// pixels of the view.
func (rw *rackWindow) dialSprites(out []panelatlas.Sprite, surf *controlsurface.Surface, cell int, x, y float64) []panelatlas.Sprite {
	i := surf.Shown(cell)
	if i < 0 {
		// A bank's position its model does not use: the windows, dark.
		s := rw.atlas.DialSprites(out, x, y, panelatlas.Dial{})
		return s[:len(s)-2]
	}
	c := &surf.Controls[i]
	switch {
	case c.IsSwitch:
		return rw.atlas.SwitchSprites(out, x, y, controlsurface.Legend(c), controlsurface.Readout(c), controlsurface.SwitchOn(c))
	case c.IsText:
		// Text has no knob: its windows, its readout the text's start.
		s := rw.atlas.DialSprites(out, x, y, panelatlas.Dial{Legend: controlsurface.Legend(c), Readout: controlsurface.Readout(c)})
		return s[:len(s)-2]
	}
	return rw.atlas.DialSprites(out, x, y, panelatlas.Dial{Legend: controlsurface.Legend(c), Readout: controlsurface.Readout(c), Turn: controlsurface.Turn(c)})
}

func (rw *rackWindow) drawScrollbars(gtx layout.Context, surf *controlsurface.Surface) {
	view := rw.rack.Size()
	contentX := int(float64(surf.Layout.Size.X+16) * rw.scale)
	contentY := int(float64(surf.Layout.Size.Y+16) * rw.scale)
	w := gtx.Dp(4)
	if contentY > view.Y {
		pos, length := barOf(int(rw.offset.Y), view.Y, contentY, view.Y)
		fillRect(gtx.Ops, image.Rect(view.X-w, pos, view.X, pos+length), colorScrollbar)
	}
	if contentX > view.X {
		pos, length := barOf(int(rw.offset.X), view.X, contentX, view.X)
		fillRect(gtx.Ops, image.Rect(pos, view.Y-w, pos+length, view.Y), colorScrollbar)
	}
}

// barOf is a scrollbar's thumb: where in a track of track pixels, and how
// long, for a window of window pixels at offset over total.
func barOf(offset, window, total, track int) (pos, length int) {
	length = max(window*track/total, 8)
	if span := total - window; span > 0 {
		pos = offset * (track - length) / span
	}
	return pos, length
}

// drawStatus writes what is under the pointer, or how to drive the window.
func (rw *rackWindow) drawStatus(gtx layout.Context, surf *controlsurface.Surface, r image.Rectangle) {
	fillRect(gtx.Ops, r, colorStatus)
	msg := "drag a knob up or down (Shift: fine), wheel to step, click a legend for the next control in its cell, Ctrl+click to reset · M scene · +/- zoom · arrows, wheel or drag the panel to scroll · Q quit"
	if i := rw.statusControl(surf); i >= 0 {
		c := &surf.Controls[i]
		msg = fmt.Sprintf("%s · %s = %s", c.Module, c.Label, c.Value)
		if c.IsSelect {
			msg += fmt.Sprintf("  [%s]", strings.Join(c.Options, " "))
		} else if !c.IsSwitch && !c.IsText && c.Max > c.Min {
			msg += fmt.Sprintf("  (%g .. %g)", c.Min, c.Max)
		}
		msg += "   " + c.ID
		if c.Loc != "" {
			msg += " @" + c.Loc
		}
	}
	if rw.surf.err != "" {
		msg = "rack: " + rw.surf.err
	}
	rw.label(gtx, image.Pt(gtx.Dp(6), r.Min.Y+gtx.Dp(3)), 11, colorSilkscreen, msg, font.Normal)
}

// statusControl is the control the status line is about: the one being
// turned, or the one under the pointer.
func (rw *rackWindow) statusControl(surf *controlsurface.Surface) int {
	if rw.drag.active && !rw.drag.pan {
		return rw.drag.control
	}
	if rw.hover < 0 || rw.hover >= len(surf.Layout.Cells) {
		return -1
	}
	c := surf.Layout.Cells[rw.hover]
	if c.Kind == controlsurface.CellDial {
		return surf.Shown(rw.hover)
	}
	return rw.hoverControl
}

// toDevicePoint is a point of the surface in the rack area's device pixels.
func (rw *rackWindow) toDevicePoint(p image.Point) image.Point {
	return rw.toDevice(image.Rectangle{Min: p, Max: p}).Min
}
