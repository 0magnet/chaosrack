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
// VMX_EncodePlaneInternal128, VMX_DecodePlaneInternal128 and
// VMX_DecodePlanePreviewInternal in src/vmxcodec_x86.cpp, and the bit
// reading and writing macros of src/vmxcodec_common.h. Shift counts are
// masked to six bits, as x86 masks them, so a stream decodes as in libvmx.

package vmx

import (
	"encoding/binary"
	"math/bits"
)

// streamSlack is room past a stream's end for the eight-byte loads and
// stores the bit reader and writer make there.
const streamSlack = 16

// load64 is the eight bytes at off, big-endian, as libvmx loads TempRead.
func (s *stream) load64(off int) uint64 {
	return binary.BigEndian.Uint64(s.buf[off : off+8])
}

// emit32 is EmitBits32: four whole bytes out once 32 bits are waiting.
func (s *stream) emit32() {
	if s.bitsLeft < 33 {
		binary.BigEndian.PutUint64(s.buf[s.pos:s.pos+8], s.temp)
		s.temp <<= 32
		s.pos += 4
		s.bitsLeft += 32
	}
}

// flushWrite is FlushRemainingBits: the last bits out, to a whole byte.
func (s *stream) flushWrite() {
	if s.bitsLeft < 64 {
		for n := 64 - s.bitsLeft; n > 0; n -= 8 {
			s.buf[s.pos] = byte(s.temp >> 56)
			s.pos++
			s.temp <<= 8
		}
		s.bitsLeft = 64
		s.temp = 0
	}
}

// put is EncodeValue: input's Exp-Golomb code, input being its own code.
func (s *stream) put(input uint64) {
	s.bitsLeft -= golombLength(input)
	s.temp |= input << (uint(s.bitsLeft) & 63)
}

// golombLength is GolombLengthLut, and the same rule past its end, where
// libvmx would read beyond the table.
func golombLength(input uint64) int {
	if input < uint64(len(golombLengthLut)) {
		return int(golombLengthLut[input])
	}
	return 2*bits.Len64(input) - 1
}

// putZeros is EncodeZeros: a run of n zeros, n above 0.
func (s *stream) putZeros(n uint32) {
	bc := bits.Len32(n)
	s.temp |= bitsLeftLookup[s.bitsLeft]
	s.bitsLeft -= bc + bc
	s.temp |= uint64(n) << (uint(s.bitsLeft) & 63)
}

// putZerosSmall is EncodeZerosSmall: a run under 64, 0 writing nothing.
func (s *stream) putZerosSmall(n uint64) {
	z := golombZeroCodeLut[n]
	s.bitsLeft -= int(z.length) //nolint:gosec // at most 12
	s.temp |= z.value << (uint(s.bitsLeft) & 63)
}

// putDC is EncodeDC: a DC's difference from the last one's.
func (s *stream) putDC(val int32) {
	if val == 0 {
		s.bitsLeft -= 2
		s.temp |= uint64(3) << (uint(s.bitsLeft) & 63)
		return
	}
	input := uint32((val+val)^(val>>15)) + 1 //nolint:gosec // as libvmx's unsigned input
	s.put(uint64(input))
}

// magSignPlusOne is Get2MagSignPlusOneV on one lane: a coefficient as the
// code of its magnitude and sign.
func magSignPlusOne(v int16) int16 {
	return (adds(v, v) ^ (v >> 15)) + 1
}

