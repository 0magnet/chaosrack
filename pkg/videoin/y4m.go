package videoin

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// The y4m (YUV4MPEG2) format, as ffmpeg and mjpegtools write it: a header
// line, then each frame a FRAME line and the planes, Y, then Cb and Cr.
// https://wiki.multimedia.cx/index.php/YUV4MPEG2

// y4mChroma is how a y4m file's chroma planes are subsampled.
type y4mChroma int

const (
	y4m420 y4mChroma = iota
	y4m422
	y4m444
	y4mMono
)

// y4mReader reads a y4m stream's frames into RGBA, scaled down to fit
// WidthMax by HeightMax.
type y4mReader struct {
	r           *bufio.Reader
	w, h        int // the file's size
	ow, oh      int // the frames' size
	cw, ch      int // a chroma plane's size
	chroma      y4mChroma
	fpsN, fpsD  int
	planes      []byte
	xmap, xcmap []int
}

// errY4MHeader is a stream that does not start with a y4m header.
var errY4MHeader = errors.New("not a y4m stream (no YUV4MPEG2 header)")

// y4mOpen reads r's header.
func y4mOpen(r io.Reader) (*y4mReader, error) {
	br := bufio.NewReaderSize(r, 1<<16)
	line, err := br.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("y4m header: %w", err)
	}
	fields := strings.Fields(line)
	if len(fields) == 0 || fields[0] != "YUV4MPEG2" {
		return nil, errY4MHeader
	}
	y := &y4mReader{r: br, fpsN: FPS, fpsD: 1}
	for _, f := range fields[1:] {
		if len(f) < 2 {
			continue
		}
		v := f[1:]
		switch f[0] {
		case 'W':
			y.w = y4mNumber(v)
		case 'H':
			y.h = y4mNumber(v)
		case 'F':
			if n, d, ok := strings.Cut(v, ":"); ok {
				fn := y4mNumber(n)
				fd := y4mNumber(d)
				if fn > 0 && fd > 0 {
					y.fpsN, y.fpsD = fn, fd
				}
			}
		case 'C':
			switch {
			case strings.HasPrefix(v, "420") && !strings.Contains(v, "p1"):
				y.chroma = y4m420
			case v == "422":
				y.chroma = y4m422
			case v == "444":
				y.chroma = y4m444
			case v == "mono":
				y.chroma = y4mMono
			default:
				return nil, fmt.Errorf("y4m colorspace %s: only 8 bit 420, 422, 444 and mono are read", v)
			}
		}
	}
	if y.w <= 0 || y.h <= 0 || y.w > 1<<14 || y.h > 1<<14 {
		return nil, fmt.Errorf("y4m size %dx%d", y.w, y.h)
	}
	switch y.chroma {
	case y4m420:
		y.cw, y.ch = (y.w+1)/2, (y.h+1)/2
	case y4m422:
		y.cw, y.ch = (y.w+1)/2, y.h
	case y4m444:
		y.cw, y.ch = y.w, y.h
	}
	y.ow, y.oh = FitSize(y.w, y.h)
	y.planes = make([]byte, y.w*y.h+2*y.cw*y.ch)
	y.xmap, y.xcmap = make([]int, y.ow), make([]int, y.ow)
	for x := range y.ow {
		y.xmap[x] = x * y.w / y.ow
		y.xcmap[x] = y.xmap[x] * y.cw / y.w
	}
	return y, nil
}

// fps is the file's frame rate.
func (y *y4mReader) fps() float64 { return float64(y.fpsN) / float64(y.fpsD) }

// next reads the next frame; io.EOF at the end of the stream.
func (y *y4mReader) next() (*Frame, error) {
	line, err := y.r.ReadSlice('\n')
	if err != nil {
		if errors.Is(err, io.EOF) && len(line) == 0 {
			return nil, io.EOF
		}
		return nil, fmt.Errorf("y4m frame header: %w", err)
	}
	if !bytes.HasPrefix(line, []byte("FRAME")) {
		return nil, fmt.Errorf("y4m: a frame starts %q, not FRAME", line[:min(len(line), 16)])
	}
	if _, err := io.ReadFull(y.r, y.planes); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, io.EOF // a frame cut short at the end
		}
		return nil, err
	}
	f := &Frame{W: y.ow, H: y.oh, Pix: make([]byte, 4*y.ow*y.oh)}
	yp := y.planes[:y.w*y.h]
	up := y.planes[y.w*y.h : y.w*y.h+y.cw*y.ch]
	vp := y.planes[y.w*y.h+y.cw*y.ch:]
	for oy := range y.oh {
		sy := oy * y.h / y.oh
		cy := sy * y.ch / y.h
		o := 4 * oy * y.ow
		for ox := range y.ow {
			l := int(yp[sy*y.w+y.xmap[ox]])
			cb, cr := 128, 128
			if y.chroma != y4mMono {
				ci := cy*y.cw + y.xcmap[ox]
				cb, cr = int(up[ci]), int(vp[ci])
			}
			f.Pix[o], f.Pix[o+1], f.Pix[o+2] = YCbCrToRGB(l, cb, cr)
			f.Pix[o+3] = 255
			o += 4
		}
	}
	return f, nil
}

// YCbCrToRGB is a BT.601 limited range color in RGB, as a camera and a
// y4m file give it.
func YCbCrToRGB(l, cb, cr int) (r, g, b byte) {
	c := 298 * (l - 16)
	d, e := cb-128, cr-128
	return clampByte((c + 409*e + 128) >> 8), clampByte((c - 100*d - 208*e + 128) >> 8), clampByte((c + 516*d + 128) >> 8)
}

func clampByte(v int) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

// y4mNumber is a header field's number, 0 where it is not one: the size is
// checked after, and a rate of 0 keeps FPS.
func y4mNumber(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
