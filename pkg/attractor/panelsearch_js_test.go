//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/panelsearch"
)

// The page's half is told where to go, or what stands in the way, and is given the
// model to put on in place of a knob that model has.
func TestPanelSearchPick(t *testing.T) {
	entries := []panelsearch.Entry{
		{Address: "2.4.3", ID: "camera-zoom", Label: "Zoom", Module: "View", Text: "Zoom — how near the model is."},
		{Address: "17.1.1", Label: "Pins"},
		{ID: "chen-a", Label: "a", Module: "visual", Owner: "chen", OwnerLabel: "Chen"},
		{ID: "lost", Label: "Lost"},
		{Kind: panelsearch.Model, ID: "zoomer", Label: "Zoomer"},
		{Kind: panelsearch.Passage, Address: "2.4.3", ID: "p.zooming", Label: "Zooming", Text: "Zooming in."},
	}
	old := panelSearch
	defer func() { panelSearch = old }()
	panelSearch.all = panelsearch.IndexNew(entries)
	panelSearch.index = panelSearch.all.Before(panelsearch.Passage)
	for _, c := range []struct {
		query     string
		whole     bool
		rows      int
		id, loc   string
		say, next string
	}{
		{query: "zoom", rows: 2, id: "camera-zoom", loc: "2.4.3"},
		{query: "zoom", whole: true, rows: 3, id: "camera-zoom", loc: "2.4.3"},
		{query: "zooming", whole: true, rows: 1, loc: "2.4.3"},
		{query: "pins", rows: 1, loc: "17.1.1"},
		{query: "chen-a", rows: 1, say: "Chen", next: "chen"},
		{query: "lost", rows: 1, say: "no place"},
	} {
		var rows []panelSearchRow
		if err := json.Unmarshal([]byte(panelSearchFind(c.query, 8, c.whole)), &rows); err != nil || len(rows) != c.rows {
			t.Errorf("%s: %d rows, %v", c.query, len(rows), err)
			continue
		}
		var a panelSearchAnswer
		if err := json.Unmarshal([]byte(panelSearchPick(0)), &a); err != nil {
			t.Fatal(err)
		}
		if a.ID != c.id || a.Address != c.loc || !strings.Contains(a.Say, c.say) || (a.Say == "") != (c.say == "") {
			t.Errorf("%s: %+v", c.query, a)
		}
		if c.next != "" && (len(a.Rows) != 1 || a.Rows[0].ID != c.next || panelSearch.found[0].Kind != panelsearch.Model) {
			t.Errorf("%s: then %+v", c.query, a.Rows)
		}
	}
	if panelSearchPick(99) != "{}" {
		t.Error("a row that is not there was picked")
	}
}

// The page's half is a script the browser takes.
func TestPanelSearchSourceParses(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Error(r)
		}
	}()
	js.Global().Get("Function").New("rack", panelSearchSource)
}
