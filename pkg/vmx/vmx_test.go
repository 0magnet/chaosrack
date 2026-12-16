package vmx_test

import (
	"bytes"
	"errors"
	"math"
	"math/rand/v2"
	"runtime"
	"testing"

	"github.com/0magnet/chaosrack/pkg/vmx"
)

// pictureKind names the test pictures.
var pictureKinds = []string{"gradient", "noise", "scene", "flat"}

// pictureBGRA is a test picture of kind, its alpha a ramp.
func pictureBGRA(kind string, w, h int, seed uint64) []byte {
	b := make([]byte, w*h*4)
	r := rand.New(rand.NewPCG(seed, 7)) //nolint:gosec // a repeatable test picture
	for y := range h {
		for x := range w {
			p := b[(y*w+x)*4:]
			switch kind {
			case "gradient":
				p[0], p[1], p[2] = byte(x*255/w), byte(y*255/h), byte((x+y)*255/(w+h)) //nolint:gosec // 0 to 255
			case "noise":
				v := r.Uint32()
				p[0], p[1], p[2] = byte(v), byte(v>>8), byte(v>>16) //nolint:gosec // 0 to 255
			case "scene":
				fx, fy := float64(x)/float64(w), float64(y)/float64(h)
				s := math.Sin(fx*23+fy*7) * math.Cos(fy*17-fx*5)
				p[0] = byte(128 + 120*s)
				p[1] = byte(128 + 100*math.Sin(fx*40))
				p[2] = byte(60 + 190*fy)
				if (x/32+y/32)%2 == 0 {
					p[1] = 250 - p[1]/4
				}
				if x%97 < 2 || y%61 < 2 {
					p[0], p[1], p[2] = 255, 255, 255
				}
			default:
				p[0], p[1], p[2] = 90, 140, 200
			}
			p[3] = byte((x + 2*y) * 255 / (w + 2*h)) //nolint:gosec // 0 to 255
		}
	}
	return b
}

// pictureUYVA is a test picture as UYVY then its alpha plane.
func pictureUYVA(kind string, w, h int, seed uint64) []byte {
	bgra := pictureBGRA(kind, w, h, seed)
	out := make([]byte, w*h*3)
	for y := range h {
		for x := 0; x < w; x += 2 {
			p, q := bgra[(y*w+x)*4:], bgra[(y*w+x+1)*4:]
			o := out[(y*w+x)*2:]
			o[0] = byte((int(p[0]) + int(q[0])) / 2) //nolint:gosec // 0 to 255
			o[1] = p[1]
			o[2] = byte((int(p[2]) + int(q[2])) / 2) //nolint:gosec // 0 to 255
			o[3] = q[1]
			out[w*h*2+y*w+x] = p[3]
			out[w*h*2+y*w+x+1] = q[3]
		}
	}
	return out
}

// psnr is the peak signal to noise ratio of b against a, in dB.
func psnr(a, b []byte) float64 {
	var sum float64
	for i := range a {
		d := float64(a[i]) - float64(b[i])
		sum += d * d
	}
	if sum == 0 {
		return math.Inf(1)
	}
	return 10 * math.Log10(255*255*float64(len(a))/sum)
}

func TestRoundTripUYVY(t *testing.T) {
	for _, sz := range [][2]int{{16, 16}, {64, 48}, {318, 200}, {1280, 720}, {1920, 1080}} {
		w, h := sz[0], sz[1]
		for _, kind := range pictureKinds {
			src := pictureUYVA(kind, w, h, 1)[:w*h*2]
			enc, err := vmx.New(w, h, vmx.ProfileOMTHQ, vmx.ColorSpaceUndefined)
			if err != nil {
				t.Fatal(err)
			}
			enc.QualitySet(90)
			if err := enc.EncodeUYVY(src, w*2); err != nil {
				t.Fatal(err)
			}
			frame := enc.Append(nil)
			dec := must(vmx.New(w, h, vmx.ProfileOMTHQ, vmx.ColorSpaceUndefined))
			if err := dec.Load(frame); err != nil {
				t.Fatal(err)
			}
			out := make([]byte, len(src))
			if err := dec.DecodeUYVY(out, w*2); err != nil {
				t.Fatal(err)
			}
			want := 34.0
			if kind == "noise" {
				want = 20
			}
			if p := psnr(src, out); p < want {
				t.Errorf("%dx%d %s: PSNR %.1f dB, want %.0f or more (%d bytes)", w, h, kind, p, want, len(frame))
			}
		}
	}
}

