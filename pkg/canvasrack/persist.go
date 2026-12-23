package canvasrack

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

// Store keeps the rack's settings between visits: the browser's
// localStorage on the page. A port with no store passes nil to New.
type Store interface {
	// Load is the value kept under key, false where there is none.
	Load(key string) (string, bool)
	// Save keeps value under key.
	Save(key, value string)
}

// settingsKey is the key the settings are kept under.
const settingsKey = "chaosrack.canvas.controls"

// settingsEvery is how often the settings are looked at for a change.
const settingsEvery = 2 * time.Second

// settingsNow is the model and every control a permalink carries, by id, as
// the rack has it now: what the page's link would keep (rackhost.LinkLoad's
// keys), and the Mixer's pins, which the page keeps beside its link.
func (r *Rack) settingsNow() map[string]string {
	cs, err := r.rack.Controls()
	if err != nil {
		return nil
	}
	model := r.rack.ModelControl()
	m := make(map[string]string, len(cs))
	for i := range cs {
		if c := &cs[i]; c.PermaKey != "" || c.ID == model || strings.HasPrefix(c.ID, "mix-") {
			m[c.ID] = c.Value
		}
	}
	return m
}

// settingsLoad sets the rack as the store keeps it: the model first, since
// it decides which of the model's controls there are, then the rest. What
// the rack no longer takes is left as it is.
func (r *Rack) settingsLoad() {
	if r.store == nil {
		return
	}
	s, ok := r.store.Load(settingsKey)
	if !ok || s == "" {
		return
	}
	var m map[string]string
	if json.Unmarshal([]byte(s), &m) != nil {
		return
	}
	model := r.rack.ModelControl()
	if v, ok := m[model]; ok {
		_ = r.rack.Set(model, v) //nolint:errcheck // a model gone since is left as it is
	}
	// PRST before the knobs it sets, which may have been turned since.
	const synthPreset = "syn-preset"
	if v, ok := m[synthPreset]; ok {
		_ = r.rack.Set(synthPreset, v) //nolint:errcheck // a preset deleted since leaves the knobs to say
	}
	// Only what differs: the Colors knobs, once set, are the operator's and
	// the next model no longer brings its own.
	now := r.settingsNow()
	for id, v := range m {
		if id != model && id != synthPreset && now[id] != v {
			_ = r.rack.Set(id, v) //nolint:errcheck // as above, for a control
		}
	}
}

// settingsRun keeps the settings in the store each time they change, until
// ctx ends.
func (r *Rack) settingsRun(ctx context.Context) {
	if r.store == nil {
		return
	}
	t := time.NewTicker(settingsEvery)
	defer t.Stop()
	last, _ := r.store.Load(settingsKey)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		b, err := json.Marshal(r.settingsNow())
		if err != nil || string(b) == last {
			continue
		}
		last = string(b)
		r.store.Save(settingsKey, last)
	}
}
