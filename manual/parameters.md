# Parameters

## Parameters

<!-- key: params -->
Parameters — the current model's tunable constants (each with knob, LED value, step size, and reset)

### depth

<!-- key: p.bif-depth -->
depth — how far the sound pushes the cursor along the diagram. At 0 it stays put.
It is a share of the swept parameter's range, centered on wherever that parameter's own knob is set.
At 1 the envelope covers the whole axis, which mostly reads as a level meter lying on its side;
a third is enough to cross a bifurcation without every drum hit crossing all of them.
At 0 the cursor stays on the knob.
It changes nothing unless DRIVE is on audio.

### form

<!-- key: p.flame-form -->
form — which flame is drawn, one of eight made for this rack.
galaxy: four arms wound round a ring. veil: sheets that hang and fold. star: three blades in a wheel. crescent: a bright curl in a dark one.
trefoil: three rings through one another. heart: two hollows that meet in a point. fern: leaves of leaves. rings: a chain of circles, smaller and smaller.
morph blends it into the next one, and the last into the first.

### morph

<!-- key: p.flame-morph -->
morph — blends the flame into the next one on form: 0 is form's own, 1 the next one's.
The maps themselves go from the one to the other, so on the way there are flames that neither of them has.

### variation

<!-- key: p.flame-var -->
vari — which curve bend bends the maps by. It works with bend up.
linear bends nothing and leaves straight edges. sinusoidal folds everything into a square, spherical turns it inside out, swirl winds it up, horseshoe doubles its angle.
handkerchief, heart, disc, spiral and diamond are made of the angle and the distance, julia takes a square root, and bubble puts the plane on a ball.

### bend

<!-- key: p.flame-bend -->
bend — how much of vari every map is bent by: 0 is the flame as form has it, at 1 there is nothing else in it.

### apart

<!-- key: p.flame-apart -->
apart — how far each map moves the plane: 1 is as form has it, less draws the flame together and more spreads it.

### turn

<!-- key: p.flame-turn -->
turn — how many degrees further each map turns the plane. A few change the whole flame.

### symmetry

<!-- key: p.flame-sym -->
sym — how many times the flame is repeated round its middle. 1 leaves it as it is.
The repeats are part of the throws, and not copies of the picture, so they run into one another.

### gamma

<!-- key: p.flame-gamma -->
gamma — how much what is dim is lifted: up shows the faintest threads, down leaves only the bright ones.

### vibrancy

<!-- key: p.flame-vib -->
vib — how colorful the bright places are when gamma lifts them: at 1 they keep their colors, at 0 they go toward white.

### latitude lines

<!-- key: p.globe-lat -->
latitude lines — how many rings circle the globe, from pole to pole.
Wound as a spiral, it is how many times the one line winds round on its way down.
The buttons beside it choose which: + a spiral one way round, 0 separate rings, − a spiral the other way.

### longitude lines

<!-- key: p.globe-lon -->
longitude lines — how many lines run from the top of the globe to the bottom.

### parallels

<!-- key: p.globe-par -->
parallels — how the lines of latitude are drawn: as separate rings, or as one continuous spiral from pole to pole.
Set by the buttons on LAT.

### direction

<!-- key: p.globe-rev -->
direction — which way the spiral of parallels winds, + or − on LAT. The rings have no direction.

### twist

<!-- key: p.globe-twist -->
twist — winds the lines that run from pole to pole round the globe, like the stripes of a candy cane.
Zero is the ordinary globe; the sign is which way they lean.

### dimensions

<!-- key: p.globe-dim -->
dimensions — 3 draws the globe, 2 a flat circle.
The circle is the sphere one dimension down, its graticule the plane's polar grid.
The parallels become concentric circles, the meridians spokes (spirals when twisted), the spiral Archimedes', and the south pole opens out into the rim.

### major radius

<!-- key: p.torus-R -->
major radius — how wide the whole ring is.
Measured from the center of the hole to the middle of the tube.

### minor radius

<!-- key: p.torus-r -->
minor radius — how thick the ring's tube is.

### rings

<!-- key: p.torus-stacks -->
rings — how many slices the ring is drawn from: few give corners, many a smooth curve.
They are counted round the torus's big circle.

### sides

<!-- key: p.torus-slices -->
sides — how many sides the tube has: 3 is a wedge, many make it round.

### roll

<!-- key: p.torus-roll -->
roll — how fast the tube turns inside out along the ring, either way. 0 holds it still.
It turns about its own core circle.

### dimensions

<!-- key: p.torus-dim -->
dimensions — 3 draws the ring, 2 a flat band.
The band is what a segment sweeps turning about a point, as the torus is the surface a circle sweeps turning about an axis.
Its rings and spokes are the torus's own grid, the rings polygons of as many sides as the torus has rings; roll flows them outward across the band.

### faces

<!-- key: p.videocube-faces -->
faces — what the faces of the solid show, with a model as the SOURCE.
same: the picture on each. cameras: one camera behind each face, all on the model in the middle. window: the model as it would be seen through the faces. channels: a channel of the Video bay on each, which CHAN picks.
held: the picture of window, kept as it was from where you stood as you turned the knob to it. From there the model seems to be inside. Turn the cube, and it shows as a picture painted over the faces. The Camera module moves that place, and shows the cube as seen from there.
models: a chaotic attractor or another line figure of its own on each. TV puts stations between them.
A video or a station has one side only, and is the same on each.

### chan

<!-- key: p.videocube-channel -->
channel — which of the twenty channels of the Video bay SOURCE, KIND, TUNE and the bay's other controls are of. On the cube 1 is the front face, 2 the right, 3 the back, 4 the left, 5 the top and 6 the bottom. The other solids count round from the front to the right, and the top and the bottom come last.
Put something on, turn to the next channel and put on something else: the first plays on. Only the channel you are at is heard, and has the picture's effects. A channel whose picture colors the model inside, with SRC on VIDEO or WRAP, is heard with it.

### hear

<!-- key: p.videocube-hear -->
hear — what is heard with a channel on each face. faces: every channel, each as loud as its face is turned to you and from the side it is on, so that it comes up as the face turns to you and fades as it turns away. channel: only the one at CHAN.

### focus

<!-- key: p.videocube-focus -->
focus — how narrowly the faces are heard. At 0 all in sight are as loud, at 1 each by how far it is turned to you, and higher up almost only the one that is turned to you most.
The whole stays about as loud however the solid is turned.

### width

<!-- key: p.videocube-width -->
width — how far apart the faces are heard. At 0 all are in the middle, and at 1 a face at the side is heard from that side alone.

### edges

<!-- key: p.videocube-edges -->
edges — which edges of the solid are seen. front: those of the faces turned to you. through: the ones behind them too, drawn on the faces where you would see them if it were of glass. Channels that stand free have none.

### hue

<!-- key: p.videocube-hue -->
hue — the color of the edges, in degrees round the color circle. The Colors module colors the model on the faces.

### level

<!-- key: p.videocube-level -->
level — how bright the edges are: 0 has none, 50 is the pure color and 100 is white.

### open

<!-- key: p.videocube-open -->
open — unfolds the cube: 0 closed, 1 flat, its six faces a cross. The faces of the other solids move straight out, and channels that stand free get more room between them.

### solid

<!-- key: p.videocube-solid -->
solid — what the pictures are on. cube, tetrahedron, octahedron, dodecahedron, icosahedron and hexagonal prism have 6, 4, 8, 12, 20 and 8 faces, each with a channel of its own when FACES is on channels.
row, grid and ring have no solid: COUNT channels stand free beside one another, with what is black of them clear. ring stands them round the middle, and turning the view brings each to the front.
sphere is a ball of flat faces, as many as SIZE says. It is for FACES on models.

### count

<!-- key: p.videocube-count -->
count — how many channels stand free with SOLID on row, grid or ring, from the first on. The solids have one for each face.

### endless

<!-- key: p.videocube-endless -->
endless — on, a face that has turned away from you takes the next channel that is on, so that turning the solid goes on through all of them without end. off: each face keeps the channel of its own number.
A face never changes while you can see it. So it does nothing with the solid opened or in pieces, with a picture that has holes, or with channels that stand free. It needs FACES on channels.

### shatter

<!-- key: p.videocube-shatter -->
shatter — breaks the faces into pieces, which fly out, turn and grow smaller as it goes up, and come together again as it goes back. 0 is whole, and at the far end nothing is left.
There the faces take the next channel that is on, so that going out and back is a change of picture. With one picture on all the faces it is CHAN that goes on. A route of the Mod matrix can turn it.

### size

<!-- key: p.videocube-size -->
size — how many flat faces the ball has with SOLID on sphere. Few are large and many are small.

### tv

<!-- key: p.videocube-tv -->
tv — how many of the faces have a live station with FACES on models, spread evenly over the solid. At 0 all have models. The stations are those that COUNTRY, KIND, FIND and ALL of the Video bay let on.
A face shows its model until its station has a picture. The faces nearest to you play, and the others keep the last picture they had. All are silent: click a face to have its station on the input at the knobs, with its sound.

### dimensions

<!-- key: p.nestedcube-dim -->
dimensions — 3 is the cube within a cube, 2 the square within a square: their faces toward you.

### a

<!-- key: p.lissajou-a -->
a — how many times the curve swings from side to side in one round. Whole numbers in A, B and C close it into a loop.
It is the X frequency, and the ratio of the three is the curve's shape.

### b

<!-- key: p.lissajou-b -->
b — how many times the curve swings up and down in one round.
It is the Y frequency.

### c

<!-- key: p.lissajou-c -->
c — how many times the curve swings toward you and away in one round, which gives it depth.
It is the Z frequency.

### level A

<!-- key: p.ga-la -->
level A — how tall the figure is.
How much of the master oscillator A reaches the vertical deflection.

### level B

<!-- key: p.ga-lb -->
level B — how fat the figure is: at 0 it is a thin line, and more swells it out.
The depth of the B envelope that modulates the ±45° carrier on both axes.

### level D

<!-- key: p.ga-ld -->
level D — how wide the figure is.
How much of oscillator D reaches the horizontal deflection.

### harmonic B

<!-- key: p.ga-hb -->
harmonic B — how many bulges the figure has. Whole numbers hold it still.
B's frequency as a multiple of the master A. Whole numbers close the figure; between them a synced B changes timbre as a hard-synced oscillator does, and a free one rolls.
The article's B pot covers 1 to 4, 60 to 240 Hz.

### harmonic C

<!-- key: p.ga-hc -->
harmonic C — how closely the figure is wound: higher packs the coils tighter.
The carrier's multiple of A. The article's C pot covers 5 to 50, 300 to 3000 Hz.

### harmonic D

<!-- key: p.ga-hd -->
harmonic D — the path the coils follow: 1 is a simple shape, higher folds it over.
D's multiple of A. At 1 it sets the base rectangle against A. The article's D pot covers 0.5 to 5, 30 to 300 Hz.

### waveform A

<!-- key: p.ga-wa -->
waveform A — the shape of the signal that moves the figure up and down: triangle is smooth, square breaks it into hard edges.
In A's place it can also take a generator (gen1 to gen4), the rack's signal (rack L, rack R, or both as rack) or a Mixer send (mod A, mod B).
The article's "connect it in place of one of the oscillators". A generator here sets the master frequency the others are multiples of; an audio source is drawn from its newest period, triggered at a rising zero crossing and scaled to its recent peak.
With B, C and D, the article's four switches: sixteen families.

### waveform B

<!-- key: p.ga-wb -->
waveform B — the shape of the bulges: triangle is smooth, square breaks them up.
A generator, the rack's signal or a Mixer send can take its place, as for waveform A.

### waveform C

<!-- key: p.ga-wc -->
waveform C — the shape of the coils: triangle is smooth, square breaks them up.
A generator, the rack's signal or a Mixer send can take its place, as for waveform A. SPLIT applies to whichever it is.

### waveform D

<!-- key: p.ga-wd -->
waveform D — the shape of the signal that moves the figure from side to side: triangle is smooth, square breaks it up.
A generator, the rack's signal or a Mixer send can take its place, as for waveform A.

### sync B

<!-- key: p.ga-yb -->
sync B — locked, the bulges stay in place; free, they roll along the figure. You see it when HARMONIC B is not a whole number.
Synced, B is reset at the start of every A cycle, so the figure closes on itself and moves only by SLIP B; a generator off a whole harmonic changes timbre as a hard-synced oscillator does.
Free, B runs at its own frequency (HARMONIC B for the internal one) and the figure rolls, as unsynced builds of the circuit did. An audio source runs untriggered.

### sync C

<!-- key: p.ga-yc -->
sync C — locked, the coils stay in place; free, they run along the figure. You see it when HARMONIC C is not a whole number.
It does to the carrier C what sync B does to B.

### sync D

<!-- key: p.ga-yd -->
sync D — locked, the figure's path stays closed; free, it tumbles. You see it when HARMONIC D is not a whole number.
It does to oscillator D what sync B does to B.

### split

<!-- key: p.ga-ps -->
split — how round the coils are: exact keeps them round at any setting, and the circuit's own parts let them flatten as HARMONIC C changes.
The carrier C is split into two phases, exactly ±45° at every frequency, or through the article's RC networks, C9-R24 leading 45° at 339 Hz and C10-R25 lagging 45° at 33.9 kHz.
Through the networks the split, and with it the figure's depth, changes with C's frequency.

### slip B

<!-- key: p.ga-slb -->
slip B — makes the bulges travel slowly along the figure.
How fast B slides against A, in hertz off lock, as the circuit's imperfect sync let it.
0 holds it still. It adds to the slip a free-running B already has, and scales with SPEED.

### slip C

<!-- key: p.ga-slc -->
slip C — makes the coils crawl along the figure like a barber pole.
How fast the carrier C slides against A, in hertz off lock.
0 holds them still.

### slip D

<!-- key: p.ga-sld -->
slip D — makes the whole figure slowly roll and tumble.
How fast D slides against A, in hertz off lock, as a Lissajous figure rolls off a whole ratio.
0 holds it still.

### harmonics

<!-- key: p.stext-harm -->
harmonics — how sharp the letters are: few melt them into loops, many draw them crisply.
How many Fourier harmonics of each glyph's beam path are kept.
Few and the letters melt into loops; many and they sharpen.

### system

<!-- key: p.smorph-sys -->
system — which of nineteen chaotic figures is drawn, A to S. Between two, it is a blend of both.
They are the Sprott A…S catalog.
With the rate at zero a fraction is part way between two systems, a blend of their coefficients, which is seldom an attractor;
while the rate steps the machine it plays whole systems only.

### rate

<!-- key: p.smorph-rate -->
rate — how fast the figure changes into the next one, in figures a minute. 0 holds it where SYS puts it.

### gravity

<!-- key: p.bounce-grav -->
gravity — how hard the ball is pulled down.

### bounce

<!-- key: p.bounce-rest -->
bounce — how high the ball comes back up: high keeps it going, low lets it die down.
It is how much of its energy the ball keeps at each bounce.

### drift

<!-- key: p.bounce-drift -->
drift — how fast the ball moves sideways.

### height

<!-- key: p.bounce-height -->
height — how high the ball starts. Press DROP, under the monitor, to see it.
In court units above the floor.

### speed

<!-- key: p.pong-speed -->
speed — how fast the ball travels.

### paddle

<!-- key: p.pong-paddle -->
paddle — how tall the paddles are.

### skill

<!-- key: p.pong-skill -->
skill — how well the machine plays: low lets balls past, high seldom misses.

### left

<!-- key: p.pong-pad-l -->
left — moves the left paddle up and down. Turning it takes the paddle over from the machine.
Turn it to take the paddle from the machine; while the machine or the keys drive it, it turns by itself to follow.

### right

<!-- key: p.pong-pad-r -->
right — moves the right paddle up and down. Turning it takes the paddle over from the machine.
Turn it to take the paddle from the machine; while the machine or the keys drive it, it turns by itself to follow.

### sides

<!-- key: p.polyhedron-p -->
sides — how many sides each face has: 3 triangles, 4 squares, 5 pentagons, 6 hexagons.
With meet it names the shape {sides, meet}: from the tetrahedron {3,3}, one more side is the cube {4,3}.

### meet

<!-- key: p.polyhedron-q -->
meet — how many faces meet at each corner.
From the tetrahedron {3,3}, one more is the octahedron {3,4} and two more the icosahedron {3,5}.
Where the corners' angles make a full turn the faces lie flat (a tiling of the plane);
past that they tile the hyperbolic plane, drawn in Poincaré's disk.

### morph

<!-- key: p.polyhedron-morph -->
morph — cuts the solid's corners off, deeper and deeper, until it has become another solid.
At 1 the cuts meet (the rectified solid, the cuboctahedron between the cube and the octahedron) and at 2 it is the dual. + and − step to the next named solid, 0 back to the solid.
Acts on a solid, not a tiling.

### operator

<!-- key: p.polyhedron-op -->
operator — remakes the solid by one rule: cut its corners, stretch its faces apart, or raise a point on each.
They are Conway's operators: dual, ambo, truncate, kis, expand and bevel.
Acts on a solid, not a tiling.

### kis

<!-- key: p.polyhedron-kis -->
kis — a pyramid on every face: out above 0, pressed in below. + raises them, 0 flattens them, − presses them in.
Acts on a solid, not a tiling.

### dimensions

<!-- key: p.polyhedron-dim -->
dimensions — 3 draws the solid, 2 one of its faces, flat.
The solid is {p,q} and the polygon {p}: drop the last number of the Schläfli symbol and what is left is the face, so the tetrahedron becomes the triangle and the cube the square.
morph and kis act on it as on a solid, one dimension down: morph cuts the corners through the 2p-gon to the turned polygon, and kis raises a point on every edge, a star: on the pentagon, kis −0.43 is the pentagram's outline, its inner corners at 0.382 of the outer, which is 1/φ².

### form

<!-- key: p.chestahedron-form -->
form — which of Frank Chester's forms.
solid: the tetrahedron, the chestahedron and the cube. star: a pentagram folded into its top. inner: the rubber band, the hexagrams, the cube and the merkaba inside it. sphere: its sphere, the seed and flower of life, the cube around.
bell: its edges spun. air: turned inside out. deca: its corners cut by half, the thirteen-faced decatria. heart: nested cones with the fibers' angle turning through them.
spin: a tetrahedron turned in the cube through the chestahedron and the octahedron. first: his first seven-sided form, four of them round a tetrahedron. roll: the paper disk rolled into the heart's cone.
fire: his double heart, one body with a heart at each end pointing in to a waist, the small one turned square to the big. beat: the wire solid split in two and turned both ways. bubble: the soap bubble in the wire solid, and the ventricles.

### morph

<!-- key: p.chestahedron-morph -->
morph — runs the form's transformation; 1 is the form as Chester shows it.
solid: 0 the tetrahedron, 1 the chestahedron, 2 the cube. star: the pentagram folds up to 1, then closes the gap to the exact solid by 2. inner: the band rides up the sides, a regular hexagon at 1.
bell: the edges turn through 120° by 1, and on to 2 the three cones come in. air: inside out at 1 and back at 2. deca: the corners cut, the decatria at 1 and the dual at 2. heart: the fibers' angle, 60° at 1.
spin: tetrahedron, chestahedron at ½, octahedron at 1, back to the other tetrahedron at 2. first: the four pieces drawn apart. roll: flat at 0, rolled four times at 1, eight at 2.
fire: the small heart turns, square to the big at 1. beat: the halves turn ±30° per unit, a six-pointed star at 1, one solid again at 2. bubble: the solid at 0, the bubble at 1, rounder at 2.

