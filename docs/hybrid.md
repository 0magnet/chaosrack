# The hybrid page

The hybrid page is the page at / with its panel drawn on canvases. The sound
engine, the models, the links, the presets, the desk and everything else are the
page's own. Only what paints the panel is another program: the painter of the
[canvas-only rack](canvas-only.md).

It is an experiment. On a laptop it draws fewer frames than the page at /, about
half as many while a knob turns, because the browser lays the panel's elements out
as well as showing the canvases. It has not been measured on a real tablet.

## Open it

- On the website: https://chaosrack.magnetosphere.net/hybrid/
- From your own machine: `chaosrack serve`, then http://127.0.0.1:8080/hybrid/

A link made on one works on the other. Change the path and keep what follows the
`#`. Presets and settings are shared too, as both pages are of one origin.

## How it works

The panel's elements stay where they are, laid out and unseen, at opacity 0.
A browser paints nothing of such a layer. Under them are canvases with a picture
of the panel, painted in Go. So a finger, the mouse, the keyboard, a file picker
or a screen reader meets the same elements as on /, and the browser scrolls them
itself.

| Part | Where |
|---|---|
| Reads what the panel's elements look like, and what changed since | pkg/rackpic (`PaintScript`) |
| Paints any rectangle of that picture | pkg/rackcanvas sheet.go |
| Keeps the painted tiles under the panel, and copies the screens | pkg/attractor panelcanvas.js, panelcanvas_js.go |
| The lists | pkg/rackcanvas optionsheet.go, pkg/attractor panellistopen_js.go, panellist_js.go |
| The caret of a field being typed in | pkg/attractor panelcaret.js |

- The panel is painted in tiles of 512 by 256 of the screen's pixels. Those in
  view come first and a few round them after. Only what changed is painted again.
- A screen (the monitor, a scope, the Video bay's face) is a hole in the picture.
  The page's own canvas for it is copied under the hole every frame while it shows,
  and over the Video bay's what is on: a video, the camera or a test pattern.
- A change is seen by the attributes the panel's stylesheet asks for. A new one has
  to be added to `WATCHED` in pkg/rackpic/collect.js, or a test fails.
- While two fingers size the panel its tiles are stretched. It is painted at the
  new size once the size has held for 160 ms.
- A press on a selector opens the canvas-only rack's list, and so do Enter, Space
  and Alt with an arrow on one that has the keyboard.
- Nothing on the panel eases from one look to another, as its picture is read
  once, when it changes.

These stay elements that are seen: the bar over the panel, the terminal and the
desk, the browser's color picker and its file pickers.

## Build it

It is the `hybrid` build tag and the command `cmd/chaosrack-hybrid`, so the page
at / does not carry the painter.

```bash
make hybrid-wasm                          # into assets/hybridwasm
go build . && ./chaosrack serve           # that binary carries it at /hybrid/
```

A `chaosrack` binary without it downloads it the first time /hybrid/ is opened,
as it does /canvas/. CI publishes it on the `wasm` release as
`chaosrack-hybrid-COMMIT.tar.gz` and `chaosrack-hybrid.tar.gz`, the newest.

## Check it

`chaosrack uitool touches --touches-pages /hybrid/ --serve ./chaosrack` puts a
tablet's fingers on it: a chord, slides over the keys, knobs, lists, scrolling
and pinching, and that a held key is painted held.
`chaosrackPanelStats()` in the browser's console tells how much was painted and
how long it took.

`chaosrack uitool panelsame --serve ./chaosrack` compares what the canvases show
with what the browser would show, module by module, in the same page: as it comes
up, with a test pattern and a song on, after a link, with each module's controls
moved by a program, and without power. It also asks the painter what changed that
nothing told it of (`chaosrackPanelUnseen()`). Add `--drags-out DIR` to keep the
pictures of what differs.
