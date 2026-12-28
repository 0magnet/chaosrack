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
RSTK, PHAS, the arpeggiator, the stereo, the echo and the reverb stay as they are, except on a preset you saved, which keeps those too.

- <!-- key: syn-preset=piano --> piano — a struck string: slightly sharp overtones fading at their own rates, two strings beating in unison, and a hammer
- <!-- key: syn-preset=epiano --> electric piano — a tine piano by FM: a bark at the attack fading into a nearly pure tone
- <!-- key: syn-preset=hpschd --> harpsichord — a plucked string, every harmonic, bright at the pluck and darkening
- <!-- key: syn-preset=organ --> organ — drawbars 16′ 8′ 5⅓′ 4′ and a little 2⅔′, sounding for as long as the key is held
- <!-- key: syn-preset=sine --> sine — the generators' plain sine, held
- <!-- key: syn-preset=tri --> triangle — the generators' triangle, held
- <!-- key: syn-preset=sqr --> square — the generators' square, held
- <!-- key: syn-preset=saw --> saw — the generators' saw, held
- <!-- key: syn-preset=noise --> noise — the shift-register noise, tuned to the key, held
- <!-- key: syn-preset=outline --> outline — a closed curve of the model on the screen, or the loop HOLD has a flow on, or the frozen one, gone round once for every turn of the note, held
- <!-- key: syn-preset=frozen --> frozen — the sound FREEZE took, at the pitch of the key, held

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

## String · Stereo

<!-- key: synth-string -->
String — the additive voice that is the piano: partials not quite harmonic, each fading at its own rate.
Every knob of the string's is silent while STR is 0, where most presets put it.
PART, TILT and STRK choose the overtones, INHM and UNI put them out of tune, DAMP darkens them as they ring.
CHOR and PAN are not the string's: they move all of the Keys left and right.

### String level

<!-- key: syn-str -->
String level — the outer knob: how much of the string is in the sound. BODY, the knob inside it, says what the string is.
At 0 the other String knobs do nothing; every preset but piano and harpsichord puts it there.

### Body

<!-- key: syn-body -->
Body — the knob inside STR: what the key strikes. string is a piano's; the others ring with the overtones of other things.
PART, TILT, STRK, UNI, DAMP and DEC work on them all. INHM is a string's stiffness, and does nothing to the rest.
Needs STR up. The next key you press has it. PRST goes back to string, except a preset you saved.

- <!-- key: syn-body=string --> string — every overtone a multiple of the note
- <!-- key: syn-body=bar --> bar — a bar with both ends free, as on a glockenspiel: one clear note with a few high ones far above
- <!-- key: syn-body=tube --> tube — a tubular bell: you hear a note that is not there, an octave below the lowest that is
- <!-- key: syn-body=bell --> bell — a church bell, with a minor third over its note and a hum an octave under it
- <!-- key: syn-body=drum --> drum — a stretched skin: close overtones and hardly a note. A short DEC suits it
- <!-- key: syn-body=plate --> plate — a round metal plate with a free edge, half gong and half cymbal
- <!-- key: syn-body=ball --> ball — a drop of water held together by its skin, as Vibrating Shapes draws it: a hollow, glassy ring

### Partials

<!-- key: syn-part -->
Partials — how rich the string sounds: 1 is a pure, flute-like tone, 16 the fullest.
It is how many of the string's overtones sound.
Needs STR up. A high TILT makes the upper ones too quiet to tell.

### Tilt

<!-- key: syn-tilt -->
Tilt — how mellow the string is: low is bright, high is soft and dull.
It is how fast the partials fall away up the series.
Needs STR up and PART above 1.

### Inharmonicity

<!-- key: syn-inhm -->
Inharmonicity — how much the string clangs: 0 is as smooth as an organ pipe, 2.5 a piano, 20 a bell.
The string's stiffness, ×10⁻⁴, which sharpens each partial by B·n². Only a string has it.
Needs STR up and several partials; it moves the high ones most.

### Strike point

