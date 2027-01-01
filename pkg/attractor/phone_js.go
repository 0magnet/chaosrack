//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/rackphone"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// phoneView is the rack laid out for a phone (pkg/rackphone): the panel
// docked under the model, a strip of tabs, and one module filling the
// width. The rack is laid out as ever; the frame is scaled and moved so the
// current module fills the area, and clipped to it.
type phoneView struct {
	wired  bool
	on     bool
	choice rackphone.Choice
	spot   rackphone.Spot // the module shown, among those switched in, and its page
	// modelHidden gives the model's room to the module.
	modelHidden bool
	// depth is the panel's depth last asked for.
	depth  float64
	scroll float64
	// prevEdge and prevH are the dock as it was before the phone layout.
	prevEdge string
	prevH    float64

	strip, back, modelBtn, rackBtn js.Value
	tabs                           []js.Value

	// mixerNames is the page the Mixer's row names were last placed for.
	mixerNames string

	touchX, touchY, touchScroll float64
	touchFree                   bool // the touch began off every control
	touchSwipe                  bool // the touch began off what takes a drag across
	touchIn                     bool // the touch began in the rack
}

var phone = phoneView{choice: rackphone.ChoiceAuto}

// phoneButtonCSS is a strip button's look, as the dock cluster's.
const phoneButtonCSS = "position:absolute;top:4px;height:32px;box-sizing:border-box;border:1px solid #444;border-radius:4px;" +
	"background:#1b1f24;color:#ccc;font:12px 'B612 Mono',monospace;padding:0 6px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;"

// phoneInit reads the choice and lays the page out for it, and again on
// every resize.
func phoneInit() {
	if v, ok := lsGet(rackphone.ChoiceKey); ok {
		phone.choice = rackphone.ChoiceOf(v)
	}
	if q := js.Global().Get("location").Get("search").String(); strings.Contains(q, "phone=") {
		switch v := js.Global().Get("URLSearchParams").New(q).Call("get", "phone").String(); v {
		case "1":
			phone.choice = rackphone.ChoicePhone
		case "0":
			phone.choice = rackphone.ChoiceRack
		default:
			phone.choice = rackphone.ChoiceOf(v)
		}
	}
	dom.On(js.Global(), "resize", func(js.Value, []js.Value) any {
		phoneSync()
		return nil
	})
	phoneSync()
}

// phoneSync enters or leaves the phone layout as the screen and the choice
// say, and places everything.
func phoneSync() {
	w, h := winW(), winH()
	want := rackphone.On(phone.choice, w, h)
	phoneRackButton(!want && rackphone.On(rackphone.ChoiceAuto, w, h))
	if want != phone.on {
		if want {
			phone.prevEdge, phone.prevH = layout.dockEdge, layout.dockSizeH
		}
		phone.on = want
		if !want {
			phoneLeave()
			return
		}
	}
	if !phone.on {
		return
	}
	a := rackphone.AreasOf(w, h, !phone.modelHidden)
	layout.dockSizeH = a.PanelHeight()
	// The panel's own height, not dockSizeH, says whether it is docked as
	// deep as this layout wants: other code keeps dockSizeH too.
	deep := false
	if p := dom.Doc.Call("getElementById", "controls-panel"); p.Truthy() {
		deep = p.Get("style").Get("height").String() == strconv.FormatFloat(a.PanelHeight(), 'f', 0, 64)+"px"
	}
	if layout.dockEdge != "bottom" || !deep || !phone.wired {
		layout.applyDock("bottom")
	}
	// In a terminal the panel is a window the terminal docks by dockSizeH
	// (termRack.DockCells): it is told when the depth changes.
	if d := a.PanelHeight(); d != phone.depth {
		phone.depth = d
		if windowHand != nil {
			windowHand(racktui.WindowAct{Kind: "resize", Y: int(d), Edge: "bottom"})
		}
	}
	phoneStrip(a)
	phonePlace()
}

