package rackhost

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/racklayout"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
)

// Where each module stands: as a hand has dragged it by its header, and each bay as its
// screws moved it (the page's rack_js.go and rackbayorder_js.go, whose records these are).
//
// The rack itself keeps to the catalog's places. What it says to a front end is moved
// from them, and where a front end puts a hand is moved back.

// rackBaySwitch is the Console's Rack bay.
const rackBaySwitch = "handles-on"

// The picture's measures between modules and bays, in its pixels.
const (
	moduleGapPicture = 2.0 // between two modules' plates
	plateInset       = 1.0 // from the top of a bay's frame to its plates
)

// moduleStand is one module: its plate in the catalog's picture, and how far from there
// it stands now.
type moduleStand struct {
	key       string
	slots     int
	plate     [4]float64
	bay, slot int // in the catalog, from 0
	dx, dy    float64
	bayNow    int
	slotNow   int
	away      bool // its bay is put away
}

func (m *moduleStand) holds(x, y float64) bool { return inRect(m.plate, x, y) }
func (m *moduleStand) plateNow() [4]float64 {
	if m.away {
		return [4]float64{-1e6, -1e6}
	}
	return [4]float64{m.plate[0] + m.dx, m.plate[1] + m.dy, m.plate[2], m.plate[3]}
}

func inRect(b [4]float64, x, y float64) bool {
	return x >= b[0] && x <= b[0]+b[2] && y >= b[1] && y <= b[1]+b[3]
}

// rackStand is all of them, and what is drawn of the rack itself.
type rackStand struct {
	// modules are in the catalog's order. A catalog whose picture has no plates has
	// none, and stays as it is.
	modules []moduleStand
	bayTops []float64 // of the plates in each bay, as many as there are
	now     attractor.RackBays
	made    attractor.RackBays // as the rack is made
	bays    string             // the record of the bays' order
	moved   bool
	height  float64
	locs    map[string]string // the addresses that differ, once asked for
	metal   []*rackpic.Item   // the rack's own items (rackmetal.go)
	held    string            // the module a hand has by its header
	dragged bool
}

// standStart finds the modules in the catalog's picture.
func (r *Rack) standStart() {
	s := &r.stand
	plates := map[string][4]float64{}
	for _, it := range r.cat.Picture.Items {
		if it == nil || it.H < 400 || it.Fill == nil {
			continue
		}
		if at, _, titled := strings.Cut(it.Title, " · "); titled && strings.Count(at, ".") == 1 {
			plates[at] = [4]float64{it.X, it.Y, it.W, it.H}
		}
	}
	s.now = attractor.RackArrange(r.cat.Modules, nil, "")
	s.made = s.now
	s.height = r.cat.Picture.H
	for b, bay := range s.now.Bays {
		slot := 0
		for _, it := range bay {
			plate, ok := plates[strconv.Itoa(b+1)+"."+strconv.Itoa(slot+1)]
			if !ok {
				s.modules, s.bayTops = nil, nil
				return
			}
			if slot == 0 {
				s.bayTops = append(s.bayTops, plate[1])
			}
			s.modules = append(s.modules, moduleStand{key: it.Key, slots: it.Slots, plate: plate,
				bay: b, slot: slot, bayNow: b, slotNow: slot})
			slot += it.Slots
		}
	}
	r.metalMake()
}

// standSet stands the modules in order, and the bays as record bays has them. Called
// with r.mu held.
func (r *Rack) standSet(order []string, bays string) {
	s := &r.stand
	if len(s.modules) == 0 {
		return
	}
	s.bays, s.now = bays, attractor.RackArrange(r.cat.Modules, order, bays)
	at := make(map[string]*moduleStand, len(s.modules))
	for i := range s.modules {
		at[s.modules[i].key] = &s.modules[i]
	}
	s.moved, s.locs = len(s.now.Gone) > 0, map[string]string{}
	for i := range s.modules {
		s.modules[i].away = true
	}
	left, widths := s.modules[0].plate[0], 0.0
	for b, bay := range s.now.Bays {
		slot := 0
		widths = 0
		for _, it := range bay {
			m := at[it.Key]
			m.away, m.bayNow, m.slotNow = false, b, slot
			m.dx, m.dy = 0, s.bayTop(b)-m.plate[1]
			if slot != m.slot {
				m.dx = left + widths - m.plate[0]
			}
			s.moved = s.moved || b != m.bay || slot != m.slot
			slot += m.slots
			widths += m.plate[2] + moduleGapPicture
		}
	}
	s.height = r.cat.Picture.H + s.bayTop(len(s.now.Bays)-1) - s.bayTops[len(s.bayTops)-1]
	r.metalMake()
	r.pic.Gen++
	r.full = r.pic.Gen
}

