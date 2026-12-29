# Effects

## Effects

<!-- key: effects -->
Effects — changes the sound the rack is making while it plays: the radio, your songs, the instruments, the other programs of the machine, or all of it. This bay is for sound. The effects for the video are on Picture, in the Video bay.
What you hear is the changed sound in place of the plain one, and the models and meters draw it. All of it is off as the panel opens.
There are no switches. SOURCE says which sound goes through, and each effect has one knob that turns it on: the first of its knobs, with the effect's name on it.
At the end of its travel, or in the middle where it goes both ways, the readout says off, and then the effect costs nothing. The middle button beside it turns it off, and on again where it was. Lines show which knobs are of one effect.
The sound goes through the Wobbulator beside it first, then DRIVE, FOLD and VOWEL, then ECHO and REVERB, and then through Sweep, Crush, Blend and Freeze. SOURCE, WET and LEVEL here are for all of them.
These knobs are apart from the ones of the same names in the Synth bay and the Voice module, which work on the notes alone. With both up, a note goes through both.

### Source

<!-- key: fx-src -->
Source — which sound the effects are on. The others pass as they are. A sound still has to be on the speakers, at its pins on the Mixer, to be heard.
For the machine's sound this page has to be open on that machine, from `chaosrack serve --audio` with pactl there.
Where it can not be had the display says so, and system does nothing. The programs then play to a sink nobody hears, this page plays what it captures of them, and its own sound stays on the speakers, so none of it goes round. It is as loud as the SOUNDS pins on the Mixer's two SPK rows.
Turn past these places and nothing changes: the machine is rewired once the knob has stood there for a moment. Any other place puts it back, and so does stopping the server. No link and no Reset All rewires it.

- <!-- key: fx-src=off --> off — no sound goes through, whatever the knobs of the effects say. The rack opens like this
- <!-- key: fx-src=all --> all — everything the speakers play, and everything the rack's signal has in it: the capture and the generators are drawn changed too, though they may not be heard
- <!-- key: fx-src=system --> system — what the other programs on this machine play, a browser or a music player, alone. What the rack itself plays passes as it is
- <!-- key: fx-src=both --> all and system — the two together
- <!-- key: fx-src=radio --> radio — the station or the song playing, or the stream the page was opened with
- <!-- key: fx-src=keys --> keys — the Keys
- <!-- key: fx-src=drums --> drums — the Drums
- <!-- key: fx-src=matrix --> matrix — the Matrix's own notes. What it plays on the Keys and the Drums is theirs
- <!-- key: fx-src=looper --> looper — the Looper's four layers, each by itself
- <!-- key: fx-src=scene --> scene — a playing scene's own sound

### Level

<!-- key: fx-gain -->
Level — how loud the changed sound is. Some effects make it louder and some quieter, and this evens it out. 1 leaves it as it is.

### Wet

<!-- key: fx-wet -->
Wet — how much of what you hear is the changed sound. At 1 it is all of it, at 0 the plain sound alone, and between them some of each.

### Drive

<!-- key: fx-driv -->
Drive — turns the sound up until its peaks are flattened, as an amplifier does. It gets thicker and rougher. At 0 it is off.

### Fold

<!-- key: fx-fold -->
Fold — turns the peaks back down instead of cutting them off, again and again as it goes up. The sound gets bright and metallic. It comes after DRIVE. At 0 it is off.

### Vowel

<!-- key: fx-vowl -->
Vowel — puts a mouth over the sound, so that it sings a vowel. MOUTH says which. At 0 it is off.

### Mouth

<!-- key: fx-mout -->
Mouth — the vowel: ah at 0, eh in the middle and ee at 1. Does nothing while VOWEL is off.

### Echo time

<!-- key: fx-etim -->
Echo time — how many seconds after the sound its echo comes.

### Feedback

<!-- key: fx-efbk -->
Feedback — how much of each echo is echoed again. At 0 there is one, and near the top they go on for a long time. They always die away.

### Echo

<!-- key: fx-echo -->
Echo — how loud the echoes are beside the sound. At 0 it is off.

### Size

<!-- key: fx-vsiz -->
Size — how many seconds the reverb rings: a small room at the bottom, a cathedral at the top. A new size is made once the knob has been still for a moment.

### Reverb

<!-- key: fx-verb -->
Reverb — how loud the room around the sound is. At 0 it is off.

## Wobbulator

