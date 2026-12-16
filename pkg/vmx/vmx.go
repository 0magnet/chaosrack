// MIT License
//
// Copyright (c) 2025 Open Media Transport Contributors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// Ported to Go from libvmx (github.com/openmediatransport/libvmx at 31724bb),
// src/vmxcodec.cpp and src/vmxcodec_common.h.

// Package vmx is the VMX1 video codec of Open Media Transport, in pure Go:
// an intra-frame DCT codec of 8-bit 4:2:2 pictures, with an optional alpha
// plane, ported from libvmx.
//
// The encoder writes the same bytes as libvmx's and the decoder makes the same
// pixels, for the formats ported here: UYVY, UYVA, YUY2, BGRA and BGRX in,
// and those and the 1/8 preview out. Interlaced pictures and the 16-bit
// formats (P216, PA16) are not ported. The vmxref build tag runs the tests
// against libvmx itself (vmxref_test.go).
package vmx

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"runtime"
	"sync"
)

// Profile sets the bit rate the encoder aims for and the DC's precision
// (VMX_PROFILE, src/vmxcodec.h).
type Profile int

// The profiles. ProfileDefault is ProfileHQ; libomtnet's own default is
// ProfileOMTSQ (codecs/OMTVMX1Codec.cs, OMTVMX1Codec's constructor).
const (
	ProfileDefault Profile = 0
	ProfileLQ      Profile = 33
	ProfileSQ      Profile = 66
	ProfileHQ      Profile = 99
	ProfileOMTLQ   Profile = 133
	ProfileOMTSQ   Profile = 166
	ProfileOMTHQ   Profile = 199
)

// ColorSpace is the matrix between RGB and YUV (VMX_COLORSPACE).
// ColorSpaceUndefined is BT.601 below 720 lines and BT.709 from 720.
type ColorSpace int

// The color spaces.
const (
	ColorSpaceUndefined ColorSpace = 0
	ColorSpaceBT601     ColorSpace = 601
	ColorSpaceBT709     ColorSpace = 709
)

// The codec's limits and fixed sizes (src/vmxcodec.h, src/vmxcodec_common.h).
const (
	sliceHeight   = 16
	qualityCount  = 25
	planeCount    = 4
	widthMin      = 16
	heightMin     = 16
	widthMax      = 7680
	heightMax     = 4320
	omtQualityMin = 52
	qualityMax    = 98
)

// The first byte of an encoded frame (VMX_CODEC_FORMAT).
const (
	codecFormatProgressive = 1
	codecFormatInterlaced  = 2
	codecFormatExtended    = 3
)

// Errors.
var (
	ErrSize       = errors.New("vmx: the picture must be 16x16 to 7680x4320 with an even width")
	ErrStride     = errors.New("vmx: the stride is shorter than a row")
	ErrShort      = errors.New("vmx: the buffer is smaller than the picture")
	ErrFormat     = errors.New("vmx: not a VMX frame")
	ErrSlices     = errors.New("vmx: the frame's slice count is not this codec's size")
	ErrOverflow   = errors.New("vmx: the frame's data runs past its end")
	ErrInterlaced = errors.New("vmx: interlaced frames are not supported")
)

// bitrateRow is a row of VMX_BITRATE_TABLE: profile, the lines it starts at,
// the target in Mbps, the DC shift, the lowest quality and the threads.
type bitrateRow struct{ profile, lines, mbps, dcShift, qualityMin, threads int }

