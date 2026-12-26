//go:build unix && !js

package server

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// ffmpegFake puts an ffmpeg on PATH that gives silence without an end, and
// answers the process that does, 0 if there is none for as long as within.
func ffmpegFake(t *testing.T) (process func(within time.Duration) int) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "process")
	script := "#!/bin/sh\ncase \"$*\" in *f32le*) echo $$ > '" + log + ".new'; mv '" + log + ".new' '" + log + "'; exec cat /dev/zero;; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(script), 0o700); err != nil { //nolint:gosec // it has to run
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func(within time.Duration) int {
		for until := time.Now().Add(within); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
			if b, err := os.ReadFile(log); err == nil { //nolint:gosec // the test's own
				pid, _ := strconv.Atoi(strings.TrimSpace(string(b))) //nolint:errcheck // 0 fails the test
				return pid
			}
		}
		return 0
	}
}

// A window outlives the rack in one of its tabs, so a song may not go on being
// read once its rack is closed, nor when the rack did not start.
func TestAClosedRackLeavesNoSongBehind(t *testing.T) {
	music, sets := rackMusic, rackSets
	t.Cleanup(func() { rackMusic, rackSets = music, sets })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.mp3"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := rackMusic.Set(dir); err != nil {
		t.Fatal(err)
	}
	gone := func(pid int) bool {
		for range 500 {
			if syscall.Kill(pid, 0) != nil {
				return true
			}
			time.Sleep(10 * time.Millisecond)
		}
		return false
	}

	process := ffmpegFake(t)
	rackSets = []string{"radio-power=1"}
	_, stop, err := rackStart()
	if err != nil {
		t.Fatal(err)
	}
	pid := process(10 * time.Second)
	if pid == 0 || syscall.Kill(pid, 0) != nil {
		t.Fatal("the song is not being read")
	}
	stop()
	if !gone(pid) {
		t.Error("the song is read on after the rack is closed")
	}

	process = ffmpegFake(t)
	rackSets = []string{"radio-power=1", "no-such-control=1"}
	if _, _, err := rackStart(); err == nil {
		t.Fatal("a rack started with a control it has not")
	}
	// Closed so soon, ffmpeg may never have started.
	if pid := process(300 * time.Millisecond); pid != 0 && !gone(pid) {
		t.Error("the song is read on though the rack did not start")
	}
}