### detail

<!-- key: p.chestahedron-detail -->
detail — how much is added. solid: the cube it is cut from (2), the cube it fits (3). star: the exact solid beside it (1). inner: the hexagrams (1), the cube on the lower hexagon (2), merkaba (3), core sphere (4).
sphere: the seed of life (1), the cube around (2), the flower of life (3), the 26° cone and its core sphere (4). bell: more turned copies. deca: the chestahedron round it (1). heart: one cone (0) or eight (1).
spin: the cube (1), the solid traced through time (2 up). first: the tetrahedron in the middle (1). roll: the √3 chord (0), six of them (1), parallel lines (2 up).
fire: more rings and lines on the lobes. beat: the band's star (1), the paths the halves turn through (2 up). bubble: the wire solid (1), the right ventricle (2), tilted 36° as the heart sits (3).

### form

<!-- key: p.sacred-form -->
form — which figure.
vesica: two circles of one radius, each through the other's center. seed: the Seed of Life, six circles round one. flower: the Flower of Life, the lattice of circles each through six others' centers.
fruit: the Fruit of Life, thirteen circles that touch and never cross. metatron: Metatron's Cube, the Fruit's thirteen centers each joined to every other.
golden: the golden rectangle, its whirling squares and the spiral of quarter circles through them. sunflower: Vogel's model of a sunflower's seeds, each turned the golden angle from the last.
merkaba: the hexagram, and in dim 3 the star tetrahedron. kepler: Kepler's nested polygons between circles (1595), and in dim 3 his five solids between the planets' spheres (1596).
penrose: Penrose's rhombs, five-fold and never repeating, and in dim 3 the rhombic triacontahedron. sriyantra: the Sri Yantra's nine interlocking triangles, and in dim 3 the Meru.

### morph

<!-- key: p.sacred-morph -->
morph — how far the construction is drawn, stroke by stroke in the order compass and straightedge make it: 0 nothing, 1 the whole figure as it is usually shown.
Past 1 the figure twists into a vortex, each point turned about the center by its distance from it, half a turn at the rim by 2. sunflower: past 1 the angle between seeds moves off the golden angle, 2% by 2, and the spirals break into spokes.

### detail

<!-- key: p.sacred-detail -->
detail — how much there is. vesica: the line of centers and the lens's axis (1), the two equilateral triangles (2), the √3 rectangle round the lens (3).
seed: the circle round it (1), the hexagram through its centers (2). flower: rings, one more than detail, to six. fruit: the hexagons through its centers (1). metatron: the circles under the lines (1).
golden: four squares and two more for each step. sunflower: 150 seeds and 150 more for each step. merkaba: the hexagon (1), the circle round it (2).
penrose: three generations of the tiling and one more a step, to seven. sriyantra: the circle round the triangles (1), the lotus rings (2), the bhupura (3); in dim 3 the Meru's lower steps from 1.
In dim 3: vesica: the line of centers (1), the triangles (2). seed: the cube (1). flower: one shell of spheres to 1, two from 2. fruit: the cuboctahedron through its centers (1). metatron: the spheres under the lines (1).
golden: the icosahedron's edges (1). merkaba: the cube round it (2), the octahedron the two tetrahedra share (3).

### dimensions

<!-- key: p.sacred-dim -->
dimensions — 2 draws the figure flat, 3 as the solid whose shadow it is: looking straight down the screen's axis, the solid gives back the drawing.
The Egg of Life's eight spheres down a cube's diagonal are the Seed of Life; the star tetrahedron down the same axis is the hexagram; the sphere packing whose first shell is Fuller's vector equilibrium is the Flower of Life's lattice in layers.
The golden rectangles become three at right angles, whose corners are the icosahedron's, and the sunflower becomes the Fibonacci sphere.

### form

<!-- key: p.polychora-form -->
form — which of the six regular solids of four dimensions is drawn.
5-cell: five tetrahedra, the simplest. tesseract: eight cubes. 16-cell: sixteen tetrahedra. 24-cell: twenty-four octahedra. 120-cell: 120 dodecahedra, with 600 corners. 600-cell: 600 tetrahedra.

### xw

<!-- key: p.polychora-xw -->
xw — turns the solid from left and right into the fourth direction, in degrees.
What was near in the fourth direction goes off to the side, and what was at the side comes near.

### yw

<!-- key: p.polychora-yw -->
yw — turns the solid from up and down into the fourth direction, in degrees.

### zw

<!-- key: p.polychora-zw -->
zw — turns the solid from front and back into the fourth direction, in degrees.

### view

<!-- key: p.polychora-view -->
view — how much larger what is near in the fourth direction is drawn.
At 0 there is no perspective, and the near and the far side of the solid lie on each other. The figure never goes farther out than its corners do.

### form

<!-- key: p.quasicrystal-form -->
form — which tiling is drawn.
penrose: two rhombs, with a turn of five. octagonal: a square and a rhomb, with a turn of eight. dodecagonal: a square and two rhombs, with a turn of twelve. icosahedral: two leaning boxes that fill space, with the turns of an icosahedron.

### cells

<!-- key: p.quasicrystal-cells -->
cells — how many edges of a tile there are from the middle to the rim.
More makes the tiles smaller, not the picture larger. The solid one stops at 5.

### shift

<!-- key: p.quasicrystal-shift -->
shift — moves the slice across the grid that the tiling is cut from.
A few tiles at a time change places, three rhombs or four boxes turning over in the outline they had. It never comes back to the same tiling.

### roof

<!-- key: p.quasicrystal-roof -->
roof — lifts each corner of a flat tiling by its height in the grid, so the tiles make a landscape. The solid tiling leaves it alone.

### apart

<!-- key: p.quasicrystal-apart -->
apart — draws each tile in from its neighbors, so that each can be seen by itself.

### form

<!-- key: p.gyroid-form -->
form — which of the endless curved surfaces is drawn.
gyroid: Schoen's, with no straight line in it. schwarz-p: a room with a round door in each of its six walls. schwarz-d: tunnels along the diamond's bonds, four meeting at each joint.
neovius: Schwarz P's doors with twelve more tunnels between them, out along the edges. i-wp: Schoen's, tunnels from each center to the eight corners round it. fischer-koch-s: a tighter weave, its tunnels meeting in threes. lidinoid: the gyroid's cousin, with finer necks.
schwarz-h: floors of triangles, each joined by a neck to the floor above or below it. schwarz-clp: walls that cross walls, with tunnels where they would meet, first on one side and then on the other.
morph blends it into the next one. The lidinoid and the last go to the gyroid.

### morph

<!-- key: p.gyroid-morph -->
morph — blends the surface into the next one on form: 0 is form's own, 1 the next one's.
It blends the two functions, so the holes join and part on the way. From schwarz-p it runs to schwarz-d, from the gyroid to schwarz-p.

### level

<!-- key: p.gyroid-level -->
level — swells one side of the surface and shrinks the other. At 0 both sides are equal.
Which level of the function is drawn: 0 is the surface that parts space into two equal labyrinths.
Turned up, one side swells and its channels widen as the other's thin, break into pieces and are gone by 1. Turned down, the other way round. With cut at a solid it is how much of the block is cheese.

### wall

<!-- key: p.gyroid-wall -->
wall — how thick the surface is: 0 is one thin skin, more gives it two sides with a gap between.
It is on level's scale, and is the sheet a 3D printer lays down. 0 is the bare surface. Past what level leaves it, one side is gone.

### cells

<!-- key: p.gyroid-cells -->
cells — how many times the pattern repeats across the cube.
One repeat is one period of the surface.
More of them need more lines to read.

### lines

<!-- key: p.gyroid-lines -->
lines — how closely the surface is ruled: more lines show its shape better.
How many planes cut the surface along each of the three axes. Each line drawn is where one of them meets it.

### cut

<!-- key: p.gyroid-cut -->
cut — what shape the endless surface is cut to: a cube or a ball.
It bounds the surface, which itself runs on forever.
cube and ball leave it open at the edge, a sheet. solid block and solid ball close it there, so that it is the outside of a solid: the labyrinth level fills, or the wall when wall is up.

### ripple

<!-- key: p.gyroid-ripple -->
ripple — how far the sound swells the surface: each beat and each syllable is a ring that goes out from the middle. 0 is off.
It adds to level, from place to place: where a ring is, one labyrinth is wider, by as much as the sound was loud when the ring set out. In silence the surface stands still at level.
The rings are of how loud the rack's sound is, not of the sound's own wave, which goes too fast to be seen. The bass and what is above it are measured apart and the louder one counts, each against its own loudest of the last seconds, so that a voice makes rings beside a drum.
A note that is held swells the whole surface alike.

### speed

<!-- key: p.gyroid-speed -->
speed — how fast the rings of ripple go out, and so how far apart they are.
The cube's sides are 1.5 from the middle, and the number is how far a ring goes in a second. At the top a beat fills the whole cube, and at the bottom the last five seconds stand in it, a ring for each beat.
It does nothing while ripple is 0.

### chord

<!-- key: p.gyroid-chord -->
chord — on, the notes you hold set how many times the pattern repeats across, up and in depth, each apart.
They stand in the notes' ratio, the nearest small whole numbers, by the rule of the Lissajous's keys switch: a major triad is 4:5:6 and a minor one 10:12:15.
The lowest three notes count. One note is 1:1:2, and two are their ratio with the lower note an octave up in depth. The last chord stays while no key sounds.
cells is still how many there are, as the mean of the three. form, morph, level and wall stay yours.
The Equation panel keeps the formula of the even pattern.

### form

<!-- key: p.soapfilm-form -->
form — which film is drawn.
catenoid: what a film between two rings takes, narrow in the middle. enneper: a sheet whose corners curl up and down and pass through one another. scherk: a saddle that runs up two walls and down the other two.
costa: a flat sheet with a trumpet above it and one below, and tunnels between them. C. Costa found it in 1982, when nobody had found a new one of its kind for two hundred years.

### bend

<!-- key: p.soapfilm-bend -->
bend — curls the film into its partner without stretching it: 0 is the film form names, 1 the partner.
Every length and every angle drawn on the film stays as it was. From the catenoid to the helicoid, from Scherk's saddle to a piece of his tower.

### size

<!-- key: p.soapfilm-size -->
size — how much of the film is drawn: more goes farther out, where these films run on forever.

### lines

<!-- key: p.soapfilm-lines -->
lines — how closely the film is ruled: more lines show its shape better.

### form

<!-- key: p.algebraic-form -->
form — which of the famous curved surfaces is drawn.
tanglecube: a cube of eight lobes with a tunnel through each face. clebsch: the cubic with 27 real straight lines. cayley: the cubic with four nodes, points where it pinches to a cone. kummer: the quartic with sixteen. barth: the sextic with sixty-five.

### level

<!-- key: p.algebraic-level -->
level — swells or shrinks the surface, so that its parts join up or come apart. 0 is the surface as it is known.
A constant added to the polynomial.
Turned up, every node of cayley, kummer and barth opens into a neck; turned down, the surface parts there. On tanglecube it closes the tunnels, or thins the bars between the lobes until they part.

### size

<!-- key: p.algebraic-size -->
size — how much of the surface is in the frame: 1 is its usual view, more takes in more of it, and less looks closer at the middle.

### lines

<!-- key: p.algebraic-lines -->
lines — how closely the surface is ruled: more lines show its shape better.
How many planes cut the surface along each of the three axes. Each line drawn is where one of them meets it.

### cut

<!-- key: p.algebraic-cut -->
cut — what shape the surface is cut to, for all of them but the tanglecube run on forever.
cube and ball leave it open at the edge. solid block and solid ball close it there, so that it is the outside of a solid, the side where the polynomial is negative.

### form

<!-- key: p.onesided-form -->
form — which one-sided surface is drawn.
mobius: a band closed after a half turn. klein-eight: a figure eight swept round in a ring and turned over on the way. klein-bottle: a bottle whose neck goes in through its own wall and opens at the bottom.
roman: three hollows that meet in a point, found by J. Steiner in Rome in 1844. boy: W. Boy's of 1901, three lobes round an axis, smooth everywhere.
morph blends it into the next one, and the last into the first.

### morph

<!-- key: p.onesided-morph -->
morph — blends the surface into the next one on form: 0 is form's own, 1 the next one's.
From roman to boy every surface on the way is one of their kind. Between the others each point goes straight to its new place.

### twist

<!-- key: p.onesided-twists -->
twist — how many half turns the strip and the figure eight make on the way round.
Odd numbers give one side and even numbers two. The other surfaces have no twist to count.

### part

<!-- key: p.onesided-part -->
part — how much of the way round is drawn: 1 is the whole surface, less leaves it open.

### lines

<!-- key: p.onesided-lines -->
lines — how closely the surface is ruled: more lines show its shape better.

### form

<!-- key: p.knots-form -->
form — which knot is drawn.
torus: one that winds on a doughnut, as round and thru say. figure-eight: the simplest after the trefoil, and the same as its mirror image. three-twist: a loop twisted three half turns and hooked through itself.
stevedore: a stopper at the end of a rope. square: the reef knot, two trefoils that mirror each other on one string.

### round

<!-- key: p.knots-around -->
round — how many times a torus knot goes round the hole. The other knots leave it alone.

### through

<!-- key: p.knots-through -->
through — how many times a torus knot goes through the hole. The other knots leave it alone.
If round and thru share a factor, there are that many loops, each linked with the others.

### depth

<!-- key: p.knots-depth -->
depth — how far the strands pass one behind another where they cross. For a torus knot it is how fat the doughnut is.

### thick

<!-- key: p.knots-thick -->
thick — the radius of the tube. At 0 the knot is a bare line.
Past where two strands meet, the tubes run into each other.

### lines

<!-- key: p.knots-lines -->
lines — how closely the tube is ruled: more lines show its shape better.

### form

<!-- key: p.vibration-form -->
form — what rings: a square plate, a round plate or a ball.

### a

<!-- key: p.vibration-a -->
a — the first number of the mode.
On a square plate it is how many half waves there are along one side. On a round plate it is how many still lines go through the middle, and on a ball how many go through the poles.

### b

<!-- key: p.vibration-b -->
b — the second number of the mode.
On a square plate it is how many half waves there are along the other side. On a round plate and a ball it is how many still circles go round the middle or the axis.
Where a and b name no way to ring, the nearest that is one is taken, and MODE shows it.

### twin

<!-- key: p.vibration-twin -->
twin — how much of the mode's twin is added, or taken away below 0.
On a square plate the twin has a and b changed about, and the still lines join and part as it is turned. On the others it is the same mode turned, so the lines go round.

### phase

<!-- key: p.vibration-phase -->
phase — where in its swing the shape is, in degrees: 0 is farthest, 90 flat, 180 farthest the other way.
Modulate it for the shape to ring.

### depth

<!-- key: p.vibration-depth -->
depth — how far the shape bends. A real plate bends less than you could see.

### show

<!-- key: p.vibration-show -->
show — what is drawn.
net: the shape itself. sand: the lines that stay still, where sand gathers. both: one on the other.

### lines

<!-- key: p.vibration-lines -->
lines — how closely the net is ruled.

### follow

<!-- key: p.vibration-follow -->
follow — has the loudest note choose the mode and bend the shape.
A higher note chooses a mode with more lines, by the pitch the shape itself would have: the lowest mode is at C1, and notes close together may choose the same one. a and b are left alone meanwhile, and take over again when it is off.

### Quad window

<!-- key: p.quad-win -->
win — how much sound is drawn, in turns of the lowest note: 4 is once round for a major chord, and more shows how the chord drifts.

### Quad lag

<!-- key: p.quad-lag -->
lag — how far back a row with no signal of its own looks into one that has, in degrees of that note's turn: 90 makes a single note a round ring. Does nothing while all four rows have their own.

### Quad round

<!-- key: p.quad-round -->
rnd — how much of each note's overtones is smoothed away: at 1 only its pitch is left and the figure is all curves, at 0 the instrument's own tone wrinkles it.

### Quad XW

<!-- key: p.quad-xw -->
xw — turns the figure between left-right and the fourth dimension, in degrees.

### Quad YW

<!-- key: p.quad-yw -->
yw — turns the figure between up-down and the fourth dimension, in degrees.

### Quad ZW

<!-- key: p.quad-zw -->
zw — turns the figure between near-far and the fourth dimension, in degrees.

### Quad turn

<!-- key: p.quad-turn -->
turn — keeps the figure turning as XW does, in degrees a second; 0 holds it still.

### Quad view

<!-- key: p.quad-view -->
view — how strongly the fourth dimension is drawn in perspective: 0 ignores it, and more makes what is near in it larger.

### Quad lock

<!-- key: p.quad-lock -->
lock — on, each note is drawn from the same place in its turn every time, so a held chord stands still; off, the figure moves as the notes slide past one another.

### Harmony Torus path

<!-- key: p.harmony-path -->
path — how many chords back the white path goes; 0 draws none.

### Harmony Torus follow

<!-- key: p.harmony-follow -->
foll — how far each new chord is brought to the front: at 0 every chord has a fixed place, at 1 the notes slide round the torus until the chord faces you.

### Harmony Torus thickness

<!-- key: p.harmony-fat -->
fat — how thick the tube is beside the ring.

### Harmony Torus names

<!-- key: p.harmony-names -->
name — the notes' names beside them, or none.

### Harmony Torus look

<!-- key: p.harmony-look -->
look — beam draws it as one beam would on an XY scope, so the line width, trail, phosphor and colors act on it and Model Out plays it; solid draws discs on a shaded tube.

### Harmony Torus chord

<!-- key: p.harmony-chord -->
chord — has one key of the Keys play a chord of KEY and SCALE: the note and every other one above it, three notes or, at 7th, four. A key outside the scale plays the one below it. Small triangles then mark the chords that follow well. Off, a key is a note. It works while the torus is on show.

### Harmony Torus key

<!-- key: p.harmony-key -->
key — the home note of the chords that CHORD and PLAY use. Does nothing while both are off.

### Harmony Torus scale

<!-- key: p.harmony-scale -->
scale — whether the chords are of the major or the minor scale on KEY. Does nothing while CHORD and PLAY are off.

### Harmony Torus play

<!-- key: p.harmony-play -->
play — press a triangle of the torus to hold its chord on the Keys, and drag to walk from chord to chord. A press beside the torus still turns it. Off, a drag anywhere turns it.

### Song Sphere lag

<!-- key: p.songsphere-lag -->
lag — how far back in time the ribbon looks, in degrees of the lowest note's turn: 90 makes a pure tone a true ring, and other settings give every sound another figure.

### Song Sphere width

<!-- key: p.songsphere-wide -->
wide — how wide the ribbons are, in degrees of the sphere.

### Song Sphere fade

<!-- key: p.songsphere-fade -->
fade — how long a chord is remembered, in seconds.

### Song Sphere keep

<!-- key: p.songsphere-keep -->
keep — how many chords are remembered; 0 shows only the one sounding.

### Song Sphere apart

