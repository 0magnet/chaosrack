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

// OpSceneSetRun plays several scenes as a set (pkg/rackmcp's scene_set),
// each sent whole.
const OpSceneSetRun = "scenesetrun"

// PageSceneSetPlayer is what a page offers to play a set of scenes, one
// after another, each crossfading into the next. A page built before it
// answers "no operation".
type PageSceneSetPlayer interface {
	SceneSetRun(set SceneSet) error
}

// SceneSet is a set of scenes for a page to play.
type SceneSet struct {
	Names []string `json:"names"`
	// Wasms are the scenes' modules, base64, in Names' order.
	Wasms []string `json:"wasms"`
	// Each is the seconds each plays, 0 for its own loop or track, and
	// Crossfade the seconds each crosses into the next over.
	Each      float64 `json:"each,omitempty"`
	Crossfade float64 `json:"crossfade"`
	// Transition is how the picture crosses, as scene.TransitionParse reads
	// it, a dissolve when empty.
	Transition string `json:"transition,omitempty"`
}

// SceneSetOf is a set of the scenes wasms, named names.
func SceneSetOf(names []string, wasms [][]byte, each, crossfade float64, transition string) SceneSet {
	s := SceneSet{Names: names, Each: each, Crossfade: crossfade, Transition: transition}
	for _, w := range wasms {
		s.Wasms = append(s.Wasms, base64.StdEncoding.EncodeToString(w))
	}
	return s
}

// Modules are the set's scenes' modules, decoded.
func (s SceneSet) Modules() ([][]byte, error) {
	if len(s.Wasms) != len(s.Names) {
		return nil, fmt.Errorf("racklink: a set of %d names and %d scenes", len(s.Names), len(s.Wasms))
	}
	out := make([][]byte, len(s.Wasms))
	for i, w := range s.Wasms {
		b, err := base64.StdEncoding.DecodeString(w)
		if err != nil {
			return nil, err
		}
		out[i] = b
	}
	return out, nil
}

func answerSceneSetPlayer(rack PageRack, r Request) (bool, error) {
	if r.Op != OpSceneSetRun {
		return false, nil
	}
	p, ok := rack.(PageSceneSetPlayer)
	if !ok {
		return true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	var s SceneSet
	if err := json.Unmarshal(r.Args, &s); err != nil {
		return true, err
	}
	return true, p.SceneSetRun(s)
}

// SceneSetRun plays the set on the page.
func (cl *Client) SceneSetRun(s SceneSet) error {
	return cl.playWaiting(OpSceneSetRun, s, nil, sceneRunWait)
}
