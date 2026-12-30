package rackhost

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/preset"
)

// The synth presets a person saves, as the page keeps them
// (synthpresets_js.go): on PRST after the built-in ones, with the name
// field, SAVE and DEL in its cell.

// The cell's controls.
const (
	synthPresetSelector = "syn-preset"
	synthPresetField    = "syn-name"
	synthPresetSaveID   = "syn-save"
	synthPresetDeleteID = "syn-del"
)

// Store keeps what a person saves between runs, by key: the browser's
// localStorage for the rack in a page, a file for the one in a window.
type Store interface {
	// Load is the value kept under key, false where there is none.
	Load(key string) (string, bool)
	// Save keeps value under key.
	Save(key, value string)
}

// StoreSet gives the rack its store, and puts the presets in it on PRST.
// Without one a preset saved lasts as long as the rack.
func (r *Rack) StoreSet(s Store) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store = s
	raw, _ := s.Load(keysynth.UserPresetsKey)
	r.synthPresets = preset.Decode(raw)
	r.synthPresetsShow()
	r.viewPresetsShow("")
	r.standRestore()
	r.looks.ready, r.room.ready = false, false // what they keep is read when next wanted
}

// synthPresetsShow puts the presets saved on PRST, after the built-in ones.
// Called with r.mu held, as the rest here are.
func (r *Rack) synthPresetsShow() {
	i, ok := r.byID[synthPresetSelector]
	if !ok {
		return
	}
	c := &r.ctls[i]
	n := min(len(keysynth.Presets), len(c.Options), len(c.Labels))
	c.Options, c.Labels = slices.Clone(c.Options[:n]), slices.Clone(c.Labels[:n])
	for _, p := range r.synthPresets {
		c.Options = append(c.Options, keysynth.UserPresetOption(p.Name))
		c.Labels = append(c.Labels, p.Name)
	}
}

// synthPresetsKeep takes ps as the presets saved, into the store, and turns
// PRST to option without moving a knob.
func (r *Rack) synthPresetsKeep(ps preset.List, option string) bool {
	r.synthPresets = ps
	if r.store != nil {
		r.store.Save(keysynth.UserPresetsKey, ps.Encode())
	}
	r.synthPresetsShow()
	return r.synthPresetTurn(option) == nil
}

// synthPresetTurn turns PRST to option and moves no knob.
func (r *Rack) synthPresetTurn(option string) error {
	r.synthPresetQuiet = true
	defer func() { r.synthPresetQuiet = false }()
	return r.set(synthPresetSelector, option)
}

// synthPresetSave saves the bay under the name in the field.
func (r *Rack) synthPresetSave() bool {
	name := keysynth.UserPresetSaveName(r.value(synthPresetField), r.value(synthPresetSelector), r.synthPresets)
	var ids []string
	for i := range r.ctls {
		if id := r.ctls[i].ID; id != synthPresetField {
			ids = append(ids, id)
		}
	}
	if err := r.set(synthPresetField, ""); err != nil {
		return false
	}
	return r.synthPresetsKeep(r.synthPresets.Put(name, keysynth.UserPresetState(ids, r.value)), keysynth.UserPresetOption(name))
}

// synthPresetDelete deletes the saved preset PRST is on.
func (r *Rack) synthPresetDelete() bool {
	name, ok := keysynth.UserPresetName(r.value(synthPresetSelector))
	return ok && r.synthPresetsKeep(r.synthPresets.Delete(name), keysynth.Presets[0].Name)
}

// synthPresetRecall is what the saved preset name sets: every control of the
// bay, one it does not know to its default.
func (r *Rack) synthPresetRecall(name string) (more [][2]string) {
	p, ok := r.synthPresets.Find(name)
	if !ok {
		return nil
	}
	vals := keysynth.UserPresetValues(p.State)
	for i := range r.ctls {
		c := &r.ctls[i]
		if !keysynth.UserPresetHolds(c.ID) || c.ID == synthPresetField {
			continue
		}
		v, ok := vals[c.ID]
		if !ok {
			v = r.calib[c.ID]
		}
		more = append(more, [2]string{c.ID, v})
	}
	return more
}
