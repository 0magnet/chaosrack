//go:build !js

package server

// The rack, from a terminal.
//
// These ship in the default build rather than in a tool beside it, because a
// terminal panel is not a test harness — it is a second front end over the
// same instrument, and the one you reach for when the browser is on another
// screen, or when you want to sweep a knob and watch a reading rather than
// drag something with a mouse.
//
// The panel runs the instrument itself, natively (pkg/rackhost), unless
// --via, --server or --attach points it at a rack in a page; ctl and rack
// drive a running page through the cable to it (internal/rackcable). That is
// why --attach defaults to this binary's own port: the usual case is the
// server you just started and the tab you opened on it.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/0magnet/chaosrack/internal/rackcable"
	"github.com/0magnet/chaosrack/pkg/hostaudio"
	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/midiport"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/songplay"
	"github.com/0magnet/chaosrack/pkg/stationplay"
	"github.com/0magnet/chaosrack/pkg/subcmds"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

var (
	cdpPort   int
	attachTo  string
	bayMon    int
	tuiVia    string
	tuiServer string
	// frameStats prints the rack's frame statistics when it stops, in a
	// window's tab.
	frameStats bool
)

// dialRack opens the cable, defaulting to a tab on this binary's own port.
// The panel brings the tab to the front, so the page draws at full rate;
// anything that only reads or sets a value leaves the browser as it is.
func dialRack(front bool) (*rackcable.Client, error) {
	t := attachTo
	if t == "" {
		t = fmt.Sprintf("127.0.0.1:%d", webPort)
	}
	dial := rackcable.DialBackground
	if front {
		dial = rackcable.Dial
	}
	c, err := dial(cdpPort, t)
	if err != nil {
		return nil, fmt.Errorf("%w (looking for a tab whose URL contains %q on CDP port %d)", err, t, cdpPort)
	}
	c.Monitor = bayMon
	return c, nil
}

// RackDialer is how ctl and rack reach the rack from a host: a tab, over the
// browser's debugging port.
func RackDialer() subcmds.Dialer {
	return subcmds.Dialer{
		Flags: func(fs *pflag.FlagSet) {
			fs.IntVar(&cdpPort, "cdp", 9222, "the browser's remote-debugging port")
			fs.StringVar(&attachTo, "attach", "", "substring of the tab's URL (default: 127.0.0.1:8080)")
		},
		Dial: func() (*rackcable.Client, error) { return dialRack(false) },
	}
}

// PanelFlags puts the flags of the text panel, chaosrack tui: where the rack
// is, and how it runs when it runs here.
func PanelFlags(fs *pflag.FlagSet) {
	fs.StringVar(&tuiVia, "via", "", "drive a rack in a page instead of running one: auto (WebTransport, else a WebSocket), wt, ws, or cdp (a browser debugging port)")
	fs.StringVar(&tuiServer, "server", "", "the chaosrack server whose page to drive (default: http://127.0.0.1:8080)")
	fs.IntVar(&cdpPort, "cdp", 9222, "with --via cdp: the browser's remote-debugging port")
	fs.StringVar(&attachTo, "attach", "", "with --via cdp: substring of the tab's URL (default: 127.0.0.1:8080)")
	fs.IntVar(&bayMon, "monitor", 0, "draw the bays with a chassis monitor this many slots wide")
	rackFlags(fs)
}

// TabRackFlags puts the flags of the rack in a window's tab, gio start and
// x11 start.
func TabRackFlags(fs *pflag.FlagSet) {
	fs.BoolVar(&frameStats, "frame-stats", false, "print the frames drawn and their timing as JSON on stderr when the rack stops")
	rackFlags(fs)
}

