//go:build unix && !android && !ios

package x11panel

import (
	"errors"
	"fmt"
	"image"
	"math/bits"

	"github.com/jezek/xgb/xproto"
)

// pixelFormat is how the server lays out a pixel of the window's visual in a
// ZPixmap image.
type pixelFormat struct {
	depth      byte
	bitsEach   int // bits a pixel: 16, 24 or 32
	pad        int // a scanline is a multiple of this many bits
	msbFirst   bool
	shift      [3]int // red, green, blue
	width      [3]int
	plainBGRX  bool // 32 bits, least significant byte first, 8 bits a color
	maxRequest int  // the largest request, in bytes
}

func pixelFormatOf(s *xproto.SetupInfo, scr *xproto.ScreenInfo) (pixelFormat, error) {
	p := pixelFormat{depth: scr.RootDepth, msbFirst: s.ImageByteOrder == xproto.ImageOrderMSBFirst,
		maxRequest: int(s.MaximumRequestLength) * 4}
	for _, f := range s.PixmapFormats {
		if f.Depth == scr.RootDepth {
			p.bitsEach, p.pad = int(f.BitsPerPixel), int(f.ScanlinePad)
		}
	}
	var vis *xproto.VisualInfo
	for _, d := range scr.AllowedDepths {
		for i, v := range d.Visuals {
			if v.VisualId == scr.RootVisual {
				vis = &d.Visuals[i]
			}
		}
	}
	if vis == nil || (vis.Class != xproto.VisualClassTrueColor && vis.Class != xproto.VisualClassDirectColor) {
		return p, errors.New("the screen's visual is not true color")
	}
	if p.bitsEach != 16 && p.bitsEach != 24 && p.bitsEach != 32 {
		return p, fmt.Errorf("%d bits a pixel is not supported", p.bitsEach)
	}
	for i, m := range []uint32{vis.RedMask, vis.GreenMask, vis.BlueMask} {
		p.shift[i], p.width[i] = bits.TrailingZeros32(m), bits.OnesCount32(m)
	}
	p.plainBGRX = p.bitsEach == 32 && !p.msbFirst && p.shift == [3]int{16, 8, 0} && p.width == [3]int{8, 8, 8}
	return p, nil
}

// stride is the bytes in a scanline w pixels wide.
func (p pixelFormat) stride(w int) int {
	b := w * p.bitsEach
	if p.pad > 0 {
		b = (b + p.pad - 1) / p.pad * p.pad
	}
	return b / 8
}

// pixel is the value of an opaque color in this format.
func (p pixelFormat) pixel(r, g, b uint8) uint32 {
	var v uint32
	for c, x := range [3]uint8{r, g, b} {
		v |= uint32(x) >> (8 - p.width[c]) << p.shift[c] //nolint:gosec // widths are at most 8
	}
	return v
}

// convert writes r of img into dst in the server's layout, stride bytes a
// row, with origin at dst's first byte. img is opaque, so its premultiplied
// channels are the colors.
func (p pixelFormat) convert(dst []byte, stride int, img *image.RGBA, r image.Rectangle, origin image.Point) {
	each := p.bitsEach / 8
	for y := r.Min.Y; y < r.Max.Y; y++ {
		src := img.Pix[img.PixOffset(r.Min.X, y):img.PixOffset(r.Max.X, y)]
		row := dst[(y-origin.Y)*stride+(r.Min.X-origin.X)*each:]
		if p.plainBGRX {
			row = row[:len(src)]
			for i := 0; i+3 < len(src); i += 4 {
				row[i], row[i+1], row[i+2], row[i+3] = src[i+2], src[i+1], src[i], 0
			}
			continue
		}
		for i, j := 0, 0; i+3 < len(src); i, j = i+4, j+each {
			v := p.pixel(src[i], src[i+1], src[i+2])
			for k := range each {
				at := k
				if p.msbFirst {
					at = each - 1 - k
				}
				row[j+at] = byte(v >> (8 * k)) //nolint:gosec // a byte of the pixel
			}
		}
	}
}
