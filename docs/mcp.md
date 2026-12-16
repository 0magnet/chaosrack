# MCP server

[← README](../README.md)

chaosrack serves the Model Context Protocol, so an AI agent such as Claude
Code can play the rack: list its models and controls, turn them, load a
permalink, look at the scene, read what it hears and sees, and record.

## Claude Code

    claude mcp add chaosrack -- chaosrack mcp

`chaosrack mcp` speaks MCP on its standard input and output and runs a rack
of its own with no window. It takes the native rack's flags, so it can
start on a shader, a camera or a set of controls, and send its picture out
with `--video-out` (not `-`, which is the MCP stream) or serve OSC at the
same time:

    claude mcp add chaosrack -- chaosrack mcp --recordings ~/chaosrack-takes --video-out pipewire

To have the agent play a rack you are watching, start that rack with
`--mcp` and attach to it:

    chaosrack gio start --mcp 7400
    claude mcp add chaosrack -- chaosrack mcp --attach 7400

`--mcp` serves MCP's streamable HTTP at `http://127.0.0.1:7400/mcp` while
the rack runs, from `chaosrack gio start`, `chaosrack tui` or `chaosrack
mcp` itself. An agent that speaks HTTP can use that address directly:

    claude mcp add --transport http chaosrack http://127.0.0.1:7400/mcp

## Playing a page tab

The agent can also play a page: a tab of chaosrack.magnetosphere.net paired
with this machine, or a tab of `chaosrack serve`'s own. The page offers its
rack to the server over the rack link, as it does for the panel, and the
server passes the agent's calls to it.

1. Start the server with pairing and an MCP port:

       chaosrack serve --audio --pair --mcp 7400

2. Open the pair link it prints (`https://chaosrack.magnetosphere.net/#pair=…`)
   and allow the site to reach this device when the browser asks. A tab of
   the server itself, `http://127.0.0.1:8080/`, is played the same way, with
   no pairing.

3. Add the server to Claude Code:

       claude mcp add --transport http chaosrack http://127.0.0.1:7400/mcp

   or, over standard input and output, without `--mcp` on the server:

       claude mcp add chaosrack -- chaosrack mcp --page

   `--page` alone means the server at `127.0.0.1:8080`; `--page=PORT`,
   host:port or a URL names another. `chaosrack mcp --attach 7400` reaches a
   server started with `--mcp` as well.

The tools are the same. With several tabs open, the newest plays (the one
opened or reloaded last), and an older one takes over when it closes. The
screenshot is the page's own picture, read back from its canvas when asked,
so it is what the GPU drew; a side over 2048 pixels is brought down with
the other, keeping the shape. `link_load` sets the page as the Presets module
recalls a view, without reloading the tab, and lists the keys the page does
not read as skipped. `recording_stop` ends the take in the page's Record
module and the tab downloads it, as clicking STOP does; nothing is written
on this machine. A tab of an older chaosrack answers the newer tools with
"reload it".

## Tools

| Tool | Takes | Does |
|---|---|---|
| `models_list` | | every model's name, label and group, in the catalog's order, and the one chosen |
| `model_set` | `model` | chooses any model `models_list` names, a Sprott system through its family's selector |
| `controls_list` | `filter` (optional) | each control's id, label, module, kind (dial, switch, select, text), range, step, options and value |
| `control_get` | `id` | one control's value |
| `control_set` | `id`, `value` | sets a control and says the value it took |
| `link_load` | `link` | sets the rack as a permalink says, and says which keys it took and which it skipped |
| `scene_screenshot` | `width`, `height` (optional) | a PNG of the scene, 960 by 540 unless given |
| `measures_read` | | the sound's level, bands and brightness, and the camera's brightness, motion and where it moved |
| `recording_start` | | starts a take, as the Record module's RECORD does |
| `recording_stop` | | ends the take and says where it went: a native rack writes a GIF, a tab downloads it |
| `notes_play` | `notes`, `tempo` (optional) | plays notes from now: each a `note`, `velocity`, `start_beats` or `start_ms`, `duration` (beats) or `duration_ms`, and `channel`, 10 for the Drums ([midi.md](midi.md)) |
| `notes_stop` | | stops the notes sent that have not sounded |
| `midi_play` | `data`, `name` (optional) | plays a Standard MIDI File, base64, in the Player from its start, and says how long it is |
| `midi_stop` | | stops the Player and the notes sent |
| `drum_hit` | `note`, `velocity` (optional) | strikes a General MIDI drum on the Drums |

