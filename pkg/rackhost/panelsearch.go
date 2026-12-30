package rackhost

import (
	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
)

// PanelSearchEntries are what the search for the panel's controls looks through.
func (r *Rack) PanelSearchEntries() ([]panelsearch.Entry, error) {
	ctls, err := r.Controls()
	if err != nil {
		return nil, err
	}
	bays := make([][]manual.Module, len(r.cat.Manual))
	for i := range bays {
		pg, err := r.Manual(i + 1)
		if err != nil {
			return nil, err
		}
		bays[i] = pg.Mods
	}
	r.mu.Lock()
	model := r.panelModel()
	r.mu.Unlock()
	return attractor.PanelSearchRack{Controls: ctls, Bays: bays, Model: model}.Entries(), nil
}

// PanelSearchModelSet puts the model key on the rack.
func (r *Rack) PanelSearchModelSet(key string) error { return r.Set(r.selector, key) }
