package rackcanvas

import (
	"unicode"

	"github.com/0magnet/progterm/glterm"
)

// KeyPlayer is a rack played from the computer keyboard as the page is: a
// game's keys and the Keys' tracker rows, held from down to up. *rackhost.Rack
// is one.
type KeyPlayer interface {
	KeyPlay(key string, down bool) bool
}

// keyPlayName is a key as KeyPlayer names it: a typed letter, digit or mark
// in lower case, "up" or "down" for those arrows, or "" for any other key or
// a key with Ctrl, Alt or Meta, which the page leaves to the browser.
func keyPlayName(e glterm.KeyEvent) string {
	if e.Mods&(glterm.Ctrl|glterm.Alt|glterm.Meta) != 0 {
		return ""
	}
	switch e.Key {
	case glterm.KeyUp:
		return "up"
	case glterm.KeyDown:
		return "down"
	case glterm.KeyNone:
		if e.Rune > ' ' {
			return string(unicode.ToLower(e.Rune))
		}
	}
	return ""
}

// KeyRelease lets go of a key the rack plays.
func (c *Canvas) KeyRelease(e glterm.KeyEvent) {
	c.keyPlay(e, false)
}

// keyPlay offers a key to the rack to play, and reports whether it did. A
// press of a key already held is the keyboard's auto-repeat, which X11 sends
// without a release between (Gio cannot ask for X's detectable auto-repeat):
// it is taken and plays nothing, or a held note would sound again 25 times a
// second.
func (c *Canvas) keyPlay(e glterm.KeyEvent, down bool) bool {
	name := keyPlayName(e)
	if name == "" || c.keyPlayer == nil {
		return false
	}
	if !down {
		delete(c.keysHeld, name)
		return c.keyPlayer.KeyPlay(name, false)
	}
	if c.keysHeld[name] {
		return true
	}
	if !c.keyPlayer.KeyPlay(name, true) {
		return false
	}
	if c.keysHeld == nil {
		c.keysHeld = map[string]bool{}
	}
	c.keysHeld[name] = true
	return true
}