The controls are the ones `--set`, `chaosrack ctl` and OSC reach by id
([osc.md](osc.md)). The measures are the ones OSC sends. The manual's
pages are resources, `chaosrack://manual/models` and the rest.

A native rack's screenshot is drawn by its CPU renderer, as `chaosrack tui` and
`chaosrack render` draw, so in the Gio window it can differ in detail from
what the GPU shows. `link_load` sets the controls a link carries and the
model's own parameters; what the native rack does not have, such as the
Mixer's pins and the Mod matrix's routes, is skipped and listed.

## Safety

Nothing is served unless asked for. `chaosrack mcp` talks only to the
program that started it. `--mcp` listens on loopback only: an address that
is not loopback is refused, and the SDK's DNS rebinding protection refuses
a request whose Host is not local. No tool takes a path. The only files the
tools write are takes, in `--recordings` (the working directory unless
given), and the rack's own PERSIST exports go there too. Anything else that
can reach the HTTP port can play the rack. Playing a tab, the tools write
nothing on this machine, and `chaosrack mcp --page` reaches the server's
rack link as the panel does, from this machine only unless the server was
started with `--rack-link-remote`.

## Tested

`go test ./pkg/rackmcp` starts a server on a rack, connects a client,
lists the tools, sets and reads a control, chooses a model, loads a link,
reads the measures, takes a screenshot and decodes the PNG, records a take
and reads a manual page. It sets and reads a control over HTTP through the
`--attach` proxy, and checks that `--mcp` takes loopback addresses only.
It plays notes, a MIDI file and a drum on the rack and hears them, and
sends the same to a fake page over the rack link.

The binary was also driven end to end over standard input: a rack started
by `chaosrack mcp --mcp 127.0.0.1:7499 --video-out pipewire:mcprack` chose
a model, recorded a 14 second take into `--recordings` and returned a
screenshot, while a second `chaosrack mcp --attach 7499` set and read a
control and chose another model through it. Claude Code itself was not
connected.

`go test ./pkg/rackmcp` also plays a fake page through a rack link hub, as
`serve --mcp` does: it chooses a model, sets a control, reads the
measures, loads a link, records, and takes screenshots at 320 by 180 and at
3840 by 2160, which comes back as 2048 by 1152. A page without the new
calls still sets controls and says "reload it" for the rest. The page's
side of the calls has js/wasm tests in pkg/attractor (rackplay_js_test.go).

A page tab was driven end to end on a Linux machine with an Intel GPU:
`chaosrack serve --mcp` and headless Brave (ANGLE on EGL, the real GPU)
on the server's own page, so served rather than paired, as the deployed
Pages build does not have the new calls until it is published. Over HTTP
with curl, an MCP client initialized, listed the tools, chose Lorenz, set
`camera-zoom` to 30, read the measures, took a 960 by 540 screenshot that
shows the zoomed Lorenz attractor, loaded
`https://chaosrack.magnetosphere.net/#thomas&z=-10&rot=20,30,0&bogus=1`
(model, z and rot applied, bogus skipped, the tab on Thomas at zoom -10),
and recorded a 3 second WEBM take, which the Record module logged; headless
Brave does not save downloads, so the file itself was not checked. `chaosrack
mcp --page=PORT` chose a model, read a control and took a screenshot over
standard input. A paired chaosrack.magnetosphere.net tab was not tested.
