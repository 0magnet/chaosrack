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
// Ported to Go from libvmx (github.com/openmediatransport/libvmx at 31724bb):
// the VMX_Encode* and VMX_Decode* entry points and VMX_EncodeSlices and
// VMX_DecodeSlices in src/vmxcodec.cpp, and the pixel format conversions of
// src/vmxcodec_x86.cpp (VMX_UYVYToPlanar, VMX_PlanarToUYVY,
// VMX_YUY2ToPlanar, VMX_PlanarToYUY2, VMX_BGRAToYUV4224, VMX_YUV4224ToBGRA).

package vmx

// pixelFormat is the layout of the picture a call reads or writes.
type pixelFormat int

const (
	pixelUYVY pixelFormat = iota
	pixelUYVA             // UYVY, then an alpha plane of half the stride
	pixelYUY2
	pixelBGRA
	pixelBGRX
)

// The RGB to YUV rows for Y, U and V, R G B each (RGB_YUV_709 and
// RGB_YUV_601, src/vmxcodec_common.h).
var (
	rgbToYUV709 = [3][3]int16{{47, 157, 16}, {-26, -86, 112}, {112, -102, -10}}
	rgbToYUV601 = [3][3]int16{{66, 129, 25}, {-38, -74, 112}, {112, -94, -18}}
	// YUV_RGB_709 and YUV_RGB_601: Y, R from V, G from U, G from V, B from U.
	yuvToRGB709 = [5]int16{19077, 29372, 3494, 8731, 17305}
	yuvToRGB601 = [5]int16{19077, 26149, 6419, 13320, 16525}
)

// strideMin is the shortest row of each format, in bytes.
func (c *Codec) strideMin(f pixelFormat) int {
	if f == pixelBGRA || f == pixelBGRX {
		return c.planes[0].width * 4
	}
	return c.planes[0].width * 2
}

// sizeMin is the bytes a picture of format f takes at stride.
func (c *Codec) sizeMin(f pixelFormat, stride, height int) int {
	n := stride*(height-1) + c.strideMin(f)
	if f == pixelUYVA {
		n = stride*height + (stride>>1)*(height-1) + c.planes[0].width
	}
	return n
}

func (c *Codec) encode(src []byte, stride int, f pixelFormat) error {
	if stride < c.strideMin(f) {
		return ErrStride
	}
	if len(src) < c.sizeMin(f, stride, c.planes[0].height) {
		return ErrShort
	}
	c.streamsReset()
	c.interlaced = false
	c.slicesRun(func(i int) { c.sliceEncode(i, src, stride, f) })
	return nil
}

func (c *Codec) sliceEncode(i int, src []byte, stride int, f pixelFormat) {
	s := &c.slices[i]
	y, u, v, a := &c.planes[0], &c.planes[1], &c.planes[2], &c.planes[3]
	row := src[i*sliceHeight*stride:]
	alpha := false
	switch f {
	case pixelUYVY, pixelUYVA:
		c.packedToPlanar(row, stride, s, 1, 0, 2)
		if f == pixelUYVA {
			alpha = true
			as := stride >> 1
			arow := src[stride*y.height+i*sliceHeight*as:]
			for r := range s.height {
				copy(a.pix[s.offset[3]+r*a.stride:][:a.width], arow[r*as:][:a.width])
			}
		}
	case pixelYUY2:
		c.packedToPlanar(row, stride, s, 0, 1, 3)
	case pixelBGRA, pixelBGRX:
		alpha = f == pixelBGRA
		c.bgraToPlanar(row, stride, s)
	}
	c.planeEncode(y, s)
	c.planeEncode(u, s)
	c.planeEncode(v, s)
	if alpha {
		c.planeEncode(a, s)
	}
}

// packedToPlanar splits a slice of 4:2:2 pairs: Y at yAt and every second
// byte after it, U at uAt and V at vAt of each four.
func (c *Codec) packedToPlanar(src []byte, stride int, s *slice, yAt, uAt, vAt int) {
	y, u, v := &c.planes[0], &c.planes[1], &c.planes[2]
	for r := range s.height {
		in := src[r*stride : r*stride+y.width*2]
		py := y.pix[s.offset[0]+r*y.stride:][:y.width]
		pu := u.pix[s.offset[1]+r*u.stride:][:u.width]
		pv := v.pix[s.offset[2]+r*v.stride:][:v.width]
		for x := range pu {
			q := in[4*x : 4*x+4]
			py[2*x] = q[yAt]
			py[2*x+1] = q[yAt+2]
			pu[x] = q[uAt]
			pv[x] = q[vAt]
		}
	}
}

