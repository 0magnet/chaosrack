# OSC control

[← README](../README.md)

`--osc` serves the native rack's controls over Open Sound Control, so a
control surface (TouchOSC, Open Stage Control), a sequencer or a script can
turn its knobs, flip its switches and change the model, and follow what it
hears and sees. It is off unless asked for, and works wherever the native
rack runs: `chaosrack gio start`, `chaosrack tui`, `chaosrack mcp` and the
X11 window.

    chaosrack gio start --osc 9000
    chaosrack gio start --osc 0.0.0.0:9000 --osc-out 192.168.1.20:9001

A bare port, or `:port`, listens on loopback only. Name an address, such as
`0.0.0.0:9000`, to take messages from the LAN. OSC has no authentication,
so anyone who can reach the port can play the rack.

The page cannot do this: a browser tab cannot open a UDP socket. Run the
native rack for OSC.

## Addresses

Every address starts with `/chaosrack`. A control is reached by its id, the
same id `--set`, `chaosrack ctl` and the panel's Info pane use. Replies go
back to the address and port the message came from.

| Address | Arguments | What it does |
|---|---|---|
| `/chaosrack/<id>` | a value | sets the control |
| `/chaosrack/<id>` | none | replies `/chaosrack/<id> <value>` |
| `/chaosrack/<id>/norm` | 0 to 1 | a dial across its range, a selector across its options |
| `/chaosrack/<id>/toggle` | none | flips a switch |
| `/chaosrack/<id>/next`, `/prev` | none | a selector's next or last option, a dial one step |
| `/chaosrack/model` | a name, or none | chooses the model, or replies with it; `model/next`, `model/prev` and `model/norm` work too |
| `/chaosrack/get` | an id | replies as `/chaosrack/<id>` with no arguments does |
| `/chaosrack/models` | none | replies `/chaosrack/models` with every model's name, in the catalog's order |
| `/chaosrack/list` | optional text | replies `/chaosrack/control id label kind min max value` for each control whose id or module holds the text, then `/chaosrack/list/end count` |
| `/chaosrack/measures` | none | replies with each measure once (below) |
| `/chaosrack/follow`, `/unfollow` | none | starts or stops sending the sender the measures; on Linux a sender that has quit is dropped too |
| `/chaosrack/note` | note, velocity, seconds (optional, 0.5) | plays a note on the Keys ([midi.md](midi.md)) |
| `/chaosrack/drum` | note, velocity | strikes a General MIDI drum on the Drums |
| `/chaosrack/midi/play` | a blob, or none | plays a Standard MIDI File in the Player and replies `/chaosrack/midi/length` in seconds, or with none plays the one loaded |
| `/chaosrack/midi/stop` | none | stops the Player |

A value is a float, an int, a string or true/false. A switch takes 1 or 0,
true or false, or any number, on from 0.5. A selector takes its option's
text, or a number that is no option's text as the option's place, counting
from 0. `kind` in a list is `dial`, `switch`, `select` or `text`. Anything
that cannot be done replies `/chaosrack/error <address> <why>`. A bundle's
messages are carried out in order as it arrives; its time tag is not kept.

    oscsend localhost 9000 /chaosrack/camera-zoom/norm f 0.8
    oscsend localhost 9000 /chaosrack/model s aizawa
    oscsend localhost 9000 /chaosrack/auto-rotate/toggle

## Measures

`--osc-out HOST:PORT`, or `/chaosrack/follow` from a program, sends the
measures 30 times a second, one message each:

| Address | |
|---|---|
| `/chaosrack/sound/level`, `/left`, `/right` | RMS level of the rack's signal, 0 to 1 |
| `/chaosrack/sound/bass`, `/mid`, `/treble` | RMS level of the signal under 250 Hz, from 250 Hz to 2 kHz, and above, on the level's scale |
| `/chaosrack/sound/centroid` | spectral brightness, 0 to 1 |
| `/chaosrack/sound/band0` … `band7` | RMS level in each of the eight log-spaced bands from 30 Hz the Mod matrix's EQ weighs, on the level's scale |
| `/chaosrack/camera/brightness`, `/motion`, `/x`, `/y` | the camera's Mod sources, at rest with no camera |

The sound is measured on the newest 1024 samples of the rack's signal, so it
is the sound the Mixer's RACK rows make, the capture among them once it is
patched in. It is not smoothed; a receiver smooths as it likes.

## Tested

`go test ./pkg/rackosc` encodes and decodes messages and bundles (the
specification's own example among them), matches every address above
against a test rack, sets a knob over UDP and follows the measures, and
sets the real rack's zoom and model over UDP, and plays a note, a drum
and a MIDI file on it over UDP and hears them. A control surface app was not
tried.
