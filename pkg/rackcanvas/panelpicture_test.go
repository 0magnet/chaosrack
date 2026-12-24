package rackcanvas

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// The picture of a panel opens on the module asked for, and follows the rack:
// a knob turned is drawn turned.
func TestAPanelPictureOpensOnItsModule(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	p, err := PanelPictureNew(r, "Keys")
	if err != nil {
		t.Fatal(err)
	}
	img, err := p.Draw(960, 280)
	if err != nil {
		t.Fatal(err)
	}
	if img.Rect.Dx() != 960 || img.Rect.Dy() != 280 {
		t.Fatalf("drawn %v", img.Rect)
	}
	i := p.moduleIndex()
	if i < 0 {
		t.Fatal("no Keys on the panel")
	}
	box, ok := p.surf.Page.ModuleBox(i)
	if !ok || p.canvas.offset[1] != box[1]*p.canvas.scale {
		t.Errorf("the panel stands at %v and the Keys at %v", p.canvas.offset[1], box[1]*p.canvas.scale)
	}
	before := bytes.Clone(img.Pix)
	ctls, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	turned := false
	for _, c := range ctls {
		if strings.HasPrefix(c.ID, "syn-") && !c.IsSwitch && !c.IsSelect && !c.IsText && c.Max > c.Min {
			if err := r.Set(c.ID, strconv.FormatFloat(c.Max, 'g', -1, 64)); err != nil {
				t.Fatal(err)
			}
			turned = true
		}
	}
	if !turned {
		t.Fatal("no knob on the Keys")
	}
	if img, err = p.Draw(960, 280); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(before, img.Pix) {
		t.Error("the Keys' knobs turned and the picture did not")
	}
}