<!-- key: wobbulator -->
Wobbulator — makes the sound metallic, glitchy and very strange. It hears how high the sound is, makes a new tone from that, and combines the two.
It is a software analog of the Frequency→Voltage→Frequency converter with balanced modulator designed at bunkerofdoom.com (hardware built 1984). Left and right go through one each.
The first of the effects, on the sound of SOURCE beside it. To see what it does, choose the Spectrogram. While it is on, its knobs are on the Mod matrix as well.

### Wave

<!-- key: fvf-wave -->
Wave — the shape of the new tone, and so how it sounds. It is the carrier's waveform.

- <!-- key: fvf-wave=off --> off — the wobbulator is off, wherever MIX is
- <!-- key: fvf-wave=0 --> square — hollow
- <!-- key: fvf-wave=1 --> pulse — a thin buzz. DUTY is how thin
- <!-- key: fvf-wave=2 --> sub/2 — a square an octave lower

### Mod

<!-- key: fvf-mod -->
Mod — how the new tone and the sound are combined. It is the modulator's topology.

- <!-- key: fvf-mod=0 --> ring — the two multiplied (four-quadrant). It clangs like a bell
- <!-- key: fvf-mod=1 --> AM — the tone turns the sound up and down (balanced), which keeps more of the original

## Sweep

<!-- key: sweep -->
Sweep — three effects that a slow wave moves by itself, a row each: a filter, a phaser and a flanger. The first knob of a row turns its effect on.
They come after the Effects module and the Wobbulator, on the same SOURCE and with the same WET, and need neither of them on. The sound goes through the modules of the bays in this order: Sweep, Crush, Blend, Freeze, and through each effect by effect.
While an effect is on, its knobs are on the Mod matrix, by its first letters: FLT, PHS and FLG here. A route never turns on an effect that is off.

### Filter

<!-- key: fx-flt-type -->
Filter — lets only part of the sound through, and which part goes slowly up and down. It is the "wah" of a synthesizer.

- <!-- key: fx-flt-type=off --> off — the sound passes as it is
- <!-- key: fx-flt-type=0 --> low — what is below FREQ. The sound gets dark and opens up again
- <!-- key: fx-flt-type=1 --> band — what is around FREQ, thin as a telephone
- <!-- key: fx-flt-type=2 --> high — what is above FREQ. The bass goes

### Filter frequency

<!-- key: fx-flt-freq -->
Filter frequency — where the filter's edge is, in hertz, in the middle of its sweep.

### Resonance

<!-- key: fx-flt-reso -->
Resonance — how much the filter rings at its edge. Low is smooth. High whistles as it sweeps.

### Filter rate

<!-- key: fx-flt-rate -->
Filter rate — how many times a second the edge goes up and down.

### Filter depth

<!-- key: fx-flt-dpth -->
Filter depth — how far it goes: at 1 three octaves up and three down, at 0 it stays at FREQ.

### Phaser rate

<!-- key: fx-phs-rate -->
Phaser rate — how many times a second the gaps go up and down.

### Phaser

<!-- key: fx-phs-dpth -->
Phaser — three narrow gaps move through the sound. It swirls, as an old electric piano or a jet far away does. The knob is how far they go: at 1 two octaves up and two down, at 0 they stand still, and below that it is off.

### Phaser feedback

<!-- key: fx-phs-fbk -->
Phaser feedback — how much of the result goes round again. The more, the sharper and more vocal it is.

### Phaser frequency

<!-- key: fx-phs-freq -->
Phaser frequency — where the middle gap is, in hertz, in the middle of its way.

### Phaser width

<!-- key: fx-phs-wide -->
Phaser width — how far apart left and right are. At 0 the gaps move alike, at 1 the ones on the left are up when the ones on the right are down.

### Flanger rate

<!-- key: fx-flg-rate -->
Flanger rate — how many times a second it goes up and down.

### Flanger

<!-- key: fx-flg-dpth -->
Flanger — adds the sound to itself a few thousandths of a second late, and how late keeps changing. It whooshes like a plane going over. The knob is how far it goes: at 0 it stands still and the sound is only hollow, and below that it is off.

### Flanger feedback

<!-- key: fx-flg-fbk -->
Flanger feedback — how much of the result goes round again. High sounds like a metal pipe.

### Flanger time

<!-- key: fx-flg-time -->
Flanger time — how late the copy is on average, in thousandths of a second. Short is thin and sharp, long is a chorus.

### Flanger width

<!-- key: fx-flg-wide -->
Flanger width — how far apart left and right are, as WIDE on the phaser.

## Crush

<!-- key: crush -->
Crush — three effects that take the sound to pieces, a row each: a bit crusher, a frequency shifter and a stutter. The first knob of a row turns its effect on.
They come after Sweep, on the bay's SOURCE and with its WET. On the Mod matrix they are CRU, SHF and STU.

