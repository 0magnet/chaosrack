//go:build !js

package screengrab

import (
	"errors"
	"testing"
)

func TestAScreenThatCannotBeShownSaysWhy(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	if _, err := Views(); !errors.Is(err, ErrWayland) {
		t.Errorf("under Wayland it says %v", err)
	}
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	if _, err := Open(0); !errors.Is(err, ErrNoX) {
		t.Errorf("without X it says %v", err)
	}
}
