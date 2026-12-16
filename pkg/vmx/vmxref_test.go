//go:build vmxref

package vmx_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/0magnet/chaosrack/pkg/vmx"
	"github.com/0magnet/chaosrack/pkg/vmx/internal/vmxref"
)

// These compare package vmx with libvmx itself: the same bytes encoded, and
// the same pixels decoded from either's frames. See package vmxref to run.

type refCase struct {
	w, h    int
	profile vmx.Profile
	space   vmx.ColorSpace
	kind    string
	format  vmxref.Format
	quality int // -1 leaves it to the bit rate targeting
	frames  int
	avx2    bool
	threads int
}

func (rc refCase) String() string {
	return fmt.Sprintf("%dx%d/p%d/cs%d/%s/f%d/q%d/avx2=%v/t%d", rc.w, rc.h, rc.profile, rc.space, rc.kind, rc.format, rc.quality, rc.avx2, rc.threads)
}

// refPicture is the test picture in format f, and its stride.
func refPicture(f vmxref.Format, kind string, w, h int, seed uint64) ([]byte, int) {
	switch f {
	case vmxref.FormatBGRA, vmxref.FormatBGRX:
		return pictureBGRA(kind, w, h, seed), w * 4
	case vmxref.FormatUYVA:
		return pictureUYVA(kind, w, h, seed), w * 2
	case vmxref.FormatYUY2:
		p := pictureUYVA(kind, w, h, seed)[:w*h*2]
		for i := 0; i < len(p); i += 2 {
			p[i], p[i+1] = p[i+1], p[i]
		}
		return p, w * 2
	}
	return pictureUYVA(kind, w, h, seed)[:w*h*2], w * 2
}

func goEncode(c *vmx.Codec, f vmxref.Format, src []byte, stride int) error {
	switch f {
	case vmxref.FormatUYVA:
		return c.EncodeUYVA(src, stride)
	case vmxref.FormatYUY2:
		return c.EncodeYUY2(src, stride)
	case vmxref.FormatBGRA:
		return c.EncodeBGRA(src, stride)
	case vmxref.FormatBGRX:
		return c.EncodeBGRX(src, stride)
	}
	return c.EncodeUYVY(src, stride)
}

func goDecode(c *vmx.Codec, f vmxref.Format, preview bool, dst []byte, stride int) error {
	if preview {
		switch f {
		case vmxref.FormatUYVA:
			return c.DecodePreviewUYVA(dst, stride)
		case vmxref.FormatYUY2:
			return c.DecodePreviewYUY2(dst, stride)
		case vmxref.FormatBGRA:
			return c.DecodePreviewBGRA(dst, stride)
		case vmxref.FormatBGRX:
			return c.DecodePreviewBGRX(dst, stride)
		}
		return c.DecodePreviewUYVY(dst, stride)
	}
	switch f {
	case vmxref.FormatUYVA:
		return c.DecodeUYVA(dst, stride)
	case vmxref.FormatYUY2:
		return c.DecodeYUY2(dst, stride)
	case vmxref.FormatBGRA:
		return c.DecodeBGRA(dst, stride)
	case vmxref.FormatBGRX:
		return c.DecodeBGRX(dst, stride)
	}
	return c.DecodeUYVY(dst, stride)
}

// outSize is a decoded picture's buffer and stride.
func outSize(f vmxref.Format, w, h int) (int, int) {
	switch f {
	case vmxref.FormatBGRA, vmxref.FormatBGRX:
		return w * h * 4, w * 4
	case vmxref.FormatUYVA:
		return w*h*2 + w*h, w * 2
	}
	return w * h * 2, w * 2
}

func firstDiff(a, b []byte) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}

