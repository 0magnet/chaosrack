//go:build !js

package server

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// browserNames are the browsers stream looks for, after --browser and
// $CHROME: on PATH, then where Brave's packages put it.
var browserNames = []string{
	"brave", "brave-browser", "chromium", "chromium-browser", "google-chrome",
	"/opt/brave.com/brave/brave", "/opt/brave.com/brave-nightly/brave",
}

// browserFind is the browser to run headless.
func browserFind(flag string) (string, error) {
	for _, b := range append([]string{flag, os.Getenv("CHROME")}, browserNames...) {
		if b == "" {
			continue
		}
		if p, err := exec.LookPath(b); err == nil {
			return p, nil
		}
	}
	return "", errors.New("stream needs a Chromium-family browser to draw the page: none found, so name one with --browser")
}

// browserArgs runs the page headless at q's size, on the GPU, muted, with
// sound allowed to start without a click and timers never throttled.
func browserArgs(profile, url string, q streamQuality) []string {
	return []string{
		"--headless=new",
		"--user-data-dir=" + profile,
		"--window-size=" + strconv.Itoa(q.w) + "," + strconv.Itoa(q.h),
		"--force-device-scale-factor=1",
		"--no-first-run", "--no-default-browser-check",
		"--disable-background-networking",
		"--disable-background-timer-throttling",
		"--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows",
		// Muted, so the page is not heard on this machine's speakers and
		// so not recorded again by serve --audio. The recording takes the
		// sound before the speakers.
		"--mute-audio",
		"--autoplay-policy=no-user-gesture-required",
		"--use-angle=gl-egl", "--ignore-gpu-blocklist",
		url,
	}
}

// The waits between the browser's starts, when it keeps dying.
const (
	browserWaitFirst = 2 * time.Second
	browserWaitMost  = time.Minute

	// browserIdleMost is how long the page may go without broadcasting once
	// the server would take it, a slow first load included.
	browserIdleMost = 2 * time.Minute
	browserIdleLook = time.Second
)

// errBrowserIdle is why a browser that still ran was stopped.
var errBrowserIdle = errors.New("its page stopped broadcasting")

// browserKeep runs the browser on url while ctx lasts, starting it again
// if it dies or sits idle. stopped is called each time it has stopped.
func browserKeep(ctx context.Context, bin, url string, q streamQuality, idle func(since time.Time) bool, stopped func(), log func(string, ...any)) {
	wait := browserWaitFirst
	for ctx.Err() == nil {
		start := time.Now()
		err := browserRun(ctx, bin, url, q, idle)
		stopped()
		if ctx.Err() != nil {
			return
		}
		if time.Since(start) > browserWaitMost {
			wait = browserWaitFirst
		}
		log("stream: the browser stopped (%v); starting it again in %s", err, wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(2*wait, browserWaitMost)
	}
}

// browserRun runs the browser once, with a profile of its own, until it
// exits, ctx ends or idle says its page has stopped broadcasting.
func browserRun(ctx context.Context, bin, url string, q streamQuality, idle func(since time.Time) bool) error {
	profile, err := os.MkdirTemp("", "chaosrack-stream-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profile)                               //nolint:errcheck // a temp dir
	cmd := exec.Command(bin, browserArgs(profile, url, q)...) //nolint:gosec // the browser the operator named or we found
	browserGroupOwn(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting %s: %w", bin, err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	start := time.Now()
	look := time.NewTicker(browserIdleLook)
	defer look.Stop()
	for {
		select {
		case err := <-exited:
			return err
		case <-ctx.Done():
			return errors.Join(ctx.Err(), browserEnd(cmd, exited))
		case <-look.C:
			if idle(start) {
				_ = browserEnd(cmd, exited) //nolint:errcheck // stopped on purpose
				return errBrowserIdle
			}
		}
	}
}

// browserEnd stops the browser cmd runs, and gives how it exited.
func browserEnd(cmd *exec.Cmd, exited <-chan error) error {
	browserGroupStop(cmd)
	select {
	case err := <-exited:
		return err
	case <-time.After(5 * time.Second):
		browserGroupKill(cmd)
		return <-exited
	}
}

// idle reports whether the page of a browser started at since has gone
// browserIdleMost with no session it could have begun: hung, or crashed
// while the browser lives.
func (b *broadcaster) idle(since time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.next.After(since) {
		since = b.next
	}
	return !b.busy && time.Since(since) > browserIdleMost
}
