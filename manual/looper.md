# Looper

## Looper

<!-- key: looper -->
Looper — play something, press LOOP, and it plays itself again and again while you play over it.
Press LOOP and play. Press LOOP again and what you played repeats. Press it again to add the next layer over the first, and again when that is done. There are four layers.
It hears the Keys and the Drums, however they are played: by hand, over MIDI, by a file in the Player or by an agent.
A layer keeps the sound the Keys had when you began it, so change the Synth between layers and each stays as it was. Drums follow the Drums' own knobs.
With the Matrix running, the loop is a whole number of its bars and stays in step with it. Start the Matrix first: a loop made without it keeps its own time.
Each layer has a column in the Mixer, 1 to 4 under LOOP. To see each as a figure of its own, take a model drawn from sound, such as the Sound Tube or Takens, set GRID to 4 and turn the Grid's SWEEP to loops.
The layers there are share the picture, so the first has all of it. OVERLAY draws them over one another, and Sound Tubes then wind through each other.
Beside the levels, CLOCK, LFO and ECHO put the Keys on the Matrix's beat, and DUCK has the drums move the rest of the sound.
On a computer keyboard [ is LOOP, ] is UNDO and \ is STOP. On a MIDI pedal the soft pedal (CC 67) is LOOP, and CC 80 to 83 are LOOP, UNDO, STOP and CLEAR.
A link or a preset carries the layers, up to about 1200 notes in all, and opens with the loop stopped. Press LOOP to hear it, or, with the panel hidden, the words on the picture or the `[` key.

### Loop

<!-- key: loop-rec -->
Loop — the one button to play with. It records, then plays what you recorded, then records the next layer over it, and so on. Red is recording, green is playing.
After STOP it plays from the top. With all four layers full it changes nothing: take one away with UNDO first

### Snap

<!-- key: loop-snap -->
Snap — moves the notes you record to the nearest place in the beat. It works on what you record next, and leaves the layers you have alone

- <!-- key: loop-snap=0 --> off — notes stay where you played them
- <!-- key: loop-snap=1 --> 1/4 — on the beat
- <!-- key: loop-snap=2 --> 1/8 — on the beat or halfway to the next
- <!-- key: loop-snap=4 --> 1/16 — on the nearest quarter of a beat

### Undo

<!-- key: loop-undo -->
Undo — takes the last layer away. While you record one, it throws that one away and the others play on

### Stop

<!-- key: loop-stop -->
Stop — the loop falls silent and keeps its layers. LOOP plays it from the top

### Clear

<!-- key: loop-clear -->
Clear — takes every layer away, to start again

### What the loop is doing

<!-- key: loop-status -->
What the loop is doing: empty, recording and which layer (rec 1), playing and how many layers (play 2), full, or stopped

### The loop

<!-- key: loop-picture -->
The loop, from its start on the left to its end on the right, with a row for each layer in the color of its figure.
A bright cell is where a note is struck and a dim one where it is held. The light that runs across is where the loop is now

### Level

<!-- key: loop-lvl -->
Level — how loud this layer is (0–100)

### Mute

<!-- key: loop-mute -->
Mute — silences this layer. It keeps running, so it comes back in its place

### Snd

<!-- key: loop-snd -->
Sound — gives this layer the sound the Keys have now, in place of the one it was recorded with

### Clock

<!-- key: tm-clock -->
Clock — keeps the Matrix's beat going, at its TEMPO, while the Matrix is stopped or empty. The arpeggiator, a new loop and the LFO then stay in step with one another and with the Matrix when you run it. Off, the beat goes only while the Matrix plays

- <!-- key: tm-clock=0 --> off — the beat goes only while the Matrix plays
- <!-- key: tm-clock=1 --> on — the beat always goes

### LFO note

<!-- key: syn-lfon -->
LFO note — how long one swing of the LFO over the Keys takes, as a length of the Matrix's TEMPO. The LFO then starts each swing on the beat, and its RATE does nothing. On free it goes at RATE. Silent while the LFO's DPTH is 0

### Echo note

<!-- key: syn-enot -->
Echo note — how far apart the echoes of the Keys are, as a length of the Matrix's TEMPO. The echo's TIME then does nothing. On free they are TIME apart. Silent while ECHO is 0

- <!-- key: clock-note=free --> free — a time of its own, set by the knob
- <!-- key: clock-note=4bar --> 4 bars of the Matrix
- <!-- key: clock-note=2bar --> 2 bars of the Matrix
- <!-- key: clock-note=bar --> 1 bar of the Matrix
- <!-- key: clock-note=2 --> a half note, two beats
- <!-- key: clock-note=4 --> a quarter note, one beat
- <!-- key: clock-note=8d --> a dotted eighth, three quarters of a beat
- <!-- key: clock-note=8 --> an eighth, half a beat
- <!-- key: clock-note=8t --> an eighth triplet, a third of a beat
- <!-- key: clock-note=16 --> a sixteenth, a quarter of a beat

### Duck

<!-- key: tm-duck -->
Duck — has the drums move the level of everything else you hear. Turned right, each hit turns the rest down for a moment, all the way at 1. Turned left it is a gate: the rest is turned down and each hit opens it, from silence at -1. FROM picks the drum, REL how fast it goes back. Works on the speakers, with the drums silent too

### Duck release

<!-- key: tm-duckr -->
Release — how long after a hit the sound takes to come back, or behind a gate to shut again, in seconds. Does nothing while DUCK is 0

### Duck from

<!-- key: tm-duckf -->
From — which drum works DUCK, on the Matrix's lanes, the Drums' pads or in the Looper. Does nothing while DUCK is 0

- <!-- key: tm-duckf=bass --> the bass drum
- <!-- key: tm-duckf=snare --> the snare
- <!-- key: tm-duckf=hat --> the hi-hat
- <!-- key: tm-duckf=cymb --> the cymbals
- <!-- key: tm-duckf=all --> every drum, toms and bells among them
