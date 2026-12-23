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