// bitrateTable is VMX_BITRATE_TABLE, the highest resolutions first.
var bitrateTable = [...]bitrateRow{
	{99, 4320, 1320, 0, 80, 8}, {199, 4320, 1200, 0, omtQualityMin, 8},
	{66, 4320, 660, 3, 60, 8}, {166, 4320, 600, 3, omtQualityMin, 8},
	{33, 4320, 440, 3, 60, 8}, {133, 4320, 400, 3, omtQualityMin, 8},
	{99, 2160, 800, 0, 80, 4}, {199, 2160, 600, 0, omtQualityMin, 4},
	{66, 2160, 400, 3, 60, 4}, {166, 2160, 300, 3, omtQualityMin, 4},
	{33, 2160, 266, 3, 60, 4}, {133, 2160, 200, 3, omtQualityMin, 4},
	{99, 1440, 504, 0, 80, 4}, {199, 1440, 450, 0, omtQualityMin, 4},
	{66, 1440, 252, 3, 60, 4}, {166, 1440, 300, 0, omtQualityMin, 4},
	{33, 1440, 168, 3, 60, 4}, {133, 1440, 120, 3, omtQualityMin, 4},
	{99, 1080, 260, 0, 80, 2}, {199, 1080, 260, 0, omtQualityMin, 2},
	{66, 1080, 130, 3, 60, 2}, {166, 1080, 200, 0, omtQualityMin, 2},
	{33, 1080, 86, 3, 60, 2}, {133, 1080, 86, 3, omtQualityMin, 2},
	{99, 720, 136, 0, 80, 2}, {199, 720, 136, 0, omtQualityMin, 2},
	{66, 720, 68, 3, 60, 2}, {166, 720, 68, 3, omtQualityMin, 2},
	{33, 720, 45, 3, 60, 2}, {133, 720, 45, 3, omtQualityMin, 2},
	{99, 0, 72, 0, 80, 2}, {199, 0, 72, 0, omtQualityMin, 2},
	{66, 0, 36, 3, 60, 2}, {166, 0, 36, 3, omtQualityMin, 2},
	{33, 0, 24, 3, 60, 2}, {133, 0, 24, 3, omtQualityMin, 2},
}

// quantMatrixDefault is VMX_DEFAULT_QUANTIZATION_MATRIX, in raster order.
var quantMatrixDefault = [64]uint16{
	16, 16, 19, 22, 26, 27, 29, 34,
	16, 16, 22, 24, 27, 29, 34, 37,
	19, 22, 26, 27, 29, 34, 34, 38,
	22, 22, 26, 27, 29, 34, 37, 40,
	22, 26, 27, 29, 32, 35, 40, 48,
	26, 27, 29, 32, 35, 40, 48, 58,
	26, 27, 29, 34, 38, 46, 56, 69,
	27, 29, 35, 38, 46, 56, 69, 83,
}

// zigzag is VMX_ZIGZAG: the raster index of each place in the scan.
var zigzag = [64]uint8{
	0, 1, 8, 16, 9, 2, 3, 10,
	17, 24, 32, 25, 18, 11, 4, 5,
	12, 19, 26, 33, 40, 48, 41, 34,
	27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36,
	29, 22, 15, 23, 30, 37, 44, 51,
	58, 59, 52, 45, 38, 31, 39, 46,
	53, 60, 61, 54, 47, 55, 62, 63,
}

// qualitySteps is VMX_QUALITY: the quantizer's scale at each preset.
var qualitySteps = [qualityCount]int{1, 2, 3, 4, 5, 6, 7, 8, 10, 12, 14, 16, 18, 20, 22, 24, 28, 32, 36, 40, 44, 48, 52, 56, 64}

// stream is VMX_SLICE_DATA: one slice's DC or AC bits, written or read.
type stream struct {
	buf      []byte
	pos      int // StreamPos, from the start of buf
	length   int // StreamLength, as a loaded frame gave it
	max      int // MaxStreamLength
	bitsLeft int
	temp     uint64 // bits being written
	tempRead uint64 // bits being read
}

// slice is VMX_SLICE_SET: sixteen lines of every plane.
type slice struct {
	dc, ac stream
	offset [planeCount]int // where the slice starts in each plane
	height int             // PixelSize.height: lines of picture, not padding
}

// plane is VMX_PLANE.
type plane struct {
	index  int
	width  int
	height int
	stride int
	pix    []byte
}

// Codec is a VMX_INSTANCE: an encoder and decoder of one picture size. Its
// methods are not safe to call at once from several goroutines.
type Codec struct {
	profile      Profile
	colorSpace   ColorSpace
	interlaced   bool
	quality      int
	qualityMin   int
	dcShift      int
	bytesMin     int // TargetBytesPerFrameMin
	bytesMax     int // TargetBytesPerFrameMax
	threads      int
	decodeMatrix [qualityCount][64]uint16
	encodeMatrix [qualityCount][192]uint16
	preset       int // the index of the matrices in use
	planes       [planeCount]plane
	slices       []slice
	alignedH     int
	previewW     int
	previewH     int
}