func TestRoundTripAlpha(t *testing.T) {
	w, h := 256, 144
	src := pictureBGRA("scene", w, h, 1)
	enc := must(vmx.New(w, h, vmx.ProfileOMTSQ, vmx.ColorSpaceBT709))
	if err := enc.EncodeBGRA(src, w*4); err != nil {
		t.Fatal(err)
	}
	dec := must(vmx.New(w, h, vmx.ProfileOMTSQ, vmx.ColorSpaceBT709))
	if err := dec.Load(enc.Append(nil)); err != nil {
		t.Fatal(err)
	}
	out := make([]byte, len(src))
	if err := dec.DecodeBGRA(out, w*4); err != nil {
		t.Fatal(err)
	}
	var alphaIn, alphaOut []byte
	for i := 3; i < len(src); i += 4 {
		alphaIn, alphaOut = append(alphaIn, src[i]), append(alphaOut, out[i])
	}
	if p := psnr(alphaIn, alphaOut); p < 40 {
		t.Errorf("alpha PSNR %.1f dB", p)
	}
	if p := psnr(src, out); p < 28 {
		t.Errorf("BGRA PSNR %.1f dB", p)
	}
	if err := dec.DecodeBGRX(out, w*4); err != nil {
		t.Fatal(err)
	}
	for i := 3; i < len(out); i += 4 {
		if out[i] != 255 {
			t.Fatalf("BGRX alpha at %d is %d", i/4, out[i])
		}
	}
}

func TestPreview(t *testing.T) {
	w, h := 1920, 1080
	src := pictureUYVA("gradient", w, h, 1)[:w*h*2]
	enc := must(vmx.New(w, h, vmx.ProfileOMTSQ, vmx.ColorSpaceUndefined))
	if err := enc.EncodeUYVY(src, w*2); err != nil {
		t.Fatal(err)
	}
	frame := enc.Append(nil)
	n := enc.EncodedPreviewLength()
	if n <= 0 || n >= len(frame) {
		t.Fatalf("preview length %d of %d", n, len(frame))
	}
	dec := must(vmx.New(w, h, vmx.ProfileOMTSQ, vmx.ColorSpaceUndefined))
	if err := dec.Load(frame[:n]); err != nil {
		t.Fatal(err)
	}
	pw, ph := dec.PreviewSize()
	if pw != 240 || ph != 135 {
		t.Fatalf("preview size %dx%d", pw, ph)
	}
	out := make([]byte, pw*ph*2)
	if err := dec.DecodePreviewUYVY(out, pw*2); err != nil {
		t.Fatal(err)
	}
	// The gradient's luma at the preview's middle, against the source's.
	got, want := out[(ph/2*pw+pw/2)*2+1], src[(h/2*w+w/2)*2+1]
	if d := int(got) - int(want); d < -8 || d > 8 {
		t.Errorf("preview luma %d, source %d", got, want)
	}
}

func TestBitrateAdjust(t *testing.T) {
	w, h := 1280, 720
	enc := must(vmx.New(w, h, vmx.ProfileOMTLQ, vmx.ColorSpaceUndefined))
	src := pictureUYVA("noise", w, h, 3)[:w*h*2]
	start := enc.Quality()
	for range 5 {
		if err := enc.EncodeUYVY(src, w*2); err != nil {
			t.Fatal(err)
		}
		enc.Append(nil)
	}
	_, _, qMin, _ := enc.EncodingParameters()
	if q := enc.Quality(); q >= start || q < qMin {
		t.Errorf("quality %d after noise, from %d, floor %d", q, start, qMin)
	}
}