// phoneLeave puts the rack back as it was.
func phoneLeave() {
	if phone.strip.Truthy() {
		phone.strip.Get("style").Set("display", "none")
	}
	if f := rackFrame(); f.Truthy() {
		if g := f.Call("querySelector", ".mixgrid"); g.Truthy() && phone.mixerNames != "" {
			phoneMixerNamesHome(g)
			phone.mixerNames = ""
		}
		st := f.Get("style")
		for _, p := range []string{"position", "left", "top", "transform", "transformOrigin", "clipPath", "width", "touchAction"} {
			st.Set(p, "")
		}
		frameFit.sig = ""
		fitFrameToWidth(f)
	}
	phone.depth = 0
	if phone.prevEdge != "" {
		layout.dockSizeH = phone.prevH
		layout.applyDock(phone.prevEdge)
		if windowHand != nil && (phone.prevEdge == "top" || phone.prevEdge == "bottom") {
			windowHand(racktui.WindowAct{Kind: "resize", Y: int(phone.prevH), Edge: phone.prevEdge})
		}
	}
	dom.Body.Get("classList").Call("remove", "rack-phone")
	for _, o := range phoneModules() {
		o.Get("style").Set("visibility", "")
	}
}

// phoneChoose keeps a choice and lays the page out for it.
func phoneChoose(c rackphone.Choice) {
	phone.choice = c
	lsSet(rackphone.ChoiceKey, string(c))
	phoneSync()
}

// phoneRackButton shows a ▯ button at the bottom right, as the ▤ button
// is at the bottom left, that brings the phone layout back, on a screen
// auto would lay out as a phone.
func phoneRackButton(show bool) {
	if !phone.rackBtn.Truthy() {
		if !show {
			return
		}
		b := phoneButton("▯", "one module at a time, for a phone", func() { phoneChoose(rackphone.ChoiceAuto) })
		b.Set("id", "phone-on")
		b.Get("style").Set("cssText", "position:fixed;right:6px;bottom:6px;z-index:calc(var(--z-panel) + 1);width:32px;height:32px;"+
			"background:#222;border:1px solid #555;border-radius:3px;color:#ccc;opacity:0.55;font-size:16px;padding:0;")
		dom.Body.Call("appendChild", b)
		phone.rackBtn = b
	}
	d := "none"
	if show {
		d = ""
	}
	phone.rackBtn.Get("style").Set("display", d)
}

// phoneModules are the modules switched in, in the rack's order.
func phoneModules() []js.Value {
	f := rackFrame()
	if !f.Truthy() {
		return nil
	}
	els := f.Call("querySelectorAll", ".sect")
	var out []js.Value
	for i := range els.Get("length").Int() {
		m := els.Index(i)
		if m.Get("offsetWidth").Float() > 0 && moduleKeyOf(m) != "" && !m.Call("closest", "."+bayAwayCls).Truthy() {
			out = append(out, m)
		}
	}
	return out
}

