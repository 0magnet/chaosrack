package rackcanvas

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
)

// The search for the panel's controls: the chrome has the field (Gio's is the
// magnifying glass left of DOCK), and the canvas goes to what was picked and frames
// it for a while. The page's is pkg/attractor panelsearch_js.go.

// Searched is a rack whose controls can be searched. *rackhost.Rack is one.
type Searched interface {
	// PanelSearchEntries are what there is to find, with the addresses as they are.
	PanelSearchEntries() ([]panelsearch.Entry, error)
	// PanelSearchModelSet puts the model key on the rack.
	PanelSearchModelSet(key string) error
	// PanelSearchShow turns a module with pages to the control id, and says where it
	// then is, or "" where nothing was turned.
	PanelSearchShow(id string) (address string)
}

// SearchField is a Chrome with a field to search the panel by.
type SearchField interface {
	// SearchTake gives the field what it asked for (ChromeEvent.SearchRead).
	SearchTake(entries []panelsearch.Entry)
}

// foundFor is how long what was found stays marked, as on the page.
const foundFor = 2 * time.Second

// The mark's colors, the page's (panel.css .cr-find-mark).
var (
	colorFound     = color.RGBA{R: 0xff, G: 0xb4, B: 0x00, A: 0xff}
	colorFoundOver = color.RGBA{R: 0xff, G: 0xb4, B: 0x00, A: 0x24}
)

// foundState is the part the search went to last, while it is marked.
type foundState struct {
	id, address string
	until       time.Time
	drawn       image.Rectangle // where Image has the mark
	away        bool            // still to be scrolled to
}

// searchEventTake carries out what the chrome's field asks.
func (c *Canvas) searchEventTake(e ChromeEvent, rack controlsurface.Rack) {
	s, ok := rack.(Searched)
	if !ok {
		return
	}
	switch {
	case e.SearchRead:
		if f, ok := c.chrome.(SearchField); ok {
			if entries, err := s.PanelSearchEntries(); err == nil {
				f.SearchTake(entries)
			}
		}
	case e.SearchPicked.Kind == panelsearch.Model:
		if err := s.PanelSearchModelSet(e.SearchPicked.ID); err != nil {
			c.errText = err.Error()
		}
	default:
		if at := s.PanelSearchShow(e.SearchPicked.ID); at != "" {
			e.SearchPicked.Address = at
		}
		c.foundGo(e.SearchPicked.ID, e.SearchPicked.Address)
	}
}

// foundGo brings control id, or the place at address where there is no such
// control, to the middle of the panel and marks it.
func (c *Canvas) foundGo(id, address string) {
	if _, _, _, _, ok := c.foundBox(id, address); !ok {
		return
	}
	c.found = foundState{id: id, address: address, until: c.now().Add(foundFor), drawn: c.found.drawn, away: true}
}

// foundScroll brings what foundGo was asked for into the middle of the rack, once
// there is room for one: a panel that was hidden has none for a frame or two.
func (c *Canvas) foundScroll() {
	if !c.found.away || c.rack.Empty() {
		return
	}
	c.found.away = false
	c.found.until = c.now().Add(foundFor)
	x, y, w, h, ok := c.foundBox(c.found.id, c.found.address)
	if !ok {
		return
	}
	if c.phone.on {
		if i := c.addressModule(c.found.address); i >= 0 {
			mx, my, _, _ := c.phoneModuleBox(i)
			pages := c.phonePages(i, c.phonePanelWidth())
			c.phone.spot.Module, c.phone.spot.Page = i, pages.PageAt(x+w/2-mx)
			c.phone.scroll = (y+h/2-my)*pages.Scale*c.baseScale - float64(c.rack.Dy())/2
			c.drawnView = viewKey{}
		}
	} else {
		c.offset[0] = (x+w/2)*c.scale - float64(c.rack.Dx())/2
		c.offset[1] = (y+h/2)*c.scale - float64(c.rack.Dy())/2
		c.clampOffset()
	}
}

// foundBox is where control id is, else the place at address, in the content's own
// units: the page's pixels in the page look, the surface's otherwise.
func (c *Canvas) foundBox(id, address string) (x, y, w, h float64, ok bool) {
	if i, found := c.surf.Index(id); found {
		if b, drawn := c.surf.Picture.Ctls[id]; c.pageOn() && drawn {
			return b[0], b[1], b[2], b[3], true
		}
		for ci := range c.surf.Layout.Cells {
			for _, m := range c.surf.Layout.Cells[ci].Members {
				if m == i && !c.pageOn() {
					r := c.surf.Layout.Cells[ci].Rect
					return float64(r.Min.X + margin), float64(r.Min.Y + margin), float64(r.Dx()), float64(r.Dy()), true
				}
			}
		}
	}
	i := c.addressModule(address)
	if i < 0 {
		return 0, 0, 0, 0, false
	}
	x, y, w, h = c.phoneModuleBox(i)
	parts := strings.Split(address, ".")
	if len(parts) < 3 {
		return x, y, w, h, true
	}
	column, _ := strconv.Atoi(parts[1]) //nolint:errcheck // addressModule read it
	row, err := strconv.Atoi(parts[2])
	if err != nil {
		return x, y, w, h, true
	}
	mod := &c.surf.Layout.Modules[i]
	slot, pitch := w/float64(max(1, mod.Slots)), h/(foundRows+foundHead)
	return x + float64(column-mod.Slot-1)*slot, y + (foundHead+float64(row-1))*pitch, slot, pitch, true
}

// A module has foundRows rows of cells under a header foundHead of a row high
// (controlsurface.PageMap.ModuleBox).
const (
	foundRows = 3.0
	foundHead = 0.3
)

// addressModule is the module at address, or -1.
func (c *Canvas) addressModule(address string) int {
	parts := strings.Split(address, ".")
	if len(parts) < 2 {
		return -1
	}
	bay, errBay := strconv.Atoi(parts[0])
	column, errColumn := strconv.Atoi(parts[1])
	for i := range c.surf.Layout.Modules {
		m := &c.surf.Layout.Modules[i]
		if errBay == nil && errColumn == nil && m.Bay == bay-1 && column > m.Slot && column <= m.Slot+m.Slots {
			return i
		}
	}
	return -1
}

// foundRect is where the mark goes in the image, or empty when there is none.
func (c *Canvas) foundRect() image.Rectangle {
	if c.found.until.IsZero() {
		return image.Rectangle{}
	}
	x, y, w, h, ok := c.foundBox(c.found.id, c.found.address)
	if !ok {
		return image.Rectangle{}
	}
	return c.pageToDevice(x, y, w, h).Inset(-int(math.Round(2 * c.baseScale)))
}

// foundDamage is what of the image the mark changes since it was drawn. It takes
// the mark away once its time is up.
func (c *Canvas) foundDamage() []image.Rectangle {
	if !c.found.until.IsZero() && !c.now().Before(c.found.until) {
		c.found.until = time.Time{}
	}
	r := c.foundRect()
	if r == c.found.drawn {
		return nil
	}
	changed := []image.Rectangle{c.found.drawn, r}
	c.found.drawn = r
	return changed
}

// foundDraw draws the mark inside d, over everything there.
func (c *Canvas) foundDraw(d image.Rectangle) {
	r := c.foundRect()
	if !r.Overlaps(d) {
		return
	}
	fill(c.Image, r.Intersect(d), colorFoundOver)
	frame(c.Image, r, max(2, int(math.Round(3*c.baseScale))), colorFound, d)
}