// New is a codec of width by height pictures, which must be 16x16 to
// 7680x4320 with an even width (VMX_Create).
func New(width, height int, profile Profile, colorSpace ColorSpace) (*Codec, error) {
	if width < widthMin || width > widthMax || height < heightMin || height > heightMax || width%2 != 0 {
		return nil, ErrSize
	}
	if profile == ProfileDefault {
		profile = ProfileHQ
	}
	if colorSpace == ColorSpaceUndefined {
		colorSpace = ColorSpaceBT601
		if height >= 720 {
			colorSpace = ColorSpaceBT709
		}
	}
	c := &Codec{profile: profile, colorSpace: colorSpace, qualityMin: 80, threads: 2}
	for _, row := range bitrateTable {
		if Profile(row.profile) == profile && height >= row.lines {
			c.qualityMin, c.dcShift, c.threads = row.qualityMin, row.dcShift, row.threads
			c.bytesMin, c.bytesMax = bitrateBytes(row.mbps, true), bitrateBytes(row.mbps, false)
			break
		}
	}
	n := runtime.NumCPU()
	if height >= 4320 && n >= 16 {
		c.threads = 16
	} else if height >= 2160 && height < 4320 && n >= 8 {
		c.threads = 8
	}
	for i := range qualityCount {
		for y := range 64 {
			q := quantMatrixDefault[y]
			if y != 0 {
				q = uint16(int(quantMatrixDefault[y]) * qualitySteps[i]) //nolint:gosec // at most 83*64
			}
			c.decodeMatrix[i][y] = q
			c.encodeMatrix[i][y], c.encodeMatrix[i][y+64], c.encodeMatrix[i][y+128] = reciprocal(q)
		}
	}
	strideOf := func(w int) int { return (w + 7) &^ 7 }
	c.planes[0] = plane{index: 0, width: width, height: height, stride: strideOf(width)}
	c.planes[1] = plane{index: 1, width: width / 2, height: height, stride: strideOf(width / 2)}
	c.planes[2] = plane{index: 2, width: width / 2, height: height, stride: strideOf(width / 2)}
	c.planes[3] = plane{index: 3, width: width, height: height, stride: strideOf(width)}
	c.previewW, c.previewH = width>>3, height>>3
	c.previewW += c.previewW & 1
	c.alignedH = (height + sliceHeight - 1) &^ (sliceHeight - 1)
	planeLen := c.planes[0].stride * c.alignedH * 2
	for p, fill := range [planeCount]byte{0, 128, 128, 255} {
		c.planes[p].pix = make([]byte, planeLen)
		if fill != 0 {
			for i := range c.planes[p].pix {
				c.planes[p].pix[i] = fill
			}
		}
	}
	dcLen := c.planes[0].stride * sliceHeight * 2
	acLen := c.planes[0].stride * sliceHeight * 4
	protection := acLen >> 3
	c.slices = make([]slice, c.alignedH/sliceHeight)
	var offsets [planeCount]int
	for i := range c.slices {
		s := &c.slices[i]
		s.dc = stream{buf: filled(dcLen + streamSlack), max: dcLen}
		s.ac = stream{buf: filled(acLen + streamSlack), max: acLen - protection}
		s.height = sliceHeight
		if i == len(c.slices)-1 {
			s.height = sliceHeight - (c.alignedH - height)
		}
		s.offset = offsets
		for p := range offsets {
			offsets[p] += c.planes[p].stride * sliceHeight
		}
	}
	c.streamsReset()
	c.QualitySet(80)
	return c, nil
}

// filled is n bytes of 0xFF, as libvmx fills its streams so that a corrupt
// frame cannot read past them.
func filled(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = 0xFF
	}
	return b
}

// bitrateBytes is VMX_CalculateBitrate: a target in Mbps as bytes a frame,
// at 60 frames a second, 5% under or over. The float32 steps are libvmx's.
func bitrateBytes(mbps int, under bool) int {
	t := float32(mbps)
	t /= 60 * 8
	t *= 1048576
	if under {
		t = float32(float64(t) * 0.95)
	} else {
		t = float32(float64(t) * 1.05)
	}
	return int(t)
}

// flss is the position of val's highest set bit, from 1 (flss).
func flss(val uint16) int { return bits.Len16(val) }

