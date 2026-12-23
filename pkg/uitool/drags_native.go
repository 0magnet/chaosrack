//go:build linux && !js

package uitool

import (
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// nativeDotDragged runs bin's Gio window on an Xvfb of its own and drags a
// dot of the Rubber Bands in it with the X server's pointer.
func (d *dragsCheck) nativeDotDragged(bin string) error {
	x, err := xvfbStart(parityW, parityH)
	if err != nil {
		return err
	}
	home, err := os.MkdirTemp("", "drags-home-")
	if err != nil {
		return err
	}
	atExit = append(atExit, func() { _ = os.RemoveAll(home) }) //nolint:errcheck // a temp dir
	args := []string{"gio", "start"}
	for _, s := range []string{"mode-select=bands", "auto-rotate=0", "bands-drift=0", "bands-turn=0", "view-mon-on=0", "rec-mon-on=0", "bay-visual-0-mon-on=0"} {
		args = append(args, "--set", s)
	}
	cmd := exec.Command(bin, args...) //nolint:gosec // the binary under test
	cmd.Env = append(os.Environ(), "DISPLAY="+x.name, "WAYLAND_DISPLAY=", "HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "XDG_CACHE_HOME="+filepath.Join(home, ".cache"),
		"XDG_DATA_HOME="+filepath.Join(home, ".local"), "LIBGL_ALWAYS_SOFTWARE=1")
	if err := childStart(cmd); err != nil {
		return err
	}
	dotsNow := func(name string) ([]dragsPoint, error) {
		m, err := x.shot()
		if err != nil {
			return nil, err
		}
		if *dragsOut != "" {
			savePNG(filepath.Join(*dragsOut, name+".png"), m)
		}
		return whiteDots(m.SubImage(image.Rect(0, 0, parityW, parityH/3)), 1), nil
	}
	// The dots are up once two looks find the same ones.
	var dots []dragsPoint
	for deadline := time.Now().Add(2 * time.Minute); ; time.Sleep(time.Second) {
		x.windowsFit(parityW, parityH)
		now, err := dotsNow("native-before")
		if err != nil {
			return err
		}
		still := len(now) >= 3 && len(now) == len(dots)
		for i := range now {
			still = still && now[i].to(dots[i]) < 1
		}
		if dots = now; still {
			break
		}
		if time.Now().After(deadline) {
			return errors.New("the dots never came up")
		}
	}
	from := dotApart(dots)
	to := dragsPoint{parityW/2 + 0.3*(from.x-parityW/2), from.y + 40}
	at := func(p dragsPoint) { x.pointerMove(int(math.Round(p.x)), int(math.Round(p.y))) }
	at(from)
	time.Sleep(300 * time.Millisecond)
	x.pointerButton(true)
	const steps = 12
	for s := 1; s <= steps; s++ {
		k := float64(s) / steps
		at(dragsPoint{from.x + k*(to.x-from.x), from.y + k*(to.y-from.y)})
		time.Sleep(50 * time.Millisecond)
	}
	x.pointerButton(false)
	// A dot stays where it was let go. The pointer goes aside, as a tooltip
	// beside it (a runner's missing sound) would lie over the dot.
	at(dragsPoint{parityW / 8, parityH / 5})
	var off float64
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(500 * time.Millisecond) {
		now, err := dotsNow("native-dragged")
		if err != nil {
			return err
		}
		if off = nearestDot(now, to); off < dragsNear || time.Now().After(deadline) {
			break
		}
	}
	if off >= dragsNear {
		return fmt.Errorf("pressed at %.0f, %.0f and let go at %.0f, %.0f, the dot is %.1f from there", from.x, from.y, to.x, to.y, off)
	}
	return nil
}
