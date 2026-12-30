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

When the rack `--attach` or `--page` plays is restarted, it is looked for
again, after a second and then less often, up to every 30 s. Until it is
back, every tool answers that the rack is not connected.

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
not read as skipped. Like opening the link, it puts every control the link
does not carry back to its default, the Mixer's pins and the Keys among them,
and lists those as reset; `merge` keeps them. `recording_stop` ends the take in the page's Record
module and the tab downloads it, as clicking STOP does; nothing is written
on this machine. A tab of an older chaosrack answers the newer tools with
"reload it".

## Tools

| Tool | Takes | Does |
|---|---|---|
| `models_list` | | every model's name, label and group, in the catalog's order, and the one chosen |
| `model_set` | `model` | chooses any model `models_list` names, a Sprott system through its family's selector |
| `controls_list` | `filter`, `all` (optional) | the controls whose id, label or module holds `filter`, or whose model is named by it; each control's id, label, module, kind (dial, switch, select, text), range, step, options and value, a dial's to its step; of the model bank only the chosen model's parameters (and the Shader's while it is behind or the skin) unless `all` |
| `control_get` | `id` | one control's value |
| `control_set` | `id`, `value` | sets a control and says the value it took; setting the value it holds does nothing. `lissajou-keys` 1 has the Lissajous model draw the chord the Keys sound (ljk=1 in a link) |
| `link_load` | `link`, `merge` | sets the rack as a permalink says, every other control back to its default as opening the link does, or with `merge` only the link's keys; says which keys it took, which it skipped and which controls it reset |
| `scene_screenshot` | `width`, `height` (optional) | a PNG of the scene, 960 by 540 unless given. A page that has not drawn for over half a second (a hidden tab or a background window) adds a note that the picture is its last frame and how old it is |
| `caption_set` | `text`, `seconds`, `position`, `size` (all but text optional) | shows narration over the scene in large plain letters on a soft dark band, at the bottom, top or middle, then fades it out when `seconds` is up (it stays until the next caption when not given). Empty text clears it. `scene_screenshot` shows it, and so do a native rack's recordings |
| `chat_read` | `since`, `limit` (optional) | on `chaosrack stream --twitch-chat`: the stream's recent chat, each chat command and what came of it, the open votes, the last change chat made and the controls chat may move ([stream.md](stream.md)). Pass the answer's `seq` as `since` for only what is new |
| `measures_read` | | the sound's level, bass, mid, treble and eight bands, each an RMS level 0 to 1 on the samples' scale (a sine of amplitude A reads A/√2 in its band), and its centroid, 0 to 1; the camera's brightness, motion and where it moved, and the recent frames' mean and longest time and the vsyncs they missed (`frame/ms_mean`, `frame/ms_max`, `frame/dropped`) |
| `recording_start` | | starts a take, as the Record module's RECORD does |
| `recording_stop` | | ends the take and says where it went: a native rack writes a file, a tab downloads it |
| `notes_play` | `notes`, `tempo` (optional) | plays notes from now: each a `note`, `velocity`, `start_beats` or `start_ms`, `duration` (beats) or `duration_ms`, and `channel`, 10 for the Drums ([midi.md](midi.md)) |
| `notes_stop` | | stops the notes sent that have not sounded |
| `midi_play` | one of `data`, `path` or `url`, and `name` (optional) | plays a Standard MIDI File of up to 1 MiB in the Player from its start, and says how long it is. `data` is the file in base64, `path` a file on the machine the MCP server runs on, and `url` an http or https address |
| `midi_stop` | | stops the Player and the notes sent |
| `drum_hit` | `note`, `velocity` (optional) | strikes a General MIDI drum on the Drums |
| `perform_observe` | `notes` or `midi`, `controls`, `duration_ms`, `frames`, `width`, `height`, `tempo`, `fit`, `detail`, `source` | plays a passage and watches and hears it: a filmstrip PNG, a spectrogram PNG and a JSON report with a critic (below), and `stale` when the page was not drawing as a frame was taken |
| `listen` | `duration_ms`, `notes` or `midi` (optional), `detail`, `source` | hears the rack for a while, playing the notes if given, and reports what it heard as perform_observe does, with the spectrogram and no frames |
| `audio_capture` | as `listen`, and `stereo`, `source` | the sound itself as a 16-bit WAV in an embedded resource, kept in `--recordings` too when given |
| `latency_probe` | `seconds`, `keep` (optional) | plays the pulse on Gen 1 and says how many ms each display (the scopes, takens, stereo, polar, xy) trails the sound heard, and the frame times; page only |
| `smoothness_probe` | `seconds`, `detail` (optional) | records every frame for a while with what happened between frames (a model switch, a scene layer's change, a control set, a shader loaded or compiled), and says which frames stuttered and what came before them |
| `slow_motion` | `notes` or `midi`, `controls`, `duration_ms`, `frames`, `width`, `height`, `tempo`, `detail`, and natively `link`, `model`, `set`, `routes`, `seed`, `fps`, `settle_ms` | looks at every frame of up to 6 seconds: a contact sheet PNG of the most telling ones, a critic that names a view that zoomed by itself, a jump, a blank or white picture, a flicker, missed or repeated frames and a picture late to its sound, and a row of numbers for every frame |
| `picture_measures` | `width`, `height` (optional) | measures the scene now: how much is lit, how much it changes, its colors, where it sits and how detailed it is |
| `render_passage` | a passage, `seed`, `link`, `model`, `set`, `routes` | draws a passage offline on a rack of its own, the same each time for the same seed; native only |
| `compare_passages` | `variants`: 2 or 3 passages | renders each and puts them in one filmstrip and one spectrogram, row by row; native only |
| `reactions_read` | `since` (optional) | what the person watching pressed on the reaction strip, on the audio clock |
| `scene_write` | `name`, `source` | checks and builds a scene from Go source, plays a second of it, and keeps it; says what is wrong by line |
| `scene_run` | `name` | plays a kept scene |
| `scene_set` | `names`, `each`, `crossfade`, `transition` (all but names optional) | plays kept scenes one after another as a live set in a page, each crossfading into the next, round and round ([scenes.md](scenes.md#a-set-in-the-page)) |
| `scene_stop` | | stops it |
| `scene_list` | | the scenes kept, by name and title |

The controls are the ones `--set`, `chaosrack ctl` and OSC reach by id
([osc.md](osc.md)). The measures are the ones OSC sends. The manual's
pages are resources, `chaosrack://manual/models` and the rest.

A native rack's screenshot is drawn by its CPU renderer, as `chaosrack tui` and
`chaosrack render` draw, so in the Gio window it can differ in detail from
what the GPU shows. `link_load` sets the controls a link carries and the
model's own parameters and the Mod matrix's routes (`m.` keys); what the
native rack does not have, such as the Mixer's pins, is skipped and listed.

## Seeing and hearing a passage

`perform_observe` is the tool to play with. It plays notes (each as
`notes_play` takes them) or a base64 Standard MIDI File, turns controls at
given times (`controls`: each an `id`, a `value` and `at_ms` or `at_beats`), and runs for
`duration_ms` (up to 16 seconds). It takes 8 to 16 frames at `width` by
`height` along the way, and answers once, with:

- a filmstrip PNG, the frames in a grid, each labeled with its time in ms
  and in beats. The frames show what the person sees: the part of the
  window the docked panel leaves uncovered, where the model is drawn.
  `fit: true` crops every frame to the lit part of the picture, so the
  model's detail shows;
- a spectrogram PNG of the same span, up to 1600 by 300, with green lines
  where the frames were taken, blue ticks below where notes were sent and
  white ticks above where onsets were heard;
- a JSON report, small unless `detail: "full"` is asked for.

The report leads with the critic: what a listener would notice, in plain
sentences (`said`, the verdict first) and in numbers. It hears the sound
itself for dropouts (`gap`, the sound cutting out and coming back),
`click`s and clipping, and reads the voice log for notes that started late
or were lumped together (`lump`, notes due apart that sounded at once). It
gives the timing against the notes sent (mean, spread, the tempo heard and
the swing of the off-beat eighths), the chord heard in each bar and the
chord the voices played in it (`bars`, `bars_played`), the keys against
the drums in dB, the share of the energy under 120 Hz and from 2 to 5 kHz,
a roughness from 0 to 1, the loudness in LUFS (ITU-R BS.1770-4), the peak,
the loudness range and the crest factor. Its `agreement` counts the notes
sent, the voices the rack started for them (`played`) and the notes heard,
with the latest start and the furthest onset in ms, and lists any note that
never started a voice and why.

Each frame has its time, the sound in the 43 ms before it (level, bass and
treble share in dB, centroid), and the picture's `lit` share and `change`.
Each source the rack taps, the Keys and the Drums as the speakers hear
them, is heard on its own, so a hat is not lost under a held chord: its
level, peak, loudness, onsets and chord. `heard` gives the whole mix's
onset count, chord and tempo and the notes sent that were not heard.
`detail: "full"` adds every frame's sound and picture measures, every onset
and note heard in the mix and in each source, and the voice log (`played`):
each voice's note, velocity, channel, when it was due and when it started,
and whether it was stolen.

The onsets are found in three bands, low (under 200 Hz), middle and high
(over 5 kHz), each with its own threshold, and joined when they are within
30 ms. All times are on one clock: the sample clock natively, the
AudioContext's clock on a page, where the Mixer's speaker pair and the
Keys and Drums columns are tapped with an AudioWorklet. On a page the notes
of a phrase up to 20 seconds long are handed to the audio clock all at
once, each with its start and stop time, so nothing the page does while it
is watched can make one late; a frame is snapped on the GPU and read back
after the window. A tab of a page must have been clicked once, or the
browser keeps its audio stopped and the tool says so.

`source` picks what those three hear. Unless it is given they hear the
speakers. Any other point inside the rack can be heard whether or not the
Mixer sends it to the speakers, so a generator pinned only to the rack's
signal no longer reads as silence:

| source | what is heard |
|---|---|
| `speakers` | what the speakers play (the default, also `master`) |
| `rack` | RACK L and R, the signal the meters, the audio models and the scopes read |
| `mod` | MOD A and B, the sends to modulation |
| `capture` | CAP L and R, the audio coming in, opened if it is not |
| `gen1` to `gen4` | one generator alone, at its level |
| `model-x`, `model-y`, `model-z` | the model's out |
| `keys`, `drums`, `matrix`, `sounds` | one instrument's column (the Matrix's drum steps are in `drums`) |
| `scene` | a playing scene's sound, L and R (in the page only) |

In the page, the speakers and the instruments' columns are heard in Web
Audio, as before. The rack, the sends, the capture, the generators and
the model are kept by the rack's bus as each frame drains it, so they are
heard only while the tab draws, and their times are the frames' to within
a frame. Natively every point is kept sample by sample with the speakers.
The report says `source` when it is not the speakers.

`audio_capture` hears the rack as `listen` does and answers the sound
itself, a 16-bit WAV, mono unless `stereo`, of the `source` asked for,
so an agent can run its own analysis. Natively with
`--recordings`, the file is kept there too.

`smoothness_probe` is for stutter. It records every frame the rack draws
for `seconds` (10 unless given, up to 60) and what happened between
frames: a `model` switch, a scene's `layer` changing its model or shader,
a `control` set to a new value and a `shader` loaded or compiled, each
with how long its own work took. It answers the frame times and how many
frames took over 2 and over 4 of the display's intervals: overall, in the
500 ms after each kind of event, after each event but a control set, after
each control, and in the quiet frames away from any of them. It names the
longest frames, each with the event before it. Time the page was hidden or
in the background is left out of every count and said, and `detail: full`
adds the whole timeline. Play a scene with `scene_run` first to find
where its transitions stutter.

The picture measures (`picture_measures` gives them for the scene now) are
`lit`, the share of pixels lit; `change`, how much changed since the last
frame; `hue_entropy`, how many colors there are, 0 for one; `clipped`, the
share burnt to white; `x`, `y` and `spread`, where the light sits and how
far it spreads; and `detail`, how much edge there is. Numbers are given to 4
places.

A drum and bass phrase on Lorenz, with `lorenz-r` routed to the sound by
`m.r=st~1,1,1,1,1,1,1,1~0.5` and `camera-zoom` turned at 1500 ms, observed
natively: [the filmstrip](img/mcp/observe-filmstrip.png),
[the spectrogram](img/mcp/observe-spectrogram.png) and
[the report](img/mcp/observe-report.json).

![perform_observe's spectrogram](img/mcp/observe-spectrogram.png)

`render_passage` draws a passage offline, frame by frame, on a fresh rack
of its own with `seed` for everything random on it, so the same passage and
seed give the same PNGs and report, byte for byte. It starts from `link`, a
permalink, and `model`, `set` and `routes` (Mod matrix routes,
`id=source~bands~depth[~shape]`). `compare_passages` renders 2 or 3 of them
(A, B, C) into one filmstrip, a row each, and stacked spectrograms, to choose
between. Both need the native rack, `chaosrack mcp`: a page tab answers that
they are native only.

## Every frame of a short moment

An agent sees still pictures. `perform_observe` gives 8 to 16 of them over its
window, and what happens between two is not seen. `slow_motion` records every
frame drawn over `duration_ms` (2000 unless given, up to 6000), plays notes and
turns controls at given times as `perform_observe` does, and answers:

- a contact sheet PNG of the most telling frames (`frames`, 24 unless given):
  those a finding is about, those around the largest changes, and at least
  half of them spread evenly. All are cropped to one box. Each is labeled with
  its number, its time in ms and the view's scale against the first frame's,
  so `view x2.00` is a frame that shows everything twice as large;
- the critic, in plain words, with its `findings` as a kind, a time and a size;
- a row of numbers for every frame: `ms`, the sound's level in dB (`level_db`),
  the lit share (`lit`), the middle of the light (`x`, `y`), the size of the
  lit part (`w`, `h`), the `change` against the frame before, and `camera`.
  `detail: "summary"` gives only the rows of the frames on the sheet.

`camera` is how large the rack's own view shows a figure of size 1. It is read
from the rack and not from the picture. When `w` and `h` grow and `camera`
stands still, the figure grew. When `camera` changes, the view moved.

| finding | what it is |
|---|---|
| `zoom` | the view closed in or stood back by 5% or more, with no Zoom, GAIN or model knob turned |
| `step_back` | the view stood back in one step, which an opening view may do to give a figure room. No fault by itself |
| `jump` | the figure was elsewhere, or of another size, from one frame to the next, with no note or control to account for it |
| `blank`, `white` | nothing was lit, or over half of the picture was burnt out, for some frames |
| `flicker` | two pictures of different brightness took turns for 8 frames or more |
| `missed` | the display went without a new frame, on a page |
| `repeated` | a moving picture was drawn twice |
| `trail` | the picture first moved 90 ms or more after the sound began |

On a native rack the moment is rendered off the clock, on a fresh rack of its
own, as the page opens the model: silent, the same each time, and with no tab
and no speaker. The model runs `settle_ms` before it, 1000 unless given.
`settle_ms: 0` shows how a model comes up. On a page the tab is recorded as it
plays: set the model first. Each frame is copied on the GPU and read back once
the moment is over, so recording costs the page little.

It does not see a tear, which is made between the page and the display, nor
what the window or the desktop does to the picture.

### From a shell

`chaosrack mcp --call` calls one tool without an MCP client. It prints the
answer and writes its pictures to `--out`. A rack of its own is then silent:

    chaosrack mcp --call slow_motion --out /tmp/look --args '{"model":"takens","notes":[{"note":60}]}'
    chaosrack mcp --call compare_passages --out /tmp/look --args @variants.json
    chaosrack mcp --page=8080 --call slow_motion --out /tmp/look --args '{"duration_ms":3000}'

### Which tool for which complaint

| complaint | tool |
|---|---|
| it zooms, jumps, flickers or goes blank | `slow_motion`, with the notes and controls that bring it about |
| it stutters | `smoothness_probe`, which says what came before each long frame |
| the picture is late | `latency_probe` on a page, or `slow_motion` with one note after a silence |
| it clicks, cuts out, distorts or is out of time | `listen`, with `source` for one point inside the rack |
| it does not look like the music | `perform_observe` |
| it was better before | `compare_passages`, with the same seed |
| it is wrong on the page only | `slow_motion` on the page and natively, and compare the two |

For a complaint about the view, play a loud chord, a soft one and a loud one
in one call and read `camera`: it should not follow `level_db`.

## The reaction strip

While an agent plays a page, the page shows a small strip on the edge of
its panel: 👍, 👎, "more of this" and a short note. The person watching
presses them, and `reactions_read` gives each with its time on the page's
audio clock, the clock perform_observe reports on, so the agent can tell
which passage it was about. The strip shows for ten minutes after the
agent's last call, or always with `?reactions` in the page's address. The
Gio window has the same strip for an agent on its `--mcp`, or always with
`--reactions`. The X11 window, the terminal and `chaosrack mcp` have none.

## Scenes

`scene_write` takes the Go source of a scene ([scenes.md](scenes.md)) and a
name. It checks the source, builds it for wasip1 with the Go toolchain on
this machine, offline, against the scenekit chaosrack carries, starts it,
and plays a second of it. What is wrong comes back by line; what it names
that the rack does not have comes back as warnings. A scene that builds is
kept in `NAME/` under the scenes directory, `scenes` inside `--recordings`
or `--scenes`, with its source. A name is lower case letters, digits and
dashes, so it cannot leave that directory. `scene_run` plays a kept scene:
a page plays it as a scene dropped on it; natively the rack is set to the
scene's most visible layer each frame (its model and controls; poses, fades,
blends and shaders are the page's). `scene_set` plays several kept scenes
as a set in a page, each crossfading into the next by `transition` over
`crossfade` seconds; a native rack plays one at a time. `scene_list` lists
them.

## How an agent should play

1. Observe. Play a short phrase with `perform_observe`, 4 to 8 seconds,
   and look at the filmstrip and spectrogram together: the frames show what
   the picture did at each beat, the spectrogram shows whether the notes
   sounded when sent, and the critic says in words what a listener would
   notice: read its first sentence before anything else.
2. Adjust. Change one thing, a control, a route or the phrase, and observe
   again. `controls` with `at_ms` tries a change inside the passage.
3. Compare. When two ideas are close, `compare_passages` with the same seed
   shows them side by side with nothing else different.
4. Listen to the person. On a page or in the Gio window, read
   `reactions_read` after each passage and do more of what they liked.
5. Save. Keep what works as a permalink, or write it as a scene with
   `scene_write` so it plays again with `scene_run`.

## Safety

Nothing is served unless asked for. `chaosrack mcp` talks only to the
program that started it. `--mcp` listens on loopback only: an address that
is not loopback is refused, and the SDK's DNS rebinding protection refuses
a request whose Host is not local. The only path a tool takes is
`midi_play`'s, a file it reads. The only files the
tools write are takes, in `--recordings` (the working directory unless
given), `audio_capture`'s WAV files, in `--recordings` when it is given, and
scenes written by `scene_write`, under the scenes directory; the
rack's own PERSIST exports go there too. Building a scene runs the Go
toolchain on the source the agent wrote, offline. Anything else that
can reach the HTTP port can play the rack. Playing a tab, the takes and
exports are the browser's, so the tools write only scenes, where `--scenes`
is given, and `audio_capture`'s files, where `chaosrack mcp --page` has
`--recordings`. `chaosrack mcp --page` reaches the server's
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

The seeing and hearing tools are tested with signals made in the tests:
`go test ./pkg/listen` finds onsets within 2 ms, names notes and chords,
tempos from 90 to 174, levels, clipping and silence, and matches sent notes
to heard ones; `./pkg/picturemeasure` and `./pkg/observepic` measure and
draw made pictures. `./pkg/rackmcp` observes a phrase on a native rack and
on a fake page, renders the same passage twice and compares the bytes,
compares passages, reads a fake page's reactions, and writes, lists, runs
and stops scenes; `./pkg/scenebuild` builds a scene with the Go toolchain
and reads its errors by line, and `./pkg/server` plays the orbit example
scene on a native rack. The page's capture and its reaction strip have
js/wasm tests in pkg/attractor (observe_js_test.go, reactions_js_test.go).

End to end on a Linux machine with an Intel GPU, `chaosrack mcp` over
standard input observed the phrase above: all 14 notes were heard, each
1 ms before the time it was sent, which is the onset finder's resolution,
with none missing and none extra. render_passage of the same passage twice
with seed 7 gave the same PNGs and JSON, byte for byte. A tab of
`chaosrack serve --mcp` in headless Brave (ANGLE on EGL), clicked once,
observed the same phrase on the audio clock: 14 of 14 heard, 1.0 to 1.3 ms
early, none missing or extra. The reaction strip appeared once the agent
called, and two clicks on 👍 injected over CDP came back from
`reactions_read` with their audio clock times. A paired
chaosrack.magnetosphere.net tab and the scene tools on a page were not
tested end to end.

The ears were checked on the same machine with a 2 bar phrase at 90 BPM:
a C chord then Am, a bass note on each half bar, kick and snare on the
beats and a closed hat on every eighth, 34 notes, observed with 12 frames.
Before, both natively and on a page, every hat and snare under the held
chord went unheard (16 of 34 missing). Now all 34 are heard natively and on
the page, each voice started on time by the voice log, and the Drums tap
hears 16 hits, one for each time a drum was struck. With the panel docked
at the bottom of the page, the frames showed a thin slice of the model at
the top of each frame (1% lit); now they frame it where the person sees
it (7% lit, 6 to 12% with `fit`). A 1.5 second stall of the page's main
thread during the phrase made no note late, though the frames due in it
were taken after it. Muting the Keys and the Drums for 120 ms during the
phrase was reported as "the sound cut out for 120 ms at 2.30 s", with the
hat in the gap not heard. The summary report is 3 kB where the old one was
7 kB.
