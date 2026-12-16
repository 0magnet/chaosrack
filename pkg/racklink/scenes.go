package racklink

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// The calls an agent plays a scene on a page with (pkg/rackmcp's scene_run
// and scene_stop): the scene's wasm is sent whole, as a file dropped on
// the page is.
const (
	OpSceneRun  = "scenerun"
	OpSceneStop = "scenestop"
)

// PageScenePlayer is what a page offers to play a scene. A page built
// before it answers "no operation".
type PageScenePlayer interface {
	SceneRun(name string, wasm []byte) error
	SceneStop() error
}

type sceneRunArgs struct {
	Name string `json:"name"`
	Wasm string `json:"wasm"` // base64
}

// sceneRunWait is how long a scene's start waits for the page, which is
// sent the whole module.
const sceneRunWait = 60 * time.Second

func answerScenePlayer(rack PageRack, r Request) (bool, error) {
	if r.Op != OpSceneRun && r.Op != OpSceneStop {
		return false, nil
	}
	p, ok := rack.(PageScenePlayer)
	if !ok {
		return true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	if r.Op == OpSceneStop {
		return true, p.SceneStop()
	}
	var a sceneRunArgs
	if err := json.Unmarshal(r.Args, &a); err != nil {
		return true, err
	}
	wasm, err := base64.StdEncoding.DecodeString(a.Wasm)
	if err != nil {
		return true, err
	}
	return true, p.SceneRun(a.Name, wasm)
}

// SceneRun plays the scene wasm on the page, called name.
func (cl *Client) SceneRun(name string, wasm []byte) error {
	return cl.playWaiting(OpSceneRun, sceneRunArgs{Name: name, Wasm: base64.StdEncoding.EncodeToString(wasm)}, nil, sceneRunWait)
}

// SceneStop stops the scene the page plays.
func (cl *Client) SceneStop() error { return cl.play(OpSceneStop, nil, nil) }
