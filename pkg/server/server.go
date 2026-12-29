//go:build !js

// Package server is the chaosrack web server: it serves the strange-attractor
// visualizer as a self-contained page (wasm inlined as base64), for both the
// standard Go and TinyGo builds, using the embedded assets package. The command is
// assembled and run by package commands.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	htmpl "html/template"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/assets/giowasm"
	"github.com/0magnet/chaosrack/pkg/mediarelay"
)

var (
	webPort    int
	bindAddr   string
	debugMode  bool
	inlineWasm bool
)

// The URLs the pages fetch their binary from when it is not inlined. They are
// the paths the binaries already occupy in the repository, so the same page
// works served from here and saved into a GitHub Pages checkout — which is the
// property `make pages` depends on, since what it saves IS what this serves.
// Absolute, because the same page is served at /, /go/ and /tinygo/.
const (
	goWasmURL = "/assets/gowasm/chaosrack.wasm"

	// The analyzers' worker and what it loads. A worker resolves importScripts
	// and fetch against its own URL; its runtime is the Go build's, one
	// directory over (assets/metersworker/worker.js).
	metersWorkerJS   = "/assets/metersworker/worker.js"
	metersWorkerWasm = "/assets/metersworker/meters.wasm"
	goWasmExec       = "/assets/gowasm/wasm_exec.js"
	tinyWasmURL      = "/assets/tinywasm/chaosrack-tiny.wasm"
)

func init() {
	defaultport, err := strconv.Atoi(os.Getenv("WEBPORT"))
	if err != nil {
		defaultport = 8080
	}
	runCmd.Flags().IntVarP(&webPort, "port", "p", defaultport, "port to serve on - env WEBPORT="+os.Getenv("WEBPORT"))
	runCmd.Flags().StringVarP(&bindAddr, "bind", "b", "", "address to bind (default 127.0.0.1, this machine only; 0.0.0.0 to serve the LAN)")
	runCmd.Flags().BoolVarP(&debugMode, "debug", "d", false, "enable /debug/stats profiling endpoint")
	runCmd.Flags().BoolVar(&inlineWasm, "inline", false, "carry the wasm inside the HTML instead of fetching it (the single-file build; see `make onefile`)")
	runCmd.Flags().StringArrayVar(&wasmFiles, "wasm", nil, "serve the page from this file, which you compiled for GOOS=js GOARCH=wasm, and download nothing (docs/install.md, \"Compile the page yourself\"); repeat it to add your builds of cmd/wasmmeters, cmd/chaosrack-canvas and cmd/chaosrack-hybrid")
	runCmd.Flags().StringVar(&gioPageDir, "gio-page", "", "serve the native window built for a browser at /gio/ from this folder, which make gio-wasm made (docs/gio-wasm.md)")
	sceneFlags(runCmd)
	runCmd.Flags().StringVar(&shaderFile, "shader", "", "start the page's Shader model on this shader file (.fs, .glsl, .frag, or Shadertoy's .json) or Synesthesia scene (its folder or a .zip), at /?shader=/shader/NAME (docs/shaders.md)")
	runCmd.Flags().StringVar(&streamSource, "stream", "", "relay this audio stream URL at /stream, for one that does not let other sites read it, and play it in the page at "+streamURL)
	runCmd.Flags().StringArrayVar(&musicDirs, "music", nil, "put the songs in this folder on the Radio's FILE band on every visit from this machine; nothing else in it can be read, and links in it are not followed; repeat it for more folders. One that is not there, as on a drive not plugged in, is looked for each time the page is loaded (docs/audio.md)")
	runCmd.Flags().BoolVar(&pageLinks, "page-links", false, "let FIND of the Radio and of the Video play the page of a track or a video, as SoundCloud, Bandcamp and YouTube have them, found by yt-dlp, which has to be installed; for a page on this machine alone (docs/audio.md)")
	runCmd.Flags().StringVar(&videosDir, "videos", "", "put the videos and pictures in this folder on the Video bay's HOST band on every visit from this machine; nothing else in it can be read, and links in it are not followed (docs/camera.md)")
}

