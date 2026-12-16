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
	if !c.keypadPlay(e, false) {
		c.keyPlay(e, false)
	}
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

// KeypadPlayer is a rack whose Drums the numeric keypad plays, by the key's
// KeyboardEvent.code (drumkit.Keypad). *rackhost.Rack is one.
type KeypadPlayer interface {
	KeypadPlay(code string) bool
}

// keypadCodes are the keypad's keys by what they type, as
// KeyboardEvent.code names them.
var keypadCodes = map[rune]string{
	'0': "Numpad0", '1': "Numpad1", '2': "Numpad2", '3': "Numpad3", '4': "Numpad4",
	'5': "Numpad5", '6': "Numpad6", '7': "Numpad7", '8': "Numpad8", '9': "Numpad9",
	'.': "NumpadDecimal", '+': "NumpadAdd", '-': "NumpadSubtract", '*': "NumpadMultiply", '/': "NumpadDivide",
}

// keypadCode is the KeyboardEvent.code of a key the window marked as the
// keypad's (glterm.Keypad), or "" for any other key or one with Ctrl, Alt
// or Meta, which the page leaves to the browser too.
func keypadCode(e glterm.KeyEvent) string {
	if e.Mods&glterm.Keypad == 0 || e.Mods&(glterm.Ctrl|glterm.Alt|glterm.Meta) != 0 {
		return ""
	}
	if e.Key == glterm.KeyEnter {
		return "NumpadEnter"
	}
	if e.Key != glterm.KeyNone {
		return ""
	}
	return keypadCodes[e.Rune]
}

// keypadPlay plays the Drums from a keypad key, and reports whether it did.
// A press of a key already held is auto-repeat, as in keyPlay, and plays
// nothing.
func (c *Canvas) keypadPlay(e glterm.KeyEvent, down bool) bool {
	code := keypadCode(e)
	if code == "" || c.keypad == nil {
		return false
	}
	held := "keypad " + code
	if !down {
		delete(c.keysHeld, held)
		return true
	}
	if c.keysHeld[held] {
		return true
	}
	if !c.keypad.KeypadPlay(code) {
		return false
	}
	if c.keysHeld == nil {
		c.keysHeld = map[string]bool{}
	}
	c.keysHeld[held] = true
	return true
}
