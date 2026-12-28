//go:build !js

package videoin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"  // a kind of still picture
	_ "image/jpeg" // another
	_ "image/png"  // another
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // another
)

// still is one picture as a camera that never changes.
type still struct{ latest }

func (s *still) Close() error { return nil }

// stillSeqs is what the numbers of stills begin at, each its own, so that none is
// taken for the one before it.
const stillSeqs = 1 << 42

var stillsOpened atomic.Uint64

// stillPixelsMost is the largest picture read, in pixels: four times this in bytes
// are held while it is scaled down. The largest cameras of phones make 200 million.
const stillPixelsMost = 200_000_000

// stillConvertWait is how long ffmpeg may take over one picture.
const stillConvertWait = 20 * time.Second

// OpenStill is the picture at path as a camera: turned as its EXIF says, scaled down
// to what a camera gives, and black where it is transparent. AVIF, and WebP that
// moves, go through ffmpeg.
func OpenStill(path string) (Source, error) {
	b, err := os.ReadFile(path) //nolint:gosec // the file the operator named
	if err != nil {
		return nil, err
	}
	m, err := stillDecode(b)
	way := orientation(b)
	if err != nil && !errors.Is(err, errStillLarge) {
		if converted, cerr := stillConvert(path); cerr == nil {
			m, err = stillDecode(converted)
			way = 1 // ffmpeg turns it
		}
	}
	if err != nil {
		return nil, fmt.Errorf("the picture: %w", err)
	}
	s := &still{latest{seq: stillSeqs + stillsOpened.Add(1)}}
	s.put(stillFrame(m, way))
	return s, nil
}

var errStillLarge = errors.New("it is too large")

func stillDecode(b []byte) (image.Image, error) {
	of, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if of.Width <= 0 || of.Height <= 0 || of.Width > stillPixelsMost/of.Height {
		return nil, errStillLarge
	}
	m, _, err := image.Decode(bytes.NewReader(b))
	return m, err
}

// stillConvert is the first frame of the picture at path as a PNG, by ffmpeg.
func stillConvert(path string) ([]byte, error) {
	bin, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), stillConvertWait)
	defer cancel()
	return exec.CommandContext(ctx, bin, "-nostdin", "-loglevel", "error", "-protocol_whitelist", "file", "-i", "file:"+path, //nolint:gosec // the file the operator named, as one argument
		"-frames:v", "1", "-f", "image2pipe", "-c:v", "png", "-").Output()
}

// stillFrame is m as a frame, turned by way of orientation.
func stillFrame(m image.Image, way int) *Frame {
	w, h := m.Bounds().Dx(), m.Bounds().Dy()
	if way >= 5 {
		w, h = h, w
	}
	w, h = FitSize(w, h)
	lying := image.Rect(0, 0, w, h)
	if way >= 5 {
		lying = image.Rect(0, 0, h, w)
	}
	small := image.NewRGBA(lying)
	draw.Draw(small, small.Rect, image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.BiLinear.Scale(small, small.Rect, m, m.Bounds(), draw.Over, nil)
	f := &Frame{W: w, H: h, Pix: make([]byte, 4*w*h), Still: true}
	for y := range h {
		for x := range w {
			sx, sy := orientedFrom(way, x, y, w, h)
			copy(f.Pix[4*(y*w+x):4*(y*w+x)+4], small.Pix[small.PixOffset(sx, sy):])
		}
	}
	return f
}

// orientedFrom is where in the picture as it is stored the pixel x, y of it upright,
// w by h, comes from.
func orientedFrom(way, x, y, w, h int) (sx, sy int) {
	switch way {
	case 2:
		return w - 1 - x, y
	case 3:
		return w - 1 - x, h - 1 - y
	case 4:
		return x, h - 1 - y
	case 5:
		return y, x
	case 6:
		return y, w - 1 - x
	case 7:
		return h - 1 - y, w - 1 - x
	case 8:
		return h - 1 - y, x
	}
	return x, y
}
