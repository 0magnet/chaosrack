//go:build linux

package videoin

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"sync"
	"unsafe"

	"golang.org/x/sys/unix"
)

// V4L2 capture, by memory mapped streaming, as a USB camera (UVC) gives
// it. Structures and numbers from linux/videodev2.h and the V4L2 API
// (https://docs.kernel.org/userspace-api/media/v4l/capture.c.html).
//
// Written without a camera to try it on: the y4m and ffmpeg sources are
// what was tested.

const (
	v4l2BufTypeVideoCapture = 1
	v4l2MemoryMMAP          = 1
	v4l2FieldAny            = 0
	v4l2CapVideoCapture     = 0x00000001
	v4l2CapStreaming        = 0x04000000
	v4l2CapDeviceCaps       = 0x80000000
	v4l2PixFmtYUYV          = 'Y' | 'U'<<8 | 'Y'<<16 | 'V'<<24
	v4l2PixFmtMJPEG         = 'M' | 'J'<<8 | 'P'<<16 | 'G'<<24
	v4l2Buffers             = 4
)

// v4l2Capability is struct v4l2_capability.
type v4l2Capability struct {
	Driver       [16]byte
	Card         [32]byte
	BusInfo      [32]byte
	Version      uint32
	Capabilities uint32
	DeviceCaps   uint32
	Reserved     [3]uint32
}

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

// v4l2StreamParm is struct v4l2_streamparm with its capture member.
type v4l2StreamParm struct {
	Type         uint32
	Capability   uint32
	CaptureMode  uint32
	Numerator    uint32
	Denominator  uint32
	ExtendedMode uint32
	ReadBuffers  uint32
	_            [200 - 24]byte
}

// v4l2RequestBuffers is struct v4l2_requestbuffers.
type v4l2RequestBuffers struct {
	Count, Type, Memory, Capabilities uint32
	Flags                             uint8
	_                                 [3]uint8
}

// v4l2Timecode is struct v4l2_timecode.
type v4l2Timecode struct {
	Type, Flags                     uint32
	Frames, Seconds, Minutes, Hours uint8
	Userbits                        [4]uint8
}

// v4l2Buffer is struct v4l2_buffer. M is the union of offset, userptr,
// planes and fd, as wide as a pointer.
type v4l2Buffer struct {
	Index, Type, BytesUsed, Flags, Field uint32
	Timestamp                            unix.Timeval
	Timecode                             v4l2Timecode
	Sequence, Memory                     uint32
	M                                    uintptr
	Length, Reserved2                    uint32
	RequestFD                            int32
}

// The ioctls, as _IOR, _IOW and _IOWR make them.
func ioc(dir, nr, size uintptr) uintptr { return dir<<30 | size<<16 | 'V'<<8 | nr }

var (
	vidiocQueryCap  = ioc(2, 0, unsafe.Sizeof(v4l2Capability{}))
	vidiocSFmt      = ioc(3, 5, unsafe.Sizeof(v4l2Format{}))
	vidiocReqBufs   = ioc(3, 8, unsafe.Sizeof(v4l2RequestBuffers{}))
	vidiocQueryBuf  = ioc(3, 9, unsafe.Sizeof(v4l2Buffer{}))
	vidiocQBuf      = ioc(3, 15, unsafe.Sizeof(v4l2Buffer{}))
	vidiocDQBuf     = ioc(3, 17, unsafe.Sizeof(v4l2Buffer{}))
	vidiocStreamOn  = ioc(1, 18, 4)
	vidiocStreamOff = ioc(1, 19, 4)
	vidiocSParm     = ioc(3, 22, unsafe.Sizeof(v4l2StreamParm{}))
)

func ioctl[T any](fd int, req uintptr, arg *T) error {
	for {
		_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), req, uintptr(unsafe.Pointer(arg))) //nolint:gosec // the kernel fills arg, laid out as it wants
		if errno == unix.EINTR {
			continue
		}
		if errno != 0 {
			return errno
		}
		return nil
	}
}