// phoneStrip builds the tab strip, or brings it up to date, in a's tabs.
func phoneStrip(a rackphone.Areas) {
	shell := dom.Doc.Call("getElementById", "panel-shell")
	if !shell.Truthy() {
		return
	}
	dom.Body.Get("classList").Call("add", "rack-phone")
	if !phone.strip.Truthy() {
		css := dom.Doc.Call("createElement", "style")
		css.Set("textContent", ".rack-phone .runit-ear,.rack-phone .runit-blank{visibility:hidden}")
		dom.Doc.Get("head").Call("appendChild", css)
		s := dom.Doc.Call("createElement", "div")
		s.Set("id", "phone-tabs")
		phone.strip = s
		phone.back = phoneButton("▦", "the whole rack", func() { phoneChoose(rackphone.ChoiceRack) })
		s.Call("appendChild", phone.back)
		phone.modelBtn = phoneButton(rackphone.ModelButton, "", func() {
			phone.modelHidden = !phone.modelHidden
			phoneSync()
		})
		phone.modelBtn.Set("id", "phone-model")
		s.Call("appendChild", phone.modelBtn)
		// On the document, in the capture phase: the rack is not always
		// inside the panel, and a control under the finger stops the
		// touch going further.
		for name, fn := range map[string]func(js.Value, []js.Value) any{
			"touchstart": phoneTouchStart, "touchmove": phoneTouchMove, "touchend": phoneTouchEnd,
		} {
			dom.Doc.Call("addEventListener", name, js.FuncOf(fn), map[string]any{"capture": true, "passive": true})
		}
		dom.On(dom.Doc, "wheel", func(_ js.Value, args []js.Value) any {
			if phone.on && args[0].Get("target").Call("closest", rackFrameSel).Truthy() {
				phone.scroll += args[0].Get("deltaY").Float()
				phonePlace()
			}
			return nil
		})
		phone.wired = true
	}
	if !phone.strip.Get("parentNode").Equal(dom.Body) {
		dom.Body.Call("appendChild", phone.strip)
	}
	phone.strip.Get("style").Set("cssText", "position:fixed;left:0;overflow:hidden;background:#111;border-top:1px solid #333;"+
		"z-index:calc(var(--z-panel) + 1);top:"+pxStr(a.Tabs.Y)+";width:"+pxStr(a.Tabs.W)+";height:"+pxStr(a.Tabs.H)+";")
	phone.back.Get("style").Set("cssText", phoneButtonCSS+"right:4px;width:32px;")
	phone.modelBtn.Get("style").Set("cssText", phoneButtonCSS+"right:40px;width:32px;")
	phone.modelBtn.Set("title", rackphone.ModelButtonTitle(!phone.modelHidden))
	// The panel is see-through over the model: with the model hidden,
	// nothing of it shows round the module. Showing it again docks the
	// panel anew (phoneSync), which gives the panel its own look back.
	if p := dom.Doc.Call("getElementById", "controls-panel"); p.Truthy() && phone.modelHidden {
		p.Get("style").Set("background", "#000")
	}
}

// phoneButton is a strip button showing label that calls do.
func phoneButton(label, title string, do func()) js.Value {
	b := dom.Doc.Call("createElement", "button")
	b.Set("textContent", label)
	b.Set("title", title)
	dom.On(b, "click", func(js.Value, []js.Value) any {
		do()
		return nil
	})
	return b
}

// phoneTabsLeft is the margin left of the tabs; the strip's buttons take
// rackphone.ButtonsWidth at its right.
const phoneTabsLeft = 4

// phonePagesOf is how module m is shown in a width aw (rackphone.PagesOf).
func phonePagesOf(m js.Value, aw float64) rackphone.Pages {
	return rackphone.PagesOf(m.Get("offsetWidth").Float(), moduleSlots(m), aw)
}

// phoneStep moves the module shown step pages on, through the modules'
// pages in turn.
func phoneStep(step int) {
	mods := phoneModules()
	aw := rackphone.AreasOf(winW(), winH(), !phone.modelHidden).Module.W
	phone.spot = rackphone.Step(phone.spot, len(mods), func(i int) int { return len(phonePagesOf(mods[i], aw).Starts) }, step)
	phone.scroll = 0
	phonePlace()
}

