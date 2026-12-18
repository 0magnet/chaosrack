//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// The reaction strip: while an agent plays the page over the rack link
// (pkg/rackmcp), the person watching can tell it what they think with 👍,
// 👎, "more of this" and a short note, each kept with the audio clock's
// time so the agent can line it up with what it played (reactions_read).
// It sits on the panel's edge facing the scene, as the dock cluster does,
// and shows only while an agent has called in the last reactionsShowFor,
// or always with ?reactions in the page's address.
var _ racklink.PageReactor = inPageRack{}

// The strip's limits.
const (
	reactionsShowFor = 10 * 60 * 1000 // milliseconds after an agent's last call
	reactionsKept    = 500
	reactionNoteMax  = 200
)

var reactionStrip struct {
	bar   js.Value
	note  js.Value
	kept  []racklink.Reaction
	timer js.Value
	hide  js.Func
	built bool
}

// reactionsAgentCalled shows the strip, and hides it again once no agent
// has called for reactionsShowFor.
func reactionsAgentCalled() {
	bar := reactionBar()
	if !bar.Truthy() {
		return
	}
	bar.Get("style").Set("display", "flex")
	reactionPlace(bar)
	if reactionStrip.timer.Truthy() {
		js.Global().Call("clearTimeout", reactionStrip.timer)
	}
	if reactionStrip.hide.IsUndefined() {
		reactionStrip.hide = js.FuncOf(func(js.Value, []js.Value) any {
			if !reactionsForced() {
				reactionStrip.bar.Get("style").Set("display", "none")
			}
			return nil
		})
	}
	reactionStrip.timer = js.Global().Call("setTimeout", reactionStrip.hide, reactionsShowFor)
}

// reactionsForced reports whether the address asks for the strip always.
func reactionsForced() bool {
	loc := js.Global().Get("location")
	return loc.Truthy() && js.Global().Get("URLSearchParams").New(loc.Get("search")).Call("has", "reactions").Bool()
}

// reactionsBoot builds the strip shown when the address asks for it.
func reactionsBoot() {
	if reactionsForced() {
		reactionsAgentCalled()
	}
}

// reactionBar is the strip, built on first use and placed by reactionPlace.
func reactionBar() js.Value {
	if reactionStrip.built {
		return reactionStrip.bar
	}
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return js.Undefined()
	}
	reactionStrip.built = true
	bar := doc.Call("createElement", "div")
	bar.Set("id", "agent-reactions")
	bar.Set("title", "Tell the agent playing this page what you think")
	st := bar.Get("style")
	st.Set("cssText", "display:none;align-items:center;gap:3px;padding:2px 5px;border-radius:5px;"+
		"background:linear-gradient(#18242f,#0c1218);border:1px solid #2a3a4a;box-shadow:0 2px 8px rgba(0,0,0,0.5);"+
		"font:12px sans-serif;color:#cde;z-index:30;opacity:0.85;")
	st.Set("position", "fixed")
	doc.Get("body").Call("appendChild", bar)
	note := doc.Call("createElement", "input")
	note.Set("type", "text")
	note.Set("maxLength", reactionNoteMax)
	note.Set("placeholder", "note")
	note.Set("title", "A short note, sent with the next button or with Enter")
	note.Get("style").Set("cssText", "width:9em;font:12px sans-serif;background:#0a1016;color:#cde;border:1px solid #2a3a4a;border-radius:3px;padding:1px 3px;")
	// The page's keys play the Keys and the Drums; typing a note must not.
	note.Call("addEventListener", "keydown", js.FuncOf(func(_ js.Value, a []js.Value) any {
		e := a[0]
		e.Call("stopPropagation")
		if e.Get("key").String() == "Enter" {
			reactionAdd("note")
		}
		return nil
	}))
	reactionStrip.note = note
	for _, b := range []struct{ kind, label, tip string }{
		{"up", "👍", "I like this"},
		{"down", "👎", "I do not like this"},
		{"more", "more of this", "More of this"},
	} {
		btn := doc.Call("createElement", "button")
		btn.Set("textContent", b.label)
		btn.Set("title", b.tip)
		btn.Set("data-reaction", b.kind)
		btn.Get("style").Set("cssText", "font:12px sans-serif;background:#1c2a36;color:#cde;border:1px solid #2a3a4a;border-radius:3px;padding:1px 5px;cursor:pointer;")
		kind := b.kind
		btn.Call("addEventListener", "click", js.FuncOf(func(js.Value, []js.Value) any {
			reactionAdd(kind)
			return nil
		}))
		bar.Call("appendChild", btn)
	}
	bar.Call("appendChild", note)
	reactionStrip.bar = bar
	return bar
}

// reactionAdd keeps one reaction of kind, with the note written, now.
func reactionAdd(kind string) {
	text := ""
	if n := reactionStrip.note; n.Truthy() {
		text = strings.TrimSpace(n.Get("value").String())
		n.Set("value", "")
	}
	if kind == "note" && text == "" {
		return
	}
	if len(text) > reactionNoteMax {
		text = text[:reactionNoteMax]
	}
	at := -1.0
	if sharedAudioCtx.Truthy() {
		at = sharedAudioCtx.Get("currentTime").Float()
	}
	r := racklink.Reaction{At: at, Wall: int64(js.Global().Get("Date").Call("now").Float()), Kind: kind, Note: text}
	reactionStrip.kept = append(reactionStrip.kept, r)
	if over := len(reactionStrip.kept) - reactionsKept; over > 0 {
		reactionStrip.kept = reactionStrip.kept[over:]
	}
	if bar := reactionStrip.bar; bar.Truthy() && bar.Get("animate").Truthy() {
		// A moment's flash says it was taken.
		bar.Call("animate", js.ValueOf([]any{map[string]any{"opacity": 1}, map[string]any{"opacity": 0.85}}), 400)
	}
}

// Reactions are the reactions at or after audio clock time since.
func (inPageRack) Reactions(since float64) (racklink.Reactions, error) {
	out := racklink.Reactions{Now: -1, Reactions: []racklink.Reaction{}}
	if sharedAudioCtx.Truthy() {
		out.Now = sharedAudioCtx.Get("currentTime").Float()
	}
	for _, r := range reactionStrip.kept {
		if r.At >= since {
			out.Reactions = append(out.Reactions, r)
		}
	}
	return out, nil
}

// reactionPlace puts the strip just above the panel's top left corner when
// the panel is on screen, so it covers none of the scene, and otherwise in
// the page's bottom left corner, beside the panel's toggle.
func reactionPlace(bar js.Value) {
	st := bar.Get("style")
	doc := js.Global().Get("document")
	w, h := js.Global().Get("innerWidth").Float(), js.Global().Get("innerHeight").Float()
	left, bottom := 6.0, 6.0
	if t := doc.Call("getElementById", "panel-toggle"); t.Truthy() {
		if r := t.Call("getBoundingClientRect"); r.Get("width").Float() > 0 {
			left, bottom = r.Get("right").Float()+6, h-r.Get("bottom").Float()
		}
	}
	if shell := doc.Call("getElementById", "panel-shell"); shell.Truthy() {
		r := shell.Call("getBoundingClientRect")
		x, y, rw, rh := r.Get("left").Float(), r.Get("top").Float(), r.Get("width").Float(), r.Get("height").Float()
		if rw > 0 && rh > 0 && x >= 0 && x+rw <= w+1 && y > 30 && y < h {
			left, bottom = x+16, h-y+2
		}
	}
	st.Set("left", strconv.Itoa(int(left))+"px")
	st.Set("bottom", strconv.Itoa(int(bottom))+"px")
}
