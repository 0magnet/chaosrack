//go:build linux && !js

package uitool

import (
	"image"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"
)

// slowPanel is a native window that answers each key only after late, and not
// at all once it is dead.
type slowPanel struct {
	panel  *parityPanel
	page   *parityPage
	late   time.Duration
	dead   bool
	scroll int
	due    []time.Time
}

func (p *slowPanel) keyTap(sym xproto.Keysym) {
	if sym == keysymPageDown && !p.dead {
		p.due = append(p.due, time.Now().Add(p.late))
	}
}

func (p *slowPanel) shot() (*image.RGBA, error) {
	view := p.page.view1 - p.page.view0
	for len(p.due) > 0 && !time.Now().Before(p.due[0]) {
		p.due = p.due[1:]
		p.scroll = min(p.scroll+view-40, len(p.panel.rows)-view)
	}
	m := image.NewRGBA(image.Rect(0, 0, parityW, parityH))
	for y := p.page.view0; y < p.page.view1; y++ {
		from := (y - p.page.view0 + p.scroll) * p.panel.img.Stride
		copy(m.Pix[y*m.Stride:(y+1)*m.Stride], p.panel.img.Pix[from:from+p.panel.img.Stride])
	}
	return m, nil
}

// A native rack that takes longer than two seconds to answer Page Down is
// still captured to its end, and one that never answers is an error and not a
// panel of one screen.
func TestParityPassWaitsForASlowPanel(t *testing.T) {
	const rows = 1000
	panel := parityPanelNew(rows)
	for y := range rows {
		v := uint8(uint32(y) * 2654435761 >> 24) //nolint:gosec // a gray of its own for each row
		for x := range parityW {
			o := y*panel.img.Stride + x*4
			panel.img.Pix[o], panel.img.Pix[o+1], panel.img.Pix[o+2], panel.img.Pix[o+3] = v, v, v, 255
		}
		panel.rows[y] = true
	}
	page := &parityPage{passes: [2]*parityPanel{panel, panel}, frameTop0: 300, view0: 300, view1: 900}
	nat, err := parityPass(&slowPanel{panel: panel, page: page, late: 2500 * time.Millisecond}, page)
	if err != nil {
		t.Fatal(err)
	}
	if got := nat.filledTo(); got != rows {
		t.Errorf("captured to row %d of %d", got, rows)
	}
	old := *parityOut
	*parityOut = t.TempDir()
	defer func() { *parityOut = old }()
	if nat, err := parityPass(&slowPanel{panel: panel, page: page, dead: true}, page); err == nil {
		t.Errorf("a panel that never moves was taken for whole, %d rows of %d", nat.filledTo(), rows)
	}
}
