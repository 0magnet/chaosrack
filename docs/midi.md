# MIDI files, the Player and the Drums

[← README](../README.md)

The rack plays Standard MIDI Files and lets an AI agent play notes, on the
page and natively alike. Channel 10 plays the Drums, every other channel the
Keys. The notes light the keyboard and the pads, and the sound reaches the
Mixer, the visuals and the measures as any other module's does.

## The Player

The Player module leads the bay after the Matrix, in the generators.

- **Play** starts the file from where it is and pauses it. **Loop** plays it
  again from the start when it ends.
- **Rate** is the tempo as a percentage of the file's own, 25 to 400.
- **POS** shows where the file is, as minutes and seconds.
- **Stop** stops it and puts it back at the start.
- **Load**, on the page, opens a file picker, and dropping a `.mid` file anywhere
  on the page loads and plays it too. The native rack loads with `--midi`.

Natively, `--midi FILE` loads a file and plays it as the rack starts:

    chaosrack gio start --midi song.mid
    chaosrack tui --midi song.mid

A file of 1024 bytes or less is carried in the page's permalink, under the
key `midi`, so a link plays it. A larger one is not, and a link to it opens
with the Player empty.

Formats 0 and 1 are read, with ticks a quarter note or SMPTE frames, tempo
changes, running status and the sustain pedal (CC 64). Program changes are
read and kept but do not change the sound: the Keys have one voice. There is
no channel mute or solo.

## Timing

The notes are started on the audio clock, never on a timer's beat. The page
looks 0.15 seconds ahead on the AudioContext's clock every 25 milliseconds
and starts each note at its own time. The native rack places each note at
its sample in the buffer it renders.

## The Drums

The Drums module follows the Player. Its pads play General MIDI's drum map:

| Note | Drum | Note | Drum |
|---|---|---|---|
| 35, 36 | kick | 49, 57 | crash |
| 37 | side stick | 51, 59 | ride |
| 38, 40 | snare | 53 | ride bell |
| 39 | clap | 52 | china |
| 42 | closed hat | 55 | splash |
| 44 | pedal hat | 54 | tambourine |
| 46 | open hat | 56 | cowbell |
| 41 43 45 47 48 50 | toms, low to high | | |

Notes 60 to 70, 75 to 77, 80 and 81 play bongos, congas, timbales, agogo,
cabasa, maracas, claves, wood blocks and triangle from the same voices. A
pad struck nearer its top plays louder. A closed or pedal hat cuts off an open
one.

The knobs are LVL, the level, and for each of the five groups (kick, snare,
tom, hat, cymbal) a tune in semitones and a decay. The Drums reach the
speakers through the Mixer's DR column, beside the Matrix's drums, so their
pan and output are the Mixer's, as the Keys' are.

Both front ends play the same samples: pkg/drumkit renders each drum once,
and the page plays that render from an AudioBuffer.

## The numeric keypad

On the page, the numeric keypad plays the Drums, by the key's position,
so Num Lock does not matter. The letter rows stay the piano's. A key
typed in a text field plays nothing.

| Key | Drum | Key | Drum |
|---|---|---|---|
| 0 | kick | . | kick 2 |
| 1 | snare | 2 | snare 2 |
| 3 | side stick | * | clap |
| 4 | closed hat | 5 | pedal hat |
| 6 | open hat | + | crash |
| 7 8 9 / | toms, low to high | − | ride |
| Enter | crash 2 | | |

The map is one table, `drumkit.Keypad`. The native rack does not read the
keypad yet: its key events do not tell a keypad digit from the top row's.

## Hardware MIDI

A MIDI keyboard or pad controller on channel 10 plays the Drums. Every other
channel plays the Keys, as hard as each note is struck, with the sustain pedal
(CC 64). On the page the MIDI switch turns it on, and a program change hops to
a flow.

## The Looper from a pedal or pads

Controller numbers press the Looper's buttons, on the page. A value of 64 or
more is a press.

| CC | Button |
|---|---|
| 67 (soft pedal), 80 | LOOP |
| 81 | UNDO |
| 82 | STOP |
| 83 | CLEAR |

An agent presses them with `control_set` on `loop-rec`, `loop-undo`,
`loop-stop` and `loop-clear` at 1. They spring back to 0.

## Agents and OSC

Over MCP ([mcp.md](mcp.md)), on a native rack or a page tab:

    notes_play  {"tempo": 120, "notes": [
                  {"note": 60, "velocity": 100, "start_beats": 0, "duration": 1},
                  {"note": 64, "start_beats": 0, "duration": 1},
                  {"note": 36, "start_beats": 0, "channel": 10},
                  {"note": 42, "start_ms": 250, "duration_ms": 100, "channel": 10}]}
    midi_play   {"data": "<the .mid file, base64>"}
    midi_stop   {}
    drum_hit    {"note": 38, "velocity": 120}
    notes_stop  {}

The channel counts from 1, so 10 is the Drums. A start is in beats at the
tempo or in milliseconds, and so is a duration. Notes sent replace the
notes sent before that have not sounded yet. `midi_play` takes the file's
bytes, never a path or a URL.

Over OSC ([osc.md](osc.md)), natively:

    oscsend localhost 9000 /chaosrack/note iif 60 100 0.5
    oscsend localhost 9000 /chaosrack/drum ii 38 120
    oscsend localhost 9000 /chaosrack/midi/stop

## Tested

`go test ./pkg/smf` parses a hand-made file byte by byte, SMPTE timing,
running status, the sustain pedal and broken files, encodes and parses again,
and fuzzes the parser. The two files in `pkg/smf/testdata` were written for
these tests by the test itself (`go test ./pkg/smf -update`), not taken from
anywhere. `go test ./pkg/notesched` checks the transport's timing, loop,
rate and seek. `go test ./pkg/drumkit` checks that every drum sounds and
dies away.

`go test ./pkg/rackhost` plays `kick-onsets.mid` through the native rack and
finds each of its eight kicks on its sample. Set `CHAOSRACK_MIDI_WAV` to a
path to keep that render as a WAV. The page's keypad has js/wasm tests in
pkg/attractor. The MCP tools have tests on a native rack and on a fake page
over the rack link in pkg/rackmcp, and OSC in pkg/rackosc.
