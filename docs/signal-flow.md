# chaosrack's internal wiring, for whoever changes it

The signal flow as the panel presents it — sources, the Mixer, the speakers,
the rack's signal and everything that reads it — is in the manual:
[manual/routing.md](../manual/routing.md). This page is the code underneath
it.

## Where each part is

| part | code |
|---|---|
| the Mixer's pins, its Web Audio graph, the return tap | `pkg/attractor/mixer_js.go` |
| the rack's signal: CAP, GEN and MODEL mixed, plus the return | `pkg/audiosrc/bus_js.go` (`Bus`) |
| tapping a Web Audio node back into Go | `pkg/audiosrc/tap_js.go` (`NewTap`) |
| the generators: Go for the rack's signal, Web Audio for the speakers | `pkg/audiosrc/funcgen_js.go`, `pkg/attractor/gen_js.go` |
| Model Out: three copies of the model (heard, the rack's, the scopes') | `pkg/attractor/sonify_js.go` |
| the scopes' window on the bus | `pkg/attractor/rackscope_js.go` (`drawRackScopes`) |
| the modulation matrix | `pkg/attractor/modmatrix_js.go`, `audiomod_js.go`, `modelmod.go` |
| the Effects bay: its lanes beside the sources, its worklets, its modules, the capture heard | `pkg/attractor/effects_js.go`, `wobbulatorcore_js.go`, `effectsmodule_js.go`, `effectchain_js.go`, `replay_js.go` |
| the thirteen effects of its Sweep, Crush, Blend and Freeze modules, for the page and the native rack | `pkg/effectchain` |

The bus mixes the sources Go makes itself; the instruments that only exist in
Web Audio (keys, drums, tone matrix, the models' own sounds) are summed in
Web Audio on the Mixer's RACK gains and come back through one tap — the
internal return the rack lacked when this page was first written, when the
only way from the output back to the analysis was the host's monitor mix.

The bus has three clocks. The capture and the return have a backlog, and
whichever of them is in the mix (the capture first) decides how many samples
a drain is; the generators and the model are made to match. A return at a
different rate from the capture is resampled.

## The Effects bay cannot feed back

A source on its way to its pins passes a gain, at 1 while the bay is at rest.
An effect up puts a lane beside it: the source taken before the gain, through
the wobbulator, the tone, the room and the chain of `pkg/effectchain`, and back
in after it, with WET on the
lane and what is left on the gain. Nothing a lane gives reaches what feeds it,
whatever the knobs say.

With SRC on all the lane stands between the speakers' sum and the limiter,
beside a station's own way out. What the models read is taken before it and
processed once in Go (`Bus.Effect`), so it is not in there twice. The MOD rows
have the sources as SRC on one of them leaves them, and not SRC on all.

The chain also listens to the model's three signals and to the Keys, taken at
their inputs on the Mixer, before any gain or pin. They only shape the sound
that is in the lane, so that is no way round either.

The chain is written once, in Go. `go generate ./pkg/effectchain` turns that
source into the script the page's audio thread runs
(`internal/workletscript`), and tests compare the two sample by sample.

A station is heard past the limiter, as it always was, but for what the effects
make of it.

## The tap is a distribution amplifier, and it was added for the reason one is

`Source.Drain` hands each sample to its caller **exactly once** — the
overlapping STFT needs that. Two consumers on one source therefore do not
each see the stream, they *split* it. That is bridging two devices across one
output and loading it down, and it had the symptom you would expect: the
spectrogram backdrop drained everything available before the model generated,
so Takens got nothing and the attractor sat frozen while the backdrop
scrolled behind it.

`audiotap_js.go` drains once per frame into a pair of rings and gives every
consumer its own read cursor. It also carries **both channels**, because the
fold to mono is a consumer's choice — a module that wants side cannot get
there from a stream already summed. A mono source writes both rings, so
asking for side of a mono source correctly gives silence.

## The modulation matrix is a CV bus with a pin matrix

A route is a source, a destination and a signed depth. The value is applied
for one integration step and **put straight back**, so the knob remains the
base value and the CV swings around it — which is why turning a route off
gives you your setting back rather than wherever the modulation left it.

This is the same mechanism the grid sweep and per-control Link use: a
parameter's value for this pass comes from somewhere other than its knob.
Three features, one idea, and they should share the path.

