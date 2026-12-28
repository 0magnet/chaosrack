//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The page offers its rack to the server it came from (pkg/racklink), so a
// terminal can drive it with no browser debugging port. Started with
// window.rackctl, which is when the rack can first be driven; a page served
// by anything but a chaosrack server finds no link to make and does nothing.
// rackLinkStarted keeps it to one link a page.
var rackLinkStarted bool

func startRackLink() {
	if rackLinkStarted {
		return
	}
	rackLinkStarted = true
	// The picture script first: the link answers the picture's calls with it.
	js.Global().Call("eval", rackpic.Script())
	js.Global().Call("eval", racklink.PageScript)
	link := js.Global().Get("__racklink")
	if !link.Truthy() {
		return
	}
	// js.FuncOf, not dom.FuncOf: the link lives as long as the page, and a
	// panel rebuild must not release it.
	answer := js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 0 {
			return ""
		}
		req := []byte(a[0].String())
		if racklink.AgentCall(req) {
			reactionsAgentCalled()
		}
		return string(racklink.Answer(inPageRack{}, req))
	})
	link.Call("start", answer)
	reactionsBoot()
}

// The picture as the script writes it, for the link to pass on as it is.

func (inPageRack) PictureJSON() string              { return picCall(rackpic.CallPicture) }
func (inPageRack) WithinJSON(box [4]float64) string { return picCall(rackpic.WithinCall(box)) }
func (inPageRack) ChangesJSON(gen int) string       { return picCall(rackpic.ChangesCall(gen)) }
func (inPageRack) ActJSON(gen int, x, y float64, kind string, delta float64) string {
	return picCall(rackpic.ActCall(gen, x, y, kind, delta))
}

func (inPageRack) SceneJSON(w, h int, shape float64) string {
	return picCall(rackpic.SceneCall(w, h, shape))
}

func (inPageRack) SceneActJSON(w, h int, shape, x, y float64, kind string, delta float64) string {
	return picCall(rackpic.SceneActCall(w, h, shape, x, y, kind, delta))
}

func (inPageRack) CanvasesJSON(gen int, want []rackpic.CanvasWant) string {
	return picCall(rackpic.CanvasesCall(gen, want))
}

// Manual is bay n's page of the manual, as the Info window shows it, with
// the model on show while one is (infomanual_js.go).
func (inPageRack) Manual(bay int) (racktui.ManualPage, error) {
	var pg racktui.ManualPage
	if err := json.Unmarshal([]byte(fastDOM().Call("bayManual", bay).String()), &pg.Mods); err != nil {
		return pg, err
	}
	pg.Title = BayTitle(bay, pg.Mods)
	if !infoRackOff() {
		pg.Model = ModelLabel(run.selectedMode)
		pg.ModelText = ModelDescription(run.selectedMode)
	}
	return pg, nil
}
