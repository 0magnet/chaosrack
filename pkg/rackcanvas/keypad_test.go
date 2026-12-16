package rackcanvas

import (
	"image"
	"strings"
	"testing"

	"github.com/0magnet/progterm/glterm"
)

// drumsHeard is a rack whose keyboard and keypad both play, remembering what.
type drumsHeard struct {
	keysHeard
	codes []string
}

func (d *drumsHeard) KeypadPlay(code string) bool {
	d.codes = append(d.codes, code)
	return true
}

// A keypad key plays a drum and not what the same digit on the top row
// plays; the top row's digit plays as before; a held key plays once.
func TestTheKeypadPlaysADrumAndTheTopRowDoesNot(t *testing.T) {
	c := canvasNew(t)
	heard := &drumsHeard{}
	c.keyPlayer, c.keypad = heard, heard

	kp1 := glterm.KeyEvent{Rune: '1', Mods: glterm.Keypad}
	c.Key(kp1)
	c.Key(kp1) // auto-repeat
	c.KeyRelease(kp1)
	c.Key(glterm.KeyEvent{Key: glterm.KeyEnter, Mods: glterm.Keypad})
	if want := []string{"Numpad1", "NumpadEnter"}; len(heard.codes) != 2 || heard.codes[0] != want[0] || heard.codes[1] != want[1] {
		t.Fatalf("the keypad played %v, want %v", heard.codes, want)
	}
	if len(heard.keys) != 0 {
		t.Fatalf("the keypad also played keys %v", heard.keys)
	}

	c.Key(glterm.KeyEvent{Rune: '1'})
	c.KeyRelease(glterm.KeyEvent{Rune: '1'})
	if len(heard.codes) != 2 {
		t.Fatalf("the top row's 1 played drums %v", heard.codes[2:])
	}
	if len(heard.keys) != 1 || heard.keys[0] != "1" {
		t.Fatalf("the top row's 1 played %v, want [1]", heard.keys)
	}

	c.Key(glterm.KeyEvent{Rune: '1', Mods: glterm.Keypad | glterm.Ctrl})
	if len(heard.codes) != 2 {
		t.Fatal("Ctrl with a keypad key played a drum")
	}
}

// While a text control is typed into, the keypad types its digits there
// and plays no drum.
func TestTheKeypadTypesIntoATextControl(t *testing.T) {
	c := canvasNew(t)
	heard := &drumsHeard{}
	c.keyPlayer, c.keypad = heard, heard
	sel, _ := c.surf.Index("bay-visual-0-sel-all")
	if err := c.surf.Set(sel, "custom"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	c.Draw(image.Pt(900, 700), 1)
	eq, _ := c.surf.Index("custom-eq-0")
	for ci := range c.surf.Layout.Cells {
		if c.surf.Shown(ci) == eq {
			cr := c.toDevice(c.surf.Layout.Cells[ci].Rect)
			click(c, image.Pt((cr.Min.X+cr.Max.X)/2, cr.Min.Y+int(30*c.scale)))
		}
	}
	if c.edit == nil {
		t.Fatal("a click on the equation opened no field")
	}
	before := string(c.edit.buf)
	c.Key(glterm.KeyEvent{Rune: '7', Mods: glterm.Keypad})
	if len(heard.codes) != 0 {
		t.Fatalf("typing into the equation played drums %v", heard.codes)
	}
	if got := string(c.edit.buf); len(got) != len(before)+1 || strings.Count(got, "7") != strings.Count(before, "7")+1 {
		t.Fatalf("the field holds %q after keypad 7, want a 7 typed in", got)
	}
}