var runCmd = &cobra.Command{
	Use:   "serve",
	Short: "serve the rack to a browser",
	Long: `Serve the rack, as a page, to a browser. Open it at:

  /           the Go build, switchable to TinyGo with ?wasm=tinygo
  /go/        the Go build only
  /tinygo/    the TinyGo build only (when this binary includes it)
  /canvas/    the rack drawn on one canvas (docs/canvas-only.md), downloaded
              when it is first opened if this binary does not include it
  /hybrid/    the Go build with its panel drawn on canvases (docs/hybrid.md),
              downloaded in the same way
  /gio/       the native window (chaosrack gio) in a browser, from the folder
              given with --gio-page, or in a build with the gio tag its own
              (docs/gio-wasm.md)

The page fetches its wasm by default. Use --inline to put the wasm in the HTML
instead, so a saved copy of the page runs by itself.

Its first log line says which page it serves: built in, downloaded from the
GitHub release, or the file given with --wasm. To serve one you compiled,
with nothing downloaded for it:

  GOENV=off GOBIN= GOOS=js GOARCH=wasm go install github.com/0magnet/chaosrack@main
  chaosrack serve --wasm "$(go env GOPATH)/bin/js_wasm/chaosrack"

"Compile the page yourself" in docs/install.md has the rest.

Optional flags give the page access to this machine:

  --audio      stream this machine's audio to the rack (PulseAudio/PipeWire)
  --wobbulate  route system audio through the FVF harmonic wobbulator
  --shell      run a real shell in the page's terminal and desk
  --fs         read and write local files, limited to --fs-root if given
  --scene      play a scene (docs/scenes.md) in the page, at /?scene=/scene.wasm;
               several play as a playlist (--each, --crossfade, --transition)
  --shader     start the Shader model on a shader file (docs/shaders.md)
  --music      put a folder's songs on the Radio's FILE band; again for more folders
  --videos     put a folder's videos and pictures on the Video bay's HOST band

The server listens on 127.0.0.1 unless --bind says otherwise, and takes a
page by its name: localhost, 127.0.0.0/8, ::1, or one given with --host.
Bound elsewhere, it prints a pair link for browsers on other machines: they
load the page over https (--pair-page) and reach the rack over WebTransport,
encrypted and pinned to this server's certificate, with a key of their own.
--pair does the same on loopback, for the --pair-page site open in a browser
on this machine: it gets this server's audio and controls without loading the
page from here.
--shell and --fs refuse a bind that is not loopback. Add --auth on a shared
machine, so the page has to ask for the token.

The page offers its rack back to this server, which is where chaosrack (the
panel), ctl and rack reach it.`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		if err := sceneCheck(); err != nil {
			return err
		}
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		r1 := gin.New()
		r1.Use(gin.Recovery())
		r1.Use(loggingMiddleware())

		// The files given with --wasm, or this binary's builds; one made
		// without them takes the published ones, once (pkg/wasmfetch).
		builds, err := pageBuildsLoad(wasmFiles)
		if err != nil {
			return err
		}
		log.Printf("page: %s", builds.from)
		if a := builds.absent(); a != "" {
			log.Printf("page: --wasm downloads nothing, so there is no: %s", a)
		}
		hasTinygo := builds.tiny.present()
		// Where the Console's TinyGo switch goes: on the dual page the same
		// page, on a single runtime page the dual one. None without a TinyGo build.
		dualSwitch, otherRuntime := "", ""
		if hasTinygo {
			dualSwitch, otherRuntime = "?wasm=", ".."+pagePrefix()+"/index.html?wasm="
		}

		// Default page at / and /index.html: DUAL — embeds both runtimes, boots
		// the Go build by default, switches to TinyGo via ?wasm=tinygo (the same
		// static HTML picks the runtime from the query, so it works on GitHub
		// Pages). Falls back to Go-only if this build has no TinyGo asset.
		dualPage := func(c *gin.Context) {
			d := pageOffered(c)
			d.Dual, d.WasmSwitch = hasTinygo, dualSwitch
			d.GoWasmExecJs = htmpl.JS(builds.page.exec) //nolint:gosec // a wasm_exec.js of this binary or of a Go toolchain — not request data
			// Inlined, the dual page carries BOTH runtimes — 9.5 MB transferred
			// to run one of them. Fetched, only the one selected is asked for.
			if inlineWasm {
				d.GoWasmGzB64 = gzipBase64(builds.page.wasm)
			} else {
				d.GoWasmURL, d.TinyWasmURL = goWasmURL, tinyWasmURL
			}
			if hasTinygo {
				d.TinyWasmExecJs = htmpl.JS(builds.tiny.exec) //nolint:gosec // a wasm_exec.js of this binary or of a Go toolchain — not request data
				if inlineWasm {
					d.TinyWasmGzB64 = gzipBase64(builds.tiny.wasm)
				}
			} else {
				d.WasmExecJs = d.GoWasmExecJs
				d.WasmGzB64 = d.GoWasmGzB64
				d.WasmURL = d.GoWasmURL
			}
			serveInlineWasm(c, d)
		}
		if !gioPageFirst {
			r1.GET("/", dualPage)
			r1.GET("/index.html", dualPage)
			r1.GET("/wasm_exec.js", func(c *gin.Context) {
				serveAsset(c, "application/javascript", builds.page.exec)
			})
		}
		// The parts catalog is the rack itself, opened with a flag that has it
		// catalog its own parts (pkg/attractor/parts_js.go).
		parts := pagePrefix() + "/?parts"
		r1.GET("/parts", func(c *gin.Context) { c.Redirect(http.StatusFound, parts) })
		manualRoutes(r1) // /manual: the rack writing its own manual (manual.go)
		r1.GET("/chaosrack.wasm", func(c *gin.Context) {
			serveAsset(c, "application/wasm", builds.page.wasm)
		})
		// The same binaries at the paths they occupy in the repository, which is
		// what the fetched pages ask for. Served here so a page saved by
		// `make pages` behaves identically here and on GitHub Pages, where these
		// are files the deploy puts there — one page, two places, no rewriting.
		r1.GET(goWasmURL, func(c *gin.Context) {
			serveAsset(c, "application/wasm", builds.page.wasm)
		})
		// And the stamp beside each, which the page reads to ask for the wasm by
		// build and to notice a newer one (assets/update.js).
		r1.GET(path.Dir(goWasmURL)+"/built-from.txt", func(c *gin.Context) {
			serveAsset(c, "text/plain; charset=utf-8", builds.page.stamp)
		})
		if hasTinygo {
			r1.GET(tinyWasmURL, func(c *gin.Context) {
				serveAsset(c, "application/wasm", builds.tiny.wasm)
			})
			r1.GET(path.Dir(tinyWasmURL)+"/built-from.txt", func(c *gin.Context) {
				serveAsset(c, "text/plain; charset=utf-8", builds.tiny.stamp)
			})
		}
		// The analyzers' worker: its own small wasm build, the script that
		// loads it, and the Go build's wasm_exec.js, which it loads from
		// assets/gowasm: the file there in the repository, so on GitHub Pages too.
		// Without a build of it the page runs the analyzers itself.
		if builds.meters.present() {
			r1.GET(metersWorkerJS, func(c *gin.Context) {
				serveAsset(c, "application/javascript", builds.meters.exec)
			})
			r1.GET(metersWorkerWasm, func(c *gin.Context) {
				serveAsset(c, "application/wasm", builds.meters.wasm)
			})
		}
		r1.GET(goWasmExec, func(c *gin.Context) {
			serveAsset(c, "application/javascript", builds.page.exec)
		})

		// Standalone Go-only page.
		goPage := func(c *gin.Context) {
			serveInlineWasm(c, htmlTemplateData{
				WasmExecJs:    htmpl.JS(builds.page.exec), //nolint:gosec // a wasm_exec.js of this binary or of a Go toolchain — not request data
				WasmGzB64:     inlineOnly(builds.page.wasm),
				WasmURL:       fetchedFrom(goWasmURL),
				Title:         "Go",
				WasmSwitch:    otherRuntime,
				CanonicalPath: "",
				Debug:         debugMode,
				AudioFeed:     pageAudioFeed(c.Request),
				WobbulateCtl:  wobbulateCtlOffered() && trustedPageHost(c.Request),
				Routed:        routedUnasked(),
				Music:         musicOffered(c.Request),
				Videos:        videosOffered(c.Request),
				Relay:         ownFolderOffered(c.Request),
				PageLinks:     pageLinksOffered(c.Request),
			})
		}
		if gioPageFirst {
			goPage = dualPage
		}
		r1.GET("/go/", goPage)
		r1.GET("/go/index.html", goPage)

		if hasTinygo {
			tinyPage := func(c *gin.Context) {
				serveInlineWasm(c, htmlTemplateData{
					WasmExecJs:    htmpl.JS(builds.tiny.exec), //nolint:gosec // a wasm_exec.js of this binary or of a Go toolchain — not request data
					WasmGzB64:     inlineOnly(builds.tiny.wasm),
					WasmURL:       fetchedFrom(tinyWasmURL),
					Title:         "TinyGo",
					WasmSwitch:    otherRuntime,
					CanonicalPath: "",
					Debug:         debugMode,
					AudioFeed:     pageAudioFeed(c.Request),
					WobbulateCtl:  wobbulateCtlOffered() && trustedPageHost(c.Request),
					Routed:        routedUnasked(),
					Music:         musicOffered(c.Request),
					Videos:        videosOffered(c.Request),
					Relay:         ownFolderOffered(c.Request),
					PageLinks:     pageLinksOffered(c.Request),
				})
			}
			r1.GET("/tinygo/", tinyPage)
			r1.GET("/tinygo/index.html", tinyPage)
			r1.GET("/tinygo/wasm_exec.js", func(c *gin.Context) {
				serveAsset(c, "application/javascript", builds.tiny.exec)
			})
			r1.GET("/tinygo/chaosrack-tiny.wasm", func(c *gin.Context) {
				serveAsset(c, "application/wasm", builds.tiny.wasm)
			})
		}

		if debugMode {
			var latestStats json.RawMessage
			var statsMu sync.RWMutex
			r1.POST("/debug/stats", func(c *gin.Context) {
				if !browserOK(c.Request) {
					c.Status(http.StatusForbidden)
					return
				}
				body, err := io.ReadAll(c.Request.Body)
				if err != nil {
					c.Status(http.StatusBadRequest)
					return
				}
				statsMu.Lock()
				latestStats = body
				statsMu.Unlock()
				c.Status(http.StatusOK)
			})
			r1.GET("/debug/stats", func(c *gin.Context) {
				statsMu.RLock()
				data := latestStats
				statsMu.RUnlock()
				if data == nil {
					c.JSON(http.StatusOK, gin.H{"status": "waiting for WASM to report stats..."})
					return
				}
				c.Data(http.StatusOK, "application/json", data)
			})
		}

		// The listener is made here rather than left to gin's Run, because the
		// host agent has to know what it is: whether it is loopback, and which
		// origins a page it served can legitimately come from.
		ln, err := net.Listen("tcp", listenAddress())
		if err != nil {
			return err
		}
		if err := preparePairing(); err != nil {
			_ = ln.Close() //nolint:errcheck // not served yet
			return fmt.Errorf("pairing: %w", err)
		}
		// Before anything it undoes: a start that fails below is undone too.
		defer serveStopped()
		mountHostAgent(r1, ln)
		mountAudio(r1)
		bc := broadcastMount(r1)
		hub := mountRackLink(r1, bc)
		mountCanvas(r1, canvasSourceOf(builds))
		mountHybrid(r1, hybridSourceOf(builds), builds.page.exec, pageOffered)
		mountGioPage(r1, gioPageDir, gioPageFiles(), gioPageFirst)
		mountPairing(ctx)
		mountScene(r1)
		mountShader(r1)
		mountStream(r1)
		mountRadioDirectory(r1, newRadioDirectory())
		mountRelay(r1, mediarelay.Client(mediarelay.DialAllowed))
		if err := mountPageLinks(r1, mediarelay.Client(mediarelay.DialAllowed)); err != nil {
			_ = ln.Close() //nolint:errcheck // not served yet
			return err
		}
		if err := mountMusic(r1, os.Stderr); err != nil {
			_ = ln.Close() //nolint:errcheck // not served yet
			return err
		}
		if err := mountVideos(r1); err != nil {
			_ = ln.Close() //nolint:errcheck // not served yet
			return err
		}
		ctx, stop := context.WithCancel(ctx)
		defer stop()
		if err := pageMCPStart(ctx, hub); err != nil {
			_ = ln.Close() //nolint:errcheck // not served yet
			return err
		}
		if err := broadcastChatStart(ctx, hub); err != nil {
			_ = ln.Close() //nolint:errcheck // not served yet
			return err
		}

		at := shownAddress()
		fmt.Printf("listening on http://%s using gin router\n", at)
		pageAt := at + pagePrefix()
		if gioPageFirst {
			fmt.Printf("  Gio window:  http://%s/\n", at)
		}
		fmt.Printf("  Go WASM:     http://%s/index.html\n", pageAt)
		if hasTinygo {
			fmt.Printf("  TinyGo WASM: http://%s/tinygo/index.html\n", at)
		}
		fmt.Printf("  Canvas only: http://%s%s\n", at, canvasURL)
		fmt.Printf("  Hybrid:      http://%s%s\n", at, hybridURL)
		if !gioPageFirst && (gioPageDir != "" || len(giowasm.WasmGz) > 0) {
			fmt.Printf("  Gio window:  http://%s%s\n", at, gioPageURL)
		}
		if streamSource != "" {
			fmt.Printf("  Stream:      http://%s%s\n", pageAt, streamURL)
		}
		for _, dir := range musicDirs {
			fmt.Printf("  Music:       on the Radio's FILE band, from %s\n", dir)
		}
		if videosDir != "" {
			fmt.Printf("  Videos:      and pictures, on the Video bay's HOST band, from %s\n", videosDir)
		}
		if shaderFile != "" {
			fmt.Printf("  Shader:      http://%s%s\n", pageAt, shaderURL())
		}
		if len(sceneFiles) > 0 {
			fmt.Printf("  Scene:       http://%s%s\n", pageAt, sceneURL())
			if streamSource != "" {
				fmt.Printf("  Both:        http://%s%s&%s\n", pageAt, streamURL, strings.TrimPrefix(sceneURL(), "/?"))
			}
		}
		defer broadcastStart(ctx, bc, ln)()
		if err := ServeUntilDone(ctx, ln, r1.Handler()); err != nil {
			return fmt.Errorf("serving: %w", err)
		}
		return nil
	},
}

