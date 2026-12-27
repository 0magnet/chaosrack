# FVF — Harmonic Wobbulator

[← README](../README.md)

The **Wobbulator** in the Effects bay is a software analog of the
Frequency→Voltage→Frequency converter with balanced modulator designed at
[bunkerofdoom.com](https://bunkerofdoom.com) (hardware built 1984):
it tracks the pitch of a sound, scales/offsets it into a new carrier
frequency, and ring- or AM-modulates that carrier back with the original
signal — the metallic, glitchy timbre that "made guitar/voice sound very
strange." Knobs: gain, offset, fmin, fmax, duty, mix (dry↔wet), glide, plus
waveform (square/pulse/sub-÷2) and modulator (ring/AM) selectors. Left and
right go through one each.

**Hear it on the rack's own sound** (no setup): tune the
[Radio](audio.md), or play the Keys, turn **SOURCE** on the Effects module to
all, and **WAVE** from off to one of its three tones. SOURCE says which sound goes
through: all of it, or the radio, the Keys, the Drums, the Matrix, the Looper or a
scene. What you hear is the wobbulated sound in place of the plain one, and the
models draw it. The middle button beside WAVE is an instant A/B.

It was a model once, the picture being the spectrogram of what came out. The
**Spectrogram** shows the same thing now, with the Wobbulator on. Old links to `#fvf` open
it so, with their settings.

## Other programs' sound

`--audio` captures the default sink's monitor by default
(`--audio-source monitor`), so it picks up whatever is playing (VLC, a browser
tab, anything) with no per-app routing:

```
go run github.com/0magnet/chaosrack@main serve --audio
# open http://127.0.0.1:8080/#spectrogram&fvx=1
```

With SOURCE on all, the models draw that sound wobbulated. It is not played: the
program is heard already, and playing it again out of the same speakers would
be captured and wobbulated again, one buffer later, forever. To hear it, the
program and the page have to be on different sinks, and there are two ways to
ask for that.

**SOURCE on `system`**, on the Effects module, installs the routing while the
server runs, once the knob has stood there for a moment, and any other place
removes it. `all+sys` is that together with all the rack plays. It works only on a
page served by a server that can do it, one started with `--audio` on a machine
with `pactl`, and only a page on that same machine can operate it. Anywhere else
the display says `no sys` and nothing happens. Unlike every other knob on the panel
it reflects the *machine's* state, not the page's, so it asks the server where it
stands when the panel is built. A link or Reset All never moves it.

**The `--wobbulate` flag** is the same thing at start-up, for when you know you
want it:

```
go run github.com/0magnet/chaosrack@main serve --audio --wobbulate
```

Either way: a temporary null sink is inserted and made the default, so *every*
app routes into it and can be captured, and the page's own output is moved back
to your real speakers automatically — the server watches for the browser's
playback stream on the null sink and moves it off, so there is no pavucontrol
step (`--wobbulate-apps` controls which app names count as "the browser"; the
app you are wobbulating should be a *different* one, e.g. VLC).

Flow: any app → null sink (silent) → its monitor → server → page, through the
effects → real speakers (never captured, so no loop).

While the routing is on the page plays the capture, whatever effect is up, and
as it came with none. It is as loud as the SOUNDS pins on the Mixer's speaker
rows. A page on another machine, and a page with MIC on or a station playing,
does not play it.

**A microphone** is drawn through the effects like any capture, and not played:
its own speakers would feed back into it. With **headphones** on, add
`hear=mic` to the page's address, as in `/?audio=mic&hear=mic#spectrogram&fvx=1`,
and it is heard.

The live capture is dropped when the routing changes, on purpose: a capture
resolves "the default sink's monitor" once, when it opens, so one that was
already running would go on recording the sink the audio no longer goes to. The
page reconnects two seconds later against the new default, which is why the
knob needs no reload.

**Reverting** is automatic — turning SOURCE elsewhere, or stopping the server
(Ctrl-C included), restores the previous default sink and removes the null
sink — and non-destructive; it is runtime-only anyway, so a logout or reboot
also clears it. A run that is *killed* rather than asked to stop cannot clean up
after itself, so the next start sweeps away any null sink it left behind, and so
does `scripts/fvf off`. To tap a specific source instead, pass its name, e.g.
`--audio-source fvf_in.monitor`.

**One-command toggle.** `scripts/fvf` drives the whole thing without a browser:

```
scripts/fvf on      # chaosrack serve --audio --wobbulate in the background (FVF_PORT=8080)
scripts/fvf off     # stop it → normal audio restored, stale sinks swept
scripts/fvf status  # and the machine's current default sink
scripts/fvf         # toggle
```


## The hardware it models

The 1984 build used a Teledyne **9400** V/F–F/V converter (Radio Shack
276-1790). The signal path, and how each stage maps onto the DSP:

```
audio in ─▶ level ─▶ hard amp/limiter ─▶ F/V (9400) ─▶ gain(.01–100) ─▶ V/F (9400) ─▶ ┐
   │                 (clip to square:                   + offset(±)     (new freq)    │
   │                  extract zero-cross rate                                         ▼
   │                  = "frequency", drop amplitude)                        ┌─ balanced /
   └──────────────────── original audio ────────────────────────────────────┤  ring modulator ─▶ OUT
                                                                            └─ (xfmrs + germanium
                                                                                diodes, "lowest Vf")
```

1. **Limiter** — amplify until the input clips to a square-ish wave. Amplitude
   is thrown away and only the zero-crossing rate survives: the audio becomes a
   bare *frequency*. `wobbulator.go` does this directly as a zero-crossing count.
2. **F/V** — square wave → DC voltage proportional to frequency (pitch → CV).
3. **Gain + offset** — scale (0.01–100×) and shift the voltage; the `gain` and
   `offset` knobs. The hardware constraint is that the voltage into the V/F must
   stay **positive and never 0**: in the 9400's single-supply V/F mode
   f_out ∝ V_in, so 0 V → 0 Hz → the carrier stops and the ring-mod output goes
   silent (audio × 0). The offset therefore sets a **floor frequency** — a
   minimum standing carrier present even in silence, with the tracked pitch
   riding on top. That is what the `fmin` clamp is for:
   `f_out = clamp(gain·f_in + offset, fmin, fmax)`, `fmin > 0`.
4. **V/F** — the modified voltage becomes a *new* frequency. The 9400 has **two**
   outputs, which are the two carrier waveforms in the mode's selector:
   - **pin 8, "pulse freq out"** — a **fixed ~3 µs pulse** repeating at `f_out`
     regardless of frequency, so duty = `3µs · f_out` *grows with pitch*. Low
     notes give a very short, bright, harmonic-rich pulse that squares up as
     pitch rises. This frequency-dependent harmonic content is much of the
     "harmonic" character, and is what the **pulse** waveform models (the `duty`
     knob generalizes it).
   - **pin 10, "freq ÷2 out"** — flip-flop-divided `f_out/2` at 50 % duty: a
     clean sub-octave square, odd harmonics only. The **sub-÷2** waveform.
5. **Balanced/ring modulator** — transformer + germanium-diode ring modulator
   multiplying the regenerated carrier by the **original** audio. Ring
   modulation produces sum and difference frequencies, hence the metallic,
   bell-like, inharmonic timbre.

[9400 datasheet](https://ww1.microchip.com/downloads/en/DeviceDoc/21483d.pdf)

**The crudeness is the feature.** The clip-and-count pitch tracker locks to the
dominant zero-crossing rate, which on complex, polyphonic or noisy input (voice,
guitar chords) jumps around — octave errors, glitches, wild excursions. That is
the *wobbulator*. Detune the carrier and the ring-mod sidebands go inharmonic.
Modelling the quirks rather than fixing them is the point, so tracking latency
is kept low rather than smoothed away. Family resemblance: ring modulators, Bode
frequency shifters, guitar-synth pitch extraction, EHX Frequency Analyzer.

A tube-era ancestor from the '60s used a **6BN6 gated-beam tube** (a quadrature
FM detector / product mixer), a VR105 regulator, and a **CRT** driven in
quadrature (+180° / +270°) for a vector/Lissajous display of the twisted
waveforms.

**Open questions about the original.** A diode ring modulator is a switching
multiplier: one port is the **carrier** (switching the germanium diodes — hence
"lowest Vf"), the other passes the **signal** linearly. Unresolved: which V/F
output drove the carrier (the bright fixed-width pulse, or the ÷2 square);
which signal drove which port; and the relative drive levels, which set clean
four-quadrant ring modulation against a more gated/AM character. All three are
switchable here and can be tuned by ear.
