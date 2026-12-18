//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// Narration an agent shows over the scene (pkg/rackmcp's caption_set). The
// band is DOM over the stage for whoever watches, and the picture script
// (rackpic's collect.js) paints the same caption from __chaosCaption into a
// screenshot, since a screenshot reads the canvas alone.

var _ racklink.PageCaptioner = inPageRack{}

// captionFadeMS is how long a caption takes to fade out once its time is up.
const captionFadeMS = 1000

// captionShown is the band, and the timer that fades it.
var captionShown struct {
	el    js.Value
	timer js.Value
}

// CaptionSet shows c over the scene, or clears the caption for empty text.
func (inPageRack) CaptionSet(c racklink.Caption) error {
	captionShow(c)
	return nil
}

func captionShow(c racklink.Caption) {
	win := js.Global()
	if captionShown.timer.Truthy() {
		win.Call("clearTimeout", captionShown.timer)
		captionShown.timer = js.Undefined()
	}
	el := captionBand()
	if c.Text == "" {
		el.Get("style").Set("opacity", "0")
		win.Set("__chaosCaption", js.Null())
		return
	}
	now := win.Get("performance").Call("now").Float()
	until := 0.0
	if c.Seconds > 0 {
		until = now + c.Seconds*1000
	}
	win.Set("__chaosCaption", map[string]any{
		"text": c.Text, "pos": c.Position, "size": c.Size, "until": until, "fade": captionFadeMS,
	})
	el.Set("textContent", c.Text)
	captionPlace(el, c)
	st := el.Get("style")
	st.Set("transition", "none")
	st.Set("opacity", "1")
	if until > 0 {
		captionShown.timer = win.Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any {
			st.Set("transition", "opacity "+strconv.Itoa(captionFadeMS)+"ms linear")
			st.Set("opacity", "0")
			return nil
		}), c.Seconds*1000)
	}
}

// captionBand is the caption's element, built on first use.
func captionBand() js.Value {
	if captionShown.el.Truthy() {
		return captionShown.el
	}
	el := dom.Doc.Call("createElement", "div")
	el.Set("id", "rack-caption")
	st := el.Get("style")
	for k, v := range map[string]string{
		"position": "fixed", "zIndex": "2147483000", "pointerEvents": "none",
		"boxSizing": "border-box", "textAlign": "center", "whiteSpace": "pre-wrap",
		"color": "#fff", "background": "rgba(0,0,0,0.55)", "borderRadius": "0.4em",
		"padding": "0.3em 0.7em", "fontFamily": "system-ui, sans-serif", "fontWeight": "600",
		"lineHeight": "1.25", "textShadow": "0 1px 3px rgba(0,0,0,0.8)", "opacity": "0",
		"transform": "translateX(-50%)", "maxWidth": "80vw",
	} {
		st.Set(k, v)
	}
	dom.Doc.Get("body").Call("appendChild", el)
	captionShown.el = el
	return el
}

// captionPlace puts the band in the middle of the stage, the part of the
// window the panel leaves, at the top, middle or bottom of it.
func captionPlace(el js.Value, c racklink.Caption) {
	win := js.Global()
	w, h := win.Get("innerWidth").Float(), win.Get("innerHeight").Float()
	x0, y0, x1, y1 := 0.0, 0.0, 1.0, 1.0
	if s := win.Get("__chaosStage"); s.Truthy() && s.Length() == 4 {
		x0, y0, x1, y1 = s.Index(0).Float(), s.Index(1).Float(), s.Index(2).Float(), s.Index(3).Float()
	}
	sh := (y1 - y0) * h
	st := el.Get("style")
	st.Set("left", cssPX((x0+x1)/2*w))
	st.Set("maxWidth", cssPX((x1-x0)*w*0.9))
	st.Set("fontSize", cssPX(sh*0.055*c.Size))
	st.Set("top", "")
	st.Set("bottom", "")
	switch c.Position {
	case "top":
		st.Set("top", cssPX(y0*h+sh*0.06))
		st.Set("transform", "translateX(-50%)")
	case "middle":
		st.Set("top", cssPX(y0*h+sh/2))
		st.Set("transform", "translate(-50%, -50%)")
	default:
		st.Set("bottom", cssPX(h-y1*h+sh*0.06))
		st.Set("transform", "translateX(-50%)")
	}
}

func cssPX(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) + "px" }

// captionPaint paints the caption showing now onto g, a 2D context of a
// cw x ch copy of the scene, as the band shows it, for a capture that reads
// the canvas alone (the broadcast). collect.js's captionDraw does the same
// for screenshots.
func captionPaint(g js.Value, cw, ch float64) {
	win := js.Global()
	k := win.Get("__chaosCaption")
	if !k.Truthy() || !k.Get("text").Truthy() {
		return
	}
	alpha := 1.0
	if until := k.Get("until").Float(); until > 0 {
		past := win.Get("performance").Call("now").Float() - until
		fade := k.Get("fade").Float()
		if past >= fade {
			return
		}
		if past > 0 {
			alpha = 1 - past/fade
		}
	}
	size := 1.0
	if s := k.Get("size"); s.Truthy() {
		size = s.Float()
	}
	x0, y0, x1, y1 := 0.0, 0.0, 1.0, 1.0
	if s := win.Get("__chaosStage"); s.Truthy() && s.Length() == 4 {
		x0, y0, x1, y1 = s.Index(0).Float(), s.Index(1).Float(), s.Index(2).Float(), s.Index(3).Float()
	}
	sx, sy, sw, sh := x0*cw, y0*ch, (x1-x0)*cw, (y1-y0)*ch
	fs := max(8, sh*0.055*size)
	lh, pad := fs*1.25, fs*0.5
	g.Call("save")
	g.Set("globalAlpha", alpha)
	g.Set("font", "600 "+strconv.FormatFloat(fs, 'f', 1, 64)+"px system-ui, sans-serif")
	most := sw*0.9 - 2*pad
	var lines []string
	for _, para := range strings.Split(k.Get("text").String(), "\n") {
		line := ""
		for _, word := range strings.Split(para, " ") {
			next := word
			if line != "" {
				next = line + " " + word
			}
			if line != "" && g.Call("measureText", next).Get("width").Float() > most {
				lines = append(lines, line)
				line = word
			} else {
				line = next
			}
		}
		lines = append(lines, line)
	}
	bw := 0.0
	for _, l := range lines {
		bw = max(bw, g.Call("measureText", l).Get("width").Float())
	}
	bw += 2 * pad
	bh := float64(len(lines))*lh + pad
	cx := sx + sw/2
	var top float64
	switch k.Get("pos").String() {
	case "top":
		top = sy + sh*0.06
	case "middle":
		top = sy + (sh-bh)/2
	default:
		top = sy + sh*0.94 - bh
	}
	g.Set("fillStyle", "rgba(0,0,0,0.55)")
	g.Call("fillRect", cx-bw/2, top, bw, bh)
	g.Set("fillStyle", "#fff")
	g.Set("textAlign", "center")
	g.Set("textBaseline", "middle")
	for i, l := range lines {
		g.Call("fillText", l, cx, top+pad/2+lh*(float64(i)+0.5))
	}
	g.Call("restore")
}