// device is a V4L2 camera streaming into mapped buffers.
type device struct {
	latest
	fd     int
	bufs   [][]byte
	w, h   int
	format uint32
	stop   chan struct{}
	done   chan struct{}
	once   sync.Once
}

func deviceOpen(path string) (Source, error) {
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.ENOENT) {
			return nil, fmt.Errorf("%s: no such camera", path)
		}
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	d := &device{fd: fd, stop: make(chan struct{}), done: make(chan struct{})}
	if err := d.setup(); err != nil {
		d.release()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	go d.run()
	return d, nil
}

// setup asks for 640 by 480 YUYV at 30 frames a second, takes what the
// driver gives (YUYV or MJPEG), maps the buffers and starts streaming.
func (d *device) setup() error {
	var c v4l2Capability
	if err := ioctl(d.fd, vidiocQueryCap, &c); err != nil {
		return fmt.Errorf("not a V4L2 device: %w", err)
	}
	caps := c.Capabilities
	if caps&v4l2CapDeviceCaps != 0 {
		caps = c.DeviceCaps
	}
	if caps&v4l2CapVideoCapture == 0 || caps&v4l2CapStreaming == 0 {
		return errors.New("not a capture device that streams")
	}
	var f v4l2Format
	for _, pf := range []uint32{v4l2PixFmtYUYV, v4l2PixFmtMJPEG} {
		f = v4l2Format{Type: v4l2BufTypeVideoCapture}
		pix := (*v4l2PixFormat)(unsafe.Pointer(&f.Fmt[0])) //nolint:gosec // the union's pix member, as the kernel lays it out
		*pix = v4l2PixFormat{Width: WidthMax, Height: HeightMax, PixelFormat: pf, Field: v4l2FieldAny}
		if err := ioctl(d.fd, vidiocSFmt, &f); err != nil {
			return fmt.Errorf("VIDIOC_S_FMT: %w", err)
		}
		if pix.PixelFormat == v4l2PixFmtYUYV || pix.PixelFormat == v4l2PixFmtMJPEG {
			break
		}
	}
	pix := (*v4l2PixFormat)(unsafe.Pointer(&f.Fmt[0])) //nolint:gosec // the union's pix member, as the kernel lays it out
	if pix.PixelFormat != v4l2PixFmtYUYV && pix.PixelFormat != v4l2PixFmtMJPEG {
		return fmt.Errorf("the camera gives %q, and only YUYV and MJPEG are read", fourCC(pix.PixelFormat))
	}
	d.w, d.h, d.format = int(pix.Width), int(pix.Height), pix.PixelFormat
	parm := v4l2StreamParm{Type: v4l2BufTypeVideoCapture, Numerator: 1, Denominator: FPS}
	_ = ioctl(d.fd, vidiocSParm, &parm) //nolint:errcheck // a camera that keeps its own rate still works
	req := v4l2RequestBuffers{Count: v4l2Buffers, Type: v4l2BufTypeVideoCapture, Memory: v4l2MemoryMMAP}
	if err := ioctl(d.fd, vidiocReqBufs, &req); err != nil {
		return fmt.Errorf("VIDIOC_REQBUFS: %w", err)
	}
	if req.Count < 2 {
		return errors.New("the camera gives too few buffers")
	}
	for i := range req.Count {
		b := v4l2Buffer{Index: i, Type: v4l2BufTypeVideoCapture, Memory: v4l2MemoryMMAP}
		if err := ioctl(d.fd, vidiocQueryBuf, &b); err != nil {
			return fmt.Errorf("VIDIOC_QUERYBUF: %w", err)
		}
		m, err := unix.Mmap(d.fd, int64(uint32(b.M)), int(b.Length), unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED) //nolint:gosec // the offset is the union's low 32 bits
		if err != nil {
			return fmt.Errorf("mmap: %w", err)
		}
		d.bufs = append(d.bufs, m)
		if err := ioctl(d.fd, vidiocQBuf, &b); err != nil {
			return fmt.Errorf("VIDIOC_QBUF: %w", err)
		}
	}
	typ := int32(v4l2BufTypeVideoCapture)
	if err := ioctl(d.fd, vidiocStreamOn, &typ); err != nil {
		return fmt.Errorf("VIDIOC_STREAMON: %w", err)
	}
	return nil
}

