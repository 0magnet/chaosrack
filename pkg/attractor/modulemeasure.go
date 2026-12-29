package attractor

import (
	"errors"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/controlspec"
)

// The Measure module: one press plays a sweep, listens to it with the microphone and has
// the Transfer Function and the Waterfall draw what the room did (roommeter.go).

// RoomScreen is the module's display.
const RoomScreen = "room-screen"

// The module's controls and buttons.
const (
	RoomLevel       = "room-level"
	RoomSlot        = "room-slot"
	RoomCalibration = "room-cal"

	RoomMeasure = controlspec.RoomButtons + "measure"
	RoomKeep    = controlspec.RoomButtons + "keep"
	RoomClear   = controlspec.RoomButtons + "clear"
	RoomLoad    = controlspec.RoomButtons + "load"
)

// The positions of CAL.
const (
	roomCalibrationOff = "off"
	RoomCalibrationOn  = "on"
)

// The ends of LEVEL, in dBFS. The limiter leaves alone what is under -0.3.
const (
	roomLevelLeast = -60
	roomLevelMost  = -3
)

var moduleMeasure = RackModule{
	Title: "Measure", Section: secConsole, Page: "record-and-measure", ID: "measure-module", Doc: "room", Standard: true,
	Screens: []ModuleScreen{{ID: RoomScreen}},
	Cells: []ControlDesc{
		// None goes into a link, which would have somebody else's speakers be loud.
		{ID: RoomLevel, Label: "level", Min: roomLevelLeast, Max: roomLevelMost, Step: 1, Def: -20, Signed: true, Unlinked: true},
		{ID: RoomSlot, Label: "slot", IsSelect: true, SelectDef: "1", Unlinked: true,
			Options: controlOptions([]string{"1", "2", "3", "4", "5", "6"}, nil)},
		{ID: RoomCalibration, Label: "cal", IsSelect: true, SelectDef: RoomCalibrationOn, Unlinked: true,
			Options: controlOptions([]string{roomCalibrationOff, RoomCalibrationOn}, nil)},
	},
	Presses: []ModulePress{{RoomMeasure, "Measure"}, {RoomKeep, "Keep"}, {RoomClear, "Clear"}, {RoomLoad, "Load cal"}},
}

// RoomShown is the control that has model show the last measurement, and its position, or
// not ok for a model that shows none.
func RoomShown(model string) (id, position string, ok bool) {
	switch model {
	case modelTransfer.Key:
		return "xf-show", "4", true
	case modelWaterfall.Key:
		return "wfall-src", "2", true
	}
	return "", "", false
}

// RoomModel is the model that is turned to where the one on shows no measurement.
var RoomModel = modelTransfer.Key

// roomSlotColors are the kept curves' colors.
var roomSlotColors = [RoomSlots][3]float32{
	{1, 0.55, 0.15}, {0.25, 0.75, 1}, {1, 0.35, 0.75}, {0.95, 0.9, 0.3}, {0.6, 0.5, 1}, {0.85, 0.85, 0.85},
}

// roomTrouble is what the display says of err.
func roomTrouble(err error) string {
	switch {
	case errors.Is(err, acoustics.ErrSweepQuiet):
		return "too quiet: LEVEL up"
	case errors.Is(err, acoustics.ErrSweepClipped):
		return "clipped: input down"
	}
	return err.Error()
}

// RoomModule is the module as the rack names it.
var RoomModule = moduleMeasure.Key()
