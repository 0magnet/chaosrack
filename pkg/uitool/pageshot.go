package uitool

import (
	"image"
	"image/draw"

	"github.com/0magnet/cdp"
)

// pageShot is the page as it looks now.
func pageShot(c *cdp.Client) (*image.RGBA, error) {
	m, err := c.Screenshot()
	if err != nil {
		return nil, err
	}
	return rgbaOf(m), nil
}

func rgbaOf(m image.Image) *image.RGBA {
	if r, ok := m.(*image.RGBA); ok && r.Rect.Min == (image.Point{}) {
		return r
	}
	r := image.NewRGBA(image.Rect(0, 0, m.Bounds().Dx(), m.Bounds().Dy()))
	draw.Draw(r, r.Rect, m, m.Bounds().Min, draw.Src)
	return r
}
