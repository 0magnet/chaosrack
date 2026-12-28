# Keys

<!-- key: keys -->
Keys — a playable polyphonic keyboard: click or drag the keybed (glissando works), or play the computer keyboard on the labeled keys (Z row = lower octave, Q row = upper).
The bed is the whole piano, A0 to C8.
What it sounds like and how loud is the Synth bay above it. The row over the bed works on every note at once:
an arpeggiator, an LFO, an echo and a reverb, all off to begin with.
The LFO, the echo and the reverb work on the Matrix too, with its WAVE on syn.

### Piano keybed

<!-- key: keys-bed -->
Piano keybed — click or hold-and-slide to play; the letter-labeled keys map to your computer keyboard

### A key

<!-- key: keys-key -->
Keys — play {name} (hold and slide for glissando)

### Arpeggiator

<!-- key: syn-arp -->
Arpeggiator — plays the held keys one at a time, round and round, for as long as they are held.
Hold two keys or more, or one with OCT above 1. DIV is how fast, at the Matrix's TEMPO.
While the Matrix runs the notes fall on its beat. The Player's notes and an agent's are not arpeggiated.

- <!-- key: syn-arp=off --> off — held keys sound together
- <!-- key: syn-arp=up --> up — lowest to highest, over the octaves
- <!-- key: syn-arp=down --> down — highest to lowest
- <!-- key: syn-arp=updn --> up and down — up, then back, the ends played once

### Arpeggiator division

<!-- key: syn-arpr -->
Arpeggiator division — how long each of its notes is, as a part of a bar of four at the Matrix's TEMPO.
Silent while ARP is off. Sixteenths follow the Matrix's SWING.

- <!-- key: syn-arpr=4 --> quarter notes — one to the beat
- <!-- key: syn-arpr=8 --> eighths — two to the beat
- <!-- key: syn-arpr=8t --> eighth triplets — three to the beat
- <!-- key: syn-arpr=16 --> sixteenths — four to the beat, the Matrix's own step
- <!-- key: syn-arpr=16t --> sixteenth triplets — six to the beat
- <!-- key: syn-arpr=32 --> thirty-seconds — eight to the beat

### Arpeggiator octaves

<!-- key: syn-arpo -->
Arpeggiator octaves — over how many octaves the held keys are repeated. Silent while ARP is off.

- <!-- key: syn-arpo=1 --> 1 — the keys as held
- <!-- key: syn-arpo=2 --> 2 — then the same an octave up
- <!-- key: syn-arpo=3 --> 3 — over three octaves
- <!-- key: syn-arpo=4 --> 4 — over four octaves

### LFO rate

<!-- key: syn-lfor -->
LFO rate — how many times a second the sound wavers: 5 is a singer's vibrato, under 1 a slow drift. It needs DPTH above 0.
Does nothing while DPTH is 0, or while the LFO NOTE on the Looper has it follow the TEMPO.

### LFO depth

<!-- key: syn-lfod -->
LFO depth — how strongly the sound wavers; 0 is steady.
It is how far the LFO moves what DEST says.
At 1 that is a whole tone either way, two octaves of the filter, or the level all the way down.
Raised from 0, it is heard from the next note on.

### LFO wave

<!-- key: syn-lfow -->
LFO wave — how the sound wavers: smoothly, in jumps, or sliding one way. Does nothing while DPTH is 0.
Turn LFO down to hear the difference.

- <!-- key: syn-lfow=sine --> sine — smoothly back and forth
- <!-- key: syn-lfow=triangle --> triangle — back and forth at an even speed
- <!-- key: syn-lfow=square --> square — jumps between two places: a trill, or on and off
- <!-- key: syn-lfow=sawtooth --> saw — climbs and drops back

### LFO destination

<!-- key: syn-lfot -->
LFO destination — what wavers: the pitch, the loudness, the brightness, or a knob of the FM or of the string. Does nothing while DPTH is 0. INDX and RATO are heard only while FM is up, and STRK, INHM and TILT only while STR is.

- <!-- key: syn-lfot=pitch --> pitch — vibrato
- <!-- key: syn-lfot=filter --> filter — a wah. Bring BRGT and DARK down to about 8 first: at 48 the filter is too high to hear it move
- <!-- key: syn-lfot=level --> level — tremolo
- <!-- key: syn-lfot=indx --> FM index — the bell bites and softens
- <!-- key: syn-lfot=rato --> FM ratio — the bell shimmers against itself
- <!-- key: syn-lfot=strk --> strike — the hammer moves along the string, and the tone goes from round to hollow
- <!-- key: syn-lfot=inhm --> stretch — the overtones move apart from the note and back
- <!-- key: syn-lfot=tilt --> tilt — the overtones come up and go down together
- <!-- key: syn-lfot=mrph --> morph — the curve that SHP outline plays goes from one shape to the other and back. MORPH at 0.5 and DPTH at 1 is from end to end

### Echo time

<!-- key: syn-etim -->
Echo time — how long after a note its echo comes, in seconds. Silent while ECHO is 0. The ECHO note on the Looper can have it follow the TEMPO instead.

### Echo feedback

<!-- key: syn-efbk -->
Echo feedback — how much of each echo is echoed again: 0 is one echo, 0.95 dozens. Silent while ECHO is 0.

### Echo level

<!-- key: syn-echo -->
Echo level — how loud the echoes are beside the notes; 0 is off.
TIME is how far apart they come and FBK how many. Short notes show them best.

### Reverb size

<!-- key: syn-vsiz -->
Reverb size — how long the room takes to fall silent, in seconds: 0.3 a small room, 6 a cathedral. Silent while VERB is 0.

### Reverb level

<!-- key: syn-verb -->
Reverb level — how much of the room is heard beside the notes; 0 is off. SIZE is how long it rings.
The echoes go into it too.
