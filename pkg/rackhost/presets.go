package rackhost

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/preset"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The Presets module, its patch memories and Reset All: views kept as links, as
// presets_js.go and patchbay_js.go of pkg/attractor keep them, in the rack's store.

const (
	presetName   = "preset-name"
	presetSaved  = "preset-list"
	presetSave   = "preset-save"
	presetRecall = "preset-recall"
	presetDelete = "preset-del"
	patchStore   = "patch-sto"
	patchSlot    = "patch-slot-" // and its number, from 1
	resetAllKey  = "reset-all-btn"
	presetNone   = "— none saved —"
)

// presetKeys begin the titles of the parts the catalog has no marks on.
var presetKeys = map[string]string{
	presetSave:   "Save the current view under the name",
	presetRecall: "Recall the selected preset",
	presetDelete: "Delete the selected preset",
	patchStore:   "Store mode — press STO",
	resetAllKey:  "Reset parameters, colors, view pose",
	stillKey:     "Still — saves a PNG",
}

// presetDeck is the module's state.
type presetDeck struct {
	storing bool // STO is lit: the next number stores
	slots   [preset.BankSlots]int
}

// presetParts finds the module's parts on the panel, and Reset All's and STILL's.
// Called once, from New.
func (r *Rack) presetParts() {
	for id, title := range presetKeys {
		r.itemMark(r.itemNamed(title), "btn "+id)
	}
	for i := range r.views.slots {
		n := strconv.Itoa(i + 1)
		r.views.slots[i] = r.itemNamed("Patch memory " + n + " ")
		r.itemMark(r.views.slots[i], "btn "+patchSlot+n)
	}
	if at := r.itemNamed("Preset name — "); at >= 0 {
		r.addControl(racktui.Control{Loc: r.itemPlace(at), ControlInfo: controlspec.ControlInfo{ID: presetName, Label: "name", IsText: true, Module: "presets"}})
		r.itemControl(at, presetName)
	}
	if at := r.itemNamed("Presets saved in this browser"); at >= 0 {
		r.addControl(racktui.Control{Loc: r.itemPlace(at), ControlInfo: controlspec.ControlInfo{ID: presetSaved, Label: "saved", IsSelect: true, Module: "presets"}})
		r.itemControl(at, presetSaved)
	}
}

// itemControl has control id stand where item at is.
func (r *Rack) itemControl(at int, id string) {
	it := r.pic.Items[at]
	r.controlPlace(id, [4]float64{it.X, it.Y, it.W, it.H})
}

// keepLoad is what the store has under key, or "".
func (r *Rack) keepLoad(key string) string {
	v, _ := r.looksStore().Load(key)
	return v
}

// viewPresetsShow puts the presets saved on the list, with name chosen if it is there, and
// lights the memories that hold a patch. Called with r.mu held.
func (r *Rack) viewPresetsShow(name string) {
	i, ok := r.byID[presetSaved]
	if !ok {
		return
	}
	c := &r.ctls[i]
	saved := preset.Decode(r.keepLoad(preset.StoreKey))
	c.Options, c.Value = make([]string, 0, len(saved)), ""
	for _, p := range saved {
		c.Options = append(c.Options, p.Name)
	}
	c.Labels = c.Options
	if len(saved) > 0 {
		c.Value = saved[0].Name
	}
	if _, found := saved.Find(name); found {
		c.Value = name
	}
	r.presetText(presetSaved)
	r.patchesShow()
}

// presetText writes control id's value where it stands.
func (r *Rack) presetText(id string) {
	title := map[string]string{presetName: "Preset name — ", presetSaved: "Presets saved in this browser"}[id]
	at := r.itemNamed(title)
	if at < 0 {
		return
	}
	text := r.value(id)
	if text == "" && id == presetSaved {
		text = presetNone
	}
	if text == "" && r.fieldHintShow(at) {
		return
	}
	it := *r.pic.Items[at]
	ink := fieldInk
	it.Ink, it.FontFace, it.FontSize, it.Text = &ink, "chakra", 9.6, " "+text
	r.setItem(at, &it)
}

// patchesShow colors STO and the numbers as panel.css .pslot has them.
func (r *Rack) patchesShow() {
	bank := preset.BankDecode(r.keepLoad(preset.BankKey))
	look := func(at, ink, border int) {
		if at < 0 {
			return
		}
		it := *r.pic.Items[at]
		it.Ink, it.Border = &ink, &border
		r.setItem(at, &it)
	}
	for i, at := range r.views.slots {
		if bank[i] != "" {
			look(at, 0xffd23c, 0x887744)
		} else {
			look(at, 0x99aabb, 0x555555)
		}
	}
	if at := r.itemNamed(presetKeys[patchStore]); r.views.storing {
		look(at, 0xff6666, 0xff6666)
	} else {
		look(at, 0x99aabb, 0x555555)
	}
}

