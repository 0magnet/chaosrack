//go:build js && wasm && !canvasonly

package attractor

import "testing"

// The page's Rutt-Etra makes the lines that the native rack does of the same sound.
func TestThePagesReliefOfASoundIsTheFiles(t *testing.T) {
	was := rutt
	defer func() { rutt = was }()
	rutt.linesF, rutt.dispF, rutt.threshF, rutt.contrastF = 16, 0.8, 0, 1
	rutt.sheetScan(ruttSheetPlayed(t).Sheet())
	ruttSheetCheck(t, ruttSheetText(&rutt.lines))
}
