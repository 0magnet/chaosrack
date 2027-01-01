//go:build js && wasm && !canvasonly

package attractor

import (
	_ "embed" // the page's half
	"encoding/json"
	"hash/maphash"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"github.com/0magnet/chaosrack/pkg/rackphone"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The search for the panel's controls: the magnifying glass left of DOCK, and the
// fields of the Info window and the manual page. What matches is pkg/panelsearch's.

//go:embed panelsearch.js
var panelSearchSource string

// panelSearch is what the last field opened looks through, and what it found.
var panelSearch = struct {
	index *panelsearch.Index // the panel's controls and the models
	all   *panelsearch.Index // and the rest of the manual
	found []panelsearch.Entry
	// seen is a sum of what the panel said when it was read last.
	seen uint64
	seed maphash.Seed
}{seed: maphash.MakeSeed()}

// panelSearchRow is an entry found as the page's half lists it.
type panelSearchRow struct {
	At      int              `json:"i"`
	Kind    panelsearch.Kind `json:"k"`
	ID      string           `json:"id"`
	Address string           `json:"a,omitempty"`
	Label   string           `json:"l,omitempty"`
	Module  string           `json:"m,omitempty"`
	Hint    string           `json:"h,omitempty"`
	Text    string           `json:"t,omitempty"`
	Owner   string           `json:"o,omitempty"`
	OwnerID string           `json:"ok,omitempty"`
}

// panelSearchAnswer is what comes of picking one: where it is on the panel, or
// what to say in place of going there.
type panelSearchAnswer struct {
	ID      string           `json:"id,omitempty"`
	Address string           `json:"loc,omitempty"`
	Say     string           `json:"say,omitempty"`
	Rows    []panelSearchRow `json:"rows,omitempty"`
}

// panelSearchBoot makes the page's half, which the title bar and the page's own
// dock cluster press.
func panelSearchBoot() js.Value {
	if f := js.Global().Get("__rackSearch"); f.Truthy() {
		return f
	}
	// js.FuncOf, not dom.FuncOf: it lives as long as the page.
	rack := js.ValueOf(map[string]any{
		"title": doc("dock-search"),
		"read":  js.FuncOf(func(js.Value, []js.Value) any { panelSearchRead(); return nil }),
		"find": js.FuncOf(func(_ js.Value, a []js.Value) any {
			return panelSearchFind(a[0].String(), a[1].Int(), a[2].Bool())
		}),
		"pick": js.FuncOf(func(_ js.Value, a []js.Value) any { return panelSearchPick(a[0].Int()) }),
		"covered": js.FuncOf(func(js.Value, []js.Value) any {
			return splitFrac > -1+splitEpsilon && !dom.Body.Get("classList").Call("contains", "panel-raised").Bool()
		}),
		"phone": js.FuncOf(func(_ js.Value, a []js.Value) any { return phoneShow(a[0]) }),
	})
	f := js.Global().Get("Function").New("rack", panelSearchSource).Invoke(rack)
	js.Global().Set("__rackSearch", f)
	return f
}

// panelSearchDockWire gives the page's own dock cluster its glass.
func panelSearchDockWire() {
	find := panelSearchBoot()
	if b := dom.Doc.Call("getElementById", "dock-search"); b.Truthy() {
		b.Set("innerHTML", find.Get("glass"))
		dom.On(b, "click", func(js.Value, []js.Value) any {
			find.Call("toggle", b)
			return nil
		})
	}
}

// panelSearchRead reads the panel as it is now, with the addresses it has now.
func panelSearchRead() {
	ctls, places := panelSearchControls()
	bays := make([]string, fastDOM().Call("bays").Length())
	for i := range bays {
		bays[i] = fastDOM().Call("bayManual", i+1).String()
	}
	model := grid.panelMode()
	seen := maphash.String(panelSearch.seed, model+"\n"+strings.Join(bays, "\n")+places)
	if panelSearch.index != nil && seen == panelSearch.seen {
		return
	}
	r := PanelSearchRack{Controls: ctls, Bays: make([][]manual.Module, len(bays)), Model: model}
	for i, b := range bays {
		if json.Unmarshal([]byte(b), &r.Bays[i]) != nil {
			r.Bays[i] = nil
		}
	}
	panelSearch.seen, panelSearch.all = seen, panelsearch.IndexNew(r.Entries())
	panelSearch.index = panelSearch.all.Before(panelsearch.Passage)
}

// panelSearchControls are the page's controls and their addresses, without the
// values, which take longest to read, and in said what the page said of them.
func panelSearchControls() (ctls []racktui.Control, said string) {
	scenePanel.settle()
	reg := rackControls()
	switches := make([][2]any, len(reg))
	ctls = make([]racktui.Control, len(reg))
	for i, in := range reg {
		switches[i], ctls[i].ControlInfo = [2]any{in.ID, in.IsSwitch}, in
	}
	asked := panelSearchJSON(switches)
	said = panelSearchBoot().Call("places", asked).String()
	var places []string
	if json.Unmarshal([]byte(said), &places) == nil && len(places) == len(ctls) {
		for i := range ctls {
			ctls[i].Loc = places[i]
		}
	}
	return ctls, asked + said
}

// panelSearchFind is at most limit entries with every word of query, as JSON, of
// the manual's own too with whole.
func panelSearchFind(query string, limit int, whole bool) string {
	if panelSearch.index == nil {
		panelSearchRead()
	}
	index := panelSearch.index
	if whole {
		index = panelSearch.all
	}
	return panelSearchRows(index.Find(query, limit), whole)
}

// panelSearchRows keeps found, for panelSearchPick, and lists it.
func panelSearchRows(found []panelsearch.Entry, whole bool) string {
	panelSearch.found = found
	return panelSearchJSON(panelSearchRowsOf(found, whole))
}

func panelSearchRowsOf(found []panelsearch.Entry, whole bool) []panelSearchRow {
	rows := make([]panelSearchRow, 0, len(found))
	for i, e := range found {
		r := panelSearchRow{At: i, Kind: e.Kind, ID: e.ID, Address: e.Address, Label: e.Label, Module: e.Module,
			Hint: PanelSearchHint(e), Owner: e.OwnerLabel, OwnerID: e.Owner}
		if whole && e.Kind != panelsearch.Model { // a model has pages of it
			r.Text = e.Text
		}
		rows = append(rows, r)
	}
	return rows
}

func panelSearchJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

// panelSearchPick is what the page's half is to do for entry i of those found last.
// A model is put on the rack here.
func panelSearchPick(i int) string {
	if i < 0 || i >= len(panelSearch.found) {
		return "{}"
	}
	e := panelSearch.found[i]
	if e.Kind == panelsearch.Control && e.Owner == "" {
		if at := bankPaging.show(e.ID); at != "" {
			e.Address = at
		}
	}
	switch {
	case e.Kind == panelsearch.Model:
		if err := (inPageRack{}).Set("mode-select", e.ID); err != nil {
			return panelSearchJSON(panelSearchAnswer{Say: err.Error()})
		}
		return "{}"
	case e.Owner != "":
		say := PanelSearchOwnerSays(e)
		panelSearch.found = []panelsearch.Entry{PanelSearchOwner(e)}
		return panelSearchJSON(panelSearchAnswer{Say: say, Rows: panelSearchRowsOf(panelSearch.found, false)})
	case e.Address == "":
		say := PanelSearchAwaySays(e)
		if bayOrderNow.Shown() < len(bayOrderNow.Keys) {
			say += " A bay is put away: the right button on the rack opens the editor that has it back."
		}
		return panelSearchJSON(panelSearchAnswer{Say: say})
	}
	a := panelSearchAnswer{Address: e.Address}
	if e.Kind == panelsearch.Control {
		a.ID = e.ID
	}
	return panelSearchJSON(a)
}

// phoneShow brings el, in the rack, onto a phone's screen, and reports whether the
// rack is laid out for one.
func phoneShow(el js.Value) bool {
	if !phone.on {
		return false
	}
	a := rackphone.AreasOf(winW(), winH(), !phone.modelHidden)
	for i, m := range phoneModules() {
		if !m.Call("contains", el).Bool() {
			continue
		}
		x, y := offsetIn(el, m)
		k := m.Call("getBoundingClientRect").Get("width").Float() / max(1, m.Get("offsetWidth").Float())
		r := el.Call("getBoundingClientRect")
		w, h := r.Get("width").Float()/k, r.Get("height").Float()/k
		pages := phonePagesOf(m, a.Module.W)
		phone.spot = rackphone.Spot{Module: i, Page: pages.PageAt(x + w/2)}
		phone.scroll = (y+h/2)*pages.Scale - a.Module.H/2
		phonePlace()
		return true
	}
	return true
}
