# Looks

<!-- key: looks -->
Looks — sixteen pads that each hold a whole look: the model with its knobs, its colors, the sound and what is done to the picture. A pressed pad comes on the beat, over a crossfade, and OUT shows the picture that a projector gets.
A look is what a link of the rack has, so what a link leaves out is not in it either: the video, the camera and the microphone stay as they are, and so does TEMPO, which the looks come by. The panel's own settings, the meters and this bay's knobs are not in a look.
What the look changes is set, and nothing else. A station, a tune or a video that plays goes on, unless the look has another station or tune.
Stored pads are kept by this browser, or by this machine for the native rack. Reset All puts the bay's own knobs back and has no look be on, but it leaves stored pads alone, and so does a link that is opened. Only STORE writes over them.

### Pads

<!-- key: looks-pads -->
The pads of the bank. Each shows a still of its look and its name. The pad with a green rim is on, and the one with an amber rim comes next. No pad is green once the model was changed by hand.

<!-- key: look-pad -->
Pad {n} — press it to have its look come, when START says. Pressed again before that, it does not come. With STORE on store the pad keeps what the rack shows now, and with STORE on clear it is put back to what the rack came with

### Out

<!-- key: looks-out -->
The picture that the projector gets, in SHAPE, with DIM and HOLD on it. The line under it says which look is on, and where the picture goes and how large it is there. It also says so when a window could not be opened or a look could not be kept.

### Bank

<!-- key: looks-bank -->
Bank — which sixteen of the 64 pads are shown. The look that is on stays on

- <!-- key: looks-bank=X --> {letter} — bank {letter}. The rack comes with looks on bank A, and the others are empty

### Store

<!-- key: looks-store -->
Store — what the next pad that is pressed does. After store or clear the knob goes back to play by itself

- <!-- key: looks-store=play --> play — its look comes
- <!-- key: looks-store=store --> store — it keeps what the rack shows and plays now, with a still of it. It takes the model's name
- <!-- key: looks-store=clear --> clear — what was stored on it is thrown away. A pad that the rack came with a look on has that again, and the others are empty

### Change

<!-- key: looks-change -->
Change — how the picture goes over from one look to the next. The picture before is a still during it, while the new one already moves. The sound changes at once, on the beat

- <!-- key: looks-change=cut --> cut — at once, whatever LENGTH says
- <!-- key: looks-change=dissolve --> dissolve — the one fades into the other
- <!-- key: looks-change=fade --> fade — through black
- <!-- key: looks-change=wipe --> wipe — an edge goes across from the left
- <!-- key: looks-change=zoom --> zoom — the old one grows towards you as it goes
- <!-- key: looks-change=mask --> mask — the new one comes in a shape that opens
- <!-- key: looks-change=pixelate --> pixelate — in squares that grow, and shrink again
- <!-- key: looks-change=ripple --> ripple — in waves, as on water
- <!-- key: looks-change=glitch --> glitch — in strips that jump
- <!-- key: looks-change=slitscan --> slitscan — a slit goes across and freezes each column of the new one as it passes, and then all of it moves

### Length

<!-- key: looks-length -->
Length — how long the crossfade takes, in beats of the Matrix's TEMPO. At 0 it is a cut

### Start

<!-- key: looks-start -->
Start — when a pressed pad comes. Beats and bars are the Matrix's while its clock goes, and otherwise the bay counts its own at the same TEMPO. The look is made ready shortly before, behind the picture that is on, so that it comes right on the beat. A pad pressed too late for that waits for the next one

- <!-- key: looks-start=now --> now — at once
- <!-- key: looks-start=beat --> beat — on the next beat
- <!-- key: looks-start=bar --> bar — at the start of the next bar

### Chain

<!-- key: looks-chain -->
Chain — whether another look comes by itself. It is of the bank that is shown, and only of the pads that hold one. The amber rim shows which it will be. A pad that is pressed comes first, and the chain counts on from there

- <!-- key: looks-chain=off --> off — nothing comes by itself
- <!-- key: looks-chain=next --> next — the pads in their order, and from the start again
- <!-- key: looks-chain=random --> random — any of them, never the same twice running

### Every

<!-- key: looks-every -->
Every — how many bars a look stays before the chain has the next one come

### Carry

<!-- key: looks-carry -->
Carry — which part of a look a pad brings. The other part of the rack stays as it is

- <!-- key: looks-carry=all --> all — the picture and the sound
- <!-- key: looks-carry=picture --> picture — the model with its knobs, colors and effects
- <!-- key: looks-carry=sound --> sound — the generators, the Keys, the Matrix, the drums, the effects of the sound and the Mixer

### Output

<!-- key: looks-output -->
Output — where the picture for the projector goes. A link does not carry this knob, and Reset All leaves it alone

- <!-- key: looks-output=off --> off — nowhere but to the monitor over the knob
- <!-- key: looks-output=window --> window — to a window of its own, with only the picture in it. Move it to the projector's screen and double-click it for the full screen. Close it, or turn the knob back, to end it. Keep the rack's own window in sight: a browser stops drawing a page that is wholly covered

### Shape

<!-- key: looks-shape -->
Shape — the shape of the projector's picture. The middle of the picture, where the model is, is always in it whole. Where the shape reaches past the picture there is black. Reset All leaves this knob alone

- <!-- key: looks-shape=16:9 --> 16:9 — most projectors and screens
- <!-- key: looks-shape=16:10 --> 16:10 — projectors made for computers
- <!-- key: looks-shape=4:3 --> 4:3 — older projectors
- <!-- key: looks-shape=1:1 --> 1:1 — a square
- <!-- key: looks-shape=9:16 --> 9:16 — a screen that stands upright
- <!-- key: looks-shape=scene --> scene — the rack's picture whole, whatever shape it has

### Dim

<!-- key: looks-dim -->
Dim — how far the projector's picture is faded to black, in percent. The rack's own picture stays bright. While OUTPUT is on window it is on the Mod matrix as out dim. Reset All leaves it alone

### Hold

<!-- key: looks-hold -->
Hold — keeps the projector's picture still while something is tried on the rack. A link does not carry this knob, and Reset All leaves it alone

- <!-- key: looks-hold=off --> off — the projector gets the picture as it moves
- <!-- key: looks-hold=hold --> hold — it keeps the picture there was as the knob was turned