// rackFlags are the flags of a rack run here, in a terminal or a tab.
func rackFlags(fs *pflag.FlagSet) {
	fs.StringVar(&pprofAddr, "pprof", "", "serve Go's profiler at this address while the rack runs (e.g. 127.0.0.1:6061; go tool pprof http://ADDR/debug/pprof/profile)")
	fs.StringVar(&audioSource, "audio-source", "monitor", "what the rack's capture records, once the Mixer's CAP pins put it in an audio model: monitor (what is playing), default (the input), or a source ID")
	fs.Var(&rackShader, "shader", "a shader file (.fs, .glsl, .frag, or Shadertoy's .json), or a Synesthesia scene's folder or .zip, for the Shader model to start on; docs/shaders.md")
	fs.Var(&rackCamera, "camera", "the camera CAM opens, and CAM on: a V4L2 device such as /dev/video0 (Linux), a y4m file, a picture, another video file through ffmpeg, or an Open Media Transport source as omt:HOST:PORT or omt:MACHINE (Name); docs/camera.md, docs/omt.md")
	fs.StringArrayVar(&rackSets, "set", nil, "a control to start on, id=value, as chaosrack ctl sets one in a page; again for more")
	fs.StringVar(&rackPose, "pose", "", "the model's pose to start on, X,Y,Z in degrees, as a page's link sets it with rot=X,Y,Z")
	fs.StringVar(&rackVideoOut, "video-out", "", "also write the scene as live video: - for standard output or a file, as YUV4MPEG2 (.rgb or .raw for raw RGB), a V4L2 loopback device such as /dev/video10 on Linux, pipewire[:NAME] for a PipeWire video source, or omt[:NAME] for an Open Media Transport source with the rack's sound (docs/video-out.md, docs/omt.md)")
	fs.StringVar(&rackVideoSize, "video-size", "1280x720", "--video-out's frame size, WIDTHxHEIGHT; the scene is stretched to it")
	fs.IntVar(&rackVideoFPS, "video-fps", 30, "--video-out's frames a second")
	fs.StringVar(&rackOSC, "osc", "", "serve the rack's controls over OSC on this UDP address: 9000 or :9000 is loopback, 0.0.0.0:9000 the LAN (docs/osc.md)")
	fs.StringVar(&rackOSCOut, "osc-out", "", "send the sound and camera measures over OSC to HOST:PORT, 30 times a second (docs/osc.md)")
	fs.StringVar(&rackMCP, "mcp", "", "serve the rack to AI agents over MCP's streamable HTTP at http://ADDR/mcp, on loopback only: 7400 or 127.0.0.1:7400 (docs/mcp.md)")
	fs.BoolVar(&rackReactions, "reactions", false, "show the reaction strip always and not only while an agent plays the rack over --mcp; in the Gio window (docs/mcp.md)")
	fs.Var(&rackMIDI, "midi", "a Standard MIDI File (.mid) to load into the Player and play from the start: channel 10 on the Drums, the rest on the Keys (docs/midi.md)")
	rackMusic = nil // a window's tab may start one rack after another
	fs.Var(&rackMusic, "music", "a folder whose songs stand on the Radio's FILE band, again for more: WAV files play by themselves, others through ffmpeg, which must be installed (docs/audio.md)")
	fs.Var(&rackVideos, "videos", "a folder whose videos and pictures stand on the Video bay's HOST band, a video through ffmpeg, which must be installed (docs/camera.md)")
	fs.BoolVar(&pageLinks, "page-links", false, "let FIND of the Radio and of the Video bay play the page of a track or a video, as SoundCloud, Bandcamp and YouTube have them, found by yt-dlp, which has to be installed (docs/audio.md)")
	fs.StringVar(&rackRecordings, "recordings", "", "the directory RECORD's takes and PERSIST's exports are written to (default: the working directory)")
	fs.StringVar(&rackScenes, "scenes", "", "the directory the MCP tool scene_write keeps scenes in (default: scenes inside --recordings)")
}

// PanelHelp is how chaosrack tui reaches the rack on a host, for its help.
const PanelHelp = `On this machine chaosrack runs the rack itself: the panel as the page draws
it, its values held here, and the model drawn in the terminal. No browser is
needed.

To drive a rack running in a page instead, say how to reach it: --via auto
(WebTransport, else a WebSocket, through the page's own server), wt, ws, or
cdp (a browser's debugging port; --attach chooses the tab and --cdp the
port). --server alone means auto, and --attach alone cdp.

  chaosrack serve &
  xdg-open http://127.0.0.1:8080/
  chaosrack tui --via auto`

// remote reports whether the panel is to drive a page rather than run the
// rack itself: any of the flags that say where a page is.
func remote() bool { return tuiVia != "" || tuiServer != "" || attachTo != "" }

