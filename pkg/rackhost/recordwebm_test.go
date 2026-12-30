//go:build !js

package rackhost

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
	"github.com/0magnet/chaosrack/pkg/videotake"
)

// With no ffmpeg RECORD says so where it is read, starts nothing, and GIF still works.
func TestRecordWithoutFFmpegSaysSo(t *testing.T) {
	was := ffmpeg.Program
	defer func() { ffmpeg.Program = was }()
	ffmpeg.Program = "no-such-program"
	r, _ := idleRack(t, "lorenz")
	r.SaveDirSet(t.TempDir())
	if err := r.RecordStart(); err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Errorf("it says %v", err)
	}
	if r.rec.on || r.value(recordSwitch) != "0" {
		t.Error("a take runs")
	}
	if err := r.SoundErr(); err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Errorf("the status line says %v", err)
	}
	if got := ledText(r, "rec-log"); !strings.Contains(got, "ffmpeg") {
		t.Errorf("the log says %q", got)
	}
	set(t, r, recordGIFSwitch, "1")
	if err := r.RecordStart(); err != nil {
		t.Errorf("a GIF: %v", err)
	}
	if err := r.SoundErr(); err != nil {
		t.Errorf("the status line still says %v", err)
	}
	r.Close()
}

// A take still running as the rack is closed is saved, with its sound and its size, and
// nothing is left of ffmpeg.
func TestClosingTheRackSavesTheTake(t *testing.T) {
	if videotake.WebMReady() != nil {
		t.Skip("no ffmpeg here")
	}
	r, c := idleRack(t, "lorenz")
	dir := t.TempDir()
	r.SaveDirSet(dir)
	if err := r.RecordStart(); err != nil {
		t.Fatal(err)
	}
	l, rt := make([]float32, sampleRate/20), make([]float32, sampleRate/20)
	for range 40 {
		c.t = c.t.Add(time.Second / 20)
		r.Fill(l, rt)
		if f := gpuFrame(t, r, 320, 200); f.Take != nil {
			if m := f.Take.Into(); m != nil {
				f.Take.Done(m)
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.mu.Lock()
	scr := r.recordScreenNow()
	r.mu.Unlock()
	if scr.time != "00:00:02" || scr.tally != "REC" || scr.foot != "WEBM  320×200  FULL" {
		t.Errorf("the monitor says %+v", scr)
	}
	r.Close()
	files, _ := filepath.Glob(filepath.Join(dir, "*.webm")) //nolint:errcheck // a pattern of the test's own
	if len(files) != 1 {
		t.Fatalf("%d files", len(files))
	}
	if st, err := os.Stat(files[0]); err != nil || st.Size() < 1000 {
		t.Errorf("%v, %v", st, err)
	}
	if err := r.SoundErr(); err != nil {
		t.Error(err)
	}
}
