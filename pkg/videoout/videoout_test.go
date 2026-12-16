package videoout

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestY4MFile(t *testing.T) {
	name := filepath.Join(t.TempDir(), "out.y4m")
	v, err := Open(name, 5, 4, 25) // 5 wide is made 4
	if err != nil {
		t.Fatal(err)
	}
	white := bytes.Repeat([]byte{255}, 3*5*4)
	for range 2 {
		if err := v.Frame(white, 5, 4); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(name) //nolint:gosec // the test's own file
	if err != nil {
		t.Fatal(err)
	}
	head := "YUV4MPEG2 W4 H4 F25:1 Ip A1:1 C420jpeg\n"
	frame := len("FRAME\n") + 4*4 + 2*2*2
	if !bytes.HasPrefix(b, []byte(head)) || len(b) != len(head)+2*frame {
		t.Fatalf("%d bytes: %q", len(b), b[:min(len(b), 60)])
	}
	if y := b[len(head)+len("FRAME\n")]; y != 235 {
		t.Errorf("white is Y %d, want 235", y)
	}
}

func TestYCbCrOfBlackAndRed(t *testing.T) {
	if y, u, v := ycc(0, 0, 0); y != 16 || u != 128 || v != 128 {
		t.Errorf("black %d %d %d", y, u, v)
	}
	if y, _, v := ycc(255, 0, 0); y != 82 || v != 240 {
		t.Errorf("red Y %d Cr %d, want 82 and 240", y, v)
	}
}

func TestRGBAndScale(t *testing.T) {
	name := filepath.Join(t.TempDir(), "out.rgb")
	v, err := Open(name, 4, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Frame([]byte{1, 2, 3, 4, 5, 6}, 2, 1); err != nil {
		t.Fatal(err)
	}
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(name) //nolint:gosec // the test's own file
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{1, 2, 3, 1, 2, 3, 4, 5, 6, 4, 5, 6, 1, 2, 3, 1, 2, 3, 4, 5, 6, 4, 5, 6}
	if !bytes.Equal(b, want) {
		t.Errorf("got %v", b)
	}
}

func TestOMTTarget(t *testing.T) {
	for target, want := range map[string]string{"omt": "chaosrack", "omt:": "chaosrack", "omt:Stage A": "Stage A", "omtx": "", "pipewire": ""} {
		if got, ok := omtTarget(target); got != want || ok != (want != "") {
			t.Errorf("%q: %q %v", target, got, ok)
		}
	}
}
