//go:build gio

package giopanel

import (
	"image"
	"testing"

	"github.com/0magnet/gio/op"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

func TestDrawUploadsTheAtlasOncePerScale(t *testing.T) {
	controls, err := panelatlas.ControlsFromCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p := PanelNew(panelatlas.PanelNew(controls))
	var ops op.Ops
	p.Draw(&ops, image.Pt(panelatlas.Width, panelatlas.Height), 1)
	first := p.atlas
	if first == nil || len(p.sprites) < panelatlas.Count*6 {
		t.Fatalf("atlas %v, %d sprites", first, len(p.sprites))
	}
	ops.Reset()
	p.Draw(&ops, image.Pt(panelatlas.Width, panelatlas.Height), 2)
	if p.atlas != first {
		t.Error("the same size built a new atlas")
	}
}
