package rackcanvas

import (
	"image"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
)

// searchFake is a rack that is searched, and what was put on it.
type searchFake struct {
	controlsurface.Rack
	model string
}

func (s *searchFake) PanelSearchEntries() ([]panelsearch.Entry, error) {
	return []panelsearch.Entry{{ID: "zoom"}}, nil
}
func (s *searchFake) PanelSearchModelSet(key string) error { s.model = key; return nil }
func (s *searchFake) PanelSearchShow(string) string        { return "" }

// chromeSearch is a chrome with a field.
type chromeSearch struct {
	chromeFixed
	entries []panelsearch.Entry
}

func (f *chromeSearch) SearchTake(e []panelsearch.Entry) { f.entries = e }

// Every control picked is brought into view and framed, in both looks and on a
// phone, and the frame is gone two seconds later without a trace.
func TestWhatIsFoundIsShownAndFramed(t *testing.T) {
	for _, page := range []bool{false, true} {
		for _, size := range []image.Point{{X: 900, Y: 500}, {X: 390, Y: 844}} {
			c := canvasLookNew(t, page)
			now := time.Unix(1000, 0)
			c.now = func() time.Time { return now }
			c.Draw(size, 1)
			for _, address := range []string{"9.4.3", "2.3.1", "16.1.1", "1.3.1"} {
				id := ""
				for i := range c.surf.Controls {
					if c.surf.Controls[i].Loc == address {
						id = c.surf.Controls[i].ID
						break
					}
				}
				for _, id := range []string{id, ""} {
					c.foundGo(id, address)
					c.Draw(size, 1)
					mark := c.foundRect()
					if mark.Empty() || !mark.Overlaps(c.rack) || mark.Dx() > size.X+20 {
						t.Fatalf("page %v, %v: %s (%q) is framed at %v, the rack at %v", page, size, address, id, mark, c.rack)
					}
					if mid := mark.Min.Add(mark.Size().Div(2)); !mid.In(c.rack) {
						t.Errorf("page %v, %v: the middle of %s (%q) is out of view at %v", page, size, address, id, mid)
					}
					if !c.Moving() {
						t.Error("no frame is asked for while it is marked")
					}
				}
			}
			now = now.Add(foundFor + time.Second)
			c.Draw(size, 1)
			if c.Moving() || !c.found.drawn.Empty() {
				t.Errorf("page %v, %v: still marked", page, size)
			}
			after := append([]uint8(nil), c.Image.Pix...)
			c.drawnView = viewKey{}
			c.Draw(size, 1)
			for i := range after {
				if absDiff(after[i], c.Image.Pix[i]) > 2 {
					t.Errorf("page %v, %v: the frame left something at %d,%d", page, size, i/4%size.X, i/4/size.X)
					break
				}
			}
		}
	}
}

// The chrome's field is given the entries when it asks, and a model picked is put on.
func TestTheChromesFieldIsAnswered(t *testing.T) {
	c := canvasLookNew(t, true)
	f := &chromeSearch{}
	c.chrome = f
	rack := &searchFake{}
	c.chromeEventTake(ChromeEvent{SearchRead: true}, rack)
	if len(f.entries) != 1 {
		t.Errorf("given %v", f.entries)
	}
	c.chromeEventTake(ChromeEvent{SearchPicked: &panelsearch.Entry{Kind: panelsearch.Model, ID: "chen"}}, rack)
	if rack.model != "chen" {
		t.Errorf("model %q", rack.model)
	}
}