// phonePlace shows the current page of the current module: the frame
// scaled so the page is as wide as the screen, moved under the tabs and
// clipped to it, and the tabs scrolled to it.
func phonePlace() {
	if !phone.on || !phone.strip.Truthy() {
		return
	}
	f := rackFrame()
	mods := phoneModules()
	if !f.Truthy() || len(mods) == 0 {
		return
	}
	a := rackphone.AreasOf(winW(), winH(), !phone.modelHidden)
	pagesOf := func(i int) int { return len(phonePagesOf(mods[i], a.Module.W).Starts) }
	phone.spot = rackphone.Step(phone.spot, len(mods), pagesOf, 0)
	m := mods[phone.spot.Module]
	// The others hidden, not only clipped: the panel drawn in WebGL
	// (panelgl) draws what is visible and knows nothing of the clip.
	for i, o := range mods {
		v := "hidden"
		if i == phone.spot.Module {
			v = ""
		}
		if o.Get("style").Get("visibility").String() != v {
			o.Get("style").Set("visibility", v)
		}
	}
	mx, my := offsetIn(m, f)
	mh := m.Get("offsetHeight").Float()
	p := phonePagesOf(m, a.Module.W)
	k := p.Scale
	left := mx + p.Starts[phone.spot.Page]
	phone.scroll = max(0, min(phone.scroll, mh*k-a.Module.H))
	fw, fh := f.Get("offsetWidth").Float(), f.Get("offsetHeight").Float()
	top := my + phone.scroll/k
	bottom := min(my+mh, top+a.Module.H/k)
	st := f.Get("style")
	st.Set("position", "fixed")
	st.Set("touchAction", "none")
	st.Set("left", "0")
	st.Set("top", pxStr(a.Module.Y))
	st.Set("width", pxStr(fw))
	st.Set("transformOrigin", "0 0")
	ruleWidthSet(f, k)
	st.Set("transform", "translate("+fmtPx(-k*left)+","+fmtPx(-k*top)+") scale("+strconv.FormatFloat(k, 'f', 4, 64)+")")
	st.Set("clipPath", "inset("+fmtPx(top)+" "+fmtPx(max(0, fw-left-p.Width))+" "+fmtPx(max(0, fh-bottom))+" "+fmtPx(left)+")")
	phoneMixerNames(m, p, phone.spot.Page)
	phoneTabs(mods, a, len(p.Starts))
}

// phoneMixerNames moves the Mixer's row names to the left of the page shown,
// over sources the page before shows whole; else they stay where they are.
func phoneMixerNames(m js.Value, p rackphone.Pages, page int) {
	grid := m.Call("querySelector", ".mixgrid")
	if !grid.Truthy() {
		return
	}
	sig := strconv.Itoa(page) + " " + fmtPx(p.Starts[page]) + " " + fmtPx(p.Width)
	if sig == phone.mixerNames {
		return
	}
	phone.mixerNames = sig
	names, sources := phoneMixerNamesHome(grid)
	if page == 0 {
		return
	}
	mr := m.Call("getBoundingClientRect")
	k := mr.Get("width").Float() / max(1, m.Get("offsetWidth").Float())
	span := func(el js.Value) (l, r float64) {
		b := el.Call("getBoundingClientRect")
		return (b.Get("left").Float() - mr.Get("left").Float()) / k, (b.Get("right").Float() - mr.Get("left").Float()) / k
	}
	l, r := span(grid.Call("querySelector", ".mxleg"))
	shift := p.Starts[page] + phoneNamesMargin - l
	covered := r + shift
	for i := range sources.Length() { // a pin partly under the names goes whole
		if pl, pr := span(sources.Index(i)); sources.Index(i).Get("classList").Call("contains", "mxpin").Bool() && pl < r+shift {
			covered = max(covered, pr)
		}
	}
	if covered > p.Starts[page-1]+p.Width {
		return
	}
	for i := range sources.Length() {
		if _, pr := span(sources.Index(i)); pr <= covered+1 {
			sources.Index(i).Get("style").Set("visibility", "hidden")
		}
	}
	for i := range names.Length() {
		names.Index(i).Get("style").Set("transform", "translateX("+fmtPx(shift)+")")
	}
}

// phoneMixerNamesHome puts the Mixer's row names back in their column, and
// answers them and the matrix's sources.
func phoneMixerNamesHome(grid js.Value) (names, sources js.Value) {
	names, sources = grid.Call("querySelectorAll", ".mxleg,.mxaxis"), grid.Call("querySelectorAll", ".mxpin,.mxlbl:not(.mxaxis)")
	for i := range names.Length() {
		names.Index(i).Get("style").Set("transform", "")
	}
	for i := range sources.Length() {
		sources.Index(i).Get("style").Set("visibility", "")
	}
	return names, sources
}

// phoneNamesMargin is the room left of the moved names, in module pixels.
const phoneNamesMargin = 4

