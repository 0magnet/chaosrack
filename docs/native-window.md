# The native window

[← README](../README.md)

`chaosrack x11 start` and `chaosrack gio start` open the rack in a native
window. Each window is a terminal running
[websh](https://github.com/0magnet/websh) in the process, the shell the page
runs, and its first tab starts the rack. It runs the same engine as the
page, plays through PulseAudio or PipeWire, and lays out every module's
knobs, switches and Mixer pins with the 3D view above them.

## Using it

Turn a knob by dragging round it (Shift for fine), use the wheel or the arrows to step it, over
its fine cap a tenth of a step and over its display too, click a name round a selector to
choose it or its display for the list of all of them, click a number to type it, click a legend for the
next control in its cell and Ctrl+click to reset it, or point at a knob and
press Enter to type its value. The letter rows play
the Keys as on the page (Z and Q are C), Alt+M hides the 3D view, +/- zoom,
and the arrows, wheel or a drag on empty space scroll. Ctrl+C or Alt+Q stops
the rack and its sound and brings the prompt back, as Ctrl+C does in the
page. At the prompt `chaosrack gio start` (or `x11 start`) runs the rack in
that tab again and `chaosrack tui` runs the text panel there.
The Radio's stations and the Video's TV play through
[ffmpeg](https://ffmpeg.org), which has to be installed, as the package `ffmpeg` of
most systems. Without it their status lines say so
([audio.md](audio.md#the-native-rack)).

`--frame-stats` prints the frame statistics as one JSON line when the rack
stops. Closing the window while the rack runs asks first. `x11 term` and
`gio term` open the window at the prompt instead.

The rack draws on the CPU into the tab through progterm's
[TabSurface](https://github.com/0magnet/progterm#drawing-on-a-tab-gltermtabsurface),
and the window uploads only the cells that changed.

`chaosrack x11` is pure Go: it speaks the X protocol itself, needs no cgo
and is in the release binaries. It needs `$DISPLAY` (an X server or
XWayland).

`chaosrack gio` is the same window in [Gio](https://github.com/0magnet/gio),
which also runs on Wayland and Android and draws the model on the GPU. Gio
needs cgo, so its code under [`gio/`](../gio) builds only with the `gio` build
tag, and the default `chaosrack` binary stays pure Go. The build with the
tag needs a C compiler and the Gio libraries for X11 or Wayland, and is the
default build plus the `gio` command. Its panel has the page's bar, with the
magnifying glass that [finds a control](controls.md#finding-a-control). The X11
window has no such bar.
[gio-port.md](gio-port.md) lists what the page has that the
window does not yet. A turning model is drawn 30 times a second. The panel is
drawn only where it changed, and with Pause on a plain line model is not drawn
again until something moves it.

```
go install -tags gio github.com/0magnet/chaosrack@main
chaosrack gio start
go run -tags gio . gio start    # from a checkout
```

## In a browser

The same window also runs in a browser tab:
[chaosrack.magnetosphere.net/gio/](https://chaosrack.magnetosphere.net/gio/),
or your own with `chaosrack gio serve`, which takes the flags of `chaosrack
serve` and has the standard page at /go/. The program needs the window's wasm
in it, which `make gio-wasm-embed` before the build puts there and the
releases have ([gio-wasm.md](gio-wasm.md)).
