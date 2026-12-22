package rackmcp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackmodel"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenebuild"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// ScenesDir is where scene_write keeps scenes, each in a directory of its
// name: the scenes directory inside --recordings. Empty, the scene tools
// say to give --scenes.
var ScenesDir string

// SceneHost reads and plays scenes for the tools: pkg/server's, which runs
// them under wazero. Unset, the scene tools say they cannot.
type SceneHost interface {
	// Plan starts the scene, answers its plan, and plays a second of it
	// to say what it names that the rack does not have.
	Plan(ctx context.Context, name string, wasm []byte, models []string) (scenekit.Plan, []string, error)
	// Run plays the scene on a native rack, in place of any playing.
	Run(r Rack, name string, wasm []byte) error
	Stop() error
}

// Scenes is the scene host, when there is one.
var Scenes SceneHost

func sceneTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "scene_write", Description: "Write a scene (docs/scenes.md): the Go source of its main package, which imports github.com/0magnet/chaosrack/pkg/scenekit and registers itself with " +
		"var _ = scenekit.Use(scenekit.Scene{Init: ..., Frame: ...}). It is checked, built for wasip1 with the Go toolchain here, started, and played for a second; " +
		"what is wrong comes back by line (problems), and what it names that the rack lacks as warnings. A scene that builds is kept by its name under the scenes directory, for scene_run and scene_list."}, p.sceneWrite)
	mcp.AddTool(s, &mcp.Tool{Name: "scene_run", Description: "Play a scene kept by scene_write, by its name: in a page as a scene dropped on it plays; natively its most visible layer's model and controls are set on the rack each frame."}, p.sceneRun)
	mcp.AddTool(s, &mcp.Tool{Name: "scene_set", Description: "Play several scenes kept by scene_write in a page, one after another as a live set: each crossfades into the next, its sound by equal power and its picture by the transition, and the set goes round. A page only."}, p.sceneSet)
	mcp.AddTool(s, &mcp.Tool{Name: "scene_stop", Description: "Stop the scene playing."}, p.sceneStop)
	mcp.AddTool(s, &mcp.Tool{Name: "scene_list", Description: "List the scenes kept by scene_write: each one's name and title, and whether its source is kept."}, p.sceneList)
}

// SceneSource is scene_write's input.
type SceneSource struct {
	Name   string `json:"name" jsonschema:"the scene's name: lower case letters, digits and dashes"`
	Source string `json:"source" jsonschema:"the Go source of the scene's main package"`
}

// SceneWritten is scene_write's answer.
type SceneWritten struct {
	OK          bool                 `json:"ok"`
	Name        string               `json:"name"`
	Problems    []scenebuild.Problem `json:"problems,omitempty"`
	Warnings    []string             `json:"warnings,omitempty"`
	Title       string               `json:"title,omitempty"`
	LoopSeconds float64              `json:"loop_seconds,omitempty"`
	Controls    []string             `json:"controls,omitempty"`
	WasmBytes   int                  `json:"wasm_bytes,omitempty"`
}

// errScenesNowhere names --scenes, which every command that serves MCP has;
// chaosrack serve has no --recordings.
var errScenesNowhere = errors.New("there is no directory to keep scenes in: start chaosrack with --scenes DIR")

// sceneDir is where scene name is kept.
func sceneDir(name string) (string, error) {
	if ScenesDir == "" {
		return "", errScenesNowhere
	}
	if err := scenebuild.NameCheck(name); err != nil {
		return "", err
	}
	return filepath.Join(ScenesDir, name), nil
}

// models are the models the rack draws, by name.
func (p player) models() []string {
	id, err := p.modelControl()
	if err != nil {
		return nil
	}
	ctls, err := p.r.Controls()
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range rackmodel.List(ctls, id) {
		out = append(out, m.Key)
	}
	return out
}

func (p player) sceneWrite(ctx context.Context, _ *mcp.CallToolRequest, a SceneSource) (*mcp.CallToolResult, SceneWritten, error) {
	dir, err := sceneDir(a.Name)
	if err != nil {
		return nil, SceneWritten{}, err
	}
	if Scenes == nil {
		return nil, SceneWritten{}, errors.New("this rack has no scene host")
	}
	out := SceneWritten{Name: a.Name}
	if out.Problems = scenebuild.Check(a.Source); len(out.Problems) > 0 {
		return nil, out, nil
	}
	wasm, problems, err := scenebuild.Build(ctx, dir, a.Source)
	if err != nil {
		return nil, SceneWritten{}, err
	}
	if out.Problems = problems; len(problems) > 0 {
		return nil, out, nil
	}
	plan, warnings, err := Scenes.Plan(ctx, a.Name, wasm, p.models())
	if err != nil {
		_ = os.Remove(filepath.Join(dir, scenebuild.WasmFile)) //nolint:errcheck // a scene that cannot start is not kept
		out.Problems = []scenebuild.Problem{{Message: err.Error()}}
		return nil, out, nil
	}
	out.OK, out.Warnings, out.WasmBytes = true, warnings, len(wasm)
	out.Title, out.LoopSeconds = plan.Title, plan.LoopSeconds
	for _, c := range plan.Controls {
		out.Controls = append(out.Controls, c.Name)
	}
	return nil, out, nil
}

