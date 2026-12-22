//go:build !js

package server

// chaosrack stream: serve, plus a broadcast of the page's picture and sound
// to an RTMP server such as Twitch.
//
// The page draws the picture and makes the sound, so the page is what is
// captured. A headless browser of the stream's own opens it with
// ?panel=none&broadcast=PATH, and the page records its own canvas and its
// speakers with MediaRecorder, as the Record module does, and sends the
// WebM to PATH over a WebSocket as it is made (pkg/attractor/broadcast_js.go).
// ffmpeg reads that, encodes H.264 and AAC as Twitch asks, and pushes FLV
// to the RTMP server.
//
// The page doing its own capture needs no display server, no screen grab and
// no audio sink, and the browser keeps the picture and the sound in step in
// one file. When the RTMP connection drops, ffmpeg exits, the socket closes,
// and the page opens it again, which the server only lets it do after a
// backoff. Each try starts a new recording and so a new WebM header.

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"golang.org/x/net/websocket"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/twitchchat"
)

// broadcastFlags are chaosrack stream's own flags.
type broadcastFlags struct {
	rtmp          string
	keyFile       string
	quality       string
	bitrate       int
	encoder       string
	bandwidthTest bool
	browser       string
	twitchChat    string
	chatServer    string
	chatConfig    string
}

// broadcastOn is set by chaosrack stream, and makes serve broadcast.
var (
	broadcastOn bool
	streamFlags broadcastFlags
)

// broadcastKeyEnv names the environment variable a key may come from
// instead of the key file.
const broadcastKeyEnv = "CHAOSRACK_STREAM_KEY"