<!-- key: p.songsphere-apart -->
apart — how far each note's chords lie from those a fifth above it, in degrees round the sphere; at 0 all lie on the same spot.

### Song Sphere follow

<!-- key: p.songsphere-follow -->
foll — how far the sphere turns to face the chord sounding: at 0 it stands still, at 1 the chord comes to the front.

### Song Sphere look

<!-- key: p.songsphere-look -->
look — beam draws it as one beam would on an XY scope, so the line width, trail, phosphor and colors act on it and Model Out plays it; solid draws ribbons on a planet.

### Sound Tube window

<!-- key: p.soundtube-win -->
win — how much sound is drawn, in turns of the lowest note: 4 is once round for a major chord.

### Sound Tube round

<!-- key: p.soundtube-round -->
rnd — how much of each note's overtones is smoothed away: near 1 the path is all curves, at 0 the instrument's own tone wrinkles it.

### Sound Tube thickness

<!-- key: p.soundtube-thick -->
thick — how wide the coil, or the solid tube, is where the sound is loudest.

### Sound Tube loudness

<!-- key: p.soundtube-loud -->
loud — how much the width follows the loudness: at 0 the coil is as wide all along and always.

### Sound Tube turn

<!-- key: p.soundtube-turn -->
turn — keeps the figure turning through the fourth dimension, in degrees a second; 0 holds it still.

### Sound Tube look

<!-- key: p.soundtube-look -->
look — beam winds the path as a coil, as one beam would on an XY scope, so the line width, trail, phosphor and colors act on it and Model Out plays it; solid draws a shaded tube.

### Played String play

<!-- key: p.string-play -->
play — how the pointer plays the string where it touches it: pluck pulls it and lets go, bow sounds while you hold it, strike hits it. Off, a drag turns the view.

### Played String note

<!-- key: p.string-note -->
note — the string's pitch, as a MIDI note: 48 is the C below middle C, and 12 more is an octave up. The next touch has it.

### Played String ring

<!-- key: p.string-ring -->
ring — how many seconds the string sounds for after it is let go. High overtones die sooner.

### Played String stiffness

<!-- key: p.string-stiff -->
stiff — how stiff the string is: its overtones move up out of tune, as in a piano's low strings, and at 1 it clangs. The bow does not mind it.

### Played String slowness

<!-- key: p.string-slow -->
slow — how many times slower than it moves the string is seen to swing. The sound does not change.

### Number Tree prime

<!-- key: p.padic-prime -->
prime — the number whose factors count: two numbers are close when it divides their difference many times. 2 goes with octaves, 3 with fifths, 5 with major thirds, 7 with sevenths.

### Number Tree slide

<!-- key: p.padic-slide -->
slide — from the ordinary line at 0 to the tree at 1. Route an LFO to it in the Mod matrix to have it move. With MOVE above 0 this is how far toward the tree the numbers go before they turn back.

### Number Tree levels

<!-- key: p.padic-levels -->
level — how many times the tree forks. It stops at 8 for 2, at 5 for 3 and at 3 for 5 and 7, which keeps it under 350 numbers.

### Number Tree dimensions

<!-- key: p.padic-dim -->
dim — the tree flat in the plane, or standing in space. Flat, it opens facing you and still.

### Number Tree move

<!-- key: p.padic-move -->
move — how fast the numbers go to the line and back; at 0 they stay where SLIDE is.

### Number Tree names

<!-- key: p.padic-names -->
name — the numbers written beside 0, 1, the powers of the prime and the notes sounding, or no writing.

### Number Tree slew

<!-- key: p.padic-slew -->
slew — how slowly the beam follows, as an amplifier too slow for its input: at 0 it goes straight from fork to fork, and more rounds the corners and brightens where the beam arrives.

### Number Tree look

<!-- key: p.padic-look -->
look — beam draws it as one beam would on an XY scope, so the line width, trail, phosphor and colors act on it and Model Out plays it; solid draws shaded beads and branches.

### Rubber Bands dots

<!-- key: p.bands-dots -->
dots — how many dots there are; turning it, or DIM, puts dragged dots back. A chord brings its own.

### Rubber Bands share

<!-- key: p.bands-share -->
share — which dots share something: mixed groups, all of them one thing, each with the next, or each with the next two.

### Rubber Bands values

<!-- key: p.bands-values -->
vals — how many values each shared thing can have: 2 is one yes or no, and 4 costs twice as much, 8 three times.

### Rubber Bands dimensions

<!-- key: p.bands-dim -->
dim — the dots in the plane, where a cost is half a band's length, or in space, where it is the mean width of the shape round them.

### Rubber Bands drift

<!-- key: p.bands-drift -->
drift — how far the dots wander; at 0 they rest, a unit from their neighbors.

### Rubber Bands notes

<!-- key: p.bands-notes -->
notes — on, a chord takes the dots for its notes, placed by fifths, with one band round them; off, the dots ignore the sound.

### Rubber Bands names

<!-- key: p.bands-names -->
name — the costs and the notes' names written on the picture, or no writing.

### Rubber Bands look

<!-- key: p.bands-look -->
look — beam draws it as one beam would on an XY scope, so the line width, trail, phosphor and colors act on it and Model Out plays it; solid draws shaded beads and bands.

### Unit Distances set

<!-- key: p.unitdist-set -->
set — which dots: a square grid, a triangular grid, the number field of the 2026 recipe at its smallest, or triangles added together. DIM gives each its version in space.

### Unit Distances step

<!-- key: p.unitdist-step -->
step — which length counts as one step, of the five picked for each SET: four from the shortest up, and a fifth, which on the cube is 3; STEP under the knobs says what it is.

### Unit Distances size

<!-- key: p.unitdist-size -->
size — how many dots; some sets grow only every second notch.

### Unit Distances dimensions

<!-- key: p.unitdist-dim -->
dim — the dots in the plane, as in Erdős's question, or in space.

### Unit Distances sweep

<!-- key: p.unitdist-sweep -->
sweep — how fast rings of light go out from the middle while no note sounds; 0 has none.

### Unit Distances names

<!-- key: p.unitdist-names -->
name — the counts and the step written under the picture, or no writing. They are always under the knobs, with the step.

### Unit Distances look

<!-- key: p.unitdist-look -->
look — beam draws it as one beam would on an XY scope, so the line width, trail, phosphor and colors act on it and Model Out plays it; solid draws shaded beads and rods.

### Coupled Pair coupling

<!-- key: p.coupled-couple -->
couple — how strongly the two are drawn together. At 0 not at all; past 1, the middle of the knob, they fall into step. How far past sets how fast.

### Coupled Pair listening

<!-- key: p.coupled-listen -->
listen — one: only the second listens, and follows the first. both: each goes half the way toward the other. A small gap closes at the same COUPLE, but a wide one can stay open: two Lorenz flows may stop dead, one in each wing.

### Coupled Pair difference

<!-- key: p.coupled-differ -->
differ — how much faster the second runs, in percent. Turned up, they follow each other only roughly, however far COUPLE is up. It cannot be 0: two that were quite alike would never part again.

### Coupled Pair nudge

<!-- key: p.coupled-nudge -->
nudge — turning it, either way, pushes the second aside by as much as you turned, or both half as far and opposite ways when both listen. Where it stands does nothing. With COUPLE past 1 they find each other again. A drum routed to it on the Mod matrix knocks them apart on every hit.

### Coupled Pair flow

<!-- key: p.coupled-flow -->
flow — which chaotic flow both run on. Changing it starts them again, apart.

### Coupled Pair view

<!-- key: p.coupled-view -->
view — x1 x2 draws x of one against x of the other, a straight diagonal line when they are in step; two draws both figures.

### Chair Tiling level

<!-- key: p.chair-levels -->
level — how many times chairs are put together into one twice as large: 0 is a single solid, 1 is 8 of them, 2 is 64 and 3 is 512.

### Chair Tiling lit

<!-- key: p.chair-lit -->
lit — which size of chair is drawn bright and pulled apart by APART: 0 is the solids themselves, 1 the chairs of eight, and so on up to LEVEL.

### Chair Tiling apart

<!-- key: p.chair-spread -->
apart — how far the chairs of the LIT size are pulled away from each other; at 0 they touch, as they do in the tiling. It does nothing with LIT as high as LEVEL.

### Chair Tiling shift

<!-- key: p.chair-shift -->
shift — lays the endless pattern over itself, moved to the side by so many cubes, and brightens each solid that lies exactly on another. No step lights them all. 0 has no second copy.

### Chair Tiling marks

<!-- key: p.chair-marks -->
marks — on, the bumps and dents that say which faces may meet, drawn much larger than they are. They show at LEVEL 0 and 1.

### Zeta Path from

<!-- key: p.zeta-from -->
from — the height the path starts at. Turn it to move along the line, or route a sound to it.

### Zeta Path long

<!-- key: p.zeta-long -->
long — how much height is drawn, from FROM up.

### Zeta Path sigma

<!-- key: p.zeta-sigma -->
sigma — the line's other part. At 0.50 the path goes through the middle at each zero, and anywhere else it misses. GAP under the knobs says by how much.

### Zeta Path dimensions

<!-- key: p.zeta-dim -->
dim — the path in the plane, or with its height drawn upward as well.

### Zeta Path names

<!-- key: p.zeta-names -->
name — the heights of the zeros written on the picture, or no writing.

### Elliptic Curve a

<!-- key: p.elliptic-a -->
a — the number in front of x. Below 0 the curve can have a loop. Over a prime it is taken to the nearest whole number.

### Elliptic Curve b

<!-- key: p.elliptic-b -->
b — the number on its own. A and B together decide whether the curve is one piece or two, and where it is singular. Over a prime it is taken to the nearest whole number.

### Elliptic Curve point

<!-- key: p.elliptic-point -->
point — which point is added to itself: how far round it is, by its hidden angle. On a curve with a loop it is on the loop.

### Elliptic Curve steps

<!-- key: p.elliptic-steps -->
steps — how many times the point is counted: 1 is the point alone, 2 adds it to itself once.

### Elliptic Curve over

<!-- key: p.elliptic-over -->
over — real numbers draw the smooth curve; prime draws the same curve counted as on a clock with PRIME hours, a cloud of dots.

### Elliptic Curve prime

<!-- key: p.elliptic-prime -->
prime — how many hours the clock has. It acts with OVER at prime.

### Elliptic Curve names

<!-- key: p.elliptic-names -->
name — P, 2P, 3P written beside the points, or no writing. A name that has no room is left out.

### Foldless Map bend

<!-- key: p.foldless-bend -->
bend — from the plain grid, 0, to what the map makes of it, 1. Only the 1 is the real map; the way there is a slide between the two pictures.

### Foldless Map sheets

<!-- key: p.foldless-sheets -->
sheets — how many grids lie behind each other. 1 is easiest to follow.

### Foldless Map wide

<!-- key: p.foldless-wide -->
wide — how far the grid goes to each side. The outer two of the three points are at 1.00; below that they are not on the grid and are not drawn.

### Billiards table

<!-- key: p.billiard-table -->
table — a triangle, an ellipse, a stadium (two half circles with straight walls between) or a smooth table with three soft bulges.

### Billiards shape

<!-- key: p.billiard-bend -->
shape — bends the table. The triangle's top corner leans over, with all sides alike at 0.50. The others are a circle at 0: the ellipse gets flatter, the stadium longer and the smooth table bulges more.

### Billiards start

<!-- key: p.billiard-start -->
start — where across the table the ball begins, from the left wall to the right.

### Billiards aim

<!-- key: p.billiard-aim -->
aim — the way the ball goes first, in degrees: 0 is to the right and 90 up.

### Billiards bounces

<!-- key: p.billiard-bounces -->
bounce — how many times the ball meets the wall before the picture ends.

### Billiard Room room

<!-- key: p.billiard3-room -->
room — an ellipsoid, a box, a tetrahedron (four triangles) or a capsule (a pipe with round ends).

### Billiard Room shape

<!-- key: p.billiard3-bend -->
shape — bends the room. The ellipsoid is a ball at 0, a flat cake at 0.50 and a long egg at 1. The box and the tetrahedron are flat below 0.50, with all edges alike there, and tall above. The capsule is a ball at 0 and gets thinner.

### Billiard Room start

<!-- key: p.billiard3-start -->
start — where in the room the ball begins, on a line from one wall to another. At 0.50, with TURN and TILT at 0, the box and the tetrahedron have a path that comes home.

### Billiard Room turn

<!-- key: p.billiard3-turn -->
turn — the way the ball goes first, turned about the upright, in degrees from the room's own way. That is along the ellipsoid and the capsule, and on the closed path in the other two.

### Billiard Room tilt

<!-- key: p.billiard3-tilt -->
tilt — the way the ball goes first, up or down, in degrees from the room's own way.

### Billiard Room bounces

<!-- key: p.billiard3-bounces -->
bounce — how many times the ball meets a wall before the picture ends. It ends sooner where the ball comes home, which HOME shows.

### Flat Chords count

<!-- key: p.flatchord-count -->
count — how many overtones the chord has, from the note itself up.

### Flat Chords beside

<!-- key: p.flatchord-beside -->
beside — the chord next to the flat one: none, plain (all added), random (a coin thrown for each) or shapiro (an old recipe for signs).

### Flat Chords throw

<!-- key: p.flatchord-pick -->
throw — which throw of the coins is shown. It acts with BESIDE at random.

### Flat Chords hear

<!-- key: p.flatchord-hear -->
hear — which chord Model Out plays, the flat one or the one BESIDE puts next to it. That one is drawn brighter. With BESIDE off it is always the flat one.

### Flat Chords dimensions

<!-- key: p.flatchord-dim -->
dim — the chords in the plane, or with time drawn upward as well.

### Double Cover network

<!-- key: p.dcover-net -->
net — which network: three solids drawn flat, K5, K3,3, Petersen's, Heawood's or a flower snark.

### Double Cover loop

<!-- key: p.dcover-loop -->
loop — the loop that is bright and heard, the others staying dim; 0 is all of them. Above the last loop it stays on the last.

### Double Cover apart

<!-- key: p.dcover-gap -->
apart — how far from the middle of a line its two loops run; at 0 both are on it.

### Double Cover dimensions

<!-- key: p.dcover-dim -->
dim — all loops on one plane, or each on a floor of its own.

### Mandelbrot Loop c across

<!-- key: p.mandelbrot-x -->
x — the number C, across. It acts while BULB is 0.

### Mandelbrot Loop c up

<!-- key: p.mandelbrot-y -->
y — the number C, up. It acts while BULB is 0.

### Mandelbrot Loop bulb

<!-- key: p.mandelbrot-bulb -->
bulb — puts C in the bulb whose point goes round this many places, 1 being the heart. At 0, X and Y place it.

### Mandelbrot Loop edge

<!-- key: p.mandelbrot-edge -->
edge — how far C is from the middle of its bulb, 0, to the edge, 1. It does nothing while BULB is 0.

### Mandelbrot Loop round

<!-- key: p.mandelbrot-round -->
round — which way from the middle of its bulb C is, in degrees; 0 is where the bulb is joined on. It does nothing while BULB is 0 or EDGE is 0.

### Mandelbrot Loop steps

<!-- key: p.mandelbrot-steps -->
steps — how many steps are drawn from the start, before the loop they lead to.

### Mandelbrot Loop dimensions

<!-- key: p.mandelbrot-dim -->
dim — the steps in the plane, or drawn upward one after another.

### Basins system

<!-- key: p.basins-system -->
system — what the map is of: a pendulum over three magnets, Newton's method, the driven Duffing oscillator, the Hénon map, the Newton-Leipnik system, the Lorenz system, or two more ways to find roots, Halley's and Chebyshev's.

### Basins point across

<!-- key: p.basins-x -->
x — where the picked start is across the map, from the left edge, -1, to the right one, 1.

### Basins point up

<!-- key: p.basins-y -->
y — where the picked start is up the map, from the bottom, -1, to the top, 1.

### Basins first constant

<!-- key: p.basins-a -->
a — the system's first constant, with the published value at 0: how high the pendulum hangs over the magnets, Newton's power, the Duffing drive, the Hénon map's bend, a of Newton-Leipnik, r of Lorenz. The model's page has the ranges, and A in the readouts the value.

### Basins second constant

<!-- key: p.basins-b -->
b — the system's second constant, with the published value at 0: the drag of the pendulum and of the Duffing oscillator, how much of its step Newton's method takes, how much the Hénon map keeps, b of Newton-Leipnik and of Lorenz.

### Basins slice

<!-- key: p.basins-slice -->
slice — which slice through all the starts the map is: the push the pendulum gets around the middle, where in its round the Duffing drive begins, or the third coordinate of Newton-Leipnik and Lorenz. The methods for roots and the Hénon map have only the one map, and it does nothing there.

### Basins middle across

<!-- key: p.basins-midx -->
mid x — the middle of the map across, in halves of the map as it opens.

### Basins middle up

<!-- key: p.basins-midy -->
mid y — the middle of the map up, in halves of the map as it opens.

### Basins zoom

<!-- key: p.basins-zoom -->
zoom — how far the map is magnified: each 1 doubles it, and at -1 it takes in twice as much.

### Basins shade

<!-- key: p.basins-shade -->
shade — how much darker a start is the longer it takes to settle. At 0 all are alike.

### Basins dimensions

<!-- key: p.basins-dim -->
dim — the map flat, or as hills: the longer a start takes to settle, the higher.

### Basins hear

<!-- key: p.basins-hear -->
hear — what Model Out plays: way is all of the path from the point into its final pattern, end the final pattern alone. An end that is one place is silent.

### Basins hand

<!-- key: p.basins-hand -->
hand — what a hand on the map does: pick puts the point where you press and drag, turn turns the view as on other models. Beside the map a hand always turns.

### Hopf Rings count

<!-- key: p.hopf-rings -->
rings — how many rings each torus has.

### Hopf Rings torus

<!-- key: p.hopf-torus -->
torus — how fat the torus is that the rings lie on: thin below 0, and fat with a narrow hole above.

### Hopf Rings tori

<!-- key: p.hopf-tori -->
tori — how many tori there are, one inside another.

### Hopf Rings turn

<!-- key: p.hopf-turn -->
4-D — a turn in the fourth dimension, in degrees. The rings change their size and place, and stay circles and linked.

### Hopf Rings ring

<!-- key: p.hopf-ring -->
ring — the ring that is brighter and that Model Out goes round; 0 is all of them in turn. Above the last ring it stays on the last.

### Hilbert Curve order

<!-- key: p.hilbert-order -->
order — how often the square is cut in four, or the cube in eight, with the line through all the parts. A cube goes no further than 4.

### Hilbert Curve bend

<!-- key: p.hilbert-bend -->
bend — folds the line up, from straight at 0 to the curve at 1.

### Hilbert Curve dimensions

<!-- key: p.hilbert-dim -->
dim — the line that fills a square, or the one that fills a cube.

### Hilbert Curve show

<!-- key: p.hilbert-show -->
show — what a sound lights: all its pitches, overtones too, or only its notes.

### Hilbert Curve names

<!-- key: p.hilbert-names -->
name — writes the names of the eight Cs beside the line.

### Escape Map type