// SceneName names a kept scene.
type SceneName struct {
	Name string `json:"name" jsonschema:"the scene's name, from scene_list"`
}

func (p player) sceneRun(_ context.Context, _ *mcp.CallToolRequest, a SceneName) (*mcp.CallToolResult, Done, error) {
	dir, err := sceneDir(a.Name)
	if err != nil {
		return nil, Done{}, err
	}
	wasm, err := os.ReadFile(filepath.Join(dir, scenebuild.WasmFile)) //nolint:gosec // a checked name under the scenes directory
	if err != nil {
		return nil, Done{}, errors.New("no scene " + a.Name + ": scene_list has those kept")
	}
	if pr, ok := p.r.(PageRack); ok {
		return nil, Done{Done: true}, pr.Link.SceneRun(a.Name, wasm)
	}
	if Scenes == nil {
		return nil, Done{}, errors.New("this rack has no scene host")
	}
	return nil, Done{Done: true}, Scenes.Run(p.r, a.Name, wasm)
}

func (p player) sceneStop(context.Context, *mcp.CallToolRequest, None) (*mcp.CallToolResult, Done, error) {
	if pr, ok := p.r.(PageRack); ok {
		return nil, Done{Done: true}, pr.Link.SceneStop()
	}
	if Scenes == nil {
		return nil, Done{}, errors.New("this rack has no scene host")
	}
	return nil, Done{Done: true}, Scenes.Stop()
}

// SceneKept is one scene in scene_list.
type SceneKept struct {
	Name   string `json:"name"`
	Title  string `json:"title,omitempty"`
	Source bool   `json:"source"`
	Err    string `json:"err,omitempty"`
}

// SceneList is scene_list's answer.
type SceneList struct {
	Scenes []SceneKept `json:"scenes"`
}

func (p player) sceneList(ctx context.Context, _ *mcp.CallToolRequest, _ None) (*mcp.CallToolResult, SceneList, error) {
	out := SceneList{Scenes: []SceneKept{}}
	if ScenesDir == "" {
		return nil, out, errScenesNowhere
	}
	ents, err := os.ReadDir(ScenesDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, out, err
	}
	for _, e := range ents {
		if !e.IsDir() || scenebuild.NameCheck(e.Name()) != nil {
			continue
		}
		dir := filepath.Join(ScenesDir, e.Name())
		wasm, err := os.ReadFile(filepath.Join(dir, scenebuild.WasmFile)) //nolint:gosec // under the scenes directory
		if err != nil {
			continue
		}
		k := SceneKept{Name: e.Name()}
		if _, err := os.Stat(filepath.Join(dir, scenebuild.SourceFile)); err == nil {
			k.Source = true
		}
		if Scenes != nil {
			plan, _, err := Scenes.Plan(ctx, e.Name(), wasm, nil)
			if err != nil {
				k.Err = err.Error()
			}
			k.Title = plan.Title
		}
		out.Scenes = append(out.Scenes, k)
	}
	sort.Slice(out.Scenes, func(i, j int) bool { return out.Scenes[i].Name < out.Scenes[j].Name })
	return nil, out, nil
}

// SceneSetArgs is scene_set's input.
type SceneSetArgs struct {
	Names      []string `json:"names" jsonschema:"the scenes to play one after another, by their names from scene_list; the set goes round"`
	Each       float64  `json:"each,omitempty" jsonschema:"seconds each scene plays, its crossfades included; 0 or left out for its own loop or track"`
	Crossfade  float64  `json:"crossfade,omitempty" jsonschema:"seconds each scene crossfades into the next over, 2 when left out"`
	Transition string   `json:"transition,omitempty" jsonschema:"how the picture crosses: dissolve (the default), fade or fade:#rrggbb, zoom or zoom:GROWTH, wipe or wipe:DEGREES, mask:SHAPE or mask:SHAPE:COUNT (docs/scenes.md lists the shapes), pixelate, ripple, glitch, slitscan, or cut"`
}

func (p player) sceneSet(_ context.Context, _ *mcp.CallToolRequest, a SceneSetArgs) (*mcp.CallToolResult, Done, error) {
	if len(a.Names) == 0 {
		return nil, Done{}, errors.New("a set needs the names of its scenes")
	}
	if a.Transition != "" {
		if _, err := scene.TransitionParse(a.Transition); err != nil {
			return nil, Done{}, err
		}
	}
	if a.Crossfade <= 0 {
		a.Crossfade = scene.SetCrossfadeDefault
	}
	wasms := make([][]byte, len(a.Names))
	for i, name := range a.Names {
		dir, err := sceneDir(name)
		if err != nil {
			return nil, Done{}, err
		}
		if wasms[i], err = os.ReadFile(filepath.Join(dir, scenebuild.WasmFile)); err != nil { //nolint:gosec // a checked name under the scenes directory
			return nil, Done{}, errors.New("no scene " + name + ": scene_list has those kept")
		}
	}
	pr, ok := p.r.(PageRack)
	if !ok {
		return nil, Done{}, errors.New("a set plays in a page: a native rack plays one scene at a time with scene_run")
	}
	return nil, Done{Done: true}, pr.Link.SceneSetRun(racklink.SceneSetOf(a.Names, wasms, a.Each, a.Crossfade, a.Transition))
}
