package looper

import (
	"strconv"
	"strings"
)

// The Looper module's controls. The presses are switches that spring back.
const (
	ControlPress  = "loop-rec"
	ControlUndo   = "loop-undo"
	ControlStop   = "loop-stop"
	ControlClear  = "loop-clear"
	ControlSnap   = "loop-snap"
	ControlStatus = "loop-status"

	// With a layer's number, from 1, behind them.
	ControlLevel = "loop-lvl"
	ControlMute  = "loop-mute"
	ControlVoice = "loop-snd"
)

// LevelDefault is a layer's level at its reset, in percent.
const LevelDefault = 100

// SnapOptions are SNAP's positions, how many places of a beat each has.
var SnapOptions = []string{"0", "1", "2", "4"}

// PictureColumns is how many stretches the picture cuts the loop in.
const PictureColumns = 64

// Control reports whether id is one of the module's.
func Control(id string) bool { return strings.HasPrefix(id, "loop-") }

// LayerOf is the layer the control id under prefix is of, from 0, or ok
// false.
func LayerOf(id, prefix string) (layer int, ok bool) {
	s, ok := strings.CutPrefix(id, prefix)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n - 1, err == nil && n >= 1 && n <= LayersMost
}

// ColumnKey is the Mixer's column of layer i, from 0.
func ColumnKey(i int) string { return "l" + strconv.Itoa(i+1) }

// keyPresses are the computer keys that press the module's buttons, beside
// the ones that play notes.
var keyPresses = map[string]string{"[": ControlPress, "]": ControlUndo, "\\": ControlStop}

// KeyPress is the button a computer key presses, or ok false.
func KeyPress(key string) (id string, ok bool) {
	id, ok = keyPresses[key]
	return id, ok
}

// midiPresses are the MIDI controllers that press them: the soft pedal, and
// the four a manufacturer may give any use ("General Purpose Controller 5" to
// 8, MIDI 1.0 Detailed Specification, table III).
var midiPresses = map[int]string{67: ControlPress, 80: ControlPress, 81: ControlUndo, 82: ControlStop, 83: ControlClear}

// MIDIPress is the button MIDI controller cc is, or ok false. It is pressed
// as the controller's value comes to 64 or more.
func MIDIPress(cc int) (id string, ok bool) {
	id, ok = midiPresses[cc]
	return id, ok
}