### Crush, the bits

<!-- key: fx-cru-bits -->
Crush — the sound is made of few steps and few samples, as an old computer's or game's was. It is rough and buzzes.
The knob is how many bits there are, twice as many steps for each: 1 is only up, down and nothing, 12 is hard to tell from the original, and below 1 it is off. The steps are measured against the sound's own loudness, so quiet sound is crushed as much as loud sound.

### Crusher rate

<!-- key: fx-cru-rate -->
Crusher rate — how many samples a second are kept. Low brings in high tones that were never played.

### Shift

<!-- key: fx-shf-hz -->
Shift — moves every tone in the sound by the same number of hertz, up or down. Notes go out of tune with themselves and sound like bells or robots. A few make the sound beat slowly, and a hundred or more make it metallic. In the middle, at 0, it is off. That is not a new pitch: PITCH, on Blend, does that.

### Shifter feedback

<!-- key: fx-shf-fbk -->
Shifter feedback — how much of the result is shifted again, a moment later. Each echo is further away than the last, so it climbs or falls without end.

### Stutter time

<!-- key: fx-stu-time -->
Stutter time — how long a piece is, in seconds. Very short pieces turn into a tone.

### Stutter

<!-- key: fx-stu-reps -->
Stutter — a short piece of the sound plays, is repeated, and then the next piece is taken. The knob is how many times each piece is heard. Below 2 it is off.

## Blend

<!-- key: blend -->
Blend — four effects that mix something else into the sound: the Keys, the running model, tuned strings, and another pitch of the sound itself. The vocoder has the first column. The others have a row each.
They come after Crush, on the bay's SOURCE and with its WET. On the Mod matrix they are VOC, MDL, STR and PIT.

### Model

<!-- key: fx-mdl-dpth -->
Model — multiplies the sound by the signal of the model that is running, which is what Model Out plays. Each model sounds different: a chaotic one tears the sound, a steady one makes it ring. The knob is how much: at 1 only the multiplied sound is heard, below that some of the plain sound is left, and at 0 it is off.
The model does not have to be on the speakers. SPD, on the model's own panel, is how fast its signal runs, and changes this effect the most. LVL there makes no difference. A model without a signal leaves the sound as it is.

### Model signal

<!-- key: fx-mdl-sig -->
Model signal — which two of the model's three outputs MODEL uses, the first on the left and the second on the right.

- <!-- key: fx-mdl-sig=0 --> xy — X on the left and Y on the right
- <!-- key: fx-mdl-sig=1 --> yz — Y on the left and Z on the right
- <!-- key: fx-mdl-sig=2 --> zx — Z on the left and X on the right

### Vocoder

<!-- key: fx-voc-mix -->
Vocoder — the Keys speak with the sound: a voice on the radio becomes a talking synthesizer that sings the notes you hold. Sounds with a lot in them, such as a sawtooth, are the clearest. The knob is how much of it there is over the plain sound: at 1 it is all you hear, and at 0 it is off.
While no key sounds, it plays the last chord held by itself, C major at first. The Keys are still heard beside it, unless they are taken off the speakers on the Mixer.

### Formant

<!-- key: fx-voc-frmt -->
Formant — makes the voice smaller, to the right, or bigger, to the left. The notes stay the same.

### Response

<!-- key: fx-voc-resp -->
Response — how fast it follows, in seconds. Short is clear speech, long smears the words together.

### Strings

<!-- key: fx-str-ring -->
Strings — the sound sets six strings ringing, tuned to the chord held on the Keys, and to C major before one was held. Drums turn into chords. A chord let go stays until the next. The knob is how many seconds the strings ring on, and below 0.2 it is off.

### String tone

<!-- key: fx-str-tone -->
String tone — how bright they are. Low is a soft hum, high is wire.

### Pitch

<!-- key: fx-pit-tune -->
Pitch — plays the sound higher or lower at the same speed, by so many semitones, up to an octave either way. In the middle, at 0, it is off.

### Harmony

<!-- key: fx-pit-harm -->
Harmony — a second note beside the sound, so many semitones from it: 7 is a fifth, 12 an octave. The small knob says what it is counted from. In the middle, at 0, there is none. It is heard with PITCH off as well.

### Harmony from

<!-- key: fx-pit-from -->
Harmony from — the small knob of HARMONY: what the second note is counted from. Say a C comes in and HARMONY is at 7, so C and G are heard. Now turn PITCH up to 2, which makes the C a D. With PITCH or HARMONY off, both places sound the same.