func fourCC(v uint32) string {
	return string([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)}) //nolint:gosec // one byte each, as the four letters are packed
}

// run takes each frame the camera fills until Close.
func (d *device) run() {
	defer close(d.done)
	fds := []unix.PollFd{{Fd: int32(d.fd), Events: unix.POLLIN}} //nolint:gosec // a file descriptor
	for {
		select {
		case <-d.stop:
			return
		default:
		}
		n, err := unix.Poll(fds, 200)
		if errors.Is(err, unix.EINTR) || n == 0 {
			continue
		}
		if err != nil {
			d.fail(fmt.Errorf("camera: poll: %w", err))
			return
		}
		b := v4l2Buffer{Type: v4l2BufTypeVideoCapture, Memory: v4l2MemoryMMAP}
		if err := ioctl(d.fd, vidiocDQBuf, &b); err != nil {
			if errors.Is(err, unix.EAGAIN) {
				continue
			}
			d.fail(fmt.Errorf("camera: VIDIOC_DQBUF: %w", err))
			return
		}
		if int(b.Index) < len(d.bufs) {
			raw := d.bufs[b.Index][:min(int(b.BytesUsed), len(d.bufs[b.Index]))]
			if f := d.convert(raw); f != nil {
				d.put(f)
			}
		}
		if err := ioctl(d.fd, vidiocQBuf, &b); err != nil {
			d.fail(fmt.Errorf("camera: VIDIOC_QBUF: %w", err))
			return
		}
	}
}

// convert is a filled buffer as a frame, nil for one that cannot be read.
func (d *device) convert(raw []byte) *Frame {
	if d.format == v4l2PixFmtMJPEG {
		m, err := jpeg.Decode(bytes.NewReader(MJPEGWithTables(raw)))
		if err != nil {
			return nil
		}
		return frameOf(m)
	}
	if len(raw) < 2*d.w*d.h {
		return nil
	}
	return YUYVFrame(raw, d.w, d.h)
}

// frameOf is a decoded picture as a frame, scaled to fit.
func frameOf(m image.Image) *Frame {
	b := m.Bounds()
	w, h := FitSize(b.Dx(), b.Dy())
	f := &Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	yc, ok := m.(*image.YCbCr)
	for y := range h {
		sy := b.Min.Y + y*b.Dy()/h
		for x := range w {
			sx := b.Min.X + x*b.Dx()/w
			o := 4 * (y*w + x)
			if ok {
				yi, ci := yc.YOffset(sx, sy), yc.COffset(sx, sy)
				// JPEG is full range (JFIF), which image/color converts.
				r, g, bb := color.YCbCrToRGB(yc.Y[yi], yc.Cb[ci], yc.Cr[ci])
				f.Pix[o], f.Pix[o+1], f.Pix[o+2], f.Pix[o+3] = r, g, bb, 255
				continue
			}
			r, g, bb, _ := m.At(sx, sy).RGBA()
			f.Pix[o], f.Pix[o+1], f.Pix[o+2], f.Pix[o+3] = byte(r>>8), byte(g>>8), byte(bb>>8), 255 //nolint:gosec // 16-bit color to 8
		}
	}
	return f
}

func (d *device) Close() error {
	d.once.Do(func() {
		close(d.stop)
		<-d.done
		d.release()
	})
	return nil
}

// release stops streaming and frees what setup made.
func (d *device) release() {
	typ := int32(v4l2BufTypeVideoCapture)
	_ = ioctl(d.fd, vidiocStreamOff, &typ) //nolint:errcheck // closing anyway
	for _, b := range d.bufs {
		_ = unix.Munmap(b) //nolint:errcheck // closing anyway
	}
	d.bufs = nil
	_ = unix.Close(d.fd) //nolint:errcheck // closing anyway
}