// inlineOnly and fetchedFrom are the two halves of the same switch, so a page
// cannot end up with both a payload and a URL (the template would emit the
// megabytes and then ignore them) or with neither (it would have nothing to
// run). gzipBase64 is the expensive half and is not called at all when the
// page is going to fetch instead.
func inlineOnly(wasm []byte) htmpl.HTML {
	if !inlineWasm {
		return ""
	}
	return gzipBase64(wasm)
}

func fetchedFrom(url string) string {
	if inlineWasm {
		return ""
	}
	return url
}

// pageOffered is what this server has for the page c asks for, whichever
// build it runs.
func pageOffered(c *gin.Context) htmlTemplateData {
	return htmlTemplateData{
		HostConfig:   hostConfigJS(c.Request),
		AudioFeed:    pageAudioFeed(c.Request),
		WobbulateCtl: wobbulateCtlOffered() && trustedPageHost(c.Request),
		Routed:       routedUnasked(),
		Music:        musicOffered(c.Request),
		Videos:       videosOffered(c.Request),
		Relay:        ownFolderOffered(c.Request),
		PageLinks:    pageLinksOffered(c.Request),
		Title:        "Go",
		Debug:        debugMode,
	}
}

func serveInlineWasm(c *gin.Context, data htmlTemplateData) {
	html, err := renderTemplate(data)
	if err != nil {
		serveError(c, err.Error())
		return
	}
	c.Data(http.StatusOK, "text/html;charset=utf-8", html)
}

