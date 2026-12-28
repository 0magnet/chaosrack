//go:build !js

package uitool

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// part is old after some models were changed, added or taken away. It cannot see a
// change in another bank that leaves the controls alone, as a tooltip in the page.
func (r *catalogRecorder) part(old *rackcatalog.Catalog, models []string) (*rackcatalog.Catalog, error) {
	old = catalogClone(old)
	catalogStill(old)
	o, err := r.open()
	if err != nil {
		return nil, err
	}
	p := &catalogPart{r: r, old: old, o: o, locs: map[string]map[string]string{}}
	b, err := r.banks(o, nil)
	if err != nil {
		return nil, err
	}
	p.b, p.offered = b, b.models
	changed := controlsChanged(old.Controls, b.ctls)
	for _, m := range models {
		m = strings.TrimSpace(m)
		if !slices.Contains(p.offered, m) && old.Banks[m] == nil {
			return nil, fmt.Errorf("neither the page nor the last catalog has a model %q", m)
		}
		p.add(m, "")
	}
	for _, m := range p.offered {
		if was := old.Banks[m]; was == nil {
			p.add(m, "is new")
		} else if id := boxAmong(was.Ctls, changed); id != "" {
			p.add(m, "has "+id+", which is not as it was")
		}
	}
	opening := bankOf(o.pic, nil, old.BankRegion)
	opening.Items = itemsStill(opening.Items, o.sel.Value, r.name)
	if was := old.Banks[o.sel.Value]; was != nil && !bankSame(was, opening) {
		p.add(o.sel.Value, "is what the panel opens on, and looks otherwise")
	}
	if slices.Contains(p.queue, o.sel.Value) {
		p.add("", "has the knobs of the model the panel opens on")
	}
	for _, m := range p.queue {
		if err := p.record(m); err != nil {
			return nil, err
		}
	}
	if id := p.unplaced(changed); id != "" {
		return nil, fmt.Errorf("the control %s is not as it was, and none of the models recorded has it: name the one that does, or record the whole catalog", id)
	}
	if err := p.neighbors(); err != nil {
		return nil, err
	}
	if err := r.set(o.sel.ID, o.sel.Value); err != nil {
		return nil, err
	}
	p.locate()
	return catalogMerged(old, o, b, p.offered)
}

// catalogPart is a part being recorded.
type catalogPart struct {
	r   *catalogRecorder
	old *rackcatalog.Catalog
	o   *catalogOpened
	b   *catalogBanks
	// offered are the models the page has, in the order whole goes through them,
	// and queue those to record.
	offered, queue []string
	// locs are the controls' addresses once a model's bank was recorded.
	locs map[string]map[string]string
}

// add has a model the page offers recorded, saying why when it was not named.
func (p *catalogPart) add(model, why string) {
	if !slices.Contains(p.offered, model) || slices.Contains(p.queue, model) {
		return
	}
	if why != "" {
		p.r.tell("\ncatalog: %q too: it %s\n", model, why)
	}
	p.queue = append(p.queue, model)
}

// record chooses a model and records its bank.
func (p *catalogPart) record(model string) error {
	r, sel := p.r, p.o.sel
	if model == "" {
		// Off leaves the knobs of the model before it, which is the opening one for whole.
		if err := r.set(sel.ID, sel.Value); err != nil {
			return err
		}
	}
	if slices.Contains(sel.Options, model) {
		if err := r.set(sel.ID, model); err != nil {
			return err
		}
	} else {
		for _, fam := range p.b.ctls {
			if !strings.HasPrefix(fam.ID, "fam-") || !slices.Contains(fam.Options, model) {
				continue
			}
			if err := r.set(sel.ID, fam.Options[0]); err != nil {
				return err
			}
			if err := r.set(fam.ID, model); err != nil {
				return err
			}
			defer r.set(fam.ID, fam.Options[0]) //nolint:errcheck // the next choice tells
		}
	}
	if err := r.record(p.b, model); err != nil {
		return err
	}
	ctls, err := r.page.Controls()
	if err != nil {
		return fmt.Errorf("controls: %w", err)
	}
	locs := map[string]string{}
	for _, c := range ctls {
		locs[c.ID] = c.Loc
	}
	p.locs[model] = locs
	return nil
}

// unplaced is the first of the ids of a control that is on none of the banks
// recorded, or "".
func (p *catalogPart) unplaced(ids map[string]bool) string {
	left := maps.Clone(ids)
	maps.DeleteFunc(left, func(id string, _ bool) bool { return !bankControls(p.b.ctls)[id] })
	for _, pic := range p.b.pics {
		maps.DeleteFunc(left, func(id string, _ bool) bool { _, ok := pic.Ctls[id]; return ok })
	}
	for _, id := range slices.Sorted(maps.Keys(left)) {
		return id
	}
	return ""
}

