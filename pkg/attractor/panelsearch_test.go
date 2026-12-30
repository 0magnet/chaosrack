package attractor

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

func panelSearchTestControl(id, label, module, loc string) racktui.Control {
	return racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id, Label: label, Module: module}, Loc: loc}
}

// A control has its module's name and the manual's text, a knob of another model
// says which, and what has no control of its own is there by its address.
func TestPanelSearchEntries(t *testing.T) {
	r := PanelSearchRack{
		Model: "lorenz",
		Controls: []racktui.Control{
			panelSearchTestControl("lorenz-s", "σ", "visual · model", "1.3.2"),
			panelSearchTestControl("rossler-a", "a", "visual · model", "1.3.2"),
			panelSearchTestControl("scrn", "scrn", "visual", "1.1.2"),
			panelSearchTestControl("mix-a", "spk L keys", "mixer", "17.1.1"),
			panelSearchTestControl("mix-b", "spk R keys", "mixer", "17.1.1"),
		},
		Bays: [][]manual.Module{{
			{Name: "Visual", Range: "1.1", Cells: []manual.Cell{{Loc: "1.1.2", Tip: "Screen — power to this monitor.", Keys: []string{"scrn"}}}},
			{Name: "Visual · Model", Range: "1.3", Cells: []manual.Cell{
				{Loc: "1.3.2", Tip: "Lorenz — σ — one of the numbers.", Keys: []string{"lorenz-s"}},
				{Loc: "1.5.3", Tip: "Unassigned — Lorenz has no control in this position."}}},
		}, {
			{Name: "Mixer", Range: "17.1", Cells: []manual.Cell{{Loc: "17.1.1", Tip: "Pin matrix — what goes where.", Keys: []string{"pins"}}}},
		}},
	}
	got := map[string]panelsearch.Entry{}
	for _, e := range r.Entries() {
		if was, dup := got[e.ID]; dup && was.Kind == e.Kind {
			t.Errorf("%s is there twice", e.ID)
		} else if !dup {
			got[e.ID] = e
		}
	}
	if e := got["lorenz-s"]; e.Owner != "" || e.Module != "Visual · Model" || e.Text == "" {
		t.Errorf("a knob of the model on the panel: %+v", e)
	}
	if e := got["rossler-a"]; e.Owner != "rossler" || e.OwnerLabel == "" {
		t.Errorf("a knob of another model: %+v", e)
	}
	if e := got["chen-hold"]; e.Owner != "chen" || e.Address != "" {
		t.Errorf("a knob of a model that was never on: %+v", e)
	}
	if e := got["rossler-a"]; e.Address != "" {
		t.Errorf("another model's knob has the address of this one's: %+v", e)
	}
	if e := got["scrn"]; e.Label != "Screen" {
		t.Errorf("a control labeled by its id: %+v", e)
	}
	if e := got["mix-a"]; e.Text != "" {
		t.Errorf("a pin says what its whole matrix does: %+v", e)
	}
	if e := got["pins"]; e.Address != "17.1.1" || e.Label != "Pin matrix" {
		t.Errorf("the matrix: %+v", e)
	}
	if e := got["lorenz"]; e.Kind != panelsearch.Model || e.Text == "" {
		t.Errorf("a model: %+v", e)
	}
	for id, e := range got {
		if e.Address == "1.5.3" {
			t.Errorf("%q is an empty place: %+v", id, e)
		}
	}
	if e := got["wander-flow=lorenz"]; e.Kind != panelsearch.Passage || !strings.HasPrefix(e.Text, "Lorenz — ") || e.Label != "Lorenz" {
		t.Errorf("a position: %+v", e)
	}
}

func TestPanelSearchHintLeavesTheNameOut(t *testing.T) {
	for text, want := range map[string]string{
		"Zoom — how near the camera is. It is kept.": "how near the camera is.",
		"Display / speed / knob — how fast.":         "how fast.",
		"No name here. Nor there.":                   "No name here.",
	} {
		if got := PanelSearchHint(panelsearch.Entry{Text: text}); got != want {
			t.Errorf("%q gives %q, want %q", text, got, want)
		}
	}
}