// bayTop is the top of the plates in bay b, which may be past the catalog's last.
func (s *rackStand) bayTop(b int) float64 {
	n := len(s.bayTops)
	if b < n {
		return s.bayTops[b]
	}
	pitch := 0.0
	if n > 1 {
		pitch = (s.bayTops[n-1] - s.bayTops[0]) / float64(n-1)
	}
	return s.bayTops[n-1] + pitch*float64(b-n+1)
}

// moduleAt is the module of the catalog's picture at x, y, or nil.
func (s *rackStand) moduleAt(x, y float64) *moduleStand {
	for i := range s.modules {
		if s.modules[i].holds(x, y) {
			return &s.modules[i]
		}
	}
	return nil
}

// standingAt is the module that stands at x, y now, or nil.
func (s *rackStand) standingAt(x, y float64) *moduleStand {
	for i := range s.modules {
		if inRect(s.modules[i].plateNow(), x, y) {
			return &s.modules[i]
		}
	}
	return nil
}

// catalogPoint is where in the catalog's picture the point x, y of the rack as it
// stands is, far off for one between the modules.
func (s *rackStand) catalogPoint(x, y float64) (float64, float64) {
	if !s.moved {
		return x, y
	}
	if m := s.standingAt(x, y); m != nil {
		return x - m.dx, y - m.dy
	}
	return -1e6, -1e6
}

// box is box b of the catalog's picture as it stands, and whether it is on the rack.
func (s *rackStand) box(b [4]float64) ([4]float64, bool) {
	if s.moved {
		if m := s.moduleAt(b[0]+b[2]/2, b[1]+b[3]/2); m != nil {
			if m.away {
				return [4]float64{}, false
			}
			b[0], b[1] = b[0]+m.dx, b[1]+m.dy
		}
	}
	return b, true
}

// item is item it of the catalog's picture as it stands.
func (s *rackStand) item(it *rackpic.Item) *rackpic.Item {
	if !s.moved || it == nil {
		return it
	}
	m := s.moduleAt(it.X+it.W/2, it.Y+it.H/2)
	if m == nil || m.away {
		return nil // an empty place, and the empty places are elsewhere now
	}
	cp := *it
	cp.X, cp.Y = it.X+m.dx, it.Y+m.dy
	if at, rest, titled := strings.Cut(it.Title, " · "); titled {
		cp.Title = s.address(at) + " · " + rest
	} else {
		cp.Title = s.address(it.Title)
	}
	return &cp
}

// address is where the part at address at of the catalog is now: bay, column and what
// follows them, or nothing for one that is put away. What is no address stays as it is.
func (s *rackStand) address(at string) string {
	if !s.moved || at == "" || at[0] < '0' || at[0] > '9' {
		return at
	}
	if now, ok := s.locs[at]; ok {
		return now
	}
	now := at
	if parts := strings.SplitN(at, ".", 3); len(parts) > 1 {
		bay, errBay := strconv.Atoi(parts[0])
		column, errColumn := strconv.Atoi(parts[1])
		for i := range s.modules {
			m := &s.modules[i]
			if errBay == nil && errColumn == nil && m.bay == bay-1 && column > m.slot && column <= m.slot+m.slots {
				if m.away {
					now = ""
					break
				}
				parts[0], parts[1] = strconv.Itoa(m.bayNow+1), strconv.Itoa(column-m.slot+m.slotNow)
				now = strings.Join(parts, ".")
			}
		}
	}
	s.locs[at] = now
	return now
}

// items are the rack's modules in the bays they stand in, for a front end that lays
// them out itself.
func (s *rackStand) items(catalog []racksurface.Item) []racksurface.Item {
	if !s.moved {
		return append([]racksurface.Item(nil), catalog...)
	}
	var out []racksurface.Item
	for _, bay := range s.now.Bays {
		out = append(out, bay...)
	}
	return out
}

// manual is bay n's page of the manual, page being one of the catalog's.
func (s *rackStand) manual(n int, page func(bay int) []manual.Module) []manual.Module {
	if !s.moved {
		return page(n)
	}
	if n < 1 || n > len(s.now.Bays) {
		return nil
	}
	var out []manual.Module
	for _, it := range s.now.Bays[n-1] {
		for i := range s.modules {
			m := &s.modules[i]
			if m.key != it.Key {
				continue
			}
			for _, mod := range page(m.bay + 1) {
				if strings.EqualFold(strings.TrimSpace(mod.Name), it.Key) {
					cells := make([]manual.Cell, len(mod.Cells))
					for c, cell := range mod.Cells {
						cell.Loc = s.address(cell.Loc)
						cells[c] = cell
					}
					mod.Cells = cells
					out = append(out, mod)
				}
			}
		}
	}
	return out
}