// planarToPacked is the reverse, over height lines of the planes from the
// line at offs.
func (c *Codec) planarToPacked(dst []byte, stride int, offs [planeCount]int, width, height int, yAt, uAt, vAt int) {
	y, u, v := &c.planes[0], &c.planes[1], &c.planes[2]
	for r := range height {
		out := dst[r*stride : r*stride+width*2]
		py := y.pix[offs[0]+r*y.stride:]
		pu := u.pix[offs[1]+r*u.stride:]
		pv := v.pix[offs[2]+r*v.stride:]
		for x := range width / 2 {
			q := out[4*x : 4*x+4]
			q[yAt] = py[2*x]
			q[yAt+2] = py[2*x+1]
			q[uAt] = pu[x]
			q[vAt] = pv[x]
		}
	}
}

// colorTables are the conversion rows of the codec's color space.
func (c *Codec) colorTables() (*[3][3]int16, *[5]int16) {
	if c.colorSpace == ColorSpaceBT601 {
		return &rgbToYUV601, &yuvToRGB601
	}
	return &rgbToYUV709, &yuvToRGB709
}

// addsu is _mm_adds_epu16 on one lane.
func addsu(a, b uint32) uint32 { return min(a+b, 65535) }

// rgbToY is VMX_ConvertRGBVecU on one lane: unsigned and saturating, as
// the G term passes 32767.
//
//nolint:gosec // _mm_mullo_epi16 and _mm_packus_epi32, as libvmx's
func rgbToY(r, g, b uint16, m *[3]int16) int16 {
	y := uint32(r * uint16(m[0]))
	y = addsu(y, min(uint32(g)*uint32(uint16(m[1])), 65535))
	y = addsu(y, uint32(b*uint16(m[2])))
	y = addsu(y, 128) >> 8
	return int16(addsu(y, 16))
}

// rgbToUV is VMX_ConvertRGBVec on one lane.
func rgbToUV(r, g, b int16, m *[3]int16) int16 {
	v := adds(adds(r*m[0], g*m[1]), b*m[2])
	v = adds(v, 128) >> 8
	return adds(v, 128)
}

// bgraToPlanar is VMX_BGRAToYUV4224 on a slice: Y, U and V of each pair's
// mean, and alpha as it is.
//
//nolint:gosec // the arithmetic is libvmx's, with its widths
func (c *Codec) bgraToPlanar(src []byte, stride int, s *slice) {
	toYUV, _ := c.colorTables()
	y, u, v, a := &c.planes[0], &c.planes[1], &c.planes[2], &c.planes[3]
	for r := range s.height {
		in := src[r*stride : r*stride+y.width*4]
		py := y.pix[s.offset[0]+r*y.stride:][:y.width]
		pu := u.pix[s.offset[1]+r*u.stride:][:u.width]
		pv := v.pix[s.offset[2]+r*v.stride:][:v.width]
		pa := a.pix[s.offset[3]+r*a.stride:][:a.width]
		for x := range pu {
			var su, sv int16
			for k := range 2 {
				p := in[8*x+4*k : 8*x+4*k+4]
				b, g, rr := int16(p[0]), int16(p[1]), int16(p[2])
				py[2*x+k] = packus(rgbToY(uint16(rr), uint16(g), uint16(b), &toYUV[0]))
				pa[2*x+k] = p[3]
				su += rgbToUV(rr, g, b, &toYUV[1])
				sv += rgbToUV(rr, g, b, &toYUV[2])
			}
			pu[x] = packus(su >> 1)
			pv[x] = packus(sv >> 1)
		}
	}
}