<!-- key: syn-strk -->
Strike point — where along the string the hammer hits: near the end is thin and bright, near the middle hollow.
As a fraction of the string: the partials with a node there are thinned.
With another BODY it is where that is struck, from its end or its rim to its middle.
A piano's hammer is at about an eighth; at 0.5 every second partial goes and the tone is hollow; 0 is off.
Needs STR up and several partials.

### Unison

<!-- key: syn-uni -->
Unison — makes the string shimmer slowly, as a piano's paired strings do; 0 is steady.
The detune between the two strings of each of the three lowest partials, in cents.
Listen for a slow beating on a held note, which is a piano's shimmer. Needs STR up.

### Damping

<!-- key: syn-damp -->
Damping — how quickly the string loses its brightness as it rings.
It is how much faster each higher partial dies than the one below it.
Needs STR up and a long DEC to hear it; at SUS 1 the partials hold and it does little.

### Chorus

<!-- key: syn-chor -->
Chorus — the outer knob: how much the Keys are thickened and widened, by a copy of them a hundredth of a second late that slowly drifts.
At 0 it is off and RATE, the knob inside it, does nothing. Hear it on headphones or two speakers.
PRST leaves it as it is, except a preset you saved.

### Chorus rate

<!-- key: syn-crat -->
Chorus rate — the knob inside CHOR: how many times a second the copy drifts there and back.
Slow is a wide shimmer, fast a flutter. Does nothing while CHOR is 0.

### Pan

<!-- key: syn-pan -->
Pan — the outer knob: how far the Keys swing from left to right and back.
At 0 it is off and RATE, the knob inside it, does nothing. At 1 one side is about 9 dB louder at each end of the swing, and a little less with FAN up.
PRST leaves it as it is, except a preset you saved.

### Pan rate

<!-- key: syn-prat -->
Pan rate — the knob inside PAN: how many times a second it swings there and back.
0.1 takes ten seconds. Does nothing while PAN is 0.

### What a string, a bell and a drum have in common

Strike a thing and it shakes in several ways at once, each with a pitch of its own. A string's pitches are one, two, three, four times the lowest, and the ear melts them into a single note. A bar, a skin or a plate has them in other places, and that is why a gong does not sound like a piano.

BODY has seven of them. To try them, put PRST on piano, and set DEC to about 5 and STRK to 0. Then turn BODY and play one key at a time. These are the first overtones of each, the key being 1:

- string: 1, 2, 3, 4, 5, 6
- bar: 1, 2.76, 5.40, 8.93, 13.3
- tube: 2, 2.99, 4.17, 5.56, 7.13
- bell: 0.5, 1, 1.18, 1.51, 2, 2.51, 2.66, 3.01, 4.17
- drum: 1, 1.59, 2.14, 2.30, 2.65, 2.92
- plate: 1, 1.72, 2.33, 3.90, 4.09
- ball: 1, 1.94, 3, 4.18, 5.48

STRK is where you strike. What that means depends on the body, and at 0 every overtone is there in full:

- On a bar or a tube it is how far from the end. 0.5 is the middle, where every second overtone stands still.
- On a drum or a plate it goes from the rim, just above 0, to the middle at 0.5. A drum struck in the middle keeps only the overtones that move there, and thuds.
- On a bell it is how far round the rim from your ear, and on the ball how far round from the side you listen at.

As on the string, a third of every overtone is always left, so that none goes quite silent.

The figure shows the difference too. A string's overtones close it into one shape. The others never meet again, so in the Takens and Stereo models the line weaves on and on. For the plate and the ball, the Vibrating Shapes model draws how each overtone bends them.

