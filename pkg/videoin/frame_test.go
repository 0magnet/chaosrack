package videoin

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"testing"
)

// y4mBytes is a y4m stream of n frames w by h, 420, each frame's luma
// the frame's number times 40 plus 16.
func y4mBytes(w, h, n int) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "YUV4MPEG2 W%d H%d F30:1 Ip A1:1 C420jpeg\n", w, h)
	for i := range n {
		b.WriteString("FRAME\n")
		b.Write(bytes.Repeat([]byte{byte(16 + 40*i)}, w*h)) //nolint:gosec // a few frames, under 256
		b.Write(bytes.Repeat([]byte{128}, 2*((w+1)/2)*((h+1)/2)))
	}
	return b.Bytes()
}

func TestY4MReadsFramesGray(t *testing.T) {
	y, err := y4mOpen(bytes.NewReader(y4mBytes(8, 6, 3)))
	if err != nil {
		t.Fatal(err)
	}
	if y.fps() != 30 {
		t.Fatalf("fps %v", y.fps())
	}
	for i := range 3 {
		f, err := y.next()
		if err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		if f.W != 8 || f.H != 6 {
			t.Fatalf("size %dx%d", f.W, f.H)
		}
		want := clampByte((298*40*i + 128) >> 8)
		if f.Pix[0] != want || f.Pix[1] != want || f.Pix[2] != want {
			t.Fatalf("frame %d pixel %v, want gray %d", i, f.Pix[:4], want)
		}
	}
	if _, err := y.next(); err != io.EOF {
		t.Fatalf("after the last frame: %v, want EOF", err)
	}
}

func TestY4MScalesALargeFrameDown(t *testing.T) {
	y, err := y4mOpen(bytes.NewReader(y4mBytes(1280, 720, 1)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := y.next()
	if err != nil {
		t.Fatal(err)
	}
	if f.W != 640 || f.H != 360 {
		t.Fatalf("size %dx%d, want 640x360", f.W, f.H)
	}
}

func TestYUYVFrameKeepsEachPixelsLuma(t *testing.T) {
	// Two pixels: black then white, sharing neutral chroma.
	f := YUYVFrame([]byte{16, 128, 235, 128}, 2, 1)
	if f.Pix[0] != 0 || f.Pix[4] != 255 {
		t.Fatalf("pixels %v", f.Pix)
	}
}

// TestMJPEGWithTablesDecodesAFrameWithoutThem strips the Huffman tables
// from a JPEG, as a USB camera sends its frames, and decodes it again.
func TestMJPEGWithTablesDecodesAFrameWithoutThem(t *testing.T) {
	m := image.NewRGBA(image.Rect(0, 0, 32, 16))
	for i := range m.Pix {
		m.Pix[i] = byte(i * 7)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, nil); err != nil {
		t.Fatal(err)
	}
	raw := b.Bytes()
	var stripped []byte
	stripped = append(stripped, raw[:2]...)
	i := 2
	for i+4 <= len(raw) && raw[i+1] != 0xDA {
		n := int(raw[i+2])<<8 | int(raw[i+3])
		if raw[i+1] != 0xC4 {
			stripped = append(stripped, raw[i:i+2+n]...)
		}
		i += 2 + n
	}
	stripped = append(stripped, raw[i:]...)
	if _, err := jpeg.Decode(bytes.NewReader(stripped)); err == nil {
		t.Fatal("the stripped frame decodes without its tables: the test proves nothing")
	}
	got, err := jpeg.Decode(bytes.NewReader(MJPEGWithTables(stripped)))
	if err != nil {
		t.Fatalf("with the standard tables: %v", err)
	}
	if got.Bounds().Dx() != 32 {
		t.Fatalf("size %v", got.Bounds())
	}
	if !bytes.Equal(MJPEGWithTables(raw), raw) {
		t.Fatal("a frame with its tables was changed")
	}
}

func solid(w, h int, l byte) *Frame {
	f := &Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	for i := range w * h {
		f.Pix[4*i], f.Pix[4*i+1], f.Pix[4*i+2], f.Pix[4*i+3] = l, l, l, 255
	}
	return f
}

func TestMeterFindsMotionAndWhereItIs(t *testing.T) {
	var m Meter
	a := solid(64, 48, 0)
	a.Seq = 1
	if got := m.Measure(a); got.Motion != 0 || got.Brightness != 0 {
		t.Fatalf("first frame %+v", got)
	}
	// The right quarter turns white.
	b := solid(64, 48, 0)
	b.Seq = 2
	for y := range 48 {
		for x := 48; x < 64; x++ {
			i := 4 * (y*64 + x)
			b.Pix[i], b.Pix[i+1], b.Pix[i+2] = 255, 255, 255
		}
	}
	got := m.Measure(b)
	if got.Motion < 0.9 {
		t.Fatalf("motion %v for a quarter of the frame changing", got.Motion)
	}
	if got.X < 0.8 || got.Y < 0.45 || got.Y > 0.55 {
		t.Fatalf("centroid %v, %v, want the right edge's middle", got.X, got.Y)
	}
	if got.Brightness < 0.2 || got.Brightness > 0.3 {
		t.Fatalf("brightness %v", got.Brightness)
	}
	if again := m.Measure(b); again != got {
		t.Fatalf("the same frame again: %+v, want %+v", again, got)
	}
}

func TestRuttEtraBlanksBelowTheThreshold(t *testing.T) {
	f := solid(40, 20, 255)
	for y := range 20 {
		for x := range 20 { // the left half black
			f.Pix[4*(y*40+x)], f.Pix[4*(y*40+x)+1], f.Pix[4*(y*40+x)+2] = 0, 0, 0
		}
	}
	r := RuttEtra{Lines: 10, Displace: 1, Threshold: 0.1, Contrast: 1}
	s := r.Scan(f, nil)
	cols := r.Columns(40, 20)
	if s.Aspect != 2 {
		t.Fatalf("aspect %v", s.Aspect)
	}
	n := len(s.Vertices) / 3
	if n == 0 || n >= 10*cols || len(s.Colors) != n {
		t.Fatalf("%d points of %d, %d colors", n, 10*cols, len(s.Colors))
	}
	for i := range n {
		if x, z := s.Vertices[3*i], s.Vertices[3*i+2]; x < 0 || z != 0.5 {
			t.Fatalf("point %d at x %v z %v: only the white half, pushed out", i, x, z)
		}
	}
	if len(s.Indices) != 2*(n-10) {
		t.Fatalf("%d segments for %d points on 10 lines", len(s.Indices)/2, n)
	}
}

func TestFlippedRows(t *testing.T) {
	f := &Frame{W: 1, H: 2, Pix: []byte{1, 1, 1, 1, 2, 2, 2, 2}}
	if got := FlippedRows(f, nil); got[0] != 2 || got[4] != 1 {
		t.Fatalf("%v", got)
	}
}

func TestFrameAtClamps(t *testing.T) {
	f := solid(2, 2, 255)
	if c := f.At(2, -1); c != [3]float32{1, 1, 1} {
		t.Fatalf("%v", c)
	}
}

func TestCoverCutsTheSidesOfAWidePicture(t *testing.T) {
	// 4 by 1: red, green, blue, white; onto a square, only the middle two.
	f := &Frame{W: 4, H: 1, Pix: []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255}}
	m := Cover(f, 2, 2)
	if m.Pix[1] != 255 || m.Pix[4+2] != 255 {
		t.Fatalf("%v", m.Pix)
	}
}
