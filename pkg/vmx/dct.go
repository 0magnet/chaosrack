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
// src/vmxcodec_x86.cpp: VMX_FDCT_8X8_QUANT_ZIG_128,
// VMX_ZIG_INVQUANTIZE_IDCT_8X8_128 and VMX_BROADCAST_DC_8X8_128. Each SSE
// lane is a scalar here, with the same saturating and wrapping 16-bit
// arithmetic, so the results are the same to the bit.

package vmx

// adds is _mm_adds_epi16 on one lane: a sum held to the int16 range.
func adds(a, b int16) int16 { return int16(min(max(int32(a)+int32(b), -32768), 32767)) }

// subs is _mm_subs_epi16 on one lane.
func subs(a, b int16) int16 { return int16(min(max(int32(a)-int32(b), -32768), 32767)) }

// mulhi is _mm_mulhi_epi16 on one lane: the high half of the product.
func mulhi(a, b int16) int16 { return int16((int32(a) * int32(b)) >> 16) } //nolint:gosec // _mm_mulhi_epi16: the high half of a 16 by 16 bit product fits

// mulhiu is _mm_mulhi_epu16 on one lane.
func mulhiu(a, b uint16) uint16 { return uint16((uint32(a) * uint32(b)) >> 16) }

// packs32 is _mm_packs_epi32 on one lane.
func packs32(v int32) int16 { return int16(min(max(v, -32768), 32767)) }

// packus is _mm_packus_epi16 on one lane.
func packus(v int16) byte { return byte(min(max(v, 0), 255)) }

// The forward transform's constants (FDCT_*, src/vmxcodec_common.h), as the
// int16 lanes _mm_set1_epi16 makes of them.
const (
	fdctTan1  int16 = 13036
	fdctTan2  int16 = 27146
	fdctTan3  int16 = 43790 - 65536 // tan(3pi/16) - 1
	fdctSqrt2 int16 = 23170
	// shiftFrwRow and rndFrwRow are SHIFT_FRW_ROW, (3 + 17) - 4, and
	// RND_FRW_ROW: four bits fewer, the quantizer divides by 16.
	shiftFrwRow = 16
	rndFrwRow   = 1 << (shiftFrwRow - 1)
	shiftFrwCol = 3
)

// ftab1 to ftab4 are ftab1_128 to ftab4_128, as int16 lanes.
var ftab = [4][32]int16{
	u16s(16384, 16384, 22725, 19266, 56669, 44129, 42811, 52663,
		16384, 16384, 12873, 4520, 21407, 8867, 19266, 61016,
		16384, 49152, 12873, 42811, 21407, 56669, 19266, 42811,
		49152, 16384, 4520, 19266, 8867, 44129, 4520, 52663),
	u16s(22725, 22725, 31521, 26722, 53237, 35844, 34015, 47681,
		22725, 22725, 17855, 6270, 29692, 12299, 26722, 59266,
		22725, 42811, 17855, 34015, 29692, 53237, 26722, 34015,
		42811, 22725, 6270, 26722, 12299, 35844, 6270, 47681),
	u16s(21407, 21407, 29692, 25172, 53951, 37567, 35844, 48717,
		21407, 21407, 16819, 5906, 27969, 11585, 25172, 59630,
		21407, 44129, 16819, 35844, 27969, 53951, 25172, 35844,
		44129, 21407, 5906, 25172, 11585, 37567, 5906, 48717),
	u16s(19266, 19266, 26722, 22654, 55110, 40364, 38814, 50399,
		19266, 19266, 15137, 5315, 25172, 10426, 22654, 60221,
		19266, 46270, 15137, 38814, 25172, 55110, 22654, 38814,
		46270, 19266, 5315, 22654, 10426, 40364, 5315, 50399),
}

// ftabOfRow is the table each row of the block takes: 1, 2, 3, 4, 1, 4, 3, 2.
var ftabOfRow = [8]*[32]int16{&ftab[0], &ftab[1], &ftab[2], &ftab[3], &ftab[0], &ftab[3], &ftab[2], &ftab[1]}

// u16s is the unsigned shorts of a C table as the signed lanes
// _mm_madd_epi16 reads them as.
func u16s(v ...int) (t [32]int16) {
	for i, x := range v {
		t[i] = int16(uint16(x)) //nolint:gosec // reinterpreted, as the lanes are
	}
	return t
}

