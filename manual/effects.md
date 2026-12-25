# Effects

## Effects

<!-- key: effects -->
Effects — changes the sound the rack is making while it plays: the radio, the instruments, or all of it. Nothing on the system has to be set up for it.
What you hear is the changed sound in place of the plain one, and the models and meters draw it. It is off as the panel opens.
The sound goes through the Wobbulator beside it first, then DRIVE, FOLD and VOWL, then ECHO and VERB.
These knobs are apart from the ones of the same names in the Synth bay and the Voice module, which work on the notes alone. With both up, a note goes through both.

### Source

<!-- key: fx-src -->
Source — which sound the effects are on. The others pass as they are. A sound still has to be on the speakers, at its pins on the Mixer, to be heard.

- <!-- key: fx-src=all --> all — everything the speakers play, and everything the rack's signal has in it: the capture and the generators are drawn changed too, though they may not be heard
- <!-- key: fx-src=radio --> radio — the station playing, or the stream the page was opened with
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