func serveError(c *gin.Context, msg string) {
	fmt.Println(msg)
	c.Data(http.StatusInternalServerError, "text/html;charset=utf-8",
		[]byte(fmt.Sprintf(`<!DOCTYPE html><html><head><meta charset="utf-8"><title>Error</title></head><body style='background-color: black; color: white;'><div>%s</div></body></html>`,
			strings.ReplaceAll(htmpl.HTMLEscapeString(msg), "\n", "<br>"))))
}

func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		if latency > time.Minute {
			latency = latency.Truncate(time.Second)
		}
		statusCode := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path
		fmt.Printf("[WASMSTUFF] | %s |%s %3d %s| %13v | %15s | %72s |%s %-7s %s %s\n",
			time.Now().Format("2006/01/02 - 15:04:05"), getBackgroundColor(statusCode), statusCode, resetColor(),
			latency, c.ClientIP(), c.Request.RemoteAddr, getMethodColor(method), method, resetColor(), path)
	}
}

func getBackgroundColor(statusCode int) string {
	switch {
	case statusCode >= http.StatusOK && statusCode < http.StatusMultipleChoices:
		return green
	case statusCode >= http.StatusMultipleChoices && statusCode < http.StatusBadRequest:
		return white
	case statusCode >= http.StatusBadRequest && statusCode < http.StatusInternalServerError:
		return yellow
	default:
		return red
	}
}

