# Wander

## Wander

<!-- key: wander -->
Wander — three slow voltages that move like an LFO's but never quite repeat. They come from a chaotic flow going round and round, and the screen shows where it is.
Nothing hears them until you send them somewhere. There are three ways:
Turn X DPTH, Y DPTH or Z DPTH, and the notes of the Keys are moved by what DEST says. It is heard from the next note on.
Pin WX, WY or WZ in the Mod matrix, and a knob of the model follows it.
Pin X, Y or Z under WANDER in the Mixer, to see it on a scope, or to hear it when RATE is high enough to be a tone.
While nothing uses it, it stands still.
Turn LOOP from free to 1 and the wandering becomes a pattern that repeats exactly. Turn it back to free and the pattern comes apart again.

### Flow

<!-- key: wander-flow -->
Flow — which system the voltages come from. Each has a gait of its own, and each starts from its own fixed place

- <!-- key: wander-flow=lorenz --> Lorenz — circles one side a few times, then flips to the other, and you cannot tell when. Z beats twice as fast as X
- <!-- key: wander-flow=rossler --> Rössler — smooth, even waves in X and Y that grow and fall back. Z rests near the bottom and jumps up now and then
- <!-- key: wander-flow=halvorsen --> Halvorsen — three alike outputs that take turns, one after another
- <!-- key: wander-flow=chua --> Chua — an electronic circuit known for chaos. X hangs on one side, trembling, then crosses to the other
- <!-- key: wander-flow=arneodo --> Arneodo — long swells that build up over several turns and then collapse

### Rate

<!-- key: wander-rate -->
Rate — how many times a second the flow goes round, on average: from once in five minutes, through a wobble, to a rough tone of about 430. It changes how fast the path is followed, never the path

### Loop

<!-- key: wander-loop -->
Loop — holds the flow on a path that closes on itself, so the voltages repeat exactly. Every chaotic flow has such loops hidden in it. The higher numbers are longer and take more turns to come round.
It slides onto the loop within one turn. Back at free it leaves slowly at first, and is wandering again after some turns

- <!-- key: wander-loop=0 --> free — never quite repeats
- <!-- key: wander-loop=n --> hold it on loop {n}

### Freeze

<!-- key: wander-frz -->
Freeze — stops the flow where it is. The voltages hold still until you let it go

### Restart

<!-- key: wander-rst -->
Restart — puts the flow back at its starting place. The same settings then give the same movement again, so a take can be repeated. The voltages slide there in a twentieth of a second, so that nothing clicks

### The flow now

<!-- key: wander-screen -->
Where the flow is now, drawn as a beam on a scope would: X runs across, and Z runs up for Lorenz and Chua, Y for the others. The dim line is the path it takes, and the bright one where it has just been. It stands still while nothing uses the voltages

### Destination

<!-- key: syn-wdest -->
{axis} destination — what the {axis} voltage moves in the notes. Does nothing while {axis} DPTH is 0. INDX and RATO are heard only while FM is up, and STRK, INHM and TILT only while STR is

- <!-- key: syn-wdest=pitch --> pitch — the notes bend up and down
- <!-- key: syn-wdest=filter --> filter — brighter and darker. Bring BRGT and DARK down to about 8 first: at 48 the filter is too high to hear it move
- <!-- key: syn-wdest=level --> level — louder and quieter
- <!-- key: syn-wdest=indx --> FM index — how hard the bell bites
- <!-- key: syn-wdest=rato --> FM ratio — the bell bends out of tune with itself. A little is a slow shimmer, a lot is metal
- <!-- key: syn-wdest=strk --> strike — the hammer moves along the string, and the tone goes from round to hollow
- <!-- key: syn-wdest=inhm --> stretch — the overtones move apart from the note, from string to bell
- <!-- key: syn-wdest=tilt --> tilt — the overtones come up and go down together
- <!-- key: syn-wdest=mrph --> morph — the curve that SHP outline plays goes from one shape to the other. With MORPH at 0.5 it goes both ways

### Depth

<!-- key: syn-wdpth -->
{axis} depth — how far the {axis} voltage moves what {axis} DEST says. 0 is not at all, and below 0 it moves the other way.
At 1 that is a whole tone either way, two octaves of the filter, an octave of the FM ratio, or the level all the way down.
Raised from 0, it is heard from the next note on. The built-in presets leave it as it is, and a saved one keeps it
