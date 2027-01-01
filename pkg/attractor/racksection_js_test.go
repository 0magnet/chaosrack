//go:build js && wasm && !canvasonly

package attractor

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

// Every module the panel declares has a bay.
//
// The grouping is a table rather than a class on each element, which is the
// right call — it is a statement about the instrument and belongs beside
// the signal-flow document — but it means a new module can be added and the
// table not updated, and nothing would say so. It would simply appear in
// UTILITY at the bottom of the rack, which is a plausible-looking wrong
// answer. This is the thing that says so.
func TestEveryDeclaredModuleHasABay(t *testing.T) {
	keys := declaredModuleKeys(t)
	if len(keys) < 20 {
		t.Fatalf("only found %d modules in the markup — the parser has stopped matching", len(keys))
	}
	for _, k := range keys {
		if ModuleOf(k) == nil {
			t.Errorf("module %q has no bay; add it to rackModules (see manual/routing.md)", k)
		}
	}
}

// And rackModules names modules that exist. A key that matches nothing is a
// module that was renamed or removed, and the entry left behind is a
// grouping decision about a thing that is not there.
func TestEveryBayNamesAModuleThatExists(t *testing.T) {
	have := map[string]bool{
		// Built at runtime by code of their own rather than declared in the
		// markup: the Mod matrix (buildModMatrix), Custom's Equation editor
		// (buildCustomPanel) and the Mixer (mixModule).
		"mod": true, "equation": true, "mixer": true,
	}
	for _, b := range LayerBays { // layerBaysMount
		have[strings.ToLower(b.View)], have[strings.ToLower(b.Model)] = true, true
	}
	for _, k := range declaredModuleKeys(t) {
		have[k] = true
	}
	pages := modulePages()
	for i := range rackModules {
		m := &rackModules[i]
		if _, built := pages[m.ID]; !built && !have[m.Key()] {
			t.Errorf("rackModules has %q, which nothing builds", m.Key())
		}
	}
}

// Every control of a module the page builds does something.
func TestEveryModuleControlHasItsPart(t *testing.T) {
	pages := modulePages()
	pages[moduleKeys.ID] = synthPage()
	for i := range rackModules {
		m := &rackModules[i]
		p := pages[m.ID]
		if m.ID == "" { // in the markup, and wired there by id
			for _, id := range moduleMarkupIDs(m) {
				if !strings.Contains(controlsBody, `id="`+id+`"`) {
					t.Errorf("%s is not in the panel", id)
				}
			}
			continue
		}
		for d := range m.Controls {
			if d.IsSelect && p.picked[d.ID] == nil || !d.IsSelect && p.turned[d.ID] == nil && synth.Field(d.ID) == nil {
				t.Errorf("%s does nothing: modulePages has no part for it", d.ID)
			}
		}
		for _, s := range m.Switches {
			if p.switched[s.ID] == nil {
				t.Errorf("switch %s does nothing", s.ID)
			}
		}
		for _, b := range m.Presses {
			if p.pressed[b.ID] == nil {
				t.Errorf("press %s does nothing", b.ID)
			}
		}
	}
}

// moduleMarkupIDs are the ids of the screen, the switches and the presses of m.
func moduleMarkupIDs(m *RackModule) (ids []string) {
	if m.Screen.ID != "" && !strings.HasPrefix(m.Screen.ID, "scope") { // the scopes are copied from the first
		ids = append(ids, m.Screen.ID)
	}
	for _, s := range m.Screens {
		ids = append(ids, s.ID)
	}
	for _, s := range m.Switches {
		ids = append(ids, s.ID)
	}
	for _, b := range m.Presses {
		ids = append(ids, b.ID)
	}
	return ids
}

// declaredModuleKeys is every module header in the panel (controlsBody, its
// scope copied for the others), lowercased —
// the same key rack-go derives from the header text.
func declaredModuleKeys(t *testing.T) []string {
	t.Helper()
	re := regexp.MustCompile(`<div class="sect-hdr"[^>]*>([^<]*)</div>`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(withRackScopes(controlsBody), -1) {
		k := strings.ToLower(strings.TrimSpace(html.UnescapeString(m[1])))
		if k != "" {
			out = append(out, k)
		}
	}
	return out
}

// A module in the markup with a screen in it says so, and whether that heads a
// bay. It is said and not looked for because the packer runs on slot counts
// before anything has been laid out, and a module acquiring a canvas should
// move it in the rack only on purpose.
func TestEveryModuleWithAScreenSaysSo(t *testing.T) {
	// Every module starts at a .sect (the scope was once an instrument panel
	// outside them, and its tube was not the Console's screen; it is two
	// modules now, and the first carries its own header and canvas).
	start := regexp.MustCompile(`<div class="sect[" ]`)
	hdr := regexp.MustCompile(`<div class="sect-hdr"[^>]*>([^<]*)</div>`)
	screen := regexp.MustCompile(`<canvas id="([^"]+)"`)
	markup := withRackScopes(controlsBody)
	at := start.FindAllStringIndex(markup, -1)
	if len(at) < 20 {
		t.Fatalf("only found %d modules in the markup — the parser has stopped matching", len(at))
	}
	for i, m := range at {
		end := len(markup)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		body := markup[m[0]:end]
		h := hdr.FindStringSubmatch(body)
		if h == nil {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(html.UnescapeString(h[1])))
		has := ""
		if s := screen.FindStringSubmatch(body); s != nil {
			has = s[1]
		}
		if mod := ModuleOf(k); mod != nil && mod.Screen.ID != has {
			t.Errorf("module %q has screen %q in the markup and %q in rackModules", k, has, mod.Screen.ID)
		}
	}
}