// fdctRow is one row of the forward transform: the shuffles, the four
// _mm_madd_epi16 against the row's table, the rounding and the pack.
func fdctRow(x *[8]int16, t *[32]int16) {
	s0, s1, s2, s3 := int32(adds(x[0], x[7])), int32(adds(x[1], x[6])), int32(adds(x[2], x[5])), int32(adds(x[3], x[4]))
	d0, d1, d2, d3 := int32(subs(x[0], x[7])), int32(subs(x[1], x[6])), int32(subs(x[2], x[5])), int32(subs(x[3], x[4]))
	// The lanes are s0 s1 d0 d1 s2 s3 d2 d3, and swapped by halves.
	a := [8]int32{s0, s1, d0, d1, s2, s3, d2, d3}
	b := [8]int32{s2, s3, d2, d3, s0, s1, d0, d1}
	for i := range 4 {
		a0, a1, b0, b1 := a[2*i], a[2*i+1], b[2*i], b[2*i+1]
		temp4 := a0*int32(t[2*i]) + a1*int32(t[2*i+1])
		temp1 := b0*int32(t[8+2*i]) + b1*int32(t[8+2*i+1])
		temp2 := a0*int32(t[16+2*i]) + a1*int32(t[16+2*i+1])
		temp3 := b0*int32(t[24+2*i]) + b1*int32(t[24+2*i+1])
		x[i] = packs32((temp4 + temp1 + rndFrwRow) >> shiftFrwRow)
		x[4+i] = packs32((temp3 + temp2 + rndFrwRow) >> shiftFrwRow)
	}
}

// fdctQuantZig is VMX_FDCT_8X8_QUANT_ZIG_128: the 8 by 8 block at src, rows
// stride apart, plus add, transformed, quantized by matrix (the correction,
// the reciprocal and the scale, 64 each) and put in scan order into out.
//
//nolint:gosec // every conversion wraps or holds, as the SSE lanes do
func fdctQuantZig(src []byte, stride int, matrix *[192]uint16, add int16, out *[64]int16) {
	var blk [8][8]int16
	for j := range 8 {
		var in [8]int16
		for k := range 8 {
			in[k] = int16(src[k*stride+j]) + add
		}
		x0 := subs(in[0], in[7])
		x7 := adds(in[7], in[0])
		x2 := subs(in[2], in[5])
		x5 := adds(in[5], in[2])
		x3 := subs(in[3], in[4])
		x4 := adds(in[4], in[3])
		x1 := subs(in[1], in[6])
		x6 := adds(in[6], in[1])
		tm03 := subs(x7, x4)
		tm12 := subs(x6, x5)
		x4 = adds(x4, x4)
		x5 = adds(x5, x5)
		tp03 := adds(x4, tm03)
		tp12 := adds(x5, tm12)
		x2 <<= (shiftFrwCol + 1)
		x1 <<= (shiftFrwCol + 1)
		tp03 <<= shiftFrwCol
		tp12 <<= shiftFrwCol
		tm03 <<= shiftFrwCol
		tm12 <<= shiftFrwCol
		x3 <<= shiftFrwCol
		x0 <<= shiftFrwCol
		o4 := subs(tp03, tp12)
		diff := subs(x1, x2)
		tp12 = adds(tp12, tp12)
		x2 = adds(x2, x2)
		o0 := adds(tp12, o4)
		sum := adds(x2, diff)
		o6 := subs(mulhi(fdctTan2, tm03), tm12)
		o2 := adds(mulhi(fdctTan2, tm12), tm03)
		tp65 := mulhi(sum, fdctSqrt2)
		o2 |= 1
		o6 |= 1
		tm65 := mulhi(diff, fdctSqrt2)
		tp65 |= 1
		tm465 := subs(x3, tm65)
		tm765 := subs(x0, tp65)
		tp765 := adds(tp65, x0)
		tp465 := adds(tm65, x3)
		tmp3 := adds(mulhi(tm465, fdctTan3), tm465)
		tmp4 := mulhi(tp465, fdctTan1)
		tmp5 := adds(mulhi(tm765, fdctTan3), tm765)
		tmp6 := mulhi(tp765, fdctTan1)
		blk[0][j], blk[1][j] = o0, adds(tmp4, tp765)
		blk[2][j], blk[3][j] = o2, subs(tm765, tmp3)
		blk[4][j], blk[5][j] = o4, adds(tm465, tmp5)
		blk[6][j], blk[7][j] = o6, subs(tmp6, tp465)
	}
	var q [64]int16
	for r := range 8 {
		fdctRow(&blk[r], ftabOfRow[r])
		for c := range 8 {
			i := 8*r + c
			v := blk[r][c]
			a := uint16(v)
			if v < 0 {
				a = uint16(-int32(v)) // _mm_abs_epi16: -32768 stays 0x8000
			}
			a += matrix[i]
			a = mulhiu(a, matrix[64+i])
			a = mulhiu(a, matrix[128+i])
			switch {
			case v < 0:
				q[i] = -int16(a)
			case v == 0:
				q[i] = 0
			default:
				q[i] = int16(a)
			}
		}
	}
	for i, z := range zigzag {
		out[i] = q[z]
	}
}

