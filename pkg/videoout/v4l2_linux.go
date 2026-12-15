//go:build linux

package videoout

import (
	"fmt"
	"io"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// The V4L2 constants this needs, from linux/videodev2.h.
const (
	v4l2BufTypeVideoOutput = 2
	v4l2FieldNone          = 1
	v4l2ColorspaceSRGB     = 8
	v4l2PixFmtYUYV         = 'Y' | 'U'<<8 | 'Y'<<16 | 'V'<<24
)

// v4l2PixFormat is struct v4l2_pix_format.
type v4l2PixFormat struct {
	Width, Height, PixelFormat, Field, BytesPerLine, SizeImage, Colorspace, Priv uint32
	Flags, YcbcrEnc, Quantization, XferFunc                                      uint32
}

// v4l2Format is struct v4l2_format: the type, then a 200 byte union whose
// members hold pointers, so it starts at a pointer's alignment.
type v4l2Format struct {
	Type uint32
	_    [unsafe.Sizeof(uintptr(0)) - 4]byte
	Fmt  [200]byte
}

// vidiocSFmt is VIDIOC_S_FMT, _IOWR('V', 5, struct v4l2_format).
var vidiocSFmt = 3<<30 | unsafe.Sizeof(v4l2Format{})<<16 | 'V'<<8 | 5

// v4l2Open sets an output device to w by h YUYV and gives it for writing,
// a frame a write, as v4l2loopback takes them.
func v4l2Open(dev string, w, h, _ int) (io.WriteCloser, error) {
	f, err := os.OpenFile(dev, os.O_RDWR, 0) //nolint:gosec // the device the operator named
	if err != nil {
		return nil, err
	}
	var vf v4l2Format
	vf.Type = v4l2BufTypeVideoOutput
	pix := (*v4l2PixFormat)(unsafe.Pointer(&vf.Fmt[0])) //nolint:gosec // the union's pix member, as the kernel lays it out
	*pix = v4l2PixFormat{
		Width: uint32(w), Height: uint32(h), PixelFormat: v4l2PixFmtYUYV, Field: v4l2FieldNone, //nolint:gosec // sizes from flags, small
		BytesPerLine: uint32(2 * w), SizeImage: uint32(2 * w * h), Colorspace: v4l2ColorspaceSRGB, //nolint:gosec // sizes from flags, small
	}
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, f.Fd(), vidiocSFmt, uintptr(unsafe.Pointer(&vf))); errno != 0 { //nolint:gosec // an ioctl takes the struct's address
		f.Close() //nolint:errcheck,gosec // the error is the ioctl's
		return nil, fmt.Errorf("%s: VIDIOC_S_FMT: %w (is it a v4l2loopback device?)", dev, errno)
	}
	return f, nil
}
