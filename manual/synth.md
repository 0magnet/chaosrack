# Synth

## Synth

<!-- key: synth-synth -->
Synth — the sound of the Keys, and of the Matrix with its WAVE on syn.
PRST sets every knob on the bay to an instrument, as a place to start from; LVL is how loud; RSTK what a key struck again while it sounds does.
Four layers make a note: String, Wave, FM and Noise, each silent while its level is 0. Filter and Amp shape them together.
It is heard on the Mixer's KY column.

### Preset

<!-- key: syn-preset -->
Preset — sets every knob on the bay to an instrument; turn any of them after to change it from there.
All but piano and harpsichord turn STR to 0, so the String knobs are silent until it is raised.
RSTK, PHAS, the arpeggiator, the echo and the reverb stay as they are, except on a preset you saved, which keeps those too.

- <!-- key: syn-preset=piano --> piano — a struck string: slightly sharp overtones fading at their own rates, two strings beating in unison, and a hammer
- <!-- key: syn-preset=epiano --> electric piano — a tine piano by FM: a bark at the attack fading into a nearly pure tone
- <!-- key: syn-preset=hpschd --> harpsichord — a plucked string, every harmonic, bright at the pluck and darkening
- <!-- key: syn-preset=organ --> organ — drawbars 16′ 8′ 5⅓′ 4′ and a little 2⅔′, sounding for as long as the key is held
- <!-- key: syn-preset=sine --> sine — the generators' plain sine, held
- <!-- key: syn-preset=tri --> triangle — the generators' triangle, held
- <!-- key: syn-preset=sqr --> square — the generators' square, held
- <!-- key: syn-preset=saw --> saw — the generators' saw, held
- <!-- key: syn-preset=noise --> noise — the shift-register noise, tuned to the key, held

<!-- key: syn-preset-user -->
{name} — a preset you saved. DEL deletes it

### Preset name

<!-- key: syn-name -->
Preset name — what SAVE saves the bay under, up to eight characters.
Left empty, SAVE saves over the saved preset PRST is on, or as the next free "user" number.

### Save preset

<!-- key: syn-save -->
Save — keeps every knob and selector of the bay and of the row over the keys, but LVL, as a preset under the name above.
It joins PRST after the built-in ones and is kept in this browser, or on this machine by the native rack.
A link carries the knobs, not the preset.

### Delete preset

<!-- key: syn-del -->
Delete — deletes the saved preset PRST is on, and leaves the sound as it is.
A built-in preset stays.

### Level

<!-- key: keys-lvl -->
Level — how loud the keyboard plays (0–100).
The Matrix on syn has its own LVL.

### Restrike

<!-- key: syn-rstk -->
Restrike — what a key struck again while its last note still sounds does.
Heard only on a note that still rings: raise DEC, or SUS and REL, and tap one key.

- <!-- key: syn-rstk=piano --> piano — strikes the sounding note again, as a hammer strikes a string that is still ringing: the same sound however fast or slow the key is tapped
- <!-- key: syn-rstk=stack --> stack — starts a second note over the ringing one, its fundamental PHAS degrees from the old one's
- <!-- key: syn-rstk=random --> random — starts a second note over the ringing one wherever the strike lands, so the timbre changes from strike to strike
- <!-- key: syn-rstk=cut --> cut — fades the ringing note in 5 ms and starts a fresh one, a synthesizer's retrigger

### A key struck again

A key struck again while its last note still rings used to start a second note over the first, its oscillators from phase zero.
The two copies add with a phase of the time between the strikes times each partial's frequency.
The string's partials are not quite harmonic, so each lands at a different phase: some reinforce and some cancel.
A tenth of a millisecond, at middle C half a period, is enough to make the strike 70% louder or not and change which partials it has, so the timbre changed from strike to strike at random, and more when the computer was busy.
RSTK piano, the default, strikes the note that is sounding instead, as a piano does; stack makes the effect a sound to dial with PHAS; random keeps the old surprise.

