//go:build js && wasm && !canvasonly && !hybrid

package attractor

import (
	"html"
	"slices"
	"strconv"
	"strings"
	"syscall/js"
	"unicode/utf8"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/dotmatrix"
)

// The list of a selector's positions (panellistopen_js.go), in the page: rows of the same
// dots as the display it opens from. Only the rows in sight are made, as TUNE may have
// ten thousand stations.

// optionListRow is a line of it, a heading for option -1.
type optionListRow struct {
	option int
	text   string
	count  string
}

// optionList is the list, made once and shown for each selector.
type optionList struct {
	shade, view, inner js.Value
	pick               js.Value // the select it is of, or null while it is shut
	rows               []optionListRow
	chosen, cursor     int // the option in use, and the row the keys are on
	high               float64
	first, last        int // the rows that are made
	typed              string
	typedAt            float64
}

var pageList = optionList{pick: js.Null()}

func panelListUp() bool { return pageList.pick.Truthy() }

// The list's looks, in CSS pixels. optionListDot is the pitch of its dots.
const (
	optionListHigh   = 26
	optionListDot    = 2
	optionListPad    = 14
	optionListEdge   = 8
	optionListWide   = 200
	optionListPlain  = 9 // what a character the dots do not have takes
	optionListTyping = 900
)

// panelListShow opens of, which is pick's.
func panelListShow(pick js.Value, of panelListOptions, finger bool) {
	l := &pageList
	if l.shade.IsUndefined() {
		l.make()
	}
	l.pick, l.chosen, l.rows, l.typed, l.first, l.last = pick, of.chosen, l.rows[:0], "", 0, 0
	wide, under := 0, ""
	for i, label := range of.labels {
		if i < len(of.headings) && of.headings[i] != under {
			under = of.headings[i]
			l.rows = append(l.rows, optionListRow{option: -1, text: strings.ToUpper(under)})
		}
		if i == of.chosen {
			l.cursor = len(l.rows)
		}
		row := optionListRow{option: i}
		row.text, row.count = optionParts(label)
		l.rows = append(l.rows, row)
		w := optionTextWide(row.text)
		if row.count != "" {
			w += 2*optionListPad + optionTextWide(row.count)
		}
		wide = max(wide, w)
	}
	l.high = optionListHigh
	if finger {
		l.high = controlhand.FingerRowHeight
	}
	window := js.Global()
	roomX, roomY := window.Get("innerWidth").Float()-2*optionListEdge, window.Get("innerHeight").Float()-2*optionListEdge
	total := l.high * float64(len(l.rows))
	w, h := min(max(float64(wide+3*optionListPad), optionListWide), roomX), min(total+2, roomY)
	middle := func(at, size string) float64 { return of.near.Get(at).Float() + of.near.Get(size).Float()/2 }
	x := min(max(middle("left", "width")-w/2, optionListEdge), optionListEdge+roomX-w)
	y := min(max(middle("top", "height")-h/2, optionListEdge), optionListEdge+roomY-h)
	px := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) + "px" }
	st := l.view.Get("style")
	for name, v := range map[string]float64{"left": x, "top": y, "width": w, "height": h} {
		st.Set(name, px(v))
	}
	l.inner.Get("style").Set("height", px(total))
	l.inner.Set("innerHTML", "")
	l.shade.Get("style").Set("display", "block")
	l.view.Call("setAttribute", "aria-label", pick.Get("title"))
	l.view.Set("scrollTop", (float64(l.cursor)+0.5)*l.high-h/2)
	l.draw(true)
}

// optionTextWide is how wide s is, in dots where the display's font has it all.
func optionTextWide(s string) int {
	if optionDotted(s) {
		return dotmatrix.Width(utf8.RuneCountInString(s)) * optionListDot
	}
	return optionListPlain * utf8.RuneCountInString(s)
}

// optionDotted reports whether the displays' font has every character of s.
func optionDotted(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r != ' ' && !dotmatrix.Has(r) })
}

// optionText is the markup of s.
func optionText(s string) string {
	if !optionDotted(s) {
		return "<span>" + html.EscapeString(s) + "</span>"
	}
	return dotSVG(s, false, utf8.RuneCountInString(s))
}

// draw makes the rows in sight, if they are others than those made, or whatever is made.
func (l *optionList) draw(anew bool) {
	const beyond = 6 // rows made on either side of what is in sight
	top := l.view.Get("scrollTop").Float()
	first := max(int(top/l.high)-beyond, 0)
	last := min(int((top+l.view.Get("clientHeight").Float())/l.high)+1+beyond, len(l.rows))
	if !anew && first >= l.first && last <= l.last {
		return
	}
	l.first, l.last = max(first-beyond, 0), min(last+beyond, len(l.rows))
	var b strings.Builder
	for i, r := range l.rows[l.first:l.last] {
		i += l.first
		if r.option < 0 {
			b.WriteString(`<div class="optrow opthead" role="presentation"`)
		} else {
			b.WriteString(`<div class="optrow" role="option" aria-selected="` + strconv.FormatBool(r.option == l.chosen) + `"`)
		}
		if i == l.cursor {
			b.WriteString(` data-cursor=""`)
		}
		b.WriteString(` id="optrow-` + strconv.Itoa(i) + `" data-row="` + strconv.Itoa(i) + `" style="top:` + strconv.FormatFloat(float64(i)*l.high, 'f', -1, 64) + `px;height:` + strconv.FormatFloat(l.high, 'f', -1, 64) + `px">` + optionText(r.text))
		if r.count != "" {
			b.WriteString(`<em>` + optionText(r.count) + `</em>`)
		}
		b.WriteString("</div>")
	}
	l.inner.Set("innerHTML", b.String())
	l.view.Call("setAttribute", "aria-activedescendant", "optrow-"+strconv.Itoa(l.cursor))
}

