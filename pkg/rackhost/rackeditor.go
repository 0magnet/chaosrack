package rackhost

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackedit"
	"github.com/0magnet/chaosrack/pkg/racklayout"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// What the rack's editor asks of it (pkg/rackcanvas rackeditor.go): what bays there are,
// and to stand otherwise. What a setup is, is attractor's, as on the page.

// setupNow is how the rack stands. Called with r.mu held.
func (r *Rack) setupNow() (out attractor.RackSetup) {
	s := &r.stand
	if !slices.Equal(s.now.Flat, s.made.Flat) {
		out.Modules = racklayout.Layout{Order: s.now.Flat}.Encode()
	}
	if record := s.now.Edit.Record(); record != s.made.Edit.Record() {
		out.Bays = record
	}
	return out
}

// setupPut has the rack stand as setup, and keeps that. Called with r.mu held.
func (r *Rack) setupPut(setup attractor.RackSetup) {
	r.standSet(racklayout.Decode(setup.Modules).Order, setup.Bays)
	r.standKeep(racklayout.LayoutKey, setup.Modules)
	r.standKeep(attractor.BayOrderKey, setup.Bays)
}

// RackEdit does what (rackedit) to the bay or the setup key, and says how the rack stands
// then. A rack whose catalog has no plates has no bays to say.
func (r *Rack) RackEdit(what, key, to string) (out rackedit.State) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := &r.stand
	if len(s.modules) == 0 {
		return out
	}
	was := r.setupNow()
	next, named := was, r.setupsNamed
	switch what {
	case rackedit.Open:
		r.setupOpened = was
	case rackedit.Undo:
		next = r.setupOpened
	default:
		next, named = was.Edited(s.now.Edit, r.setupsNamed, what, key, to)
	}
	if record := named.Record(); record != r.setupsNamed.Record() {
		r.setupsNamed = named
		r.standKeep(attractor.RackSetupsKey, record)
	}
	if next != was {
		r.setupPut(next)
	}
	r.setupNow().Stated(&out, r.setupsNamed)
	on, off := 0, 0
	for _, k := range s.now.Edit.Keys {
		b := rackedit.Bay{Key: k, Title: attractor.BayKeyTitle(k), Away: s.now.Edit.Away[k]}
		items := s.now.Gone
		if b.Away {
			items, off = items[off:], off+1
		} else {
			items, on = s.now.Bays[on:], on+1
			b.Number = on
		}
		for _, it := range items[0] {
			title := it.Title
			if m := attractor.ModuleOf(it.Key); m != nil {
				title = m.Title // as it is printed
			}
			b.Modules = append(b.Modules, title)
			b.Plates = append(b.Plates, s.module(it.Key).plate)
		}
		out.Bays = append(out.Bays, b)
	}
	return out
}

// RackEditPicture is the panel as it looks now with every module on it, those that are
// away too, where RackEdit's plates are.
func (r *Rack) RackEditPicture() *rackpic.Picture {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := *r.pic
	moved := r.stand.moved
	r.stand.moved = false // as the catalog has them
	p.Items = make([]*rackpic.Item, len(r.pic.Items))
	for i := range p.Items {
		p.Items[i] = r.seen(i)
	}
	r.stand.moved = moved
	return &p
}

// RackBayPlace is where the bay key stands on the picture, and how high it is.
func (r *Rack) RackBayPlace(key string) (y, h float64, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b := slices.Index(r.stand.now.Keys, key)
	if b < 0 || len(r.stand.modules) == 0 {
		return 0, 0, false
	}
	f := r.bayFrame(b)
	return f.y, f.h, true
}

// SceneLayers are the layers of the model on the screen (pkg/rackcanvas rackmenu.go).
func (r *Rack) SceneLayers() []rackedit.Layer {
	r.mu.Lock()
	defer r.mu.Unlock()
	inside := ""
	if r.videoIn.inside.on {
		inside = r.insideModel()
	}
	return attractor.LayerChoices(r.model(), inside, r.value(attractor.InsideLayer))
}

// SceneLayerSet has the hand and the knobs be of layer.
func (r *Rack) SceneLayerSet(layer string) error { return r.Set(attractor.InsideLayer, layer) }

// RackBayAt is the bay that stands at x, y of the picture, or "".
func (r *Rack) RackBayAt(x, y float64) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	for b, key := range r.stand.now.Keys {
		if len(r.stand.modules) == 0 {
			break
		}
		if f := r.bayFrame(b); y >= f.y && y <= f.y+f.h {
			return key
		}
	}
	return ""
}
