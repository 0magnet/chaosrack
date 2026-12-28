package attractor

import (
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/sstv"
)

// The Slow scan: the Video bay's picture sent as sound, as radio amateurs send one
// (pkg/sstv), and the picture that is drawn again from the rack's sound.

// SlowScanScreen is the module's screen.
const SlowScanScreen = "slow-screen"

// The module's controls.
const (
	SlowScanSend    = "slow-send"
	SlowScanLevel   = "slow-level"
	SlowScanReceive = "slow-receive"
	SlowScanTune    = "slow-tune"
)

// The positions of its selectors that are not modes.
const (
	slowScanOff  = "off"
	slowScanAuto = "auto"
	slowScanFree = "free"
)

var moduleSlowScan = RackModule{
	Title: "Slow scan", Section: secVideo, Page: "play", ID: "slow-module", Doc: "slow-scan", Standard: true,
	Screens: []ModuleScreen{{ID: SlowScanScreen}},
	Cells: []ControlDesc{
		{ID: SlowScanSend, Label: "send", IsSelect: true, SelectDef: slowScanOff, PermaKey: "svs", Options: slowScanModes(slowScanOff)},
		{ID: SlowScanLevel, Label: "level", Max: 100, Step: 1, Def: 30, PermaKey: "svl"},
		{ID: SlowScanReceive, Label: "receive", IsSelect: true, SelectDef: slowScanAuto, PermaKey: "svr", Options: slowScanModes(slowScanAuto, slowScanFree)},
		{ID: SlowScanTune, Label: "tune", Min: -sstv.TuneMost, Max: sstv.TuneMost, Step: 5, Signed: true, PermaKey: "svt"},
	},
}

// slowScanModes are the positions first, and then every mode.
func slowScanModes(first ...string) (out []ControlOption) {
	for _, at := range first {
		out = append(out, ControlOption{Value: at, Text: at})
	}
	for _, m := range sstv.Modes {
		out = append(out, ControlOption{Value: m.Key, Text: m.Key, Doc: "slow-mode=" + m.Key})
	}
	return out
}

var modelSlowScan = Model{
	Key: "slowscan", Label: "Slow-scan TV", Class: ClassGeometry, Sound: true, Plane: true, Native: NativePicture,
	Needs: "Turn SEND on the Slow scan, or play a slow-scan signal", NeedsRack: true,
}

// SlowScanModel is the key of the model that shows the received picture.
var SlowScanModel = modelSlowScan.Key

// SlowScanGlass is the screen before there is a picture.
var SlowScanGlass = [3]byte{10, 16, 15}

// The size of the blank picture before there is one, most modes'.
const (
	slowScanWide = 320
	slowScanHigh = 256
)

// SlowScanBlank is the pixels of the picture before there is one.
func SlowScanBlank() (pix []byte, wide, high int) {
	glass := [4]byte{SlowScanGlass[0], SlowScanGlass[1], SlowScanGlass[2], 255}
	pix = make([]byte, 4*slowScanWide*slowScanHigh)
	for i := 0; i < len(pix); i += 4 {
		copy(pix[i:], glass[:])
	}
	return pix, slowScanWide, slowScanHigh
}

// SlowScanSending is the mode that SEND at position at sends in, nil at off.
func SlowScanSending(at string) *sstv.Mode { return sstv.ModeOf(at) }

// SlowScanListens reports whether the receiver works: while anything is sent, the
// model is on show, or RECEIVE stands anywhere but at its rest.
func SlowScanListens(send, receive string, shown bool) bool {
	return shown || SlowScanSending(send) != nil || receive != "" && receive != slowScanAuto
}

// SlowScanReceiverSet has r be as RECEIVE and TUNE are.
func SlowScanReceiverSet(r *sstv.Receiver, receive string, tune float64) {
	r.Forced, r.Free, r.Tune = sstv.ModeOf(receive), receive == slowScanFree, tune
}

// SlowScanCaption is what the screen says under the picture: its mode, how much of
// it has come, and how far off the signal is, or that it waits for one.
func SlowScanCaption(r *sstv.Receiver, listening bool) string {
	if !listening {
		return "standby"
	}
	m := r.Mode()
	part, on := r.Receiving()
	switch {
	case m == nil:
		return "listening"
	case !on:
		return m.Name
	}
	text := fmt.Sprintf("%s %d%%", m.Name, int(100*part))
	if off := int(math.Round(r.Offset()/10)) * 10; off != 0 {
		text += fmt.Sprintf(" %+d Hz", off)
	}
	return text
}

// SlowScanSounds reports whether control id is one that the sender goes by.
func SlowScanSounds(id string) bool { return id == SlowScanSend || id == SlowScanLevel }
