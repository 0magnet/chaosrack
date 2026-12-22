//go:build !js

package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// browserFake is a browser that writes a line to starts and stays up.
func browserFake(t *testing.T) (bin, starts string) {
	t.Helper()
	dir := t.TempDir()
	bin, starts = filepath.Join(dir, "browser"), filepath.Join(dir, "starts")
	script := "#!/bin/sh\necho start >> '" + starts + "'\nexec sleep 60\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil { //nolint:gosec // it has to run
		t.Fatal(err)
	}
	return bin, starts
}

func browserStarts(starts string) int {
	b, _ := os.ReadFile(starts) //nolint:errcheck,gosec // not started is no file
	return strings.Count(string(b), "start")
}

// A browser whose page no longer broadcasts is started again, though it
// has not exited.
func TestABrowserWithAHungPageIsStartedAgain(t *testing.T) {
	bin, starts := browserFake(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	done := make(chan struct{})
	idle := func(time.Time) bool { return browserStarts(starts) == 1 }
	go func() {
		defer close(done)
		browserKeep(ctx, bin, "http://127.0.0.1:1/", streamQuality{640, 360, 30}, idle, t.Logf)
	}()
	for browserStarts(starts) < 2 && ctx.Err() == nil {
		time.Sleep(50 * time.Millisecond)
	}
	if n := browserStarts(starts); n < 2 {
		t.Errorf("the browser was started %d times", n)
	}
	cancel()
	<-done
}

func TestIdleCountsFromWhenASessionCouldBegin(t *testing.T) {
	long := time.Now().Add(-browserIdleMost - time.Second)
	for _, c := range []struct {
		name  string
		b     *broadcaster
		since time.Time
		want  bool
	}{
		{"never a session", &broadcaster{}, long, true},
		{"just started", &broadcaster{}, time.Now(), false},
		{"on air", &broadcaster{busy: true}, long, false},
		{"waiting out the backoff", &broadcaster{next: time.Now().Add(time.Minute)}, long, false},
		{"the last session long over", &broadcaster{next: long}, long.Add(-time.Hour), true},
	} {
		if got := c.b.idle(c.since); got != c.want {
			t.Errorf("%s: idle is %v", c.name, got)
		}
	}
}