<!-- key: p.escape-type -->
type — the rule z goes through again and again: Mandelbrot's, the cubic, Burning Ship, Celtic, Tricorn, Spider, Magnet, Lambda, sine, McMullen's rings, Glynn, Phoenix, Buffalo, Magnet II, Nova, Collatz, the teardrop, the ringlets, the twin discs or √(z⁴) + c.

### Escape Map x

<!-- key: p.escape-x -->
x — where the picked place is across the map, from the left edge, -1, to the right one, 1.

### Escape Map y

<!-- key: p.escape-y -->
y — where the picked place is up the map, from the bottom, -1, to the top, 1.

### Escape Map a

<!-- key: p.escape-a -->
a — the real part of c for the Julia set, with a well-known one at 0 and up to 2 either way. It does nothing where JULIA has the plain Mandelbrot set. Phoenix has it as its first constant.

### Escape Map b

<!-- key: p.escape-b -->
b — the imaginary part of c for the Julia set, as A is the real one. In Phoenix it is how much of the z before is added.

### Escape Map julia

<!-- key: p.escape-slice -->
julia — goes between a rule's Mandelbrot set and its Julia set, one step apart. The first eight types have the Mandelbrot set at 0 and the Julia set at 1, the others the Julia set at 0. Phoenix has only the one, and it does nothing there.

### Escape Map middle across

<!-- key: p.escape-midx -->
mid x — the middle of the map across, in halves of the map as it opens.

### Escape Map middle up

<!-- key: p.escape-midy -->
mid y — the middle of the map up, in halves of the map as it opens.

### Escape Map zoom

<!-- key: p.escape-zoom -->
zoom — how far the map is magnified: each 1 doubles it, and at -1 it takes in twice as much.

### Escape Map shade

<!-- key: p.escape-shade -->
shade — how much darker a place is the longer it takes to fly away. At 0 only the color says it.

### Escape Map dimensions

<!-- key: p.escape-dim -->
dim — the map flat, or as hills: the longer a place stays, the higher.

### Escape Map hand

<!-- key: p.escape-hand -->
hand — what a hand on the map does: pick puts the place where you press and drag, turn turns the view as on other models. Beside the map a hand always turns.

### Lyapunov Map word

<!-- key: p.lyapunovmap-word -->
word — whose turn it is to be the r of x' = r x (1 − x), A's or B's: AB, AAB, ABB, AABB, AAAB, AABAB, ABBBB, AAABBB, AABABB, AAAABBBB, ABAABBAB, or BBBBBBAAAAAA, the Zircon Zity.

### Lyapunov Map x

<!-- key: p.lyapunovmap-x -->
x — where the picked place is across the map, which is its A, from the left edge, -1, to the right one, 1.

### Lyapunov Map y

<!-- key: p.lyapunovmap-y -->
y — where the picked place is up the map, which is its B, from the bottom, -1, to the top, 1.

### Lyapunov Map start

<!-- key: p.lyapunovmap-x0 -->
x0 — the number the rule starts with. It matters only where two rounds are possible, and there it decides which.

### Lyapunov Map middle across

<!-- key: p.lyapunovmap-midx -->
mid x — the middle of the map across, in halves of the map as it opens.

### Lyapunov Map middle up

<!-- key: p.lyapunovmap-midy -->
mid y — the middle of the map up, in halves of the map as it opens.

### Lyapunov Map zoom

<!-- key: p.lyapunovmap-zoom -->
zoom — how far the map is magnified: each 1 doubles it, and at -1 it takes in twice as much.

### Lyapunov Map shade

<!-- key: p.lyapunovmap-shade -->
shade — how much darker a place is the more firmly it holds its round, and how much dimmer chaos is the less wild it is. At 0 only the color says it.

### Lyapunov Map dimensions

<!-- key: p.lyapunovmap-dim -->
dim — the map flat, or as hills: the higher, the larger the exponent, with chaos on top.

### Lyapunov Map hand

<!-- key: p.lyapunovmap-hand -->
hand — what a hand on the map does: pick puts the place where you press and drag, turn turns the view as on other models. Beside the map a hand always turns.

### Knob Map flow

<!-- key: p.knobmap-flow -->
flow — the flow or the map whose knobs the map is of. Choose it with MODEL to see it large.

### Knob Map x

<!-- key: p.knobmap-x -->
x — which of its constants goes across. The 1st changes most. With more places on the dial than constants it begins again at the 1st. The name is written under the map.

### Knob Map y

<!-- key: p.knobmap-y -->
y — which of its constants goes up. Where that is the one across already, it is the next. The name is written beside the map.

### Knob Map middle across

<!-- key: p.knobmap-midx -->
mid x — the middle of the map across, from the least the knob goes to, -1, to the most, 1. Past the knob's end the map is black.

### Knob Map zoom across

<!-- key: p.knobmap-zoomx -->
zoom x — how much of the knob's range goes across: all of it at 0, and each 1 halves it.

### Knob Map middle up

<!-- key: p.knobmap-midy -->
mid y — the middle of the map up, from the least the knob goes to, -1, to the most, 1.

### Knob Map zoom up

<!-- key: p.knobmap-zoomy -->
zoom y — how much of the knob's range goes up: all of it at 0, and each 1 halves it.

### Knob Map run

<!-- key: p.knobmap-run -->
run — how long each place is followed, ½ to 4 times as long as is good for its flow. Longer is truer near the edges and in faint chaos, and takes that much more time.

### Knob Map shade

<!-- key: p.knobmap-shade -->
shade — how much darker faint chaos is than wild, and a slow rest than a quick one. At 0 only the color says it.

### Knob Map height

<!-- key: p.knobmap-height -->
height — how high chaos stands over the rest. At 0 the map is flat.

### Knob Map hand

<!-- key: p.knobmap-hand -->
hand — what a hand on the map does: pick has the flow's two knobs go where you press and drag, turn turns the view as on other models, and go picks and then shows the flow when you let go. Beside the map a hand always turns.

### Buddhabrot type

<!-- key: p.buddhabrot-type -->
type — whose ways are counted: Buddhabrot, those of the c that leave the Mandelbrot set; Anti-Buddhabrot, of those that stay; Nebulabrot, three limits as red, green and blue; or Burning Ship, that rule's Buddhabrot.

### Buddhabrot x

<!-- key: p.buddhabrot-x -->
x — where the picked c is across the picture, from the left edge, -1, to the right one, 1. It is the imaginary part.

### Buddhabrot y

<!-- key: p.buddhabrot-y -->
y — where the picked c is up the picture, from the bottom, -1, to the top, 1. The real part goes down.

### Buddhabrot limit

<!-- key: p.buddhabrot-limit -->
limit — how many steps a way may have, 20 to 10000. What is not gone by then counts as staying. The higher, the finer the threads and the longer it takes to be smooth.

### Buddhabrot middle across

<!-- key: p.buddhabrot-midx -->
mid x — the middle of the picture across, in halves of the picture as it opens.

### Buddhabrot middle up

<!-- key: p.buddhabrot-midy -->
mid y — the middle of the picture up, in halves of the picture as it opens.

### Buddhabrot zoom

<!-- key: p.buddhabrot-zoom -->
zoom — how far the picture is magnified: each 1 doubles it, up to 5, and at -1 it takes in twice as much. Far in it stays more grainy.

### Buddhabrot shade

<!-- key: p.buddhabrot-shade -->
shade — the contrast: at 0 the faint places are nearly as bright as the others, at 1 only the brightest are seen.

### Buddhabrot dimensions

<!-- key: p.buddhabrot-dim -->
dim — the picture flat, or as hills: the more ways come by a place, the higher.

### Buddhabrot hand

<!-- key: p.buddhabrot-hand -->
hand — what a hand on the picture does: pick puts the c where you press and drag, turn turns the view as on other models. Beside the picture a hand always turns.

### Mandelbulb power

<!-- key: p.mandelbulb-power -->
power — what each place is raised to, -12 to 12, also between the whole ones. 8 is the famous one. Below 0 the angles go the other way.

### Mandelbulb detail

<!-- key: p.mandelbulb-detail -->
detail — how many steps the picture looks ahead, 1 to 30: few give a smooth body, more give finer parts on it, down to what a pixel can show.

### Mandelbulb cut

<!-- key: p.mandelbulb-cut -->
cut — a flat face through the solid, with all in front of it taken away. At 1 nothing is, at 0 the front half, at -1 all.

### Mandelbulb x

<!-- key: p.mandelbulb-x -->
x — where the picked place is from the left, -1, to the right, 1, of the ball round the solid.

### Mandelbulb y

<!-- key: p.mandelbulb-y -->
y — where the picked place is from the bottom, -1, to the top, 1.

### Mandelbulb z

<!-- key: p.mandelbulb-z -->
z — where the picked place is from the back, -1, to the front, 1.

### Mandelbulb hand

<!-- key: p.mandelbulb-hand -->
hand — what a hand on the solid does: pick puts the place where you press and drag, turn turns the view as on other models. Beside the solid a hand always turns.

### Mandelbox scale

<!-- key: p.mandelbox-scale -->
scale — how many times larger a place is made after the folds, -3 to 3. 2 and -1.5 are the best known.

### Mandelbox inner

<!-- key: p.mandelbox-inner -->
inner — how near the middle the ball fold ends: what is nearer is only made larger. The smaller, the more filigree.

### Mandelbox fold

<!-- key: p.mandelbox-fold -->
fold — how far out the mirrors of the box fold stand. 1 is the usual box.

### Mandelbox detail

<!-- key: p.mandelbox-detail -->
detail — how many steps the picture looks ahead, 1 to 30: few give a smooth body, more give finer parts on it, down to what a pixel can show.

### Mandelbox cut

<!-- key: p.mandelbox-cut -->
cut — a flat face through the solid, with all in front of it taken away. At 1 nothing is, at 0 the front half, at -1 all.

### Mandelbox x

<!-- key: p.mandelbox-x -->
x — where the picked place is from the left, -1, to the right, 1, of the ball round the solid.

### Mandelbox y

<!-- key: p.mandelbox-y -->
y — where the picked place is from the bottom, -1, to the top, 1.

### Mandelbox z

<!-- key: p.mandelbox-z -->
z — where the picked place is from the back, -1, to the front, 1.

### Mandelbox hand

<!-- key: p.mandelbox-hand -->
hand — what a hand on the solid does: pick puts the place where you press and drag, turn turns the view as on other models. Beside the solid a hand always turns.

### Quaternion Julia form

<!-- key: p.quatjulia-form -->
form — one of 14 constants from Paul Bourke's gallery, which r, i, j and k go on from.
As r, i, j, k they are: 1 (-0.2, 0.8, 0, 0); 2 (-1, 0.2, 0, 0); 3 (-0.291, -0.399, 0.339, 0.437); 4 (-0.2, 0.4, -0.4, -0.4); 5 (-0.213, -0.041, -0.563, -0.56); 6 (-0.2, 0.6, 0.2, 0.2); 7 (-0.162, 0.163, 0.56, -0.599);
8 (-0.445, 0.339, -0.0889, -0.562); 9 (0.185, 0.478, 0.125, -0.392); 10 (-0.45, -0.447, 0.181, 0.306); 11 (-0.218, -0.113, -0.181, -0.496); 12 (-0.137, -0.63, -0.475, -0.046); 13 (-0.125, -0.256, 0.847, 0.0895); 14 (-0.08, 0, -0.8, -0.03).

### Quaternion Julia r

<!-- key: p.quatjulia-r -->
r — how much is added to the real part of the form's constant.

### Quaternion Julia i

<!-- key: p.quatjulia-i -->
i — how much is added to the i part of the form's constant.

### Quaternion Julia j

<!-- key: p.quatjulia-j -->
j — how much is added to the j part of the form's constant.

### Quaternion Julia k

<!-- key: p.quatjulia-k -->
k — how much is added to the k part of the form's constant.

### Quaternion Julia slice

<!-- key: p.quatjulia-slice -->
slice — the k part of all the numbers shown: it moves the picture through the solid along the fourth dimension.

### Quaternion Julia detail

<!-- key: p.quatjulia-detail -->
detail — how many steps the picture looks ahead, 1 to 30: few give a smooth body, more give finer parts on it, down to what a pixel can show.

### Quaternion Julia cut

<!-- key: p.quatjulia-cut -->
cut — a flat face through the solid, with all in front of it taken away. At 1 nothing is, at 0 the front half, at -1 all.

### Quaternion Julia x

<!-- key: p.quatjulia-x -->
x — where the picked place is from the left, -1, to the right, 1, of the ball round the solid.

### Quaternion Julia y

<!-- key: p.quatjulia-y -->
y — where the picked place is from the bottom, -1, to the top, 1.

### Quaternion Julia z

<!-- key: p.quatjulia-z -->
z — where the picked place is from the back, -1, to the front, 1.

### Quaternion Julia hand

<!-- key: p.quatjulia-hand -->
hand — what a hand on the solid does: pick puts the place where you press and drag, turn turns the view as on other models. Beside the solid a hand always turns.

### Kleinian Groups group

<!-- key: p.kleinian-group -->
group — which group it is, or which one the other knobs go from.
They are: 1 Apollonian gasket, 2 cusp 1/15, 3 cusp 3/10, 4 cusp 2/5, 5 golden mean, 6 double cusp 1/10, 7 double cusp 1/3, 8 double spirals, 9 seahorses, 10 curls, 11 sails, 12 figure-eight knot, 13 Riley 1/3, 14 Riley 1/4, 15 Riley 2/5.

### Kleinian Groups a re

<!-- key: p.kleinian-ar -->
a re — how much is added to the real part of the trace of a.

### Kleinian Groups a im

<!-- key: p.kleinian-ai -->
a im — how much is added to the imaginary part of the trace of a. The spirals turn by it.

### Kleinian Groups b re

<!-- key: p.kleinian-br -->
b re — how much is added to the real part of the trace of b.

### Kleinian Groups b im

<!-- key: p.kleinian-bi -->
b im — how much is added to the imaginary part of the trace of b.

### Kleinian Groups ab re

<!-- key: p.kleinian-cr -->
ab re — how much is added to the real part of the trace of a and b one after the other. Away from 0 the line is not closed any more.

### Kleinian Groups ab im

<!-- key: p.kleinian-ci -->
ab im — how much is added to the imaginary part of that trace.

### Kleinian Groups detail

<!-- key: p.kleinian-detail -->
detail — how often the line is made finer, 1 to 7. Each time its steps are half as long, until it has some 22000 places.

### Kleinian Groups color

<!-- key: p.kleinian-color -->
color — what the color goes by: word is where each place's word stands in their order, letter its first letter, and depth how many letters it has.

### Kleinian Groups dim

<!-- key: p.kleinian-dim -->
dim — the set in the plane, or on the sphere that the plane is a picture of.

### Fractal Curve type

<!-- key: p.fractalcurve-type -->
type — the pattern each line is replaced by: Koch's curve, snowflake or anti-snowflake, Cesàro's, the quadratic one, the Minkowski sausage, Lévy's C, Heighway's dragon, the twindragon, the golden dragon, the terdragon;
or Gosper's flowsnake, Sierpiński's arrowhead, Peano's curve, the pentadentrite, McWorter's pentigree, Dekking's quintet curve, or the 32-segment curve;
or one that goes by another rule: the Moore, the Z-order or the Fibonacci word curve.

### Fractal Curve order

<!-- key: p.fractalcurve-order -->
order — how often every line is replaced. The types of two lines go two rounds for each. It stops at about 12000 lines.

### Fractal Curve bend

<!-- key: p.fractalcurve-bend -->
bend — folds the line up, from straight at 0 to the curve at 1.

### Rough Wave type

<!-- key: p.roughwave-type -->
type — what is added up: Weierstrass's cosines, Takagi's zigzags or the dice of a random walk. The fourth is Cantor's staircase.

### Rough Wave rough

<!-- key: p.roughwave-rough -->
rough — how high each wave is against the last, and so how rough the line and how bright the sound. In the staircase it is how much of it is level.

### Rough Wave times

<!-- key: p.roughwave-times -->
times — how many times faster each wave is than the last. In the staircase it is how many pieces climb.

### Rough Wave terms

<!-- key: p.roughwave-terms -->
terms — how many waves are added up, or how often the staircase is cut. What is too fast for the picture is left out.

### Whitney's Dots dots

<!-- key: p.whitney-dots -->
dots — how many dots there are. The last goes round that many times while the first goes round once.

### Whitney's Dots phase

<!-- key: p.whitney-phase -->
phase — how far round the first dot is, from 0 to a whole round. The simple fractions are the stars. Turn it, or route a sound to it.

### Whitney's Dots run

<!-- key: p.whitney-run -->
run — has the first dot go round by itself, in rounds a minute, on from PHASE. At 0 it stands at PHASE.

### Whitney's Dots spread

<!-- key: p.whitney-spread -->
sprd — how the dots are spread from the middle to the rim. At 1 the fastest is outermost, at -1 the slowest, and at 0 all are on one circle.

### Whitney's Dots lobes

<!-- key: p.whitney-lobes -->
lobes — has the distance from the middle swing that many times in a round, so that the dots are on a flower. 0 is off.

### Whitney's Dots lift

<!-- key: p.whitney-lift -->
lift — raises each dot by its speed, so that all of them are on one screw. 0 is flat.

### Whitney's Dots join

<!-- key: p.whitney-join -->
join — draws the dots alone, lines from each to the next, or the curve that all of them are on.

### Whitney's Dots play

<!-- key: p.whitney-play -->
play — has each dot play a key of the Keys when it comes to the line, in this scale. Off is silent.

### Whitney's Dots lowest note

<!-- key: p.whitney-low -->
low — the key the slowest dot plays, as a MIDI number: 36 is the C two octaves below middle C.

### Fractal Tree type

<!-- key: p.fractaltree-type -->
type — two branches from each, three, or the squares of the Pythagoras tree.

### Fractal Tree angle

<!-- key: p.fractaltree-angle -->
angle — how far a branch leans off the way of the one it grows from, in degrees. In the Pythagoras tree it is how steep the triangle's left side is.

### Fractal Tree ratio

<!-- key: p.fractaltree-ratio -->
ratio — how long a branch is against the one it grows from. In the Pythagoras tree it is the length of the triangle's left side.

### Fractal Tree order

<!-- key: p.fractaltree-order -->
order — how often branches grow. With three from each it stops at about 12000 lines.

### Circle Packing type

<!-- key: p.circlepacking-type -->
type — the Apollonian gasket, which fills every gap, or the Pappus chain, which fills those between two circles.

### Circle Packing size

<!-- key: p.circlepacking-size -->
size — how large the first circle is against the outer one. The second fills the rest of the way across.

### Circle Packing count

<!-- key: p.circlepacking-count -->
count — how many circles are drawn, the largest first.

### DLA Cluster seed

<!-- key: p.dla-seed -->
seed — what the cluster grows from: a dot, a line, a ring, or a ring, in space a ball, that is grown into from its middle.

### DLA Cluster grow

<!-- key: p.dla-grow -->
grow — how many specks there are, 10 to 10000. The cluster is shown as it was at that count.

### DLA Cluster feed

<!-- key: p.dla-feed -->
feed — how many of the specks above GROW come with a loud sound: none at 0, all at 1.

### DLA Cluster stick

<!-- key: p.dla-stick -->
stick — how likely a speck stays where it touches, 0.1 to 1. The lower, the closer the branches.

