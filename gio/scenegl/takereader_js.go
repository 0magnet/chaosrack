//go:build gio && js

package scenegl

import (
	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// takeReader reads a take's frames at once: a page maps no buffer.
type takeReader struct{}

func (takeReader) begin(f *glimage.Functions, t *sceneframe.Take) {
	if m := t.Into(); m != nil {
		f.ReadPixels(t.Crop.Min.X, t.Crop.Min.Y, t.Crop.Dx(), t.Crop.Dy(), glRGBA, glUnsignedByte, m.Pix)
		t.Done(m)
	}
}

func (takeReader) finish(*glimage.Functions) {}
