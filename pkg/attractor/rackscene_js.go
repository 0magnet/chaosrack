//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// What the page offers an agent to play a scene or a set with over the rack
// link (racklink.PageScenePlayer and PageSceneSetPlayer, pkg/rackmcp's
// scene_run, scene_set and scene_stop).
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

var _ racklink.PageSceneSetPlayer = inPageRack{}

// SceneSetRun plays the set's scenes one after another, each crossfading
// into the next, as a playlist given by a link does.
func (inPageRack) SceneSetRun(set racklink.SceneSet) error {
	wasms, err := set.Modules()
	if err != nil {
		return err
	}
	tr := scenekit.Transition{}
	if set.Transition != "" {
		if tr, err = scene.TransitionParse(set.Transition); err != nil {
			return err
		}
	}
	entries := make([]scenePlaylistEntry, len(wasms))
	for i, w := range wasms {
		entries[i] = scenePlaylistEntry{name: set.Names[i], wasm: w}
	}
	go scenePlaying.playlistLoad(entries, set.Each, set.Crossfade, tr)
	return nil
}