func refCompare(t *testing.T, rc refCase) {
	t.Helper()
	g, err := vmx.New(rc.w, rc.h, rc.profile, rc.space)
	if err != nil {
		t.Fatal(err)
	}
	c := vmxref.New(rc.w, rc.h, int(rc.profile), int(rc.space))
	defer c.Close()
	gd := must(vmx.New(rc.w, rc.h, rc.profile, rc.space))
	cd := vmxref.New(rc.w, rc.h, int(rc.profile), int(rc.space))
	defer cd.Close()
	for _, x := range []*vmxref.Codec{c, cd} {
		if !rc.avx2 {
			x.AVX2Off()
		} else if !x.AVX2() {
			t.Skip("libvmx takes no AVX2 path on this CPU")
		}
		if rc.threads > 0 {
			x.ThreadsSet(rc.threads)
		}
	}
	if rc.threads > 0 {
		g.ThreadsSet(rc.threads)
		gd.ThreadsSet(rc.threads)
	}
	a1, b1, q1, d1 := g.EncodingParameters()
	a2, b2, q2, d2 := c.EncodingParameters()
	if a1 != a2 || b1 != b2 || q1 != q2 || d1 != d2 {
		t.Fatalf("encoding parameters: go %d %d %d %d, c %d %d %d %d", a1, b1, q1, d1, a2, b2, q2, d2)
	}
	alpha := rc.format == vmxref.FormatUYVA || rc.format == vmxref.FormatBGRA
	outs := []vmxref.Format{vmxref.FormatUYVY, vmxref.FormatYUY2, vmxref.FormatBGRX}
	if alpha {
		outs = append(outs, vmxref.FormatUYVA, vmxref.FormatBGRA)
	}
	for f := range rc.frames {
		src, stride := refPicture(rc.format, rc.kind, rc.w, rc.h, uint64(f+1))
		if rc.quality >= 0 {
			g.QualitySet(rc.quality)
			c.QualitySet(rc.quality)
		}
		if g.Quality() != c.Quality() {
			t.Fatalf("frame %d: quality go %d, c %d", f, g.Quality(), c.Quality())
		}
		if err := goEncode(g, rc.format, src, stride); err != nil {
			t.Fatal(err)
		}
		if err := c.Encode(rc.format, src, stride); err != nil {
			t.Fatal(err)
		}
		if gp, cp := g.EncodedPreviewLength(), c.EncodedPreviewLength(); gp != cp {
			t.Errorf("frame %d: preview length go %d, c %d", f, gp, cp)
		}
		gb := g.Append(nil)
		cb, err := c.Save(len(gb) + 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gb, cb) {
			t.Fatalf("frame %d: encoded go %d bytes, c %d, first difference at %d", f, len(gb), len(cb), firstDiff(gb, cb))
		}
		for _, frame := range [][]byte{cb, cb[:c.EncodedPreviewLength()]} {
			previewOnly := len(frame) < len(cb)
			if err := gd.Load(frame); err != nil {
				t.Fatal(err)
			}
			if err := cd.Load(frame); err != nil {
				t.Fatal(err)
			}
			for _, of := range outs {
				for _, preview := range []bool{false, true} {
					if previewOnly && !preview {
						continue
					}
					w, h := rc.w, rc.h
					if preview {
						w, h = g.PreviewSize()
					}
					n, st := outSize(of, w, h)
					gOut, cOut := make([]byte, n), make([]byte, n)
					if err := goDecode(gd, of, preview, gOut, st); err != nil {
						t.Fatal(err)
					}
					if err := cd.Decode(of, preview, cOut, st); err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(gOut, cOut) {
						i := firstDiff(gOut, cOut)
						t.Fatalf("frame %d: decoded format %d preview=%v previewOnly=%v differ at byte %d (go %d, c %d)", f, of, preview, previewOnly, i, gOut[i], cOut[i])
					}
				}
			}
		}
		if g.Quality() != c.Quality() {
			t.Fatalf("frame %d: next quality go %d, c %d", f, g.Quality(), c.Quality())
		}
	}
}