The bar, the drum, the plate and the ball are computed from the physics of an ideal one. The tube is the same bar from its fourth overtone up, [which is where a tubular bell's note comes from](https://en.wikipedia.org/wiki/Tubular_bell). The bell is [one that was measured](https://en.wikipedia.org/wiki/Strike_tone). Real ones differ a little, and a real drum has air under its skin that moves the low overtones.

## Wave · FM · Fan

<!-- key: synth-wave -->
Wave · FM — two layers.
WAVE is an oscillator of the SHP shape and WAV2 a second one of the same shape, DET2 cents away.
FM is a sine modulated by another, the electric piano: RATO is the modulator's pitch, INDX how deep, IDEC how fast that fades.
Each is silent while its level is 0.
FAN is not theirs: it spreads the notes of a chord from left to right.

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
- <!-- key: syn-shape=outline --> outline — a closed curve gone round: where it is across is the left, and up the right. The model's own, the loop that HOLD has a flow on, or the frozen one. Turn the model to change the tone. Silent while there is neither
- <!-- key: syn-shape=frozen --> frozen — a moment of any sound, gone round and round at the pitch of the key. FREEZE takes it. Silent until then

### Outline

<!-- key: syn-outl -->
Outline — the frozen curve that SHP's outline position plays, as text. FREEZE writes it; to pass a curve on, copy it and paste it here on another rack.
Empty, the model's own curve is played as it changes, and the field says "model", or "none" when the model has none to give.
The numbers before the dot are its strongest harmonics. After a ~ comes the second curve, which switch B keeps for MORPH. SHP's reset empties it.

<!-- key: syn-outl-why -->
Now: {why}

### Freeze

<!-- key: syn-frz -->
Freeze — keeps the closed curve on the screen as the outline the Keys play, whatever model comes after. It turns SHP to outline, or PRST if both waves are off.
On Quad Embedding, Takens and Sound Tube, hold a chord first: its figure is closed and kept.
Press again to let go. On those three, a press while a chord sounds takes the new figure instead.
Grey while the model has no closed curve; this tooltip then says why.
With SHP at frozen it takes the sound at RACK L and R instead: about half a second, played by the Keys at any pitch. Press again to let go. It is not in links or saved presets.

### Freeze B

<!-- key: syn-frzb -->
Freeze B — keeps the closed curve on the screen as the second outline, the one MORPH goes to. It works as Freeze does, and a second press lets go.
With only the first one frozen MORPH goes to the model on the screen, so you need this for two figures of sound, or to keep both.
Freeze a curve here alone, and MORPH goes from the model on the screen to it.

### Wave level

<!-- key: syn-wave -->
Wave level — the outer knob: how much of the first oscillator is in the sound. SHP is its shape. MORPH, the knob inside it, is for SHP at outline.

### Morph

<!-- key: syn-mrph -->
Morph — the knob inside WAVE: with SHP at outline, how far the Keys' curve has gone from one shape to another. You see and hear it change while a key is held.
0 is the outline there is without it, and 1 the curve switch B keeps, or with only Freeze on the model on the screen.
Both waves follow it. With nothing frozen it does nothing: there is only one curve. The LFO, Wander and AFTR move it at mrph.
PRST turns it back to 0, except a preset you saved.

### Second wave level

<!-- key: syn-wav2 -->
Second wave level — how much of the second oscillator is in the sound: the shape SHP says, DET2 cents from the key.
It needs no WAVE to sound, but the two together are what beats and thickens.

### Second wave detune

<!-- key: syn-det2 -->
Second wave detune — how far the second wave is from the key you press: a little makes the sound thick, 1200 is an octave up.
In cents: 700 is a fifth.
Silent while WAV2 is 0. With WAVE up too, a few cents make a slow beating that is faster on higher keys.

### FM level

<!-- key: syn-fm -->
FM level — how much of the metallic, bell-like FM sound there is.
FM is one wave shaking the pitch of another very fast.
At 0 RATO, INDX and IDEC do nothing.

### Ratio

<!-- key: syn-rato -->
Ratio — the character of the FM sound: whole numbers are musical, halves ring like a bell. It needs FM above 0.
The modulator's frequency over the note's.
Needs FM and INDX up.

### Index

<!-- key: syn-indx -->
Index — how bright and harsh the FM sound starts: 0 is a plain, soft tone. It needs FM above 0.
It is how deep the modulation starts.
Needs FM up. It fades over IDEC, so listen at the start of the note.

### Index decay

<!-- key: syn-idec -->
Index decay — how long the FM sound keeps its bite, in seconds: short is a click on a pure tone. It needs FM above 0.
It is how fast the modulation fades.
Needs FM and INDX up.

### Fan

<!-- key: syn-fan -->
Fan — spreads the notes held together from left to right, the lowest on the left and the highest on the right, as on a piano.
You need two notes or more: one alone stays in the middle. It moves nothing by itself, so a figure that stands still goes on standing still.
PRST leaves it as it is, except a preset you saved.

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
Noise tone — how high the puff of noise is: low is a felt thump, high a click. It needs NOISE above 0.
Where the burst is centered, in multiples of the note.
Needs NSE up, and is easiest to tell with a long NDEC.

### Noise decay

<!-- key: syn-ndec -->
Noise decay — how long the puff of noise lasts, in seconds: a tick at the bottom, a breath at the top. It needs NOISE above 0.
Needs NSE up.

## Filter · Tune

<!-- key: synth-filter -->
Filter — a lowpass on each note that opens at BRGT times the note and closes towards DARK times it over FDEC: a plucked string brightest at the pluck.
RESO is its resonance.
At 48, where the piano has both, it is wide open and hardly heard. Turn DARK down first.
TUNE and the SCAL and ROOT rings are not the filter's: they tune every note to exact ratios, so that a chord's figure stands still.

### Bright

<!-- key: syn-brgt -->
Bright — how bright the note is when it starts: high is sharp, low is muffled from the first.
Where the filter opens at the strike, in multiples of the note.
With DARK lower the note closes over FDEC; with DARK higher it opens instead, a slow swell.

### Dark

<!-- key: syn-dark -->
Dark — how muffled the note becomes as it rings: low is dull, high stays bright.
Where the filter settles, in multiples of the note.
The same as BRGT is no sweep at all, and FDEC then does nothing.

### Filter decay

<!-- key: syn-fdec -->
Filter decay — how long the note takes to go from bright to dark, in seconds.
From BRGT to DARK.
Does nothing while the two are the same, as they are on every preset but harpsichord.

### Resonance

<!-- key: syn-reso -->
Resonance — adds a whistle that slides down as the note darkens.
It is the filter's peak at its cutoff.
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
Decay — how long the note takes to die down to SUS, in seconds.
It is the time constant of the fall, at C3.
At SUS 1 there is no fall and it does nothing.

### Key tracking

<!-- key: syn-ktrk -->
Key tracking — how much sooner high notes die away than low ones: 1 is like a piano, 0 the same everywhere.
1 halves DEC every eighteen semitones up from C3.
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
Phase — how a key struck again joins the note still ringing: it can add to it or partly cancel it. It needs RSTK on stack.
Where it starts against that note, in degrees of its fundamental.
Works only with RSTK on stack, and on a note that still rings.
0 reinforces the fundamental, 180 cancels it, and the sharper overtones land wherever the stretch takes them.

## Tuning

Three controls beside the filter move the notes from a piano's equal temperament towards exact ratios: TUNE, SCAL and ROOT.
With a chord held in the Takens model, the figure keeps changing at TUNE 0 and stands still at TUNE 1.
It works on the Keys, the arpeggiator, the Player and the Matrix, but not on the Drums.

### Tune

<!-- key: syn-tune -->
Tune — makes chords purer: 0 is the usual tuning, 1 the exact ratios SCAL has, with no beating.
0 is equal temperament.
You need two notes or more to hear or see it. Notes already held follow the knob.
Presets leave it as it is, except one you saved, which keeps it.

### Scale

<!-- key: syn-scal -->
Scale — the outer ring: which pure tuning TUNE moves the notes to. Does nothing while TUNE is 0.
ROOT is the knob inside it, with its setting on the display.

- <!-- key: syn-scal=5lim --> 5-limit — the simplest thirds and fifths, 5:4 and 3:2: a major chord is 4:5:6
- <!-- key: syn-scal=pyth --> Pythagorean — every note from pure fifths, 3:2, and thirds a little wide, 81:64
- <!-- key: syn-scal=7lim --> 7-limit — the same thirds and fifths, and a seventh of 7:4, so a seventh chord is 4:5:6:7
- <!-- key: syn-scal=mean --> quarter-comma meantone — pure major thirds from slightly narrow fifths, so a fifth still drifts at TUNE 1
- <!-- key: syn-scal=harm --> harmonic series — the overtones 16 to 32 of one low note: every chord melts into a single sound, over a root that stays
- <!-- key: syn-scal=supr --> Carlos super just — the 7-limit thirds and fifths with the overtones 11, 13 and 17 for the notes between, so rich chords stand still too
- <!-- key: syn-scal=lmy --> Well-Tuned Piano — nothing but pure fifths and sevenths, 3:2 and 7:4, and no thirds: for long, slow drones. Two of its keys sound lower than the ones to their left
- <!-- key: syn-scal=wrk3 --> Werckmeister III — an old organ tuning in which every key can be played and each has a color of its own. Set ROOT to C

### Root

<!-- key: syn-root -->
Root — the knob inside the SCAL ring: the note the ratios are counted from, which stays at its usual pitch. Does nothing while TUNE is 0.

- <!-- key: syn-root=chord --> chord — the lowest note held, worked out again each time a note is struck

<!-- key: syn-root-key -->
{key} — the ratios are counted from {key}, whatever is played: right for a piece that stays in that key

### Why a chord drifts

A chord sounds smooth when its notes vibrate in simple ratios. In a major chord the ratio is 4:5:6: while the lowest note swings four times, the others swing exactly five and six times, and then all three are back where they began.

A piano cannot have that on every key at once, so its octave is cut into twelve equal steps and every interval but the octave is a little off. This is equal temperament. Its fifth is off by a fiftieth of a semitone, which nobody minds, and its major third by a seventh of one.

You can see the difference. The Takens, Quad and Polar models draw the sound as a figure. In exact ratios the sound repeats perfectly, so the figure is traced over itself and stands still. In equal temperament the notes never quite come back together, and the figure keeps changing shape.

[A held C major chord in the Takens model](https://chaosrack.magnetosphere.net/#takens&p.tau=92&p.win=70&p.smooth=1&p.gain=8&lw=3&gs=0&ar=0&rot=20,-45,0&yz=sine&mx=rl.cl:0,rr.cr:0,rl.ky,rr.ky&midi=TVRoZAAAAAYAAAABAeBNVHJrAAAAHgCQMEYAkDRGAJA3RqOTbIAwAACANAAAgDcAAP8vAA) opens with TUNE at 0. Press Play on the Player, watch the figure change, then turn TUNE up to 1 and it stops.

With ROOT on chord:

- The lowest note held keeps its usual pitch and the others are tuned to it.
- When you strike a note, the root is worked out again. Notes still held glide to their new pitch in 60 milliseconds, without a click.
- Letting go of keys does not move the rest, so a chord stays in tune while your fingers leave it.
- A note already let go rings out at the pitch it had.
- The arpeggiator counts from the lowest key held for it.
- The Matrix counts from the Keys' chord while one is held, and otherwise from the C on its bottom row. A pad already struck keeps its pitch, unless WAVE is on syn.

For a tune with one note at a time, set ROOT to its key. On chord every single note is its own root, so nothing moves.

Some sounds drift whatever TUNE says, because their own parts are not in exact ratios. Turn these to 0 for a figure that stands still: UNI, which sets two strings slightly apart; INHM, which stretches a string's overtones as a real one's are; and DPTH, the LFO. DET2 moves the second wave off the key, so keep WAV2 at 0 or DET2 at a whole octave. The sine, tri, sqr, saw and organ presets have none of this. The piano has both UNI and INHM.

The Pythagorean figure stands still too, but its thirds are not simple ratios, so it is a much denser one.

The scales are published ones. 5-limit is Ellis's Duodene, from his translation of Helmholtz's On the Sensations of Tone. Pythagorean is Henri Arnaut de Zwolle's. Both, and the 7-limit "First 12-note Highschool scale", are in the [Scala scale archive](https://www.huygens-fokker.org/scala/downloads.html). Meantone is Pietro Aaron's of 1523, also there, with its minor sixth moved to a pure 8:5. The harmonic series and Super Just are two of Wendy Carlos's, and Werckmeister III is the best known of the organ builder Andreas Werckmeister's, of 1681: these too are in the archive. The Well-Tuned Piano is the tuning of La Monte Young's piece of that name, which [Kyle Gann worked out by ear](https://www.kylegann.com/wtp.html). There the root is E flat, so set ROOT to d♯.

The harmonic series has some notes far from where you expect them. Counted from C, the eleventh harmonic lies halfway between F and F sharp, and there is no pure fourth, because no harmonic is one.

## Stereo

Three controls make the Keys different on the left and the right: CHOR and PAN beside the String, and FAN beside the FM. With all three at 0 both sides are the same.

- CHOR makes each note wider and fuller. The sides differ by a slowly drifting copy of the notes.
- PAN carries the whole sound from side to side.
- FAN gives each note of a chord its own place, and leaves it there.

They change the picture as well. The Stereo Embedding draws the left against the right. When both are the same it can only draw a flat figure, and head on that is a single slanted line. With any of the three up the two sides differ and the figure opens.

[A held C major chord in the Stereo Embedding](https://chaosrack.magnetosphere.net/#stereo&p.tau=92&p.win=70&p.gain=50&lw=2&gs=0&ar=0&z=95&rot=0,0,0&yz=sine&ytn=1&yfn=1&mx=rl.cl:0,rr.cr:0,rl.ky,rr.ky&midi=TVRoZAAAAAYAAAABAeBNVHJrAAAAHgCQMEYAkDRGAJA3RqOTbIAwAACANAAAgDcAAP8vAA) opens with FAN and TUNE at 1. Press Play on the Player. Turn FAN down to 0 and the figure closes to a line. Then turn CHOR up instead.

What each does to a figure that TUNE has made stand still:

- FAN opens it, and it still stands still.
- PAN turns it slowly, like a picture swinging on a nail. Seen head on, its shape and its size stay as they are.
- CHOR makes it breathe: it opens, closes and leans as the copy drifts. That is what a chorus is, so for a figure that keeps still leave CHOR at 0.

The Polar and Takens models listen to one signal, and that is the two sides added together until you turn their SRC. Added together the sides cancel what the chorus and the fan have put between them, so little changes. Turn SRC to L or R to hear with one ear, or to side for only what differs.

Good to know:

- Played on one speaker nothing goes missing. The chorus leaves the sum of the sides alone but for being a little quieter.
- The Mixer sends the Keys' left to SPK L, RACK L and MOD A, and their right to SPK R, RACK R and MOD B.
- With SPREAD on, each note goes whole to a row of its own, so RACK and MOD get the notes without CHOR, PAN and FAN. The speakers still have them.
- The echo and the reverb keep a note on its side.
- The arpeggiator's notes are fanned out by all the keys held for it.
- The Matrix is not changed by these, even with its WAVE on syn.

## Hear the shape

A sound is something that goes round and round: your eardrum is pushed out, pulled in, and pushed out again, hundreds of times a second. A closed curve goes round as well. So the Keys can play one. A point runs along the curve, once round for each turn of the note. How far it is to the side goes to the left speaker, and how far up goes to the right one.

[A tetrahedron turning on one held note](https://chaosrack.magnetosphere.net/#polyhedron&ar=1&rot=20,30,0&yz=outline&midi=TVRoZAAAAAYAAAABAeBNVHJrAAAADgCQMEaBlgCAMAAA_y8A) is ready to play. Press Play on the Player. The tone changes as the solid turns, because a different side of it faces you. Drag it with the mouse and you turn the tone by hand.

To try it on another model:

1. Turn PRST to outline.
2. Choose a model with a closed curve: Polyhedron, Chestahedron, Sacred Geometry, Torus, Lissajous, Graphic Artist, or Fourier Text with one single letter.
3. Play a key, and turn the model.

If nothing sounds, point at FREEZE. Its tooltip says why. A strange attractor, for one, needs HOLD turned up first: see "Hear a held loop" below.

What you hear:

- A circle is a pure tone, like a tuning fork. A corner is a sudden turn, and sudden turns sound bright. A square buzzes a little and a star more.
- Turning the shape changes the tone but hardly the loudness, and it never changes the pitch.
- A quarter turn in the plane of the screen swaps left and right.
- The screen draws what is near larger. The sound does not, and has the shape as it looks from far away.
- A Lissajous figure is played standing still, though the one on the screen may drift.
- Fourier Text writes a letter in one go, so the way back from its end to its start is heard with it.
- A solid is walked along all its lines without lifting the pen, going over some of them twice where it must.

### Hear a held loop

A strange attractor never comes back to where it was, so there is no curve to go round. HOLD changes that: it keeps the flow on one of the closed loops hidden in it, and the Keys play that loop.

[The Lorenz held on a loop](https://chaosrack.magnetosphere.net/#lorenz&ar=1&p.hold=0.5&yz=outline&midi=TVRoZAAAAAYAAAABAeBNVHJrAAAADgCQMEaBlgCAMAAA_y8A) is ready to play. Press Play on the Player.

- Once along the whole loop is one turn of the note, however many times the loop winds round before it closes. So every loop is in tune with the key you play.
- LOOP 1 is nearly always the plainest sound. A loop that goes round five times is usually strongest at five times the pitch of the key, so the higher ones sound higher and sharper, with the note itself as a hum below.
- The flow's own constants bend the loop, and the tone goes along with them. While a new loop is being looked for, the last one goes on. Where none is found the Keys are silent, and the tooltip of FREEZE says so.
- The whole loop is played from the first moment, also while the flow on the screen is still being caught.
- FREEZE keeps a loop as it keeps any outline, as its 24 strongest harmonics. That is as good as the loop itself for LOOP 1 to 4 of most flows. From 5 up the finest windings come out rounder, and on flows with sharp spikes, such as Hindmarsh-Rose, already at 1.

### Freeze a chord

Quad Embedding, Takens and Sound Tube draw the sound itself. For them to hear the Keys, light Keys at RACK L and RACK R in the Mixer. Hold a chord there and press FREEZE. The figure on the screen is now the outline, and one single key plays the whole chord again. It stays when you go to another model, and you can turn it.

The frozen figure is of the plain sound. The perspective of the fourth dimension, VIEW, and the smoothing, RND, are only for the drawing: they would add tones to the chord or take some of its notes away. So the frozen figure can look a little different from the one you saw, most of all with RND up.

A chord on a piano's tuning never quite repeats, as "Why a chord drifts" above says, so its figure has no end that meets its beginning. FREEZE looks for the shortest stretch that nearly does, and moves each note the little it takes to close it. For a major chord that is about a tenth of a semitone at most. A seventh chord can take a quarter. With TUNE at 1 there is next to nothing to move. A sound that does not repeat, such as noise, is refused.

A frozen outline goes into the link and into a saved preset. It is kept as its 24 strongest harmonics, so sharp corners come back slightly rounder, and a Torus of many lines loses its finer ones. A chord of plain sine tones makes the link about 60 letters longer, and a piano chord or a solid up to 340.

### From one shape to another

MORPH, the knob inside WAVE, goes from one curve to a second while you hold a key.

[A circle and a star](https://chaosrack.magnetosphere.net/#stereo&p.tau=92&p.win=70&p.gain=50&lw=2&gs=0&ar=0&z=95&rot=0,0,0&yz=outline&ymph=0.5&ylt=mrph&yld=1&ylr=0.2&yol=1.2ABBP-H_H_AA~1.2ABBH_P-P-H_DH_F9KBH_CH_I5I5H_DH_H5IFH_CH_IDIDH_DH_H0IKH_CH_IHIHH_DH_H-IAH_CH_IAIAH_DH_H7IDH_CH_ICICH_DH_H-IAH_CH_IAIAH_DH_H9IBH_CH_IBIBH_IH_H-IAH_CH_IAIAH_IH_H-IAH_CH_IAIAH_&mx=rl.cl:0,rr.cr:0,rl.ky,rr.ky&midi=TVRoZAAAAAYAAAABAeBNVHJrAAAADgCQMEaBlgCAMAAA_y8A) is ready to play, with the picture drawn from the sound. Press Play on the Player: the LFO goes from the one to the other and back every five seconds. Turn DPTH to 0 to do it by hand.

With one press of FREEZE:

1. Turn PRST to outline, choose a model with a closed curve and press FREEZE. That is the shape at MORPH 0.
2. Choose another model, or turn this one's knobs. That is the shape at 1, and it follows the model.
3. Hold a key and turn MORPH.

To keep both, press switch B beside Freeze on the second one. Two chords need that, because Quad Embedding, Takens and Sound Tube have a curve only at the moment you press: hold one chord and press Freeze, hold the other and press B.

- To have it move by itself, set DEST over the keys to mrph, MORPH to 0.5 and DPTH to 1: it then goes from end to end and back at the speed of LFO. Wander has mrph as well, and AFTR moves it by how hard you press.
- Halfway, every point is halfway between its places on the two curves. So a square turns into a star without a jump, and each harmonic grows or fades by itself.
- The rack first lines the two up. The second is gone round from the place where it lies nearest to the first, and the other way round if that is nearer. Otherwise the two would cancel, and the sound would go thin in the middle.
- The loudness and the pitch stay the same all the way. A figure frozen from a chord sounds as that chord, so going to one is notes fading in.
- To see it, choose the Stereo Embedding and look at it head on, with left and right as at the end of "Left, right and the effects".
- Each note is up to twice the work while there are two curves, so very many notes at once give way to one another sooner.

Both curves go into the link and into a saved preset. The second makes a link longer by as much as the first.

### Freeze any sound

1. In the Mixer, light what you want to take at RACK L and RACK R: the Keys, the drums, a generator, or the capture for a sound from outside.
2. Turn SHP to frozen, or PRST if both waves are off.
3. Press FREEZE while it sounds.

The Keys now play that moment, over and over, for as long as you hold a key. It is the last half second or so, its end laid over its beginning, so that it goes round without a click, and one that was dying away is held level. Left and right are taken together.

The rack finds the lowest note in it, and that key plays it as it was. A sound with no clear note, such as a drum or a noise, is at middle C. An octave higher it goes round twice as fast, as a tape would.

The filter, the envelope, TUNE and the LFO work on it as on any other wave. A note already sounding keeps the sound it began with when you freeze another.

A frozen sound is not in a link, a saved preset or a scene: it would be too long. Those keep SHP at frozen, and the Keys are silent there until you press FREEZE. The rack you froze it on keeps it until you let go of it or close it.

### Left, right and the effects

The filter, the envelope and TUNE work on an outline as on any other wave. The controls that part the sides turn or smear the picture:

- PAN and FAN turn it in its plane. The shape stays as it is.
- CHOR blurs it. The shape breathes and no longer closes, so leave CHOR at 0 for a clean picture.
- With SPREAD on, and on the Matrix's pads, only the middle of left and right is heard, so there is no picture.

To see the sound draw the shape, connect left and right to the X and Y inputs of an oscilloscope. Or stay in the rack: freeze the outline, choose the Stereo Embedding and look at it head on. Bright corners come out a little rounded there, and on high notes more so, because sounds too high to hear are left out.