func TestErrors(t *testing.T) {
	if _, err := vmx.New(15, 16, 0, 0); !errors.Is(err, vmx.ErrSize) {
		t.Errorf("15x16: %v", err)
	}
	if _, err := vmx.New(17, 16, 0, 0); !errors.Is(err, vmx.ErrSize) {
		t.Errorf("odd width: %v", err)
	}
	c := must(vmx.New(64, 64, 0, 0))
	if err := c.EncodeUYVY(make([]byte, 100), 128); !errors.Is(err, vmx.ErrShort) {
		t.Errorf("short: %v", err)
	}
	if err := c.EncodeUYVY(make([]byte, 64*64*2), 64); !errors.Is(err, vmx.ErrStride) {
		t.Errorf("stride: %v", err)
	}
	if err := c.Load([]byte{9, 0, 0, 0, 0}); !errors.Is(err, vmx.ErrFormat) {
		t.Errorf("format: %v", err)
	}
	if err := c.Load([]byte{1, 80, 3, 0, 0}); !errors.Is(err, vmx.ErrSlices) {
		t.Errorf("slices: %v", err)
	}
	other := must(vmx.New(64, 64, 0, 0))
	mustOK(other.EncodeUYVY(make([]byte, 64*64*2), 128))
	frame := other.Append(nil)
	if err := c.Load(frame[:len(frame)-1]); !errors.Is(err, vmx.ErrOverflow) {
		t.Errorf("truncated: %v", err)
	}
	if !bytes.Equal(frame[:1], []byte{1}) {
		t.Errorf("header %v", frame[:3])
	}
}

func benchmarkEncode(b *testing.B, w, h, threads int) {
	src := pictureUYVA("scene", w, h, 1)[:w*h*2]
	c := must(vmx.New(w, h, vmx.ProfileOMTSQ, vmx.ColorSpaceUndefined))
	c.ThreadsSet(threads)
	var buf []byte
	b.SetBytes(int64(len(src)))
	for b.Loop() {
		mustOK(c.EncodeUYVY(src, w*2))
		buf = c.Append(buf[:0])
	}
}

func benchmarkDecode(b *testing.B, w, h, threads int) {
	src := pictureUYVA("scene", w, h, 1)[:w*h*2]
	c := must(vmx.New(w, h, vmx.ProfileOMTSQ, vmx.ColorSpaceUndefined))
	mustOK(c.EncodeUYVY(src, w*2))
	frame := c.Append(nil)
	c.ThreadsSet(threads)
	out := make([]byte, len(src))
	b.SetBytes(int64(len(src)))
	for b.Loop() {
		mustOK(c.Load(frame))
		mustOK(c.DecodeUYVY(out, w*2))
	}
}

// The benchmarks without Cores run on two threads, as libvmx does in
// BenchmarkRef*. The Cores ones run on every core.
func BenchmarkEncode720(b *testing.B)       { benchmarkEncode(b, 1280, 720, 2) }
func BenchmarkEncode1080(b *testing.B)      { benchmarkEncode(b, 1920, 1080, 2) }
func BenchmarkDecode720(b *testing.B)       { benchmarkDecode(b, 1280, 720, 2) }
func BenchmarkDecode1080(b *testing.B)      { benchmarkDecode(b, 1920, 1080, 2) }
func BenchmarkEncode1080Cores(b *testing.B) { benchmarkEncode(b, 1920, 1080, runtime.NumCPU()) }
func BenchmarkDecode1080Cores(b *testing.B) { benchmarkDecode(b, 1920, 1080, runtime.NumCPU()) }

// must is v, and panics on err: for set up that cannot fail in a test.
func must[T any](v T, err error) T {
	mustOK(err)
	return v
}

func mustOK(err error) {
	if err != nil {
		panic(err)
	}
}
