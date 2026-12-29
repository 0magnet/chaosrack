# chaosrack's Gio window in a browser

`chaosrack gio` built for js/wasm is the native window in a browser tab. Gio
draws it on a WebGL canvas (Gio's js backend), progterm's terminal (gioterm)
runs websh, and the first tab runs `chaosrack gio start` as the page loads:
the rack takes the tab over, as it does natively, with every module in its
bay, the model in the pane above and the knobs turning on a drag. Ctrl+C
stops the rack and the prompt comes back, where `chaosrack gio start` runs it
again and `chaosrack tui` runs the text panel. The rack is heard through Web
Audio.

It is not the page (`make wasm`, pkg/attractor). That one draws the panel in
the DOM. This one is the window, the same code as `chaosrack gio start` on a
desktop.

The site serves it at <https://chaosrack.magnetosphere.net/gio/>.

## Build and serve

The Gio build of chaosrack ([native-window.md](native-window.md)) carries this
one, as the default build carries its page:

```bash
make gio-wasm-embed                             # the wasm, into assets/giowasm
go build -tags gio .                            # takes it in
./chaosrack gio serve                           # the window at /, the page at /go/
```

`chaosrack gio serve` is `chaosrack serve` with the window first, and has all
of its flags. `chaosrack serve` of the same program has the page first and the
window at /gio/. The Gio builds of the releases carry the wasm. One made with
`go install -tags gio` does not, and says so at /.

The default build does not carry it, for its size. Any build serves it from a
folder:

```bash
make gio-wasm                                   # into build/gio-wasm
make gio-wasm GIOWASM=/some/dir                 # anywhere else
chaosrack serve --gio-page build/gio-wasm       # at /gio/
```

Without the folder /gio/ says how to make one. A folder built again is served
at the next load.

Any static file server works too. The directory holds `index.html`,
`wasm_exec.js` from the Go toolchain that built the module, and
`chaosrack-gio.wasm` (64 MB, 16 MB compressed). Serve it from `localhost` or
over https. The AudioWorklet that plays the rack needs a secure context.

## How it runs

A browser has no ptys. Each tab runs websh in the page's own process on a
`glterm.TabStream` (progterm's `glterm.StartStream`), and `tabshell` does what
a pty's line discipline would: echo, line editing, raw mode for full screen
programs, and Ctrl+C ending the running command. Its files are in memory and
go with the page.

`chaosrack gio start` runs the same command as natively, with its rack
drawn by `rackInTab` (gio/chaosrack-gio/main_js.go): `rackhost` runs the rack,
`rackcanvas` draws it on the tab's `TabSurface`, and `hostaudio`'s js Player
plays `Fill` through an AudioWorklet. The samples are made on a timer 400 ms
ahead of the audio clock and posted to the worklet. The audio context starts
on the first key or click, as browsers require.

`window.chaosrackSpeaker` shows the audio context and how many frames were
sent, played and missed, for a look from the console.

## What works

- The websh prompt, line editing, history, and websh's own commands.
- `chaosrack gio start` taking the tab over, knobs on a drag, the wheel and
  keys scrolling, the Keys module playing notes.
- Sound, once a module is heard.
- Ctrl+C ending the rack and bringing the prompt back, and running it again.
- Tabs (the `+` in the strip), copy and paste with Ctrl+Shift+C and
  Ctrl+Shift+V.

## Limits

- Everything runs on the page's one thread. The rack, its sound and Gio's
  drawing share it, so the frame rate is lower than natively and a slow frame
  can be heard as a gap. Go gives the thread back to the browser only when
  every goroutine waits, so the rack's loops call `eventloop.Yield` once a
  turn; a new loop that runs on a ticker should too, or the page can freeze.
- Browser shortcuts come first. Ctrl+W, Ctrl+T, Ctrl+N and Ctrl+Shift+W act
  on the browser and never reach the window, so close tabs with their x.
- There is no capture of the machine's sound (the Mixer's CAP pins), as there
  is natively.
- Paste asks the browser for the clipboard, which may prompt for permission.