// neighbors records the models beside those that came or went, outward, until one
// has the bank it had.
func (p *catalogPart) neighbors() error {
	now, was := p.o.sel.Options, catalogSelector(p.old.Controls).Options
	outward := func(list []string, at, step int) error {
		for i := at + step; i >= 0 && i < len(list); i += step {
			m := list[i]
			if !slices.Contains(now, m) || !slices.Contains(was, m) {
				continue
			}
			if p.b.pics[m] == nil {
				p.add(m, "is beside one that came or went")
				if err := p.record(m); err != nil {
					return err
				}
			}
			bank := bankOf(p.b.pics[m], nil, p.old.BankRegion)
			bank.Items = itemsStill(bank.Items, m, p.r.name)
			if bankSame(p.old.Banks[m], bank) {
				return nil
			}
		}
		return nil
	}
	for _, lists := range [][2][]string{{now, was}, {was, now}} {
		for i, m := range lists[0] {
			if slices.Contains(lists[1], m) {
				continue
			}
			if err := errors.Join(outward(lists[0], i, -1), outward(lists[0], i, 1)); err != nil {
				return err
			}
		}
	}
	return nil
}

// locate gives every control of b the address whole finds: the one it had when
// the last bank with it on show was up. The page numbers a bank it is left time for.
func (p *catalogPart) locate() {
	last := map[string]string{}
	for _, m := range p.offered {
		var ctls map[string][4]float64
		if pic := p.b.pics[m]; pic != nil {
			ctls = pic.Ctls
		} else {
			ctls = p.old.Banks[m].Ctls
		}
		for id := range ctls {
			last[id] = m
		}
	}
	was := map[string]string{}
	for _, c := range p.old.Controls {
		was[c.ID] = c.Loc
	}
	in := bankControls(p.b.ctls)
	for i, c := range p.b.ctls {
		if locs := p.locs[last[c.ID]]; locs != nil && in[c.ID] {
			p.b.ctls[i].Loc = locs[c.ID]
		} else if loc, ok := was[c.ID]; ok {
			p.b.ctls[i].Loc = loc
		}
	}
}

// controlsChanged are the ids of the models' controls that are not in both lists
// alike, but for the address and the value, which going through the models moves.
func controlsChanged(old, now []racktui.Control) map[string]bool {
	was, changed := map[string]racktui.Control{}, map[string]bool{}
	for _, c := range old {
		if c.Module == bankModule {
			was[c.ID], changed[c.ID] = c, true
		}
	}
	for _, c := range now {
		if c.Module != bankModule {
			continue
		}
		w, ok := was[c.ID]
		w.Loc, w.Value = c.Loc, c.Value
		if changed[c.ID] = !ok || !reflect.DeepEqual(w, c); !changed[c.ID] {
			delete(changed, c.ID)
		}
	}
	return changed
}

// boxAmong is the first of the ids that has a box, or "".
func boxAmong(ctls map[string][4]float64, ids map[string]bool) string {
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		if _, ok := ctls[id]; ok {
			return id
		}
	}
	return ""
}

func bankSame(a, b *rackcatalog.Bank) bool {
	return reflect.DeepEqual(a.Items, b.Items) && reflect.DeepEqual(a.Ctls, b.Ctls)
}

// catalogClone is old with a map of banks of its own.
func catalogClone(old *rackcatalog.Catalog) *rackcatalog.Catalog {
	c := *old
	c.Banks = maps.Clone(old.Banks)
	return &c
}

// catalogMerged is old with the banks in b in it, and without those of models
// not offered any more. All else is the page's, which has to be what old has.
func catalogMerged(old *rackcatalog.Catalog, o *catalogOpened, b *catalogBanks, offered []string) (*rackcatalog.Catalog, error) {
	_, openedAnew := b.pics[o.sel.Value]
	// The region the banks share, with the boxes the kept ones have.
	in, union := bankControls(b.ctls), &boxUnion{}
	for _, p := range b.pics {
		union.addControls(p.Ctls, in)
	}
	for model, was := range old.Banks {
		if _, anew := b.pics[model]; slices.Contains(offered, model) && !anew {
			union.addControls(was.Ctls, in)
		}
	}
	if !union.found {
		return nil, errors.New("no bank control has a box in any picture")
	}
	cat := &rackcatalog.Catalog{
		Modules: o.mods, SlotsPerRow: o.perRow, Picture: o.pic, Manual: o.man,
		Controls: controlsOpened(b.ctls, o.ctls), Banks: map[string]*rackcatalog.Bank{}, BankRegion: union.box(),
	}
	for model, p := range b.pics {
		cat.Banks[model] = bankOf(p, manualDiff(o.man, b.mans[model]), cat.BankRegion)
	}
	catalogStill(cat)
	if err := catalogReach(old, cat, openedAnew); err != nil {
		return nil, fmt.Errorf("%w: this change reaches further than some models' banks, so record the whole catalog", err)
	}
	for model, was := range old.Banks {
		if !slices.Contains(offered, model) || cat.Banks[model] != nil {
			continue
		}
		// Its manual is told from the opening one, which may have changed.
		kept := *was
		pages := slices.Clone(old.Manual)
		for bay, pg := range was.Manual {
			for len(pages) < bay {
				pages = append(pages, nil)
			}
			pages[bay-1] = pg
		}
		kept.Manual = manualDiff(cat.Manual, pages)
		cat.Banks[model] = &kept
	}
	return cat, nil
}

