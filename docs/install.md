# Install and run

[← README](../README.md)

There is no build step to use it, and [one command](#everything-in-one-program-from-a-checkout)
builds all of it from a checkout. The release binaries carry the page, and one made with
`go install` downloads it from this repository's GitHub release the first time
it serves. The page also runs with no server at all: see
[SERVERLESS.md](../SERVERLESS.md).

## Prebuilt binaries

They are in the
[rolling release](https://github.com/0magnet/chaosrack/releases/latest).
`chaosrack-<os>-<arch>` is the pure Go build, and `chaosrack-gio-<os>-<arch>`
(Linux and macOS) is built with the `gio` tag, which adds the
[Gio window](native-window.md). The macOS gio builds are untested.

`chaosrack-android.apk` is the Android app (arm64, arm and x86_64, Android
8 and newer): the same window with `chaosrack gio start` running in its
first tab, playing through AAudio. Back or Volume Down+C stops the rack and
brings the prompt back, and `chaosrack gio start` runs it again. Build it with
`make android-apk` (needs the Android SDK and NDK).

## With Go

```
go install github.com/0magnet/chaosrack@main
chaosrack serve            # serve the rack at http://127.0.0.1:8080/
chaosrack serve --audio    # also stream this machine's audio to the page
chaosrack tui              # the rack's text panel in this terminal
chaosrack x11 start        # the rack in a native window on X11
```

Or without installing: `go run github.com/0magnet/chaosrack@main serve --audio`.
`chaosrack` with no command prints its help.

## The pages it serves

| address | |
|---|---|
| [127.0.0.1:8080/](http://127.0.0.1:8080/) | the rack, built with Go |
| [127.0.0.1:8080/tinygo/](http://127.0.0.1:8080/tinygo/) | the same, built with TinyGo |
| [127.0.0.1:8080/canvas/](http://127.0.0.1:8080/canvas/) | the rack drawn on a single canvas ([canvas-only.md](canvas-only.md)). Its wasm is downloaded only when that page is opened |
| [127.0.0.1:8080/hybrid/](http://127.0.0.1:8080/hybrid/) | the rack with its panel drawn on canvases ([hybrid.md](hybrid.md)). Its wasm is downloaded only when that page is opened |

`--audio` records the default PulseAudio/PipeWire monitor, which is whatever
this machine is playing, and the page connects to it by itself. Without it the
page uses the microphone or the built-in generators.
[audio.md](audio.md) lists every source of sound.

## Flags and commands

| `serve` flag | |
|---|---|
| `--audio` | stream system audio to the page (`--audio-source default` for the input instead of the monitor) |
| `--audio-all` | put the page's own sound in what it is sent too, as before December 2026: `--audio` leaves it out where the sound server is PulseAudio or PipeWire ([why](audio.md#the-pages-own-sound)) |
| `--audio-latency` | how much sound is sent at a time, in seconds; 512 samples at 48 kHz (0.011) unless given. Shorter makes the sound server run every program in shorter pieces, which can crackle |
| `-p`, `--port` | port, default 8080 |
| `-b`, `--bind` | address, default 127.0.0.1; `0.0.0.0` serves the LAN by [pairing](remote-access.md#from-another-machine-pairing) |
| `--pair` | on loopback: pair the public page in a browser on this machine, so it gets this server's audio ([how](remote-access.md#on-this-machine-the-public-page-this-servers-audio)) |
| `--shell`, `--fs` | a real shell and filesystem in the page's desk, see [Remote access](remote-access.md) |
| `--wobbulate` | route system audio through the [FVF wobbulator](fvf.md) |

`chaosrack stream` takes the same flags, and broadcasts the page to Twitch or
another RTMP server, with chat controls: [stream.md](stream.md).

Other commands, which also run in the page's own terminal:

| command | |
|---|---|
| `chaosrack tui` | the rack's text panel in this terminal |
| `chaosrack ctl [id[=value] …]` | list, read or set any control of a running page |
| `chaosrack mem [--watch 10s]` | what a running page's memory goes on: the wasm heap and module, the JavaScript heap, elements, canvases, and the JS values Go holds; from a host (`--attach`), also the tab's footprint as Brave counts it and what it is made of. `--watch` prints rates over time; a page opened with `?diag` also counts calls by name |
| `chaosrack render --model lorenz -o lorenz.png` | draw a model to PNG, SVG or GIF without a browser, or a video with sound (`--audio-file song.flac -o song.mp4`) |
| `chaosrack models` · `chaosrack manual` · `chaosrack rack` | list models · read the manual · draw the bays as text |
| `chaosrack stlgen` | write the rack and the models as STL |

## Everything in one program, from a checkout

One command builds all the frontends of the checkout and puts them in a single program,
so that nothing you test is from another commit:

```
git clone https://github.com/0magnet/chaosrack
cd chaosrack
make full        # build/chaosrack, from the files as they are here
make latest      # the same, after git pull
```

| then run | and see |
|---|---|
| `build/chaosrack serve --audio` | the page at [/](http://127.0.0.1:8080/), the canvas-only one at [/canvas/](http://127.0.0.1:8080/canvas/), the hybrid one at [/hybrid/](http://127.0.0.1:8080/hybrid/) and the Gio window in a browser at [/gio/](http://127.0.0.1:8080/gio/) |
| `build/chaosrack gio start` | the Gio window on the desktop |
| `build/chaosrack x11 start` | the X11 window |
| `build/chaosrack tui` | the text panel in the terminal |

`-p 8081` serves on another port while something else has 8080. Reload a page that was
open before. Only `/tinygo/` is not compiled here: `serve` downloads the published one
where there is a network, and has none of it without.

It needs what the Gio window alone does, a C compiler and
[Gio's libraries](https://gioui.org/doc/install/linux). For that window with no pages in
it:

```
go build -tags gio -o chaosrack-gio .      # in a checkout
go install -tags gio github.com/0magnet/chaosrack@main
```

## Compile the page yourself

Compile the program, then the page, and serve the page from your disk. Nothing
is downloaded from GitHub's releases for it:

```
go install github.com/0magnet/chaosrack@main
GOENV=off GOBIN= GOOS=js GOARCH=wasm go install github.com/0magnet/chaosrack@main
chaosrack serve --wasm "$(go env GOPATH)/bin/js_wasm/chaosrack"
```

`GOENV=off GOBIN=` is there because go refuses to install for another platform
while GOBIN is set. It turns GOBIN off for that one command, whether it was set
in the shell or with `go env -w`. (It also leaves out anything else set with
`go env -w`, such as a GOPROXY.)

`serve` first logs which page it serves: built in, downloaded, or your file with
the Go release and commit it was compiled from. It reads the file once, so
restart it after compiling again. From a checkout, `go build` works too:

```
GOOS=js GOARCH=wasm go build -o page.wasm .
go run . serve --wasm page.wasm
```

The page needs the `wasm_exec.js` of the Go that compiled it. `serve` finds it in
that Go on this machine. If that Go is not there it warns and uses the one it
carries, and if that one lacks a function the page needs it refuses to start
and says so. It also warns when the page and the program are of different
commits.

With `--wasm` these are missing unless you add them:

- The TinyGo build (`/tinygo/` and the page's TinyGo switch). `--wasm` takes
  only files compiled by Go.
- The meters worker. The page then does the analyzers' work itself, and the
  readouts are the same. To have it, compile it with
  `GOENV=off GOBIN= GOOS=js GOARCH=wasm go install github.com/0magnet/chaosrack/cmd/wasmmeters@main`
  and add `--wasm "$(go env GOPATH)/bin/js_wasm/wasmmeters"`.
- `/canvas/`. Compile it with
  `GOENV=off GOBIN= GOOS=js GOARCH=wasm go install -tags canvasonly github.com/0magnet/chaosrack/cmd/chaosrack-canvas@main`
  and add `--wasm "$(go env GOPATH)/bin/js_wasm/chaosrack-canvas"`.
- `/hybrid/`. Compile it with
  `GOENV=off GOBIN= GOOS=js GOARCH=wasm go install -tags hybrid github.com/0magnet/chaosrack/cmd/chaosrack-hybrid@main`
  and add `--wasm "$(go env GOPATH)/bin/js_wasm/chaosrack-hybrid"`.

`chaosrack scene export` needs the standalone scene player, which `go install`
does not include either. Run `make sceneplayer` and `go install .` in a checkout
for that.

## `--audio` on Windows and macOS

**Untested.** Both captures were written on Linux and have not yet run on a
real Windows or Mac machine. Please report what happens.

On **Windows** `--audio` records what the default output plays through WASAPI
loopback, and `--audio-source default` records the default input. It is pure
Go, so every Windows build has it. The code was cross-compiled for amd64 and
arm64 and ran under Wine 11 on Linux, where both sources opened and delivered
samples. It has not run on Windows itself. Recording the input needs
Settings > Privacy & security > Microphone to let desktop apps use it.

On **macOS** `--audio` records the system audio through ScreenCaptureKit, which
needs macOS 13 or later. `--audio-source default` records the default input
through an AudioQueue. This needs cgo, so only the `chaosrack-gio-darwin-*`
release builds have it. The plain `chaosrack-darwin-*` builds report that they
were built without it. Two permissions apply to the terminal app that runs
chaosrack. **Screen Recording** is needed for `--audio`, and **Microphone** for
`--audio-source default`. Both are in System Settings > Privacy & Security. If
either is missing, quit and reopen the terminal after allowing it. Without the
Microphone permission the input records silence rather than failing. The
Objective-C code has never been run on a Mac.

On both, the device's own format (usually 48 kHz float stereo) is converted to
the page's rate and channels in Go. Source IDs (`--audio-source <id>`) are
PulseAudio only.

To try it, run `chaosrack serve --audio`, open the page, and play something.
The terminal should print a line starting `audiocap: capturing`, and the page
should react to the sound.

## The live demo with this machine's audio

The page at [chaosrack.magnetosphere.net](https://chaosrack.magnetosphere.net/)
can take its audio and rack link from a server on your own machine, so you
don't need to open a page that server serves itself:

1. Run `chaosrack serve --audio --pair`. It prints a link to the live demo:
   `https://chaosrack.magnetosphere.net/#…&pair=…&wt=127.0.0.1:8080`.
2. Open that link once, in the browser you'll use.
3. Allow the browser's prompt to let the site reach "other apps and services
   on this device" (Local Network Access). Until it's allowed, the page waits
   and its console says why.

That browser is now paired: plain visits to the demo reconnect by themselves,
even after the server restarts. Each run prints a new link, which only a
browser that hasn't paired yet needs. The paired browsers are listed in
`~/.config/chaosrack/paired-tabs`; delete a line to unpair one.

For a browser on another machine, run `chaosrack serve --bind 0.0.0.0 --audio`
and open the link it prints there. WebTransport doesn't go through a proxy, so
if that browser uses one, add this machine's address to its bypass list.
Details, and the threat model: [remote-access.md](remote-access.md).