// The inverse transform's constants (src/vmxcodec_common.h and the
// *_128 tables of src/vmxcodec_x86.cpp).
const (
	shiftInvRow = 11 // SHIFT_INV_ROW, 16 - 5
	shiftInvCol = 6  // SHIFT_INV_COL, 1 + 5
	rndInvRow   = 1024
	rndInvCol   = 32
	rndInvCorr  = 31
	idctTan1    = 13036
	idctTan2    = 27146
	idctTan3    = -21746
	idctCos4    = -19195
)

// tab_i_04_128, tab_i_17_128, tab_i_26_128 and tab_i_35_128.
var (
	tabI04 = [32]int16{16384, 21407, 16384, 8867, 16384, -8867, 16384, -21407,
		16384, 8867, -16384, -21407, -16384, 21407, 16384, -8867,
		22725, 19266, 19266, -4520, 12873, -22725, 4520, -12873,
		12873, 4520, -22725, -12873, 4520, 19266, 19266, -22725}
	tabI17 = [32]int16{22725, 29692, 22725, 12299, 22725, -12299, 22725, -29692,
		22725, 12299, -22725, -29692, -22725, 29692, 22725, -12299,
		31521, 26722, 26722, -6270, 17855, -31521, 6270, -17855,
		17855, 6270, -31521, -17855, 6270, 26722, 26722, -31521}
	tabI26 = [32]int16{21407, 27969, 21407, 11585, 21407, -11585, 21407, -27969,
		21407, 11585, -21407, -27969, -21407, 27969, 21407, -11585,
		29692, 25172, 25172, -5906, 16819, -29692, 5906, -16819,
		16819, 5906, -29692, -16819, 5906, 25172, 25172, -29692}
	tabI35 = [32]int16{19266, 25172, 19266, 10426, 19266, -10426, 19266, -25172,
		19266, 10426, -19266, -25172, -19266, 25172, 19266, -10426,
		26722, 22654, 22654, -5315, 15137, -26722, 5315, -15137,
		15137, 5315, -26722, -15137, 5315, 22654, 22654, -26722}
	tabIOfRow = [8]*[32]int16{&tabI04, &tabI17, &tabI26, &tabI35, &tabI04, &tabI35, &tabI26, &tabI17}
)

// idctRow is one row of the inverse transform: the 0xd8 shuffles make the
// pairs x0 x2, x4 x6, x1 x3 and x5 x7, each multiplied with its quarter of
// the row's table. A row of zeros stays zeros, the rounding being under
// one step.
func idctRow(x *[8]int16, t *[32]int16) {
	if *x == [8]int16{} {
		return
	}
	x0, x1, x2, x3 := int32(x[0]), int32(x[1]), int32(x[2]), int32(x[3])
	x4, x5, x6, x7 := int32(x[4]), int32(x[5]), int32(x[6]), int32(x[7])
	for i := range 4 {
		r1 := x0*int32(t[2*i]) + x2*int32(t[2*i+1]) + rndInvRow + x4*int32(t[8+2*i]) + x6*int32(t[8+2*i+1])
		r0 := x5*int32(t[24+2*i]) + x7*int32(t[24+2*i+1]) + x1*int32(t[16+2*i]) + x3*int32(t[16+2*i+1])
		x[i] = packs32((r1 + r0) >> shiftInvRow)
		x[7-i] = packs32((r1 - r0) >> shiftInvRow)
	}
}

