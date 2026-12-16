// Package videoout writes the rack's frames as live video: YUV4MPEG2 (y4m)
// or raw RGB to a pipe or a file, for ffmpeg or OBS to take, or straight
// to a V4L2 output device such as v4l2loopback's /dev/videoN on Linux, or
// as a PipeWire video source node (pipewire_linux.go), or as an Open Media
// Transport source (omt.go).
//
//	chaosrack render ... --video-out - | ffmpeg -i - -f v4l2 /dev/video0
package videoout

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Format is how frames are written.
type Format int

// The formats.
const (
	FormatY4M      Format = iota // YUV4MPEG2, 4:2:0, which ffmpeg reads from a pipe as it is
	FormatRGB24                  // raw RGB, three bytes a pixel, which needs -f rawvideo -pix_fmt rgb24 -s WxH
	FormatV4L2                   // YUYV 4:2:2 to a V4L2 output device
	FormatPipeWire               // a PipeWire video source node, in the layout its consumer asks for
	FormatOMT                    // an Open Media Transport source, VMX1 video and the rack's sound
)

// frameSink takes whole frames, three bytes a pixel, w by h.
type frameSink interface {
	frame(rgb []byte, w, h int) error
	Close() error
}

// Writer writes w by h frames at fps.
type Writer struct {
	sink   frameSink // a PipeWire stream; out and buf are nil
	out    io.WriteCloser
	buf    *bufio.Writer
	format Format
	w, h   int
	fps    int
	header bool
	frame  []byte
}

// Open writes to target: "-" for standard output, a path under /dev/ named
// video for a V4L2 device, pipewire or pipewire:NAME for a PipeWire video
// source node, omt or omt:NAME for an Open Media Transport source, or a
// file, raw RGB if it ends in .rgb or .raw and y4m otherwise.
func Open(target string, w, h, fps int) (*Writer, error) {
	if w < 2 || h < 2 || fps < 1 {
		return nil, fmt.Errorf("video out: %dx%d at %d fps", w, h, fps)
	}
	w, h = w&^1, h&^1 // 4:2:0 and 4:2:2 take whole pairs of pixels
	v := &Writer{w: w, h: h, fps: fps}
	if name, ok := omtTarget(target); ok {
		s, err := omtOpen(name, fps)
		if err != nil {
			return nil, err
		}
		v.sink, v.format = s, FormatOMT
		return v, nil
	}
	if name, ok := pipewireTarget(target); ok {
		s, err := pipewireOpen(name, w, h, fps)
		if err != nil {
			return nil, err
		}
		v.sink, v.format = s, FormatPipeWire
		return v, nil
	}
	switch {
	case target == "-":
		v.out = nopCloser{os.Stdout}
	case strings.HasPrefix(target, "/dev/") && strings.HasPrefix(filepath.Base(target), "video"):
		out, err := v4l2Open(target, w, h, fps)
		if err != nil {
			return nil, err
		}
		v.out, v.format = out, FormatV4L2
	default:
		f, err := os.Create(target) //nolint:gosec // the file the operator named
		if err != nil {
			return nil, err
		}
		v.out = f
		if ext := strings.ToLower(filepath.Ext(target)); ext == ".rgb" || ext == ".raw" {
			v.format = FormatRGB24
		}
	}
	v.buf = bufio.NewWriterSize(v.out, 1<<20)
	return v, nil
}

// Size is the size of the frames written, each side made even.
func (v *Writer) Size() (w, h int) { return v.w, v.h }

// Frame writes one frame of rgb, three bytes a pixel, sw by sh: scaled to
// the writer's size by the nearest pixel where it is another.
func (v *Writer) Frame(rgb []byte, sw, sh int) error {
	if len(rgb) < 3*sw*sh || sw < 1 || sh < 1 {
		return errors.New("video out: a frame smaller than it says")
	}
	if sw != v.w || sh != v.h {
		rgb = scale(rgb, sw, sh, v.w, v.h)
	}
	switch v.format {
	case FormatPipeWire, FormatOMT:
		return v.sink.frame(rgb, v.w, v.h)
	case FormatRGB24:
		_, err := v.buf.Write(rgb[:3*v.w*v.h])
		return err
	case FormatV4L2:
		v.frame = yuyv(v.frame, rgb, v.w, v.h)
		_, err := v.out.Write(v.frame) // a device takes a frame a write
		return err
	}
	if !v.header {
		v.header = true
		if _, err := fmt.Fprintf(v.buf, "YUV4MPEG2 W%d H%d F%d:1 Ip A1:1 C420jpeg\n", v.w, v.h, v.fps); err != nil {
			return err
		}
	}
	v.frame = i420(v.frame, rgb, v.w, v.h)
	if _, err := io.WriteString(v.buf, "FRAME\n"); err != nil {
		return err
	}
	if _, err := v.buf.Write(v.frame); err != nil {
		return err
	}
	return v.buf.Flush() // a live reader takes each frame as it comes
}