## String

<!-- key: synth-string -->
String — the additive voice that is the piano: partials not quite harmonic, each fading at its own rate.
Every knob here is silent while STR is 0, where most presets put it.
PART, TILT and STRK choose the overtones, INHM and UNI put them out of tune, DAMP darkens them as they ring.

### String level

<!-- key: syn-str -->
String level — how much of the string is in the sound.
At 0 the other String knobs do nothing; every preset but piano and harpsichord puts it there.

### Partials

<!-- key: syn-part -->
Partials — how many of the string's overtones sound: 1 is a pure tone, 16 the fullest.
Needs STR up. A high TILT makes the upper ones too quiet to tell.

### Tilt

<!-- key: syn-tilt -->
Tilt — how fast the partials fall away up the series: low is bright, high is mellow.
Needs STR up and PART above 1.

### Inharmonicity

<!-- key: syn-inhm -->
Inharmonicity — the string's stiffness, ×10⁻⁴, which sharpens each partial by B·n²: 0 is an organ pipe's series, 2.5 a piano's, 20 a bell's.
Needs STR up and several partials; it moves the high ones most.

### Strike point

<!-- key: syn-strk -->
Strike point — where along the string it is struck, as a fraction: the partials with a node there are thinned.
A piano's hammer is at about an eighth; at 0.5 every second partial goes and the tone is hollow; 0 is off.
Needs STR up and several partials.

### Unison

<!-- key: syn-uni -->
Unison — the detune between the two strings of each of the three lowest partials, in cents.
Listen for a slow beating on a held note, which is a piano's shimmer. Needs STR up.

### Damping

<!-- key: syn-damp -->
Damping — how much faster each higher partial dies than the one below it, so the tone darkens as it rings.
Needs STR up and a long DEC to hear it; at SUS 1 the partials hold and it does little.

## Wave · FM

<!-- key: synth-wave -->
Wave · FM — two layers.
WAVE is an oscillator of the SHP shape and WAV2 a second one of the same shape, DET2 cents away.
FM is a sine modulated by another, the electric piano: RATO is the modulator's pitch, INDX how deep, IDEC how fast that fades.
Each is silent while its level is 0.

### Wave shape

<!-- key: syn-shape -->
Wave shape — what both oscillators play. Silent while WAVE and WAV2 are 0.
The filter shapes it: with DARK and BRGT low the bright ones lose their edge.

- <!-- key: syn-shape=sine --> sine — one pure frequency
- <!-- key: syn-shape=triangle --> triangle — soft and hollow
- <!-- key: syn-shape=square --> square — hollow and reedy
- <!-- key: syn-shape=sawtooth --> saw — every harmonic, the brightest
- <!-- key: syn-shape=organ --> organ — drawbars 16′ 8′ 5⅓′ 4′ and a little 2⅔′
- <!-- key: syn-shape=noise --> noise — a 15-bit shift register, tuned to the key

### Wave level

<!-- key: syn-wave -->
Wave level — how much of the first oscillator is in the sound. SHP is its shape.

### Second wave level

<!-- key: syn-wav2 -->
Second wave level — how much of the second oscillator is in the sound: the shape SHP says, DET2 cents from the key.
It needs no WAVE to sound, but the two together are what beats and thickens.

### Second wave detune

<!-- key: syn-det2 -->
Second wave detune — how far the second oscillator is from the key, in cents: 1200 is an octave up, 700 a fifth.
Silent while WAV2 is 0. With WAVE up too, a few cents make a slow beating that is faster on higher keys.

### FM level

<!-- key: syn-fm -->
FM level — how much of the FM voice is in the sound.
At 0 RATO, INDX and IDEC do nothing.

### Ratio

<!-- key: syn-rato -->
Ratio — the modulator's frequency over the note's: whole numbers are harmonic, halves bell-like.
Needs FM and INDX up.

