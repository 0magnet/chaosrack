//go:build js && wasm && !canvasonly

package attractor

import (
	_ "embed" // the page's half
	"encoding/json"
	"slices"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/rackedit"
	"github.com/0magnet/chaosrack/pkg/racklayout"
)

// The rack editor: a press of the right button on the rack, or a long touch on bare
// panel, opens a small window with the whole rack in it, to put them in order, put some away and
// keep the setup by a name. What a setup is, is racksetup.go's.

//go:embed rackeditor.js
var rackEditorSource string

// bayAwayCls marks a bay that is put away: it is on the page and works, unseen.
const bayAwayCls = "bay-away"

// bayAwayShow puts the bay with the opening open away, or back. The addresses go with it.
func bayAwayShow(open js.Value, away bool) {
	u := open.Get("parentNode")
	if u.Get("classList").Call("contains", bayAwayCls).Bool() == away {
		return
	}
	u.Get("classList").Call("toggle", bayAwayCls, away)
	if !away {
		return
	}
	for _, name := range []string{"data-loc", "data-mloc"} {
		els := u.Call("querySelectorAll", "["+name+"]")
		for i := range els.Get("length").Int() {
			els.Index(i).Call("removeAttribute", name)
		}
	}
}

// rackSetupNow is how the rack stands.
func rackSetupNow() RackSetup {
	modules, _ := lsGet(racklayout.LayoutKey)
	if slices.Equal(readRackLayout().Order, rackFactoryOrder) {
		modules = ""
	}
	if bayOrderNow.AsMade() && slices.IsSorted(bayPacked) {
		return RackSetup{Modules: modules}
	}
	return RackSetup{Bays: bayOrderNow.Record(), Modules: modules}
}

// rackSetupPut has the rack stand as s, and keeps that.
func rackSetupPut(s RackSetup) {
	was := rackSetupNow()
	lsSet(BayOrderKey, s.Bays)
	if s.Modules != was.Modules {
		lsSet(racklayout.LayoutKey, s.Modules)
		order := racklayout.Decode(s.Modules).Order
		if len(order) == 0 {
			order = rackFactoryOrder
		}
		rackSetOrder(order)
	}
	relayoutUnits()
	layerBaysReady(layerBaysOn(bayOrderNow))
	layoutRackHandles()
	lastRack.sig = fastDOM().Call("rackSig").String()
}

// rackSetupsKept are the setups with a name.
func rackSetupsKept() RackSetups {
	v, _ := lsGet(RackSetupsKey)
	return RackSetupsRead(v)
}

func rackEditorNow() string {
	var st rackedit.State
	rackSetupNow().Stated(&st, rackSetupsKept())
	n := 0
	for i, open := range unitOpenings() {
		if i >= len(bayOrderNow.Keys) {
			break
		}
		key := bayOrderNow.Keys[i]
		b := rackedit.Bay{Key: key, Title: BayKeyTitle(key), Away: bayOrderNow.Away[key]}
		heads := open.Call("querySelectorAll", ":scope > .sect > .sect-hdr")
		for h := range heads.Get("length").Int() {
			if heads.Index(h).Get("offsetWidth").Float() > 0 {
				b.Modules = append(b.Modules, strings.TrimSpace(heads.Index(h).Get("textContent").String()))
			}
		}
		if len(b.Modules) == 0 {
			continue // every module of it is switched out
		}
		if !b.Away {
			n++
			b.Number = n
		}
		if isCategorySection(baySection(key)) {
			b.Copy = layerBayAway(bayOrderNow)
		}
		st.Bays = append(st.Bays, b)
	}
	out, err := json.Marshal(st)
	if err != nil {
		return "{}"
	}
	return string(out)
}

// rackEditorDo is what a hand does in the editor, and returns how the rack stands then.
func rackEditorDo(what, key, to string) string {
	was, kept := rackSetupNow(), rackSetupsKept()
	s, named := was.Edited(bayOrderNow, kept, what, key, to)
	if record := named.Record(); record != kept.Record() {
		lsSet(RackSetupsKey, record)
	}
	if s != was {
		rackSetupPut(s)
	}
	return rackEditorNow()
}

// rackEditorAsOpened is how the rack stood as the editor was opened.
var rackEditorAsOpened RackSetup

// rackEditorBoot has the rack answer the right button.
func rackEditorBoot() {
	f := rackFrame()
	if !f.Truthy() || js.Global().Get("__rackEditor").Truthy() {
		return
	}
	// js.FuncOf, not dom.FuncOf: they live as long as the page.
	rack := js.ValueOf(map[string]any{
		"frame": f,
		"open": js.FuncOf(func(js.Value, []js.Value) any {
			layerBaysReady(func(string) bool { return true }) // to be seen where they are put away
			rackEditorAsOpened = rackSetupNow()
			return rackEditorNow()
		}),
		"undo": js.FuncOf(func(js.Value, []js.Value) any { rackSetupPut(rackEditorAsOpened); return rackEditorNow() }),
		"do": js.FuncOf(func(_ js.Value, a []js.Value) any {
			return rackEditorDo(a[0].String(), a[1].String(), a[2].String())
		}),
		"bay": js.FuncOf(func(_ js.Value, a []js.Value) any {
			i := slices.Index(bayOrderNow.Keys, a[0].String())
			if opens := unitOpenings(); i >= 0 && i < len(opens) {
				return opens[i].Get("parentNode")
			}
			return js.Null()
		}),
		"keyOf": js.FuncOf(func(_ js.Value, a []js.Value) any {
			for i, open := range unitOpenings() {
				if i < len(bayOrderNow.Keys) && open.Get("parentNode").Call("contains", a[0]).Bool() {
					return bayOrderNow.Keys[i]
				}
			}
			return ""
		}),
		"layers": js.FuncOf(func(js.Value, []js.Value) any {
			inside := ""
			if insides.on {
				inside = insides.model
			}
			out, err := json.Marshal(LayerChoices(run.selectedMode, inside, insides.layer))
			if err != nil {
				return "[]"
			}
			return string(out)
		}),
		"layer":   js.FuncOf(func(_ js.Value, a []js.Value) any { setSelect(InsideLayer, a[0].String()); return nil }),
		"onModel": js.FuncOf(func(_ js.Value, a []js.Value) any { return !interactiveDragTarget(a[0]) }),
		"letGo":   js.FuncOf(func(js.Value, []js.Value) any { dragging, pinching = false, false; return nil }),
		"title":   doc("rack-editor"),
	})
	js.Global().Set("__rackEditor", js.Global().Get("Function").New("rack", rackEditorSource).Invoke(rack))
}