### DLA Cluster wind

<!-- key: p.dla-wind -->
wind — how much the specks are blown down, or up below 0. The cluster grows against it.

### DLA Cluster chance

<!-- key: p.dla-chance -->
chance — another cluster of the same kind for each number, 1 to 99.

### DLA Cluster color

<!-- key: p.dla-color -->
color — what the color goes by: time is when each speck came, arm which speck on the seed it goes back to, and flow how many specks hang on it.

### DLA Cluster dim

<!-- key: p.dla-dim -->
dim — a cluster in the plane, or another one in space.

### Chaos Game type

<!-- key: p.pointfractal-type -->
type — the figure whose smaller copies the point jumps between: Sierpiński's triangle, his pentagon, Dürer's pentagon, Vicsek's cross, Sierpiński's carpet and pyramid, Menger's sponge, Barnsley's fern, a maple leaf, Hata's tree, one of the tiles from the fudgeflake to Cantor's labyrinth;
a hexagon or hexaflake, one of the regular solids, Vicsek's cross in space, a dendrite, a leaf, a flake, a spiral, a tree, a second fern, twelve circles, or one of de Rham's curves.

### Chaos Game size

<!-- key: p.pointfractal-size -->
size — how large the copies are against those of the figure's source, each drawn in to the one place it leaves alone. Under 1 the figure falls apart, and over 1 the copies overlap.

### Chaos Game turn

<!-- key: p.pointfractal-turn -->
turn — turns every copy about the one place it leaves alone, in degrees.

### Symmetric Icons type

<!-- key: p.symmetricicon-type -->
type — which of the 25 settings of the book Symmetry in Chaos, by its name there.

### Symmetric Icons λ

<!-- key: p.symmetricicon-lambda -->
λ — added to the setting's λ, by which a point near the middle grows at each step. In all the book's settings it is at least 1, or under −1.

### Symmetric Icons α

<!-- key: p.symmetricicon-alpha -->
α — added to the setting's α, which holds a point that goes far out. It wants the other sign than λ.

### Symmetric Icons β

<!-- key: p.symmetricicon-beta -->
β — added to the setting's β, which makes the growth differ between the petals and the gaps.

### Symmetric Icons γ

<!-- key: p.symmetricicon-gamma -->
γ — added to the setting's γ, the strength of the term that knows how many petals there are. Where it is 0, and ω too, a point never leaves its line through the middle.

### Symmetric Icons δ

<!-- key: p.symmetricicon-delta -->
δ — added to the setting's δ, a second change of the growth, which is sharp in the middle. P says how often it goes to and fro round the figure.

### Symmetric Icons ω

<!-- key: p.symmetricicon-omega -->
ω — added to the setting's ω, a turn at every step. It takes the mirror away: the petals curl, and curl the other way under 0.

### Symmetric Icons n

<!-- key: p.symmetricicon-n -->
n — how many petals more or fewer than the setting has, between 2 and 60 in all.

### Symmetric Icons p

<!-- key: p.symmetricicon-p -->
p — added to the setting's p: the δ term goes round n times p times. It does nothing where δ is 0, and with p at 0 that term is the same all round.

### Symmetric Quilts type

<!-- key: p.symmetricquilt-type -->
type — which of the twelve square quilts of the book Symmetry in Chaos, by its name there.

### Symmetric Quilts λ

<!-- key: p.symmetricquilt-lambda -->
λ — added to the setting's λ, the strength of the slowest wave, one to a tile.

### Symmetric Quilts α

<!-- key: p.symmetricquilt-alpha -->
α — added to the setting's α, by which the other direction changes the slowest wave.

### Symmetric Quilts β

<!-- key: p.symmetricquilt-beta -->
β — added to the setting's β, the strength of the wave with two to a tile.

### Symmetric Quilts γ

<!-- key: p.symmetricquilt-gamma -->
γ — added to the setting's γ, the strength of the wave with three to a tile, changed by two of the other direction.

### Symmetric Quilts ω

<!-- key: p.symmetricquilt-omega -->
ω — added to the setting's ω, which mixes the two directions. It takes the mirrors away and leaves the quarter turns.

### Symmetric Quilts shift

<!-- key: p.symmetricquilt-shift -->
shift — how much further each step goes along both sides, as a part of a tile. At 0 and at a half the tile keeps its symmetry, and between the two it does not.

### Symmetric Quilts m

<!-- key: p.symmetricquilt-m -->
m — added to the setting's m, how many times round the tile the map takes it before the waves.

### Remainder Circle modulus

<!-- key: p.remainder-mod -->
mod — how many points the circle has, and what the remainders are taken of.

### Remainder Circle sequence

<!-- key: p.remainder-seq -->
seq — whose remainders are joined, one after another. At kn each point is joined to the one K times as far round.

### Remainder Circle multiplier

<!-- key: p.remainder-mul -->
mul — multiplies the sequence by a whole number before the remainders are taken. It does nothing at kn, which has K.

### Remainder Circle k

<!-- key: p.remainder-times -->
k — how many times as far round each line goes, with SEQ at kn. 2 is a cardioid and 3 a nephroid, and between whole numbers one turns into the other. Turn it, or route a sound to it.

### Remainder Circle lift

<!-- key: p.remainder-lift -->
lift — raises each line a little above the last, so that the circle becomes a tower. 0 is flat.

### Curlicues turn

<!-- key: p.curlicue-turn -->
turn — how much more the path turns at each step than at the one before, as a part of a full turn.

### Curlicues fine

<!-- key: p.curlicue-fine -->
fine — thousandths added to TURN, for the figures between its positions. Turn it slowly, or route a sound to it, and the curls wind through each other.

### Curlicues steps

<!-- key: p.curlicue-steps -->
steps — how many steps are walked.

### Pitch Spiral source

<!-- key: p.pitchspiral-chan -->
source — which side of the sound is drawn: the mix, left, right, or what the two share or differ in.
They are the mix, either side alone, or the mid or side of the pair.

### Pitch Spiral top

<!-- key: p.pitchspiral-top -->
top — how loud a note must be for a full spike, in dBFS. Turn it down for a quiet sound.
RNGE counts down from here.

### Pitch Spiral range

<!-- key: p.pitchspiral-range -->
range — how quiet a note may be and still show: small shows only the notes played, large their overtones and the room too.
How many dB under TOP a spike has shrunk to nothing.

### Pitch Spiral averaging

<!-- key: p.pitchspiral-avg -->
averaging — how slowly the spikes follow the sound: 0 is at once, and they always rise quicker than they fall. LINK joins the averaged notes, so more of it steadies the figure too.

### Pitch Spiral link

<!-- key: p.pitchspiral-link -->
link — how many of the loudest notes are joined into a figure, 0 for none. Only a note with a spike is joined, so TOP and RNGE decide what there is to join, and one within 24 dB of the loudest.

### Pitch Spiral rise

<!-- key: p.pitchspiral-rise -->
rise — the height of a turn. At 0 the octaves lie on one circle, which shows the chord without its register.

### Takens dimension

<!-- key: p.takens-dim -->
dimension — how much of the figure there is to turn: with 4 or 5, TURN and AXES have more to show. On its own it changes nothing you can see.
How many delays the vector has: 3 is s(t), s(t−τ), s(t−2τ), and 4 and 5 go on back by another τ each. The drawing has three axes, so with more than 3 the rest are seen by AXES, which picks the three drawn, or by TURN, which rotates the others through them.
MEAS, beside τ, says how many the signal needs.

### Takens axes

<!-- key: p.takens-axes -->
axes — looks at the same sound from another side: each position draws another figure.
Which three delays are drawn, by how many τ back each is: 0 1 2 is the usual figure. Naming a delay past DIM raises the vector to hold it.

### Takens turn

<!-- key: p.takens-turn -->
turn — keeps the figure turning through the parts you do not see, in degrees a second. It needs DIM at 4 or 5, and does nothing at 3.
It rotates the delay vector through the axes that are not drawn. Crossings that are only the shadow of a figure needing 4 or 5 dimensions come apart as it goes. At 0 the vector is back on AXES.

### modulus

<!-- key: p.turtle-mod -->
modulus — picks the figure: each number walks the path another way, and some close into a ring and some run off.
Each term of the sequence is reduced modulo this before it turns the turtle; 0 walks the sequence unreduced.
One turn of the knob is 300, and it goes on, a turn at a time, to 99999.

### sequence

<!-- key: p.turtle-seq -->
sequence — which list of numbers says how the path turns.
Fibonacci, Lucas, triangular, natural and prime numbers; the folds of a strip of paper, the Thue-Morse sequence and the digits of pi; or the notes played on the Keys.

### multiplier

<!-- key: p.turtle-mul -->
multiplier — multiplies the numbers that turn the path, for another figure.
It multiplies the Fibonacci sequence.

### cap

<!-- key: p.turtle-cap -->
cap — how many steps are drawn. 0 draws until the pattern repeats.
Paper folding, Thue-Morse and pi never repeat, and 0 draws 1024 terms of them.
With 0 the modulus chooses: one full period.

### dimensions

<!-- key: p.turtle-dim -->
dimensions — whether the path stays flat (2) or climbs into space (3).

### tint

<!-- key: p.turtle-tint -->
tint — what the path's color shows, such as how far along it is or which way it is going.

### trail

<!-- key: p.turtle-trail -->
trail — how much of the walk stays drawn: all of it, a long or short tail, or a comet.

### camera

<!-- key: p.turtle-cam -->
camera — how the view keeps up with the figure: fits it in, holds it still when it drifts, or follows the end that is moving.
auto fits a figure that closes and locks one that drifts; fit scales it into the box; lock cancels the drift; follow keeps the head in the middle.

### view

<!-- key: p.turtle-view -->
view — which side of the figure you look at.
Each is a way to face the figure's axis.

### cycle

<!-- key: p.turtle-cycle -->
cycle — goes on to the next figure by itself every so many seconds; 0 stays on one.
It steps MOD.

### turn

<!-- key: p.turtle-turn -->
turn — how the path takes its corners: square, as the turtle walks them, or each on an arc from the middle of one step to the middle of the next, so the path is a chain of quarter circles.
Only the drawing changes;
the walk is the same.
With a trail long enough to fill the line, the oldest of it is left off to make room for the arcs.

### turn angle

<!-- key: p.turtle-angle -->
turn angle — how far the turtle turns at a term, in degrees; 90 keeps it on a square grid.

### step length

<!-- key: p.turtle-step -->
step length — whether every step is one long, as long as its term, or as long as its term with every turn to the right.
The Thue-Morse sequence always steps by one, as its terms are only 0 and 1.

### gravity

<!-- key: p.turtle-grav -->
gravity — how hard the figure is pulled down; below 0 it floats up. It needs the ON button on GRAV.
In world units per second squared.
This, friction, bounce and spin are the figure's physics, and act only while the ON button here is lit.

### friction

<!-- key: p.turtle-fric -->
friction — how much the figure drags where it touches a wall. It needs the ON button on GRAV.

### bounce

<!-- key: p.turtle-bounce -->
bounce — how hard the figure springs back off a wall. It needs the ON button on GRAV.
It is how much of its speed the figure keeps.

### spin

<!-- key: p.turtle-spin -->
spin — how hard the figure is to turn: high turns slowly when it is hit. It needs the ON button on GRAV.

### gain

<!-- key: p.xy-gain -->
gain — how large the figure is. Turn it up for a quiet sound, down for one that runs off the edge.
It is how far a sample deflects the beam.

### window

<!-- key: p.xy-win -->
window — how much of the sound is drawn at once, in milliseconds: more draws a longer line, not another shape.

### glow

<!-- key: p.xy-persist -->
glow — how long an old line takes to fade. 0 clears it at once.
It is a phosphor's afterglow; 0 clears every frame.

### lag

<!-- key: p.xy-lag -->
lag — opens the figure out when the sound has only one channel, such as a microphone. With stereo sound it changes nothing.
The second axis is then the same signal this many milliseconds later, so the figure opens out from the diagonal a mono pair would draw.
On the page only: the native capture always has two channels.

### smooth

<!-- key: p.xy-smooth -->
smooth — how rounded the line is: 1 joins the points with straight strokes, more curves it through them.
In drawn points per sample.
Higher is smoother and costs vertices.

### DFT size

<!-- key: p.spect-dft -->
DFT size — sharper pitch or sharper timing: larger tells close notes apart, smaller shows when each one starts.
It is the points per transform.

### overlap

<!-- key: p.spect-ovl -->
overlap — how smoothly the picture scrolls, in percent: more is smoother and works the computer harder.
It is how much each transform overlaps the one before.

### window function

<!-- key: p.spect-win -->
window function — how cleanly one tone is kept from smearing over its neighbors. Hann is the usual.
It is the taper each block is shaped by before its transform: rectangular is sharpest and leaks the most.

### channel

<!-- key: p.spect-chan -->
channel — which side of the sound is shown: both mixed, or the left or right alone.

### min

<!-- key: p.spect-min -->
min (the floor) — how loud a sound must be to show at all, in dB: raise it to hide background noise.
It maps to the bottom of the color scale; anything quieter is drawn black.

### max

<!-- key: p.spect-max -->
max (the ceiling) — how loud a sound must be to reach the brightest color, in dB: lower it to brighten the picture.
It maps to the top of the color scale; anything louder is drawn at full.

### gain

<!-- key: p.fvf-gain -->
gain — how far the new tune moves when yours does: 1 follows it note for note, 2 makes every step twice as large.
The voltage-to-frequency slope: output pitch = gain × input pitch + offset.

### offset

<!-- key: p.fvf-offset -->
offset — moves every note of the new tune up by the same amount, in hertz.
A transposition, and a floor.

### lowest frequency

<!-- key: p.fvf-fmin -->
lowest frequency — the new sound never goes below this, in hertz.
It is the carrier's floor: a V/F converter cannot reach 0 Hz.

### highest frequency

<!-- key: p.fvf-fmax -->
highest frequency — the new sound never goes above this, in hertz.
It is the carrier's ceiling.

### duty

<!-- key: p.fvf-duty -->
duty — how thin and bright the tone is: small is a buzz, large is fuller.
The width of each output pulse, as a fraction of its period.

### mix

<!-- key: p.fvf-mix -->
mix — how much of the new sound there is: 0 is the sound going in, 1 the changed one alone.

### glide

<!-- key: p.fvf-glide -->
glide — how smoothly the pitch follows: low jumps and glitches, high slides.
Low is the faithful behavior.

### source

<!-- key: p.rec-src -->
source — what the picture compares with itself: the sound, the sound against its own past, or the last chaotic figure you had up.
The raw audio, a delay embedding of it, or the running attractor's own trajectory.

### window

<!-- key: p.rec-win -->
window — how much of the past the square shows, in milliseconds.
For the trajectory, in the system's own time.

### ε

<!-- key: p.rec-eps -->
ε — how alike two moments must be to be marked with a dot: more marks more of the square.
The recurrence threshold, as a fraction of how far the source swings.

### m

<!-- key: p.rec-dim -->
m — how strictly moments are compared: more also compares what came before each, and thins out chance dots. It works with SRC on embed.
The embedding dimension: how many delayed copies make up each point.

### band

<!-- key: p.xf-frac -->
band — how smooth the curves are: 1/1 shows only the broad shape, 1/12 every small bump.
The smoothing, as a fraction of an octave.

### average

<!-- key: p.xf-avg -->
average — how steady the curves are: more settles them and follows a change more slowly.
It is how many windows are averaged.

### range

<!-- key: p.xf-range -->
range — how much louder or softer the graph has room for, in dB up and down: less makes small differences look larger.
It is dB either side of 0 on the magnitude curve.

### coherence

<!-- key: p.xf-coh -->
coherence — hides what cannot be trusted: higher fades more of the curve where noise got in.
The minimum coherence, in tenths, below which a band is not trusted and is drawn faded.

### show

<!-- key: p.xf-show -->
show — which curves are drawn: how loud, how late and how trustworthy, together or one alone, or at LAST the last measurement of the Measure module.
They are magnitude, phase and coherence.

### reference

<!-- key: p.xf-swap -->
ref — which side is the sound sent out; the other side is what the microphone heard.
The reference is the signal sent into the system; the other is what came back out of it.

### band

<!-- key: p.rta-frac -->
band — how narrow each bar is: 1/1 shows ten wide bars, 1/12 finds one ringing note.
As a fraction of an octave: 1/1 is a graphic equalizer's ten bands, 1/3 is what room measurement uses, and 1/6 and 1/12 find a single narrow resonance.

### source

<!-- key: p.rta-chan -->
src — which side of the sound is measured.

### top

<!-- key: p.rta-top -->
top — how loud a sound at the top of the graph is, in dBFS. Lower it for a quiet sound.

### range

<!-- key: p.rta-range -->
rnge — how far down the graph reaches below TOP, in decibels: more shows quieter sounds.

### average

<!-- key: p.rta-avg -->
avg — how calm the bars are: 0 jumps with every sound, higher moves slowly.
It is the meter's averaging; the bars always rise faster than they fall.

### hold

<!-- key: p.rta-hold -->
hold — how fast the marks left at each bar's peak fall, in dB a second. 0 shows no marks.
Held peaks are what make the display readable on music, which excites part of the band at a time.

### shader

<!-- key: p.shader-pick -->
shdr — which shader is drawn: one of the four the rack carries, or FILE, the last one dropped on the page or named by ?shader=.

### mix

<!-- key: p.shader-mix -->
mix — how bright the shader is drawn, from black to full: a fade, for the shader as the model or behind it.

### speed

<!-- key: p.shader-speed -->
spd — how fast the shader's own time runs, 0 to four times; it stops at 0. The sound's clocks are not slowed.

### knob a

<!-- key: p.shader-a -->
a — changes how the shader looks; what it does is up to the shader, and its name is on the knob once one is drawn.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### knob b

<!-- key: p.shader-b -->
b — changes how the shader looks; what it does is up to the shader, and its name is on the knob once one is drawn.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### knob c

<!-- key: p.shader-c -->
c — changes how the shader looks; what it does is up to the shader, and its name is on the knob once one is drawn.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### knob d

<!-- key: p.shader-d -->
d — changes how the shader looks; what it does is up to the shader, and its name is on the knob once one is drawn.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### knob e

<!-- key: p.shader-e -->
e — one of the shader's own controls, when it has that many. The four shaders the rack carries have fewer, so it does nothing until you load another.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### knob f

<!-- key: p.shader-f -->
f — one of the shader's own controls, when it has that many. The four shaders the rack carries have fewer, so it does nothing until you load another.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### knob g

<!-- key: p.shader-g -->
g — one of the shader's own controls, when it has that many. The four shaders the rack carries have fewer, so it does nothing until you load another.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### knob h

<!-- key: p.shader-h -->
h — one of the shader's own controls, when it has that many. The four shaders the rack carries have fewer, so it does nothing until you load another.
The knobs go in the order the shader lists its controls. A two dimensional point takes two knobs, a color is its hue, and a switch is on past the middle.

### lines

<!-- key: p.rutt-lines -->
line — how many lines the picture is drawn with, top to bottom: more shows finer detail.
Each is sampled across at about one and a half times as many points as there are lines, for the picture's shape.

### displacement

<!-- key: p.rutt-disp -->
disp — how far the bright parts stand out toward you: 0 is a flat picture.