// Panel runs the text panel on this terminal (chaosrack tui): the rack
// itself, or with --via, a rack running in a page.
func Panel(ctx context.Context) error {
	// Typed in a window's tab, the panel draws on that tab's shell.
	ctx, _ = racktui.WithShellScreen(ctx)
	servePprof()
	if !remote() {
		r, rackStop, err := rackStart()
		if err != nil {
			return err
		}
		defer rackStop()
		ctx, stop := context.WithCancel(ctx)
		defer stop()
		if err := remoteControlStart(ctx, r); err != nil {
			return err
		}
		go r.RadioLookup(ctx) //nolint:errcheck // the dial stays empty, as the page's does, if the directory does not answer
		// The rack is heard on this machine's speakers once a generator is
		// switched on, and is silent again when the panel goes.
		sp := hostaudio.New(r.Fill, r.SampleRate())
		defer sp.Close()
		r.SetSpeaker(speakerFor(r, sp))
		return racktui.Run(ctx, r)
	}
	if tuiVia == "" {
		tuiVia = racklink.ViaAuto
		if attachTo != "" && tuiServer == "" {
			tuiVia = "cdp"
		}
	}
	if tuiVia == "cdp" {
		c, err := dialRack(true)
		if err != nil {
			return err
		}
		defer racktui.ModelOn(c)()
		return racktui.Run(ctx, c)
	}
	switch tuiVia {
	case racklink.ViaAuto, racklink.ViaWT, racklink.ViaWS:
	default:
		return fmt.Errorf("--via %q: want auto, wt, ws or cdp", tuiVia)
	}
	server := tuiServer
	if server == "" {
		server = fmt.Sprintf("http://127.0.0.1:%d", webPort)
	}
	c, err := racklink.Dial(ctx, server, tuiVia)
	if err != nil {
		return fmt.Errorf("reaching the rack at %s: %w (is chaosrack serve running, with its page open?)", server, err)
	}
	defer c.Close() //nolint:errcheck // on the way out
	defer racktui.ModelOn(c)()
	return racktui.Run(ctx, c)
}

// Serve is `chaosrack serve`.
func Serve() *cobra.Command { return runCmd }

// rackShader is --shader: a shader file the rack starts on, its path made
// absolute so a new window's tab finds it from wherever it starts.
var rackShader shaderPath

type shaderPath string

func (p *shaderPath) String() string { return string(*p) }

func (p *shaderPath) Set(s string) error {
	abs, err := filepath.Abs(s)
	*p = shaderPath(abs)
	return err
}

func (p *shaderPath) Type() string { return "file" }

// shaderStart puts --shader's file up on r's Shader model.
func shaderStart(r *rackhost.Rack) error {
	if rackShader == "" {
		return nil
	}
	file := shader.SSFFolderMain(string(rackShader))
	src, err := os.ReadFile(file) //nolint:gosec // the file the operator named
	if err != nil {
		return err
	}
	beside := func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(filepath.Dir(file), name)) //nolint:gosec // beside the file the operator named
	}
	return r.ShaderLoad(filepath.Base(file), src, beside)
}

// rackReactions is --reactions: the reaction strip up with no agent.
var rackReactions bool

// rackPose is --pose: the model's X, Y and Z to start on, in degrees.
var rackPose string

// rackMIDI is --midi: a MIDI file the Player starts on, made absolute as
// --shader's path is.
var rackMIDI shaderPath

// rackSets is --set: the controls the rack starts on, each id=value.
var rackSets []string

// rackStart is a rack with what the flags give it, and what lets go of it all,
// which is done already where it fails.
func rackStart() (r *rackhost.Rack, stop func(), err error) {
	if r, err = rackhost.New(); err != nil {
		return nil, nil, err
	}
	stop = r.Close
	r.SetAudioSource(audioSource)
	err = shaderStart(r)
	if err == nil {
		var videoStop func()
		if videoStop, err = videoOutStart(r); err == nil {
			stop = func() { r.Close(); videoStop() }
		}
	}
	for _, start := range []func(*rackhost.Rack) error{cameraStart, controlsStart} {
		if err == nil {
			err = start(r)
		}
	}
	if err != nil {
		stop()
		return nil, nil, err
	}
	return r, rackStopOnce(stop), nil
}

// controlsStart puts r's controls at --set's values.
func controlsStart(r *rackhost.Rack) error {
	if err := musicStart(r); err != nil {
		return err
	}
	if err := videosStart(r); err != nil {
		return err
	}
	r.MIDISourceSet(midiport.Open)
	r.ReactionsAlways(rackReactions)
	if s, err := rackStoreOpen(); err == nil {
		r.StoreSet(s)
	}
	if err := stationsStart(r); err != nil {
		return err
	}
	if rackPose != "" {
		var deg [3]float64
		parts := strings.Split(rackPose, ",")
		if len(parts) != 3 {
			return fmt.Errorf("--pose %s: want X,Y,Z in degrees", rackPose)
		}
		for i, p := range parts {
			v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
			if err != nil {
				return fmt.Errorf("--pose %s: %w", rackPose, err)
			}
			deg[i] = v
		}
		r.PoseSet(deg)
	}
	if rackMIDI != "" {
		b, err := os.ReadFile(string(rackMIDI))
		if err != nil {
			return fmt.Errorf("--midi: %w", err)
		}
		if _, err := r.MIDIPlay(filepath.Base(string(rackMIDI)), b); err != nil {
			return fmt.Errorf("--midi %s: %w", rackMIDI, err)
		}
	}
	for _, s := range rackSets {
		id, value, ok := strings.Cut(s, "=")
		if !ok {
			return fmt.Errorf("--set %s: want id=value", s)
		}
		if err := r.Set(id, value); err != nil {
			return fmt.Errorf("--set %s: %w", s, err)
		}
	}
	return nil
}

