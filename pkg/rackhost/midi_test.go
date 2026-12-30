package rackhost

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/midicontrol"
)

// midiKeyboard is a keyboard plugged into a rack with MIDI on.
type midiKeyboard struct {
	rack *Rack
	send func(midicontrol.Message)
	pull func()
	off  bool // stop was called
}

func midiKeyboardPlug(t *testing.T) *midiKeyboard {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	k := &midiKeyboard{rack: r}
	r.MIDISourceSet(func(take func(midicontrol.Message), gone func()) (func(), error) {
		k.send, k.pull = take, gone
		return func() { k.off = true }, nil
	})
	set(t, r, midiSwitch, "1")
	if k.send == nil {
		t.Fatal("the switch opened nothing")
	}
	t.Cleanup(r.Close)
	return k
}

func (k *midiKeyboard) play(t *testing.T, bytes ...byte) {
	t.Helper()
	m, ok := midicontrol.MessageRead(bytes)
	if !ok {
		t.Fatalf("% x is no message", bytes)
	}
	k.send(m)
}

// held are the keys down.
func (k *midiKeyboard) held() (notes []int) {
	s := k.rack.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for m := range s.keys.held {
		notes = append(notes, m)
	}
	slices.Sort(notes)
	return notes
}

// comes waits for control id to stand at want, which a goroutine turns it to.
func (k *midiKeyboard) comes(t *testing.T, id, want string) {
	t.Helper()
	got := ""
	for range 200 {
		k.rack.mu.Lock()
		got = k.rack.value(id)
		k.rack.mu.Unlock()
		if got == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Errorf("%s stands at %s, want %s", id, got, want)
}

func TestAMIDIKeyboardPlaysTheKeys(t *testing.T) {
	k := midiKeyboardPlug(t)
	expect := func(what string, notes ...int) {
		t.Helper()
		if got := k.held(); !slices.Equal(got, notes) {
			t.Errorf("%s: %v are down, want %v", what, got, notes)
		}
	}
	k.play(t, 0x90, 60, 100)
	k.play(t, 0x90, 5, 100) // under the piano's lowest
	expect("a note on", 60)
	k.play(t, 0x80, 60, 0)
	expect("its note off")
	k.play(t, 0xB0, 64, 127)
	k.play(t, 0x92, 62, 50)
	k.play(t, 0x92, 62, 0)
	expect("under the pedal", 62)
	first := k.rack.sound.keys.held[62]
	k.play(t, 0x92, 62, 90)
	k.play(t, 0xB0, 64, 0)
	expect("struck again, and the pedal up", 62)
	if first.releaseAt < 0 && first == k.rack.sound.keys.held[62] && len(first.strikes) == 0 {
		t.Error("the kept note was not struck again")
	}
	k.play(t, 0x92, 62, 0)
	expect("and let go")
	k.play(t, 0x90, 60, 100)
	k.play(t, 0xB0, 123, 0)
	expect("all notes off")
	k.play(t, 0x99, 36, 100)
	if n := len(k.rack.sound.drums.hits); n != 1 {
		t.Errorf("channel 10 made %d hits", n)
	}
	expect("a drum")
}

func TestAMIDIKeyboardGoneLeavesNoNote(t *testing.T) {
	k := midiKeyboardPlug(t)
	for _, end := range []struct {
		what string
		do   func()
	}{
		{"pulled out", func() { k.pull() }},
		{"switched off", func() { set(t, k.rack, midiSwitch, "0") }},
	} {
		k.play(t, 0xB0, 64, 127)
		k.play(t, 0x90, 60, 100)
		k.play(t, 0x90, 64, 100)
		k.play(t, 0x80, 64, 0)
		k.play(t, 0xD0, 127)
		end.do()
		if got := k.held(); len(got) != 0 {
			t.Errorf("%s: %v are still down", end.what, got)
		}
		if k.rack.sound.keys.touch.press != 0 || k.rack.sound.keys.touch.pedal.Down() {
			t.Errorf("%s: the pedal or the pressure stays", end.what)
		}
	}
	if !k.off {
		t.Error("switched off, it still listens")
	}
	k.play(t, 0x90, 60, 100)
	if got := k.held(); len(got) != 0 {
		t.Errorf("a message on its way played %v", got)
	}
}

func TestMIDITurnsKnobs(t *testing.T) {
	k := midiKeyboardPlug(t)
	if err := k.rack.ModelSelect("lorenz"); err != nil {
		t.Fatal(err)
	}
	first, ok := attractor.MIDIModelKnob("lorenz", 0)
	if !ok {
		t.Fatal("the Lorenz has no knob")
	}
	k.play(t, 0xB0, 1, 0)
	k.play(t, 0xB0, 1, 127)
	c := k.rack.ctls[k.rack.byID[first.ID]]
	k.comes(t, first.ID, strconv.FormatFloat(c.Max, 'f', -1, 64))
	k.play(t, 0xB0, 21, 127)
	k.comes(t, "camera-zoom", "95")
	k.play(t, 0xB0, 28, 127)
	k.comes(t, "trail-slider", "500000")
	k.play(t, 0xB0, 24, 64) // 0.0079 of a knob with steps of 0.1
	k.comes(t, "rotation-controls-x", "0")
	k.play(t, 0xE0, 0, 0)
	if got := k.rack.sound.keys.p.Expression.Bend; got != -2 {
		t.Errorf("the wheel bends the notes %v, want -2 at once", got)
	}
	k.comes(t, "syn-bend", "-2")
	flows := attractor.ModeKeys(attractor.ClassFlow3D, attractor.ClassFlow4D)
	k.play(t, 0xC0, 3)
	k.comes(t, k.rack.selector, flows[3])
	for range 2 { // two presses, with the pedal's every value between
		for _, v := range []byte{10, 64, 127, 64, 0} {
			k.play(t, 0xB0, 81, v)
		}
	}
}

// A controller turned faster than the panel is turned to its newest place, and
// never past a button.
func TestTurnsWaitingAreTheNewest(t *testing.T) {
	var turns []midiTurn
	for _, x := range []midiTurn{
		{what: midiTurnModel, number: 1, value: 1}, {what: midiTurnModel, number: 2, value: 2}, {what: midiTurnModel, number: 1, value: 3},
		{what: midiTurnPress, press: "a"}, {what: midiTurnPress, press: "a"}, {what: midiTurnModel, number: 1, value: 4},
	} {
		turns = turnAdded(turns, x)
	}
	want := []midiTurn{
		{what: midiTurnModel, number: 1, value: 3}, {what: midiTurnModel, number: 2, value: 2},
		{what: midiTurnPress, press: "a"}, {what: midiTurnPress, press: "a"}, {what: midiTurnModel, number: 1, value: 4},
	}
	if !slices.Equal(turns, want) {
		t.Errorf("waiting are %v, want %v", turns, want)
	}
}

func TestMIDISaysWhyItIsOff(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	set(t, r, midiSwitch, "1")
	if r.value(midiSwitch) != "1" || r.SoundErr() != nil {
		t.Errorf("with no source the switch is at %s and says %v", r.value(midiSwitch), r.SoundErr())
	}
	set(t, r, midiSwitch, "0")
	refused := errors.New("no sequencer")
	r.MIDISourceSet(func(func(midicontrol.Message), func()) (func(), error) { return func() {}, refused })
	set(t, r, midiSwitch, "1")
	if err := r.SoundErr(); !errors.Is(err, refused) || !strings.HasPrefix(err.Error(), "MIDI: ") {
		t.Errorf("it says %v", err)
	}
	if r.value(midiSwitch) != "0" {
		t.Error("the switch stays on")
	}
	refused = nil
	set(t, r, midiSwitch, "1")
	if err := r.SoundErr(); err != nil {
		t.Errorf("heard, it still says %v", err)
	}
}

func TestMIDIWithoutPower(t *testing.T) {
	k := midiKeyboardPlug(t)
	set(t, k.rack, "power-sw", "0")
	k.play(t, 0x90, 60, 100)
	if got := k.held(); len(got) != 0 {
		t.Errorf("without power %v sound", got)
	}
}

// The speaker runs while a keyboard may be played, and not after.
func TestMIDIKeepsTheSpeakerOpen(t *testing.T) {
	k := midiKeyboardPlug(t)
	sp := &fakeSpeaker{r: k.rack}
	k.rack.SetSpeaker(sp)
	if !sp.playing {
		t.Error("the first key would wait for the speaker to open")
	}
	set(t, k.rack, midiSwitch, "0")
	if sp.playing {
		t.Error("switched off, the speaker runs on")
	}
}