// planeEncode is VMX_EncodePlaneInternal128: plane p's sixteen lines of
// slice s, into its DC and AC streams.
//
//nolint:gosec // the arithmetic is libvmx's, with its widths
func (c *Codec) planeEncode(p *plane, s *slice) {
	matrix := &c.encodeMatrix[c.preset]
	dcShift := uint(c.dcShift)
	dcRound := int16(0)
	if dcShift > 0 {
		dcRound = 1 << (dcShift - 1)
	}
	add := int16(0)
	if p.index == 0 || p.index == 3 {
		add = -128
	}
	dc, ac := &s.dc, &s.ac
	var block, codes [64]int16
	var numZeros uint32
	var dcPred int16
	base := s.offset[p.index]
	for y := 0; y < sliceHeight; y += 8 {
		for x := 0; x < p.stride; x += 8 {
			fdctQuantZig(p.pix[base+y*p.stride+x:], p.stride, matrix, add, &block)
			d := (block[0] + dcRound) >> dcShift
			var mask uint64
			for i := 1; i < 64; i++ {
				if block[i] != 0 {
					mask |= 1 << i
				}
			}
			dc.putDC(int32(d) - int32(dcPred))
			dc.emit32()
			dcPred = d
			if mask == 0 {
				numZeros += 64
				continue
			}
			for i := range codes {
				codes[i] = magSignPlusOne(block[i])
			}
			nz := bits.TrailingZeros64(mask)
			ac.putZeros(numZeros + uint32(nz))
			pos := nz
			ac.emit32()
			ac.put(uint64(int64(codes[pos])))
			pos++
			mask >>= uint(nz)
			mask >>= 1
			ac.emit32()
			for mask != 0 {
				nz = bits.TrailingZeros64(mask)
				ac.putZerosSmall(uint64(nz))
				pos += nz
				ac.put(uint64(int64(codes[pos])))
				pos++
				mask >>= uint(nz + 1)
				ac.emit32()
			}
			numZeros = uint32(64 - pos)
		}
	}
	if numZeros != 0 {
		ac.putZeros(numZeros)
	}
	ac.emit32()
	ac.flushWrite()
	dc.flushWrite()
}

// reloadFlush is FLUSHREADBITS: the next word once this one is used up.
func (s *stream) reloadFlush() {
	if s.bitsLeft == 0 {
		s.bitsLeft = 64
		s.pos += 8
		s.tempRead = s.load64(s.pos)
	}
}

// reload is RELOADBITS: the window moved on by the bytes used, once fewer
// than 32 bits are left in it.
func (s *stream) reload() {
	if s.bitsLeft < 32 {
		n := (64 - s.bitsLeft) >> 3
		s.pos += n
		s.tempRead = s.load64(s.pos)
		s.bitsLeft += n << 3
	}
}

// bit is GETBIT.
func (s *stream) bit() uint64 {
	s.bitsLeft--
	v := (s.tempRead >> (uint(s.bitsLeft) & 63)) & 1
	s.reloadFlush()
	return v
}

// bitNoFlush is GETBITB.
func (s *stream) bitNoFlush() uint64 {
	s.bitsLeft--
	return (s.tempRead >> (uint(s.bitsLeft) & 63)) & 1
}

// lz is __lzcnt64.
func lz(v uint64) int { return bits.LeadingZeros64(v) }

// zeros is GETZEROS: the zero bits up to the next one, across words.
func (s *stream) zeros() int {
	nz := lz(s.tempRead << (uint(64-s.bitsLeft) & 63))
	if nz >= s.bitsLeft {
		nz = s.bitsLeft
		s.bitsLeft = 0
		s.reloadFlush()
		nz2 := lz(s.tempRead)
		s.bitsLeft -= nz2
		return nz + nz2
	}
	s.bitsLeft -= nz
	return nz
}

// zerosNoFlush is GETZEROSB.
func (s *stream) zerosNoFlush() int {
	nz := lz(s.tempRead << (uint(64-s.bitsLeft) & 63))
	s.bitsLeft -= nz
	return nz
}

// lowMask is libvmx's (1 << n) - 1, an int shift sign-extended to 64 bits.
func lowMask(n int) uint64 {
	return uint64(int64(int32(1)<<(uint(n)&31) - 1)) //nolint:gosec // as C's int
}

// bitsNoFlush is GETBITSB.
func (s *stream) bitsNoFlush(n int) uint64 {
	s.bitsLeft -= n
	return (s.tempRead >> (uint(s.bitsLeft) & 63)) & lowMask(n)
}

// bitsRead is GETBITS: n bits, across words.
func (s *stream) bitsRead(n int) uint64 {
	var v uint64
	for n > 0 {
		b := min(n, s.bitsLeft)
		if v != 0 {
			v <<= uint(b) & 63
		}
		s.bitsLeft -= b
		v |= (s.tempRead >> (uint(s.bitsLeft) & 63)) & lowMask(b)
		n -= b
		s.reloadFlush()
	}
	return v
}