- <!-- key: fx-pit-from=0 --> pitch — from the note PITCH gives: the G goes up to A, and the two stay a fifth apart
- <!-- key: fx-pit-from=1 --> sound — from the sound as it comes in: the G stays where it is while the other moves, so turning PITCH changes the chord

## Freeze

<!-- key: freeze -->
Freeze — three effects that remember the sound: one holds a moment of it, one scatters it in grains, and one plays it off a tape. FREEZE, GRAINS and TAPE turn them on. The tape's other knobs are the rest of the bottom row.
They come last in the bays, after Blend, on the SOURCE and with the WET of the Effects module. On the Mod matrix they are FRZ, GRN and TAP.

### Freeze a moment

<!-- key: fx-frz-evry -->
Freeze a moment — on hold, the sound of right now goes on and on like a held chord, whatever comes after. Further up it takes a new moment every so many seconds. At the bottom it is off. The middle button beside it is the one to play: a press holds this moment, another lets go. In silence it waits for a sound.

### Freeze mix

<!-- key: fx-frz-mix -->
Freeze mix — how much of the held sound there is. At 1 it is all you hear, below that the sound goes on under it.

### Grain size

<!-- key: fx-grn-size -->
Grain size — how long a piece is, in thousandths of a second.

### Density

<!-- key: fx-grn-dens -->
Density — how many pieces begin each second. Few are drops, many are a cloud.

### Spray

<!-- key: fx-grn-spry -->
Spray — how far back the pieces are taken from by chance. At 0 all are of the sound just now, at 1 from up to a second and a half ago.

### Grain tune

<!-- key: fx-grn-tune -->
Grain tune — plays the pieces higher or lower, in semitones.

### Grains

<!-- key: fx-grn-mix -->
Grains — plays the last second or two again as a cloud of short pieces. A melody turns into a shimmer. The knob is how much of what you hear is grains, and at 0 it is off.

### Grain width

<!-- key: fx-grn-wide -->
Grain width — how far to the left and the right the pieces are. At 0 all are in the middle.

### Tape

<!-- key: fx-tap-play -->
Tape — the sound comes off a tape that does not run quite evenly. The button in the middle starts it and takes it off, and the ones above and below go a place up and down.

- <!-- key: fx-tap-play=off --> off — no tape
- <!-- key: fx-tap-play=run --> run — it runs, with WOBBLE
- <!-- key: fx-tap-play=stop --> stop — it slows down to a stop and is silent. Back on run it runs up again and is at what plays now
- <!-- key: fx-tap-play=back --> back — it runs backwards, a piece at a time, so it never falls far behind

### Wobble

<!-- key: fx-tap-wobl -->
Wobble — how unevenly it runs. A little is an old cassette, a lot makes you seasick.

### Wobble rate

<!-- key: fx-tap-rate -->
Wobble rate — how many times a second the pitch goes up and down.

### Tape time

<!-- key: fx-tap-time -->
Tape time — how many seconds the tape takes to run down on stop, and how long the pieces are that it plays backwards.

### Names of the effects' switches

<!-- key: effect-names -->
The effects had switches once. They have no part on the panel any more, but links, scenes and scripts can still set them by their names, to 1 or 0: `fx-on`, `fvf-fx`, `fx-flt-on`, `fx-phs-on`, `fx-flg-on`, `fx-cru-on`, `fx-shf-on`,
`fx-stu-on`, `fx-mdl-on`, `fx-voc-on`, `fx-str-on`, `fx-pit-on`, `fx-frz-on`, `fx-grn-on`, `fx-tap-on`, `fx-tap-stop`, `fx-tap-back`, `fvf-rout`, `vfx-mir-on`, `vfx-key-on`, `vfx-col-on`, `vfx-edg-on`, `vfx-fbk-on` and `vfx-trl-on`.
Each turns its effect's knob to off, or on where it was last, and says which it is.

### Buttons beside an effect's knob

<!-- key: trio.effect -->
The three buttons beside a knob that turns an effect on, from the top.

- <!-- key: trio.effect=0 --> up — the next place up
- <!-- key: trio.effect=1 --> on or off — lit while the effect is on. Off, and on again where it was
- <!-- key: trio.effect=2 --> down — the next place down, and off after the last

<!-- key: trio.effect-list -->
The same buttons beside a knob that is a choice.

- <!-- key: trio.effect-list=0 --> up — the next choice
- <!-- key: trio.effect-list=1 --> first — the one the rack opens with
- <!-- key: trio.effect-list=2 --> down — the choice before