// viewPresetPress is one of those buttons pressed, and reports whether id is one. What
// takes the rack's locks itself is left to pressed. Called with r.mu held.
func (r *Rack) viewPresetPress(id string) bool {
	switch id {
	case resetAllKey:
		r.pressed = r.ResetAll
	case stillKey:
		r.still.wanted = true
	case patchStore:
		r.views.storing = !r.views.storing
		r.patchesShow()
	case presetSave:
		r.pressed = r.viewPresetKeep
	case presetRecall:
		p, ok := preset.Decode(r.keepLoad(preset.StoreKey)).Find(r.value(presetSaved))
		if !ok {
			return true
		}
		r.pressed = func() error {
			if err := r.viewRecall(p.State); err != nil {
				return err
			}
			return r.Set(presetName, p.Name)
		}
	case presetDelete:
		saved := preset.Decode(r.keepLoad(preset.StoreKey))
		r.looksStore().Save(preset.StoreKey, saved.Delete(r.value(presetSaved)).Encode())
		r.viewPresetsShow("")
	default:
		n, ok := strings.CutPrefix(id, patchSlot)
		i, err := strconv.Atoi(n)
		if !ok || err != nil || i < 1 || i > preset.BankSlots {
			return false
		}
		r.patchPress(i - 1)
	}
	return true
}

// viewPresetKeep is SAVE: the view under NAME, or the model's name with none.
func (r *Rack) viewPresetKeep() error {
	view := r.LinkNow()
	r.mu.Lock()
	defer r.mu.Unlock()
	name := preset.CleanName(r.value(presetName))
	if name == "" {
		name = r.model()
	}
	saved := preset.Decode(r.keepLoad(preset.StoreKey)).Put(name, view)
	r.looksStore().Save(preset.StoreKey, saved.Encode())
	r.viewPresetsShow(name)
	return r.set(presetName, name)
}

// patchPress is memory i pressed: with STO lit it takes the rack as it is, and
// otherwise the rack is set as it has it. Called with r.mu held.
func (r *Rack) patchPress(i int) {
	if !r.views.storing {
		view := preset.BankDecode(r.keepLoad(preset.BankKey))[i]
		r.pressed = func() error { return r.viewRecall(view) }
		return
	}
	r.pressed = func() error {
		view := r.LinkNow()
		r.mu.Lock()
		defer r.mu.Unlock()
		bank := preset.BankDecode(r.keepLoad(preset.BankKey))
		bank[i] = view
		r.looksStore().Save(preset.BankKey, bank.Encode())
		r.views.storing = false
		r.patchesShow()
		return nil
	}
}

// viewRecall sets the rack as view has it, with all else put back first. One of a model
// there is not here changes nothing.
func (r *Rack) viewRecall(view string) error {
	if view == "" {
		return nil
	}
	view = attractor.LinkMigrate(view)
	if gone, refused := attractor.RecallRefused(view); refused {
		return fmt.Errorf("that patch was saved for %q, which is not here: nothing was changed", gone)
	}
	if err := r.ResetAll(); err != nil {
		return err
	}
	_, _, _, err := r.LinkLoad(view, false)
	return err
}

// ResetAll puts everything back but the model on show, as Reset All does on the page
// (resetAll in pkg/attractor's main.go).
func (r *Rack) ResetAll() error {
	r.mu.Lock()
	model, shown := r.model(), r.value(controlspec.ModelOnID) != "0"
	r.mu.Unlock()
	if model != "" {
		if _, _, _, err := r.linkLoad(model, false, linkWhole); err != nil {
			return err
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.videoIn.inside.opened = attractor.InsideOpened{}
	dials := map[string]bool{r.selector: true, "gradient-source": true, "gradient-colors": true}
	for _, i := range r.familyDials() {
		dials[r.ctls[i].ID] = true
	}
	var errs []error
	for i := range r.ctls {
		c := &r.ctls[i]
		if c.IsSelect && !slices.Contains(c.Options, defaultOf(c)) {
			continue // BIF's constants, before a diagram is drawn
		}
		if c.IsSwitch || c.IsText || dials[c.ID] || !resetWithAll(c.ID) || linkSame(c.Value, defaultOf(c)) {
			continue
		}
		errs = append(errs, r.set(c.ID, defaultOf(c)))
	}
	for _, s := range attractor.ResetSwitches() {
		want := map[bool]string{true: "1", false: "0"}[s.On]
		if _, ok := r.byID[s.ID]; ok && r.value(s.ID) != want {
			errs = append(errs, r.set(s.ID, want))
		}
	}
	for _, s := range [][2]string{{"pause-sw", "0"}, {"show-info", "0"}} {
		if _, ok := r.byID[s[0]]; ok && r.value(s[0]) != s[1] {
			errs = append(errs, r.set(s[0], s[1]))
		}
	}
	if _, ok := r.byID[controlspec.ModelOnID]; ok && !shown {
		errs = append(errs, r.set(controlspec.ModelOnID, "0"))
	}
	r.frameAnew()
	return errors.Join(errs...)
}

// resetWithAll reports whether Reset All puts knob or selector id back by itself: the
// pins, the colors and the pose are the link's to put back.
func resetWithAll(id string) bool {
	return !attractor.ResetAllKeeps(id) && id != presetSaved && !strings.HasPrefix(id, "mix-") &&
		!strings.HasPrefix(id, "ck-color-") && !strings.HasPrefix(id, "view-") && !strings.HasPrefix(id, "bay-visual-")
}
