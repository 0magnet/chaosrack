//go:build js && wasm && !canvasonly

package attractor

import "syscall/js"

// figureReadouts are the displays of the running figure's readouts
// (Model.Readouts), and what they show.
var figureReadouts struct {
	els   []js.Value
	texts []string
}

// figureReadoutsAppend puts mode's on host, its readout line.
func figureReadoutsAppend(mode string, host js.Value) {
	r := &figureReadouts
	r.els, r.texts = nil, nil
	for _, label := range ModelOf(mode).Readouts {
		r.els = append(r.els, liveReadout(host, label, dispHalfChars, FigureReadoutBlank, doc("ro."+label)))
		r.texts = append(r.texts, FigureReadoutBlank)
	}
}

// figureReadoutsWrite writes what f's say now.
func figureReadoutsWrite(f SoundFigure) {
	r := &figureReadouts
	if len(r.els) == 0 {
		return
	}
	for i, s := range FigureReadoutTexts(f) {
		if i < len(r.els) && s != r.texts[i] {
			r.texts[i] = s
			setDotText(r.els[i], s)
		}
	}
}
