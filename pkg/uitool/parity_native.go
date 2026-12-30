//go:build linux && !js

package uitool

import (
	"errors"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/jezek/xgb/xproto"
)

// parityNativeCapture runs bin's Gio window (chaosrack gio start) on an Xvfb
// of its own, on paritySets, and stitches its panel as the page's was: Home,
// then Page Down until the panel stops moving, each screen registered
// against the page's panel to find how far it scrolled.
func parityNativeCapture(bin string, page *parityPage) (passes [2]*parityPanel, err error) {
	d, err := xvfbStart(parityW, parityH)
	if err != nil {
		return passes, err
	}
	home, err := os.MkdirTemp("", "parity-home-")
	if err != nil {
		return passes, err
	}
	atExit = append(atExit, func() { _ = os.RemoveAll(home) }) //nolint:errcheck // a temp dir
	args := []string{"gio", "start", "--pose", parityPose}
	for _, s := range paritySets {
		args = append(args, "--set", s)
	}
	cmd := exec.Command(bin, args...) //nolint:gosec // the binary under test
	// A home of its own: the rack opens as it does the first time.
	cmd.Env = append(os.Environ(), "DISPLAY="+d.name, "WAYLAND_DISPLAY=", "HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "XDG_CACHE_HOME="+filepath.Join(home, ".cache"),
		"XDG_DATA_HOME="+filepath.Join(home, ".local"), "LIBGL_ALWAYS_SOFTWARE=1")
	logf, err := os.Create(filepath.Join(*parityOut, "native.log"))
	if err == nil {
		cmd.Stdout, cmd.Stderr = logf, logf
		atExit = append(atExit, func() { _ = logf.Close() }) //nolint:errcheck // a log
	}
	if err := childStart(cmd); err != nil {
		return passes, err
	}
	for deadline := time.Now().Add(30 * time.Second); d.windowsFit(parityW, parityH) == 0; time.Sleep(200 * time.Millisecond) {
		if time.Now().After(deadline) {
			return passes, errors.New("no window in 30 s")
		}
	}
	// The pointer over the model, where it neither turns a knob nor opens a
	// control's tooltip.
	d.pointerMove(parityW/2, 40)
	// Up to two minutes for the rack to come up: Gio draws with llvmpipe here.
	for deadline := time.Now().Add(2 * time.Minute); ; {
		time.Sleep(time.Second)
		d.windowsFit(parityW, parityH)
		shot, err := stillShot(d, page, nil, 0)
		if err != nil {
			return passes, err
		}
		_, mean := parityRegister(page.passes[0], shot, page.view0, page.view1, page.frameTop0-60, page.frameTop0+60)
		if mean < 25 {
			break
		}
		if time.Now().After(deadline) {
			savePNG(filepath.Join(*parityOut, "native-screen.png"), shot)
			return passes, fmt.Errorf("the panel never matched the page's (mean difference %.1f)", mean)
		}
	}
	for pass := range passes {
		if passes[pass], err = parityPass(d, page); err != nil {
			return passes, err
		}
	}
	return passes, nil
}

// parityScreen is the native window as a pass over its panel uses it: xDisplay.
type parityScreen interface {
	shot() (*image.RGBA, error)
	keyTap(sym xproto.Keysym)
}

const (
	// parityMoveWait is how long the panel may take to answer a key: a loaded
	// machine draws the rack's first frames in seconds.
	parityMoveWait = 10 * time.Second
	// parityEndNear is how many rows of the page's panel the native one may
	// end short of and be at its end.
	parityEndNear = 24
)

// parityPass scrolls the native panel from its top to its end and stitches
// it, each screen registered against the page's panel. A key the panel has not
// answered is not taken for its end: the pass is done when the page's last row
// has been seen, and not before.
func parityPass(d parityScreen, page *parityPage) (*parityPanel, error) {
	nat := parityPanelNew(len(page.passes[0].rows))
	end := page.passes[0].filledTo() - parityEndNear
	last, err := d.shot()
	if err != nil {
		return nil, err
	}
	d.keyTap(keysymHome)
	top, wait := page.frameTop0, 2*time.Second // it may be at its top already
	asked, was := time.Now(), top
	for i := 0; i < 40; {
		shot, err := stillShot(d, page, last, wait-time.Since(asked))
		if err != nil {
			return nil, err
		}
		from, to := top-(page.view1-page.view0)-20, was+2
		if i == 0 {
			from, to = page.frameTop0-60, page.frameTop0+60
		}
		var mean float64
		top, mean = parityRegister(page.passes[0], shot, page.view0, page.view1, from, to)
		if mean > 40 {
			savePNG(filepath.Join(*parityOut, "native-screen.png"), shot)
			return nil, fmt.Errorf("a native screen matched no part of the page's panel (mean difference %.1f)", mean)
		}
		if i == 0 && top != was {
			// Home may be under way still: its place is taken once it has kept it.
			last, asked, was = shot, time.Now(), top
			continue
		}
		nat.paste(shot, page.view0, page.view1, top)
		last = shot
		if nat.filledTo() >= end {
			return nat, nil
		}
		if i > 0 && top >= was-1 {
			if time.Since(asked) < parityMoveWait {
				continue // it drew something, and has not scrolled yet
			}
			savePNG(filepath.Join(*parityOut, "native-screen.png"), shot)
			return nil, fmt.Errorf("the panel stopped at row %d of %d: Page Down moved nothing in %s", nat.filledTo(), end, parityMoveWait)
		}
		d.keyTap(keysymPageDown)
		asked, was, wait = time.Now(), top, parityMoveWait
		i++
	}
	return nil, errors.New("the panel never reached its end")
}

// stillShot waits until two screens a moment apart show the panel the same,
// for at most five seconds, and returns the last. Given the screen before a
// key, it first waits up to wait for the panel to move from it.
func stillShot(d parityScreen, page *parityPage, last *image.RGBA, wait time.Duration) (*image.RGBA, error) {
	view := image.Rect(0, page.view0, parityW, page.view1)
	if last != nil {
		for deadline := time.Now().Add(wait); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
			m, err := d.shot()
			if err != nil {
				return nil, err
			}
			if meanDiff(last, m, view, image.Point{}) > 1 {
				break
			}
		}
	}
	prev, err := d.shot()
	if err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		time.Sleep(250 * time.Millisecond)
		m, err := d.shot()
		if err != nil {
			return nil, err
		}
		still := meanDiff(prev, m, view, image.Point{}) < 0.2
		prev = m
		if still {
			break
		}
	}
	return prev, nil
}

// meanDiff is the mean difference, over the three channels, of r in a and
// r+d in b.
func meanDiff(a, b *image.RGBA, r image.Rectangle, d image.Point) float64 {
	var s int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		pa := a.Pix[y*a.Stride+r.Min.X*4:]
		pb := b.Pix[(y+d.Y)*b.Stride+(r.Min.X+d.X)*4:]
		for i := 0; i < r.Dx()*4; i += 4 {
			s += absInt(int(pa[i])-int(pb[i])) + absInt(int(pa[i+1])-int(pb[i+1])) + absInt(int(pa[i+2])-int(pb[i+2]))
		}
	}
	return float64(s) / float64(3*r.Dx()*r.Dy())
}
