//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// keyTarget is an element a key is sent to: tag, its classes, whether it is
// editable, and whether it is inside the instrument (#instrument).
func keyTarget(t *testing.T, tag, class string, editable, inInstrument bool) js.Value {
	t.Helper()
	el := js.Global().Get("Object").New()
	el.Set("tagName", tag)
	el.Set("isContentEditable", editable)
	cl := js.Global().Get("Object").New()
	contains := js.FuncOf(func(_ js.Value, a []js.Value) any { return a[0].String() == class })
	closest := js.FuncOf(func(_ js.Value, a []js.Value) any {
		if inInstrument && a[0].String() == "#instrument" {
			return js.Global().Get("Object").New()
		}
		return js.Null()
	})
	t.Cleanup(contains.Release)
	t.Cleanup(closest.Release)
	cl.Set("contains", contains)
	el.Set("classList", cl)
	el.Set("closest", closest)
	return el
}

// keyEvent is a keydown of key at target, with no modifier.
func keyEvent(key string, target js.Value) js.Value {
	e := js.Global().Get("Object").New()
	e.Set("key", key)
	e.Set("target", target)
	for _, m := range []string{"repeat", "ctrlKey", "metaKey", "altKey"} {
		e.Set(m, false)
	}
	return e
}

// keysState keeps the Keys, the instrument and the model as a test found them.
func keysState(t *testing.T) {
	t.Helper()
	on, running, taking, mode := keys.on, instrumentRunning, instrumentTextTaking, run.selectedMode
	t.Cleanup(func() {
		keys.on, instrumentRunning, instrumentTextTaking, run.selectedMode = on, running, taking, mode
	})
	keys.on, instrumentRunning, instrumentTextTaking, run.selectedMode = true, false, false, "lorenz"
}

func TestAKeyOnThePagePlaysANote(t *testing.T) {
	keysState(t)
	want, _ := keysynth.TrackerNote("z")
	if midi, ok := keys.keyNote(keyEvent("z", keyTarget(t, "BODY", "", false, false))); !ok || midi != want {
		t.Fatalf("z on the page played %d, %v; want %d", midi, ok, want)
	}
	if _, ok := keys.keyNote(keyEvent("Z", keyTarget(t, "CANVAS", "", false, false))); !ok {
		t.Error("Z on the model's canvas played nothing")
	}
	e := keyEvent("z", keyTarget(t, "BODY", "", false, false))
	e.Set("altKey", true)
	if _, ok := keys.keyNote(e); ok {
		t.Error("Alt+Z played a note")
	}
	run.selectedMode = "pong"
	if _, ok := keys.keyNote(keyEvent("w", keyTarget(t, "BODY", "", false, false))); ok {
		t.Error("W played a note while Pong takes it")
	}
}

// Every field text is typed into keeps its letters: the equation, parameter,
// shader, path, link, preset, search and scope text fields are inputs and
// textareas, and the terminal, host terminal and desk models type into the
// terminal's own textarea.
func TestAKeyTypedIntoTextPlaysNoNote(t *testing.T) {
	keysState(t)
	instrumentRunning = true
	for _, c := range []struct {
		name string
		el   js.Value
	}{
		{"an input", keyTarget(t, "INPUT", "", false, false)},
		{"a select", keyTarget(t, "SELECT", "", false, false)},
		{"a textarea", keyTarget(t, "TEXTAREA", "", false, false)},
		{"an editable element", keyTarget(t, "DIV", "", true, false)},
		{"a terminal model", keyTarget(t, "TEXTAREA", "xterm-helper-textarea", false, false)},
		{"an input in the instrument's window", keyTarget(t, "INPUT", "", false, true)},
	} {
		if _, ok := keys.keyNote(keyEvent("z", c.el)); ok {
			t.Errorf("z typed into %s played a note", c.name)
		}
	}
}

// The instrument's terminal takes the keyboard as the page starts and
// whenever the model is clicked (d66e7e05). While its panel runs, letters
// it does not read as text are the Keys'; at its shell, or in its filter or
// a text control, they are text.
func TestTheInstrumentPlaysWhileItsPanelTakesNoText(t *testing.T) {
	keysState(t)
	inst := keyTarget(t, "TEXTAREA", "xterm-helper-textarea", false, true)
	instrumentRunning = true
	if _, ok := keys.keyNote(keyEvent("z", inst)); !ok {
		t.Fatal("z in the instrument's terminal played nothing while its panel runs")
	}
	instrumentTextTaking = true
	if _, ok := keys.keyNote(keyEvent("z", inst)); ok {
		t.Error("z played a note while the panel takes text")
	}
	instrumentTextTaking, instrumentRunning = false, false
	if _, ok := keys.keyNote(keyEvent("z", inst)); ok {
		t.Error("z played a note at the instrument's shell")
	}
}

// The Keys hear the document in the capture phase: the instrument's terminal
// stops every key it is sent, so a key never bubbles back up to the
// document while it has the keyboard.
func TestTheKeysListenInTheCapturePhase(t *testing.T) {
	type listener struct {
		fn      js.Value
		capture bool
	}
	heard := map[string]listener{}
	d := js.Global().Get("Object").New()
	add := js.FuncOf(func(_ js.Value, a []js.Value) any {
		heard[a[0].String()] = listener{a[1], len(a) > 2 && a[2].Get("capture").Bool()}
		return nil
	})
	t.Cleanup(add.Release)
	d.Set("addEventListener", add)
	defer dom.Swap(dom.Swap(d))
	var downs, ups []string
	keyCapture(func(e js.Value) { downs = append(downs, e.Get("key").String()) },
		func(e js.Value) { ups = append(ups, e.Get("key").String()) })
	for _, name := range []string{"keydown", "keyup"} {
		l, ok := heard[name]
		if !ok || !l.capture {
			t.Fatalf("%s is not heard in the capture phase: %+v", name, l)
		}
		l.fn.Invoke(keyEvent("z", js.Null()))
	}
	if len(downs) != 1 || len(ups) != 1 {
		t.Errorf("heard downs %v and ups %v, want one each", downs, ups)
	}
}

// A piano key pressed takes the keyboard from a text field, which kept it:
// the press does not move the focus itself.
func TestAPianoKeyTakesTheKeyboardFromAField(t *testing.T) {
	for _, c := range []struct {
		name            string
		tag             string
		running         bool
		touched         bool
		blurs, instGets bool
	}{
		{"a field, no instrument", "INPUT", false, false, true, false},
		{"a field, the instrument running", "INPUT", true, false, true, true},
		{"a field, by a finger", "INPUT", true, true, true, false},
		{"the page", "BODY", true, false, false, false},
	} {
		keysState(t)
		instrumentRunning = c.running
		blurred, focused := false, false
		el := keyTarget(t, c.tag, "", false, false)
		blur := js.FuncOf(func(js.Value, []js.Value) any { blurred = true; return nil })
		focus := js.FuncOf(func(js.Value, []js.Value) any { focused = true; return nil })
		inst := js.Global().Get("Object").New()
		inst.Set("focus", focus)
		query := js.FuncOf(func(js.Value, []js.Value) any { return inst })
		el.Set("blur", blur)
		d := js.Global().Get("Object").New()
		d.Set("activeElement", el)
		d.Set("querySelector", query)
		old := dom.Swap(d)
		keyboardTake(c.touched)
		dom.Swap(old)
		blur.Release()
		focus.Release()
		query.Release()
		if blurred != c.blurs || focused != c.instGets {
			t.Errorf("%s: blurred %v, instrument focused %v; want %v, %v", c.name, blurred, focused, c.blurs, c.instGets)
		}
	}
}
