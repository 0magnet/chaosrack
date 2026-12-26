# Effects

## Effects

<!-- key: effects -->
Effects — changes the sound the rack is making while it plays: the radio, your songs, the instruments, or all of it. Nothing on the system has to be set up for it.
What you hear is the changed sound in place of the plain one, and the models and meters draw it. It is off as the panel opens.
The sound goes through the Wobbulator beside it first, then DRIVE, FOLD and VOWL, then ECHO and VERB, and then through Sweep, Crush, Blend and Freeze. SRC and WET here are for all of them.
These knobs are apart from the ones of the same names in the Synth bay and the Voice module, which work on the notes alone. With both up, a note goes through both.

### Source

<!-- key: fx-src -->
Source — which sound the effects are on. The others pass as they are. A sound still has to be on the speakers, at its pins on the Mixer, to be heard.

- <!-- key: fx-src=all --> all — everything the speakers play, and everything the rack's signal has in it: the capture and the generators are drawn changed too, though they may not be heard
- <!-- key: fx-src=radio --> radio — the station or the song playing, or the stream the page was opened with
- <!-- key: fx-src=keys --> keys — the Keys
- <!-- key: fx-src=drums --> drums — the Drums
- <!-- key: fx-src=matrix --> matrix — the Matrix's own notes. What it plays on the Keys and the Drums is theirs
- <!-- key: fx-src=looper --> looper — the Looper's four layers, each by itself
- <!-- key: fx-src=scene --> scene — a playing scene's own sound

### Wet

<!-- key: fx-wet -->
Wet — how much of what you hear is the changed sound. At 1 it is all of it, at 0 the plain sound alone, and between them some of each.

### On

<!-- key: fx-on -->
On — on, the sound of SRC goes through the effects whose knobs are up. Off, as the rack opens, it passes as it is and every knob stays where it is. ECHO and VERB start turned up a little, so there is something to hear at once. The Wobbulator has a switch of its own.

### Drive

<!-- key: fx-driv -->
Drive — turns the sound up until its peaks are flattened, as an amplifier does. It gets thicker and rougher. At 0 it is out of the way.

### Fold

<!-- key: fx-fold -->
Fold — turns the peaks back down instead of cutting them off, again and again as it goes up. The sound gets bright and metallic. It comes after DRIVE. At 0 it is out of the way.

### Vowel

<!-- key: fx-vowl -->
Vowel — puts a mouth over the sound, so that it sings a vowel. MOUTH says which. At 0 it is out of the way.

### Mouth

<!-- key: fx-mout -->
Mouth — the vowel: ah at 0, eh in the middle and ee at 1. Does nothing while VOWL is 0.

### Echo time

<!-- key: fx-etim -->
Echo time — how many seconds after the sound its echo comes.

### Feedback

<!-- key: fx-efbk -->
Feedback — how much of each echo is echoed again. At 0 there is one, and near the top they go on for a long time. They always die away.

### Echo

<!-- key: fx-echo -->
Echo — how loud the echoes are beside the sound. At 0 there are none.

### Size

<!-- key: fx-vsiz -->
Size — how many seconds the reverb rings: a small room at the bottom, a cathedral at the top. A new size is made once the knob has been still for a moment.

### Reverb

<!-- key: fx-verb -->
Reverb — how loud the room around the sound is. At 0 there is none.

## Wobbulator

<!-- key: wobbulator -->
Wobbulator — makes the sound metallic, glitchy and very strange. It hears how high the sound is, makes a new tone from that, and combines the two.
It is a software analog of the Frequency→Voltage→Frequency converter with balanced modulator designed at bunkerofdoom.com (hardware built 1984). Left and right go through one each.
The first of the effects: SRC and WET beside it are its own too, but not their switch, so it can be on alone. To see what it does, choose the Spectrogram. While it is on, its knobs are on the Mod matrix as well.

### On

<!-- key: fvf-fx -->
On — on, the sound of SRC goes through the wobbulator. Off, as the rack opens, it does not, wherever MIX is.

### Wave

<!-- key: fvf-wave -->
Wave — the shape of the new tone, and so how it sounds. It is the carrier's waveform.

- <!-- key: fvf-wave=0 --> square — hollow
- <!-- key: fvf-wave=1 --> pulse — a thin buzz. DUTY is how thin
- <!-- key: fvf-wave=2 --> sub/2 — a square an octave lower

### Mod

<!-- key: fvf-mod -->
Mod — how the new tone and the sound are combined. It is the modulator's topology.

- <!-- key: fvf-mod=0 --> ring — the two multiplied (four-quadrant). It clangs like a bell
- <!-- key: fvf-mod=1 --> AM — the tone turns the sound up and down (balanced), which keeps more of the original