### threshold

<!-- key: p.rutt-thresh -->
thr — the brightness below which a line is not drawn, so the dark of the picture is left out and its bright parts float.

### contrast

<!-- key: p.rutt-contrast -->
cont — how strongly bright and dark are told apart: above 1 the bright parts stand further out and the dark ones fall back.
It is the contrast the brightness is read with, about the middle gray.

### Rutt-Etra source

<!-- key: p.rutt-src -->
src — what the lines are drawn from: video, the Video bay's picture or the camera's, or sound, the rack's signal, each line the wave of one moment.

### Rutt-Etra window

<!-- key: p.rutt-win -->
win — with SRC on sound, how many milliseconds of the wave a line holds: fewer draw a few wide ridges, more draw many narrow ones. Does nothing with the camera.

### Rutt-Etra step

<!-- key: p.rutt-step -->
step — with SRC on sound, the milliseconds from one line to the next: LINE times this is how much of the past is on show. Does nothing with the camera.

### Rutt-Etra height

<!-- key: p.rutt-height -->
height — what lifts the lines: the brightness of the picture, or the color SRC gives them.

### Rutt-Etra color

<!-- key: p.rutt-paints -->
color — what the Colors module colors while the picture is a model of the rack: that model, or the lines.

<!-- key: rst-rutt-paints -->
Reset — model

### Oscilloscope input

<!-- key: p.oscilloscope-input -->
input — what steers the beam: the picture of the Video bay, the line of the model that the module Inside has on, or the sound.

### Oscilloscope phosphor

<!-- key: p.oscilloscope-phosphor -->
phosphor — what the screen is coated with: its color, and how long it glows on. P31 is the usual green, and P33 glows for seconds.

### Oscilloscope intensity

<!-- key: p.oscilloscope-intensity -->
intensity — how bright the beam is. At 1 white in the picture is the phosphor at its brightest, and above it the dark parts come up. Red and blue look darker than green, as on a black and white set.

### Oscilloscope focus

<!-- key: p.oscilloscope-focus -->
focus — how sharp the beam is. In the middle it is sharpest, and it spreads to either side.

### Oscilloscope graticule

<!-- key: p.oscilloscope-graticule -->
graticule — how bright the ten by eight lines over the screen are lit. At 0 they are dark.

### Oscilloscope axes

<!-- key: p.oscilloscope-basis -->
axes — with INPUT on sound, how the figure stands: LR draws left against right, MS turns that an eighth of a turn, the way sound engineers read it.

### Oscilloscope gain

<!-- key: p.oscilloscope-gain -->
gain — with INPUT on sound, how large the figure is. Turn it up for a quiet sound, down for one that runs off the edge.

### Oscilloscope window

<!-- key: p.oscilloscope-win -->
window — with INPUT on sound, how much of it is drawn at once, in milliseconds: more draws a longer line, not another shape.

### Oscilloscope lag

<!-- key: p.oscilloscope-lag -->
lag — with INPUT on sound, opens the figure out when there is only one channel, such as a microphone. With stereo sound it changes nothing.
On the page only: the native capture always has two channels.

### Oscilloscope smooth

<!-- key: p.oscilloscope-smooth -->
smooth — with INPUT on sound, how rounded the line is: 1 joins the points with straight strokes, more curves it through them.

### Scanimate artwork

<!-- key: p.scanimate-art -->
art — what is on the picture: the words of the TEXT field, or what the Video bay has on.

### Scanimate wave

<!-- key: p.scanimate-wave -->
wave — what bends the picture: three oscillators with this wave, or the sound the rack hears.

### Scanimate X

<!-- key: p.scanimate-x -->
x — how far the lines are moved sideways. At 1 it is half the picture's height each way.

### Scanimate X waves

<!-- key: p.scanimate-xw -->
xwav — how many waves of X there are: above 0 down the picture, which bends it like a flag on its side, and below 0 along each line, which pulls letters apart and pushes others together. At 0 the whole picture is moved. With WAVE on sound a wave is a sixtieth of a second.

### Scanimate Y

<!-- key: p.scanimate-y -->
y — how far the lines are moved up and down. At 1 it is half the picture's height each way.

### Scanimate Y waves

<!-- key: p.scanimate-yw -->
ywav — how many waves of Y there are: below 0 along each line, which makes an arch or a flag of it, and above 0 down the picture, which folds the lines over each other. At 0 the whole picture is moved. With WAVE on sound a wave is a sixtieth of a second.

### Scanimate size

<!-- key: p.scanimate-size -->
size — how much larger and smaller the picture is made, the machine's way to bring something nearer. At 1 it goes from nothing to twice its size.

### Scanimate size waves

<!-- key: p.scanimate-sizew -->
swav — how many waves of SIZE there are: above 0 down the picture, so its top is wide and its bottom narrow, and below 0 along each line. At 0 the whole picture grows and shrinks.

### Scanimate dim

<!-- key: p.scanimate-dim -->
dim — how much darker the beam is where the wave of SIZE is low, as if that part were farther off. With SRC on TRAIL it changes the color too, which shades a white text from one side to the other. It works with SIZE at 0 as well.

### Scanimate sections

<!-- key: p.scanimate-sect -->
sect — how many sections the picture is cut into from top to bottom. Each is bent by itself, a part of a wave after the one above.

### Scanimate phase

<!-- key: p.scanimate-phase -->
phase — where in their wave the oscillators begin, in whole waves. Turning it by hand, or from the Mod matrix, moves the waves through the picture.

### Scanimate rate

<!-- key: p.scanimate-rate -->
rate — how many waves a second go through the picture, one way or the other. At 0 the oscillators are locked and it stands still.

### Scanimate lines

<!-- key: p.scanimate-lines -->
line — how many lines the beam draws. Few show the raster, and many a smooth picture.

### Video Music left gain

<!-- key: p.videomusic-gainl -->
gainL — how large the left channel's diamond is for a sound as loud as this one. At 0 the channel is not drawn.

### Video Music right gain

<!-- key: p.videomusic-gainr -->
gainR — how large the right channel's diamond is. It starts lower than gainL, so that the right one lies inside the left one.

### Video Music left contour

<!-- key: p.videomusic-contl -->
contL — how long the left channel's loudness is held as it falls. At 0 the outline follows the wave and breaks up into bands, at 1 it is smooth and dies away slowly.

### Video Music right contour

<!-- key: p.videomusic-contr -->
contR — the same for the right channel.

### Video Music shape

<!-- key: p.videomusic-shape -->
shape — how the two channels are drawn together, or auto, which has the box choose. The first four buttons of the box, and off.

### Video Music horizontal

<!-- key: p.videomusic-horiz -->
horiz — how many pictures stand side by side, the box's HORIZONTAL buttons. With SHAPE on auto the box chooses it.

### Video Music vertical

<!-- key: p.videomusic-vert -->
vert — how many pictures stand one above another, the box's VERTICAL buttons. With SHAPE on auto the box chooses it.

### Video Music auto rate

<!-- key: p.videomusic-rate -->
rate — with SHAPE on auto, how long a picture stays, on average. On the box the HORIZONTAL buttons have this second use.

### Video Music auto scan

<!-- key: p.videomusic-scan -->
scan — with SHAPE on auto, the shape it keeps to, or all, which has it choose the shape too. On the box the VERTICAL buttons have this second use, and all is AUTO ALL.

### Video Music depth

<!-- key: p.videomusic-depth -->
depth — how far the diamonds stand out toward you, most where they are loudest. This is ours, not the box's: 0 is Atari's flat picture. Turn the model to see it.

### Color Cloud gain

<!-- key: p.ccloud-gain -->
gain — how far apart the colors stand: 1 has them at their true places, more spreads weak ones out. The view stays, so strong ones then go out of it.

### Color Cloud ways

<!-- key: p.ccloud-ways -->
ways — how bright the beam is on its way from one color to the next along each line of the picture: 0 shows the colors alone.

### Color Cloud cage

<!-- key: p.ccloud-cage -->
cage — the outline of all the colors a screen can show, a box on its corner from black to white.

### Color Cloud matrix

<!-- key: p.ccloud-matrix -->
matrix — how brightness and color are worked out from red, green and blue: sd as standard television has it, hd as high definition does.

### Waveform 3-D depth

<!-- key: p.wave3d-depth -->
depth — what goes into the distance: the picture's lines, red, green and blue, or the last seconds.

### Waveform 3-D matrix

<!-- key: p.wave3d-matrix -->
matrix — how brightness is worked out from red, green and blue: sd as standard television has it, hd as high definition does.

### source

<!-- key: p.wfall-src -->
src — what is drawn: DCAY shows how a room or loudspeaker rings after a sound stops, LIVE the sound playing now.
DCAY is the cumulative spectral decay of an impulse response, measured from a generator's log sweep;
LIVE is successive spectra of whatever is playing, stacked into the screen as they age.
LAST is the decay of the Measure module's last measurement.

### channel

<!-- key: p.wfall-chan -->
chan — which side of the sound the live surface shows.
The decay surface uses both channels, and REF says which is the reference.

### lines

<!-- key: p.wfall-lines -->
line — how many slices the surface has: more reaches further back in time.
With STEP it sets how far.

### step

<!-- key: p.wfall-step -->
step — how much time lies between slices, in milliseconds: small follows the sound closely, large shows a longer stretch of it.
Sixteen lines at 5 ms is the 80 ms a loudspeaker's resonances live in, thirty-two at 40 ms is the length of a bar of music.

### FFT

<!-- key: p.wfall-fft -->
fft — sharper pitch or sharper timing: larger tells low notes apart, smaller shows when sounds start.
It is the transform each slice is taken with.
A window longer than STEP means neighboring slices see the same audio.

### top

<!-- key: p.wfall-top -->
top — how loud a sound at the top of the surface is, in dBFS. Lower it for a quiet sound.

### range

<!-- key: p.wfall-range -->
rnge — how much quieter than TOP a sound may be and still show, in decibels.

### depth

<!-- key: p.wfall-depth -->
dpth — how far back the surface reaches on screen. This is geometry, not time: LINE and STEP set the time.

### reference

<!-- key: p.wfall-swap -->
ref — which side carries the test sound, for DCAY; the other is what the microphone heard.
Which channel carries the sweep; the other is what came back.

### axes

<!-- key: p.xy-basis -->
axes — how the figure stands: LR draws left against right, MS turns that an eighth of a turn, the way sound engineers read it.
MS turns the display 45° into mid and side, the broadcast orientation, where center content lies along one axis and difference content along the other.

### scale

<!-- key: p.spect-scale -->
scale — how loudness becomes color: log shows quiet and loud sounds together, linear shows mostly the loud ones.
The magnitude scale is logarithmic, in dB, or linear. MIN and MAX are read in the same scale.

### axis

<!-- key: p.spect-axis -->
axis — what height means on the picture: HERTZ spreads the high notes out, NOTES gives every note the same height, so a chord keeps its shape.
HERTZ is the transform's own bins, evenly spaced in frequency. NOTES is a constant-Q spectrum from C1 to B8, every semitone the same height with a dash at each C, so an octave is always the same step and a chord the same shape in any register.
On NOTES the resolution is the note's and not DFT's: DFT and OVLP only set how fast it scrolls, and WFN does nothing. MIN, MAX and SCALE read as they do on HERTZ. The bottom octave answers slowest, its notes needing half a second to tell apart.

- <!-- key: p.spect-axis=0 --> HERTZ — evenly spaced in frequency, the transform's bins
- <!-- key: p.spect-axis=1 --> NOTES — evenly spaced in pitch, three rows a semitone

### axis

<!-- key: p.sect-axis -->
axis — which way the cutting plane stands across the figure. It works with LINE's S on.
The axis the section plane is perpendicular to.

### position

<!-- key: p.sect-pos -->
pos — slides the cutting plane through the figure; 0 is the middle. It works with LINE's S on.
As a fraction of the attractor's own reach, whatever the system's size.

### direction

<!-- key: p.sect-dir -->
dir — which passes through the plane are marked: those going up, those going down, or both. It works with LINE's S on.
One way is the default because a bounded flow that goes up through a plane must come back down, and keeping both superimposes two different sections.

### view

<!-- key: p.sect-view -->
view — how the marks are shown: in the figure, laid flat, or each mark against the one after it.
PLANE draws the crossings where they are in space, FLAT lays the section out face on, and MAP is the first-return map: each crossing plotted against the next.

### tau

<!-- key: p.takens-tau -->
tau — how far the figure opens out: small squashes it onto a line, larger unfolds it into loops.
The delay between the coordinates, in samples at 48 kHz, so one position is the same duration on any source.
Too short and the axes are nearly the same sample and the figure collapses onto the diagonal;
too long and it folds back on itself.
One knob: Takens, Polar and the recurrence plot all read it.

### window

<!-- key: p.takens-win -->
window — how much of the sound is drawn at once, in milliseconds: more draws a longer line, not another shape.

### gain

<!-- key: p.takens-gain -->
gain — how large the figure is drawn: 10 shows it full size, more grows it past the edges.
In world units a full-scale sample maps to.
The camera holds still, standing back once only for a sound that stays outside the picture: a louder sound is drawn larger, more gain grows the figure, and Zoom frames it by hand.

### smooth

<!-- key: p.takens-smooth -->
smooth — how rounded the line is: 1 joins the points with straight strokes, more curves it through them.
Catmull-Rom upsampling, in drawn points per source sample.
A straight line between samples draws chords that are an artifact of the drawing;
this curves the beam through them instead.
Higher is smoother and costs vertices.

### source

<!-- key: p.takens-chan -->
source — which side of the sound is drawn: the mix, left, right, or what the two share or differ in.
Which channel of the live pair is reconstructed.

### axes

<!-- key: p.stereo-axes -->
axes — what is drawn: left against right, or the middle against the sides, over time or as a figure of its own.
It is what the three coordinates are.
The two 'g' positions put TIME on the third axis and draw a goniometer sweeping like a scope trace;
the two 'd' positions put a delayed copy there and draw a delay embedding of the pair.

### tau

<!-- key: p.stereo-tau -->
tau — how far the figure opens out in the third direction. It does nothing on the two positions of AXES that draw over time.
The delay used by the two 'd' axis positions; the two 'g' positions have time on the third axis and no delayed coordinate.

### window

<!-- key: p.stereo-win -->
window — how much of the sound is drawn at once, in milliseconds.

### gain

<!-- key: p.stereo-gain -->
gain — changes nothing you can see, because the view follows it. For a bigger wave turn VG.
It is the scale the geometry is built at.

### align

<!-- key: p.stereo-align -->
align — slides the right side of the sound earlier or later against the left, to line the two up.
An inter-channel delay, signed, in samples at 48 kHz: right is read this many later than left.
A spaced pair of microphones or a mis-clocked converter opens the figure into a rotating ellipse;
dial the offset out until it collapses back onto the diagonal and the knob reads how far apart they were.

### width

<!-- key: p.stereo-width -->
width — how wide the figure is drawn: 0 shows the sound as if it were mono, above 1 spreads it. The sound itself does not change.
It scales the mid/side width of the drawn figure only.
Nothing is written back to the audio, so the correlation meter goes on reading the source as it is and this asks 'what would widening do'.

### vertical gain

<!-- key: p.stereo-vg -->
vertical gain — how tall the wave is drawn, with its frame left as it is.
It scales the two signal axes against the frame, the way a scope's vertical knob does.
The camera fit ignores it, so a loud passage can be turned down to fit or a quiet one driven off the top.

### trigger

<!-- key: p.stereo-trig -->
trigger — holds the picture still by starting it at the same point of the wave each time.
It is what fixes the start of the window.
OFF ends it at the newest sample, so a steady tone is redrawn at a different phase each frame and the figure slides.
RISE and FALL start it where the signal crosses the level, so successive frames begin at the same phase and a periodic signal stands still.
LOCK is the one for music: it matches the SHAPE of the last frame instead of looking for an edge, so nothing has to cross a level and what holds still is the whole waveform rather than one point on it — which is what works on chords and speech, where an edge trigger cannot.
Nothing to lock to and it free-runs rather than blanking, which is the AUTO behavior of a bench scope.

### trigger source

<!-- key: p.stereo-tsrc -->
trigger source — which side of the sound the picture is held still by. It needs TRIG on.
Used with TRIG on rise, fall or lock; with TRIG off it changes nothing.
It need not be what is drawn: locking to MID holds the whole figure, and locking to one channel is how to hold a figure whose other channel is the busy one.

### trigger coupling

<!-- key: p.stereo-tcpl -->
trigger coupling — what is taken out of the sound before the trigger looks at it: the bass, the treble or nothing. It needs TRIG on.
The picture still shows all of it.
Used with TRIG on rise, fall or lock; with TRIG off it changes nothing.
DC passes everything, LF reject high-passes so bass and offset stop dragging the crossing around, HF reject low-passes so hiss and cymbals stop producing crossings of their own.
This is the "which frequency do I trigger on" control, spelled the way a scope spells it.

### run mode

<!-- key: p.stereo-trun -->
run mode — what is shown when the trigger finds nothing: a moving picture, or the last one it held. It needs TRIG on.
That is the whole question on music, where a lock comes and goes.
Used with TRIG on rise, fall or lock; with TRIG off it changes nothing.
AUTO draws anyway so the display is never blank.
NORMAL holds the last triggered frame, so a figure that did hold stays up to be read instead of dissolving the moment the signal changes.
SINGLE catches the next trigger and freezes;
move this knob to re-arm.

### holdoff, milliseconds

<!-- key: p.stereo-hold -->
holdoff — how long the trigger waits before it looks again, in milliseconds. Raise it when the picture jumps between two places. It needs TRIG on.
It is the minimum quiet before an edge counts.
Used with TRIG on rise or fall. Lock looks for a shape and not an edge, so there, and with TRIG off, it changes nothing.
Zero takes whichever edge is newest, so a waveform with several crossings per pattern locks to a different one each frame.
Set near the length of a bar and a loop stands still;
near a period and single cycles do.
This is the control that locks onto a PATTERN rather than a cycle inside one.

### graticule

<!-- key: p.stereo-grat -->
graticule — the lines drawn behind the figure to read it by.
They are the reference lines a goniometer is read against.
Which lines carry the meaning follows the AXES dial: on the L/R positions the DIAGONALS do (x=y is in phase, x=-y is the content that vanishes when summed to mono) and on mid/side the AXES do (side=0 is mono, mid=0 is entirely out of phase).
Scaled with gain and vg, so the lines stay with the trace.
They are at full scale, which may be wider than a view framed for a quiet sound: Zoom's ↺ takes them in.

### trigger position

<!-- key: p.stereo-tpos -->
trigger position — where in the picture the held point sits, from the left edge at 0 to the right at 1. It needs TRIG on.
Used with TRIG on rise, fall or lock; with TRIG off it changes nothing.
Past zero the window holds audio from BEFORE the edge, which is how to see what led up to a transient rather than only what followed it.
A scope calls this the horizontal position;
it costs that much more older audio to keep.

### noise reject

<!-- key: p.stereo-hyst -->
noise reject — how much the sound must swing before the trigger believes it. Raise it when a noisy sound makes the picture jitter. It needs TRIG on.
It is how far past the level the signal must go before a crossing counts.
Used with TRIG on rise or fall; with it on lock or off it changes nothing.
Zero triggers on every dither across the level, which on program material means the figure flickers between two phases a sample apart.
A few hundredths is usually enough.

