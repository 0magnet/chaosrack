# Voice

## Voice

<!-- key: voice -->
Voice — how the notes of the Keys answer your hand, and what is done to them after the Synth bay has made them.
As the panel opens it does nothing at all.
It works on the Matrix too, with its WAVE on syn. The built-in presets leave it as it is, and a saved one keeps all of it but BEND and the feedback.

### Glide

<!-- key: syn-glid -->
Glide — how many seconds a note takes to slide to its pitch from the note played before it. 0 is no slide.
All the notes of a chord slide from the same place. Heard from the next note on.

### Bend

<!-- key: syn-bend -->
Bend — moves every note up or down, in semitones, those already sounding too. It stays where you leave it.
The pitch wheel of a MIDI keyboard turns this knob, up to two semitones either way, and it goes back to 0 with the wheel.

### Touch

<!-- key: syn-tch -->
Touch — how much the strength of a strike changes the sound. With TCH up a soft note is duller as well as quieter.
On the panel, press a key near its foot for a hard strike and near its top for a soft one. The computer keyboard always strikes hard.
At 0 the panel's keys are all as loud, and a MIDI keyboard's strength changes only the loudness.

### Aftertouch

<!-- key: syn-att -->
Aftertouch — what pressing harder on a key you hold does. A DPTH is how much, and at 0 there is none.
On the panel, hold a key and pull the pointer down: half a key's length is all of it. On a MIDI keyboard, lean on the keys. The whole keyboard moves together, by its hardest pressed key.

- <!-- key: syn-att=vibr --> vibrato — the note begins to waver, at the speed and in the shape of the LFO over the keys
- <!-- key: syn-att=pitch --> pitch — the note bends
- <!-- key: syn-att=filter --> filter — brighter. Bring BRGT and DARK down to about 8 first: at 48 the filter is already wide open
- <!-- key: syn-att=level --> level — louder, a swell
- <!-- key: syn-att=indx --> FM index — the bell bites harder. Heard only while FM is up
- <!-- key: syn-att=rato --> FM ratio — the bell bends against itself. Heard only while FM is up
- <!-- key: syn-att=strk --> strike — the hammer moves along the string, and the tone goes round or hollow. Heard only while STR is up
- <!-- key: syn-att=inhm --> stretch — the overtones move apart, from string to bell. Heard only while STR is up
- <!-- key: syn-att=tilt --> tilt — the overtones come up, and the string gets brighter. Heard only while STR is up
- <!-- key: syn-att=mrph --> morph — the curve that SHP outline plays goes to the other shape. Heard only with two curves: see MORPH

### Aftertouch depth

<!-- key: syn-atd -->
Aftertouch depth — how far pressing harder moves what AFTR says. Below 0 it moves the other way: the note gets quieter, or darker, or bends down.
Raised from 0, it is heard from the next note on.

### Drive

<!-- key: syn-driv -->
Drive — turns the notes up until their peaks are flattened, as an amplifier does. It gets thicker and rougher, and a chord growls. A single note stays about as loud.
It works on all the notes together, before the echo and the reverb. At 0 it is out of the way.

### Fold

<!-- key: syn-fold -->
Fold — turns the peaks back down instead of cutting them off, again and again as it goes up. A plain sine gets bright and metallic.
It comes after DRIVE. Try it with SHAPE at sine, and with DECY long: the sound changes as the note dies away. At 0 it is out of the way.

### Sync

<!-- key: syn-sync -->
Sync — the first wave starts the second one again every time it comes round, so the two always agree in pitch. SYNC is how many semitones higher the second would like to be, and it changes the tone, not the note: a hard, vocal edge.
Turn WAV2 up to hear it, best with SHAPE at sawtooth. DET2 adds to it. It works on sine, triangle, square and sawtooth, and is heard from the next note on. 0 is off.

### Ring

<!-- key: syn-ring -->
Ring — the first and the second wave multiplied, which gives the sums and the differences of their tones instead of the tones themselves.
DET2 is how far apart they are: at 0 it is an octave up, and at 300 to 900 a bell or a robot. WAVE and WAV2 may be at 0. It works on sine, triangle, square and sawtooth, and is heard from the next note on.

### Vowel

<!-- key: syn-vowl -->
Vowel — puts a mouth over the notes, so that they sing a vowel. It is how much of the sound goes through it, and at 0 none does.
It comes after DRIVE and FOLD, and works best on a bright sound: SHAPE at sawtooth with WAVE up, or the organ.

### Mouth

<!-- key: syn-mout -->
Mouth — the shape of the mouth: ah at 0, eh in the middle and ee at 1. Turn it slowly and the notes seem to speak. It does nothing while VOWL is at 0.

### Feedback

<!-- key: syn-fdsw -->
Feedback — sends the figure's own sound back into the synth: Model Out's X to the left and Y to the right, through DRIVE, FOLD and VOWL, and out with the Keys. No key need be down.
A guard keeps it no louder than a held chord, wherever the knobs are. Off is silent at once. A figure with no Model Out has nothing to send.

### Feedback level

<!-- key: syn-feed -->
Feedback level — how loud the figure is beside the notes. It counts only with the feedback switch on, and LVL over the keys turns it down too. The figure's own SPD, by its Model Out, is its pitch.

### The screen

<!-- key: voice-curve -->
What DRIVE and FOLD do to the level of the sound: what goes in runs from left to right, and what comes out from bottom to top. A straight line changes nothing, a flat end cuts the peaks off, and a wave folds them.
