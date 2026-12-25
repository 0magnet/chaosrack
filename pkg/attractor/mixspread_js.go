//go:build js && wasm && !canvasonly

package attractor

import (
	"html"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// SPREAD on the page (mixspread.go): each of the Keys' voices has a gain to
// each of four buses, and a bus goes to its row at the Keys' pin there, in
// place of the Keys whole.

// mixSpread is the dealing: whether it is on, and its buses.
var mixSpread struct {
	on   bool
	bus  [keysynth.SpreadChannels]js.Value
	send [keysynth.SpreadChannels]js.Value
}

// mixSpreadRow is the row bus c goes to.
func mixSpreadRow(c int) int { return mixRackL + c }

// mixSpreadBuild makes the buses on ctx, once.
func mixSpreadBuild(ctx js.Value) {
	if mixSpread.bus[0].Truthy() || !mixOut.ctx.Truthy() {
		return
	}
	for c := range mixSpread.bus {
		bus, send := ctx.Call("createGain"), ctx.Call("createGain")
		send.Get("gain").Set("value", 0)
		bus.Call("connect", send)
		row := mixSpreadRow(c)
		dst := mixOut.ret
		if mixModRow(row) {
			dst = mixOut.mret
		}
		send.Call("connect", dst, 0, row%2)
		mixWholeSpread(c, send)
		mixSpread.bus[c], mixSpread.send[c] = bus, send
	}
	mixOutSync()
	keys.updateRouting()
}

// mixSpreadSync puts the Keys' pins on the buses while SPREAD is on, and off
// the rows the buses feed.
func mixSpreadSync() {
	ky := mixSrcIndex("ky")
	for c, send := range mixSpread.send {
		if !send.Truthy() {
			continue
		}
		row, whole, dealt := mixSpreadRow(c), mixer.pin[mixSpreadRow(c)][ky], float32(0)
		if mixSpread.on {
			whole, dealt = 0, whole
		}
		gainSet(send, float64(dealt))
		if g := mixOut.send[row][ky]; g.Truthy() {
			gainSet(g, float64(whole))
		}
	}
}

// mixSpreadSet turns SPREAD on or off, and the pins that go with it.
func mixSpreadSet(on bool) {
	if on == mixSpread.on {
		return
	}
	mixSpread.on = on
	if on && keys.ctx.Truthy() {
		mixSpreadBuild(keys.ctx)
		keys.deal(keys.ctx, keys.ctx.Get("currentTime").Float())
	}
	for _, p := range MixSpreadPins(on) {
		for row, key := range mixRowKeys {
			if key == p.Row {
				mixer.pin[row][mixSrcIndex(p.Source)] = p.Gain
			}
		}
	}
	mixApply()
	if aud.tuned != "" {
		mixSpreadHearsRadio()
	}
	// The link is left to the sync a changed control asks for: written now,
	// while a link is being read, it would hold the half that was.
	mixShowSelected()
}

// deal deals the notes down at audio time t across the buses
// (keysynth.SpreadDeal).
func (k *keyboard) deal(ctx js.Value, t float64) {
	if !mixSpread.on || !mixSpread.bus[0].Truthy() {
		return
	}
	var down []*keyVoice
	var midis []int
	for _, v := range k.notes {
		if v.start <= t && v.relAt > t {
			down = append(down, v)
			midis = append(midis, v.midi)
		}
	}
	for i, c := range keysynth.SpreadDeal(midis) {
		down[i].dealTo(ctx, c, t)
	}
}

// dealTo has the voice on bus c from audio time t.
func (v *keyVoice) dealTo(ctx js.Value, c int, t float64) {
	fresh := !v.dealt[0].Truthy()
	if fresh {
		for i := range v.dealt {
			g := ctx.Call("createGain")
			g.Get("gain").Set("value", 0)
			v.out.Call("connect", g)
			g.Call("connect", mixSpread.bus[i])
			v.dealt[i] = g
		}
	}
	for i, g := range v.dealt {
		to := 0
		if i == c {
			to = 1
		}
		if fresh {
			g.Get("gain").Call("setValueAtTime", to, t) // a new voice starts where it belongs
			continue
		}
		g.Get("gain").Call("setTargetAtTime", to, t, keysynth.SpreadGlide)
	}
}

// mixSpreadCell is SPREAD's knob, beside the matrix.
func mixSpreadCell() js.Value {
	c := dom.Doc.Call("createElement", "span")
	c.Set("className", "pcell axcol vmcell")
	c.Call("setAttribute", "data-doc", MixSpreadID)
	c.Set("title", doc(MixSpreadID))
	options := ""
	for i, name := range MixSpreadNames {
		v := strconv.Itoa(i)
		options += `<option value="` + v + `" title="` + html.EscapeString(doc(MixSpreadID+"="+v)) + `">` + name + `</option>`
	}
	c.Set("innerHTML", `<span class="punit-top"><span class="plabel">spread</span></span>`+
		`<span class="grp vmbay" id="`+MixSpreadID+`-stack"></span>`+
		`<button class="rst" id="rst-`+MixSpreadID+`" title="`+html.EscapeString(docf("reset", "label", "spread"))+`">&#8634;</button>`+
		`<select id="`+MixSpreadID+`" style="display:none">`+options+`</select>`)
	return c
}

// adoptMixSpread makes SPREAD's cell, now in the page, a control.
func adoptMixSpread() {
	sel := dom.Doc.Call("getElementById", MixSpreadID)
	stack := dom.Doc.Call("getElementById", MixSpreadID+"-stack")
	if !sel.Truthy() || !stack.Truthy() {
		return
	}
	stack.Call("appendChild", singleSelectorKnob(sel, MixSpreadNames))
	adoptDescControl(ControlDesc{
		ID: MixSpreadID, Label: "spread", IsSelect: true, SelectDef: "0", PermaKey: MixSpreadKey, ResetID: "rst-" + MixSpreadID,
		SelectApply: func(v string) { mixSpreadSet(v == "1") },
	})
}

// mixSpreadHearsRadio puts the capture back on RACK for a station played while
// SPREAD is on, which took it off, or the models would not hear the station.
// The Keys come along whole with it, as the capture hears all that plays.
func mixSpreadHearsRadio() {
	l, r := &mixer.pin[mixRackL][mixSrcIndex("cl")], &mixer.pin[mixRackR][mixSrcIndex("cr")]
	if !mixSpread.on || *l != 0 || *r != 0 {
		return
	}
	*l, *r = 1, 1
	mixApply()
	mixShowSelected()
}
