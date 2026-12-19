package scenemask

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/png" // a mask image is a PNG
)

// Image is a grayscale picture an image mask reads, its luma the level.
type Image struct {
	W, H int
	// Gray is the luma, row 0 the top, W a row.
	Gray []uint8
}

// ImageDecode reads a mask image from a PNG.
func ImageDecode(b []byte) (*Image, error) {
	m, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("mask image: %w", err)
	}
	r := m.Bounds()
	img := &Image{W: r.Dx(), H: r.Dy(), Gray: make([]uint8, r.Dx()*r.Dy())}
	for y := range img.H {
		for x := range img.W {
			img.Gray[y*img.W+x] = color.GrayModel.Convert(m.At(r.Min.X+x, r.Min.Y+y)).(color.Gray).Y
		}
	}
	return img, nil
}

// RGBA is the image as RGBA pixels, row 0 the top, for a texture.
func (m *Image) RGBA() []byte {
	out := make([]byte, len(m.Gray)*4)
	for i, g := range m.Gray {
		out[i*4], out[i*4+1], out[i*4+2], out[i*4+3] = g, g, g, 255
	}
	return out
}

// Sample is the level at s, t, 0 to 1 across and down, between the
// pixels as a GPU's linear sampling with clamped edges reads it.
func (m *Image) Sample(s, t float32) float32 {
	if m.W == 0 || m.H == 0 {
		return 0
	}
	x, y := s*float32(m.W)-0.5, t*float32(m.H)-0.5
	x0, y0 := floor32(x), floor32(y)
	fx, fy := x-x0, y-y0
	at := func(i, j int) float32 {
		i, j = min(max(i, 0), m.W-1), min(max(j, 0), m.H-1)
		return float32(m.Gray[j*m.W+i]) / 255
	}
	i, j := int(x0), int(y0)
	return mix32(mix32(at(i, j), at(i+1, j), fx), mix32(at(i, j+1), at(i+1, j+1), fx), fy)
}
