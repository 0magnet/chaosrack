package rackcanvas

import (
	"image"
	"strconv"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// OptionSheet is a selector's list on its own, for a front end whose panel is
// a Sheet: the list this package opens over its own panel, by the same rules.
type OptionSheet struct {
	canvas *Canvas
	rack   *optionRack
}

// OptionSheetList is what an OptionSheet lists, and where.
type OptionSheetList struct {
	Labels   []string // the options, as shown
	Headings []string // the heading each is under, or nil for none
	Chosen   int      // the option in use, or -1
	Finger   bool     // rows a finger can hit
	// Near is the selector's x, y, width and height, and Window the size of
	// what the list has to stay in, in screen pixels of Scale each.
	Near   [4]float64
	Window [2]float64
	Scale  float64
	// Ink, Ground and Border are the display's that the list opens from, 0xRRGGBB.
	Ink, Ground, Border int
}

// optionSheetID is the one control of an OptionSheet's rack.
const optionSheetID = "list"

// OptionSheetNew opens the list l. Its places are in pixels of the image.
func OptionSheetNew(l OptionSheetList) (*OptionSheet, error) {
	r := &optionRack{list: l, chosen: -1}
	surf, err := controlsurface.New(r)
	if err != nil {
		return nil, err
	}
	c := New(surf, false)
	c.baseScale, c.scale = l.Scale, l.Scale
	w, h := c.contentSize()
	c.rack = image.Rect(0, 0, w, h)
	c.content = c.rack
	c.finger = l.Finger
	c.listOpen(0, listAll)
	if c.list != nil {
		c.list.ink, c.list.ground, c.list.border = rackpic.RGB(l.Ink), rackpic.RGB(l.Ground), rackpic.RGB(l.Border)
	}
	return &OptionSheet{canvas: c, rack: r}, nil
}

// Rect is where the list is.
func (s *OptionSheet) Rect() image.Rectangle {
	if s.canvas.list == nil {
		return image.Rectangle{}
	}
	return s.canvas.list.rect
}

// Pointer is a press, a move, a release or the wheel, at a place in the image.
func (s *OptionSheet) Pointer(e glterm.MouseEvent) {
	if s.canvas.list != nil {
		s.canvas.finger = e.Mods&ModFinger != 0
		s.canvas.listPointer(e)
	}
}

// Key is a key pressed.
func (s *OptionSheet) Key(k glterm.Key) {
	if s.canvas.list != nil {
		s.canvas.listKey(glterm.KeyEvent{Key: k})
	}
}

// Closed is whether the list is done with, and the option chosen, or -1.
func (s *OptionSheet) Closed() (option int, closed bool) {
	return s.rack.chosen, s.canvas.list == nil
}

// Draw is the list if it looks another way than last drawn, or nil.
func (s *OptionSheet) Draw() *image.RGBA {
	c := s.canvas
	if c.list == nil {
		return nil
	}
	c.listRun(c.now())
	c.Image = image.NewRGBA(c.list.rect)
	if len(c.listDraw(nil)) == 0 {
		return nil
	}
	return c.Image
}

// optionRack is a rack of one selector, whose options are their own places in
// the list, as a page's may be empty or the same.
type optionRack struct {
	list   OptionSheetList
	chosen int
}

func (r *optionRack) Modules() ([]racksurface.Item, int, error) { return nil, 1, nil }

func (r *optionRack) Controls() ([]racktui.Control, error) {
	ctl := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: optionSheetID, IsSelect: true}, Labels: r.list.Labels, Value: strconv.Itoa(r.list.Chosen)}
	for i := range r.list.Labels {
		ctl.Options = append(ctl.Options, strconv.Itoa(i))
	}
	return []racktui.Control{ctl}, nil
}

func (r *optionRack) Set(_, value string) error {
	i, err := strconv.Atoi(value)
	r.chosen = i
	return err
}

func (r *optionRack) Picture() (*rackpic.Picture, error) {
	return &rackpic.Picture{W: r.list.Window[0], H: r.list.Window[1], Items: []*rackpic.Item{{}},
		Ctls: map[string][4]float64{optionSheetID: r.list.Near}}, nil
}

func (r *optionRack) PictureChanges(gen int) (*rackpic.Patch, error) {
	return &rackpic.Patch{Gen: gen}, nil
}

// OptionHeadings and OptionShow are OptionShower's.
func (r *optionRack) OptionHeadings(string) []string { return r.list.Headings }

func (r *optionRack) OptionShow(string, string) error { return nil }