// catalogReach is an error naming what differs between two catalogs other than banks
// and models' controls. openedAnew says the opening model's bank was recorded again.
func catalogReach(old, cat *rackcatalog.Catalog, openedAnew bool) error {
	if old.SlotsPerRow != cat.SlotsPerRow {
		return fmt.Errorf("a row has %d slots and had %d", cat.SlotsPerRow, old.SlotsPerRow)
	}
	for i := range max(len(old.Modules), len(cat.Modules)) {
		if i >= len(old.Modules) || i >= len(cat.Modules) || !reflect.DeepEqual(old.Modules[i], cat.Modules[i]) {
			return fmt.Errorf("the modules are others, from number %d on (%d, and were %d)", i+1, len(cat.Modules), len(old.Modules))
		}
	}
	if old.BankRegion != cat.BankRegion {
		return fmt.Errorf("the bank takes %v of the panel and took %v", cat.BankRegion, old.BankRegion)
	}
	if err := controlsReach(old.Controls, cat.Controls); err != nil {
		return err
	}
	if err := pictureReach(old, cat, openedAnew); err != nil {
		return err
	}
	return manualReach(old.Manual, cat.Manual, openedAnew)
}

// controlsReach compares the controls that are no model's.
func controlsReach(old, now []racktui.Control) error {
	sel := catalogSelector(now).ID
	others := func(ctls []racktui.Control) (out []racktui.Control) {
		for _, c := range ctls {
			if c.Module != bankModule && c.ID != sel {
				out = append(out, c)
			}
		}
		return out
	}
	a, b := others(old), others(now)
	for i := range max(len(a), len(b)) {
		switch {
		case i >= len(a):
			return fmt.Errorf("%s has a new control, %s", b[i].Module, b[i].ID)
		case i >= len(b):
			return fmt.Errorf("%s has no control %s any more", a[i].Module, a[i].ID)
		case !reflect.DeepEqual(a[i], b[i]):
			return fmt.Errorf("the control %s of %s is %s and was %s (%s)", b[i].ID, b[i].Module, asJSON(b[i]), asJSON(a[i]), a[i].ID)
		}
	}
	return nil
}

// pictureReach compares the panel outside the bank, and in it too unless openedAnew.
// An item that shows nothing is a model's placeholder, and is not compared.
func pictureReach(old, cat *rackcatalog.Catalog, openedAnew bool) error {
	p, q := old.Picture, cat.Picture
	if p.W != q.W || p.H != q.H {
		return fmt.Errorf("the panel is %g by %g and was %g by %g", q.W, q.H, p.W, p.H)
	}
	outside := func(items []*rackpic.Item) (out []*rackpic.Item) {
		for _, it := range items {
			if it != nil && !(openedAnew && rackcatalog.InBank(it, cat.BankRegion)) {
				out = append(out, it)
			}
		}
		return out
	}
	a, b := outside(p.Items), outside(q.Items)
	for i := range min(len(a), len(b)) {
		if !reflect.DeepEqual(a[i], b[i]) {
			return fmt.Errorf("the panel shows %s where it showed %s", asJSON(b[i]), asJSON(a[i]))
		}
	}
	if len(a) != len(b) {
		return fmt.Errorf("the panel outside the bank has %d parts and had %d", len(b), len(a))
	}
	for id, box := range p.Ctls {
		if now, ok := q.Ctls[id]; !inBox(box, cat.BankRegion) && (!ok || now != box) {
			return fmt.Errorf("%s is at %v and was at %v", id, now, box)
		}
	}
	for id, box := range q.Ctls {
		if _, ok := p.Ctls[id]; !ok && !inBox(box, cat.BankRegion) {
			return fmt.Errorf("%s is new on the panel, at %v", id, box)
		}
	}
	return nil
}

// manualReach compares the manual the panel opens with. The pages of the bays a
// model changes may differ when the one on show was recorded again.
func manualReach(old, now [][]manual.Module, openedAnew bool) error {
	if len(old) != len(now) {
		return fmt.Errorf("the manual has %d bays and had %d", len(now), len(old))
	}
	for i := range old {
		if (!openedAnew || i >= modelBays) && !reflect.DeepEqual(old[i], now[i]) {
			return fmt.Errorf("bay %d's page of the manual reads otherwise", i+1)
		}
	}
	return nil
}

// modelBays is how many bays' manual a model changes: the bank's, and View's.
const modelBays = 2

func asJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(b)
}
