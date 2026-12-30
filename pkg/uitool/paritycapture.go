//go:build !js

package uitool

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// What a run of parity captured, kept in its folder: both passes of each panel as
// pictures, and the rest in capture.json.

// parityCaptureFiles are the pictures, the page's two passes and then the native rack's.
var parityCaptureFiles = [4]string{"page.png", "page-again.png", "native.png", "native-again.png"}

// parityCapture is capture.json.
type parityCapture struct {
	Rows    [4][]bool
	Boxes   map[string]image.Rectangle
	Picture *rackpic.Picture
	Left, K float64
	Unknown []string
}

func parityCaptureWrite(dir string, page *parityPage, nat [2]*parityPanel) error {
	c := parityCapture{Boxes: page.boxes, Picture: page.picture, Left: page.left, K: page.k, Unknown: page.unknown}
	for i, p := range []*parityPanel{page.passes[0], page.passes[1], nat[0], nat[1]} {
		c.Rows[i] = p.rows
		savePNG(filepath.Join(dir, parityCaptureFiles[i]), p.img)
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "capture.json"), b, 0o600)
}

func parityCaptureRead(dir string) (page *parityPage, nat [2]*parityPanel, err error) {
	b, err := os.ReadFile(filepath.Join(dir, "capture.json")) //nolint:gosec // the folder a flag names
	if err != nil {
		return nil, nat, err
	}
	var c parityCapture
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, nat, fmt.Errorf("%s: %v", dir, err)
	}
	var panels [4]*parityPanel
	for i, name := range parityCaptureFiles {
		f, err := os.Open(filepath.Join(dir, name)) //nolint:gosec // the folder a flag names
		if err != nil {
			return nil, nat, err
		}
		m, err := png.Decode(f)
		_ = f.Close() //nolint:errcheck // read only
		if err != nil {
			return nil, nat, fmt.Errorf("%s: %v", name, err)
		}
		panels[i] = &parityPanel{img: image.NewRGBA(m.Bounds()), rows: c.Rows[i]}
		draw.Draw(panels[i].img, m.Bounds(), m, image.Point{}, draw.Src)
	}
	page = &parityPage{passes: [2]*parityPanel{panels[0], panels[1]}, boxes: c.Boxes, picture: c.Picture, left: c.Left, k: c.K, unknown: c.Unknown}
	return page, [2]*parityPanel{panels[2], panels[3]}, nil
}
