package videotake

import (
	"errors"
	"image"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Two takes begun in the same second are two files.
func TestATakeNeverWritesOverAnother(t *testing.T) {
	dir, at := t.TempDir(), time.Unix(1000, 0)
	seen := map[string]bool{}
	for _, body := range []string{"one", "two", "three"} {
		name, err := FileWrite(dir, at, "gif", []byte(body))
		if err != nil {
			t.Fatal(err)
		}
		if seen[name] {
			t.Fatalf("%s twice", name)
		}
		seen[name] = true
	}
	first := filepath.Join(dir, "chaosrack-"+at.Format("20060102-150405")+".gif")
	if b, err := os.ReadFile(first); err != nil || string(b) != "one" { //nolint:gosec // the test's own
		t.Errorf("the first says %q, %v", b, err)
	}
}

// A GIF ends itself when it is full, keeps the time, and drops what comes too fast.
func TestAGIFKeepsTheTimeAndEndsFull(t *testing.T) {
	const most = 20
	start := time.Unix(1000, 0)
	take := GIFStart(t.TempDir(), image.Pt(32, 16), 10, most, start)
	at := start
	for i := 0; ; i++ {
		select {
		case <-take.Ended():
		default:
			at = start.Add(time.Duration(i) * time.Second / 60)
			if !take.FrameDue(at) {
				continue
			}
			m := take.FrameBuffer()
			for m == nil {
				time.Sleep(time.Millisecond)
				m = take.FrameBuffer()
			}
			for p := range m.Pix {
				m.Pix[p] = byte(i)
			}
			take.FrameTake(m, at)
			continue
		}
		break
	}
	w := take.End(at.Add(time.Hour))
	if w.Err != nil {
		t.Fatal(w.Err)
	}
	f, err := os.Open(w.File)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck // read only
	g, err := gif.DecodeAll(f)
	if err != nil {
		t.Fatal(err)
	}
	sum := 0
	for _, d := range g.Delay {
		sum += d
	}
	if len(g.Image) != most || sum < 195 || sum > 205 {
		t.Errorf("%d frames over %d hundredths, want %d over 200", len(g.Image), sum, most)
	}
	if w := GIFStart(t.TempDir(), image.Pt(8, 8), 10, most, start).End(at); !errors.Is(w.Err, ErrNoFrames) {
		t.Errorf("an empty take came out as %+v", w)
	}
}