### Rout

<!-- key: fvf-rout -->
Rout — brings the sound of every other program here, to be put through the effects and heard. The programs play to a sink nobody hears, this page plays what it captures of them, and its own sound stays on the speakers, so none of it goes round.
With SRC on all it goes through the effects. With none up it is heard as it was. It is as loud as the SOUNDS pins on the Mixer's two SPK rows.
Off puts the sound back as it was, and so does stopping the server.
It works on a page opened on the machine whose sound it is, from `chaosrack serve --audio` with pactl there.

## Sweep

<!-- key: sweep -->
Sweep — three effects that a slow wave moves by itself: a filter, a phaser and a flanger. Each has a switch of its own, and is off as the rack opens.
They come after the Effects module and the Wobbulator, on the same SRC and with the same WET, and need neither of them on. The sound goes through the modules of the bay in this order: Sweep, Crush, Blend, Freeze, and through each from left to right.
While an effect is on, its knobs are on the Mod matrix, by its first letters: FLT, PHS and FLG here.

### Filter

<!-- key: fx-flt-on -->
Filter — on, only part of the sound gets through, and which part goes slowly up and down. It is the "wah" of a synthesizer.

### Filter type

<!-- key: fx-flt-type -->
Filter type — which part of the sound gets through.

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

### Phaser

<!-- key: fx-phs-on -->
Phaser — on, three narrow gaps move through the sound. It swirls, as an old electric piano or a jet far away does.

### Phaser rate

<!-- key: fx-phs-rate -->
Phaser rate — how many times a second the gaps go up and down.

### Phaser depth

<!-- key: fx-phs-dpth -->
Phaser depth — how far they go: at 1 two octaves up and two down, at 0 they stand still.

### Phaser feedback

<!-- key: fx-phs-fbk -->
Phaser feedback — how much of the result goes round again. The more, the sharper and more vocal it is.

### Phaser frequency

<!-- key: fx-phs-freq -->
Phaser frequency — where the middle gap is, in hertz, in the middle of its way.

### Phaser width

<!-- key: fx-phs-wide -->
Phaser width — how far apart left and right are. At 0 the gaps move alike, at 1 the ones on the left are up when the ones on the right are down.

### Flanger

<!-- key: fx-flg-on -->
Flanger — on, the sound is added to itself a few thousandths of a second late, and how late keeps changing. It whooshes like a plane going over.

### Flanger rate

<!-- key: fx-flg-rate -->
Flanger rate — how many times a second it goes up and down.

### Flanger depth

<!-- key: fx-flg-dpth -->
Flanger depth — how far it goes. At 0 it stands still and the sound is only hollow.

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
Crush — three effects that take the sound to pieces: a bit crusher, a frequency shifter and a stutter. Each has a switch of its own, and is off as the rack opens.
They come after Sweep, on the bay's SRC and with its WET. On the Mod matrix they are CRU, SHF and STU.

### Bit crusher

<!-- key: fx-cru-on -->
Bit crusher — on, the sound is made of few steps and few samples, as an old computer's or game's was. It is rough and buzzes.

### Bits

<!-- key: fx-cru-bits -->
Bits — how many steps there are: twice as many for each bit. 1 is only up, down and nothing, 12 is hard to tell from the original. The steps are measured against the sound's own loudness, so quiet sound is crushed as much as loud sound.

### Crusher rate

<!-- key: fx-cru-rate -->
Crusher rate — how many samples a second are kept. Low brings in high tones that were never played.

### Frequency shifter

<!-- key: fx-shf-on -->
Frequency shifter — on, every tone in the sound moves by the same number of hertz. Notes go out of tune with themselves and sound like bells or robots. That is not a new pitch: PTCH, on Blend, does that.

### Shift

<!-- key: fx-shf-hz -->
Shift — by how many hertz, up or down. A few make the sound beat slowly, and a hundred or more make it metallic.

### Shifter feedback

<!-- key: fx-shf-fbk -->
Shifter feedback — how much of the result is shifted again, a moment later. Each echo is further away than the last, so it climbs or falls without end.

### Stutter

<!-- key: fx-stu-on -->
Stutter — on, a short piece of the sound plays, is repeated, and then the next piece is taken.

### Stutter time

<!-- key: fx-stu-time -->
Stutter time — how long a piece is, in seconds. Very short pieces turn into a tone.

### Repeats

<!-- key: fx-stu-reps -->
Repeats — how many times each piece is heard.

## Blend

<!-- key: blend -->
Blend — four effects that mix something else into the sound: the running model, the Keys, tuned strings, and another pitch of the sound itself. Each has a switch of its own, and is off as the rack opens.
They come after Crush, on the bay's SRC and with its WET. On the Mod matrix they are MDL, VOC, STR and PIT.

