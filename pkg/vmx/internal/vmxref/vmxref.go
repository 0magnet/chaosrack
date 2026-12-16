//go:build vmxref

package vmxref

// #cgo CXXFLAGS: -O3 -std=c++17 -msse4.1 -Wno-attributes -Wno-ignored-attributes
// #cgo LDFLAGS: -lstdc++ -lpthread
// #include "glue.h"
import "C" //nolint:gocritic // cgo's C reads as a second import of unsafe

import (
	"errors"
	"fmt"
	"unsafe" //nolint:gocritic // cgo's C reads as a second import of unsafe
)

// Format is a picture layout, numbered as glue.cpp numbers them.
type Format int

// The formats.
const (
	FormatUYVY Format = iota
	FormatUYVA
	FormatYUY2
	FormatBGRA
	FormatBGRX
)

// Codec is a libvmx VMX_INSTANCE.
type Codec struct{ p unsafe.Pointer }

// New is VMX_Create. Without the vmxrefavx2 tag its AVX2 path is off.
func New(width, height, profile, colorSpace int) *Codec {
	c := &Codec{C.vmxref_create(C.int(width), C.int(height), C.int(profile), C.int(colorSpace))}
	if !avx2Built {
		c.AVX2Off()
	}
	return c
}

// Close is VMX_Destroy.
func (c *Codec) Close() { C.vmxref_destroy(c.p) }

// AVX2 reports whether libvmx takes its 256-bit path on this codec.
func (c *Codec) AVX2() bool { return C.vmxref_avx2(c.p) != 0 }

// AVX2Off makes libvmx take its 128-bit path.
func (c *Codec) AVX2Off() { C.vmxref_avx2_off(c.p) }

// QualitySet is VMX_SetQuality.
func (c *Codec) QualitySet(q int) { C.vmxref_quality_set(c.p, C.int(q)) }

// Quality is VMX_GetQuality.
func (c *Codec) Quality() int { return int(C.vmxref_quality(c.p)) }

// ThreadsSet is VMX_SetThreads.
func (c *Codec) ThreadsSet(n int) { C.vmxref_threads_set(c.p, C.int(n)) }

// EncodingParameters is VMX_GetEncodingParameters.
func (c *Codec) EncodingParameters() (bytesMin, bytesMax, qualityMin, dcShift int) {
	var a, b, q, d C.int
	C.vmxref_params(c.p, &a, &b, &q, &d)
	return int(a), int(b), int(q), int(d)
}

func bytesOf(b []byte) *C.uchar { return (*C.uchar)(unsafe.Pointer(unsafe.SliceData(b))) }

// Encode is VMX_EncodeUYVY and its siblings, progressive.
func (c *Codec) Encode(f Format, src []byte, stride int) error {
	if r := C.vmxref_encode(c.p, C.int(f), bytesOf(src), C.int(stride)); r != 0 {
		return fmt.Errorf("vmxref: encode: %d", int(r))
	}
	return nil
}

// Decode is VMX_DecodeUYVY and its siblings, or the preview ones.
func (c *Codec) Decode(f Format, preview bool, dst []byte, stride int) error {
	pv := C.int(0)
	if preview {
		pv = 1
	}
	if r := C.vmxref_decode(c.p, C.int(f), pv, bytesOf(dst), C.int(stride)); r != 0 {
		return fmt.Errorf("vmxref: decode: %d", int(r))
	}
	return nil
}

// Save is VMX_SaveTo into a buffer of size bytes.
func (c *Codec) Save(size int) ([]byte, error) {
	b := make([]byte, size)
	n := int(C.vmxref_save(c.p, bytesOf(b), C.int(size)))
	if n == 0 {
		return nil, errors.New("vmxref: save: buffer too small")
	}
	return b[:n], nil
}

// Load is VMX_LoadFrom.
func (c *Codec) Load(b []byte) error {
	if r := C.vmxref_load(c.p, bytesOf(b), C.int(len(b))); r != 0 {
		return fmt.Errorf("vmxref: load: %d", int(r))
	}
	return nil
}

// EncodedPreviewLength is VMX_GetEncodedPreviewLength.
func (c *Codec) EncodedPreviewLength() int { return int(C.vmxref_preview_length(c.p)) }
