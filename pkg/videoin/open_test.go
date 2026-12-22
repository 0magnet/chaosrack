//go:build !js

package videoin

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenPlaysAY4MFileAndLoops(t *testing.T) {
	path := filepath.Join(t.TempDir(), "two.y4m")
	if err := os.WriteFile(path, y4mBytes(16, 8, 2), 0o600); err != nil {
		t.Fatal(err)
	}
	src, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close() //nolint:errcheck // a test
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if f := src.Frame(); f != nil && f.Seq >= 4 {
			return // past the end and round again
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("frames %v, err %v", src.Frame(), src.Err())
}

func TestOpenReadsAStill(t *testing.T) {
	path := filepath.Join(t.TempDir(), "still.png")
	m := image.NewRGBA(image.Rect(0, 0, 1280, 960))
	f, err := os.Create(path) //nolint:gosec // the test's own temporary file
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
	f.Close() //nolint:errcheck,gosec // written
	src, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if fr := src.Frame(); fr == nil || fr.W != 640 || fr.H != 480 {
		t.Fatalf("frame %+v", fr)
	}
}

func TestOpenAMissingDevice(t *testing.T) {
	if _, err := Open("/dev/video-none"); err == nil {
		t.Fatal("no error for a device that is not there")
	}
}

// A y4m file with a header and no frame was opened again and again as fast
// as the disk gave it, and closing the camera then never came back.
func TestAY4MFileOfNoFramesFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "none.y4m")
	if err := os.WriteFile(path, y4mBytes(16, 8, 0), 0o600); err != nil {
		t.Fatal(err)
	}
	src, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); src.Err() == nil && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if src.Err() == nil {
		t.Error("the camera says nothing is wrong")
	}
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		_ = src.Close() //nolint:errcheck // a test
	}()
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Error("Close has not returned")
	}
}

// A video ffmpeg cannot read is refused with ffmpeg's reason. The ffmpeg
// here is a script, since CI has none.
func TestAnUnreadableVideoSaysWhy(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'moov atom not found' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(script), 0o700); err != nil { //nolint:gosec // it has to run
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	path := filepath.Join(dir, "broken.mp4")
	if err := os.WriteFile(path, []byte("not a video"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "moov atom not found") {
		t.Errorf("the error is %v", err)
	}
}