// reciprocal is createReciprocal: the rounding, reciprocal and scale that
// divide by divisor with two multiplications.
func reciprocal(divisor uint16) (correction, recip, scale uint16) {
	b := flss(divisor) - 1
	r := 2*8 + b
	fq := uint32(1<<r) / uint32(divisor) //nolint:gosec // r is 16 to 32
	fr := uint32(1<<r) % uint32(divisor) //nolint:gosec // r is 16 to 32
	c := divisor / 2
	switch {
	case fr == 0:
		fq >>= 1
		r--
	case fr <= uint32(divisor/2):
		c++
	default:
		fq++
	}
	return c, uint16(fq), uint16(1 << (2*8*2 - r)) //nolint:gosec // libvmx keeps the low 16 bits
}

// qualityPick is VMX_SetQualityInternal: the preset at q or above, and q
// moved to it. A q below 36 keeps the finest preset and its own value, as
// libvmx does.
func (c *Codec) qualityPick(q int) {
	index := 0
	for i, step := range qualitySteps {
		if step >= 100-q {
			q, index = 100-step, i
			break
		}
	}
	c.quality, c.preset = q, index
}

// QualitySet sets the quality of the next frame, 0 to 100, within the
// profile's lowest and 98 (VMX_SetQuality). Set before each frame, it
// overrides the bit rate targeting.
func (c *Codec) QualitySet(q int) {
	q = min(q, qualityMax)
	q = max(q, c.qualityMin)
	c.qualityPick(q)
}

// Quality is the quality the encoder is at, which the bit rate targeting
// moves from frame to frame (VMX_GetQuality).
func (c *Codec) Quality() int { return c.quality }

// EncodingParameters are the frame sizes in bytes the encoder aims between,
// its lowest quality and its DC shift: 0 for 11-bit DC to 3 for 8-bit
// (VMX_GetEncodingParameters).
func (c *Codec) EncodingParameters() (bytesMin, bytesMax, qualityMin, dcShift int) {
	return c.bytesMin, c.bytesMax, c.qualityMin, c.dcShift
}

// EncodingParametersSet sets them, from the next frame
// (VMX_SetEncodingParameters).
func (c *Codec) EncodingParametersSet(bytesMin, bytesMax, qualityMin, dcShift int) {
	c.bytesMin, c.bytesMax, c.qualityMin, c.dcShift = bytesMin, bytesMax, qualityMin, dcShift
}

// Threads is how many goroutines a frame is coded on (VMX_GetThreads).
func (c *Codec) Threads() int { return c.threads }

// ThreadsSet sets it; n below 1 is ignored (VMX_SetThreads).
func (c *Codec) ThreadsSet(n int) {
	if n > 0 {
		c.threads = n
	}
}

// Size is the picture's width and height.
func (c *Codec) Size() (width, height int) { return c.planes[0].width, c.planes[0].height }

// PreviewSize is the size of the 1/8 preview: the size over 8, the width
// made even (VMX_DecodePreviewBGRA).
func (c *Codec) PreviewSize() (width, height int) { return c.previewW, c.previewH }

// ColorSpace is the matrix the codec converts RGB with.
func (c *Codec) ColorSpace() ColorSpace { return c.colorSpace }

// streamReset is VMX_ResetData.
func (s *stream) reset() {
	s.pos, s.bitsLeft, s.temp = 0, 64, 0
	s.tempRead = s.load64(0)
}

// streamsReset is VMX_ResetStream.
func (c *Codec) streamsReset() {
	for i := range c.slices {
		c.slices[i].ac.reset()
		c.slices[i].dc.reset()
	}
}

// slicesRun runs f on every slice, the slices shared among the codec's
// threads in runs, as VMX_EncodePlanes and VMX_DecodePlanes share them.
func (c *Codec) slicesRun(f func(i int)) {
	n := min(c.threads, len(c.slices))
	per := len(c.slices) / n
	var wg sync.WaitGroup
	for t := range n {
		start, count := t*per, per
		if t == n-1 {
			count = len(c.slices) - start
		}
		wg.Go(func() {
			for i := start; i < start+count; i++ {
				f(i)
			}
		})
	}
	wg.Wait()
}

