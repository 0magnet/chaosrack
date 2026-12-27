package rackmcp

import (
	"fmt"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// modelsListed is models_list's models: their names, and each one's group.
func modelsListed(t *testing.T, cs *mcp.ClientSession) (names []string, group map[string]string, chosen string) {
	t.Helper()
	ml := structured(t, call(t, cs, "models_list", nil))
	group = map[string]string{}
	for _, m := range ml["models"].([]any) {
		mm := m.(map[string]any)
		name := fmt.Sprint(mm["name"])
		names = append(names, name)
		group[name] = fmt.Sprint(mm["group"])
	}
	return names, group, fmt.Sprint(ml["chosen"])
}

// modelsChosen chooses each model with model_set and checks what it answers.
func modelsChosen(t *testing.T, cs *mcp.ClientSession, models ...string) {
	t.Helper()
	for _, m := range models {
		if v := structured(t, call(t, cs, "model_set", map[string]any{"model": m}))["model"]; v != m {
			t.Errorf("model_set %s answered %v", m, v)
		}
	}
}

// Every model is listed, in the catalog's order with its group, and chosen:
// the Scope's, the Audio's, and a Sprott system the model bay's selector
// does not hold.
func TestEveryModelIsListedAndChosen(t *testing.T) {
	cs, _ := connect(t)
	names, group, _ := modelsListed(t, cs)
	if want := attractor.CatalogKeys(); !slices.Equal(names, want) {
		t.Fatalf("models_list lists %d models, want the catalog's %d:\n%v", len(names), len(want), names)
	}
	for name, g := range map[string]string{"lorenz": "Attractors", "sprottq": "Attractors", "lissajou": "Scope", "takens": "Embeddings", "waterfall": "Audio", "video": "Video", "ruttetra": "Video"} {
		if group[name] != g {
			t.Errorf("%s is in group %q, want %q", name, group[name], g)
		}
	}
	modelsChosen(t, cs, "sprottq", "lissajou", "sprottq", "sprotta", "pong", "waterfall")
	if _, _, chosen := modelsListed(t, cs); chosen != "waterfall" {
		t.Errorf("models_list says %s is chosen, want waterfall", chosen)
	}
	if res := call(t, cs, "model_set", map[string]any{"model": "nosuchmodel"}); !res.IsError {
		t.Error("a model the rack does not have was chosen")
	}
}

// familyPage is a page whose bay selector holds one of a family's members,
// the one chosen last, the rest being the family's selector's, as the
// page's panel has them.
type familyPage struct {
	playPage
	fam string
}

var sprottMembers = []string{"sprotta", "sprottb", "sprottc", "sprottd"}

func (f *familyPage) Controls() ([]racktui.Control, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []racktui.Control{
		{ControlInfo: controlspec.ControlInfo{ID: "bay-1-sel-all", IsSelect: true}, Options: []string{"", "lorenz", f.fam, "lissajou"}, Value: f.model},
		{ControlInfo: controlspec.ControlInfo{ID: "fam-sprott", IsSelect: true}, Options: sprottMembers, Value: f.fam},
	}, nil
}

func (f *familyPage) Set(id, v string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch id {
	case "bay-1-sel-all":
		f.model = v
	case "fam-sprott":
		if f.model == f.fam {
			f.model = v
		}
		f.fam = v
	default:
		return fmt.Errorf("the rack has no control %q", id)
	}
	return nil
}

func TestEveryModelIsListedAndChosenOnAPage(t *testing.T) {
	page := &familyPage{playPage: playPage{oldPage: oldPage{model: "lorenz"}}, fam: "sprotta"}
	cs := connectPage(t, page)
	names, group, chosen := modelsListed(t, cs)
	want := append(append([]string{"lorenz"}, sprottMembers...), "lissajou")
	if !slices.Equal(names, want) || chosen != "lorenz" {
		t.Fatalf("models_list lists %v with %s chosen, want %v with lorenz", names, chosen, want)
	}
	if group["sprottc"] != "Attractors" || group["lissajou"] != "Scope" {
		t.Errorf("the groups are %v", group)
	}
	modelsChosen(t, cs, "sprottc", "lissajou", "sprotta", "lorenz", "sprottd")
	if page.model != "sprottd" || page.fam != "sprottd" {
		t.Errorf("sprottd left the page on %s and its family on %s", page.model, page.fam)
	}
}