// planarToBGRA is VMX_YUV4224ToBGRA over height lines of the planes from
// the line at offs, alpha from the alpha plane.
//
//nolint:gosec // the arithmetic is libvmx's, with its widths
func (c *Codec) planarToBGRA(dst []byte, stride int, offs [planeCount]int, width, height int) {
	_, t := c.colorTables()
	y, u, v, a := &c.planes[0], &c.planes[1], &c.planes[2], &c.planes[3]
	for r := range height {
		out := dst[r*stride : r*stride+width*4]
		py := y.pix[offs[0]+r*y.stride:]
		pu := u.pix[offs[1]+r*u.stride:]
		pv := v.pix[offs[2]+r*v.stride:]
		pa := a.pix[offs[3]+r*a.stride:]
		for x := range width {
			yy := int16(py[x])
			if yy < 16 {
				yy = 0 // _mm_subs_epu8
			} else {
				yy -= 16
			}
			uu := int16(pu[x>>1]) - 128
			vv := int16(pv[x>>1]) - 128
			yy = mulhi(yy<<6, t[0])
			rr := adds(mulhi(vv<<6, t[1]), yy)
			b := adds(mulhi(uu<<7, t[4]), yy)
			g := subs(subs(yy, mulhi(uu<<6, t[2])), mulhi(vv<<6, t[3]))
			q := out[4*x : 4*x+4]
			q[0] = packus(adds(b, 8) >> 4)
			q[1] = packus(adds(g, 8) >> 4)
			q[2] = packus(adds(rr, 8) >> 4)
			q[3] = pa[x]
		}
	}
}

// EncodeUYVY encodes a UYVY picture, rows stride bytes apart
// (VMX_EncodeUYVY). Append then writes it out.
func (c *Codec) EncodeUYVY(src []byte, stride int) error { return c.encode(src, stride, pixelUYVY) }

// EncodeUYVA encodes a UYVY picture followed by its alpha plane, whose rows
// are half the stride apart (VMX_EncodeUYVA).
func (c *Codec) EncodeUYVA(src []byte, stride int) error { return c.encode(src, stride, pixelUYVA) }

// EncodeYUY2 encodes a YUY2 picture (VMX_EncodeYUY2).
func (c *Codec) EncodeYUY2(src []byte, stride int) error { return c.encode(src, stride, pixelYUY2) }

// EncodeBGRA encodes a BGRA picture with its alpha (VMX_EncodeBGRA).
func (c *Codec) EncodeBGRA(src []byte, stride int) error { return c.encode(src, stride, pixelBGRA) }

// EncodeBGRX encodes a BGRA picture without its alpha (VMX_EncodeBGRX).
func (c *Codec) EncodeBGRX(src []byte, stride int) error { return c.encode(src, stride, pixelBGRX) }

func (c *Codec) decode(dst []byte, stride int, f pixelFormat) error {
	if stride < c.strideMin(f) {
		return ErrStride
	}
	if len(dst) < c.sizeMin(f, stride, c.planes[0].height) {
		return ErrShort
	}
	c.streamsReset()
	if f == pixelBGRX {
		fillBytes(c.planes[3].pix[:c.planes[0].stride*c.planes[0].height], 255)
	}
	c.slicesRun(func(i int) { c.sliceDecode(i, dst, stride, f) })
	return nil
}

func fillBytes(b []byte, v byte) {
	for i := range b {
		b[i] = v
	}
}

func (c *Codec) sliceDecode(i int, dst []byte, stride int, f pixelFormat) {
	s := &c.slices[i]
	y, u, v, a := &c.planes[0], &c.planes[1], &c.planes[2], &c.planes[3]
	c.planeDecode(y, s)
	c.planeDecode(u, s)
	c.planeDecode(v, s)
	if f == pixelUYVA || f == pixelBGRA {
		c.planeDecode(a, s)
	}
	row := dst[i*sliceHeight*stride:]
	switch f {
	case pixelUYVY, pixelUYVA:
		c.planarToPacked(row, stride, s.offset, y.width, s.height, 1, 0, 2)
		if f == pixelUYVA {
			as := stride >> 1
			arow := dst[stride*y.height+i*sliceHeight*as:]
			for r := range s.height {
				copy(arow[r*as:][:a.width], a.pix[s.offset[3]+r*a.stride:][:a.width])
			}
		}
	case pixelYUY2:
		c.planarToPacked(row, stride, s.offset, y.width, s.height, 0, 1, 3)
	case pixelBGRA, pixelBGRX:
		c.planarToBGRA(row, stride, s.offset, y.width, s.height)
	}
}