// Close flushes and closes the output.
func (v *Writer) Close() error {
	if v.sink != nil {
		return v.sink.Close()
	}
	err := v.buf.Flush()
	if cerr := v.out.Close(); err == nil {
		err = cerr
	}
	return err
}

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// ycc is BT.601's limited range Y, Cb and Cr of a pixel, as y4m and V4L2
// take them by default (ITU-R BT.601, section 2.5.4).
func ycc(r, g, b int) (y, cb, cr byte) {
	yy := (66*r + 129*g + 25*b + 128) >> 8
	u := (-38*r - 74*g + 112*b + 128) >> 8
	vv := (112*r - 94*g - 18*b + 128) >> 8
	return byte(yy + 16), byte(u + 128), byte(vv + 128) //nolint:gosec // 16 to 240 for any 0 to 255 input
}

// i420 is rgb as planar 4:2:0: Y, then Cb and Cr averaged over 2 by 2.
func i420(dst, rgb []byte, w, h int) []byte {
	n := w * h
	dst = grow(dst, n+n/2)
	yp, up, vp := dst[:n], dst[n:n+n/4], dst[n+n/4:]
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			var su, sv int
			for _, d := range [4]int{0, 1, w, w + 1} {
				i := y*w + x + d
				Y, U, V := ycc(int(rgb[3*i]), int(rgb[3*i+1]), int(rgb[3*i+2]))
				yp[i] = Y
				su += int(U)
				sv += int(V)
			}
			c := (y/2)*(w/2) + x/2
			up[c], vp[c] = byte(su/4), byte(sv/4) //nolint:gosec // the mean of four bytes
		}
	}
	return dst
}

// yuyv is rgb as packed 4:2:2, Y0 Cb Y1 Cr for each pair of pixels.
func yuyv(dst, rgb []byte, w, h int) []byte {
	dst = grow(dst, 2*w*h)
	for i := 0; i < w*h; i += 2 {
		y0, u0, v0 := ycc(int(rgb[3*i]), int(rgb[3*i+1]), int(rgb[3*i+2]))
		y1, u1, v1 := ycc(int(rgb[3*i+3]), int(rgb[3*i+4]), int(rgb[3*i+5]))
		dst[2*i], dst[2*i+1] = y0, byte((int(u0)+int(u1))/2)   //nolint:gosec // the mean of two bytes
		dst[2*i+2], dst[2*i+3] = y1, byte((int(v0)+int(v1))/2) //nolint:gosec // the mean of two bytes
	}
	return dst
}

func grow(b []byte, n int) []byte {
	if cap(b) < n {
		return make([]byte, n)
	}
	return b[:n]
}

// scale is rgb, sw by sh, resampled to w by h by the nearest pixel.
func scale(rgb []byte, sw, sh, w, h int) []byte {
	out := make([]byte, 3*w*h)
	for y := range h {
		sy := y * sh / h
		for x := range w {
			sx := x * sw / w
			copy(out[3*(y*w+x):3*(y*w+x)+3], rgb[3*(sy*sw+sx):])
		}
	}
	return out
}

// Sound reports whether the output carries sound, which goes to Audio.
func (v *Writer) Sound() bool { return v.format == FormatOMT }

// Audio sends stereo samples at rate with the video, where it carries
// sound; elsewhere it does nothing.
func (v *Writer) Audio(left, right []float32, rate int) error {
	if o, ok := v.sink.(*omtSink); ok {
		return o.audioSend(left, right, rate)
	}
	return nil
}
