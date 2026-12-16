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

## Tools

| Tool | Takes | Does |
|---|---|---|
| `models_list` | | every model's name and label, and the one chosen |
| `model_set` | `model` | chooses the model |
| `controls_list` | `filter` (optional) | each control's id, label, module, kind (dial, switch, select, text), range, step, options and value |
| `control_get` | `id` | one control's value |
| `control_set` | `id`, `value` | sets a control and says the value it took |
| `link_load` | `link` | sets the rack as a permalink says, and says which keys it took and which it skipped |
| `scene_screenshot` | `width`, `height` (optional) | a PNG of the scene, 960 by 540 unless given |
| `measures_read` | | the sound's level, bands and brightness, and the camera's brightness, motion and where it moved |
| `recording_start` | | starts a take, as the Record module's RECORD does |
| `recording_stop` | | ends the take, writes it as a GIF and says the file |

The controls are the ones `--set`, `chaosrack ctl` and OSC reach by id
([osc.md](osc.md)). The measures are the ones OSC sends. The manual's
pages are resources, `chaosrack://manual/models` and the rest.

A screenshot is drawn by the rack's CPU renderer, as `chaosrack tui` and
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
can reach the HTTP port can play the rack.

## Tested

`go test ./pkg/rackmcp` starts a server on a rack, connects a client,
lists the tools, sets and reads a control, chooses a model, loads a link,
reads the measures, takes a screenshot and decodes the PNG, records a take
and reads a manual page. It sets and reads a control over HTTP through the
`--attach` proxy, and checks that `--mcp` takes loopback addresses only.

The binary was also driven end to end over standard input: a rack started
by `chaosrack mcp --mcp 127.0.0.1:7499 --video-out pipewire:mcprack` chose
a model, recorded a 14 second take into `--recordings` and returned a
screenshot, while a second `chaosrack mcp --attach 7499` set and read a
control and chose another model through it. Claude Code itself was not
connected.