// DecodeUYVY decodes the loaded frame into a UYVY picture (VMX_DecodeUYVY).
func (c *Codec) DecodeUYVY(dst []byte, stride int) error { return c.decode(dst, stride, pixelUYVY) }

// DecodeUYVA decodes into UYVY followed by the alpha plane, whose rows are
// half the stride apart (VMX_DecodeUYVA). The frame must carry alpha.
func (c *Codec) DecodeUYVA(dst []byte, stride int) error { return c.decode(dst, stride, pixelUYVA) }

// DecodeYUY2 decodes into a YUY2 picture (VMX_DecodeYUY2).
func (c *Codec) DecodeYUY2(dst []byte, stride int) error { return c.decode(dst, stride, pixelYUY2) }

// DecodeBGRA decodes into BGRA with the frame's alpha (VMX_DecodeBGRA). The
// frame must carry alpha.
func (c *Codec) DecodeBGRA(dst []byte, stride int) error { return c.decode(dst, stride, pixelBGRA) }

// DecodeBGRX decodes into BGRA with alpha 255 (VMX_DecodeBGRX).
func (c *Codec) DecodeBGRX(dst []byte, stride int) error { return c.decode(dst, stride, pixelBGRX) }

func (c *Codec) previewDecode(dst []byte, stride int, f pixelFormat) error {
	w, h := c.previewW, c.previewH
	if f == pixelBGRA || f == pixelBGRX {
		if stride < w*4 {
			return ErrStride
		}
	} else if stride < w*2 {
		return ErrStride
	}
	need := stride*(h-1) + w*2
	switch f {
	case pixelUYVA:
		need = stride*h + (stride>>1)*(h-1) + w
	case pixelBGRA, pixelBGRX:
		need = stride*(h-1) + w*4
	}
	if len(dst) < need {
		return ErrShort
	}
	c.streamsReset()
	alpha := f == pixelUYVA || f == pixelBGRA
	for i := range c.slices {
		s := &c.slices[i]
		c.planePreview(&c.planes[0], s)
		c.planePreview(&c.planes[1], s)
		c.planePreview(&c.planes[2], s)
		if alpha {
			c.planePreview(&c.planes[3], s)
		}
	}
	var top [planeCount]int
	switch f {
	case pixelUYVY:
		c.planarToPacked(dst, stride, top, w, h, 1, 0, 2)
	case pixelUYVA:
		c.planarToPacked(dst, stride, top, w, h, 1, 0, 2)
		a := &c.planes[3]
		as := stride >> 1
		for r := range h {
			copy(dst[stride*h+r*as:][:w], a.pix[r*a.stride:][:w])
		}
	case pixelYUY2:
		c.planarToPacked(dst, stride, top, w, h, 0, 1, 3)
	case pixelBGRX:
		fillBytes(c.planes[3].pix[:c.planes[0].stride*h], 255)
		c.planarToBGRA(dst, stride, top, w, h)
	case pixelBGRA:
		c.planarToBGRA(dst, stride, top, w, h)
	}
	return nil
}

// DecodePreviewUYVY decodes the loaded frame's DC alone into a UYVY
// picture of PreviewSize (VMX_DecodePreviewUYVY). A frame of DC alone, as
// an OMT preview carries, decodes only this way.
func (c *Codec) DecodePreviewUYVY(dst []byte, stride int) error {
	return c.previewDecode(dst, stride, pixelUYVY)
}

// DecodePreviewUYVA is DecodePreviewUYVY with the alpha plane after it.
func (c *Codec) DecodePreviewUYVA(dst []byte, stride int) error {
	return c.previewDecode(dst, stride, pixelUYVA)
}

// DecodePreviewYUY2 is DecodePreviewUYVY into YUY2.
func (c *Codec) DecodePreviewYUY2(dst []byte, stride int) error {
	return c.previewDecode(dst, stride, pixelYUY2)
}

// DecodePreviewBGRA is DecodePreviewUYVY into BGRA with alpha.
func (c *Codec) DecodePreviewBGRA(dst []byte, stride int) error {
	return c.previewDecode(dst, stride, pixelBGRA)
}

// DecodePreviewBGRX is DecodePreviewUYVY into BGRA with alpha 255.
func (c *Codec) DecodePreviewBGRX(dst []byte, stride int) error {
	return c.previewDecode(dst, stride, pixelBGRX)
}