### level

<!-- key: p.stereo-lvl -->
level — how high up the wave the picture starts. It needs TRIG on.
Where the trigger looks for its crossing, in units of full scale.
Used with TRIG on rise or fall; with it on lock or off it changes nothing.
0 is the zero crossing and is what to use unless the signal has an offset or the interesting edge is part way up it.

### span

<!-- key: p.stereo-span -->
span — stretches the picture along its length: more spreads the wave out, less packs it together.
It is the timebase.
Stretches the TIME axis only, so the trace can sweep across a wide window instead of sitting in a small square.
Inert on the two 'd' positions, where all three axes are signal and stretching one would be a distortion.

### map

<!-- key: p.polar-map -->
map — how loudness becomes distance from the middle: some settings pull loud sounds in gently, and unit puts every sound on a ball.
tanh and soft squash gently, dB is logarithmic, and unit discards magnitude and keeps direction only, drawing on the unit sphere.

### drive

<!-- key: p.polar-drive -->
drive — how hard the sound is pushed outward before it is held in: more fills the shape out.
It is applied before the map squashes the signal.
Low leaves quiet material near the center; high pushes everything out toward the surface.

### window

<!-- key: p.polar-win -->
window — how much of the sound is drawn at once, in milliseconds.

### gain

<!-- key: p.polar-gain -->
gain — how large the figure is drawn: 10 shows it full size, more grows it past the edges.
The view holds: a louder sound is drawn larger.

### source

<!-- key: p.polar-chan -->
source — which side of the sound is drawn: the mix, left, right, or what the two share or differ in.
Which channel of the live pair is reconstructed.

## Lattice

<!-- key: p.lattice-shape -->
shape — the solid the terminals draw.

- <!-- key: p.lattice-shape=0 --> cube — a cube's surface
- <!-- key: p.lattice-shape=1 --> gyroid — the gyroid, a surface that divides space into two interwoven labyrinths, clipped to a ball
- <!-- key: p.lattice-shape=2 --> octahedron — the regular octahedron
- <!-- key: p.lattice-shape=3 --> sphere — a sphere
- <!-- key: p.lattice-shape=4 --> torus — a ring

<!-- key: p.lattice-spin -->
spin — how fast the solid turns, in degrees a second, by the time of day: every terminal running lattice with the same spin shows it at the same angle.

<!-- key: p.lattice-tilt -->
tilt — how far the solid leans toward you, in degrees.
It is measured from the front sheets.

## Model Out

The model as a sound: its own equations run at audio rate, so its x, y and z
are three signals the Mixer can put on the speakers and the rack's signal.
These two sit at the top of the bank's last column for every model that has a
sound.

Each signal is centered and scaled to its own swing, sample by sample. A flow
drawn in coordinates other than its state plays its state: the Duffing ring
plays the displacement x, the velocity x′ and the drive cos θ.

A solid or a drawn figure has no equations to run. What it has is a path, and
its sound is a beam going round it, as on an XY display: the period is the time
round the circuit, so at the same speed a longer figure is a lower note. A
solid always sounds this way; a figure does while B is on.

The Zeta Path, the Elliptic Curve, the Billiards, the Flat Chords, the Double Cover, the Mandelbrot Loop,
the Basins of Attraction, the Escape Map, the Lyapunov Map, the Buddhabrot, the Mandelbulb, the Mandelbox, the Quaternion Julia, the Kleinian Groups, the Hopf Rings, the Hilbert Curve, the Fractal Curve, the Rough Wave, the Fractal Tree, the Circle Packing, the DLA Cluster, the Remainder Circle and the Curlicues have a waveform of their own, which plays
instead, on the page and in the native rack, until B is on. Their HZ is how
often it comes round.

### SPD

<!-- key: p.mo-spd -->
Model Out SPD — how high the model sounds: every 12 up is twice as fast, an octave higher.
It is how fast the model runs as a signal, in semitones.
For a system of equations, integrator steps per sample, 0 being one step a sample;
the pitch is the system's own.
For a beam, its speed round the figure, so the pitch is that speed over the figure's length, which the HZ readout over the equation shows.

- <!-- key: trio.mo-spd=0 --> B: beam — the display is a vector display: one beam runs round the figure at SPD's speed, measured on the clock and not in frames, and each frame draws only what it covered;
  the phosphor holds the rest.
  Fast enough to go round within a frame it draws the whole figure, as with B off.
  Model Out plays the same beam.
- <!-- key: trio.mo-spd=1 --> C: camera — the beam is measured and heard as the camera sees the figure (x and y on the screen, z its depth) rather than in the model's own coordinates.
  Turning the view then changes the sound, and a scope fed X and Y draws the picture on the screen.

<!-- key: mo-beam -->
Beam — one bright dot runs round the figure at SPD's speed and draws it, as on an old oscilloscope. It works on solids and on curves such as Lissajous, not on the chaotic flows.
Slow it down to see it move. It is Model Out's B button: the display as a vector display, playing what Model Out plays.

<!-- key: mo-cam -->
Camera — Model Out plays a solid or a curve as you see it on the screen, so turning the view changes the sound. It does nothing on the chaotic flows.
It is Model Out's C button: the beam in the camera's coordinates.

### LVL

<!-- key: p.mo-lvl -->
Model Out LVL — how loud the model itself is, once the Mixer sends it somewhere (0–100).
It is the level of the model's x, y and z, as the Mixer takes them.

### SPEED

<!-- key: speed-cell -->
SPEED — the model's time base, at 1.12.3 below Model Out.
For a flow it sets integration sub-steps per drawn vertex above ×1, and scales dt below ×1;
for an animated model (Lissajous, turtle, pong, morph) it sets the playback rate.
Models with no time base of their own (geometry, maps, analysis displays) take nothing from it.

<!-- key: slider-value-speed -->
Speed value, ×0.01 to ×100 — type or scroll

<!-- key: speed-slider -->
Speed — model time-base multiplier (logarithmic, ×0.01 to ×100)

<!-- key: rst-speed -->
Reset speed (×1)

### Stereo AXES positions

- <!-- key: p.stereo-axes=0 --> L/R delay embedding — L, R, L(t−τ)
- <!-- key: p.stereo-axes=1 --> L/R goniometer — L, R, time sweep
- <!-- key: p.stereo-axes=2 --> mid/side delay embedding — M, S, M(t−τ)
- <!-- key: p.stereo-axes=3 --> mid/side goniometer — M, S, time sweep

### Stereo TRIG positions

- <!-- key: p.stereo-trig=0 --> off — the window ends at the newest sample and the figure slides
- <!-- key: p.stereo-trig=1 --> rising — start where the signal crosses the level going up
- <!-- key: p.stereo-trig=2 --> falling — start where it crosses going down
- <!-- key: p.stereo-trig=3 --> lock — match the shape of the last frame, with no level or edge involved

### Stereo trigger SRC positions

- <!-- key: p.stereo-tsrc=0 --> mid — the sum of the pair, which is what both axes are built from
- <!-- key: p.stereo-tsrc=1 --> left — lock to the left channel alone
- <!-- key: p.stereo-tsrc=2 --> right — lock to the right channel alone

### Stereo trigger CPL positions

- <!-- key: p.stereo-tcpl=0 --> DC — the whole signal reaches the trigger
- <!-- key: p.stereo-tcpl=1 --> LF reject — high-passed, so bass and offset stop dragging the crossing
- <!-- key: p.stereo-tcpl=2 --> HF reject — low-passed, so hiss and cymbals stop triggering on themselves

### Stereo trigger RUN positions

- <!-- key: p.stereo-trun=0 --> auto — draw anyway when nothing triggers, so the display never goes blank
- <!-- key: p.stereo-trun=1 --> normal — hold the last triggered frame until the next trigger
- <!-- key: p.stereo-trun=2 --> single — catch the next trigger and freeze; move this knob to re-arm

### Stereo GRAT positions

- <!-- key: p.stereo-grat=0 --> off — no reference lines
- <!-- key: p.stereo-grat=1 --> axes — the two coordinate axes only
- <!-- key: p.stereo-grat=2 --> full — axes, diagonals and the unit box

### Integrator

<!-- key: p.intg -->
INTG — how carefully the figure is worked out: rk4 draws it true, euler makes small mistakes that can turn it into another figure.
rk4 is fourth-order Runge–Kutta, the default, and euler is forward Euler.
One setting for all of them: turning it on one model turns it on every model, and the trajectory starts again from the beginning.
At the step sizes the models run at, Euler is not a rougher RK4 but a different system: its error acts like a change to the equations.
Near a periodic window that is the difference between chaos and a cycle. Wang–Sun and the three-scroll, at the constants they had before RK4 was the default, were chaotic under Euler at their own dt and periodic under RK4.
RK4 agrees with itself at every step there, so the equations were periodic, and Euler's chaos was its own.
Under Euler, Speed below ×1 also changes the system, since it shrinks the step.
Flows only: a map has no step, a surface no path.

- <!-- key: p.intg=0 --> rk4 — fourth-order Runge–Kutta: what the equations do
- <!-- key: p.intg=1 --> euler — forward Euler: a different system, often more chaotic than the equations

<!-- key: custom-int-cell -->
INTG — how every flow is stepped, Custom's included: rk4 or euler. The one setting every flow's INTG position turns; see Integrator.

<!-- key: custom-int-select -->
INTG — the integrator every flow is stepped by: euler or rk4

<!-- key: rst-custom-int-select -->
Reset INTG (rk4)

### What Custom's lines are

<!-- key: custom-kind-cell -->
KIND — what the lines you type are read as: how fast a point moves, where it goes next, a surface, or a shape.

<!-- key: custom-kind-select -->
KIND — what the typed lines are read as. The iter and surf switches under the monitor are two of its settings.
Each kind has an example to start with. Turn KIND before you type, and the example of the new kind is there: the Lorenz system, a map of Clifford Pickover's, a cube with holes, a wavy ring.
Once you have typed, your lines stay and are read as the new kind. Each kind also keeps its own lines while the rack is open, so turning KIND back finds them.

- <!-- key: custom-kind-select=0 --> flow — how fast x, y and z change: a point runs along by them and leaves its trail
- <!-- key: custom-kind-select=1 --> iter — the next x, y and z: a map, drawn as points
- <!-- key: custom-kind-select=2 --> surf — a surface: where the first line, F(x, y, z), is zero
- <!-- key: custom-kind-select=3 --> shape — a shape: where x, y and z are at each u and v

<!-- key: rst-custom-kind-select -->
Reset KIND (flow)

### Custom shape

<!-- key: p.custom-u-from -->
u from — where the shape begins. Turn it toward u to and the shape is drawn from later on.
u runs from here to u to, in radians: from 0 to 6.28 is once round.

<!-- key: p.custom-u-to -->
u to — where the shape ends. Less than once round leaves a gap in a ring, and more goes round again.
u runs from u from to here, in radians. A spiral or a helix wants more than 6.28.

<!-- key: p.custom-v-from -->
v from — where the surface begins across. Turn it toward v to and a tube opens along its side.
v runs from here to v to. It is there only when a line has v in it.

<!-- key: p.custom-v-to -->
v to — where the surface ends across.
v runs from v from to here. For a tube that is once round, 6.28, and for a band its edges are v from and v to.

<!-- key: p.custom-net-lines -->
lines — how close the net is that the surface is drawn with: this many meshes each way.
A curve has no net, and no such knob.

### Holding chaos

<!-- key: p.hold -->
HOLD — tames the chaos: turned up a little, the tangle settles into one loop that repeats. 0 lets it run wild.
It is how firmly small nudges hold the flow on one of the loops hidden in it.
Anywhere above 0, the flow is caught the next time it comes near the loop, and the tangle settles onto it. How long that takes differs from flow to flow and loop to loop. Higher pulls it in harder. Back at 0 it goes wild again.
The trail runs slowly while the flow is caught or let go, so that you can see it happen.
LOOP says which loop. The hold display on the monitor says whether the flow is held, and how hard it is pushed.
A held flow is stepped by rk4, whatever INTG says.

<!-- key: p.loop -->
LOOP — which loop HOLD settles the figure on: 1 is the simplest, and higher ones go round more times before they repeat.
Each is one of the flow's hidden loops.
It does nothing while HOLD is at 0.

<!-- key: p.hold-refused -->
Not on this flow: {why}.

### The loops hidden in chaos

A chaotic flow never repeats, yet it is full of paths that do. Any number of closed loops run through it, and the flow keeps passing close to them. It never stays, because every loop is like the ridge of a roof: the smallest step to the side grows until it has slid off.

HOLD watches how far the flow is from one loop and nudges it back, a little at a time. It waits until the flow comes near by itself, and pushes no harder than a twentieth of the flow's usual speed. Once the flow is on the loop there is almost nothing left to correct, so the nudge shrinks to almost nothing. The second hold display shows its size, in percent of the flow's speed. The ring you see is the flow itself, going round a path it always had.

