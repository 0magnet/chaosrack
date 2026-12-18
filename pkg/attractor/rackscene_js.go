//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/racklink"

// What the page offers an agent to play a scene with over the rack link
// (racklink.PageScenePlayer, pkg/rackmcp's scene_run and scene_stop).
var _ racklink.PageScenePlayer = inPageRack{}

// SceneRun plays the scene in wasm, as one dropped on the page does. The
// browser compiles it after the answer: loading waits on promises, which a
// call being answered cannot.
func (inPageRack) SceneRun(name string, wasm []byte) error {
	go scenePlaying.load(name, wasm)
	return nil
}

// SceneStop stops the scene playing, as the bar's stop does.
func (inPageRack) SceneStop() error {
	scenePlaying.stop()
	return nil
}