### Index

<!-- key: syn-indx -->
Index — how deep the modulation starts: 0 is a plain sine, higher is brighter and harsher.
Needs FM up. It fades over IDEC, so listen at the start of the note.

### Index decay

<!-- key: syn-idec -->
Index decay — how fast the modulation fades, in seconds: short is a click on a pure tone, long keeps the bark.
Needs FM and INDX up.

## Noise

<!-- key: synth-noise -->
Noise — a burst of filtered noise at the start of each note: a hammer, a quill, a tine's click.
NSE is its level, TONE its pitch and NDEC its length. All silent while NSE is 0.

### Noise level

<!-- key: syn-nse -->
Noise level — how loud the burst at the start of each note is.
At 0 TONE and NDEC do nothing. For noise that is held use SHP noise with WAVE up.

### Noise tone

<!-- key: syn-tone -->
Noise tone — where the burst is centered, in multiples of the note: low is a felt thump, high a click.
Needs NSE up, and is easiest to tell with a long NDEC.

### Noise decay

<!-- key: syn-ndec -->
Noise decay — how fast the burst dies, in seconds: a tick at the bottom, a breath at the top.
Needs NSE up.

## Filter

<!-- key: synth-filter -->
Filter — a lowpass on each note that opens at BRGT times the note and closes towards DARK times it over FDEC: a plucked string brightest at the pluck.
RESO is its resonance.
At 48, where the piano has both, it is wide open and hardly heard. Turn DARK down first.

### Bright

<!-- key: syn-brgt -->
Bright — where the filter opens at the strike, in multiples of the note.
With DARK lower the note closes over FDEC; with DARK higher it opens instead, a slow swell.

### Dark

<!-- key: syn-dark -->
Dark — where the filter settles, in multiples of the note: low is muffled.
The same as BRGT is no sweep at all, and FDEC then does nothing.

### Filter decay

<!-- key: syn-fdec -->
Filter decay — how long the filter takes from BRGT to DARK, in seconds.
Does nothing while the two are the same, as they are on every preset but harpsichord.

### Resonance

<!-- key: syn-reso -->
Resonance — the filter's peak at its cutoff: a whistle that follows the sweep.
Hardly heard with BRGT and DARK at 48, since there is nothing up there to peak. Bring DARK down.

## Amp

<!-- key: synth-amp -->
Amp — the envelope every layer follows: ATK up, then towards SUS with time constant DEC, which KTRK shortens up the keyboard and lengthens down it, as a piano's strings ring longer in the bass.
REL is how long letting go takes, and PHAS where RSTK stack starts a key struck again.

### Attack

<!-- key: syn-atk -->
Attack — how long the note takes to rise, in seconds: short is a strike, long a swell.
A long one hides the Noise burst and FM's bark, which are over before it is up.

### Decay

<!-- key: syn-dec -->
Decay — the time constant of the fall towards SUS, in seconds, at C3.
At SUS 1 there is no fall and it does nothing.

### Key tracking

<!-- key: syn-ktrk -->
Key tracking — how much shorter DEC is up the keyboard: 1 halves it every eighteen semitones up from C3, a piano's; 0 is the same everywhere.
Compare a low key and a high one. Does nothing at SUS 1.

### Sustain

<!-- key: syn-sus -->
Sustain — the level held while the key is down: 0 dies away like a string, 1 holds like an organ.
Below 1, DEC is how long it takes to get there.

### Release

<!-- key: syn-rel -->
Release — how long the note takes to stop once let go, in seconds.
Raise it to let notes run into each other. With SUS and DEC low the note may be gone before you let go.

### Phase

<!-- key: syn-phas -->
Phase — where a key struck again starts against the note still ringing, in degrees of its fundamental.
Works only with RSTK on stack, and on a note that still rings.
0 reinforces the fundamental, 180 cancels it, and the sharper overtones land wherever the stretch takes them.
