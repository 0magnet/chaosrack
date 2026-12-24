package subcmds

import (
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/scene"
)

// The scene command's flags.
var (
	sceneThumbnailOut string
	scenePackOut      string
	scenePackStart    float64
	scenePackLength   float64
	scenePackBitrate  string
)

// newSceneCmd is the scene command: what a scene is, and packing the audio
// it carries. render --scene draws one.
func newSceneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scene",
		Short: "Look into a scene, or pack the audio it carries",
		Long: `A scene is a Go program compiled to wasm with pkg/scenekit that directs the
rack: render --scene draws it. docs/scenes.md tells how to write one.`,
	}
	info := &cobra.Command{
		Use:   "info SCENE.wasm",
		Short: "What a scene is: its title, credit, loop, tempo, controls and the sound it carries",
		Args:  cobra.ExactArgs(1),
		RunE:  func(_ *cobra.Command, args []string) error { return sceneInfo(args[0]) },
	}
	info.Flags().StringVar(&sceneThumbnailOut, "thumbnail", "", "write the scene's thumbnail to this file")
	pack := &cobra.Command{
		Use:   "pack AUDIO -o track.opus",
		Short: "Cut a recording to the stretch a scene uses and encode it small, for the scene to embed",
		Long: `pack cuts a recording to the stretch a scene plays and encodes it as Opus at
48 kHz stereo, so a scene carries only the audio it uses. Embed the result
with //go:embed and name it in the Plan's Track.
  chaosrack scene pack song.flac --start 61.5 --length 16 -o track.opus

A 16 second track at the default 96k is about 200 KB.`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error { return scenePack(args[0]) },
	}
	pack.Flags().StringVarP(&scenePackOut, "out", "o", "", "the file to write, .opus or .ogg")
	pack.Flags().Float64Var(&scenePackStart, "start", 0, "seconds into the recording to start")
	pack.Flags().Float64Var(&scenePackLength, "length", 0, "seconds to keep (default: to the end)")
	pack.Flags().StringVar(&scenePackBitrate, "bitrate", "96k", "the Opus bitrate")
	cmd.AddCommand(info, pack, newSceneExportCmd())
	return cmd
}

// sceneExportFlags are scene export's flags.
type sceneExportFlags struct {
	out        string
	controls   []string
	each       float64
	crossfade  float64
	transition string
	bundle     string
	tinygo     bool
	goPlayer   bool
}

// sceneExport are scene export's flags as given.
var sceneExport sceneExportFlags

// newSceneExportCmd is scene export: a folder that plays scenes on their
// own in a browser.
func newSceneExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export SCENE.wasm... -o DIR | export --bundle SCENEDIR -o DIR",
		Short: "Write a page that plays a scene on its own, with no chaosrack behind it",
		Long: `export writes a folder that plays a scene full window in a browser, with no
panel, no chaosrack server and no iframe: index.html, player.wasm (the
standalone scene player), wasm_exec.js and the scene. Any static file server
can serve it. Opened as a file it cannot load its wasm.

  chaosrack scene export loop.wasm -o loop
  chaosrack scene export a.wasm b.wasm --each 20 --crossfade 4 --transition wipe -o set

Several scenes play as a playlist, each crossfading into the next and round
again, with --each, --crossfade and --transition as render takes them.
--control turns a scene's control, as render's does. A link's query does the
same when the page is opened: ?drive=0.8 turns drive, and each, crossfade and
transition change the playlist's timing.

The page shows one model at a time, the scene's most visible layer, as the
chaosrack page does (docs/scenes.md "Standalone pages").

--bundle compiles a scene's Go source into the player instead, as one
player.wasm with no scene.wasm beside it: one Go runtime, and nothing
encoded between the scene and the player each frame. It takes the scene's
folder and needs Go on PATH, as building the scene does:

  chaosrack scene export --bundle ./scenes/transitions -o transitions

The player is the one TinyGo built where this binary carries it, as a
release binary does: about half the download of Go's, and faster. --go
writes Go's instead, and --tinygo fails rather than fall back to it.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			f := sceneExport
			if !cmd.Flags().Changed("crossfade") {
				f.crossfade = -1
			}
			return sceneExportWrite(args, f)
		},
	}
	cmd.Flags().StringVarP(&sceneExport.out, "out", "o", "", "the folder to write, made if it is not there")
	cmd.Flags().StringArrayVar(&sceneExport.controls, "control", nil, "turn one of the scene's controls, as name=value: a number, or a choice's name (repeatable; chaosrack scene info lists them). In a playlist, every scene with the control takes it")
	cmd.Flags().Float64Var(&sceneExport.each, "each", 0, "with several scenes, the seconds each plays, fades included (default: its loop, its own length, or its track)")
	cmd.Flags().Float64Var(&sceneExport.crossfade, "crossfade", scene.SetCrossfadeDefault, "with several scenes, the seconds each fades into the next over")
	cmd.Flags().StringVar(&sceneExport.transition, "transition", "", "with several scenes, how each gives way to the next: dissolve (the default), fade (fade:#rrggbb), zoom (zoom:GROWTH), wipe (wipe:DEGREES), mask (mask:SHAPE[:COUNT]), pixelate, ripple, glitch, slitscan or cut")
	cmd.Flags().StringVar(&sceneExport.bundle, "bundle", "", "the folder of a scene's Go source, to compile into the player as one wasm (needs Go on PATH)")
	cmd.Flags().BoolVar(&sceneExport.tinygo, "tinygo", false, "write the player TinyGo built, and fail if this binary has none (make tinysceneplayer, or a release binary)")
	cmd.Flags().BoolVar(&sceneExport.goPlayer, "go", false, "write the player Go built, rather than TinyGo's")
	return cmd
}