func TestReference(t *testing.T) {
	var cases []refCase
	formats := []vmxref.Format{vmxref.FormatUYVY, vmxref.FormatUYVA, vmxref.FormatYUY2, vmxref.FormatBGRA, vmxref.FormatBGRX}
	profiles := []vmx.Profile{vmx.ProfileOMTLQ, vmx.ProfileOMTSQ, vmx.ProfileOMTHQ, vmx.ProfileLQ, vmx.ProfileSQ, vmx.ProfileHQ, vmx.ProfileDefault}
	for _, avx2 := range []bool{false, true} {
		for _, sz := range [][2]int{{64, 64}, {128, 96}, {640, 360}, {1024, 600}, {1280, 720}, {1920, 1080}} {
			for _, kind := range pictureKinds {
				for _, f := range formats {
					cases = append(cases, refCase{w: sz[0], h: sz[1], profile: vmx.ProfileOMTSQ, kind: kind, format: f, quality: -1, frames: 3, avx2: avx2})
				}
			}
			for _, p := range profiles {
				cases = append(cases, refCase{w: sz[0], h: sz[1], profile: p, kind: "scene", format: vmxref.FormatUYVY, quality: -1, frames: 6, avx2: avx2})
			}
		}
		for q := 0; q <= 100; q += 4 {
			cases = append(cases, refCase{w: 640, h: 360, profile: vmx.ProfileOMTLQ, kind: "scene", format: vmxref.FormatUYVA, quality: q, frames: 1, avx2: avx2})
		}
		for _, cs := range []vmx.ColorSpace{vmx.ColorSpaceBT601, vmx.ColorSpaceBT709} {
			cases = append(cases, refCase{w: 1280, h: 720, profile: vmx.ProfileOMTHQ, space: cs, kind: "gradient", format: vmxref.FormatBGRA, quality: -1, frames: 2, avx2: avx2})
		}
		cases = append(cases, refCase{w: 3840, h: 2160, profile: vmx.ProfileOMTSQ, kind: "scene", format: vmxref.FormatUYVY, quality: -1, frames: 2, avx2: avx2})
		cases = append(cases, refCase{w: 1920, h: 1080, profile: vmx.ProfileOMTHQ, kind: "noise", format: vmxref.FormatBGRA, quality: -1, frames: 2, avx2: avx2, threads: 1})
	}
	for _, rc := range cases {
		t.Run(rc.String(), func(t *testing.T) { refCompare(t, rc) })
	}
}

func benchmarkRefEncode(b *testing.B, w, h int, avx2 bool) {
	src := pictureUYVA("scene", w, h, 1)[:w*h*2]
	c := vmxref.New(w, h, int(vmx.ProfileOMTSQ), 0)
	defer c.Close()
	if !avx2 {
		c.AVX2Off()
	}
	b.SetBytes(int64(len(src)))
	for b.Loop() {
		mustOK(c.Encode(vmxref.FormatUYVY, src, w*2))
		must(c.Save(len(src)))
	}
}

func benchmarkRefDecode(b *testing.B, w, h int, avx2 bool) {
	src := pictureUYVA("scene", w, h, 1)[:w*h*2]
	c := vmxref.New(w, h, int(vmx.ProfileOMTSQ), 0)
	defer c.Close()
	if !avx2 {
		c.AVX2Off()
	}
	mustOK(c.Encode(vmxref.FormatUYVY, src, w*2))
	frame := must(c.Save(len(src)))
	out := make([]byte, len(src))
	b.SetBytes(int64(len(src)))
	for b.Loop() {
		mustOK(c.Load(frame))
		mustOK(c.Decode(vmxref.FormatUYVY, false, out, w*2))
	}
}

func BenchmarkRefEncode720SSE(b *testing.B)   { benchmarkRefEncode(b, 1280, 720, false) }
func BenchmarkRefEncode720AVX2(b *testing.B)  { benchmarkRefEncode(b, 1280, 720, true) }
func BenchmarkRefEncode1080SSE(b *testing.B)  { benchmarkRefEncode(b, 1920, 1080, false) }
func BenchmarkRefEncode1080AVX2(b *testing.B) { benchmarkRefEncode(b, 1920, 1080, true) }
func BenchmarkRefDecode720SSE(b *testing.B)   { benchmarkRefDecode(b, 1280, 720, false) }
func BenchmarkRefDecode720AVX2(b *testing.B)  { benchmarkRefDecode(b, 1280, 720, true) }
func BenchmarkRefDecode1080SSE(b *testing.B)  { benchmarkRefDecode(b, 1920, 1080, false) }
func BenchmarkRefDecode1080AVX2(b *testing.B) { benchmarkRefDecode(b, 1920, 1080, true) }