// zigInvQuantIDCT is VMX_ZIG_INVQUANTIZE_IDCT_8X8_128: the block in scan
// order, dequantized by matrix, transformed back, plus add, and written as
// bytes into dst, rows stride apart.
//
//nolint:gosec // every conversion wraps or holds, as the SSE lanes do
func zigInvQuantIDCT(src *[64]int16, matrix *[64]uint16, dst []byte, stride int, add int16) {
	var blk [8][8]int16
	for i, z := range zigzag {
		blk[z>>3][z&7] = int16(int32(src[i])*int32(matrix[z])) >> 4
	}
	for r := range 8 {
		idctRow(&blk[r], tabIOfRow[r])
	}
	for j := range 8 {
		row0, row1, row2, row3 := blk[0][j], blk[1][j], blk[2][j], blk[3][j]
		row4, row5, row6, row7 := blk[4][j], blk[5][j], blk[6][j], blk[7][j]
		r0 := mulhi(row5, idctTan3)
		r1 := mulhi(idctTan3, row3)
		r4 := mulhi(row7, idctTan1)
		r0 = adds(r0, row5)
		r5 := mulhi(idctTan1, row1)
		r1 = adds(r1, row3)
		r0 = adds(r0, row3)
		r2 := subs(row5, r1)
		r7 := mulhi(row6, idctTan2)
		r1 = r0
		r3 := mulhi(idctTan2, row2)
		r5 = subs(r5, row7)
		r4 = adds(r4, row1)
		r0 = adds(r0, r4)
		r0 = adds(r0, 1)
		r4 = subs(r4, r1)
		r6 := r5
		r5 = subs(r5, r2)
		r5 = adds(r5, 1)
		r6 = adds(r6, r2)
		temp7 := r0
		r1 = r4
		r4 = adds(r4, r5)
		r2 = mulhi(idctCos4, r4)
		temp3 := r6
		r1 = subs(r1, r5)
		r7 = adds(r7, row2)
		r3 = subs(r3, row6)
		r0 = mulhi(idctCos4, r1)
		r5 = adds(row4, row0)
		r6 = subs(row0, row4)
		r4 = adds(r4, r2)
		r4 |= 1
		r0 = adds(r0, r1)
		r0 |= 1
		r2 = r5
		r5 = adds(r5, r7)
		r1 = r6
		r5 = adds(r5, rndInvCol)
		r2 = subs(r2, r7)
		r7 = temp7
		r6 = adds(r6, r3)
		r6 = adds(r6, rndInvCol)
		r7 = adds(r7, r5)
		r7 >>= shiftInvCol
		r1 = subs(r1, r3)
		r1 = adds(r1, rndInvCorr)
		r3 = r6
		r2 = adds(r2, rndInvCorr)
		r6 = adds(r6, r4)
		out0 := adds(r7, add)
		r6 >>= shiftInvCol
		out1 := adds(r6, add)
		r7 = r1
		r1 = adds(r1, r0)
		r1 >>= shiftInvCol
		r6 = temp3
		r7 = subs(r7, r0)
		r7 >>= shiftInvCol
		out2 := adds(r1, add)
		r5 = subs(r5, temp7)
		r5 >>= shiftInvCol
		out7 := adds(r5, add)
		r3 = subs(r3, r4)
		r6 = adds(r6, r2)
		r2 = subs(r2, temp3)
		r6 >>= shiftInvCol
		r2 >>= shiftInvCol
		out3 := adds(r6, add)
		r3 >>= shiftInvCol
		out4 := adds(r2, add)
		out5 := adds(r7, add)
		out6 := adds(r3, add)
		dst[j] = packus(out0)
		dst[stride+j] = packus(out1)
		dst[2*stride+j] = packus(out2)
		dst[3*stride+j] = packus(out3)
		dst[4*stride+j] = packus(out4)
		dst[5*stride+j] = packus(out5)
		dst[6*stride+j] = packus(out6)
		dst[7*stride+j] = packus(out7)
	}
}

// broadcastDC is VMX_BROADCAST_DC_8X8_128: a block of its DC alone.
//
//nolint:gosec // short arithmetic, as libvmx's
func broadcastDC(dc int16, dst []byte, stride int, add int16) {
	dc += 4
	dc >>= 3
	dc += add
	v := packus(dc)
	for r := range 8 {
		row := dst[r*stride : r*stride+8]
		for i := range row {
			row[i] = v
		}
	}
}