func getMethodColor(method string) string {
	switch method {
	case http.MethodGet:
		return blue
	case http.MethodPost:
		return cyan
	case http.MethodPut:
		return yellow
	case http.MethodDelete:
		return red
	case http.MethodPatch:
		return green
	case http.MethodHead:
		return magenta
	case http.MethodOptions:
		return white
	default:
		return reset
	}
}
func resetColor() string { return reset }

const (
	green   = "\033[97;42m"
	white   = "\033[90;47m"
	yellow  = "\033[90;43m"
	red     = "\033[97;41m"
	blue    = "\033[97;44m"
	magenta = "\033[97;45m"
	cyan    = "\033[97;46m"
	reset   = "\033[0m"
)

type htmlTemplateData struct {
	WasmExecJs    htmpl.JS
	WasmGzB64     htmpl.HTML // gzipped, then base64 — see wasmgz.go
	WasmURL       string     // fetched instead, when not inlined; see inlineOnly/fetchedFrom
	Title         string
	WasmSwitch    string // the Console's TinyGo switch's address, less go or tinygo; "" for none
	CanonicalPath string // see PageOptions.CanonicalPath — empty means the site root
	Debug         bool
	HostConfig    htmpl.JS
	AudioFeed     string // the transport the page should prefer ("wt", "ws" or none); see audio.go
	WobbulateCtl  bool   // the page may offer the FVF routing switch; see audio.go
	Routed        bool   // the routing is on, and the page has no switch to learn it by
	Music         bool   // --music is on, and the page may read it; see music.go
	Videos        bool   // --videos is on, and the page may read it; see videos.go
	Relay         bool   // the page may use the relay; see relay.go
	PageLinks     bool   // --page-links is on, and the page may use it; see pagelinks.go
	// Dual mode: embed BOTH runtimes, default to Go, switch via ?wasm=tinygo.
	Dual           bool
	GoWasmExecJs   htmpl.JS
	GoWasmGzB64    htmpl.HTML
	GoWasmURL      string
	TinyWasmExecJs htmpl.JS
	TinyWasmGzB64  htmpl.HTML
	TinyWasmURL    string
}