### Model as an effect

<!-- key: fx-mdl-on -->
Model as an effect — on, the sound is multiplied by the signal of the model that is running, which is what Model Out plays. Each model sounds different: a chaotic one tears the sound, a steady one makes it ring.
The model does not have to be on the speakers. SPD, on the model's own panel, is how fast its signal runs, and changes this effect the most. LVL there makes no difference. A model without a signal leaves the sound as it is.

### Model depth

<!-- key: fx-mdl-dpth -->
Model depth — how much. At 1 only the multiplied sound is heard, below that some of the plain sound is left.

### Model signal

<!-- key: fx-mdl-sig -->
Model signal — which two of the model's three outputs are used, the first on the left and the second on the right.

- <!-- key: fx-mdl-sig=0 --> xy — X on the left and Y on the right
- <!-- key: fx-mdl-sig=1 --> yz — Y on the left and Z on the right
- <!-- key: fx-mdl-sig=2 --> zx — Z on the left and X on the right

### Vocoder

<!-- key: fx-voc-on -->
Vocoder — on, the Keys speak with the sound: a voice on the radio becomes a talking synthesizer that sings the notes you hold. Sounds with a lot in them, such as a sawtooth, are the clearest.
While no key sounds, it plays the last chord held by itself, C major at first. The Keys are still heard beside it, unless they are taken off the speakers on the Mixer.

### Formant

<!-- key: fx-voc-frmt -->
Formant — makes the voice smaller, to the right, or bigger, to the left. The notes stay the same.

### Response

<!-- key: fx-voc-resp -->
Response — how fast it follows, in seconds. Short is clear speech, long smears the words together.

### Strings

<!-- key: fx-str-on -->
Strings — on, the sound sets six strings ringing, tuned to the chord held on the Keys, and to C major before one was held. Drums turn into chords. A chord let go stays until the next.

### String ring

<!-- key: fx-str-ring -->
String ring — how many seconds the strings ring on.

### String tone

<!-- key: fx-str-tone -->
String tone — how bright they are. Low is a soft hum, high is wire.

### Pitch

<!-- key: fx-pit-on -->
Pitch — on, the sound is played higher or lower at the same speed, with a second note beside it.

### Pitch tune

<!-- key: fx-pit-tune -->
Pitch tune — by how many semitones, up to an octave either way. At 0 it stays where it is.

### Harmony

<!-- key: fx-pit-harm -->
Harmony — how many semitones the second note is from the original: 7 is a fifth, 12 an octave. At 0 there is none.

## Freeze

<!-- key: freeze -->
Freeze — three effects that remember the sound: one holds a moment of it, one scatters it in grains, and one plays it off a tape. Each has a switch of its own, and is off as the rack opens.
They come last in the bay, after Blend, on its SRC and with its WET. On the Mod matrix they are FRZ, GRN and TAP.

### Freeze a moment

<!-- key: fx-frz-on -->
Freeze a moment — on, the sound of right now goes on and on like a held chord, whatever comes after. Off and on again takes another moment. In silence it waits for a sound.

### Every

<!-- key: fx-frz-evry -->
Every — takes a new moment every so many seconds. At 0 the first one stays.

### Freeze mix

<!-- key: fx-frz-mix -->
Freeze mix — how much of the held sound there is. At 1 it is all you hear, below that the sound goes on under it.

### Grains

<!-- key: fx-grn-on -->
Grains — on, the last second or two is played again as a cloud of short pieces. A melody turns into a shimmer.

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

### Grain mix

<!-- key: fx-grn-mix -->
Grain mix — how much of what you hear is grains. At 0 it is the plain sound.

### Tape

<!-- key: fx-tap-on -->
Tape — on, the sound comes off a tape that does not run quite evenly. STOP and BACK work while it is on.

### Wobble

<!-- key: fx-tap-wobl -->
Wobble — how unevenly it runs. A little is an old cassette, a lot makes you seasick.

### Wobble rate

<!-- key: fx-tap-rate -->
Wobble rate — how many times a second the pitch goes up and down.

### Tape time

<!-- key: fx-tap-time -->
Tape time — how many seconds the tape takes to run down after STOP, and how long the pieces are that BACK plays.

### Stop

<!-- key: fx-tap-stop -->
Stop — on, the tape slows down to a stop and is silent. Off, it runs up again and is back at what plays now. Does nothing while TAPE is off.

### Backwards

<!-- key: fx-tap-back -->
Backwards — on, the tape runs backwards, a piece at a time, so it never falls far behind. Does nothing while TAPE is off or STOP is on.