// flushRead is FLUSHREMAININGREADBITS: on to the next whole byte.
func (s *stream) flushRead() {
	if s.bitsLeft < 64 {
		s.bitsRead(s.bitsLeft & 7)
	}
	s.reloadFlush()
}

// fromMagSign is GetIntFrom2MagSign, in libvmx's unsigned 64-bit arithmetic.
func fromMagSign(i uint64) int16 {
	j := i + (i & 1)
	return int16((j >> 1) - j*(i&1)) //nolint:gosec // truncated, as libvmx's short
}

// dcRead reads a DC's difference, already shifted, or reports none.
func (s *stream) dcRead(dcShift uint) (int16, bool) {
	if s.bit() != 0 {
		s.bit()
		return 0, false
	}
	bc := s.zeros() + 2
	v := fromMagSign(s.bitsRead(bc) - 1)
	return v << dcShift, true
}

// planeDecode is VMX_DecodePlaneInternal128: plane p's sixteen lines of
// slice s, from its DC and AC streams.
//
//nolint:gosec // the arithmetic is libvmx's, with its widths
func (c *Codec) planeDecode(p *plane, s *slice) {
	matrix := &c.decodeMatrix[c.preset]
	dcShift := uint(c.dcShift)
	add := int16(0)
	if p.index == 0 || p.index == 3 {
		add = 128
	}
	dc, ac := &s.dc, &s.ac
	var block [64]int16
	var terms uint64
	var dcPred int32
	base := s.offset[p.index]
	for y := 0; y < sliceHeight; y += 8 {
		for x := 0; x < p.stride; x += 8 {
			block = [64]int16{}
			valid := terms < 64
			for terms < 64 {
				l := golombLookupLut[(ac.tempRead>>(uint(ac.bitsLeft-12)&63))&0xFFF]
				if l.length != 0 {
					ac.bitsLeft -= int(l.length)
					block[terms] = int16(l.value)
					terms += uint64(int64(l.zeros))
				} else if ac.bitNoFlush() != 0 {
					if ac.bitNoFlush() != 0 {
						terms++
					} else {
						bc := ac.zerosNoFlush() + 2
						terms += ac.bitsNoFlush(bc)
					}
				} else {
					bc := ac.zerosNoFlush() + 2
					block[terms] = fromMagSign(ac.bitsNoFlush(bc) - 1)
					terms++
				}
				ac.reload()
			}
			terms -= 64
			if v, ok := dc.dcRead(dcShift); ok {
				block[0] = v
			}
			block[0] = int16(int32(block[0]) + dcPred)
			dcPred = int32(block[0])
			dst := p.pix[base+y*p.stride+x:]
			if valid {
				zigInvQuantIDCT(&block, matrix, dst, p.stride, add)
			} else {
				broadcastDC(block[0], dst, p.stride, add)
			}
		}
	}
	if terms > 0 && terms < 64 {
		ac.bitsLeft += int(golombZeroCodeLut[terms].length) //nolint:gosec // at most 12
	}
	dc.flushRead()
	ac.flushRead()
}

// planePreview is VMX_DecodePlanePreviewInternal: the DC of plane p in
// slice s, one pixel a block, into the top of the plane.
//
//nolint:gosec // the arithmetic is libvmx's, with its widths
func (c *Codec) planePreview(p *plane, s *slice) {
	dcShift := uint(c.dcShift)
	add := int16(0)
	if p.index == 0 || p.index == 3 {
		add = 128
	}
	dc := &s.dc
	var dcPred int16
	row := s.offset[p.index] >> 3
	for range sliceHeight >> 3 {
		for x := range p.stride >> 3 {
			v, _ := dc.dcRead(dcShift)
			v += dcPred
			dcPred = v
			v += 4
			v >>= 3
			v += add
			p.pix[row+x] = byte(v)
		}
		row += p.stride
	}
	dc.flushRead()
}