// make builds the list, shut.
func (l *optionList) make() {
	div := func(class string) js.Value {
		d := dom.Doc.Call("createElement", "div")
		d.Set("className", class)
		return d
	}
	l.shade, l.view, l.inner = div("optshade"), div("optlist"), div("optrows")
	l.view.Call("setAttribute", "role", "listbox")
	l.view.Call("appendChild", l.inner)
	l.shade.Call("appendChild", l.view)
	dom.Doc.Get("body").Call("appendChild", l.shade)
	on := func(at js.Value, name string, passive bool, fn func(e js.Value)) {
		at.Call("addEventListener", name, js.FuncOf(func(_ js.Value, a []js.Value) any {
			if panelListUp() {
				fn(a[0])
			}
			return nil
		}), map[string]any{"capture": at.Equal(js.Global()), "passive": passive})
	}
	on(l.view, "scroll", true, func(js.Value) { l.draw(false) })
	on(l.shade, "click", true, func(e js.Value) {
		if touchClosest(e.Get("target"), ".optlist").Truthy() {
			if row := touchClosest(e.Get("target"), ".optrow"); row.Truthy() {
				l.choose(row.Call("getAttribute", "data-row").String())
			}
			return
		}
		l.shut()
	})
	on(l.shade, "wheel", false, func(e js.Value) {
		e.Call("stopPropagation")
		if !touchClosest(e.Get("target"), ".optlist").Truthy() {
			e.Call("preventDefault")
		}
	})
	on(js.Global(), "keydown", false, l.key)
	on(js.Global(), "resize", true, func(js.Value) { l.shut() })
}

func (l *optionList) shut() {
	l.pick = js.Null()
	l.shade.Get("style").Set("display", "none")
	l.inner.Set("innerHTML", "")
}

func (l *optionList) choose(row string) {
	i, err := strconv.Atoi(row)
	if err != nil || l.rows[i].option < 0 {
		return
	}
	pick := l.pick
	l.shut()
	panelListChosen(pick, l.rows[i].option)
}

// key is a key while the list is open: it moves on the options, chooses one or leaves it,
// and a letter goes on to the next that begins as what is typed.
func (l *optionList) key(e js.Value) {
	key := e.Get("key").String()
	if e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool() {
		return
	}
	e.Call("preventDefault")
	e.Call("stopImmediatePropagation")
	page := max(int(l.view.Get("clientHeight").Float()/l.high)-1, 1)
	switch key {
	case "Escape", "Tab":
		l.shut()
		return
	case "Enter":
		l.choose(strconv.Itoa(l.cursor))
		return
	case "ArrowDown":
		l.to(l.cursor+1, 1)
	case "ArrowUp":
		l.to(l.cursor-1, -1)
	case "PageDown":
		l.to(l.cursor+page, 1)
	case "PageUp":
		l.to(l.cursor-page, -1)
	case "Home":
		l.to(0, 1)
	case "End":
		l.to(len(l.rows)-1, -1)
	default:
		if utf8.RuneCountInString(key) != 1 {
			return
		}
		from := l.cursor
		if now := frameClockMs(); now-l.typedAt > optionListTyping {
			l.typed, from = "", l.cursor+1
		}
		l.typed, l.typedAt = l.typed+strings.ToLower(key), frameClockMs()
		begins := func(r optionListRow) bool {
			return r.option >= 0 && strings.HasPrefix(strings.ToLower(r.text), l.typed)
		}
		at := slices.IndexFunc(l.rows[min(from, len(l.rows)):], begins)
		if at >= 0 {
			at += from
		} else {
			at = slices.IndexFunc(l.rows, begins)
		}
		if at >= 0 {
			l.to(at, 1)
		}
	}
}

// to has the keys on row i, or the next option from there by way, and that in sight.
func (l *optionList) to(i, way int) {
	i = min(max(i, 0), len(l.rows)-1)
	for i >= 0 && i < len(l.rows) && l.rows[i].option < 0 {
		i += way
	}
	if i < 0 || i >= len(l.rows) {
		return
	}
	l.cursor = i
	top, sight := l.view.Get("scrollTop").Float(), l.view.Get("clientHeight").Float()
	if at := float64(i) * l.high; at < top {
		l.view.Set("scrollTop", at)
	} else if at+l.high > top+sight {
		l.view.Set("scrollTop", at+l.high-sight)
	}
	l.draw(true)
}

func frameClockMs() float64 { return js.Global().Get("performance").Call("now").Float() }