// headerHigh is how high a module's header is in the picture.
const headerHigh = 21

// headerAt is the module whose header is at x, y with no part of its own there, or nil.
// Called with r.mu held.
func (r *Rack) headerAt(x, y float64) *moduleStand {
	m := r.stand.standingAt(x, y)
	if m == nil || y-m.plateNow()[1] > headerHigh {
		return nil
	}
	if cx, cy := x-m.dx, y-m.dy; r.markAt(cx, cy) != "" || r.handAt(cx, cy) != "" || r.controlAt(cx, cy) != "" {
		return nil
	}
	return m
}

// RackHeld reports whether a press at x, y of the picture takes hold of the rack itself:
// of a module by its header, or of a bay's screw. The drag after it is the rack's too.
func (r *Rack) RackHeld(x, y float64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	bay, _ := r.screwAt(x, y)
	return bay >= 0 || r.headerAt(x, y) != nil
}

// standAct is Act for the rack itself, and reports whether it was. Called with r.mu held.
func (r *Rack) standAct(x, y float64, kind string) bool {
	s := &r.stand
	switch kind {
	case "release":
		if s.held == "" {
			return false
		}
		if s.dragged {
			r.standKeep(racklayout.LayoutKey, racklayout.Layout{Order: s.now.Flat}.Encode())
		}
		s.held, s.dragged = "", false
		return true
	case "drag":
		if s.held != "" {
			r.headerDrag(x, y)
		}
		return s.held != ""
	case "click":
		if bay, dir := r.screwAt(x, y); bay >= 0 {
			record := s.now.Edit.Turned(s.now.Keys[bay], dir).Record()
			r.standSet(s.now.Flat, record)
			r.standKeep(attractor.BayOrderKey, record)
			return true
		}
		if m := r.headerAt(x, y); m != nil {
			s.held, s.dragged = m.key, false
			return true
		}
	}
	return false
}

// headerDrag puts the module held beside the one at x, y: after it past its middle, and
// else before it. Like the page, the packing then says where the two can stand.
func (r *Rack) headerDrag(x, y float64) {
	s := &r.stand
	over := s.standingAt(x, y)
	if over == nil || over.key == s.held {
		return
	}
	var order []string
	for _, k := range s.now.Flat {
		if k != s.held {
			order = append(order, k)
		}
	}
	at := 0
	for i, k := range order {
		if k == over.key {
			at = i
		}
	}
	if over.pastMiddle(s.module(s.held), x, y) {
		at++
	}
	order = append(order[:at], append([]string{s.held}, order[at:]...)...)
	was := s.now.Flat
	if next := attractor.RackArrange(r.cat.Modules, order, s.bays).Flat; strings.Join(next, ",") != strings.Join(was, ",") {
		r.standSet(order, s.bays)
		s.dragged = true
	}
}

func (s *rackStand) module(key string) *moduleStand {
	for i := range s.modules {
		if s.modules[i].key == key {
			return &s.modules[i]
		}
	}
	return nil
}

// pastMiddle reports whether x, y is past m's middle, across for two modules side by
// side and down for two in different bays, as rack-go has it.
func (m *moduleStand) pastMiddle(held *moduleStand, x, y float64) bool {
	a, b := m.plateNow(), held.plateNow()
	dx, dy := a[0]+a[2]/2-b[0]-b[2]/2, a[1]+a[3]/2-b[1]-b[3]/2
	if dy*dy > dx*dx {
		return y >= a[1]+a[3]/2
	}
	return x >= a[0]+a[2]/2
}

// standKeep puts value in the rack's store, if it has one.
func (r *Rack) standKeep(key, value string) {
	if r.store != nil {
		r.store.Save(key, value)
	}
}

// rackBayKeep keeps whether the frame is drawn, as a hand on its switch does.
func (r *Rack) rackBayKeep() { r.standKeep(attractor.RackBayKey, r.value(rackBaySwitch)) }

// standRestore stands the rack as its store has it. Called with r.mu held.
func (r *Rack) standRestore() {
	order, _ := r.store.Load(racklayout.LayoutKey)
	bays, _ := r.store.Load(attractor.BayOrderKey)
	named, _ := r.store.Load(attractor.RackSetupsKey)
	r.setupsNamed = attractor.RackSetupsRead(named)
	if order != "" || bays != "" {
		r.standSet(racklayout.Decode(order).Order, bays)
	}
	if framed, ok := r.store.Load(attractor.RackBayKey); ok && framed == "1" {
		_ = r.set(rackBaySwitch, "1") //nolint:errcheck // a rack without the switch has no frame
	}
}
