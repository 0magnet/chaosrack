# Player and Drums

## Player

<!-- key: player -->
Player — plays a Standard MIDI File (.mid, formats 0 and 1) on the Keys and the Drums: channel 10 on the Drums, every other channel on the Keys.
Drop a file on the page, or press LOAD to choose one. The native rack's LOAD asks for the path of one, and `chaosrack gio start --midi FILE` opens with it.
Agents send one over MCP (midi_play) or OSC (/chaosrack/midi/play).
Where it is heard is the Mixer's: the KY and DR columns.

### Play

<!-- key: mp-play -->
Play — plays the file loaded from where it stands; off pauses it there

### Loop

<!-- key: mp-loop -->
Loop — at the end of the file, start it again

### Rate

<!-- key: mp-rate -->
Rate — the tempo as a percentage of the file's own: 50 is half speed, 200 twice (25–400)

### Position

<!-- key: mp-pos-led -->
Position — where the file is, minutes and seconds as written, whatever the rate

### Stop

<!-- key: mp-stop -->
Stop — stops the file and goes back to its start, and stops notes an agent sent

### Load

<!-- key: mp-load -->
Load — choose a MIDI file to play; dropping one on the page does the same

## Drums

<!-- key: drums -->
Drums — General MIDI's percussion, synthesized: a bass drum is a sine swept down fast, a snare noise with a tone, hats and cymbals noise through a highpass, the ride and cowbell square waves beating against each other.
Strike a pad (nearer its top edge is harder), play the numeric keypad, or send channel 10 from a MIDI device, the Player or an agent.
Where it is heard is the Mixer's: the DR column, with the Matrix's drum lanes.

### Level

<!-- key: drm-lvl -->
Level — how loud the Drums play (0–100)

### Tune

<!-- key: drm-tune -->
Tune — the drums of its group higher or lower, in semitones (−12 to +12): KICK the bass drums, SNR the snares, side stick and clap, TOM the toms, HAT the hats, tambourine and shakers, CYM the cymbals, cowbell, claves and triangle

### Decay

<!-- key: drm-dec -->
Decay — how long the drums of its group ring, as a factor of their own (0.25–4): KDEC the bass drums, SDEC the snares, TDEC the toms, HDEC the hats, CDEC the cymbals

### Flow

<!-- key: drm-flow -->
Flow — lets the moving figure on the screen play the Drums, about this many hits a minute (0–600); 0 is off.
A point runs round the attractor by its equations. Where it hurries the bass drum is struck, or a tom on the far side, where it lingers the snare, and the hi-hat between them. A turn of the model's constants changes the beat.
It plays only for models that are a flow, such as Lorenz or Rössler. It does not listen to the sound, so the drums cannot set themselves off.

### Pads

<!-- key: drm-pads -->
Pads — General MIDI's drums, each printed with the numeric keypad key that plays it:
0 kick, . kick 2, 1 snare, 2 snare 2, 3 side stick, 4 closed hat, 5 pedal hat, 6 open hat,
7 8 9 / toms low to high, * clap, − ride, + crash, Enter crash 2.
A closed or pedal hat closes the open hat

<!-- key: drm-pad -->
{name} — General MIDI note {note}; strike nearer the top edge for a harder hit
