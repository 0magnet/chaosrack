package subcmds

import "github.com/spf13/cobra"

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
	cmd.AddCommand(info, pack)
	return cmd
}