// EncodedPreviewLength is how much of the last frame Append wrote the
// preview needs: the header and the DC (VMX_GetEncodedPreviewLength).
func (c *Codec) EncodedPreviewLength() int {
	n := 3
	if c.dcShift > 0 {
		n = 5
	}
	for i := range c.slices {
		n += c.slices[i].dc.pos + 4
	}
	return n
}

// Append appends the frame last encoded to dst, and moves the quality for
// the next frame toward the profile's bit rate (VMX_SaveTo).
func (c *Codec) Append(dst []byte) []byte {
	start := len(dst)
	format := byte(codecFormatProgressive)
	if c.interlaced {
		format = codecFormatInterlaced
	}
	//nolint:gosec // libvmx stores these in a byte each; 270 slices is 14, read back as 270
	if c.dcShift > 0 {
		dst = append(dst, codecFormatExtended, byte(c.dcShift), format, byte(c.quality), byte(len(c.slices)))
	} else {
		dst = append(dst, format, byte(c.quality), byte(len(c.slices)))
	}
	for i := range c.slices {
		dst = appendStream(dst, &c.slices[i].dc)
	}
	for i := range c.slices {
		dst = appendStream(dst, &c.slices[i].ac)
	}
	c.bitrateAdjust(len(dst) - start)
	return dst
}

func appendStream(dst []byte, s *stream) []byte {
	n := uint32(s.pos) //nolint:gosec // a slice's stream is far below 4 GB
	dst = binary.LittleEndian.AppendUint32(dst, n)
	return append(dst, s.buf[:s.pos]...)
}

// bitrateAdjust is VMX_AdjustBitrate: quality up when a frame came out under
// the target, down when over.
func (c *Codec) bitrateAdjust(n int) {
	if n == 0 || c.bytesMin == 0 || c.bytesMax == 0 {
		return
	}
	q, qMin := c.quality, c.qualityMin
	switch {
	case n < c.bytesMin:
		switch {
		case q < qMin:
			c.QualitySet(qMin)
		case q < 76:
			c.QualitySet(q + 4)
		case q < 92:
			c.QualitySet(q + 2)
		case q < 99:
			c.QualitySet(q + 1)
		}
	case n > c.bytesMax:
		switch {
		case q > 92:
			c.QualitySet(q - 1)
		case q > qMin:
			c.QualitySet(q - 2)
		default:
			c.QualitySet(qMin)
		}
	}
}

// Load takes a compressed frame to decode (VMX_LoadFrom). A frame of DC
// alone, a preview, decodes only as a preview.
func (c *Codec) Load(data []byte) error {
	if len(data) < 5 {
		return ErrOverflow
	}
	f := data[0]
	if f != codecFormatProgressive && f != codecFormatInterlaced && f != codecFormatExtended {
		return ErrFormat
	}
	offset, dcShift := 0, 0
	if f == codecFormatExtended {
		offset, dcShift = 2, int(data[1])
	}
	format := int(data[offset]) - 1
	sliceCount := int(data[offset+2])
	if sliceCount == 14 && len(c.slices) == 270 {
		sliceCount = 270 // 4320 lines, stored in a byte
	}
	if sliceCount != len(c.slices) {
		return fmt.Errorf("%w: %d, not %d", ErrSlices, sliceCount, len(c.slices))
	}
	if format != 0 {
		// VMX_ConfigureInterlaced takes interlace only at 480, 576 and 1080.
		if h := c.planes[0].height; h == 480 || h == 576 || h == 1080 {
			return ErrInterlaced
		}
	}
	c.qualityPick(int(data[offset+1]))
	b := data[3+offset:]
	read := func(s *stream) error {
		if len(b) < 4 {
			return ErrOverflow
		}
		n := int(uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24)
		b = b[4:]
		if n > len(b) || n > s.max {
			return ErrOverflow
		}
		copy(s.buf, b[:n])
		s.length = n
		b = b[n:]
		return nil
	}
	for i := range c.slices {
		if err := read(&c.slices[i].dc); err != nil {
			return err
		}
	}
	if len(b) > 0 {
		for i := range c.slices {
			if err := read(&c.slices[i].ac); err != nil {
				return err
			}
		}
	}
	c.interlaced = false
	c.dcShift = dcShift
	return nil
}
