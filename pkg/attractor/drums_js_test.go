//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/drumkit"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// keypadEvent is a keydown of the key with code, sent to an element with
// tag, no modifier held.
func keypadEvent(code, tag string) js.Value {
	t := js.Global().Get("Object").New()
	t.Set("tagName", tag)
	t.Set("isContentEditable", false)
	e := js.Global().Get("Object").New()
	e.Set("code", code)
	e.Set("key", "")
	e.Set("target", t)
	for _, m := range []string{"repeat", "ctrlKey", "metaKey", "altKey"} {
		e.Set(m, false)
	}
	return e
}

func TestAKeypadKeyPlaysADrum(t *testing.T) {
	for code, want := range drumkit.Keypad {
		if n, ok := keypadHit(keypadEvent(code, "BODY")); !ok || n != want {
			t.Errorf("%s on the page played %d, %v; want %d", code, n, ok, want)
		}
	}
	if n, ok := keypadHit(keypadEvent("Numpad1", "CANVAS")); !ok || n != 38 {
		t.Errorf("Numpad1 on the model's canvas played %d, %v", n, ok)
	}
	for _, code := range []string{"KeyZ", "Digit1", "Enter", "Minus"} {
		if _, ok := keypadHit(keypadEvent(code, "BODY")); ok {
			t.Errorf("%s played a drum: only the keypad does", code)
		}
	}
}

func TestAKeypadKeyInATextFieldPlaysNothing(t *testing.T) {
	for _, tag := range []string{"INPUT", "TEXTAREA", "SELECT"} {
		if _, ok := keypadHit(keypadEvent("Numpad0", tag)); ok {
			t.Errorf("Numpad0 typed into a %s played a drum", tag)
		}
	}
	e := keypadEvent("Numpad0", "DIV")
	e.Get("target").Set("isContentEditable", true)
	if _, ok := keypadHit(e); ok {
		t.Error("Numpad0 typed into an editable element played a drum")
	}
	for _, m := range []string{"repeat", "ctrlKey", "metaKey", "altKey"} {
		e := keypadEvent("Numpad0", "BODY")
		e.Set(m, true)
		if _, ok := keypadHit(e); ok {
			t.Errorf("Numpad0 with %s played a drum", m)
		}
	}
}

// The instrument's terminal has the keyboard at boot: the keypad plays the
// Drums there while its panel takes no text, as the Keys' letters do.
func TestAKeypadKeyInTheInstrumentPlaysADrum(t *testing.T) {
	keysState(t)
	instrumentRunning = true
	term := keyTarget(t, "TEXTAREA", "xterm-helper-textarea", false, true)
	e := keyEvent("1", term)
	e.Set("code", "Numpad1")
	if n, ok := keypadHit(e); !ok || n != 38 {
		t.Errorf("Numpad1 in the instrument played %d, %v; want the snare", n, ok)
	}
	instrumentTextTaking = true
	if _, ok := keypadHit(e); ok {
		t.Error("Numpad1 played a drum while the panel takes text")
	}
}

// A keypad digit is the Drums', never the Keys' tracker digit of the same
// character; the top row's digit still plays the Keys.
func TestAKeypadDigitPlaysNoKey(t *testing.T) {
	keysState(t)
	body := keyTarget(t, "BODY", "", false, false)
	if _, ok := keysynth.TrackerNote("2"); !ok {
		t.Skip("2 is no tracker key")
	}
	pad := keyEvent("2", body)
	pad.Set("code", "Numpad2")
	if midi, ok := keys.keyNote(pad); ok {
		t.Errorf("Numpad2 played the Keys' %d", midi)
	}
	top := keyEvent("2", body)
	top.Set("code", "Digit2")
	if _, ok := keys.keyNote(top); !ok {
		t.Error("the top row's 2 played no note")
	}
}