// phoneTabs names the modules in the strip, the current one lit and
// saying which of its pages shows.
func phoneTabs(mods []js.Value, a rackphone.Areas, pages int) {
	for len(phone.tabs) < len(mods) {
		i := len(phone.tabs)
		b := phoneButton("", "", func() {
			phone.spot, phone.scroll = rackphone.Spot{Module: i}, 0
			phonePlace()
		})
		phone.strip.Call("insertBefore", b, phone.modelBtn)
		phone.tabs = append(phone.tabs, b)
	}
	cur := phone.spot.Module
	w := a.Tabs.W - phoneTabsLeft - rackphone.ButtonsWidth
	for i, b := range phone.tabs {
		if i >= len(mods) {
			b.Get("style").Set("display", "none")
			continue
		}
		x, tw := rackphone.TabsSpan(i, len(mods), cur, w)
		look := "background:#1b1f24;color:#ccc;"
		if i == cur {
			look = "background:#2a3a4a;color:#fff;border-color:#6af;"
		}
		vis := ""
		if x+tw <= 0 || x >= w {
			vis = "display:none;"
		}
		// A tab part out of the strip is cut at its end.
		x, tw = max(0, x), min(x+tw, w)-max(0, x)
		title := strings.TrimSpace(mods[i].Call("querySelector", ".sect-hdr").Get("textContent").String())
		if i == cur {
			title = rackphone.TabTitle(title, phone.spot.Page, pages)
		}
		if b.Get("textContent").String() != title {
			b.Set("textContent", title)
		}
		b.Get("style").Set("cssText", phoneButtonCSS+look+vis+"left:"+pxStr(phoneTabsLeft+x+2)+";width:"+pxStr(tw-4)+";")
	}
}

// offsetIn is where el's box is in frame f's, before f's transform: both
// boxes as drawn, taken back through f's scale.
func offsetIn(el, f js.Value) (x, y float64) {
	fr, er := f.Call("getBoundingClientRect"), el.Call("getBoundingClientRect")
	s := fr.Get("width").Float() / max(1, f.Get("offsetWidth").Float())
	if s <= 0 {
		s = 1
	}
	return (er.Get("left").Float() - fr.Get("left").Float()) / s, (er.Get("top").Float() - fr.Get("top").Float()) / s
}

func fmtPx(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) + "px" }

// phoneControlSel is what a touch on is a control's, not the module's to
// scroll.
const phoneControlSel = "input,select,button,textarea,canvas,svg,[id$='stack'],.knob"

// phoneSwipeNotSel is what takes a drag across itself: a touch that began
// on one is no swipe.
const phoneSwipeNotSel = "canvas,input,select,textarea"

func phoneTouchStart(_ js.Value, args []js.Value) any {
	if !phone.on {
		return nil
	}
	t := args[0].Get("touches").Index(0)
	phone.touchX, phone.touchY, phone.touchScroll = t.Get("clientX").Float(), t.Get("clientY").Float(), phone.scroll
	target := args[0].Get("target")
	if phone.touchIn = target.Call("closest", rackFrameSel).Truthy(); !phone.touchIn {
		return nil
	}
	phone.touchFree = !target.Call("closest", phoneControlSel).Truthy()
	phone.touchSwipe = !target.Call("closest", phoneSwipeNotSel).Truthy()
	return nil
}

func phoneTouchMove(_ js.Value, args []js.Value) any {
	if !phone.on || !phone.touchIn || !phone.touchFree {
		return nil
	}
	t := args[0].Get("touches").Index(0)
	dx, dy := t.Get("clientX").Float()-phone.touchX, t.Get("clientY").Float()-phone.touchY
	if dy*dy > dx*dx {
		phone.scroll = phone.touchScroll - dy
		phonePlace()
	}
	return nil
}

func phoneTouchEnd(_ js.Value, args []js.Value) any {
	if !phone.on || !phone.touchIn {
		return nil
	}
	t := args[0].Get("changedTouches").Index(0)
	dx, dy := t.Get("clientX").Float()-phone.touchX, t.Get("clientY").Float()-phone.touchY
	if step := rackphone.Swipe(dx, dy); step != 0 && phone.touchSwipe {
		phoneStep(step)
	}
	return nil
}
