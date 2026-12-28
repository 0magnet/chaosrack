//go:build !js

package videoin

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// exifMade is an EXIF of one tag, way of the picture, in order.
func exifMade(order binary.ByteOrder, way uint16) []byte {
	b := append([]byte("Exif\x00\x00"), map[bool]string{true: "II", false: "MM"}[order == binary.LittleEndian]...)
	b = append(b, make([]byte, 24)...)
	tiff := b[6:]
	order.PutUint16(tiff[2:], 42)
	order.PutUint32(tiff[4:], 8)
	order.PutUint16(tiff[8:], 1)
	order.PutUint16(tiff[10:], 0x0112)
	order.PutUint16(tiff[12:], 3)
	order.PutUint32(tiff[14:], 1)
	order.PutUint16(tiff[18:], way)
	return b
}

// jpegTurned is m as a JPEG that says it lies as way.
func jpegTurned(t *testing.T, m image.Image, order binary.ByteOrder, way uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	exif := exifMade(order, way)
	head := []byte{0xff, 0xd8, 0xff, 0xe1, 0, 0}
	binary.BigEndian.PutUint16(head[4:], uint16(len(exif)+2)) //nolint:gosec // 38
	return append(append(head, exif...), b.Bytes()[2:]...)
}

func stillFrom(t *testing.T, name string, b []byte) *Frame {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	src, err := OpenStill(path)
	if err != nil {
		t.Fatal(err)
	}
	return src.Frame()
}

// The corners of an upright picture, 80 by 48, are red, green, blue and white from
// the top left on. Each way of storing it is undone.
func TestAPhotoIsTurnedAsItsEXIFSays(t *testing.T) {
	const w, h = 80, 48
	corner := func(x, y int) color.RGBA {
		return [4]color.RGBA{{220, 0, 0, 255}, {0, 200, 0, 255}, {0, 0, 220, 255}, {230, 230, 230, 255}}[2*(2*y/h)+2*x/w]
	}
	for way := 1; way <= 8; way++ {
		stored := image.NewRGBA(image.Rect(0, 0, w, h))
		if way >= 5 {
			stored = image.NewRGBA(image.Rect(0, 0, h, w))
		}
		for y := range h {
			for x := range w {
				sx, sy := orientedFrom(way, x, y, w, h)
				stored.SetRGBA(sx, sy, corner(x, y))
			}
		}
		var order binary.ByteOrder = binary.LittleEndian
		if way%2 == 0 {
			order = binary.BigEndian
		}
		f := stillFrom(t, "a.jpg", jpegTurned(t, stored, order, uint16(way))) //nolint:gosec // 1 to 8
		if f.W != w || f.H != h || !f.Still {
			t.Fatalf("way %d: %dx%d, still %t", way, f.W, f.H, f.Still)
		}
		for _, at := range [][2]int{{10, 6}, {70, 6}, {10, 42}, {70, 42}} {
			got, want := f.RGBA().RGBAAt(at[0], at[1]), corner(at[0], at[1])
			if d := max(int(got.R)-int(want.R), int(want.R)-int(got.R), int(got.G)-int(want.G), int(want.G)-int(got.G), int(got.B)-int(want.B), int(want.B)-int(got.B)); d > 12 {
				t.Errorf("way %d: %v at %v, want %v", way, got, at, want)
			}
		}
	}
	// What the ways are, by the standard's words and not by orientedFrom: with 6 the
	// first row stored is the right side, with 8 the left, and with 3 the bottom.
	for way, want := range map[int][2]int{1: {0, 0}, 3: {w - 1, h - 1}, 6: {w - 1, 0}, 8: {0, h - 1}, 2: {w - 1, 0}, 4: {0, h - 1}, 5: {0, 0}, 7: {w - 1, h - 1}} {
		if sx, sy := orientedFrom(way, want[0], want[1], w, h); sx != 0 || sy != 0 {
			t.Errorf("way %d: the first pixel stored is not at %v", way, want)
		}
	}
}

func TestTheEXIFOfAPNGAndAWebPIsRead(t *testing.T) {
	exif := exifMade(binary.BigEndian, 6)[6:]
	long := func(order binary.ByteOrder) []byte {
		b := make([]byte, 4)
		order.PutUint32(b, uint32(len(exif))) //nolint:gosec // 26
		return b
	}
	made := append(append(append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x01IHDRx1234"), long(binary.BigEndian)...), "eXIf"...), exif...)
	if got := orientation(made); got != 6 {
		t.Errorf("a PNG's is %d", got)
	}
	webp := append(append(append([]byte("RIFF\x00\x00\x00\x00WEBPVP8X\x03\x00\x00\x00abc\x00EXIF"), long(binary.LittleEndian)...), exif...), 0)
	if got := orientation(webp); got != 6 {
		t.Errorf("a WebP's is %d", got)
	}
	for n := range made { // cut short anywhere it is no fault
		orientation(made[:n])
	}
	whole := jpegTurned(t, image.NewGray(image.Rect(0, 0, 8, 8)), binary.LittleEndian, 8)
	for n := range whole {
		orientation(whole[:n])
	}
	if orientation(whole) != 8 || orientation(nil) != 1 {
		t.Error("a JPEG's is not read")
	}
}

func TestAStillIsScaledDownAndDarkWhereItIsClear(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 3000, 1000))
	for y := range 1000 {
		for x := range 1500 {
			m.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	f, again := stillFrom(t, "a.png", b.Bytes()), stillFrom(t, "b.png", b.Bytes())
	if f.W != WidthMax || f.H != 213 {
		t.Errorf("it is %dx%d", f.W, f.H)
	}
	if got := f.RGBA().RGBAAt(600, 100); got != (color.RGBA{A: 255}) {
		t.Errorf("a clear part is %v", got)
	}
	if got := f.RGBA().RGBAAt(20, 100); got != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("the white part is %v", got)
	}
	if f.Seq == again.Seq {
		t.Error("two pictures have one number")
	}
}

func TestAPictureThatCannotBeReadSaysSo(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // with no ffmpeg
	path := filepath.Join(t.TempDir(), "a.avif")
	if err := os.WriteFile(path, []byte("not a picture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStill(path); err == nil {
		t.Error("it is opened")
	}
	// A PNG that says it is 100000 by 100000 is not made room for.
	head := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x01\x86\xa0\x00\x01\x86\xa0\x08\x02\x00\x00\x00")
	if _, err := stillDecode(append(head, 0x5e, 0xb2, 0xa8, 0x13)); err == nil {
		t.Error("one too large is read")
	}
}

func TestWhatGoDoesNotReadGoesThroughFFmpeg(t *testing.T) {
	bin, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	for name, how := range map[string][]string{
		"a.avif": {"-frames:v", "1", "-c:v", "libaom-av1", "-still-picture", "1", "-cpu-used", "8"},
		"b.webp": {"-frames:v", "3", "-c:v", "libwebp_anim"},
	} {
		path := filepath.Join(t.TempDir(), name)
		args := append([]string{"-loglevel", "error", "-f", "lavfi", "-i", "color=red:s=96x64:r=5"}, how...)
		if out, err := exec.Command(bin, append(args, path)...).CombinedOutput(); err != nil { //nolint:gosec // a test's own
			t.Logf("this ffmpeg makes no %s: %s", name, out)
			continue
		}
		src, err := OpenStill(path)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		f := src.Frame()
		if c := f.RGBA().RGBAAt(40, 30); f.W != 96 || f.H != 64 || c.R < 200 || c.G > 40 {
			t.Errorf("%s is %dx%d of %v", name, f.W, f.H, c)
		}
	}
}
