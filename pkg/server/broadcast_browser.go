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
)

// browserKeep runs the browser on url while ctx lasts, starting it again
// if it dies.
func browserKeep(ctx context.Context, bin, url string, q streamQuality, log func(string, ...any)) {
	wait := browserWaitFirst
	for ctx.Err() == nil {
		start := time.Now()
		err := browserRun(ctx, bin, url, q)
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
// exits or ctx ends.
func browserRun(ctx context.Context, bin, url string, q streamQuality) error {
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
	select {
	case err := <-exited:
		return err
	case <-ctx.Done():
		browserGroupStop(cmd)
		var err error
		select {
		case err = <-exited:
		case <-time.After(5 * time.Second):
			browserGroupKill(cmd)
			err = <-exited
		}
		return errors.Join(ctx.Err(), err)
	}
}