// rackMusic is --music of a rack run here: folders of songs for the Radio, made
// absolute as --shader's file is.
var rackMusic folderPaths

// folderPaths is a flag of folders that may be given again for more. It is a
// pflag.SliceValue, so that a new window's tab is given each of them.
type folderPaths []string

func (p *folderPaths) String() string { return strings.Join(*p, ", ") }

func (p *folderPaths) Type() string { return "folder" }

func (p *folderPaths) Set(s string) error {
	if s == "" {
		return nil
	}
	abs, err := filepath.Abs(s)
	*p = append(*p, abs)
	return err
}

// Append is Set, for pflag.SliceValue.
func (p *folderPaths) Append(s string) error { return p.Set(s) }

// GetSlice is the folders.
func (p *folderPaths) GetSlice() []string { return *p }

// Replace has dirs in place of the folders.
func (p *folderPaths) Replace(dirs []string) error {
	*p = nil
	for _, dir := range dirs {
		if err := p.Set(dir); err != nil {
			return err
		}
	}
	return nil
}

type folderPath struct{ shaderPath }

func (p *folderPath) Type() string { return "folder" }

// musicStart puts --music's songs on r's Radio, those of a folder that is not there
// left out.
func musicStart(r *rackhost.Rack) error {
	if len(rackMusic) == 0 {
		return nil
	}
	folders, err := songplay.FoldersOf(rackMusic, r.SampleRate())
	if err != nil {
		return fmt.Errorf("--music: %w", err)
	}
	songs, err := folders.Songs()
	if err != nil {
		musicWarn(os.Stderr, err, "when the rack is started again")
	}
	r.SongsSet(songs, func(name string, percent float64) rackhost.SongPlaying { return folders.Open(name, percent) })
	return nil
}

// rackStations is what plays the stations of a rack run here.
type rackStations struct {
	player *stationplay.Player
	pages  *rackPages // nil without --page-links
}

// stationsStart has r's Radio and TV play stations, and pages with --page-links.
func stationsStart(r *rackhost.Rack) error {
	pages, err := rackPagesOpen()
	if err != nil {
		return err
	}
	p := stationplay.PlayerNew(r.SampleRate())
	if pages != nil {
		p.Pages = pages.media
	}
	r.StationsSet(rackStations{p, pages})
	r.LoaderSet(rackLoader{r.SampleRate()})
	r.ScreenSet(rackScreen{})
	return nil
}

func (p rackStations) Tracks(ctx context.Context, address string) ([]rackhost.StationTrack, error) {
	at, trouble := mediaaddress.Read(address)
	if p.pages == nil || !trouble.None() || !at.Page() {
		return nil, nil
	}
	return p.pages.tracks(ctx, address)
}

func (p rackStations) Open(address string, picture bool) rackhost.StationPlaying {
	return p.player.Open(address, picture)
}

func (p rackStations) Missing() error { return p.player.Missing() }

// rackVideos is --videos of a rack run here: a folder of videos and pictures for the Video bay.
var rackVideos folderPath

// videosStart puts --videos' videos on r's Video bay.
func videosStart(r *rackhost.Rack) error {
	if rackVideos.shaderPath == "" {
		return nil
	}
	folder, err := songplay.VideosOpen(rackVideos.String(), r.SampleRate())
	if err != nil {
		return fmt.Errorf("--videos: %w", err)
	}
	videos, err := folder.Songs()
	if err != nil {
		return fmt.Errorf("--videos: %w", err)
	}
	list := fileList(folder, videos)
	r.VideosSet(list.Names, list.Sound, list.Picture)
	return nil
}

// rackCamera is --camera: the camera CAM opens, a device or a file, its
// path made absolute as --shader's is.
var rackCamera cameraPath

type cameraPath string

func (p *cameraPath) String() string { return string(*p) }

func (p *cameraPath) Set(s string) error {
	if strings.HasPrefix(s, "/dev/") || strings.HasPrefix(s, videoin.OMTPrefix) {
		*p = cameraPath(s)
		return nil
	}
	abs, err := filepath.Abs(s)
	*p = cameraPath(abs)
	return err
}

func (p *cameraPath) Type() string { return "device|file" }

// cameraStart names --camera's camera to r and turns CAM on.
func cameraStart(r *rackhost.Rack) error {
	if rackCamera == "" {
		return nil
	}
	r.CameraSet(string(rackCamera))
	return r.Set(rackhost.CameraSwitch, "1")
}
