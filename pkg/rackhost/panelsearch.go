package rackhost

import (
	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"slices"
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

// PanelSearchShow turns the model bank to the layer and the page that have the control id,
// and says at which address it then is, or "" where the bank did not have to be turned.
func (r *Rack) PanelSearchShow(id string) (address string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bankFollow()
	b := r.cat.Banks[r.paging.model]
	if b == nil {
		return ""
	}
	inner, turned := r.insideModel(), false
	if _, own := b.Ctls[id]; own && id != r.selector && r.inputAlone(r.paging.model) && !slices.Contains(r.paging.insideOf[id], inner) {
		if err := r.set(attractor.InputSelect, attractor.InputScene); err != nil {
			return ""
		}
		r.bankFollow()
		turned = true
	}
	plan, _ := r.bankPlan(r.paging.model, b)
	if _, own := b.Ctls[id]; plan.InsideLive && id != r.selector {
		layer := attractor.InsideLayerOuter
		if slices.Contains(r.paging.insideOf[id], inner) {
			layer = attractor.InsideLayerInner
		} else if !own {
			return ""
		}
		if r.value(attractor.InsideLayer) != layer {
			turned = true
			if err := r.set(attractor.InsideLayer, layer); err != nil {
				return ""
			}
			r.bankFollow()
			plan, _ = r.bankPlan(r.paging.model, b)
		}
	}
	pages := plan.Pages()
	page := -1
	if plan.InsideLive && slices.Contains(r.paging.insideOf[id], inner) {
		at := 0
		for _, k := range attractor.InsideKnobs(inner) {
			if k.ID == id && attractor.InsideKnobPlaced(id) {
				page = pages.Inside[at].Page
			}
			if attractor.InsideKnobPlaced(k.ID) {
				at++
			}
		}
	}
	if (page < 0 || page == r.paging.page) && !turned {
		return ""
	}
	if page >= 0 && page != r.paging.page {
		r.paging.page = page
		r.useBank(r.paging.model)
	}
	loc := r.ctls[r.byID[id]].Loc
	if r.stand.moved {
		loc = r.stand.address(loc)
	}
	return loc
}