[The Lorenz flow, ready to be held](https://chaosrack.magnetosphere.net/#lorenz&rb=1&ar=0&lw=3&sp=-0.7&tr=10000&rot=0,-90,0&z=-20) opens running wild. Turn HOLD up to about 0.5 and wait a moment for it to be caught. Then turn it back to 0: for a while nothing seems to happen, and then it is gone.

- The link draws a short, slow trail (TRAIL −, with SPEED turned down) so that the catch and the escape can be followed. The usual trail is drawn whole every frame and changes at once. With POINTS S a whole swarm gathers on the loop.
- To hear it, set MODEL X on the Mixer to a speaker, and turn SPD in Model Out up to about 0. A wild flow is a rough noise, and a held one is a steady note.
- To play it on a keyboard, turn PRST in the Synth bay to outline. See "Hear a held loop" in the Synth chapter.
- Try LOOP 2 and up. The ring winds round more times, and the note gets lower.
- Turn one of the flow's own constants while it is held, and the loop moves with it. If the loop is gone at the new setting, the flow is let go and the display says no loop.
- A few flows cannot be held. Their HOLD is dark, and its tooltip says why.

### Model switches

#### ITER (Custom)

<!-- key: sw.custom.iter -->
iterate — read the expressions as a discrete MAP (x = f(x,y,z)) instead of as derivatives to integrate (x += dt·f).
No dt, no path between iterates, so it draws as points.
Type 1 - 1.4x^2 + y and 0.3x for Henon.

#### SURF (Custom)

<!-- key: sw.custom.surf -->
surface — read the first expression as F(x, y, z) and draw the surface where it is zero, by its contours: slices across each axis, traced where each meets it.
Try x^2 + y^2 + z^2 - 1 (a sphere), max(abs(x), abs(y), abs(z)) - 0.6 (a cube), or sin(3x)cos(3y) + sin(3y)cos(3z) + sin(3z)cos(3x) (a gyroid).
Edit a Polyhedron's equation to start from a solid. For a shape given by u and v, see kind.

#### 4D W (Custom)

<!-- key: sw.custom.4d -->
4D — add a fourth state variable w with its own dw/dt equation (hidden from the 3D plot, fed back through the others).
Flows only: a map, a surface or a shape has no fourth state.

#### PASS (Desk)

<!-- key: sw.desk.pass -->
Pass-through — where the mouse goes while the Desk MODEL is on screen.
Off: dragging turns the model, and Ctrl-drag reaches the desk.
On: dragging reaches the desk — moving windows, resizing them, pressing their buttons — and Ctrl-drag turns the model.
Control always inverts the switch, so both gestures are available either way.
The keyboard needs neither: double-click to type into the focused window, Esc to give it back.

#### KEYS (Lissajous)

<!-- key: sw.lissajou.keys -->
Keys — take a, b and c from the notes the Keys sound, the nearest small whole-number ratio within 20 cents, none over 20: a major triad draws 4:5:6 and a minor one 10:12:15.
The lowest three notes count. One note draws 1:1:2, and two draw their ratio with c the lower note an octave up.
The figure redraws as the chord changes and keeps the last chord while no key sounds. Off, the knobs come back.
A link carries it as ljk=1, and an agent throws it with control_set lissajou-keys.

#### RSET (Pong)

<!-- key: sw.pong.rset -->
Restart — zero both scores and serve fresh (springs back)

#### DROP (Bounce)

<!-- key: sw.bounceball.drop -->
Drop — release the ball again from the height knob's setting with a fresh drift (springs back)

#### LOAD (STL file)

<!-- key: sw.stlfile.load -->
Load — open an .stl file from disk, binary or ASCII (springs back)

#### TRND (Recurrence)

<!-- key: sw.recurrence.trnd -->
Trend — show RR, DET and LAM over the last {seconds} seconds on this screen, newest at the right, one column per measurement (about six a second), with vertical rules every 10 s.
Off, the screen shows the model as it does for every other one.
THE THREE PANES DO NOT SHARE A SCALE;
what they share is the time axis.
RR is drawn as its square root, because RR is a lit fraction of a SQUARE and the root of an area is the fraction of the side — the shaded band is the 1–5% the plot is readable in, so turn ε until the trace sits in it.
DET and LAM are drawn as themselves, 0 at the bottom and 1 at the top: DET climbing is structure appearing, DET falling off is noise or a change of regime.
A break in a trace is never a value — it is a stretch with no measurement behind it.

#### RT60 readout (Waterfall)

<!-- key: ro.rt60 -->
Reverberation time of the room, in seconds — how long a sound takes to fall 60 dB after it stops.
Taken from the same impulse response the surface is, by Schroeder backward integration: the decay curve is the energy REMAINING after each moment, which turns a noisy decay into a smooth one without averaging repeated measurements.
Measured as T20 and extrapolated — the straight part between -5 dB and -25 dB, because the first few decibels are direct sound and the last of a real decay is in the noise floor.
Blank on the live surface, which has no impulse to decay from, and blank until a sweep has been measured.

### Waterfall FFT positions

- <!-- key: p.wfall-fft=0 --> 1024 — 21 ms window, 47 Hz bins: the sharpest in time and the blindest in the bass
- <!-- key: p.wfall-fft=1 --> 2048 — 43 ms window, 23 Hz bins: the decay surface's default
- <!-- key: p.wfall-fft=2 --> 4096 — 85 ms window, 12 Hz bins: the live surface's default
- <!-- key: p.wfall-fft=3 --> 8192 — 171 ms window, 5.9 Hz bins: separates low notes, smears anything quick

### Channel positions (every CHAN knob)

- <!-- key: tap-chan=0 --> mix — the two channels summed: what a mono meter would read
- <!-- key: tap-chan=1 --> left — the left channel alone
- <!-- key: tap-chan=2 --> right — the right channel alone
- <!-- key: tap-chan=3 --> mid — the sum, halved: what both channels agree on, and what a mono listener hears
- <!-- key: tap-chan=4 --> side — the difference, halved: what the two channels disagree about, which is the stereo width itself

### Equation

<!-- key: equation -->
Equation — the editable system: one derivative expression per state variable; commits on Enter/blur

<!-- key: equation.map -->
Equation — the editable system: one expression per state variable giving its NEXT value (a discrete map); commits on Enter/blur

<!-- key: equation.surface -->
Equation — the editable surface: F(x, y, z), drawn where it is zero; commits on Enter/blur

<!-- key: equation.shape -->
Equation — the editable shape: x, y and z in terms of u, and of v too for a surface; commits on Enter/blur

<!-- key: equation.running -->
Equation — the running model's system, one derivative per state variable. Edit a line to make it your own (Custom).

### Section (Poincaré)

<!-- key: sect-module -->
Section — where the Poincaré section's plane sits, and which way through it counts.
Its three positions stand in the model bank after a flow's constants, and after the Poincaré Section model's (Maps).
ON (on AXIS) switches the section on over a running flow, as LINE's S does;
the knobs are live over a flow while it is on, and always under the Poincaré Section model, whose plane they are.
AXIS and POS place it — POS as a fraction of the attractor's own reach along that axis, so 0 is through the middle whatever the system's size.
DIR one way is the default: a bounded flow that goes up through a plane must come back down through it, so counting both superimposes two different sections.
The crossings draw in gold where they physically are;
the Poincaré Section model is the same section as a picture of its own, with the return map.

- <!-- key: trio.sect-axis=0 --> ON: the Poincaré section over a running flow (LINE's S is the same switch)

### Water (lens)

<!-- key: water-module -->
Water — the water lens's tank: the finished picture seen through a rippling surface.
Its positions are in the model bank, the same for every model, and change nothing until BEHIND (Layers · Colors) is on water.
Drag across the picture to make a wake;
DRIVE lets the sound push the water from SPKRS points, and RAIN drops on it at random.
The surface is at the rack: FORE (on Zoom) raises the model out of the water, sharp in front of the panel and mirrored faintly in the water, and where the model crosses the surface its movement makes waves.
The tank is a tray of water 30 cm tall and 2 cm deep, and each wave travels at water's own speed for its length: long swells and the finest ripples outrun the 1.7 cm waves between them, so a splash spreads into a train of rings rather than one.
Open the page with ?waves=fd to step the old wave equation instead, every wave at one speed, to compare.

### bend

<!-- key: p.water-amount -->
bend — how much the water bends the picture behind it. 0 is clear glass, whatever the water does.
It is how far the surface's slope moves the picture.

### speed

<!-- key: p.water-speed -->
speed — how fast the waves move: lower is slow motion.
The tank's clock: 0.5 runs it at a fifth of real time, so its quick waves can be watched. Every wave keeps its speed beside the others.

### damp

<!-- key: p.water-damp -->
damp — how long the waves last: 990 rings for seconds, 900 dies before it crosses.
How much of a wave survives each sixtieth of a second of the tank's clock, in thousandths.

### visc

<!-- key: p.water-spread -->
viscosity — how thick the liquid is: 0 keeps every fine ripple, more smooths them out like oil.
12 is water's. It takes the finest ripples first, four times as fast for half the length, which is why water is smooth between its waves.

### walls

<!-- key: p.water-edge -->
walls — how much the waves bounce off the edges, in percent. 0 is open water, 100 a tank full of echoes.

### drive

<!-- key: p.water-drive -->
drive — how hard the sound pushes the surface. Zero leaves it to the pointer and the rain.

- <!-- key: trio.water-drive=0 --> P (DRIVE): pointer — lit, a drag across the picture makes a wake; dark, the pointer only turns the model, and the water moves as the model, the sound and the rain move it

<!-- key: water-touch-cell -->
Let a drag across the picture make waves in the water.
Off, only the model, the sound and the rain move it.

### spkrs

<!-- key: p.water-srcs -->
speakers — how many points the sound pushes the water from, spread round a circle. It needs DRIVE above 0.

### rain

<!-- key: p.water-rain -->
rain — how many drops fall a second, anywhere on the water.

### Every parameter's knob

`{label}` is the parameter's name; `{min}` and `{max}` are its range.

<!-- key: param-slider -->
{label} — attractor parameter (range {min} … {max})

<!-- key: param-step -->
Step size for {label} — how much one knob step changes the value

<!-- key: param-step-knob -->
Step size for {label} — turn for ten times finer or coarser

### Rutt-Etra SRC positions

- <!-- key: p.rutt-src=0 --> video — what the Video bay has on, or the camera, or a test picture with neither
- <!-- key: p.rutt-src=1 --> sound — the rack's signal, the newest line at the bottom

### Rutt-Etra HEIGHT positions

- <!-- key: p.rutt-height=0 --> bright — how bright the picture is there, or how far the wave of a sound swings
- <!-- key: p.rutt-height=1 --> color — how far up the ramp the line's color is, so the relief moves with the colors
- <!-- key: p.rutt-height=2 --> depth — how near the model inside stands there, a true relief, with the Video bay's SOURCE on MODEL. A flat picture of the sound, as the spectrogram, stands as near as it is loud. On any other source there is no depth and it is as bright

### Rutt-Etra COLOR positions

- <!-- key: p.rutt-paints=0 --> model — the model inside, as it would be colored by itself, and the lines have the colors of the picture. They have no ramp of their own then, so HEIGHT on color lifts them by brightness
- <!-- key: p.rutt-paints=1 --> lines — the lines, as with any other picture, and the model inside has the colors it opens with

### Scanimate ART positions

- <!-- key: p.scanimate-art=0 --> text — white letters on black, a line for each word up to five
- <!-- key: p.scanimate-art=1 --> video — what the Video bay has on, or the camera, or a test picture with neither

### Scanimate WAVE positions

- <!-- key: p.scanimate-wave=0 --> sine — round bends, the Scanimate's own
- <!-- key: p.scanimate-wave=1 --> triangle — straight pieces with sharp turns
- <!-- key: p.scanimate-wave=2 --> square — jumps from one side to the other, which cut the picture into strips
- <!-- key: p.scanimate-wave=3 --> sound — the rack's sound, the left channel for X, the right one for Y and both for SIZE: the Wobbulator

### Video Music SHAPE positions

- <!-- key: p.videomusic-shape=0 --> off — nothing, a dark screen
- <!-- key: p.videomusic-shape=1 --> solid — both channels filled, the quieter one over the louder one
- <!-- key: p.videomusic-shape=2 --> hole — the louder channel with a hole where the quieter one would be
- <!-- key: p.videomusic-shape=3 --> ring — an outline for each channel, always as wide
- <!-- key: p.videomusic-shape=4 --> auto — the box chooses how many, and with SCAN on all the shape too

### Video Music HORIZ positions

- <!-- key: p.videomusic-horiz=0 --> 1 across
- <!-- key: p.videomusic-horiz=1 --> 2 across
- <!-- key: p.videomusic-horiz=2 --> 3 across
- <!-- key: p.videomusic-horiz=3 --> 5 across

### Video Music VERT positions

- <!-- key: p.videomusic-vert=0 --> 1 down
- <!-- key: p.videomusic-vert=1 --> 2 down
- <!-- key: p.videomusic-vert=2 --> 4 down
- <!-- key: p.videomusic-vert=3 --> 8 down, the first and the last cut in half by the screen

### Video Music RATE positions

- <!-- key: p.videomusic-rate=0 --> about a second, the box's button 1
- <!-- key: p.videomusic-rate=1 --> about 2 seconds, button 2
- <!-- key: p.videomusic-rate=2 --> about 4 seconds, button 3
- <!-- key: p.videomusic-rate=3 --> about 8 seconds, button 5

### Video Music SCAN positions

- <!-- key: p.videomusic-scan=0 --> solid — auto keeps to filled diamonds
- <!-- key: p.videomusic-scan=1 --> hole — auto keeps to holes
- <!-- key: p.videomusic-scan=2 --> ring — auto keeps to outlines
- <!-- key: p.videomusic-scan=3 --> all — auto chooses the shape too, the box's AUTO ALL

### Color Cloud CAGE positions

- <!-- key: p.ccloud-cage=0 --> off — the colors alone
- <!-- key: p.ccloud-cage=1 --> on — with the outline of all the colors there are

### Color Cloud MATRIX positions

- <!-- key: p.ccloud-matrix=0 --> sd — BT.601, standard television
- <!-- key: p.ccloud-matrix=1 --> hd — BT.709, high definition

### Waveform 3-D DEPTH positions

- <!-- key: p.wave3d-depth=0 --> lines — the picture's lines, the top one farthest
- <!-- key: p.wave3d-depth=1 --> rgb — red in front, then green, then blue
- <!-- key: p.wave3d-depth=2 --> time — the last seconds, the newest in front

### Waveform 3-D MATRIX positions

- <!-- key: p.wave3d-matrix=0 --> sd — BT.601, standard television
- <!-- key: p.wave3d-matrix=1 --> hd — BT.709, high definition

### Quad LOCK positions

- <!-- key: p.quad-lock=0 --> off — the newest sound, wherever each note is in its turn
- <!-- key: p.quad-lock=1 --> on — each note from the same place in its turn

### Globe LAT positions

- <!-- key: p.globe-lat=0 --> spiral, clockwise — the parallels drawn as one continuous spiral from pole to pole
- <!-- key: p.globe-lat=1 --> rings — the parallels drawn as separate rings of latitude
- <!-- key: p.globe-lat=2 --> spiral, counterclockwise — the same spiral wound the other way round

### Recurrence readouts

<!-- key: ro.rr -->
RR — recurrence rate, the percentage of the square that is lit: the number to turn ε by, and 1–5% is the readable range.

<!-- key: ro.det -->
DET — determinism, the percentage of lit points lying on diagonal lines, which is what separates a system from noise: an orbit reads near 100, white noise near 0.
The line of identity is left out: every point recurs with itself, and counting that would give noise a confident score for nothing.

<!-- key: ro.lam -->
LAM — laminarity, the percentage on vertical lines: states the system sat in rather than passed through, so high LAM against lower DET is intermittency.

### Takens readouts

<!-- key: ro.meas -->
Measured embedding, in milliseconds: τ is the first minimum of the signal's average mutual information, written into the τ knob;
m is the false-nearest-neighbor dimension.
m greater than 3 means the trail on screen is a projection of a higher-dimensional reconstruction.
This runs by itself once the mode has enough audio, and again when the source changes — but never over a τ you have set yourself.
The button measures again on demand.

<!-- key: takens-measure -->
Measure the embedding from the audio in the buffer and set τ from it.
Once, on demand — this mode deliberately does not re-tune itself per frame, because a knob that moves with the music makes the figure move with it too.

### Bifurcation readouts

<!-- key: ro.cur -->
Where the audio envelope currently puts the swept parameter — the cursor's position on the diagram's x axis.
"sweep" means the audio drive is off;
"mod off" means it is selected but no envelope has been measured yet.

### Transfer readouts

<!-- key: ro.dly -->
Bulk delay between the two channels, fitted from the slope of the phase — a pure delay is a phase that falls linearly with frequency, and the slope is the delay.
This is the number a system-tuning rig is reached for: it is what gets dialed into a delay line to line a loudspeaker up with the rest of the system.
Fitted only across bands the stimulus actually reached and whose coherence clears the COH knob, and on the UNWRAPPED phase — a real delay turns through 360° many times across the band, and a slope fitted to the wrapped curve is a slope fitted to a sawtooth.

### Rubber Bands readout

<!-- key: ro.cost -->
What all the bands cost together, each its own cost times the questions VALS takes.

### Unit Distances readouts

<!-- key: ro.pts -->
How many dots there are. On the Elliptic Curve the points, INF over the real numbers and SING where the curve is singular.

<!-- key: ro.pair -->
How many pairs of dots are exactly one step apart: the lines drawn.

<!-- key: ro.step -->
How long the step is, r65 being the root of 65.

### Coupled Pair readout

<!-- key: ro.apart -->
How far apart the two are, in hundredths of the attractor's width, over the last turn.

### Chair Tiling readouts

<!-- key: ro.pcs -->
How many solids are drawn.

<!-- key: ro.fit -->
How many of the solids, of a hundred, lie exactly on another when the pattern is moved by SHIFT. Blank with SHIFT at 0.

### Zeta Path readouts

<!-- key: ro.zero -->
How many zeros the line at one half has in the stretch drawn, whatever SIGMA is. On the Remainder Circle how many of the remainders in a round are 0.

<!-- key: ro.gap -->
How far from the middle the path stays: 0.00 is through it.

### Remainder Circle readouts

<!-- key: ro.round -->
After how many numbers the remainders repeat. Blank where they do not.

### Elliptic Curve readouts

<!-- key: ro.turn -->
How far one step goes round the hidden circle, in degrees. Over a prime, how many steps bring the point round to the one at infinity.

### Billiards readouts

<!-- key: ro.home -->
After how many bounces the ball is back on its first line, going the same way. Blank if it is not, in the bounces drawn.

### Flat Chords readouts

<!-- key: ro.peak -->
How loud the flat chord gets at its loudest, 1.00 being its mean.

<!-- key: ro.side -->
The same of the chord next to it. Blank with BESIDE off.

### Double Cover readouts

<!-- key: ro.loops -->
How many loops there are.

### Mandelbrot Loop readouts

<!-- key: ro.loop -->
How many places the point goes round between in the end. Blank if it runs away or does not settle.

<!-- key: ro.out -->
The step on which the point is farther than 2 from the middle and runs away. Blank if it stays.

### Knob Map readouts

<!-- key: ro.x -->
Where the knob stands that goes across the map.

<!-- key: ro.y -->
Where the knob stands that goes up the map.

<!-- key: ro.exp -->
The Lyapunov exponent at the picked place: over 0 is chaos. A - says that it runs away there, or that there is no such place.

### Basins of Attraction readouts

<!-- key: ro.a -->
The system's first constant, as knob A has it.

<!-- key: ro.b -->
The system's second constant, as knob B has it.

<!-- key: ro.n -->
How many final patterns there are, with one more where some starts fly away for good. A + after it says that more than one start in a hundred on the map has not settled in its time.

### Hopf Rings readouts

<!-- key: ro.links -->
How many pairs of rings there are. Every pair is linked once.

### Hilbert Curve readouts

<!-- key: ro.cells -->
How many cells the line goes through.

<!-- key: ro.long -->
How long the line is, the side of the square or the cube being 1.

### Kleinian Groups readouts

<!-- key: ro.letters -->
How many letters the longest word has that the line needed.

<!-- key: ro.dimension -->
The dimension of the fractal shown, as measured on it, or a dash where there is too little to measure. 1 is a line, 2 fills the plane.

### DLA Cluster readout

<!-- key: ro.specks -->
How many specks the cluster has now.

### Lyapunov readout

### Spare readout

<!-- key: ro.spare -->
Spare readout — nothing is assigned to this position.

### dt

<!-- key: dt-help -->
dt — how far the drawing jumps at each step. Smaller draws a finer line and moves more slowly.
It is the integration time step: how far the system advances on each step.
Smaller follows the flow more faithfully and moves along it more slowly;
too large and the solver leaves the attractor or blows up.

#### λ (Lyapunov readout)

<!-- key: ro.lyap -->
Largest Lyapunov exponent, measured live from a pair of trajectories started a hair apart: how fast two nearby states of THIS system, at these coefficients, separate.
Positive is chaos — prediction has a horizon of roughly 1/λ — and the bigger it is the shorter that horizon.
About zero is a limit cycle or a torus.
Negative is settling to a fixed point.
Per unit of MODEL time, not per second: it does not change when the browser is busy, and it does change with dt and with Speed, because the thing being integrated changes with them.
"λ --" means not enough model time has been averaged yet for the number to mean anything;
it clears itself after a second or so.
The lyap readout under the monitor (↻ measures it again) is the same quantity measured at length on demand, to three decimals.

#### hz (beam circuit)

<!-- key: ro.hz -->
The beam's circuit frequency, in Hz: how many times a second it goes round the figure, which is SPD's speed over the figure's length and the pitch Model Out plays it at.
Measured in whichever coordinates C picks, so with C on, turning the view changes it.
A longer figure goes round fewer times at the same speed: this is how much the figure itself has to say about the pitch.
It reads while the beam draws (B) or is heard — a solid is always heard by its beam — and "--" otherwise.

#### r (XY correlation)

<!-- key: ro.corr -->
Correlation between the two channels over the displayed window, as a goniometer's correlation meter reads it:
+1.00 means the channels are identical and the figure is the diagonal line,
0 means they are unrelated and the figure is a round cloud,
−1.00 means one is the other's polarity inverted — and that is the content that disappears if the mix is summed to mono.
Measured on L and R whatever the axes knob is set to, because it is a property of the channels rather than of the way they are drawn.
"mono" means the source has only one channel, so there is no stereo relationship to read.
"r --" means silence, or one dead channel: nothing to correlate.

#### beam (Oscilloscope)

<!-- key: ro.beam -->
What the Oscilloscope's beam draws: a picture, the line of a model, or the sound.
"test pic" is the test picture, shown while the Video bay has nothing on.
"no line" is a model inside that is a solid or a picture: its picture is drawn instead.
"no model" means that MODEL of the module Inside is off: the Video bay's picture is drawn until one is chosen there.

<!-- key: bif-sweep-cell.live -->
SWEEP {mode} — which of its parameters is the x axis.
The system is the most recent flow mode: switch to an attractor, tune it, then come back.

### The equation's lines

`{v}` is the state variable a line is for and `{mode}` the running model.

<!-- key: equation.readonly -->
Read-only: this line follows the solid's knobs in the bank.

<!-- key: equation.solid -->
The solid as an equation: F = 0 on its surface, negative inside.
Edit it to make your own: the rack switches to Custom, drawing your surface.

<!-- key: equation.no-w -->
d{v}/dt — {mode} has three states, so there is no fourth equation.

<!-- key: equation.no-w-map -->
{v}′ — {mode} is a map of x and y, so there is no fourth equation.

<!-- key: equation.next -->
{v}′ is the next {v} of {mode}. Edit it to make your own: the rack switches to Custom with iter on, seeded with this map and your change.

<!-- key: equation.shape-line -->
Where {v} is on {mode} at each u and v, with its knobs as constants. Edit it to make your own: the rack switches to Custom, drawing your shape.

<!-- key: equation.not-system -->
d{v}/dt — {mode} is not a system of equations the editor can show: it is built, measured or played rather than integrated.

<!-- key: equation.line -->
d{v}/dt for {mode}. Edit it to make your own: the rack switches to Custom, seeded with this system and your change.

### Physics (Turtle Path)

<!-- key: phys-module -->
Physics — the figure as a rigid body in the plane of the screen, inside a room whose walls are the edges of the picture.
Its positions stand in the model bank after the Turtle Path's constants (Sequences).
ON (on GRAV) switches it on;
the knobs are live while it is on.
GRAV pulls either way up;
FRIC is how much the surfaces bite;
BOUNCE is how much of the speed a wall gives back;
SPIN is how hard it is to turn.

- <!-- key: trio.turtle-grav=0 --> ON: physics — the Turtle Path as a rigid body that falls, slides and bounces

### Unassigned switch

<!-- key: sw.unassigned -->
Unassigned — {mode} has no switch in this position.

### Resets

<!-- key: reset -->
Reset {label}

<!-- key: reset-under -->
Reset {label} — the inner knob's own; the ↺ at the top of the cell puts back both knobs

<!-- key: reset-step -->
Reset the step size for {label} to {step}

<!-- key: bank-rst-none -->
Nothing to reset: this model has no parameter at this position

<!-- key: bank-step-none -->
No step size to reset: a setting has positions, not a resolution
