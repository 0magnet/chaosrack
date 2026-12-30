// Package controlsurface is the rack's control surface laid out in pixels
// and bound to a rack, for the Gio front end to draw and to hand changes
// back through. It imports no GUI, so it is tested without cgo.
//
// It is a front end over the same model as pkg/racktui: the modules and the
// controls a Rack reports, laid out by pkg/racksurface, each control put in
// its module at the address the page gives it (bay.column.row).
package controlsurface

import (
	"cmp"
	"maps"
	"slices"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Rack is what the surface needs of a rack. *rackhost.Rack is one.
type Rack interface {
	Modules() ([]racksurface.Item, int, error)
	Controls() ([]racktui.Control, error)
	Set(id, value string) error
	Picture() (*rackpic.Picture, error)
	// PictureChanges also moves the rack's clocked parts on (its games,
	// meters and the Matrix), as the terminal panel's refresh does.
	PictureChanges(gen int) (*rackpic.Patch, error)
}

// controlsReader is a rack that reads its controls into storage it is given.
type controlsReader interface {
	ControlsInto(into []racktui.Control) ([]racktui.Control, error)
}

// Surface is the rack's controls on the laid-out surface, with their
// values as last read.
type Surface struct {
	rack     Rack
	Controls []racktui.Control
	// controlsBefore is the storage of the reading before Controls, for the next.
	controlsBefore []racktui.Control
	Layout         Layout
	byID           map[string]int
	items          []racksurface.Item
	slots          int
	gen            int
	// onShow is where each control the page shows now is on the page.
	onShow map[string][4]float64
	// chosen is the control a hand put on show in a cell of several, by
	// the cell's first member's id.
	chosen map[string]string
	// Picture is the page's panel as last read, kept up with its changes,
	// and Page places it on the surface.
	Picture *rackpic.Picture
	Page    PageMap
	// itemsChanged are the picture's items changed since they were last
	// taken, and pictureNew says the whole picture is new since.
	itemsChanged map[int]bool
	pictureNew   bool
	// textInUse is the text controls the rack's model takes now, by id,
	// with the module each is shown in.
	textInUse map[string]string
}

// New reads the rack and lays it out.
func New(rack Rack) (*Surface, error) {
	items, slots, err := rack.Modules()
	if err != nil {
		return nil, err
	}
	s := &Surface{rack: rack, items: items, slots: slots, chosen: map[string]string{}, itemsChanged: map[int]bool{}}
	pic, err := rack.Picture()
	if err != nil {
		return nil, err
	}
	ctls, err := s.controlsRead()
	if err != nil {
		return nil, err
	}
	s.controlsTake(ctls)
	s.onShowTake(pic)
	s.gen = pic.Gen
	s.Picture, s.pictureNew = pic, true
	s.textInUse = s.textInUseRead()
	s.relayout()
	return s, nil
}

// Rack is the rack the surface is bound to.
func (s *Surface) Rack() Rack { return s.rack }

// textInUseRead asks the rack which text controls its model takes.
func (s *Surface) textInUseRead() map[string]string {
	if tu, ok := s.rack.(TextUser); ok {
		return tu.TextInUse()
	}
	return nil
}

// PictureChangesTake is the picture's items changed since the last call, and
// whether the whole picture is new since.
func (s *Surface) PictureChangesTake() (items []int, whole bool) {
	for i := range s.itemsChanged {
		items = append(items, i)
	}
	clear(s.itemsChanged)
	whole, s.pictureNew = s.pictureNew, false
	return items, whole
}

// controlsRead reads the rack's controls, a few hundred kilobytes, without allocating
// them again where the rack can.
func (s *Surface) controlsRead() ([]racktui.Control, error) {
	if r, ok := s.rack.(controlsReader); ok {
		return r.ControlsInto(s.controlsBefore)
	}
	return s.rack.Controls()
}

func (s *Surface) controlsTake(ctls []racktui.Control) {
	was := s.Controls
	s.controlsBefore, s.Controls = was, ctls
	same := len(was) == len(ctls)
	for i := 0; same && i < len(ctls); i++ {
		same = was[i].ID == ctls[i].ID
	}
	if same && s.byID != nil {
		return
	}
	s.byID = make(map[string]int, len(ctls))
	for i := range ctls {
		s.byID[ctls[i].ID] = i
	}
}

// onShowTake records which controls the page shows now, and where: a bank
// shows only its model's.
func (s *Surface) onShowTake(pic *rackpic.Picture) {
	s.onShow = make(map[string][4]float64, len(pic.Ctls))
	for id, box := range pic.Ctls {
		s.onShow[id] = box
	}
}

func (s *Surface) relayout() {
	ctls := s.Controls
	if len(s.textInUse) > 0 {
		// A text control the model takes goes in the first free cell of the
		// module the rack says.
		ctls = slices.Clone(ctls)
		for i := range ctls {
			if m, ok := s.textInUse[ctls[i].ID]; ok {
				ctls[i].Module, ctls[i].Loc = m, ""
			}
		}
	}
	var boxes map[string][4]float64
	if s.Picture != nil {
		boxes = s.Picture.Ctls
	}
	s.Page = pageMapBuild(s.Controls, boxes, len(s.items))
	var page *PageMap
	if s.Picture != nil && len(boxes) > 0 {
		s.Page.screens = s.Page.screenCells(s.Picture.Items)
		page = &s.Page
	}
	s.Layout = LayoutBuild(s.items, s.slots, ctls, s.boxOf, page)
	s.Page.layout = &s.Layout
}

// boxOf is where the page shows control id now. A rack whose picture
// places no controls shows every one, and a text control the model takes
// is shown though the picture does not place it.
func (s *Surface) boxOf(id string) ([4]float64, bool) {
	if len(s.onShow) == 0 {
		return [4]float64{}, true
	}
	if _, ok := s.textInUse[id]; ok {
		return [4]float64{}, true
	}
	b, ok := s.onShow[id]
	return b, ok
}

// OnShow reports whether the page shows control id now.
func (s *Surface) OnShow(id string) bool {
	_, ok := s.boxOf(id)
	return ok
}

// area is how big control id's part is on the page.
func (s *Surface) area(id string) float64 {
	b := s.onShow[id]
	return b[2] * b[3]
}

// Refresh reads the rack's values again, and lays the surface out again
// when the page's panel moved under it (a bank reprogrammed). It reports
// whether anything changed.
func (s *Surface) Refresh() (bool, error) {
	patch, err := s.rack.PictureChanges(s.gen)
	if err != nil {
		return false, err
	}
	ctls, err := s.controlsRead()
	if err != nil {
		return false, err
	}
	changed := len(ctls) != len(s.Controls)
	for i := 0; !changed && i < len(ctls); i++ {
		changed = ctls[i].Value != s.Controls[i].Value || ctls[i].ID != s.Controls[i].ID
	}
	relayout := len(ctls) != len(s.Controls)
	s.controlsTake(ctls)
	if patch != nil {
		if patch.Full != nil {
			s.onShowTake(patch.Full)
			relayout, changed = true, true
			s.Picture, s.pictureNew = patch.Full, true
			clear(s.itemsChanged)
		} else if s.Picture != nil && len(patch.Items) > 0 {
			s.Picture.Apply(patch)
			for i := range patch.Items {
				s.itemsChanged[i] = true
			}
			changed = true
		}
		s.gen = patch.Gen
	}
	if text := s.textInUseRead(); !maps.Equal(text, s.textInUse) {
		s.textInUse, relayout, changed = text, true, true
	}
	if relayout {
		s.relayout()
	}
	return changed, nil
}

// candidates is the controls a cell takes turns showing: the ones the page
// shows now, the biggest part first, since that is the one the page's
// P-unit leads with (a level over its envelope's small knobs). A bank's
// cell that its model does not use has none, and is dark, as on the page.
func (s *Surface) candidates(cell int) []int {
	var out []int
	for _, i := range s.Layout.Cells[cell].Members {
		if s.OnShow(s.Controls[i].ID) {
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, func(a, b int) int {
		ca, cb := &s.Controls[a], &s.Controls[b]
		if c := cmp.Compare(s.area(cb.ID), s.area(ca.ID)); c != 0 {
			return c
		}
		// A part the size of the whole P-unit is its knob, and a selector
		// sharing the box is the mode the knob's buttons step through.
		return cmp.Compare(boolRank(ca.IsSelect || ca.IsSwitch), boolRank(cb.IsSelect || cb.IsSwitch))
	})
	return out
}

// Shown is the control a cell shows, an index into Controls, or -1 for a
// cell with none.
func (s *Surface) Shown(cell int) int {
	cands := s.candidates(cell)
	if len(cands) == 0 {
		return -1
	}
	members := s.Layout.Cells[cell].Members
	if id, ok := s.chosen[s.Controls[members[0]].ID]; ok {
		for _, i := range cands {
			if s.Controls[i].ID == id {
				return i
			}
		}
	}
	return cands[0]
}

// ShownCount is how many controls a cell takes turns showing, and which of
// them it shows now, counting from 0.
func (s *Surface) ShownCount(cell int) (n, at int) {
	cands := s.candidates(cell)
	shown := s.Shown(cell)
	for k, i := range cands {
		if i == shown {
			at = k
		}
	}
	return len(cands), at
}

// Cycle shows the next control of a cell of several, or the one before
// for dir < 0, as the page's P-unit buttons do.
func (s *Surface) Cycle(cell, dir int) {
	cands := s.candidates(cell)
	if len(cands) < 2 {
		return
	}
	n, at := s.ShownCount(cell)
	next := cands[((at+dir)%n+n)%n]
	s.chosen[s.Controls[s.Layout.Cells[cell].Members[0]].ID] = s.Controls[next].ID
}

// Powered reports whether the rack's Power switch is on.
func (s *Surface) Powered() bool {
	i, ok := s.byID[controlspec.PowerID]
	return !ok || SwitchOn(&s.Controls[i])
}

// Set turns control i to value on the rack, as a hand does, and shows the
// value at once rather than at the next Refresh.
func (s *Surface) Set(i int, value string) error {
	if i < 0 || i >= len(s.Controls) || !racktui.HandTakes(s.rack, s.Controls[i].ID) {
		return nil
	}
	if err := s.rack.Set(s.Controls[i].ID, value); err != nil {
		return err
	}
	s.Controls[i].Value = value
	return nil
}

// TextInUse is the text controls the rack's model takes now, as indices
// into Controls, in the order of their ids.
func (s *Surface) TextInUse() []int {
	var out []int
	for id := range s.textInUse {
		if i, ok := s.byID[id]; ok {
			out = append(out, i)
		}
	}
	slices.SortFunc(out, func(a, b int) int { return cmp.Compare(s.Controls[a].ID, s.Controls[b].ID) })
	return out
}

// Index is control id's index in Controls.
func (s *Surface) Index(id string) (int, bool) {
	i, ok := s.byID[id]
	return i, ok
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}