// StreamCommand is chaosrack stream.
func StreamCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stream",
		Short: "serve the rack and broadcast its picture and sound to Twitch or another RTMP server",
		Long: `stream runs chaosrack serve and broadcasts the page: a headless browser of
its own opens the page with ?panel=none, the page records its picture and
its sound, and ffmpeg encodes them as H.264 and AAC and pushes them to the
RTMP server, reconnecting with a backoff when the connection drops.

Every serve flag works here too, --mcp included, so an agent can play the
rack while it is on air.

The stream key is read from --key-file (default ~/.config/chaosrack-twitch.key,
which must be mode 600) or from $` + broadcastKeyEnv + `, never from a flag,
and is never printed. --bandwidth-test streams to Twitch without going live.

--twitch-chat CHANNEL reads that channel's chat with no account, and with
--chat-config lets it move the controls the file allows (docs/stream.md).

  chaosrack stream --bandwidth-test
  chaosrack stream --mcp 7400 --twitch-chat mychannel --chat-config chat.json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			broadcastOn = true
			defer func() { broadcastOn = false }() // a window runs serve after it
			if err := broadcastCheck(); err != nil {
				return err
			}
			return runCmd.RunE(cmd, args)
		},
	}
	fs := cmd.Flags()
	fs.AddFlagSet(runCmd.Flags())
	fs.StringVar(&streamFlags.rtmp, "rtmp", "rtmp://live.twitch.tv/app", "the RTMP or RTMPS server to push to; the key is added after it")
	fs.StringVar(&streamFlags.keyFile, "key-file", "~/.config/chaosrack-twitch.key", "the file holding the stream key, mode 600; $"+broadcastKeyEnv+" instead when set")
	fs.StringVar(&streamFlags.quality, "quality", "720p60", "720p60 or 1080p30")
	fs.IntVar(&streamFlags.bitrate, "bitrate", 6000, "the video's constant bitrate in kbit/s")
	fs.StringVar(&streamFlags.encoder, "encoder", "auto", "the H.264 encoder: auto (the first of vaapi, qsv and nvenc that works, else x264), vaapi, qsv, nvenc or x264")
	fs.BoolVar(&streamFlags.bandwidthTest, "bandwidth-test", false, "Twitch's bandwidth test: the stream reaches Twitch but does not go live")
	fs.StringVar(&streamFlags.browser, "browser", "", "the Chromium-family browser to run headless (default: $CHROME, then Brave, Chromium or Chrome)")
	fs.StringVar(&streamFlags.twitchChat, "twitch-chat", "", "read this Twitch channel's chat, with no account")
	fs.StringVar(&streamFlags.chatServer, "chat-server", twitchchat.URL, "the chat's IRC-over-WebSocket server, for a rehearsal against one of your own")
	fs.StringVar(&streamFlags.chatConfig, "chat-config", "", "with --twitch-chat, a JSON file of the controls chat may move and how (docs/stream.md)")
	return cmd
}

// streamQuality is one --quality.
type streamQuality struct{ w, h, fps int }

var streamQualities = map[string]streamQuality{
	"720p60":  {1280, 720, 60},
	"1080p30": {1920, 1080, 30},
}

// broadcastRun is what a check of the flags found, for the server to use.
var broadcastRun struct {
	q       streamQuality
	url     string // with the key: never shown
	key     string
	encoder string
	browser string
}

// broadcastCheck reads the key, picks the encoder and finds the browser and
// ffmpeg, before the server starts.
func broadcastCheck() error {
	q, ok := streamQualities[streamFlags.quality]
	if !ok {
		return fmt.Errorf("--quality %q: want 720p60 or 1080p30", streamFlags.quality)
	}
	if streamFlags.bitrate < 500 || streamFlags.bitrate > 50000 {
		return fmt.Errorf("--bitrate %d: want 500 to 50000 kbit/s", streamFlags.bitrate)
	}
	if streamFlags.chatConfig != "" && streamFlags.twitchChat == "" {
		return errors.New("--chat-config needs --twitch-chat CHANNEL")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return errors.New("stream needs ffmpeg on PATH")
	}
	key, err := streamKeyRead(streamFlags.keyFile, os.Getenv(broadcastKeyEnv))
	if err != nil {
		return err
	}
	u, err := rtmpURL(streamFlags.rtmp, key, streamFlags.bandwidthTest)
	if err != nil {
		return err
	}
	enc, err := encoderPick(streamFlags.encoder, encoderWorks)
	if err != nil {
		return err
	}
	browser, err := browserFind(streamFlags.browser)
	if err != nil {
		return err
	}
	broadcastRun.q, broadcastRun.url, broadcastRun.key, broadcastRun.encoder, broadcastRun.browser = q, u, key, enc, browser
	return nil
}

// streamKeyRead is the key: env when set, else the file at path, which
// must not be readable by anyone else.
func streamKeyRead(path, env string) (string, error) {
	if k := strings.TrimSpace(env); k != "" {
		return k, nil
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[2:])
	}
	st, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("no stream key: put it in %s (chmod 600) or $%s: %w", path, broadcastKeyEnv, err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("%s can be read by others (mode %o): chmod 600 %s", path, st.Mode().Perm(), path)
	}
	b, err := os.ReadFile(path) //nolint:gosec // the key file the operator named
	if err != nil {
		return "", err
	}
	k := strings.TrimSpace(string(b))
	if k == "" || strings.ContainsAny(k, " \t\r\n/?&") {
		return "", fmt.Errorf("%s does not hold one stream key", path)
	}
	return k, nil
}

// rtmpURL is the server's URL with the key after it, and Twitch's bandwidth
// test asked for after the key when test is set.
func rtmpURL(server, key string, test bool) (string, error) {
	if !strings.HasPrefix(server, "rtmp://") && !strings.HasPrefix(server, "rtmps://") {
		return "", fmt.Errorf("--rtmp %q: want an rtmp:// or rtmps:// URL", server)
	}
	if strings.Contains(server, "?") {
		return "", fmt.Errorf("--rtmp %q: the key goes after the server, so leave out any query", server)
	}
	u := strings.TrimRight(server, "/") + "/" + key
	if test {
		u += "?bandwidthtest=true"
	}
	return u, nil
}

// The encoders, in the order auto tries them.
var encoderOrder = []string{"vaapi", "qsv", "nvenc", "x264"}

// vaapiDevice is the render node VAAPI encodes on.
const vaapiDevice = "/dev/dri/renderD128"

// encoderPick is the encoder --encoder names, or for auto the first that
// works says it does.
func encoderPick(want string, works func(enc string) error) (string, error) {
	if want != "auto" {
		known := false
		for _, e := range encoderOrder {
			known = known || e == want
		}
		if !known {
			return "", fmt.Errorf("--encoder %q: want auto, %s", want, strings.Join(encoderOrder, ", "))
		}
		if err := works(want); err != nil {
			return "", fmt.Errorf("--encoder %s does not work here: %w", want, err)
		}
		return want, nil
	}
	for _, e := range encoderOrder {
		if works(e) == nil {
			return e, nil
		}
	}
	return "", errors.New("no H.264 encoder works in this ffmpeg, not even libx264")
}

// encoderWorks encodes a few frames with enc to see that it can.
func encoderWorks(enc string) error {
	if enc == "vaapi" {
		if _, err := os.Stat(vaapiDevice); err != nil {
			return err
		}
	}
	args := append(encoderInput(enc), "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "color=black:s=320x240:r=30", "-frames:v", "5")
	args = append(args, encoderVideo(enc, streamQuality{320, 240, 30}, 1000)...)
	args = append(args, "-f", "null", "-")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput() //nolint:gosec // fixed arguments
	if err != nil {
		line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return fmt.Errorf("%w: %s", err, line)
	}
	return nil
}

// encoderInput is what an encoder needs before the inputs.
func encoderInput(enc string) []string {
	if enc == "vaapi" {
		return []string{"-vaapi_device", vaapiDevice}
	}
	return nil
}

// encoderVideo is the video's filter and encoder: q's size and rate, a
// keyframe every 2 s, and a constant kbps, as Twitch asks
// (https://help.twitch.tv/s/article/broadcasting-guidelines).
func encoderVideo(enc string, q streamQuality, kbps int) []string {
	gop := strconv.Itoa(2 * q.fps)
	rate := strconv.Itoa(kbps) + "k"
	buf := strconv.Itoa(2*kbps) + "k"
	scale := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2", q.w, q.h, q.w, q.h)
	// The page sends a frame when it draws one. -r with -fps_mode cfr
	// repeats frames to a constant rate, and counts them in -progress.
	common := []string{"-r", strconv.Itoa(q.fps), "-fps_mode", "cfr", "-g", gop, "-keyint_min", gop, "-b:v", rate, "-maxrate", rate, "-bufsize", buf}
	var a []string
	switch enc {
	case "vaapi":
		a = []string{"-vf", scale + ",format=nv12,hwupload", "-c:v", "h264_vaapi", "-rc_mode", "CBR", "-profile:v", "high"}
	case "qsv":
		a = []string{"-vf", scale + ",format=nv12", "-c:v", "h264_qsv", "-preset", "veryfast", "-look_ahead", "0", "-profile:v", "high"}
	case "nvenc":
		a = []string{"-vf", scale + ",format=yuv420p", "-c:v", "h264_nvenc", "-preset", "p4", "-tune", "ll", "-rc", "cbr", "-profile:v", "high"}
	default:
		a = []string{"-vf", scale + ",format=yuv420p", "-c:v", "libx264", "-preset", "veryfast", "-tune", "zerolatency", "-profile:v", "high",
			"-sc_threshold", "0", "-x264-params", "nal-hrd=cbr:force-cfr=1"}
	}
	return append(a, common...)
}

// ffmpegArgs reads WebM on standard input and pushes FLV to url.
func ffmpegArgs(enc string, q streamQuality, kbps int, url string) []string {
	a := append(encoderInput(enc), "-hide_banner", "-loglevel", "warning", "-nostats",
		"-progress", "pipe:3", "-stats_period", "5",
		"-fflags", "+genpts", "-thread_queue_size", "1024", "-f", "matroska,webm", "-i", "pipe:0",
		"-map", "0:v:0", "-map", "0:a:0?")
	a = append(a, encoderVideo(enc, q, kbps)...)
	a = append(a, "-c:a", "aac", "-b:a", "160k", "-ar", "48000", "-ac", "2", "-af", "aresample=async=1000",
		"-rw_timeout", "15000000", "-flvflags", "no_duration_filesize",
		"-f", "flv", url)
	return a
}

// redactor writes lines to w with the key replaced, so ffmpeg's messages,
// which name the URL when it fails, never show it.
type redactor struct {
	key  string
	w    io.Writer
	mu   sync.Mutex
	part []byte
}

func (r *redactor) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.part = append(r.part, p...)
	for {
		i := strings.IndexByte(string(r.part), '\n')
		if i < 0 {
			break
		}
		line := r.redact(string(r.part[:i+1]))
		r.part = r.part[i+1:]
		if _, err := io.WriteString(r.w, line); err != nil {
			return len(p), err
		}
	}
	return len(p), nil
}

// redact is s with the key, and the key URL-escaped, cut out.
func (r *redactor) redact(s string) string {
	if r.key == "" {
		return s
	}
	for _, k := range []string{r.key, strings.ReplaceAll(r.key, "_", "%5F")} {
		s = strings.ReplaceAll(s, k, "<stream key>")
	}
	return s
}

// The waits between RTMP sessions: the first, and the most it doubles to.
// A session that lasted broadcastHealthy starts the waits over.
const (
	broadcastWaitFirst = 2 * time.Second
	broadcastWaitMost  = time.Minute
	broadcastHealthy   = time.Minute
	// broadcastStall ends a session the page has sent nothing to for this
	// long.
	broadcastStall = 15 * time.Second
)

// broadcaster runs one ffmpeg at a time for the page's socket.
type broadcaster struct {
	token string // the socket's path holds it, so only the stream's own page finds it
	log   func(format string, args ...any)
	hub   *racklink.Hub // what the page offers its rack to, or nil

	mu    sync.Mutex
	busy  bool
	next  time.Time
	wait  time.Duration
	stats broadcastStats
}

// broadcastStats is what ffmpeg last said of the session.
type broadcastStats struct {
	sessions int
	started  time.Time
	fps      string
	speed    string
	dup      string
	drop     string
	bitrate  string
}

// broadcastPath is where the page sends the WebM.
const broadcastPath = "/broadcast/"

// broadcastMount serves the page's socket, for chaosrack stream.
func broadcastMount(r *gin.Engine) *broadcaster {
	if !broadcastOn {
		return nil
	}
	tok := make([]byte, 16)
	_, _ = rand.Read(tok) //nolint:errcheck // crypto/rand does not fail
	b := &broadcaster{token: hex.EncodeToString(tok), wait: broadcastWaitFirst, log: logStderr}
	r.GET(broadcastPath+":token", func(c *gin.Context) {
		if c.Param("token") != b.token || !loopbackPeer(c.Request) {
			c.Status(http.StatusNotFound)
			return
		}
		if !b.take() {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		websocket.Server{Handler: b.session}.ServeHTTP(c.Writer, c.Request)
	})
	return b
}

// pageOnAir reports whether req is from the page this broadcast shows, which
// knows the broadcast's token from its own address (page.js). With no
// broadcast, b nil, no page is.
func (b *broadcaster) pageOnAir(req *http.Request) bool {
	return b != nil && loopbackPeer(req) && req.URL.Query().Get("broadcast") == broadcastPath+b.token
}

// pageDrop lets go of the page's link, its browser having stopped.
func (b *broadcaster) pageDrop() {
	if b.hub != nil {
		b.hub.PagesOnAirDrop()
	}
}

func logStderr(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "chaosrack: "+format+"\n", args...) //nolint:errcheck // stderr
}

// loopbackPeer reports whether r came from this machine.
func loopbackPeer(r *http.Request) bool {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	return err == nil && ip != nil && ip.IsLoopback()
}

// take claims the one session, unless one runs or the backoff has not
// passed.
func (b *broadcaster) take() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.busy || time.Now().Before(b.next) {
		return false
	}
	b.busy = true
	return true
}

// done ends the session that started at start, and sets when the next may
// begin.
func (b *broadcaster) done(start time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.busy = false
	if time.Since(start) >= broadcastHealthy {
		b.wait = broadcastWaitFirst
	}
	b.next = time.Now().Add(b.wait)
	b.log("stream: next try in %s", b.wait)
	b.wait = min(2*b.wait, broadcastWaitMost)
}

// session pipes the page's WebM into ffmpeg until either ends.
func (b *broadcaster) session(ws *websocket.Conn) {
	start := time.Now()
	defer b.done(start)
	defer ws.Close() //nolint:errcheck // on the way out
	ws.PayloadType = websocket.BinaryFrame

	q := broadcastRun.q
	cmd := exec.Command("ffmpeg", ffmpegArgs(broadcastRun.encoder, q, streamFlags.bitrate, broadcastRun.url)...) //nolint:gosec // our own arguments
	red := &redactor{key: broadcastRun.key, w: os.Stderr}
	cmd.Stderr = red
	cmd.Stdout = red
	stdin, err := cmd.StdinPipe()
	if err != nil {
		b.log("stream: %v", err)
		return
	}
	pr, pw, err := os.Pipe()
	if err != nil {
		b.log("stream: %v", err)
		return
	}
	cmd.ExtraFiles = []*os.File{pw}
	if err := cmd.Start(); err != nil {
		_ = pr.Close() //nolint:errcheck // unused
		_ = pw.Close() //nolint:errcheck // unused
		b.log("stream: ffmpeg: %v", err)
		return
	}
	_ = pw.Close() //nolint:errcheck // ffmpeg has its own copy
	b.mu.Lock()
	b.stats = broadcastStats{sessions: b.stats.sessions + 1, started: start}
	n := b.stats.sessions
	b.mu.Unlock()
	b.log("stream: session %d: %s at %dx%d %d fps, %d kbit/s%s", n, broadcastRun.encoder, q.w, q.h, q.fps, streamFlags.bitrate, map[bool]string{true: ", bandwidth test"}[streamFlags.bandwidthTest])
	go b.progressRead(pr)

	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	frames, left := make(chan []byte, 64), make(chan struct{})
	defer close(left)
	go func() {
		defer close(frames)
		for {
			var msg []byte
			if err := websocket.Message.Receive(ws, &msg); err != nil {
				return
			}
			select {
			case frames <- msg:
			case <-left:
				return
			}
		}
	}()
	stall := time.NewTimer(broadcastStall)
	defer stall.Stop()
	for {
		select {
		case err := <-exited:
			b.log("stream: session %d: ffmpeg stopped after %s: %v", n, time.Since(start).Round(time.Second), err)
			return
		case msg, ok := <-frames:
			if !ok {
				b.log("stream: session %d: the page closed the stream", n)
				_ = stdin.Close() //nolint:errcheck // ffmpeg finishes on EOF
				b.ffmpegEnd(cmd, exited)
				return
			}
			stall.Reset(broadcastStall)
			if _, err := stdin.Write(msg); err != nil {
				b.ffmpegEnd(cmd, exited)
				return
			}
		case <-stall.C:
			b.log("stream: session %d: the page sent nothing for %s", n, broadcastStall)
			_ = stdin.Close() //nolint:errcheck // ffmpeg finishes on EOF
			b.ffmpegEnd(cmd, exited)
			return
		}
	}
}

// ffmpegEnd waits a little for ffmpeg to finish, then kills it.
func (b *broadcaster) ffmpegEnd(cmd *exec.Cmd, exited chan error) {
	select {
	case err := <-exited:
		b.log("stream: ffmpeg stopped: %v", err)
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill() //nolint:errcheck // gone already is fine
		b.log("stream: ffmpeg killed: %v", <-exited)
	}
}

// progressRead keeps ffmpeg's -progress reports and says one a minute.
func (b *broadcaster) progressRead(r io.ReadCloser) {
	defer r.Close() //nolint:errcheck // on the way out
	sc := bufio.NewScanner(r)
	said := time.Now()
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		b.mu.Lock()
		switch k {
		case "fps":
			b.stats.fps = v
		case "speed":
			b.stats.speed = strings.TrimSpace(v)
		case "dup_frames":
			b.stats.dup = v
		case "drop_frames":
			b.stats.drop = v
		case "bitrate":
			b.stats.bitrate = strings.TrimSpace(v)
		case "progress":
			if time.Since(said) >= time.Minute {
				said = time.Now()
				s := b.stats
				b.log("stream: %s on air, %s fps, speed %s, %s, %s frames repeated, %s dropped", time.Since(s.started).Round(time.Second), s.fps, s.speed, s.bitrate, s.dup, s.drop)
			}
		}
		b.mu.Unlock()
	}
}

// broadcastPageURL is the page the browser opens on the server at addr.
func (b *broadcaster) broadcastPageURL(addr string) string {
	q := broadcastRun.q
	return fmt.Sprintf("http://%s/?panel=none&broadcast=%s%s&broadcast-fps=%d", addr, broadcastPath, b.token, q.fps)
}

// broadcastStart opens the page in the stream's browser, once the server at
// ln listens, and keeps it open while ctx lasts. The function it returns
// closes the browser and waits for it to go.
func broadcastStart(ctx context.Context, b *broadcaster, ln net.Listener) (stop func()) {
	if b == nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	port := ln.Addr().(*net.TCPAddr).Port
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	fmt.Printf("  Broadcast:   %s at %dx%d %d fps, %d kbit/s, %s%s\n", streamFlags.rtmp, broadcastRun.q.w, broadcastRun.q.h, broadcastRun.q.fps, streamFlags.bitrate, broadcastRun.encoder,
		map[bool]string{true: " (Twitch bandwidth test)"}[streamFlags.bandwidthTest])
	go func() {
		defer close(done)
		browserKeep(ctx, broadcastRun.browser, b.broadcastPageURL(addr), broadcastRun.q, b.idle, b.pageDrop, b.log)
	}()
	stop = sync.OnceFunc(func() {
		cancel()
		<-done
	})
	onShutdown(stop) // a signal ends the process with no defer run
	return stop
}
