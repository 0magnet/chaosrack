//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"testing"
)

// Every control a permalink carries has to exist, and the table has to
// agree with the markup about what KIND it is: a select read as a checkbox
// restores as "off" and takes the setting out of every shared link
// silently. Two entries here changed kind in one commit — Views became a
// grid dial and A/B became a focus dial — which is exactly when this goes
// wrong unnoticed.
func TestEveryPermalinkControlExistsAndMatchesItsKind(t *testing.T) {
	for _, p := range permaCtls {
		i := strings.Index(controlsBody, `id="`+p.id+`"`)
		if i < 0 {
			if p.id == "mp-loop" || strings.HasPrefix(p.id, "loop-mute") { // built by player_js.go and looper_js.go
				continue
			}
			t.Errorf("permalink %q names %s, which is not in the panel markup",
				p.key, p.id)
			continue
		}
		// Walk back to the tag this id sits on.
		start := strings.LastIndex(controlsBody[:i], "<")
		if start < 0 {
			continue
		}
		tag := controlsBody[start:i]
		isCheck := strings.Contains(tag, "<input") && strings.Contains(tag, `type="checkbox"`)
		isSelect := strings.HasPrefix(tag, "<select")
		isColor := strings.Contains(tag, "<input") && strings.Contains(tag, `type="color"`)
		switch {
		case p.check && !isCheck:
			t.Errorf("permalink %q reads %s as a checkbox, but the markup has %q",
				p.key, p.id, strings.TrimSpace(tag))
		case !p.check && isCheck:
			t.Errorf("permalink %q reads %s as a value, but the markup has a checkbox",
				p.key, p.id)
		case !p.check && !isSelect && !isColor:
			t.Errorf("permalink %q reads %s as a select or color, but the markup has %q",
				p.key, p.id, strings.TrimSpace(tag))
		}
	}
	// And no two entries share a key, which would make one of them
	// unreachable in a link.
	seen := map[string]string{}
	for _, p := range permaCtls {
		if prev, dup := seen[p.key]; dup {
			t.Errorf("key %q is used by both %s and %s", p.key, prev, p.id)
		}
		seen[p.key] = p.id
	}
}

// A pose or a route level of NaN is refused where the link is read, so it
// never reaches the camera or the modulation.
func TestALinkCannotCarryNaNIntoThePoseOrARoute(t *testing.T) {
	was := [3]float32{view.angleX, view.angleY, view.angleZ}
	defer func() { view.angleX, view.angleY, view.angleZ = was[0], was[1], was[2] }()
	view.angleX, view.angleY, view.angleZ = 0.25, 0.5, 0.75
	for _, rot := range []string{"NaN,0,0", "0,Inf,0", "0,0,-Infinity"} {
		applyRot(rot)
		if view.angleX != 0.25 || view.angleY != 0.5 || view.angleZ != 0.75 {
			t.Fatalf("rot=%s moved the pose to %v, %v, %v", rot, view.angleX, view.angleY, view.angleZ)
		}
	}
	if _, ok := parseModRoute("mono~0,1~NaN"); ok {
		t.Error("a route whose level is NaN was taken")
	}
	if m, ok := parseModRoute("mono~NaN,1~0.4"); !ok || m.bands[0] != 0 {
		t.Errorf("a band of NaN came back %+v (%v), want it read as 0", m, ok)
	}
}

// A link written before a control was renamed still says what it said: the
// Front switch is the Fore knob at +1 unless the link names the knob itself,
// and the Spectro-skin switch is the skin selector on "spectrogram".
func TestAnOldLinksKeysAreReadAsTheyAreSpelledNow(t *testing.T) {
	for _, c := range []struct {
		h, key, val      string
		wantKey, wantVal string
		wantOK           bool
	}{
		{"#lorenz&fr=1", "fr", "1", "fo", "1", true},
		{"#lorenz&fr=0", "fr", "0", "", "", false},
		{"#lorenz&fr=1&fo=0.5", "fr", "1", "", "", false},
		{"#lorenz&sk=1", "sk", "1", "sk", "spectrogram", true},
		{"#lorenz&sk=0", "sk", "0", "sk", "", true},
		{"#lorenz&sk=desk", "sk", "desk", "sk", "desk", true},
		{"#lorenz&rx=2", "rx", "2", "rx", "2", true},
	} {
		key, val, ok := currentLinkKey(c.h, c.key, c.val)
		if key != c.wantKey || val != c.wantVal || ok != c.wantOK {
			t.Errorf("%s: %s=%s read as %q=%q (%v), want %q=%q (%v)",
				c.h, c.key, c.val, key, val, ok, c.wantKey, c.wantVal, c.wantOK)
		}
	}
}

// A route's key in a link reads back as the parameter it was written for,
// for every model: the graphic artist's parameters are not named for their
// model, and their routes were lost on loading.
func TestModRouteKeysReadBack(t *testing.T) {
	was := run.selectedMode
	defer func() { run.selectedMode = was }()
	for mode := range attractorParams {
		run.selectedMode = mode
		for _, p := range modParams(mode) {
			if got := modRouteParamID(mode, paramKey(p.ID)); got != p.ID {
				t.Errorf("%s: %s is read back as %s", mode, p.ID, got)
			}
		}
	}
}

// A Custom link cut inside an escape loads what is left of it. It ended the
// program, and a reload read the same link again.
func TestACutCustomLinkDoesNotEndThePage(t *testing.T) {
	was := custom
	defer func() { custom = was }()
	custom.applyCustomEq("10*(y-x);x*(28-z)-y%2")
	if custom.eq[0] != "10*(y-x)" || custom.eq[1] != "x*(28-z)-y%2" {
		t.Errorf("the equations are %q", custom.eq)
	}
}
