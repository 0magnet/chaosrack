# Models

### Lorenz Attractor

<!-- key: model.lorenz -->
Lorenz Attractor — Discovered by Edward Lorenz in 1963 while modeling atmospheric convection.
The butterfly-shaped trajectory arises from a simplified system of three coupled differential equations.
It was one of the first systems shown to exhibit deterministic chaos, where tiny differences in initial conditions lead to vastly different outcomes.

```text
dx/dt = σ(y − x)
dy/dt = x(ρ − z) − y
dz/dt = xy − βz
```

### Rössler Attractor

<!-- key: model.rossler -->
Rössler Attractor — Proposed by Otto Rössler in 1976 as a simpler system that produces chaotic behavior.
Unlike the Lorenz system's two-lobed shape, the Rössler attractor has a single folded-band structure with an outward spiral that occasionally makes a large excursion in the z-direction.

```text
dx/dt = −(y + z)
dy/dt = x + ay
dz/dt = b + z(x − c)
```

### Chua's Circuit (Double Scroll Attractor)

<!-- key: model.chua -->
Chua's Circuit (Double Scroll Attractor) — Invented by Leon Chua in 1983, this is the first electronic circuit proven to exhibit chaos.
The system features a piecewise-linear nonlinearity (the Chua diode) that creates the characteristic double-scroll pattern.
It is also the basis for multi-scroll attractor generalizations.

```text
dx/dt = α(y − x − h(x))
dy/dt = x − y + z
dz/dt = −βy
h(x) = m₁x + ½(m₀ − m₁)(|x+1| − |x−1|)
```

### Aizawa Attractor

<!-- key: model.aizawa -->
Aizawa Attractor — A chaotic system that produces a toroidal structure with a tendril extending from the center.
The attractor has a visually striking shape that resembles a sphere with a tail, exhibiting both rotational symmetry and chaotic wandering.

```text
dx/dt = (z − b)x − dy
dy/dt = dx + (z − b)y
dz/dt = c + az − z³/3 − (x² + y²)(1 + ez) + fzx³
```

### Sprott Attractor

<!-- key: model.sprott -->
Sprott Attractor — One of many simple chaotic systems cataloged by Julien Clinton Sprott.
These systems were discovered through systematic computer searches for chaotic flows with minimal terms, demonstrating that chaos can arise from remarkably simple equations.
This one holds [a strange attractor and, nested inside it, quiet tori](https://sprott.physics.wisc.edu/pubs/paper423.htm): where a path starts decides which it follows, and the rack starts on the attractor.

```text
dx/dt = y + Axy + xz
dy/dt = 1 − Bx² + yz
dz/dt = x − x² − y²
```

### Lissajous Curve

<!-- key: model.lissajou -->
Lissajous Curve — Named after Jules Antoine Lissajous (1822–1880), these are parametric curves formed by combining sinusoidal motions along each axis.
Not a chaotic system — the curves are periodic and their shape depends on the frequency ratios and phase relationships between the three oscillations.
The KEYS switch under the monitor draws the chord the Keys hold as the ratio a:b:c, so a major triad is the 4:5:6 knot.

```text
x(t) = sin(at)
y(t) = sin(bt)
z(t) = sin(ct)
```

### Scope Clock

<!-- key: model.scopeclock -->
Scope Clock — the time, drawn the way a scope draws anything: as ONE beam tour.
The face, the twelve ticks and the three hands are a single path walked in order, because an X/Y display has one beam and no way to lift it — so the jumps between the end of one stroke and the start of the next are drawn too, and show as the faint diagonals an unblanked scope really shows.
Scope Pong and the Fourier banner are built the same way;
this is the same instrument told the time.

The beam is spaced evenly along the whole path rather than given a fixed number of points per stroke: the face is a full circle and a tick is a few hundredths of one, so per-stroke spacing would put most of the beam on the ticks and leave the circle dotted.
Even spacing is also what a real scope does, since the beam moves at a rate rather than at a number of samples.

The hands are fractional throughout — the hour hand creeps with the minutes, the minute hand with the seconds — because a clock whose hands jump looks stopped in between.
TRAIL and Persist apply as they do to any trace, so a long trail smears the second hand into a comet.

### Fourier Text

<!-- key: model.scopetext -->
Fourier Text — An homage to the glensstuff.com Fourier Synthesis Character Generator, which built alphanumerics on a scope from summed harmonics.
The banner's whole beam tour (strokes and retrace jumps alike) is one complex periodic signal x(t)+i·y(t);
what's drawn is its reconstruction from only the first N harmonics — real harmonic synthesis, not a blur.
One harmonic is an ellipse, so at low N the letters melt into loops;
raise the harm knob and overtones sharpen them into legibility.
Type the banner in the text field on the line under the monitor (Visual bay);
Model Out plays the actual harmonic stack.

### Sprott Morph

<!-- key: model.sprottmorph -->
Sprott Morph — the glensstuff.com Self-Programming Analog Computer, which stepped itself through the Sprott catalog by re-patching.
Every Sprott A–S system is a quadratic 3-D flow, a point in the 30-dimensional coefficient space of Sprott's 1994 search.
With the rate knob up, the machine re-patches itself from one system to the next, in systems per minute, while ONE trajectory keeps integrating;
the wired readout under the monitor shows the current wiring.
B–S are chaotic attractors, stepped with RK4 as their own models are;
A is conservative, a chaotic sea rather than an attractor.
With the rate at zero the sys knob parks the patch anywhere in the cycle, including between two systems, where the coefficients are blended linearly.
Most blends are not attractors: measured at quarter steps, the large majority diverge or settle onto a cycle or a fixed point, and a guard reseeds the trajectory when a blend flings it away.
Coefficients are extracted numerically from the catalog's own equations.

### Bouncing Ball

<!-- key: model.bounceball -->
Bouncing Ball — The classic analog-computer demo (Telefunken shipped it to sell integrators): two integrator chains under constant gravity, a comparator that flips the vertical velocity at the floor with a restitution loss, and wall reflections for the drift.
The scope draws the familiar train of shrinking parabolic arcs;
when the bounces decay away the machine re-kicks the ball, as the unattended trade-show loop did.
Floor hits blip at a pitch set by impact speed (once audio is unlocked by any interaction).
Knobs: grav, bounce (the restitution), drift and height;
the drop switch under the monitor lets the ball go again from that height.
Try Persist to paint the full arc family.

y'' = −g, bounce: v ← −e·v at the floor

### Scope Pong

<!-- key: model.pong -->
Scope Pong — An homage to the glensstuff.com analog Oscilloscope Pong: the whole game is one multiplexed beam tour driving the X/Y inputs, so the court, net, score ticks, paddles and ball share a single stroke — the faint diagonal beams are the retrace an unblanked scope really shows.

W / S move the left paddle, ↑ / ↓ the right;
a side left alone for ~10 s returns to the machine player (it boots as a self-playing demo).
The match starts over when a side passes 9, or at once with the rset switch under the monitor.
Knobs: speed (the ball's), paddle (its size), skill (the machine player's), and left and right, the two paddle pots.

### Thomas' Cyclically Symmetric Attractor

<!-- key: model.thomas -->
Thomas' Cyclically Symmetric Attractor — Introduced by René Thomas, this system has the elegant property of cyclic symmetry: each variable is damped and driven by the sine of the next variable in the cycle.
The parameter b controls dissipation;
as b decreases the system transitions from stable points through limit cycles to chaos.

```text
dx/dt = −bx + sin(y)
dy/dt = −by + sin(z)
dz/dt = −bz + sin(x)
```

### Halvorsen Attractor

<!-- key: model.halvorsen -->
Halvorsen Attractor — A chaotic system with three-fold rotational symmetry, producing a distinctive pinwheel-like shape.
The attractor consists of three intertwined lobes that spiral around each other, creating a visually complex but structurally symmetric trajectory.

```text
dx/dt = −ax − 4y − 4z − y²
dy/dt = −ay − 4z − 4x − z²
dz/dt = −az − 4x − 4y − x²
```

### Chen Attractor

<!-- key: model.chen -->
Chen Attractor — Discovered by Guanrong Chen in 1999, this system was found as a dual of the Lorenz system in a specific mathematical sense.
It exhibits chaotic behavior with a distinctive two-scroll structure that differs from both the Lorenz and Rössler attractors.

```text
dx/dt = a(y − x)
dy/dt = (c − a)x − xz + cy
dz/dt = xy − bz
```

### Dadras Attractor

<!-- key: model.dadras -->
Dadras Attractor — A three-dimensional autonomous chaotic system with five parameters, introduced by Sara Dadras and Hamid Reza Momeni.
The system exhibits rich dynamical behavior including period-doubling routes to chaos.

```text
dx/dt = y − px + qyz
dy/dt = ry − xz + z
dz/dt = sxy − ez
```

### Rabinovich-Fabrikant Attractor

<!-- key: model.rabinovich -->
Rabinovich-Fabrikant Attractor — Derived by Mikhail Rabinovich and Anatoly Fabrikant from physical equations modeling the stochasticity of three interacting waves.
The system is known for its complex topology and extreme sensitivity to parameters, producing intricate folded structures.

```text
dx/dt = y(z − 1 + x²) + γx
dy/dt = x(3z + 1 − x²) + γy
dz/dt = −2z(α + xy)
```

### Burke-Shaw Attractor

<!-- key: model.burkeshaw -->
Burke-Shaw Attractor — Introduced by Bill Burke and Robert Shaw, this system exhibits chaotic behavior with a distinctive two-winged structure.
It arises from the study of nonlinear dynamics and produces complex trajectories confined to a compact region of phase space.

```text
dx/dt = −S(x + y)
dy/dt = −y − Sxz
dz/dt = Sxy + V
```

### Polyhedron

<!-- key: model.polyhedron -->
Polyhedron — The regular solids and tilings, by Schläfli symbol {p,q}: faces of p sides, q of them at every corner. {3,3} is the tetrahedron, {4,3} the cube, {3,4} the octahedron, {5,3} the dodecahedron, {3,5} the icosahedron;
where the corners make a full turn the faces tile the plane, and past it they tile the hyperbolic plane, drawn in Poincaré's disk.
On a solid, morph cuts the corners through the rectified solid to the dual, op applies a Conway operator and kis raises a pyramid on every face.
dim 2 takes it one dimension down, to the polygon {p}: the face of the solid, the triangle, square, pentagon or hexagon, with morph and kis acting on it as on the solid (kis makes it a star).

### Chestahedron

<!-- key: model.chestahedron -->
Chestahedron — Frank Chester's seven-faced solid: four equilateral triangles and three kites, every face of one area. It is a tetrahedron whose upper faces are opened outward like petals, with kites closing the gaps; equally, a cube with one corner sliced off and stretched until its faces agree.
form picks one of his demonstrations: the solid, a pentagram folded beside it, the forms inside it, its sphere, its bell, the solid turned inside out, the thirteen-faced decatria, the heart's cones, the tetrahedron turned in the cube, his first seven-sided form and the rolled paper cone;
then the fire form (his double heart), the beat (the wire solid split and turned both ways) and the soap bubble with the ventricles.
morph runs each one, 1 being the form as he shows it, and detail adds what lies inside or around.
The pentagram and golden-ratio constructions of it are near misses — the kite's angles are 36.50°, 71.75° and 125.88°, not 36, 72 and 126 — and the Equation module gives the numbers for each form.

### Sacred Geometry

<!-- key: model.sacred -->
Sacred Geometry — The constructions the name usually means, drawn with compass and straightedge as they are made: the vesica piscis, the Seed, Flower and Fruit of Life, Metatron's Cube, the golden rectangle's spiral, and the sunflower, where the golden ratio grows.
form picks the figure, morph draws its construction stroke by stroke (1 is the figure as usually shown, and past it a vortex), and detail is how much there is: the flower's rings, the spiral's squares, the sunflower's seeds.
The vesica is Euclid's first proposition, the equilateral triangle, and its lens stands √3 to 1.
The Flower of Life is the hexagonal lattice of circles, every circle through six others' centers; the Fruit of Life is thirteen of them that touch and never cross, and joining their centers every way is Metatron's Cube, 78 lines with the outlines of the cube and the star tetrahedron in them.
The golden rectangle is the one a square cut from leaves another like it, and its quarter circles shrink by φ every turn.
The sunflower turns each seed 360°/φ² = 137.5° from the last, which packs them with no spokes, and the spirals you count in it are Fibonacci numbers.
dim 3 draws each as the solid whose shadow it is, so that looking straight down the screen's axis gives the drawing back: the Seed of Life is eight spheres on a cube's corners seen down its diagonal, the hexagram is the star tetrahedron (the merkaba).
kepler is Kepler's attempt to explain the planets' orbits: nested polygons between circles in 1595, and in 1596, in dim 3, the five regular solids nested between six spheres, Saturn's outermost — the Mysterium Cosmographicum.
penrose is Penrose's tiling of thick and thin rhombs, grown by cutting triangles by φ, whose counts go to φ : 1; in dim 3 it is the rhombic triacontahedron, thirty golden rhombi.
sriyantra is the Sri Yantra, whose nine triangles must meet three at a time, an over-determined construction drawn here from solved coordinates (after Kulaichev); in dim 3 it is the Meru, the yantra raised as a mountain.
The Equation module gives each figure's numbers, Kepler's spheres against the planets' real orbits among them.

### 4-D Solids

<!-- key: model.polychora -->
4-D Solids — The regular solids of four dimensions, turned there and seen from there. A cube drawn on paper is a square in a square; the tesseract drawn in space is a cube in a cube, the inner one farther off in the fourth direction.
In our space there are five regular solids. In four dimensions there are six, and form picks among them: the 5-cell, the tesseract, the 16-cell, the 24-cell, the 120-cell and the 600-cell, named for how many solids each is made of.
xw, yw and zw turn it from one of our three directions into the fourth: its inside comes out through itself, and no edge ever changes length but for how far off it is. view is how strong the perspective is.
The 24-cell is the odd one. It has nothing like it in our space.
The corners are H. S. M. Coxeter's (Regular Polytopes, 1973). Put a slow LFO on xw, or the sound.

### Quasicrystal

<!-- key: model.quasicrystal -->
Quasicrystal — Tiles that fill the plane, or space, without a gap and never repeat. A repeating pattern can have a turn of two, three, four or six in it and no other. These have five, eight or twelve.
form picks one: Penrose's tiling, the Ammann-Beenker tiling, a twelvefold one, and the solid one of two kinds of leaning box that the first quasicrystals are built like. D. Shechtman found those in 1982, and got a Nobel prize for it.
Each is a slice through a plain grid of cubes in four, five or six dimensions. shift moves the slice, and tiles here and there flip to another place while the pattern stays one of its kind.
cells is how many tiles there are from the middle out. roof lifts a flat tiling to the height the grid has there, a landscape of equal tiles, and apart draws the tiles in from each other.
Sacred Geometry's Penrose tilings are made another way, by cutting tiles into smaller ones, and cannot be shifted.
The way is N. G. de Bruijn's (Algebraic theory of Penrose's non-periodic tilings, 1981). Modulate shift from the sound, and the tiles flip with it.

### Minimal Surfaces

<!-- key: model.gyroid -->
Minimal Surfaces — The gyroid, which looks like Swiss cheese, and its relatives: surfaces that repeat forever in all three directions and at every point bend as much one way as the other, as a soap film does.
form picks the surface: the gyroid, Schwarz's P (a room with a round door in every wall) and D (the diamond's bonds as tunnels), Neovius's, Schoen's I-WP, the Fischer-Koch S, the lidinoid,
Schwarz's H (floors of triangles joined by necks) and Schwarz's CLP (two sets of walls that cross, with doors where they would meet). morph blends each into the next.
Alan Schoen found the gyroid in 1970. It parts space into two labyrinths that wind through each other and never meet, and it has no straight line and no mirror in it. Butterfly wings get their green from it, and it is the infill of many 3D prints.
level moves the surface off its middle, so one labyrinth swells and the other thins until it breaks into pieces. wall makes a sheet of it with two sides, and cut at solid block or solid ball closes it at the edges, which with level is a piece of cheese.
cells is how many periods there are across, and lines how closely it is drawn.
ripple lets the sound swell the surface in rings that go out from the middle, and with chord on the notes you hold set how often it repeats each way.
Each is the short sum of sines and cosines whose zeros lie close to the true surface, which has no equation in x, y and z (M. Bernhard, The Josehedron, arXiv:2604.07160, Table 6; Wikipedia: Gyroid, Schwarz minimal surface, Lidinoid).
The sums for H and CLP are our own: we chose the terms by the symmetry Schwarz's surfaces have, and the weights so that the surface bends the least from a true one. Drag through it, or modulate level or morph from the sound.

### Soap Films

<!-- key: model.soapfilm -->
Soap Films — Surfaces as a film of soap takes them: at every point they bend as much one way as the other, so no part could be smaller. These do not repeat, as the Minimal Surfaces do.
form picks one: the catenoid (the film between two rings), Enneper's surface (a sheet that curls up until it meets itself), Scherk's (a saddle between four walls) and Costa's (three sheets joined by tunnels).
bend curls the film into another film without stretching it anywhere, as a sheet of paper is rolled up. The catenoid becomes the helicoid, a spiral ramp, and Scherk's saddle becomes a piece of a tower of saddles.
Enneper's only turns about its axis, as it is the same film all the way. Costa's cannot bend whole, so it comes apart into four pieces that stay joined in the middle.
size is how much of the film there is, and lines how closely it is drawn.
The formulas are K. Weierstrass's, 1866, as MathWorld has them (Catenoid, Helicoid, Enneper's Minimal Surface, Scherk's Minimal Surfaces, Costa Minimal Surface).
Drag through it, or modulate bend from the sound.

### Algebraic Surface

<!-- key: model.algebraic -->
Algebraic Surface — A polynomial in x, y and z set to zero, five famous ones.
The tanglecube is a cube with a tunnel through every face. Clebsch's cubic holds 27 straight lines, all real. Cayley's cubic is four points where the surface pinches to a cone, the most a cubic can have.
The others hold the record of their degree too: Kummer's quartic with 16 such nodes, and Barth's sextic with 65, 50 of them here and 15 at infinity.
form picks the surface. level adds a constant to the polynomial, which opens every node into a neck or parts it into two. size is how much of the surface is in the frame, lines how closely it is drawn and cut what bounds it.
The equations are MathWorld's (Tanglecube, Clebsch Diagonal Cubic, Cayley Cubic, Kummer Surface, Barth Sextic). Edit the one in the Equation module to make your own.

### One-Sided Surfaces

<!-- key: model.onesided -->
One-Sided Surfaces — Surfaces with no back: walk along one far enough and you stand where you set out, on the other side of the sheet.
form picks one: the Möbius strip, Klein's bottle as a figure eight swept in a ring, Klein's bottle as it is usually shown, Steiner's Roman surface and Boy's surface. morph blends each into the next.
twist is how many half turns the strip has. With an odd number it has one side and one edge, with an even number two of each.
part draws only a part of the way round, which opens the closed ones to see how they pass through themselves. In our space they have to: without an edge, no surface with one side can do without it.
The Roman surface and Boy's are the same sheet, a disk whose edge is sewn to itself, each point to the one across from it. Roman has six places where it is pinched, and Boy's has none.
The equations are MathWorld's and Wikipedia's (Möbius Strip, Klein Bottle, Roman Surface, Boy Surface). Modulate part or morph from the sound.

### Knots

<!-- key: model.knots -->
Knots — Closed loops of tube that no pulling makes into a plain ring.
form picks one: a torus knot, which winds on a doughnut, or the figure eight, the three-twist, the stevedore or the square knot.
A torus knot goes round the hole of the doughnut round times and through it thru times. 2 and 3 is the trefoil, the simplest knot of all. When one of them is 1 there is no knot, and when both can be divided by the same number there are that many loops, linked.
depth is how far the strands pass one behind another, and thick is the tube's radius. At 0 only the line is left, which reads best as one trace.
The curves are MathWorld's and Wikipedia's (Torus Knot, Figure-eight knot, Lissajous knot). Modulate thick or depth from the sound.

### Nested Cube

<!-- key: model.nestedcube -->
Nested Cube — A cube within a cube, two separate wireframes, illustrating the relationship between inner and outer geometric structures.
dim 2 is the same one dimension down: a square within a square.

### Turtle Path

<!-- key: model.turtle -->
Turtle Path — Reduce an integer sequence modulo m and the remainders repeat;
the length of the repeat is the Pisano period.
Read each term as an instruction — odd turns left and steps forward, even turns right and steps forward, zero does neither — and the walk draws a figure.

In three dimensions the parity of the NEXT term decides whether the turn is a yaw or a pitch, which is not arbitrary: the pair (F\_n, F\_n+1) mod m is the state of the recurrence, and the Pisano period is the period of that pair.
One pass decides the rest, without walking further: the figure either closes, drifts in a straight line, or screws away along an axis.

The walk never finishes and is never restarted — the turtle is held mid-stride and extended at the Speed knob's rate, forever, and TRAIL is how much stays behind it (whole, long, short, comet) as the oldest scrolls off the far end.

CAM is where it is watched from.
Only follow cares where the head is;
every other setting places the figure by its DRIFT, the one direction it is going overall, known exactly from one pass of the period rather than guessed at from the last few frames — and for a screw it centers on the axis the classification locates, so the figure turns on the spot instead of swinging around it.
fit then only decides how big it is drawn, lock holds that size too, and auto fits a closed figure and locks one that drifts.

TINT is what a color means — step, pass, visits, heading, turn, term, age — and set SRC on Layers · Colors to trail to see it, or leave it on X/Y/Z to read position instead (a flat DIM 2 figure has no Z to follow).

MUL multiplies the Fibonacci sequence, CAP limits the terms read for sequences that may not repeat, CYCLE steps to the next modulus every so many seconds, and MOD 0 draws the sequence unreduced.

ANGLE is how far a turn goes. At 90 the turtle stays on a square grid.
At another whole number of degrees every flat walk that comes back turned closes, after 360 degrees over what they share with the turn of one round.
In space the turtle still turns about its own up or its own right, by ANGLE. Few such walks come back to where they were: most screw away along an axis, which is worked out from one round.

STEP makes each step as long as its term. spir turns the same way at every step as well: with SEQ on nat and MOD one more than n, the steps are 1 to n over and over.
These are Frank Odds's spirolaterals (Mathematics Teacher 66, 1973, 121–124).
One closes unless its round turns by a whole number of full turns.

Four SEQ positions are ours and not pisano's. fold, thue and pi never repeat, so CAP terms of them, or 1024 with CAP at 0, are walked there and back.
fold is the way the creases of a strip of paper go that is folded in half over and over. At DIM 2 and ANGLE 90 it draws the Heighway dragon, which never crosses itself or walks a step twice (C. Davis and D. E. Knuth, Number representations and dragon curves, 1970).
thue is the Thue-Morse sequence, whether a number has an odd count of ones in binary. It is read its own way: 0 is a step and 1 is a turn to the left on the spot.
At DIM 2 and ANGLE 60 it draws nearer and nearer to the Koch curve as the terms go up by fours, which J. Ma and J. Holdener proved (When Thue-Morse meets Koch, Fractals 13, 2005, 191–206).
pi turns by the digits of pi, odd left and even right, and a 0 does neither. Nobody has proved that the digits are as good as random, though they look it.

With SEQ on keys the notes played on the Keys are the terms, each by its MIDI number less MOD as often as it goes. Each note is a step, odd left and even right, so a tune draws its path, and the path stands still when nobody plays.
A note that leaves 0 counts as MOD, so that no note of a tune is left out. In space the note before says whether a turn is a yaw or a pitch, as the next is not known yet.

Physics gives the figure weight, with ON on GRAV, the first of its four positions in the model bank after the Turtle's own:
it becomes a rigid body in the plane of the screen — three degrees of freedom, the figure's own shape as its mass — inside a solid box the size of the frame, where GRAV (either way up), FRIC, BOUNCE and SPIN say how it behaves.
Press on the figure and you can pick it up and throw it;
press beside it and you are turning the view as usual.
The walk keeps extruding while it lies there, new points arriving at the head and old ones dropping off the tail, so the figure slides through its own body and marches.
Switched off, CAM places the figure again.

### Remainder Circle

<!-- key: model.remainder -->
Remainder Circle — the remainders of a sequence, joined as chords of a circle.
MOD points stand on the circle, numbered from 0 at the top and on to the right, as on a clock. Count the Fibonacci numbers 0, 1, 1, 2, 3, 5, 8 round this clock, and the beam goes from each one's point to the next one's.
A remainder is what is left of a number when MOD is taken away as often as it goes. After a while the remainders repeat, and the figure closes. For the Fibonacci numbers this round is the Pisano period, which the Turtle Path walks. ROUND under the knobs says how long it is, and ZERO how many times it goes through 0.

SEQ picks the numbers: Fibonacci, Lucas, triangular, natural or prime. MUL multiplies them. The natural numbers make a polygon, and multiplied a star: MOD 5 and MUL 2 is the five-pointed one.
The primes never repeat, as far as anyone can tell, so they are followed for six times MOD, and ROUND is blank.

SEQ at kn is another rule, and no sequence: every point n is joined to the point K times as far round. At K 2 the lines leave out a heart, the cardioid, and at 3 a nephroid with two cusps. A whole number K gives K less 1 cusps, and 100 leaves room for many a surprise, as K 34 at MOD 200.
K turns smoothly. Between whole numbers a line ends between two points, so one figure grows into the next, and a seam opens at 0.

LIFT is off at the left. Turned up, each line starts a little above the last, and the circle becomes a tower with the way round climbing in it. Then two lines that lie on each other in the circle stand apart.

The sound: Model Out goes from remainder to remainder, across on X and up on Y, 12000 a second at the default SPD. So a round of 100 is a tone of 120 Hz, and a longer round a lower one.
With kn it goes along the curve the lines leave out, 110 Hz at the default SPD. That is a tone with a second one K times as high and K times as weak: at 2 an octave, at 1.5 a fifth. The Keys play either with SHP on outline.
Notes light lines: the circle is the octave, with C from the top on, and a note lights the lines that start in its twelfth of it.

What is proved: a round of the Fibonacci numbers is never longer than 6 times MOD, and that long only at 10, 50, 250 and so on (P. Freyd and K. Brown, 1992). It goes through 0 once, twice or four times (D. D. Wall, 1960, and others).
That the lines n to K times n all touch one curve, an epicycloid, is old too, and L. Cremona drew the heart this way. It holds for any K. Cut the line into K and 1 equal parts, and it touches the curve one part from the end it starts at.
That four zeros make a figure with a mirror line, which J. Yatsko's video wonders about: half a round on, every remainder has turned into what is missing from it to MOD, by an identity of J. D. Cassini. So the figure is its own mirror image, left and right.
What we checked by computer: the rounds at every MOD here against the bound, the first 24 against the published list, and the lines against the curve, the cardioid's and the nephroid's own equations.
Also the other half of the video's question, that one zero makes a figure without a mirror line: so it is at every MOD up to 150, and we know of no proof.
What is only ours: LIFT, the tower, is our own addition and stands for nothing in the arithmetic but the order. So are the notes.

Sources: the figures are those of [pisano](https://github.com/0magnet/pisano), after J. Yatsko's video, A New Way to Look at Fibonacci Numbers (https://www.youtube.com/watch?v=o1eLKODSCqw). The On-Line Encyclopedia of Integer Sequences, A001175.
D. D. Wall, Fibonacci series modulo m, American Mathematical Monthly 67 (1960), pages 525 to 532. P. Freyd and K. S. Brown, Periods of Fibonacci sequences mod m (E3410), American Mathematical Monthly 99 (1992), pages 278 and 279.
A. F. Beardon and L. A. Beardon, Circles, chords and epicycloids, The Mathematical Gazette 73 (1989). A. J. Simoson, The trochoid as a tack in a bungee cord, Mathematics Magazine 73 (2000), pages 171 to 184.

### Curlicues

<!-- key: model.curlicue -->
Curlicues — a path of equal steps whose turn grows by the same amount at every step.
The first step goes to the right. TURN is what the turn grows by from one step to the next, as a part of a full turn, and FINE adds thousandths of that. STEPS is how many steps are walked. The picture is always as large as fits.

With a small TURN the path bends more and more, winds up into a tight spiral, and then unwinds again, because a turn of nearly a full one is a small one the other way. So spirals hang together on a string, and seen from afar the string curls up as well.
Halfway, at 0.5, and at other simple fractions, the steps come in small groups that go round, and near them it is the groups that curl. FINE is for the way between: with thousands of steps a hair more is another figure.
At 0.618 with FINE 0.034, the golden ratio, it never settles, and is as crumpled at every size.

The sound: Model Out walks the path to its end and back, across on X and up on Y, 24000 steps a second at the default SPD. With a small TURN that is a tone that sweeps up and down again at every spiral. The Keys play it with SHP on outline.
Notes light steps: a full turn is the octave, C is to the right and D♯ up, and a note lights the steps that go its way.

What is proved: at a TURN of 2 out of L, L steps end a square root of L away from where they began if L is odd, and back there if it is 2, 6, 10 and so on. These are C. F. Gauss's sums.
At a fraction with an odd top and an odd bottom, the path closes after twice the bottom's steps. At one with an even number in it, it repeats and walks off in a straight line.
The curls are made of curls by a rule: the path at TURN is near to a shorter one, at 1 divided by TURN, enlarged and mirrored. M. V. Berry and J. Goldberg took that step over and over, and it leads through the continued fraction of TURN.
What we checked by computer: the ends for every L up to 400, all the fractions with a bottom up to 40, and one step of the rule at three small TURNs.
What is only ours: the notes.

Sources: M. V. Berry and J. Goldberg, Renormalisation of curlicues, Nonlinearity 1 (1988), pages 1 to 26. F. M. Dekking and M. Mendès France, Uniform distribution modulo one: a geometrical viewpoint, Journal für die reine und angewandte Mathematik 329 (1981), pages 143 to 153.

### Globe

<!-- key: model.globe -->
Globe — A wireframe sphere showing lines of latitude and longitude, similar to the graticule on a geographic globe.
Latitude lines are horizontal circles parallel to the equator, longitude lines are great circles passing through the poles.
dim 2 is the circle, the sphere one dimension down, with the graticule as the plane's polar grid.

### Torus

<!-- key: model.torus -->
Torus — A doughnut-shaped surface of revolution generated by revolving a circle (radius r) around an axis at distance R from the center of the circle.
dim 2 is the annulus, the band a segment sweeps around a point, with the torus's own grid of rings and spokes.

### Magnetosphere

<!-- key: model.magnetosphere -->
Magnetosphere — A visualization of magnetic field lines surrounding a dipole, similar to Earth's magnetosphere that shields the planet from solar wind.
It takes the gradient like any model, by height (Z) unless SRC says otherwise. Seen from a pole the default two-color map can look like one color: a many-color map such as magma, on Layers · Colors, shows it plainly.

### Vibrating Shapes

<!-- key: model.vibration -->
Vibrating Shapes — How a plate or a ball bends while it rings. E. Chladni strewed sand on brass plates and bowed them (1787): the sand jumps away from what moves and gathers on the lines that stay still.
form picks a square plate, a round plate or a ball. a and b pick the mode, which is one of the ways it can ring, each with a pitch of its own. MODE under the knobs says which it is.
Nothing moves by itself. phase is where in its swing the shape is: farthest at 0, flat at 90 and farthest the other way at 180, so a fast LFO or the sound on phase makes it ring.
show draws the shape as a net, the still lines alone, or both. twin adds the mode's twin, which sounds the same pitch and has its lines elsewhere.
With foll on, the loudest note chooses the mode whose pitch is nearest to it, counted from C1 as the lowest, and bends the shape as strongly as it sounds. In silence it lies flat.
The round plate is worked out for a free edge (A. Leissa, Vibration of Plates, NASA SP-160, 1969), and the ball's shapes are the spherical harmonics.
The square plate is the usual near enough formula (P. Bourke, Chladni plate interference surfaces), for a true one has no short formula.

### STL File

<!-- key: model.stlfile -->
STL File — Load a stereolithograph (.stl, binary or ASCII) from disk with the load switch under the monitor and it renders as a rotating wireframe.
Very large files are decimated to fit the 16-bit index pipeline.

### Lü Attractor

<!-- key: model.lu -->
Lü Attractor — Discovered by Jinhu Lü and Guanrong Chen (2002), the third member of the Lorenz–Chen–Lü family;
it forms a bridge between the Lorenz and Chen systems and produces a two-scroll butterfly.

```text
dx/dt = a(y − x)
dy/dt = cy − xz
dz/dt = xy − bz
```

### Newton–Leipnik Attractor

<!-- key: model.newtonleipnik -->
Newton–Leipnik Attractor — Arises from a rigid-body rotation model with a linear feedback torque; it has two coexisting scroll-shaped attractors.

```text
dx/dt = −ax + y + 10yz
dy/dt = −x − 0.4y + 5xz
dz/dt = bz − 5xy
```

### Arneodo Attractor

<!-- key: model.arneodo -->
Arneodo Attractor — Arneodo, Coullet and Tresser (1981): a third-order jerk equation, x‴ = −ax − bx′ − x″ + dx³, written as three first-order equations.
A spiral attractor whose loops fold back on themselves through the cubic term.

```text
dx/dt = y
dy/dt = z
dz/dt = −ax − by − z + dx³
```

### Chen–Lee Attractor

<!-- key: model.chenlee -->
Chen–Lee Attractor — Chen and Lee (2004): the Euler equations of a rigid body in rotation, with linear feedback added to each axis.
A two-wing attractor whose wings stand on the z axis.

```text
dx/dt = ax − yz
dy/dt = by + xz
dz/dt = cz + xy/d
```

### Dequan Li Attractor

<!-- key: model.dequanli -->
Dequan Li Attractor — Li (2008): a three-scroll attractor, the scrolls joined through the z axis.
Stiff: its default step is small, and larger steps of dt make the trajectory leave the attractor.

```text
dx/dt = a(y − x) + cxz
dy/dt = ex + fy − xz
dz/dt = bz + xy − dx²
```

### Three-Scroll Attractor

<!-- key: model.threescroll -->
Three-Scroll Attractor — the three-scroll unified chaotic system (TSUCS): the Dequan Li system without the x term in dy/dt, which opens its three scrolls wider.

```text
dx/dt = a(y − x) + cxz
dy/dt = ey − xz
dz/dt = bz + xy − dx²
```

### Wang–Sun Attractor

<!-- key: model.wangsun -->
Wang–Sun Attractor — Wang and Sun (2010): a four-wing attractor, the trajectory passing between four lobes arranged around the z axis rather than the usual two.

```text
dx/dt = ax + cyz
dy/dt = bx + dy − xz
dz/dt = ez + fxy
```

### Lorenz Mod 2 Attractor

<!-- key: model.lorenzmod2 -->
Lorenz Mod 2 Attractor — the second modified Lorenz system: the quadratic terms of the Lorenz equations rearranged so that the two wings fold into a single rotating body.

```text
dx/dt = −ax + y² − z² + ac
dy/dt = x(y − bz) + d
dz/dt = −z + x(by + z)
```

### Simone Attractor

<!-- key: model.simone -->
Simone Attractor — a point drawn toward s·(sin(ay) + cos(bz), sin(az) + cos(bx), sin(ax) + cos(by)): the trigonometric map of the Simone attractor written as a flow, each coordinate driven by the other two.
From Shashank Tomar's strange attractors.
Chaotic for some (a, b) and periodic for others;
a = 5.40, b = 2.40, where it starts, is chaotic.

```text
dx/dt = s(sin(ay) + cos(bz)) − x
dy/dt = s(sin(az) + cos(bx)) − y
dz/dt = s(sin(ax) + cos(by)) − z
```

### Rucklidge Attractor

<!-- key: model.rucklidge -->
Rucklidge Attractor — A. M. Rucklidge's 1992 model of double convection: a layer of fluid heated from below while a magnetic field or the frame's rotation pushes back.
Two scrolls like Lorenz's, wound more tightly.

```text
dx/dt = −κx + λy − yz
dy/dt = x
dz/dt = −z + y²
```

### Genesio–Tesi Attractor

<!-- key: model.genesiotesi -->
Genesio–Tesi Attractor — from Genesio and Tesi's 1992 study in control theory of when a feedback system stops oscillating regularly and turns chaotic.
A jerk system: the third derivative of x set by x and its first two derivatives, with one square.

```text
dx/dt = y
dy/dt = z
dz/dt = −cx − by − az + x²
```

### Shimizu–Morioka Attractor

<!-- key: model.shimizumorioka -->
Shimizu–Morioka Attractor — Shimizu and Morioka's 1980 system, a relative of Lorenz's in which the butterfly's wings meet in a lip, a fold where the orbit hesitates before choosing a side.

```text
dx/dt = y
dy/dt = x − λy − xz
dz/dt = −αz + x²
```

### Rikitake Dynamo

<!-- key: model.rikitake -->
Rikitake Dynamo — T. Rikitake's 1958 model of the Earth's magnetic field: two disk dynamos, each feeding the other's coil.
x and y are their currents, and they reverse sign at irregular times, as the geomagnetic field has reversed through geological time.

```text
dx/dt = −μx + zy
dy/dt = −μy + (z − a)x
dz/dt = 1 − xy
```

### Moore–Spiegel Attractor

<!-- key: model.moorespiegel -->
Moore–Spiegel Attractor — Moore and Spiegel's 1966 model of a parcel of gas in a star's atmosphere, rising and sinking through convection while it radiates heat away; T and R set the thermal and the buoyant forces.

```text
dx/dt = y
dy/dt = z
dz/dt = −z − (T − R + Rx²)y − Tx
```

### Bouali Attractor

<!-- key: model.bouali -->
Bouali Attractor — Safieddine Bouali's 2012 strange attractor with a stretched loop: a scroll with one long excursion out and back.

```text
dx/dt = x(a − y) + αz
dy/dt = −y(b − x²)
dz/dt = −x(c − sz) − βz
```

### Lorenz-84

<!-- key: model.lorenz84 -->
Lorenz-84 — Edward Lorenz's 1984 model of the atmosphere's general circulation: x is the westerly jet, y and z the eddies that carry heat poleward, F the pole-to-equator heating and G its seasonal part.
The same Lorenz, twenty years on, with weather as a whole rather than one convecting cell.

```text
dx/dt = −y² − z² − ax + aF
dy/dt = xy − bxz − y + G
dz/dt = bxy + xz − z
```

### Finance System

<!-- key: model.finance -->
Finance System — Ma and Chen's 2001 model of an economy: x the interest rate, y the demand for investment, z the price index, a the saving, b the cost of investment and c the elasticity of demand.
An economy can be chaotic without any shock from outside.

```text
dx/dt = z + (y − a)x
dy/dt = 1 − by − x²
dz/dt = −x − cz
```

### Hindmarsh–Rose Neuron

<!-- key: model.hindmarshrose -->
Hindmarsh–Rose Neuron — Hindmarsh and Rose's 1984 model of a nerve cell: x the membrane voltage, y a fast recovery current, z a slow adaptation current, I the current injected.
It fires in bursts of spikes, and at I = 3.25 how many spikes a burst has is chaotic.
The slow current is slow: give it a long trail.

```text
dx/dt = y − x³ + 3x² − z + I
dy/dt = 1 − 5x² − y
dz/dt = r(s(x + 1.6) − z)
```

### Wei (no equilibrium)

<!-- key: model.wei -->
Wei (no equilibrium) — Zhouchao Wei's 2011 system, chaotic though it has no equilibrium at all: no fixed point for the orbit to circle or be thrown from, which was long assumed to be what chaos needs.
An attractor like this is hidden: it cannot be found by starting near a fixed point, because there is none.

```text
dx/dt = −y
dy/dt = x + z
dz/dt = 2y² + xz − a
```

### Sprott Jerk

<!-- key: model.sprottjerk -->
Sprott Jerk — J. C. Sprott's 1997 simplest dissipative chaotic flow: x‴ = −A x″ + x′² − x, one parameter and one quadratic term.
Chaotic in a narrow window of A around 2.017, from a small basin: a start outside it escapes, and the rack starts it again.

```text
dx/dt = y
dy/dt = z
dz/dt = −Az + y² − x
```

### Duffing Oscillator

<!-- key: model.duffing -->
Duffing Oscillator — Georg Duffing's 1918 oscillator with a cubic spring, driven by a periodic force: x″ + δx′ + αx + βx³ = γ cos ωt.
With α < 0 and β > 0 it is a ball in two wells, the steel beam between two magnets of Moon and Holmes (1979), and at δ = 0.3, γ = 0.5, ω = 1.2 the forcing throws it from well to well with no pattern.
The forcing phase θ = ωt is an angle, so the state (x, x′, θ) lives in a solid torus, and that is how it is drawn: around a ring of radius 4, at distance x from it, with height x′ and θ the way round.
The plane through the ring's axis at θ = 0 is the textbook picture, the stroboscopic map: one point per forcing period, and the Poincaré Section model, run after this one, draws exactly that on its defaults: a folded fractal set.
Model Out plays the oscillator, not the ring: its X, Y and Z are the displacement x, the velocity x′ and the drive cos θ.

```text
dx/dt = y
dy/dt = −δ·y − α·x − β·x³ + γ·cos θ
dθ/dt = ω
```


### Sprott A (Nosé–Hoover oscillator)

<!-- key: model.sprotta -->
Sprott A (Nosé–Hoover oscillator) — the first of J. C. Sprott's 1994 systems and the only conservative one: rather than settling onto a strange attractor it fills a chaotic sea.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = 1 − y²
```

### Rössler Hyperchaos (1979)

<!-- key: model.hyperrossler -->
Rössler Hyperchaos (1979) — Otto Rössler's 4-dimensional extension of his attractor, with two positive Lyapunov exponents (hyperchaos).
A hidden fourth coordinate w feeds back into y;
the plot is the (x,y,z) projection.

```text
dx/dt = −y − z
dy/dt = x + ay + w
dz/dt = b + xz
dw/dt = −cz + dw
```

### Malasoma Attractor

<!-- key: model.malasoma -->
Malasoma Attractor — J.-M. Malasoma's answer, in 2000, to what the simplest jerk equation is that looks the same turned inside out.
Its two mirrored bands share one middle and barely part.
It is chaotic only in a narrow range of a, from 2.028 to 2.084.

```text
dx/dt = y
dy/dt = z
dz/dt = −az + xy² − x
```

### WINDMI

<!-- key: model.windmi -->
WINDMI — The solar wind blows on the Earth's magnetic field, which stores its energy and lets it go in substorms.
W. Horton, R. S. Weigel and J. C. Sprott boiled their model of it down to this jerk equation in 2001: a slow climb, and an exponential that cuts it off.

```text
dx/dt = y
dy/dt = z
dz/dt = −az − y + b − eˣ
```

### Absolute Jerk

<!-- key: model.circuitabs -->
Absolute Jerk — The simplest of the chaotic jerk equations with a corner in place of a curve, from S. J. Linz and J. C. Sprott, 1999.
The only bend in it is |x|, which two diodes make in a circuit.

```text
dx/dt = y
dy/dt = z
dz/dt = −az − y − |x| + b
```

### Ramp Jerk

<!-- key: model.circuitmax -->
Ramp Jerk — One of the chaotic circuits J. C. Sprott found in 2000.
Its bend is a ramp: nothing while x is below zero, and a straight slope above it, as one diode does it.

```text
dx/dt = y
dy/dt = z
dz/dt = −az − y − b(x + |x|) + 1
```

### Square Jerk

<!-- key: model.circuitsquare -->
Square Jerk — Another of Sprott's circuits of 2000, with a square for its bend.
The band goes round once and folds over itself where the curve turns back.

```text
dx/dt = y
dy/dt = z
dz/dt = −az − y + b(x² − 1)
```

### Sign Jerk

<!-- key: model.circuitsignminus -->
Sign Jerk — Another of Sprott's circuits of 2000, whose bend is no more than the sign of x, as a comparator gives it.
The path winds out of one spiral, is caught by the other and winds out of that.
The sign is a steep tanh here, not the paper's jump, so that a fixed step can follow it.

```text
dx/dt = y
dy/dt = z
dz/dt = −az − y − bx + c tanh(100x)
```

### Tanh Jerk

<!-- key: model.circuittanh -->
Tanh Jerk — Another of Sprott's circuits of 2000, with a tanh for its bend, the curve of an amplifier driven too far.
Two wells lie in one broad band.

```text
dx/dt = y
dy/dt = z
dz/dt = −az − y − b(x − c tanh(x))
```

### Sine Jerk

<!-- key: model.circuitsine -->
Sine Jerk — One of the chaotic circuits J. C. Sprott found in 2000, a jerk equation whose only bend is a sine.
The sine repeats, so the path can wander from one of its wells to the next.

```text
dx/dt = y
dy/dt = z
dz/dt = −az − y + b sin x
```

### Diode Jerk

<!-- key: model.diodejerk -->
Diode Jerk — J. C. Sprott, 2011.
One ordinary diode makes the bend in this circuit, and its exponential law is the only one in the equations that isn't a straight line. b is the voltage over which the diode's current grows by e.

```text
dx/dt = y
dy/dt = z
dz/dt = −z − x − a exp(y/b − 20.72)
```

### Sprott HJ2

<!-- key: model.hj2 -->
Sprott HJ2 — From C. Li, J. C. Sprott and H. Xing's 2016 search for jerk systems with a number of points of rest that a switch decides.
Only the sign of x is in it, so x pushes the path one way or the other and never harder.
The sign is a steep tanh here, not the paper's jump, so that a fixed step can follow it.

```text
dx/dt = y
dy/dt = z
dz/dt = −a tanh(100x) − y − bz − c
```

### Sprott HJ3

<!-- key: model.hj3 -->
Sprott HJ3 — Another of Li, Sprott and Xing's jerk systems of 2016, with the corner of |y| in its first line and no other bend.

```text
dx/dt = |y| − a
dy/dt = z
dz/dt = x − y − bz
```

### Sprott HJ4

<!-- key: model.hj4 -->
Sprott HJ4 — Another of Li, Sprott and Xing's jerk systems of 2016. x is driven only by the sign of y, and the path falls into small loops at the foot of one large one.
The sign is a steep tanh here, not the paper's jump.

```text
dx/dt = tanh(100y)
dy/dt = z
dz/dt = −ay − x − bxy − xz
```

### Sprott HJ5

<!-- key: model.hj5 -->
Sprott HJ5 — Another of Li, Sprott and Xing's jerk systems of 2016, with two corners, |x| and |y|, and straight lines between them.

```text
dx/dt = |y| − a
dy/dt = z
dz/dt = |x| − y − bz − c
```

### Sprott HJ6

<!-- key: model.hj6 -->
Sprott HJ6 — Another of Li, Sprott and Xing's jerk systems of 2016, with the corner of |y| and the sign of x.
The sign is a steep tanh here, not the paper's jump.

```text
dx/dt = |y| − a
dy/dt = z
dz/dt = b tanh(100x) − y − cz − d
```

### Sprott HJ7

<!-- key: model.hj7 -->
Sprott HJ7 — Another of Li, Sprott and Xing's jerk systems of 2016.
Its loops hang below one another from a small ring.
The sign of y is a steep tanh here, not the paper's jump.

```text
dx/dt = tanh(100y)
dy/dt = z
dz/dt = −z + ay² − z² − b|x| + c
```

### Sprott HJ8

<!-- key: model.hj8 -->
Sprott HJ8 — From C. Li, J. C. Sprott and H. Xing's 2016 search for jerk systems that know of x only its sign.
The path is sent back and forth by two switches rather than pulled by a force.
The switches are steep tanh curves here, not the paper's jumps, so that a fixed step can follow them.

```text
dx/dt = tanh 100y
dy/dt = z
dz/dt = −by − az² + yz + tanh 100x
```

### Colpitts Oscillator

<!-- key: model.colpitts -->
Colpitts Oscillator — One transistor, one coil and two capacitors: the oscillator in a great many radios, meant to give a clean sine.
G. M. Maggio, O. De Feo and M. P. Kennedy mapped in 1999 where it does not. x and y are the voltages of the capacitors and z the current in the coil; g is the gain of the loop and Q how freely the coil rings.

```text
dx/dt = g(1 − e⁻ʸ + z) / Q(1 − k)
dy/dt = gz / Qk
dz/dt = −Qk(1 − k)(x + y)/g − z/Q
```

### Muthuswamy–Chua Circuit

<!-- key: model.muthuswamychua -->
Muthuswamy–Chua Circuit — The simplest chaotic circuit, built by B. Muthuswamy and L. O. Chua in 2010 of three parts in one loop: a coil, a capacitor and a memristor, whose resistance depends on what has passed through it. x is the voltage, y the current and z the memristor's memory.

```text
dx/dt = y
dy/dt = −(x + β(z² − 1)y) / L
dz/dt = y − αz − yz
```

### Noise Generator

<!-- key: model.pikovskyrabinovich -->
Noise Generator — A tunnel diode in an oscillator like Van der Pol's makes noise by itself.
A. S. Pikovsky and M. I. Rabinovich published it in 1978, one of the first circuits made to be chaotic: slow turns on two sheets, and quick jumps between them.
At the values they print, from an analog computer, these equations settle to a loop, so γ and α here are chaotic ones near them.

```text
dx/dt = y − δz
dy/dt = −x + 2γy + αz + β
dz/dt = (x − z³ + z) / μ
```

### RF SQUID

<!-- key: model.squid -->
RF SQUID — A superconducting ring with one weak spot, the most sensitive meter of magnetic fields there is, here shaken by a radio wave.
J. Hizanidis, N. Lazarides and G. P. Tsironis showed in 2018 that a steady field, dc, switches its chaos on and off. x is the magnetic flux in the ring.
The drive's phase runs round the big ring the figure is wound on, and Model Out plays x itself.

```text
dx/dt = y
dy/dt = −γy − x − β sin 2πx + dc + ac cos ωt
```

### Anishchenko-Astakhov

<!-- key: model.anishchenko -->
Anishchenko-Astakhov — The noise generator that V. S. Anishchenko and V. V. Astakhov built from an amplifier and a rectifier.
The rectifier lets only the positive half of x through, so each swing winds outward until the last equation holds it back.
The equations are as J. Meier's pages print them.

```text
dx/dt = mx + y − xz
dy/dt = −x
dz/dt = −gz + gmax(x,0)x
```

### Cellular Neural Network

<!-- key: model.cellneural -->
Cellular Neural Network — Three cells of a network, each joined to the others, by P. Arena, R. Caponetto, L. Fortuna and D. Porto, 1998.
Each cell's output follows its state between −1 and 1 and stays there beyond.
The equations are as J. Meier's pages print them.

```text
dx/dt = −x + d f(x) − b(f(y) + f(z))
dy/dt = −y − b f(x) + c f(y) − a f(z)
dz/dt = −z − b f(x) + a f(y) + f(z)
f(v) = (|v + 1| − |v − 1|)/2
```

### Wang-Hu-Tian

<!-- key: model.wanghutian -->
Wang-Hu-Tian — Q. Wang, C. Hu, Z. Tian and others, 2023: a jerk circuit with a pair of diodes, the sinh, and a memristor, a resistor that remembers what has flowed through it.
With a at 1.8 or less one loop is left.
The equations are as whydenyscry's collection prints them (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1); the paper, https://doi.org/10.1016/j.rinp.2023.107201, could not be opened here.

```text
dx/dt = ay + b(0.1 + 0.5y²)z
dy/dt = z
dz/dt = x − cy − z − 0.0002682 sinh(4.0485x)
```

### Zhang-Liao

<!-- key: model.zhangliao -->
Zhang-Liao — J. Zhang and X. Liao, 2017: a circuit that fires like a nerve, FitzHugh and Nagumo's, with a memristor in it and a wave of strength f and speed ω driving it.
The memristor conducts as a says while z is between −1 and 1, and as b says beyond. From most starts it only swings along with the wave. It starts here where it is chaotic.
The equations are as whydenyscry's collection prints them (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1); the paper, https://doi.org/10.1016/j.aeue.2017.03.003, was not free to read.

```text
dx/dt = y − x·g(z) + f cos ωt,  g = a for |z| < 1, else b
dy/dt = −c(x + y)
dz/dt = x
```

### Kountchou-Louodop

<!-- key: model.kountchou -->
Kountchou-Louodop — M. Kountchou, P. Louodop, S. Bowong, H. Fotsin and J. Kurths, 2016: a circuit with a memristor, driven by a wave of speed ω.
The equations come from whydenyscry's collection (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1), whose page and program differ in the second line. These are the program's, which draw the picture on that page.
Which of the two the paper has, https://doi.org/10.1142/s0218127416500930, could not be checked: it was not free to read.

```text
dx/dt = cos ωt + ay(1 + z² − z⁴)
dy/dt = x − y + cos ωt
dz/dt = −cy
```

### Liu Xing-Yun Attractor

<!-- key: model.xingyun -->
Liu Xing-Yun Attractor — A flow of 2009 with cubic terms in all three of its lines, and the same turned inside out.
Its path winds round one wing, then the other, and fast.

```text
dx/dt = a(y − x) + yz²
dy/dt = b(x + y) − xz²
dz/dt = −cz + dy + xyz
```

### Casas-García M1

<!-- key: model.m1 -->
Casas-García M1 — The first of ten flows that K. Casas-García and others found by trying random numbers and published in 2016.
A stable point of rest lies outside the figure, and a path that starts near it never gets here.

```text
dx/dt = xy − ay − bz − x − xz + y²
dy/dt = x² + cx + y − dz − yz
dz/dt = y² + ky − gx − z
```

### Casas-García M2

<!-- key: model.m2 -->
Casas-García M2 — Another of Casas-García's ten flows of 2016.
The loops grow in one sheet, which is folded over along an edge.

```text
dx/dt = az − x − xy − x²
dy/dt = −x² − xy − bx − y² + yz − cy + z²
dz/dt = x² − dx − y² + kz
```

### Casas-García M3

<!-- key: model.m3 -->
Casas-García M3 — Another of Casas-García's ten flows of 2016.
One wide loop, and a smaller one at its corner.

```text
dx/dt = ay − bx + cz − xz + y² − z²
dy/dt = dx − ky + gz
dz/dt = −y² − 50y − 55x
```

### Casas-García M4

<!-- key: model.m4 -->
Casas-García M4 — Another of Casas-García's ten flows of 2016.
Its bands go round one after the other with gaps between them.

```text
dx/dt = ay − bx + cz
dy/dt = xz − dy − z − kx + yz − x²
dz/dt = gz − y − hx − xy
```

### Casas-García M6

<!-- key: model.m6 -->
Casas-García M6 — Another of Casas-García's ten flows of 2016, a long flat drop with a hole near its thick end.

```text
dx/dt = ay − bz
dy/dt = cz − dx + xz
dz/dt = −y² + x + xz
```

### Casas-García M7

<!-- key: model.m7 -->
Casas-García M7 — One of a set of chaotic flows that K. Casas-García and others published in 2016.
A big lopsided wing folds back through a small one.

```text
dx/dt = x² + x − ay − z − yz
dy/dt = bx − z − xz + yz + x² + z²
dz/dt = z − cx + xy
```

### Casas-García M8

<!-- key: model.m8 -->
Casas-García M8 — Another of Casas-García's ten flows of 2016.
Two flat bands turn round one opening.

```text
dx/dt = x + ay + z + yz − y²
dy/dt = bx − y − cz − xz − x²
dz/dt = y² + dy + kx − gz
```

### Casas-García M9

<!-- key: model.m9 -->
Casas-García M9 — Another of Casas-García's ten flows of 2016 and the fastest of them.
Everything here is ten times the size and the speed of the others.

```text
dx/dt = −ax − by − z − yz − y²
dy/dt = cz − dx
dz/dt = yz − ky
```

### Casas-García M10

<!-- key: model.m10 -->
Casas-García M10 — Another of Casas-García's ten flows of 2016 and the calmest of them, one flat sheet like a leaf.

```text
dx/dt = z − ay − bx − xy + yz + z²
dy/dt = −z
dz/dt = cy − dx + xz − x² + y²
```

### Casas-García M5

<!-- key: model.m5 -->
Casas-García M5 — E. Casas-García and others, 2016, the fifth of their ten.
Only starts close to its middle come to it: from most others the path comes to rest at a point, so RESET starts it close in.
The equations are as J. Meier's pages print them.

```text
dx/dt = z + xy
dy/dt = yz − z − xz − ax − x² − z²
dz/dt = −x² − xy + by − cz + yz
```

### Sprott SL1

<!-- key: model.sl1 -->
Sprott SL1 — From C. Li and J. C. Sprott's 2014 search for chaotic flows with one linear term and no more.
With all the rest squares and products, making the figure larger only makes it run faster.

```text
dx/dt = −x + ay² − xy
dy/dt = xz
dz/dt = z² − xy
```

### Sprott SL2

<!-- key: model.sl2 -->
Sprott SL2 — Another of Li and Sprott's flows with one linear term.
The path winds inward in a wide disc and is thrown out again.

```text
dx/dt = −ax + xy
dy/dt = z² + xz
dz/dt = y² − yz
```

### Sprott SL3

<!-- key: model.sl3 -->
Sprott SL3 — Another of Li and Sprott's flows with one linear term.
One long loop runs round a tangle of small ones.

```text
dx/dt = x + ay² − z²
dy/dt = x² − y²
dz/dt = xz
```

### Sprott SL4

<!-- key: model.sl4 -->
Sprott SL4 — Another of Li and Sprott's flows with one linear term.
Its loops lie beside one another like the leaves of a book.

```text
dx/dt = −x + y² + xz
dy/dt = xz
dz/dt = −axy + yz
```

### Sprott SL5

<!-- key: model.sl5 -->
Sprott SL5 — Another of Li and Sprott's flows with one linear term, a wide funnel that a few stray loops leave.

```text
dx/dt = −x + z²
dy/dt = z² − axz
dz/dt = xy − yz
```

### Sprott SL6

<!-- key: model.sl6 -->
Sprott SL6 — Another of Li and Sprott's flows with one linear term.
Its strands cross from side to side one above the other like the rungs of a ladder.

```text
dx/dt = y − z²
dy/dt = −axz
dz/dt = x² − yz
```

### Sprott SL7

<!-- key: model.sl7 -->
Sprott SL7 — Another of Li and Sprott's flows with one linear term, and an upright disc with a second small one before it.

```text
dx/dt = −y − yz
dy/dt = x² + axz
dz/dt = z² + yz
```

### Sprott SL8

<!-- key: model.sl8 -->
Sprott SL8 — Another of Li and Sprott's flows with one linear term, a ring that is twisted once, and weakly chaotic.

```text
dx/dt = y − y²
dy/dt = az² + xy
dz/dt = −x² − xy
```

### Sprott SL9

<!-- key: model.sl9 -->
Sprott SL9 — Another of Li and Sprott's flows with one linear term, a bent band, broad on one side and drawn thin on the other.

```text
dx/dt = y
dy/dt = ay² − xz
dz/dt = x² + xy − xz
```

### Sprott SL10

<!-- key: model.sl10 -->
Sprott SL10 — Another of Li and Sprott's flows with one linear term, and a weakly chaotic one.

```text
dx/dt = y + axz
dy/dt = xy − xz
dz/dt = x² + bxy
```

### Sprott SL11

<!-- key: model.sl11 -->
Sprott SL11 — Another of Li and Sprott's flows with one linear term, a shell of close arcs.

```text
dx/dt = y + y² − ayz
dy/dt = −z² + yz
dz/dt = xy
```

### Sprott SL12

<!-- key: model.sl12 -->
Sprott SL12 — Another of Li and Sprott's flows with one linear term and the weakest chaos of them.
A wide spiral winds down into a small tube beside it.

```text
dx/dt = −y + x² − y²
dy/dt = −xz
dz/dt = ax² + xy
```

### Tigan

<!-- key: model.tigan -->
Tigan — The Tigan system, or T system, which G. Tigan made from Lorenz's by leaving one term out, and studied with D. Opris in 2008.
It has the two wings, and a wide seam where they cross.

```text
dx/dt = a(y − x)
dy/dt = (c − a)x − axz
dz/dt = −bz + xy
```

### Liu

<!-- key: model.liu -->
Liu — A flow of 2004 by C. Liu, T. Liu, L. Liu and K. Liu, in which the square of x stands where Lorenz has the product of x and y.
Two tall wings share one foot.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x)
dy/dt = bx − kxz
dz/dt = −cz + hx²
```

### Zhou-Chen

<!-- key: model.zhouchen -->
Zhou-Chen — A flow of 2004 by T. Zhou and G. Chen, whose attractor lies in three layers, one over the other.
The equations are as J. Meier's pages print them.

```text
dx/dt = ax + by + yz
dy/dt = cy − xz + dyz
dz/dt = kz − xy
```

### Arneodo-Coullet-Tresser

<!-- key: model.act -->
Arneodo-Coullet-Tresser — A flow of 1981 by A. Arneodo, P. Coullet and C. Tresser, a possible way for turbulence to begin.
Its two wings are long and narrow, and one is often far taller than the other.
The equations are as J. Meier's pages print them.

```text
dx/dt = a(x − y)
dy/dt = −4ay + xz + mx³
dz/dt = −daz + xy + bz²
```

### Yu-Wang

<!-- key: model.yuwang -->
Yu-Wang — F. Yu and C. Wang put an exponential of x times y into Lorenz's last equation in 2012.
The path is thrown high whenever x and y grow together, so the figure is very tall and thin.

```text
dx/dt = a(y − x)
dy/dt = bx − cxz
dz/dt = exp(xy) − dz
```

### Yu-Wang Cosh

<!-- key: model.yuwang2 -->
Yu-Wang Cosh — Yu and Wang's second system, of 2013, with a hyperbolic cosine where the first has the exponential.

```text
dx/dt = a(y − x)
dy/dt = bx − cxz
dz/dt = cosh(xy) − dz
```

### Thin Butterfly

<!-- key: model.thinbutterfly -->
Thin Butterfly — A butterfly with one constant and one damping, by C. Li and J. C. Sprott, 2013.
For some settings of its two knobs, points of rest and small loops lie beside the butterfly, and where the path starts decides which of them it finds.

```text
dx/dt = y + yz
dy/dt = −xz + yz
dz/dt = −az − xy + b
```

### Four Wings

<!-- key: model.fourwings -->
Four Wings — Four wings from four products, by C. Li, I. Pehlivan, J. C. Sprott and A. Akgul, 2015.
Two of the wings are large and two are small, which are built another way.

```text
dx/dt = ax + y + yz
dy/dt = −xz + yz
dz/dt = −z − mxy + b
```

### Qi-Chen

<!-- key: model.qichen -->
Qi-Chen — G. Qi, G. Chen, S. Du, Z. Chen and Z. Yuan, 2005: close to the Lorenz equations, with the product yz added to the first.
Its paths part faster than those of most flows here.
The equations are as J. Meier's pages print them. The same authors' four-wing system of 2008 has the same terms with other constants, so it isn't a model of its own here.

```text
dx/dt = a(y − x) + yz
dy/dt = cx + y − xz
dz/dt = xy − bz
```

### Lü-Chen-Cheng

<!-- key: model.luchen -->
Lü-Chen-Cheng — J. Lü, G. Chen and D. Cheng, 2004. It holds two attractors at the same time, and the start decides which one you see.
C is the push along x: at 0 the figure is alike on both sides. J. Meier's pages and the dysts library print the same equations.

```text
dx/dt = −(ab/(a + b))x − yz + c
dy/dt = ay + xz
dz/dt = bz + xy
```

### Dong Four-Wing

<!-- key: model.dongwings -->
Dong Four-Wing — E. Dong, Z. Chen, Z. Chen and Z. Yuan, 2009. Four wings round the middle, and a path that goes from any to its neighbors.
K tips the figure over: at 0 its four wings are alike. The equations are as J. Meier's pages print them.

```text
dx/dt = ax − byz
dy/dt = −cy + xz
dz/dt = kx − dz + xy
```

### Wang Four-Wing

<!-- key: model.wangwings -->
Wang Four-Wing — L. Wang, 2009. It is only just chaotic: a little off a = 0.977 it closes into a loop, and near a = 1.05 it is wilder.
The equations are as J. Meier's pages print them.

```text
dx/dt = a(x − y) − yz
dy/dt = −by + xz
dz/dt = −cz + dx + xy
```

### Sundarapandian

<!-- key: model.sundarapandian -->
Sundarapandian — V. Sundarapandian, 2013: Lorenz's three lines with a product more in the first, y growing by itself, and the square of x in the last.
Two tall wings, whose paths part more than five times as fast as Lorenz's.
Below a = 19 the path closes into a loop.
Source: Journal of Engineering Science and Technology Review 6(4) (2013), pages 45 to 52, https://doi.org/10.25103/jestr.064.06.

```text
dx/dt = a(y − x) + yz
dy/dt = bx + cy − xz
dz/dt = −dz + x²
```

### Vaidyanathan Cosh

<!-- key: model.vaidyanathancosh -->
Vaidyanathan Cosh — S. Vaidyanathan, 2013: Yu and Wang's flow with cosh, and a product more in its first line.
The cosh of xy is small for long and then enormous, so z leaps up to more than a hundred while x and y stay small. The rack counts z in tens, or the figure would be a needle, and that changes nothing else.
Source: Journal of Engineering Science and Technology Review 6(4) (2013), pages 53 to 65, https://doi.org/10.25103/jestr.064.07.

```text
dx/dt = a(y − x) + 10yz
dy/dt = bx − 10cxz
dz/dt = −dz + cosh(xy)/10
```

### Li-Ou

<!-- key: model.liou -->
Li-Ou — X. Li and Q. Ou, 2010: a flow like Lorenz's whose y grows by itself. d and h say how much of the last line is the square of x and how much the product xy.
It opens with h at 0. Below a = 9 and above c = 6.5 the path closes into a loop.
The equations are as whydenyscry's collection prints them (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1); the paper, https://doi.org/10.1007/s11071-010-9887-z, was not free to read.

```text
dx/dt = a(y − x)
dy/dt = cy − xz
dz/dt = −bz + dx² + hxy
```

### Elhadj-Sprott Flow

<!-- key: model.elhadjsprottflow -->
Elhadj-Sprott Flow — Z. Elhadj and J. C. Sprott's example, 2012, of chaos in which no path can leave a point of rest and come back to one: z falls no faster than c.
Two slanted rings, one up and one down, that cross in the middle. With b or c at either end the path closes into a loop.
Source: Applied Mathematics and Mechanics 33 (2012), pages 371 to 374, https://sprott.physics.wisc.edu/pubs/paper357.pdf.

```text
dx/dt = a(y − x)
dy/dt = −ax − byz
dz/dt = −c + y²
```

### Pehlivan

<!-- key: model.pehlivan -->
Pehlivan — I. Pehlivan, 2011, who named it four-scroll stellate: four scrolls that make a star.
Its terms are those of Newton-Leipnik and of Qi-Chen, with signs that no change of scale turns into theirs.
The equations are as whydenyscry's collection prints them (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1); the paper, in Optoelectronics and Advanced Materials, was not read.

```text
dx/dt = −ax + y + yz
dy/dt = x − ay + bxz
dz/dt = cz − bxy
```

### Akgul-Hussain-Pehlivan

<!-- key: model.akgul -->
Akgul-Hussain-Pehlivan — A. Akgul, S. Hussain and I. Pehlivan, 2016: the flow of Arneodo, Coullet and Tresser with x³y where that has xy.
It stands on its foot at z = 0 and flings itself up.
The equations are those of the program in whydenyscry's collection (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1). Its page prints the last line's first sign the other way, and that flow isn't chaotic. The paper, https://doi.org/10.1016/j.ijleo.2016.05.010, was not free to read.

```text
dx/dt = a(x − y)
dy/dt = −4ay + xz + cx³
dz/dt = −adz + x³y + bz²
```

### Liu 2009

<!-- key: model.liu2009 -->
Liu 2009 — C. Liu, 2009, five years after the flow called Liu, and another one: a wide wing with a small one folded over it.
From b = 2.9 up and from d = 3.6 down the path closes into a loop.
The equations are as whydenyscry's collection prints them (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1); the paper, https://doi.org/10.1016/j.chaos.2007.04.025, was not free to read.

```text
dx/dt = a(y − x + yz)
dy/dt = by − hxz
dz/dt = cy − dz
```

### Sprott VB5

<!-- key: model.vb5 -->
Sprott VB5 — C. Li and J. C. Sprott listed in 2016 the simplest flows in which one variable, here x, stands alone in one equation only.
A constant added there moves the whole figure along x and changes nothing else.
This one has two scrolls round a common stem.

```text
dx/dt = ayz
dy/dt = 1 − z²
dz/dt = x + yz
```

### Sprott VB6

<!-- key: model.vb6 -->
Sprott VB6 — Another of Li and Sprott's movable flows of 2016, a disc with a fin that stands on its edge.

```text
dx/dt = 1 − yz
dy/dt = az² − yz
dz/dt = x
```

### Sprott VB14

<!-- key: model.vb14 -->
Sprott VB14 — Another of Li and Sprott's movable flows of 2016.
The path climbs in a stack of loose loops and falls back to a small one.

```text
dx/dt = 1 − ayz
dy/dt = z² − z
dz/dt = x − bz
```

### Sprott VB16

<!-- key: model.vb16 -->
Sprott VB16 — Another of Li and Sprott's movable flows of 2016, one band that is folded along a straight edge.

```text
dx/dt = y
dy/dt = −az − yz
dz/dt = x + y² − bz
```

### Sprott VB17

<!-- key: model.vb17 -->
Sprott VB17 — Another of Li and Sprott's movable flows of 2016, a wide shell with a small curl at its top.

```text
dx/dt = yz
dy/dt = az − y − z²
dz/dt = x − bz
```

### Sprott VB18

<!-- key: model.vb18 -->
Sprott VB18 — Another of Li and Sprott's movable flows of 2016.
The path never crosses the plane where y is 0, so the shell stands on a flat foot.

```text
dx/dt = az + y² − 1
dy/dt = byz
dz/dt = −x − z
```

### Sprott VB19

<!-- key: model.vb19 -->
Sprott VB19 — Another of Li and Sprott's movable flows of 2016, a cone from which the path makes a few wide turns now and then.

```text
dx/dt = z² − ay − yz
dy/dt = z
dz/dt = x − bz
```

### Sprott VB20

<!-- key: model.vb20 -->
Sprott VB20 — Another of Li and Sprott's movable flows of 2016.
The path runs round a ring, and on one side of it shakes in a comb of quick loops.

```text
dx/dt = z − 1
dy/dt = az² − byz
dz/dt = y² − x
```

### Sprott VB21

<!-- key: model.vb21 -->
Sprott VB21 — Another of Li and Sprott's movable flows of 2016, a flat spiral with a lip.

```text
dx/dt = ayz − y²
dy/dt = z − by − z²
dz/dt = x
```

### Sprott VB22

<!-- key: model.vb22 -->
Sprott VB22 — Another of Li and Sprott's movable flows of 2016, a ring with one side bent up.

```text
dx/dt = y − ay² − yz
dy/dt = bz² − y
dz/dt = x
```

### Sprott VB23

<!-- key: model.vb23 -->
Sprott VB23 — Another of Li and Sprott's movable flows of 2016, a spiral disc under a tall sail.

```text
dx/dt = z² − 1
dy/dt = az² + byz
dz/dt = x − y²
```

### Sprott VB24

<!-- key: model.vb24 -->
Sprott VB24 — The last of Li and Sprott's movable flows of 2016.
The path winds up through a tower of flat loops and comes down outside it.

```text
dx/dt = az² − yz
dy/dt = z² − b
dz/dt = x − z²
```

### Sprott NE3

<!-- key: model.ne3 -->
Sprott NE3 — A flow with no equilibrium at all: there is no point where it could rest.
S. Jafari, J. C. Sprott and S. Golpayegani listed seventeen in 2013, and this is the third.
The path goes round a hole, folding once on the way.

```text
dx/dt = y
dy/dt = z
dz/dt = −y + ax² + bxz + c
```

### Sprott NE4

<!-- key: model.ne4 -->
Sprott NE4 — Another of the flows of 2013 without a point of rest.
A long jump out and back ends each time in a knot of small loops.

```text
dx/dt = −ay + b
dy/dt = x + z
dz/dt = xz − cy
```

### Sprott NE5

<!-- key: model.ne5 -->
Sprott NE5 — Another of the flows of 2013 without a point of rest.
It loses nothing, so it is no attractor: started elsewhere it draws another figure.

```text
dx/dt = ay
dy/dt = −bx − z
dz/dt = −y² + z² + c
```

### Sprott NE6

<!-- key: model.ne6 -->
Sprott NE6 — Another of the flows of 2013 without a point of rest, a band that is drawn out long and thin at one end.

```text
dx/dt = y
dy/dt = z
dz/dt = −y − xz − yz − a
```

### Sprott NE7

<!-- key: model.ne7 -->
Sprott NE7 — Another of the flows of 2013 without a point of rest, a flat fan of loops with one side bent up.

```text
dx/dt = y
dy/dt = −x + z
dz/dt = −ax² + z² + b
```

### Sprott NE8

<!-- key: model.ne8 -->
Sprott NE8 — Another of the flows of 2013 without a point of rest.
It winds about near z = 0 and shoots up in tall narrow loops.

```text
dx/dt = y
dy/dt = −x − yz
dz/dt = xy + ax² − b
```

### Sprott NE9

<!-- key: model.ne9 -->
Sprott NE9 — Another of the flows of 2013 without a point of rest, a tall loop on a wide foot.

```text
dx/dt = y
dy/dt = −x − yz
dz/dt = −xz + ax² − b
```

### Sprott NE10

<!-- key: model.ne10 -->
Sprott NE10 — Another of the flows of 2013 without a point of rest, and the weakest chaos of the ones here: three bands that hardly mix.

```text
dx/dt = z
dy/dt = z − y
dz/dt = −ay − xy + xz + b
```

### Sprott NE11

<!-- key: model.ne11 -->
Sprott NE11 — Another of the flows of 2013 without a point of rest, two bands that cross in one turn.

```text
dx/dt = y
dy/dt = −x + z
dz/dt = z − axy − bxz − c
```

### Sprott NE12

<!-- key: model.ne12 -->
Sprott NE12 — Another of the flows of 2013 without a point of rest, a sheet on two legs.

```text
dx/dt = z
dy/dt = x − y
dz/dt = −ax² + bxy + yz + c
```

### Sprott NE13

<!-- key: model.ne13 -->
Sprott NE13 — Another of the flows of 2013 without a point of rest, a broad band round a three-cornered hole.

```text
dx/dt = −y
dy/dt = x + z
dz/dt = xy + xz + ayz − b
```

### Sprott NE14

<!-- key: model.ne14 -->
Sprott NE14 — Another of the flows of 2013 without a point of rest.
Wide rings run together into a small crooked knot.

```text
dx/dt = y
dy/dt = z
dz/dt = x² − y² + axz + yz + b
```

### Sprott NE15

<!-- key: model.ne15 -->
Sprott NE15 — Another of the flows of 2013 without a point of rest, a flat sheet with a dent in one side.

```text
dx/dt = y
dy/dt = z
dz/dt = x² − y² + xy + axz + b
```

### Sprott NE16

<!-- key: model.ne16 -->
Sprott NE16 — A flow with no equilibrium at all: there is no point where it could rest, and so none beside which a search would find it.
S. Jafari, J. C. Sprott and S. Golpayegani listed seventeen in 2013.
In this one the three lines are the same line with its letters moved round, so the figure is the same from three sides.

```text
dx/dt = −ax − by² + xz + c
dy/dt = −ay − bz² + yx + c
dz/dt = −az − bx² + zy + c
```

### Sprott NE17

<!-- key: model.ne17 -->
Sprott NE17 — The last of the seventeen flows of 2013 without an equilibrium, and like the one before it the same from three sides.

```text
dx/dt = −y − z² + axy + b
dy/dt = −z − x² + ayz + b
dz/dt = −x − y² + azx + b
```

### Sprott SE1

<!-- key: model.se1 -->
Sprott SE1 — A chaotic flow whose one equilibrium is stable: started near it, it comes to rest there, and started here, never.
M. Molaie, S. Jafari, J. C. Sprott and S. Golpayegani found twenty-three of them in 2013.
Such an attractor is called hidden.

```text
dx/dt = y
dy/dt = z
dz/dt = −x − ay − bz + z² − cxy
```

### Sprott SE2

<!-- key: model.se2 -->
Sprott SE2 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a round band with a sharp edge.

```text
dx/dt = y
dy/dt = z
dz/dt = −ax − y − bz − cz² − xz − yz
```

### Sprott SE3

<!-- key: model.se3 -->
Sprott SE3 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere.
Its band is twisted once.

```text
dx/dt = y
dy/dt = z
dz/dt = −ax − y − bz + y² + xy
```

### Sprott SE4

<!-- key: model.se4 -->
Sprott SE4 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a twisted band with one broad side.

```text
dx/dt = y
dy/dt = z
dz/dt = −x − az + y² + bxy − c
```

### Sprott SE6

<!-- key: model.se6 -->
Sprott SE6 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere.
It narrows to a strip on one side and opens into a fan on the other.

```text
dx/dt = y
dy/dt = z
dz/dt = −x − az² + xy + bxz − c
```

### Sprott SE8

<!-- key: model.se8 -->
Sprott SE8 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere.
Its two sides are the same, turned about.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = −z − ax² + y² − b
```

### Sprott SE9

<!-- key: model.se9 -->
Sprott SE9 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a weakly chaotic one in two thin bands.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = ax − bz + y² − c
```

### Sprott SE10

<!-- key: model.se10 -->
Sprott SE10 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere.
Spirals grow to more than ten times their size before they are pulled back.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = x − ay − bz + xz − c
```

### Sprott SE11

<!-- key: model.se11 -->
Sprott SE11 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a round hoop bent at one place.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = −y − az + x² + bxz − c
```

### Sprott SE13

<!-- key: model.se13 -->
Sprott SE13 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere.
Two curved ends are joined by two thin straight bundles.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = −az + by² + xy − c
```

### Sprott SE14

<!-- key: model.se14 -->
Sprott SE14 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a sail with one straight edge.

```text
dx/dt = z
dy/dt = x + z
dz/dt = −y − az² + xy + yz − b
```

### Sprott SE15

<!-- key: model.se15 -->
Sprott SE15 — A chaotic flow whose one equilibrium is stable: started near it, it comes to rest there, and started here, never.
M. Molaie, S. Jafari, J. C. Sprott and S. Golpayegani found twenty-three of them in 2013.
Such an attractor is called hidden.

```text
dx/dt = −z
dy/dt = x − z
dz/dt = ay + bx² + xz + yz + c
```

### Sprott SE16

<!-- key: model.se16 -->
Sprott SE16 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a tall three-cornered loop.

```text
dx/dt = −z
dy/dt = −x + z
dz/dt = −ay − bz + x² + xz − yz
```

### Sprott SE17

<!-- key: model.se17 -->
Sprott SE17 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a tall smooth loop.

```text
dx/dt = z
dy/dt = x − y
dz/dt = −ax − bxz + cyz + d
```

### Sprott SE18

<!-- key: model.se18 -->
Sprott SE18 — Another flow whose one equilibrium is stable and whose chaos is elsewhere.
Its loops lie close together at one end and swing out long at the other.

```text
dx/dt = z
dy/dt = −y + z
dz/dt = −ax − bz − y² + cxz + dyz
```

### Sprott SE19

<!-- key: model.se19 -->
Sprott SE19 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere.
Two flat fans stand at a right angle.

```text
dx/dt = z
dy/dt = −y + z
dz/dt = −x − axy + bxz − c
```

### Sprott SE20

<!-- key: model.se20 -->
Sprott SE20 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, and the liveliest of them all, one broad band.

```text
dx/dt = z
dy/dt = −y − z
dz/dt = −ax + by − cy² − z² − yz
```

### Sprott SE21

<!-- key: model.se21 -->
Sprott SE21 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, a long loop with two square corners.

```text
dx/dt = z
dy/dt = −y − z
dz/dt = −ax + y − by² + xz − yz
```

### Sprott SE22

<!-- key: model.se22 -->
Sprott SE22 — Another of the flows of 2013 whose one point of rest is stable and whose chaos is elsewhere, much like the one before it, with other terms.

```text
dx/dt = z
dy/dt = −y − z
dz/dt = −ax − by² + xz − yz − c
```

### Sprott SE23

<!-- key: model.se23 -->
Sprott SE23 — The last of the flows of 2013 whose one point of rest is stable, and a weakly chaotic one.

```text
dx/dt = −z
dy/dt = −y − z
dz/dt = ax − bz² + xy − c
```

### Sprott LE1

<!-- key: model.le1 -->
Sprott LE1 — The first of nine chaotic flows that S. Jafari and J. C. Sprott published in 2013 with a whole line of equilibria: anywhere on the z axis the flow rests.
Everywhere else it is off.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = −x − axy − bxz
```

### Sprott LE2

<!-- key: model.le2 -->
Sprott LE2 — Another of Jafari and Sprott's flows of 2013 with a whole line of equilibria, the z axis.
A band bent into an arch.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = −y − axy − bxz
```

### Sprott LE3

<!-- key: model.le3 -->
Sprott LE3 — Another of Jafari and Sprott's flows of 2013 with a whole line of equilibria, the z axis.
The last line is squares and products only.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = x² − axy − bxz
```

### Sprott LE4

<!-- key: model.le4 -->
Sprott LE4 — Another of Jafari and Sprott's flows of 2013 with a whole line of equilibria, the z axis.
The paper prints the term xy twice.
The second is xz here, which gives the exponent it prints.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = −axy − bxz − yz
```

### Sprott LE8

<!-- key: model.le8 -->
Sprott LE8 — Another of Jafari and Sprott's flows of 2013 with a whole line of equilibria, the y axis.
The paper's signs in the last line are others, and with those the path flies off.
These give the exponent it prints.

```text
dx/dt = z
dy/dt = −x − yz
dz/dt = −ax² − xy + bxz
```

### Sprott LE9

<!-- key: model.le9 -->
Sprott LE9 — The last of Jafari and Sprott's flows of 2013 with a whole line of equilibria, the x axis.
Wide rings close in on a small knot.
The sign of xy here is the one that gives the exponent the paper prints.

```text
dx/dt = z
dy/dt = −ay + xz
dz/dt = z − bz² − xy
```

### Sprott CE2

<!-- key: model.ce2 -->
Sprott CE2 — A flow that could rest anywhere on a curve, here a hyperbola in the plane z = 0.
K. Barati, S. Jafari, J. C. Sprott and V.-T. Pham found four such in 2016.
The path crosses that plane again and again and never on the curve.

```text
dx/dt = −z
dy/dt = z(z² − 1)
dz/dt = x² − y² − a + z(y² − z²)
```

### Sprott CE3

<!-- key: model.ce3 -->
Sprott CE3 — Another of the four flows of 2016 with a curve of equilibria, here two straight lines, y = 1 and y = −1 where z is 0.

```text
dx/dt = az
dy/dt = z(by² + cxz)
dz/dt = y² − 1 − xyz
```

### Sprott CE4

<!-- key: model.ce4 -->
Sprott CE4 — Another of the four flows of 2016 with a curve of equilibria, here a parabola.
A thin upright sheet.

```text
dx/dt = −az
dy/dt = −z³
dz/dt = x² + y + z(z − xy)
```

### Sprott ES2

<!-- key: model.es2 -->
Sprott ES2 — A flow with a whole surface it could rest on, here the plane x = 0.
Every line is multiplied by x, so the path slows as it comes near the plane and cannot pass it.
From S. Jafari, J. C. Sprott, V.-T. Pham, C. Volos and C. Li, 2016.

```text
dx/dt = xy
dy/dt = x(−x + z)
dz/dt = x(ay² − xz)
```

### Sprott ES3

<!-- key: model.es3 -->
Sprott ES3 — Another of the twelve flows of 2016 with a surface of equilibria, here the plane x = 0.
Two sheets of loops stand at an angle.

```text
dx/dt = x(y² + axy)
dy/dt = −xz
dz/dt = x(b + xy)
```

### Sprott ES4

<!-- key: model.es4 -->
Sprott ES4 — Another of the twelve flows of 2016 with a surface of equilibria, here the plane z = 0.
The path keeps above it.

```text
dx/dt = −zy
dy/dt = z(x + z)
dz/dt = z(ay² + xz − b)
```

### Sprott ES5

<!-- key: model.es5 -->
Sprott ES5 — Another of the twelve flows of 2016 with a surface of equilibria, here two crossed planes, x = 0 and y = 0.
The path keeps between them.

```text
dx/dt = −afz
dy/dt = f(b + z² − xy)
dz/dt = f(x² − xy)
f = xy
```

### Sprott ES6

<!-- key: model.es6 -->
Sprott ES6 — Another of the twelve flows of 2016 with a surface of equilibria, here three crossed planes, x = 0, y = 0 and z = 0.
The path keeps in one corner.

```text
dx/dt = f(y + ayz)
dy/dt = f(bz + y² + cz²)
dz/dt = f(x² − y²)
f = xyz
```

### Sprott ES8

<!-- key: model.es8 -->
Sprott ES8 — A flow with a whole surface it could rest on, here a sphere.
Each line is multiplied by how far inside the sphere the path is, so it slows near the surface and cannot pass it.
From S. Jafari, J. C. Sprott, V.-T. Pham, C. Volos and C. Li, 2016.

```text
dx/dt = f(z + y²)
dy/dt = f(−y + ax²)
dz/dt = −fxy
f = 1 − x² − y² − z²
```

### Sprott ES9

<!-- key: model.es9 -->
Sprott ES9 — Another of the twelve flows of 2016 with a surface of equilibria, here an upright round pipe, which the path stays inside of.

```text
dx/dt = f(y² − axy)
dy/dt = fxz
dz/dt = f(1 − by²)
f = 1 − x² − y²
```

### Sprott ES10

<!-- key: model.es10 -->
Sprott ES10 — Another of the twelve flows of 2016 with a surface of equilibria, here a hyperbolic cylinder.
The path keeps between its two halves.

```text
dx/dt = f(a − z²)
dy/dt = fxz
dz/dt = f(y + xz)
f = 1 + x² − y²
```

### Sprott ES11

<!-- key: model.es11 -->
Sprott ES11 — Another of the twelve flows of 2016 with a surface of equilibria, here a bowl standing upside down.
The path keeps above it.

```text
dx/dt = fyz
dy/dt = f(x − xz)
dz/dt = f(x − az²)
f = z + x² + y²
```

### Sprott ES12

<!-- key: model.es12 -->
Sprott ES12 — The last of the twelve flows of 2016 with a surface of equilibria, here a saddle, and the weakest chaos of them.
Now and then the path makes one high loop.

```text
dx/dt = fyz
dy/dt = −afx
dz/dt = f(−z + by² + xz)
f = z + x² − y²
```

### Sprott NHA

<!-- key: model.nha -->
Sprott NHA — A flow whose one equilibrium is neither stable nor not, as far as its straight-line part can say.
Z. Wei, J. C. Sprott and H. Chen listed nine such jerk equations in 2015, and this is their first.

```text
dx/dt = y
dy/dt = z
dz/dt = −ay + bz + x² + cxz
```

### Sprott NHB

<!-- key: model.nhb -->
Sprott NHB — Another of Wei, Sprott and Chen's jerk equations of 2015 with an equilibrium on the edge of being stable, a flat sheet with a notch.

```text
dx/dt = y
dy/dt = z
dz/dt = −y − z − ax² + by² − xz
```

### Sprott NHC

<!-- key: model.nhc -->
Sprott NHC — Another of Wei, Sprott and Chen's jerk equations of 2015 with an equilibrium on the edge of being stable, a sheet folded nearly in half.

```text
dx/dt = y
dy/dt = z
dz/dt = −y + x² − ay² + xz
```

### Sprott NHF

<!-- key: model.nhf -->
Sprott NHF — Another of Wei, Sprott and Chen's jerk equations of 2015 with an equilibrium on the edge of being stable, a flat oval with a hole.

```text
dx/dt = y
dy/dt = z
dz/dt = y + az − x² − bxy − xz
```

### Sprott NHG

<!-- key: model.nhg -->
Sprott NHG — Another of Wei, Sprott and Chen's jerk equations of 2015 with an equilibrium on the edge of being stable.
Two bands lie one in the other.

```text
dx/dt = y
dy/dt = z
dz/dt = −z + x² − y² + axz
```

### Sprott NHH

<!-- key: model.nhh -->
Sprott NHH — Another of Wei, Sprott and Chen's jerk equations of 2015 with an equilibrium on the edge of being stable.
It has no y term by itself, only z.

```text
dx/dt = y
dy/dt = z
dz/dt = az + bx² + cxy − dy² + xz
```

### Sprott NHI

<!-- key: model.nhi -->
Sprott NHI — The last of Wei, Sprott and Chen's jerk equations of 2015 with an equilibrium on the edge of being stable.
No term of its last line is linear.

```text
dx/dt = y
dy/dt = z
dz/dt = ax² + bxy − cy² + xz
```

### Faghani IE5

<!-- key: model.ie5 -->
Faghani IE5 — Z. Faghani, F. Nazarimehr, S. Jafari and J. C. Sprott looked in 2020 for chaotic flows whose equilibrium has three equal eigenvalues, here all of them 0.
This one draws a long, thin blade.

```text
dx/dt = z
dy/dt = z − y
dz/dt = −y + z + ax² − bxy + cxz
```

### Faghani IE7

<!-- key: model.ie7 -->
Faghani IE7 — Another of the flows of 2020 with three equal eigenvalues.
Two rings lie across each other, and the path goes from one to the other.

```text
dx/dt = −z
dy/dt = −x + z
dz/dt = −ax² + by² + cyz
```

### Rössler Prototype 4

<!-- key: model.rossler4 -->
Rössler Prototype 4 — O. E. Rössler is known for one attractor, but he gave four prototypes in 1979, and this is the last.
Its only bend is y², and the path makes one spiral with a fold.

```text
dx/dt = −y − z
dy/dt = x
dz/dt = a(y − y²) − bz
```

### Wang-Chen

<!-- key: model.wangchen -->
Wang-Chen — X. Wang and G. Chen, 2011.
Its one point of rest is stable, so a path that starts near it comes to rest, and yet from other places the path is chaotic.
No look at the point of rest alone would tell.

```text
dx/dt = yz + a
dy/dt = x² − y
dz/dt = 1 − bx
```

### San-Um-Srisuchinwong

<!-- key: model.sanum -->
San-Um-Srisuchinwong — W. San-um and B. Srisuchinwong, 2012.
It is built from a tanh, a product and a corner, with one knob, and gives two wings.

```text
dx/dt = y − x
dy/dt = −z tanh(x)
dz/dt = −a + xy + |y|
```

### Sprott 2020

<!-- key: model.sprottmore -->
Sprott 2020 — From J. C. Sprott's note of 2020, which asks whether more examples of chaos are needed.
One term only ever has the sign of z, so the path turns a sharp corner each time it crosses the plane where z is 0.
The sign is a steep tanh, whose steepness is the knob.

```text
dx/dt = y
dy/dt = −x − y tanh(kz)
dz/dt = y² − exp(−x²)
```

### Circle of Rest

<!-- key: model.circlerest -->
Circle of Rest — T. Gotthans, J. C. Sprott and J. Petržela, 2016.
All its points of rest lie on a circle, so it has endlessly many.
The path goes round without coming to rest on any of them.

```text
dx/dt = z
dy/dt = −z(ay + by² + xz)
dz/dt = x² + y² − 1
```

### Square of Rest

<!-- key: model.squarerest -->
Square of Rest — The second flow of Gotthans, Sprott and Petržela, 2016, whose points of rest make a square.
It has corners where the other has curves, which made it easier to build as a circuit.

```text
dx/dt = z
dy/dt = −z(ay + b|y|) − x|z|
dz/dt = |x| + |y| − 1
```

### Crossed Lines

<!-- key: model.crossedlines -->
Crossed Lines — A flow of J. C. Sprott's of 2015 which runs the same backwards in time when it is seen in a mirror.
So it has an attractor on one side of the plane z = 0 and, on the other, its mirror image, which drives paths away.

```text
dx/dt = −yz
dy/dt = (ax + y + z²)z
dz/dt = x − x³
```

### Kissing Pair

<!-- key: model.kisses -->
Kissing Pair — J. C. Sprott, 2014.
The plane where x is 0 can't be crossed, so there are two attractors, one on each side, which come as close to each other as you like and never touch.
This is the one on the right.

```text
dx/dt = x − xy
dy/dt = z
dz/dt = −y − az + x²
```

### One Point of Rest

<!-- key: model.perpetual -->
One Point of Rest — F. Nazarimehr, S. Jafari, S. M. R. H. Golpayegani and J. C. Sprott, 2017.
It has one point of rest and no perpetual point, which is a place where the acceleration is zero and the speed is not.

```text
dx/dt = y
dy/dt = z
dz/dt = −x − ax²y − x²z
```

### Hidden Symmetry

<!-- key: model.cs4 -->
Hidden Symmetry — C. Li, J. C. Sprott and H. Xing, 2017, a flow made to be doubled.
When x in its last line is replaced by |x| − 3, a second attractor appears that is its mirror image.
Here is the one it starts from.

```text
dx/dt = y² − az²
dy/dt = −z² − by + c
dz/dt = yz + x
```

### Adjustable Dimension

<!-- key: model.abslabyrinth -->
Adjustable Dimension — B. Munmuangsaen, J. C. Sprott and others, 2015.
The knob b sets how much is lost on the way round, and with it the dimension of the attractor, which goes smoothly from 2 at one end to 3 at b = 0, where nothing is lost.

```text
dx/dt = y − bx
dy/dt = yz − x
dz/dt = a − |y|
```

### Chua (Cubic)

<!-- key: model.chuacubic -->
Chua (Cubic) — Chua's circuit with a smooth resistor: its current goes by the cube of the voltage, where Chua's own has two corners.
Studied by A. Huang, L. Pivka, C. W. Wu and M. Franz in 1996. The double scroll comes out all the same. C is how far the resistor feeds the circuit near 0. The equations are as J. Meier's pages print them.

```text
dx/dt = α(y − x³ − cx)
dy/dt = x − y + z
dz/dt = −βy
```

### Chua (Many Scrolls)

<!-- key: model.chuascrolls -->
Chua (Many Scrolls) — Chua's circuit with a resistor of eleven straight pieces, so that the scrolls stand in a row, where Chua's own has two.
From the book of M. E. Yalçın, J. A. K. Suykens and J. Vandewalle, 2005. The path goes along the row by chance. J. Meier's pages and the dysts library print the same equations.

```text
dx/dt = α(y − f(x))
dy/dt = x − y + z
dz/dt = −βy
f(x) = 2x/7 − 3/14·B(1) + 3/7·(B(2.15) − B(3.6) + B(8.2) − B(13))
B(c) = |x + c| − |x − c|
```

### Strizhak-Kawczynski

<!-- key: model.strizhak -->
Strizhak-Kawczynski — a chemical reaction that swings its color to and fro, by P. E. Strizhak and A. L. Kawczynski, 1995.
Big swings, and between them small ones whose number is never sure. Its constants are the paper's, drawn together into four and rounded, with the rest point moved to the middle.
γ is how fast the quick part goes, κ the slow one, μ how strong the swing is and β what feeds it. Chaos has a narrow place here.

```text
dx/dt = γ(y − x³ + 3μx)
dy/dt = −2μx − y − z + β
dz/dt = κ(x − z)
```

### Sundarapandian-Pehlivan

<!-- key: model.sundarapandianpehlivan -->
Sundarapandian-Pehlivan — V. Sundarapandian and I. Pehlivan, 2012: two short straight lines and one with the product xy².
The figure stays within 2 of the middle. It opens at the edge of its chaos, and each knob turns only to the side on which the path stays.
The equations are as whydenyscry's collection prints them (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1); the paper, https://doi.org/10.1016/j.mcm.2011.11.048, was not read.

```text
dx/dt = ay − x
dy/dt = −bx − z
dz/dt = cz + xy² − x
```

### Qiu-Xu-Jiang

<!-- key: model.qiuxujiang -->
Qiu-Xu-Jiang — H. Qiu, X. Xu, Z. Jiang, K. Sun and C. Cao, 2023: Sprott's case A bent until it has points of rest and two halves, each the other turned half about z.
The path passes from one half to the other at times nobody can foretell.
The paper's own a is 0.21. There the chaos here gave way to a loop after a long while, so it opens at 0.23, where it stays.
Source: Scientific Reports 13 (2023), 1893, https://doi.org/10.1038/s41598-023-28509-z.

```text
dx/dt = y − 2xz
dy/dt = −x + b(1 − x²)y − byz
dz/dt = cxy + ax² − d
```

### Sprott-Jafari

<!-- key: model.sprottjafari -->
Sprott-Jafari — J. C. Sprott and S. Jafari's flow, printed in a survey of 2015. Its one point of rest pushes away on every side, and the five paths tried from near it all ran off and never came to the figure.
It is chaotic only in a small place: with a little more a, or a little less b, the path runs away, and with a at 8.88 or less it winds on a ring.
Source: S. Jafari, J. C. Sprott and F. Nazarimehr, The European Physical Journal Special Topics 224 (2015), page 1474, https://sprott.physics.wisc.edu/pubs/paper439.pdf.

```text
dx/dt = y
dy/dt = −x + yz
dz/dt = z + ax² − y² − b
```

### Kingni-Jafari-Simo

<!-- key: model.kingni -->
Kingni-Jafari-Simo — S. T. Kingni, S. Jafari, H. Simo and P. Woafo, 2014. Its only point of rest is stable: a path that starts near it settles there, and one that starts where the rack does stays in chaos.
The equations are as whydenyscry's collection prints them (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1); the paper, https://doi.org/10.1140/epjp/i2014-14076-4, was not free to read.

```text
dx/dt = −z
dy/dt = −x − z
dz/dt = 3x − ay + x² − z² − yz + b
```

### Vaidyanathan-Volos

<!-- key: model.vaidyanathanvolos -->
Vaidyanathan-Volos — S. Vaidyanathan and C. Volos, 2015. It has no point of rest at all, and what it stretches at one time it shrinks at another, so that in the long run it loses nothing.
Its path runs up the middle and comes back round the outside, each time on another side, so that it draws a globe. The chaos is weak.
Source: Archives of Control Sciences 25 (2015), pages 333 to 353, https://doi.org/10.1515/acsc-2015-0022.

```text
dx/dt = ay + xz
dy/dt = −bx + yz
dz/dt = 1 − x² − y²
```

### Neamah-Shukur

<!-- key: model.neamahshukur -->
Neamah-Shukur — A. A. Neamah and A. A. Shukur, 2023, made to scramble pictures: Sprott's case A with cosh and cosines in its last line. In the long run it neither shrinks nor grows.
The paper's own numbers are γ = 0.3 and β = 1, from a start at which its chaos is so faint that it looks like a ring. The other way round, as whydenyscry's collection has them and as it opens here, it is plainly chaotic.
Source: Symmetry 15 (2023), 1511, https://doi.org/10.3390/sym15081511.

```text
dx/dt = y
dy/dt = −x − yz
dz/dt = cosh y − 1 − γ cos x² − β cos y
```

### Sambas-Vaidyanathan-Zhang

<!-- key: model.sambas -->
Sambas-Vaidyanathan-Zhang — A. Sambas, S. Vaidyanathan, S. Zhang and others, 2019: two wings with a corner where they meet, for |x| turns sharply at 0.
Every point of the line x = y = 0 is a point of rest.
Source: IEEE Access 7 (2019), pages 115454 to 115462, https://doi.org/10.1109/access.2019.2933456.

```text
dx/dt = yz
dy/dt = x − y
dz/dt = a|x| − bx²
```

### Deng

<!-- key: model.deng -->
Deng — B. Deng, 1994, who built it out of pieces to have chaos round a doughnut. Near z = 2 the path winds outward, near z = 0 it falls in to the middle, and ε makes it jump from one to the other.
Along μ chaos and closed loops take turns.
Source: International Journal of Bifurcation and Chaos 4 (1994), pages 823 to 841, https://doi.org/10.1142/s0218127494000599, as C. Mosto and others print it in https://arxiv.org/abs/2602.01575. The numbers are those of whydenyscry's collection (https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1).

```text
dx/dt = z(λx − μy) + (2 − z)(ax(1 − r²/100) − by),  r² = x² + y²
dy/dt = z(μx + λy) + (2 − z)(ay(1 − r²/100) + bx)
dz/dt = z((2 − z)(3(z − 2)² + 0.8) − dx)(z + r²/20 − h)/ε − z + 1
```

### Stokes Drop

<!-- key: model.stokesdrop -->
Stokes Drop — A drop of oil in slowly sheared water: what way does a speck inside it go?
The flow is steady and as smooth as flows are, and still H. A. Stone, A. Nadim and S. H. Strogatz showed in 1991 that the speck wanders without end.
The drop is the ball that the path fills.
θ is how far the turning of the water, ω, leans from its stretching.

```text
dx/dt = ½(5r² − 3)x/(1 + α) − xE − ½ω cos θ y
dy/dt = ½(5r² − 3)αy/(1 + α) − yE + ½ω(cos θ x − sin θ z)
dz/dt = −½(5r² − 3)z − zE + ½ω sin θ y
r² = x² + y² + z², E = (x² + αy²)/(1 + α) − z²
```

### Stretch-Twist-Fold

<!-- key: model.stretchtwistfold -->
Stretch-Twist-Fold — How a star keeps its magnetic field up: the moving gas stretches a loop of the field, twists it and folds it onto itself.
K. Bajer and H. K. Moffatt gave the steady flow in a ball that does all three in 1990.
α is the twist and β the fold.
Nothing in it is lost, so it fills its ball and is no attractor.

```text
dx/dt = αz − 8xy
dy/dt = 11x² + 3y² + z² + βxz − 3
dz/dt = −αx + 2yz − βxy
```

### Field Reversals

<!-- key: model.gissinger -->
Field Reversals — The Earth's magnetic north has turned south hundreds of times, at no regular times.
C. Gissinger's model of 2012 does it with three numbers: x and y are two shapes of the field, and z the flow that turns one into the other.
The two halves of the figure are the field one way up and the other.

```text
dx/dt = μx − zy
dy/dt = −νy + zx
dz/dt = g − z + xy
```

### Symmetric Gyro

<!-- key: model.gyro -->
Symmetric Gyro — A spinning top on a base that shakes up and down, after H.-K. Chen, 2002. x is how far it leans.
The shaking's phase runs round the big ring the figure is wound on, and Model Out plays the lean itself. c1 and c2 are the friction.

```text
dx/dt = y
dy/dt = −a(1 − cos x)²/sin³x − c1 y − c2 y³ + (β + f sin ωt) sin x
```

### Spin Feedback

<!-- key: model.blochfeedback -->
Spin Feedback — The magnetism of a sample in a strong magnet, as in a hospital scanner, with its own signal fed back to it.
D. Abergel showed in 2002 that it then need not die away as it should, but can go on chaotically.
T1 and T2 are the times it takes to recover.

```text
dx/dt = δy + γz(x sin c − y cos c) − x/T2
dy/dt = −δx − z + γz(x cos c + y sin c) − y/T2
dz/dt = y − γ sin c (x² + y²) − (z − 1)/T1
```

### Ueda Oscillator

<!-- key: model.ueda -->
Ueda Oscillator — The oscillator in which Y. Ueda saw a strange attractor in 1961, on an analog computer, and was not believed for years.
It is a stiff spring with a little friction, pushed back and forth.
The drive's phase runs round the big ring the figure is wound on, and Model Out plays x itself.

```text
dx/dt = y
dy/dt = −x³ − ky + b cos t
```

### Driven Seventh Power

<!-- key: model.drivenseventh -->
Driven Seventh Power — H. P. W. Gottlieb and J. C. Sprott, 2001.
A spring that pulls back with the seventh power of its length, which is close to a ball between two walls, pushed by a pure tone and with no friction.
It has no attractor, and the path fills a region.
The drive's phase runs round the big ring the figure is wound on.

```text
dx/dt = y
dy/dt = −x⁷ + a sin ωt
```

### Ice Ages

<!-- key: model.iceages -->
Ice Ages — I. Daruka and P. D. Ditlevsen's model of the ice ages, 2016. x is the climate's hidden state and y its temperature, and the drive is the slow change of the Earth's tilt, every 41,000 years.
The climate does not answer every turn of the drive in the same way.
The drive's phase runs round the big ring the figure is wound on.

```text
dx/dt = ly
dy/dt = −(a − x + x³) − ky − gx sin ωt
```

### Driven Neurons

<!-- key: model.pulsedneurons -->
Driven Neurons — Endlessly many neurons that all hear one another, reduced to two numbers by E. Montbrió, D. Pazó and A. Roxin in 2015. x is how often they fire and y their mean voltage.
A slow wave from outside makes them fire in bursts that never repeat.
The drive's phase runs round the big ring the figure is wound on.

```text
dx/dt = d/π + 2xy
dy/dt = y² − h + jx + g sin ωt − (πx)²
```

### Wilson-Cowan

<!-- key: model.wilsoncowan -->
Wilson-Cowan — H. R. Wilson and J. D. Cowan's pair of 1972, neurons that excite and neurons that hold back, with a drive on the first.
The constants are those of M. Yoshikawa, K. Ono and T. Ueta, 2023.
The drive's phase runs round the big ring the figure is wound on.

```text
dx/dt = −x + 1/(1 + exp(1 − ax + ay − g cos ωt))
dy/dt = −y + 1/(1 + exp(b − ax − dy))
```

### Blinking Vortex

<!-- key: model.blinkingvortex -->
Blinking Vortex — how to stir with the least effort: a round dish of liquid with two whirls in it, b to either side of the middle, that turn by turns. H. Aref showed in 1984 that a speck in it goes everywhere, though each whirl alone only leads it round in a circle.
x and y are where the speck is in the dish, whose edge is at 1. The phase of the two turns runs round the big ring the figure is wound on, so the dish is what you see where you cut the ring.
ω is how fast they take turns: the slower, the better it is stirred. CORE is how wide the still middle of a whirl is. Aref's whirls are points, and no step is short enough close to one.

```text
dx/dt = −∂ψ/∂y
dy/dt = ∂ψ/∂x
ψ = ½·ln(((x − b)² + y² + core²)/((1 − b·x)² + (b·y)² + core²)), and with −b for b in every other half turn
```

Source: H. Aref, Stirring by chaotic advection, Journal of Fluid Mechanics 143 (1984), pages 1 to 21, https://doi.org/10.1017/s0022112084001233.

### Blinking Rotlet

<!-- key: model.blinkingrotlet -->
Blinking Rotlet — a round dish of syrup with two thin rods that turn by turns, b to either side of the middle. The syrup sticks to the wall, where the water of the Blinking Vortex slips along it.
From V. V. Meleshko and H. Aref, 1996. x and y are where a speck is in the dish, whose edge is at 1. The phase of the two turns runs round the big ring the figure is wound on.
ω is how fast they take turns. CORE is how wide a rod is: the paper's are points, and no step is short enough close to one. The dysts library has the same flow.

```text
dx/dt = y(b²P + T − 1/((x − b)² + y² + core²))
dy/dt = (x − b)/((x − b)² + y² + core²) − b(bx − 1)P − xT
D = 1 + b²r² − 2bx, where r² = x² + y²
P = (1 − r²)(1 − b²r²)/D² + 1/D
T = (1 + b² − 2b²r²)/D
and with −b for b in every other half turn
```

Source: V. V. Meleshko and H. Aref, A blinking rotlet model for chaotic advection, Physics of Fluids 8 (1996), pages 3215 to 3217, https://doi.org/10.1063/1.869128.

### Double Gyre

<!-- key: model.doublegyre -->
Double Gyre — two whirls side by side in a box, and a wall between them that sways. The usual test for finding what holds a current together, from S. C. Shadden, F. Lekien and J. E. Marsden, 2005.
x and y are where a speck is in the box, 2 long and 1 high. The phase of the swaying runs round the ring, whose empty middle is the left wall.
A is how fast the water goes, ε how far the wall sways and ω how fast. At ε = 0 no speck ever goes over. The dysts library has the same flow.

```text
dx/dt = −πa·sin(πf)·cos(πy)
dy/dt = πa·cos(πf)·sin(πy)·∂f/∂x
f = x(1 + ε·sin(ωt)·(x − 2))
```

Source: S. C. Shadden, F. Lekien and J. E. Marsden, Physica D 212 (2005), pages 271 to 304, https://doi.org/10.1016/j.physd.2005.10.007.

### Interior Squirmer

<!-- key: model.squirmer -->
Interior Squirmer — what is inside a round cell whose skin creeps, first one way and then the other. After J. R. Blake's squirmers of 1971, tiny swimmers that move by their skin alone.
x and y are where a speck is in the cell, whose edge is at 1. The phase of the two turns runs round the big ring the figure is wound on.
A and G are how fast the skin creeps in each turn, ω how fast they take turns. The dysts library has the same flow.

```text
u + iv, for a speck at ζ = x + iy, with r = |ζ|:
in one half turn, dx/dt = a((r² − 1)·Im S − 2y·Re Z)
and dy/dt = a((r² − 1)·Re S + 2x·Re Z)
in the other, dx/dt = g((r² − 1)·Re S + 2y·Im Z)
and dy/dt = −g((r² − 1)·Im S + 2x·Im Z)
Z = ζ + ζ² + ζ³ + ζ⁴ + ζ⁵, S = 1 + 2ζ + 3ζ² + 4ζ³ + 5ζ⁴
```

Source: J. R. Blake, Self propulsion due to oscillations on the surface of a cylinder at low Reynolds number, Bulletin of the Australian Mathematical Society 5 (1971), pages 255 to 264, https://doi.org/10.1017/s0004972700047134.

### Lid-Driven Cavity

<!-- key: model.lidcavity -->
Lid-Driven Cavity — a long box of syrup, stirred by its floor and its lid, which slide to and fro. The syrup turns in three cells, or in two, and the big cell stirs best where the two take turns.
From P. Grover, S. D. Ross, M. A. Stremler and P. Kumar, 2012. x and y are where a speck is, from −3 to 3 along the box and from −1 to 1 up it. The phase of the lids runs round the big ring.
P is the part that changes its way each half turn, Q the part that stays and ω how fast it changes. The dysts library has the same flow.

```text
dx/dt = Σ Uₙ·sin(m(x + 3))·(cosh m·(my·cosh my + sinh my) − m·sinh m·sinh my)
dy/dt = Σ Uₙ·m·cos(m(x + 3))·(sinh m·cosh my − cosh m·y·sinh my)
m = nπ/6 for n = 1 and 2, Uₙ = 2uₙ/(2m + sinh 2m)
u₁ = p, and −p in every other half turn; u₂ = q
```

Source: P. Grover, S. D. Ross, M. A. Stremler and P. Kumar, Topological chaos, braiding and bifurcation of almost-cyclic sets, Chaos 22 (2012), 043135, https://doi.org/10.1063/1.4768666.

### Injected Laser

<!-- key: model.injectedlaser -->
Injected Laser — A small laser with the light of another shone into it.
It may lock to that light, or pulse, or be chaotic.
From B. Krauskopf, S. Wieczorek and D. Lenstra, 2000. x and y are the light's wave, z how many electrons are ready to shine, K the light shone in and ω how far off its color is.

```text
dx/dt = K + ½xz − (½αz − ω)y
dy/dt = ½yz + (½αz − ω)x
dz/dt = −2gz − (1 + 2Bz)(x² + y² − 1)
```

### Laser with Feedback

<!-- key: model.laserfeedback -->
Laser with Feedback — A gas laser whose own brightness sets how much of its light is let out.
It fires a spike, waits, winds up slowly and fires again, never at the same time.
R. Meucci, S. Euzzor, F. T. Arecchi and J.-M. Ginoux wrote it in this small form in 2021. x is the light, and z five times what it is in their paper, or the figure would be flat.

```text
dx/dt = −r1 x(1 + k1 z²/25 − p0 y)
dy/dt = −y − xy + 1
dz/dt = −r2(z − 5 B0 + 5 B1 x)
```

### Calcium Waves

<!-- key: model.calcium -->
Calcium Waves — Cells talk by letting calcium out of a store inside them and pumping it back.
P. Shen and R. Larter's model of 1995, with the constants of M. Perc and M. Marhl, goes from regular waves to chaotic ones as a hormone's signal, r, rises. x is the calcium in the cell, y in the store, and z the messenger that opens it.

```text
dx/dt = C + y − P + 4r + 1 − ko x
dy/dt = P − C − y
dz/dt = 4rx/(x + 1) − 2z
C = kc y (0.69x/(x + 0.69)²)³ z⁴/(z⁴ + 0.2⁴), P = kp x²/(x² + 0.2²)
```

### Adapting Neurons

<!-- key: model.neuronsadapting -->
Adapting Neurons — Not one nerve cell but a great crowd, each a little tired after it fires.
Its average obeys three equations, found by B. Pietras, P. Clusella and E. Montbrió in 2025: x is how often the cells fire, y their voltage and z their tiredness.
I is what comes in, J how strongly they drive one another and T how long they stay tired.

```text
dx/dt = D/(π(1 + β)) + 2xy
dy/dt = y² − π²x² + I + Jx − z
dz/dt = (−(1 + β)z + β(I + Jx)) / T
```

### Tumor and Immunity

<!-- key: model.tumor -->
Tumor and Immunity — M. Itik and S. P. Banks, 2010. x is a tumor's cells, y the healthy ones and z the immune system's, which eat one another as animals do in a food chain.
The tumor shrinks almost to nothing and comes back, at times nobody can tell long before.

```text
dx/dt = x(1 − x) − axy − bxz
dy/dt = ry(1 − y) − cxy
dz/dt = sxz/(x + 1) − dxz − kz
```

### Three Genes

<!-- key: model.genemotif -->
Three Genes — Three genes that switch one another on and off, one of the smallest networks with chaos that Z. Zhang and others found in 2012.
The knob h sets how much of a protein it takes to switch a gene.

```text
dx/dt = h/(y³ + h) − x
dy/dt = x³h/((x³ + h)(z³ + h)) − y
dz/dt = z³h/((z³ + h)(x³ + h)) − z
```

### Canard Spikes

<!-- key: model.canard -->
Canard Spikes — A nerve cell with inertia, by M. Ciszak, S. Balle, O. Piro and F. Marino, 2022.
Small swings grow slowly until one of them turns into a full spike, and how many it takes is never the same.

```text
dx/dt = z
dy/dt = −f(x − a)
dz/dt = (y + x − x³/3 − z)/k
```

### Willamowski-Rössler

<!-- key: model.willamowski -->
Willamowski-Rössler — K.-D. Willamowski and O. E. Rössler, 1980, a chemical reaction with chaos in which every step is one that molecules could really take, two at most at a time. x, y and z are amounts, which can't go below zero.

```text
dx/dt = ax − bx² − xy − xz
dy/dt = xy − cy
dz/dt = −xz + dz − kz²
```

### Hyper-Xu

<!-- key: model.hyperxu -->
Hyper-Xu — A flow of four variables with two ways of parting at once, which is what hyperchaos means.
The plot is its x, y and z.
It is known as the hyperchaotic Xu system, and its equations are here as S. Vaidyanathan prints them.

```text
dx/dt = a(y − x) + w
dy/dt = bx + rxz
dz/dt = −cz − xy
dw/dt = xz − dy
```

### Hyper-Lü

<!-- key: model.hyperlu -->
Hyper-Lü — The Lü attractor with a fourth variable that pushes its first and is fed by the products of its others.
A. Chen, J. Lu, J. Lü and S. Yu published it in 2006.
The plot is its x, y and z.
Past d = 1.2 it flies off, and it starts again.

```text
dx/dt = a(y − x) + w
dy/dt = −xz + cy
dz/dt = xy − bz
dw/dt = xz + dw
```

### Exponential Hyperjerk

<!-- key: model.hyperjerk -->
Exponential Hyperjerk — A jerk is how fast an acceleration changes; this is an equation for how fast the jerk does.
F. Y. Dalkıran and J. C. Sprott built it in 2016 with one exponential for its bend.
The plot is its x, y and z.

```text
dx/dt = y
dy/dt = z
dz/dt = w
dw/dt = −aw − eᶻ − by − cx
```

### Hyperchaos Circuit

<!-- key: model.matsumoto -->
Hyperchaos Circuit — The first hyperchaos seen in a real circuit, by T. Matsumoto, L. O. Chua and K. Kobayashi in 1986: two coils, two capacitors and one part with a bent line for its resistance, g.
The plot is its x, y and z.

```text
dx/dt = a(g − z)
dy/dt = −b(g + w)
dz/dt = c(x + z)
dw/dt = dy
g = 3v − 1.6(|v + 1| − |v − 1|), v = y − x
```

### Lorenz-96

<!-- key: model.lorenz96 -->
Lorenz-96 — E. N. Lorenz's second famous weather, of 1996: numbers round a circle of latitude, each pushed by its neighbors, slowed by itself and driven by F. It is usually run with forty of them, and this is the least there can be, four.
The plot is the first three.

```text
dx/dt = (y − z)w − x + F
dy/dt = (z − w)x − y + F
dz/dt = (w − x)y − z + F
dw/dt = (x − y)z − w + F
```

### Hénon–Heiles

<!-- key: model.henonheiles -->
Hénon–Heiles — A star going round in a galaxy, seen turning with it, by M. Hénon and C. Heiles in 1964.
They asked whether something besides its energy stays the same, and found that at low energy it does and at this one it does not.
Nothing is lost here either, so it is a sea and no attractor. x and y are the star's place, and z and w its speed.

```text
dx/dt = z
dy/dt = w
dz/dt = −x − 2λxy
dw/dt = −y − λ(x² − y²)
```

### Hyperjerk 7 (4D)

<!-- key: model.hyperjerk7 -->
Hyperjerk 7 (4D) — K. E. Chlouverakis and J. C. Sprott's equations of 2006 have a fourth derivative on their left, one beyond the jerk.
This is their equation 7, with a square for its bend.
The plot is x, its speed and its acceleration.

```text
dx/dt = y
dy/dt = z
dz/dt = w
dw/dt = −w − az − by + c(x² − 1)
```

### Hyperjerk 10a (4D)

<!-- key: model.hyperjerk10a -->
Hyperjerk 10a (4D) — Equation 10a of Chlouverakis and Sprott's hyperjerks, 2006.
The acceleration is multiplied by x squared, and the path fills a round drum.
The paper prints the terms with x and with x²x″ on the right with plus signs.
With minus signs, as in its next equation, the path stays and has the exponent it gives.

```text
dx/dt = y
dy/dt = z
dz/dt = w
dw/dt = −w − az − by − cx − x²z
```

### Hyperjerk 12 (4D)

<!-- key: model.hyperjerk12 -->
Hyperjerk 12 (4D) — Equation 12 of Chlouverakis and Sprott's hyperjerks, 2006, with four bends and very little damping.
Paths part in two directions at once, which is what hyperchaos means.

```text
dx/dt = y
dy/dt = z
dz/dt = w
dw/dt = −aw + (bx − cz)z² − y³ − dx³
```

### Hyperjerk 13 (4D)

<!-- key: model.hyperjerk13 -->
Hyperjerk 13 (4D) — Equation 13 of Chlouverakis and Sprott's hyperjerks, 2006, with one knob and seven terms.
They took it for the simplest hyperchaotic flow there is.

```text
dx/dt = y
dy/dt = z
dz/dt = w
dw/dt = −x⁴w − az − y − x
```

### Hyperjerk 15 (4D)

<!-- key: model.hyperjerk15 -->
Hyperjerk 15 (4D) — Equation 15 of Chlouverakis and Sprott's hyperjerks, 2006, with one knob, in which the speed is squared.
It is one of the two they took for the simplest chaotic hyperjerks.

```text
dx/dt = y
dy/dt = z
dz/dt = w
dw/dt = −w − az − y² − x
```

### Hyper-Li-Chen (4D)

<!-- key: model.hyperlichen -->
Hyper-Li-Chen (4D) — Y. Li, W. K. S. Tang and G. Chen, 2005.
A fourth variable is fed back into Chen's system, and paths then part in two directions at once.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x) + w
dy/dt = dx + cy − xz
dz/dt = xy − bz
dw/dt = yz + rw
```

### Hyper-Gao (4D)

<!-- key: model.hypergao -->
Hyper-Gao (4D) — T. Gao, Z. Chen, Z. Yuan and G. Chen, 2006, another way to feed a fourth variable back into Chen's system.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x)
dy/dt = dx − xz + cy − w
dz/dt = xy − bz
dw/dt = x + k
```

### Hyper-Wang-Liu (4D)

<!-- key: model.hyperwangliu -->
Hyper-Wang-Liu (4D) — F.-Q. Wang and C.-X. Liu's fourth variable of 2006 for Liu's system, whose two tall wings it keeps.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x)
dy/dt = bx − kxz + w
dz/dt = −cz + hx²
dw/dt = −dx
```

### Hyper-Lorenz (4D)

<!-- key: model.hyperjia -->
Hyper-Lorenz (4D) — Q. Jia, 2007.
Lorenz's own equations with a fourth variable, whose knob r feeds it back.
The butterfly keeps its two wings and grows a second skin.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x) + w
dy/dt = cx − y − xz
dz/dt = xy − bz
dw/dt = −xz + rw
```

### Hyper-Gao 2 (4D)

<!-- key: model.hypergao2 -->
Hyper-Gao 2 (4D) — T. Gao, G. Chen, Z. Chen and S. Cang, 2007, another fourth variable for Lorenz's system, which they also built as a circuit.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x)
dy/dt = cx + y − xz − w
dz/dt = xy − bz
dw/dt = kyz
```

### Hyper-Niu (4D)

<!-- key: model.hyperniu -->
Hyper-Niu (4D) — Y. Niu, X. Wang, M. Wang and H. Zhang, 2010, a fourth variable for a system with three products.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x) + yz
dy/dt = cx − y − xz + w
dz/dt = xy − bz
dw/dt = −xz + rw
```

### Hyper-Dadras (4D)

<!-- key: model.hyperdadras -->
Hyper-Dadras (4D) — S. Dadras, H. R. Momeni, G. Qi and Z. Wang, 2012.
It has four wings and one point of rest.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = ax − yz + w
dy/dt = xz − by
dz/dt = xy − cz + xw
dw/dt = −y
```

### Hyper-Li (4D)

<!-- key: model.hyperli -->
Hyper-Li (4D) — Y. Li, X. Liu, G. Chen and X. Liao, 2011, Lorenz's equations with a simple feedback through a fourth variable.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x)
dy/dt = −xz + bx − cy + w
dz/dt = xy − dz
dw/dt = −ky − rw
```

### Hyper-Wan (4D)

<!-- key: model.hyperwan -->
Hyper-Wan (4D) — Z. Wan and others, 2014.
It draws more wings or fewer, as its constants are set.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = −ax + yz + y
dy/dt = cy − xz + dz − w
dz/dt = bxy − hz + yw
dw/dt = y
```

### Hyper-Li-Xiong (4D)

<!-- key: model.hyperli14 -->
Hyper-Li-Xiong (4D) — C. Li, J. Xiong and W. Li, 2014, a hyperchaotic flow with two plain wings.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x) + yz
dy/dt = cx − xz + kw
dz/dt = −bz + xy + hw
dw/dt = −dy
```

### Hyper-Pang (4D)

<!-- key: model.hyperpang -->
Hyper-Pang (4D) — S. Pang and Y. Liu, 2011, a fourth variable for Lü's system, which is fed by x and y together.
The plot is its x, y and z.
The equations are as the survey of A. Lassoued and O. Boubaker prints them.

```text
dx/dt = a(y − x)
dy/dt = cy − xz + w
dz/dt = xy − bz
dw/dt = −kx − hy
```

### Hyper-Bao (4D)

<!-- key: model.hyperbao -->
Hyper-Bao (4D) — B. Bao and Z. Liu, 2008, another fourth variable for Lü's system.
The plot is its x, y and z.
The equations are as J. Meier's pages print them.

```text
dx/dt = a(y − x) + w
dy/dt = cy − xz
dz/dt = xy − bz
dw/dt = kx + dyz
```

### Hyper-Cai (4D)

<!-- key: model.hypercai -->
Hyper-Cai (4D) — G. Cai and J. Huang, 2007, a chaotic model of a money market, in which the square of y takes the place of a product.
The plot is its x, y and z.
The equations are as J. Meier's pages print them.

```text
dx/dt = a(y − x)
dy/dt = bx + cy − xz + w
dz/dt = −dz + y²
dw/dt = −kx
```

### Hyper-Qi (4D)

<!-- key: model.hyperqi -->
Hyper-Qi (4D) — G. Qi, M. A. van Wyk, B. J. van Wyk and G. Chen, 2008.
Its paths part faster than those of any other flow here, and it draws a tangle of rings.
The plot is its x, y and z.
The equations are as J. Meier's pages print them.

```text
dx/dt = a(y − x) + yz
dy/dt = b(x + y) − xz
dz/dt = −cz − kw + xy
dw/dt = −dw + hz + xy
```

### Qi (4D)

<!-- key: model.qi4 -->
Qi (4D) — G. Qi, S. Du, G. Chen and others, 2005.
Each of its four equations holds the product of the three other variables.
The plot is its x, y and z.
The equations are as J. Meier's pages print them.

```text
dx/dt = a(y − x) + yzw
dy/dt = b(x + y) − xzw
dz/dt = −cz + xyw
dw/dt = −dw + xyz
```

### Lorenz-Stenflo (4D)

<!-- key: model.lorenzstenflo -->
Lorenz-Stenflo (4D) — L. Stenflo, 1996.
Waves in the air that the Earth's turning takes part in, which gives Lorenz's equations a fourth.
The knob d is that turning, and without it Lorenz's own three are left.
The plot is its x, y and z.

```text
dx/dt = a(y − x) + dw
dy/dt = cx − xz − y
dz/dt = xy − bz
dw/dt = −x − aw
```

### Nuclear Quadrupole (4D)

<!-- key: model.quadrupole -->
Nuclear Quadrupole (4D) — V. Baran and A. A. Raduta, 1998, the shaking of an atomic nucleus that is no longer round. x and y are two ways of being out of round, z and w their speeds.
Nothing is lost, so there is no attractor, and three walls hold the path in a triangle.
The equations are as the library DynamicalSystems.jl prints them.

```text
dx/dt = az
dy/dt = aw
dz/dt = −ax + b(x² − y²) − dx(x² + y²)
dw/dt = −ay − 2bxy − dy(x² + y²)
```

### Hyper-Yan (4D)

<!-- key: model.hyperyan -->
Hyper-Yan (4D) — Z. Yan, 2005: Chen's flow with a fourth variable that is fed by the products of the others.
The plot is its x, y and z. The equations are as J. Meier's pages print them.

```text
dx/dt = a(y − x)
dy/dt = (c − a)x − xz + cy
dz/dt = −bz + xy − yz + xz − w
dw/dt = −dw + yz − xz
```

### Hyper-Yang-Chen (4D)

<!-- key: model.hyperyang -->
Hyper-Yang-Chen (4D) — the flow of Q. Yang and G. Chen, 2008, which lies between Lorenz's and Chen's, with a fourth variable that adds up x.
The plot is its x, y and z. D is how strong that fourth one pulls. This form is from J. Meier's page, which names no paper for it.

```text
dx/dt = a(y − x)
dy/dt = cx − xz + w
dz/dt = −bz + xy
dw/dt = −dx
```

### Multi-Wing Sprott C (4D)

<!-- key: model.sprottcwings -->
Multi-Wing Sprott C (4D) — Q. Lai and others, 2017: Sprott's flow C with a switch in it, so that there is a pair of wings above and another below.
w follows the side of 0 that z is on, and lifts or lowers the wings by G. The path stays with one pair for long and changes over now and then, the oftener the smaller G is. The plot is its x, y and z. The equations are as J. Meier's pages print them.

```text
dx/dt = a(y − x)
dy/dt = xz − xw
dz/dt = b − y²
dw/dt = g·sign(z) − w
```

### Takens Delay Embedding

<!-- key: model.takens -->
Takens Delay Embedding — attractor reconstruction from a single signal (F. Takens, "Detecting strange attractors in turbulence", 1981).
Each trail point is the delay vector (s(t), s(t−τ), s(t−2τ)) of the live audio: a pure tone draws a closed loop, music and speech trace the geometry of whatever produced them.

τ is the embedding delay, counted in samples at a fixed 48 kHz reference so that one knob position is one DURATION — the same delay whether the sound is arriving from a 48 kHz microphone or a 24 kHz server feed, which is what it was not when the number was read as raw samples of whatever happened to be playing.
The default of 72 is 1.5 ms;
the MEAS readout says what the current setting is in milliseconds.

MEAS measures τ rather than guessing it: the first minimum of the signal's average mutual information (Fraser \& Swinney 1986), reported beside the false-nearest-neighbor embedding dimension m (Kennel et al. 1992).
It also runs BY ITSELF, once, as soon as the mode has enough audio to measure — and again if the source is swapped, because τ is a property of what is playing.
Once is the whole of it: nothing here re-tunes itself per frame, because a knob that moves with the music makes the figure move with it.
Press the button to measure again, or turn the knob and it stays where you put it.
An m above 3 means the trail you are looking at is a projection of a higher-dimensional reconstruction.

DIM adds delays past the third, up to s(t−4τ), and AXES and TURN choose how a figure of four or five delays is seen:
AXES picks which three of them are the screen's axes, and TURN rolls the figure into the ones left out.

Play the Keys into it to see harmony as shape.
One sine note is a ring, a fifth ties it into a knot, and a triad winds it round and round, more densely the less simple its ratios are.
The Mixer's KY pins on the RACK L and RACK R rows send the Keys here.

SRC picks which signal of the live pair is embedded.
Takens' theorem takes ONE observable and this is the choice of which: the mix, either channel on its own, mid, or SIDE — what the two channels do not have in common, which on a real mix is the reverb and the room rather than the instruments, and which reconstructs a different manifold from the same recording.

WIN is how much time the figure spans, in milliseconds — short is live and legible, long draws a denser tangle that turns over more slowly;
GAIN sets how large a full-scale sample draws.
The scale is fixed — nothing auto-ranges, so quiet passages draw small and loud ones large, and the view never moves under you;
the camera is fitted once to what full scale can reach, so peaks stay on screen.

SMTH is the beam smoothing between samples, and it is the trade between how much WINDOW is on screen and how smooth the line is, since both come out of one vertex budget: at 1 the figure is raw chords through four times as many samples, which is what to use to see a long window;
at 16 it is a glass-smooth beam through a short one.
A straight line from one delay vector to the next is a chord, and chords are the hard corners you can see — an artifact of the drawing, not something in the signal.
The same knob serves the stereo and polar embeddings.

Audio is the rack's own signal: whatever the Mixer pins to RACK L and R, which at power-up is the capture (the microphone or a server feed), and can be the generators and the instruments.

### Stereo Embedding

<!-- key: model.stereo -->
Stereo Embedding — the Takens trail built from the two channels instead of one channel's past.
Takens' theorem manufactures the missing axes out of a signal's own history because there is only one signal;
a stereo source has already measured two, so this mode plots them against each other and what you see is the real relationship between the channels — phase, polarity, correlation, width — rather than a reconstruction.
Looked at head-on it is the goniometer (vectorscope) of a mastering desk, which is the XY Scope's figure;
the third axis is what a scope with two deflection plates cannot give you.

AXES picks the assignment.
L,R,L(t−τ) is the goniometer with a delay coordinate for depth: a tone that draws one ellipse edge-on unrolls into a helix, and τ still means what it means in the Takens mode.
L,R,time sweeps the figure along a ribbon so successive cycles stack instead of overwriting — the only way to see a slow phase drift, which on a flat display just wobbles.
The mid/side positions rotate the basis 45°: M=(L+R)/2 and S=(L−R)/2, so center content lies along one axis and difference content along the other and width is an extent rather than a tilt.
τ is inert on the two 'g' positions, which have time on the third axis.

CORR is the correlation meter: +1.00 means the channels are identical and the figure is a diagonal line, 0 means they are unrelated and it is a round cloud, −1.00 means one is the other inverted (and the difference vanishes if the mix is summed to mono).
A mono source reads "mono" and draws the diagonal, which is the correct picture of a signal with no stereo information in it — nothing here fakes a second channel out of a delayed copy of the first, because that delayed copy is exactly what this mode exists to stop pretending is a channel.
The mid/side positions are the ones worth turning to then: S is zero and what is left is an honest two-coordinate delay embedding.

ALGN is an inter-channel DELAY, ±2 ms, and it is the fault a goniometer gets reached for: a spaced pair of microphones, a mis-clocked converter, a plugin reporting its latency wrong.
An offset draws as a figure that opens into an ellipse and rotates as the frequency moves;
dial the knob until the figure collapses back onto the diagonal and it reads how far apart the channels were.
WIDE scales side against mid — the width control of a mid/side processor, applied to the drawing rather than to the audio, so it answers what widening would do and what would collapse if the result were summed to mono.
Neither moves CORR, which goes on reading the source as it actually is.

WIN is how much time the figure spans, in milliseconds — a phase display is read over a few tens of them, past a couple of hundred it is a filled blob;
GAIN sets how large a full-scale sample draws, and as in the Takens mode the scale is fixed and nothing auto-ranges.

Audio is the rack's own signal: whatever the Mixer pins to RACK L and R, which at power-up is the capture (the microphone or a server feed), and can be the generators and the instruments.
The feed asks the capture for the source as it was recorded, over the WebSocket and over WebTransport alike, so a stereo sink gives real stereo either way;
a server or a device with only one channel to give reads "mono".

### Polar Embedding

<!-- key: model.polar -->
Polar Embedding — the Takens delay vector drawn in a sphere instead of a cube.
The Takens mode plots (s(t), s(t−τ), s(t−2τ)) coordinate by coordinate, and each coordinate is one sample bounded to ±1 and multiplied by GAIN, so the reachable set is a cube: loud passages pile up against its faces and hardest of all against its corners, where all three coordinates peak together.
That box is an artifact of writing the vector down in coordinates;
nothing in the sound knows about the axes.

Here the vector is split into a direction and a length, the direction is kept exactly as it is, and only the length is passed through a curve that cannot exceed 1 — so the figure is bounded by a sphere, which looks the same from every angle, and no rotation finds an edge that is really the arithmetic showing through.
The angles between successive delay vectors are untouched, which matters: those angles are the reconstructed geometry Takens' theorem is about, and a map that bent them would be drawing a different manifold.

MAP picks the curve.
tanh is the soft clipper: near-linear when it is quiet, asymptotic to the surface when it is loud.
Algebraic (soft on the ring) reaches the same surface more slowly, so the mid-range keeps more of its dynamics.
dB makes the radius a level in decibels, full scale at the surface and DRV setting how many decibels down the center is (2 is 40 dB, about a level meter's useful range), so quiet program material is drawn at a size it can be read at.
Direction only (unit) throws the loudness away completely and puts every point on the surface — what is left is the angular motion the amplitude was hiding, so a figure that merely swelled and shrank before now moves.
DRIVE is how hard the signal is pushed into the curve, and it does nothing on the direction-only position, where there is no length left to compress.

SRC picks which signal of the live pair is embedded, as in the Takens mode.
τ and WIN mean exactly what they mean in the Takens mode, and the scale is fixed there too — nothing auto-ranges, so quiet draws small and loud draws large.
The camera is fitted once to the sphere, which is the whole of what a bounded radius can reach, so peaks stay on screen without the room the cube's corner needed.

Audio is the rack's own signal: whatever the Mixer pins to RACK L and R, which at power-up is the capture (the microphone or a server feed), and can be the generators and the instruments.

### Harmony Torus

<!-- key: model.harmony -->
Harmony Torus — the twelve notes on a ring, placed so that the ones that sound well together are neighbors.
A step round the ring is a minor third, a step round the tube is a major third, and the line across the two is a fifth. So a major or a minor chord is a triangle, and the two kinds point opposite ways. It is the Tonnetz, the net of tones Leonhard Euler drew in 1739, joined up at its edges.

A seventh adds a second triangle or a tail, a diminished chord runs along the ring and an augmented one goes right round the tube. Octaves do not matter: a note is the same place high or low.
A path joins the chords in the order you played them, the last PATH of them. Chords that share notes are a short step apart. The path fades after a few seconds of silence.

One beam draws it. It goes round the three rings of minor thirds, the four loops of major thirds, and the one line of fifths that meets all twelve notes before it closes. A note that sounds brightens the lines that leave it and the rest go dim, and a chord's triangle is traced over again. Each note has its own color on the hue circle.
The torus stands still. The rack's rotation turns it, as it does an attractor. FOLL brings each new chord to the front instead.

Play chords on the Keys, or any music whose harmony is plain. Drums and noise light little.

It helps with chords too. With CHORD on, one key plays a whole chord of KEY and SCALE. With PLAY on, press a triangle to hear it and drag to walk to the next. Small triangles mark the chords that go well after the one you played.

### Quad Embedding

<!-- key: model.quad -->
Quad Embedding — four signals drawn as one point in four dimensions, turned there and seen from three.
The four are RACK L, RACK R, MOD A and MOD B, as the Mixer sends them.

A row with nothing on it, or with the same signal as a row before it, is given the past of a signal that does sound, a quarter of its turn ago.
So one note is a ring, two notes wind round a torus and make a knot (a fifth is a trefoil), and three or four make a figure of their own.
Every chord of a kind is the same figure in every key, because WIN counts turns of the lowest note and each note is drawn from the same place in its turn.

To play chords on it, turn SPREAD on beside the Mixer and hold keys down: each note gets a row to itself.
With SPREAD off a chord arrives already mixed and draws a ring that wanders.
Any stereo sound works too, and generators can be pinned to the rows by hand.

XW, YW and ZW turn the figure into the fourth dimension, which no turn of the camera does, and TURN keeps it turning.
VIEW is the perspective from there: at 0 the fourth dimension is flattened, and near its top what is close in it is drawn much larger.
The color is where a point is in the fourth dimension, until another source is chosen.
In silence nothing is drawn, as on a scope with its beam blanked, or a spot with Z on LINE.

### Song Sphere

<!-- key: model.songsphere -->
Song Sphere — a sphere that remembers the song. The sound you hear is wound round it as a bright ribbon, and the chords before it stay where they were and fade as a phosphor does.
The ribbon is the sound itself, as the Polar Embedding draws it with MAP on direction only: the sound now, a little before, and before that, as a direction from the middle. A pure tone is a plain ring, a bright one has corners, and noise makes it shake.

The notes heard in the sound say where the ribbon lies and what color it has. Each lowest note has a place of its own on the sphere, by the circle of fifths, and its octave tips the ribbon, so the chords of one key lie side by side.

It starts in step with the lowest note and is as long as the notes take to come back together: one turn for a note, two for a fifth, four for a major chord. So a steady chord in tune closes and stands still.
A chord that is a little out of tune, as on a piano, slowly turns in itself, and a lively sound moves, because it does. For chords that stand still, turn TUNE in the Synth bay to 1.

Playing a chord again renews its ribbon with the sound it has now. A key's ring is drawn as you press it, so a short tap shows too, and becomes the sound's as soon as there is any. Other sound is listened to, and takes a moment longer.
A sound with no clear note, such as speech or a drum, is drawn facing you in the color of the outline, and is not remembered.

There is no planet to see, only what the beam has drawn: a bright line with a dim one on each side, WIDE apart. In silence the beam goes round the sphere's outline and twelve faint rings: the way round of each note in middle C's octave, in its color. The sphere stands still, and the rack's rotation turns it.

### Played String

<!-- key: model.string -->
Played String — one string between two stops, to pluck, bow or strike where you touch it.
Turn PLAY from off and use the pointer on the string. With pluck, pull it to one side and let go: the corner you made splits in two, and they run to the ends and back. With strike, a press sends a wave out both ways. With bow, it sounds for as long as you hold it, and a single corner runs round and round.

It is seen as under a strobe lamp: SLOW times slower than it moves, so that you can follow the wave, while it dies away in its real time.
Where you touch it changes the sound. An overtone that stands still at that place is left out, so near an end it is thin and bright, and in the middle hollow. How far you pull it is how loud it is.

The sound is the string's own and goes to SOUNDS in the Mixer. NOTE is its pitch, RING how long it lasts, and STIFF makes it clang as a bar does.
Play the Keys and the string shows the last key, struck near one end. The Keys have their own sound, whose STRIKE POINT is in the Synth bay.

A press beside the string still turns the view, and with PLAY off a drag anywhere does.

### Number Tree

<!-- key: model.padic -->
Number Tree — the whole numbers from 0 up, sliding between two ways of saying how far apart they are.
On the ordinary line 0 and 1 are neighbors and 64 is a long way off. The other way counts how many times a prime divides the difference: 64 is 2 six times over, so with PRIME at 2 it is one of the closest numbers to 0, and 1 is as far away as can be.
Measured so, the numbers are the leaves of a tree. Each fork goes by the remainder on dividing by the prime, and two numbers part at the fork where their remainders first differ. The fewer branches between them, the closer they are.

SLIDE goes from the line to the tree. On the line each number stands as high as the prime divides it often. It stays where you set it; MOVE slides it to and fro.
The widest dots are the numbers closest to 0. NAME writes 0, 1 and the powers of the prime, always facing you, and leaves out one that has no room.

One beam draws it, as a counter and a ladder of resistors would. A number is held as its digits in base PRIME, and every digit pushes the beam its own way, each less than the one before. The beam is at the sum of the pushes. In space the outer branches also hang lower, so that the crown is a dome.
On the line the pushes are the digits' ordinary worth, so SLIDE is a crossfade between two sets of resistors.
The beam lets the digits in one at a time and takes them out again, so it walks the tree along its branches and never has to be blanked. It rests on each number, which is the bright dot. SLEW is how slowly it follows. A counter that counts 0, 1, 2 would reach the same dots, but its jumps would cross the picture and hide the branches.
For PRIME at 2 and DIM at 2-D the dots could be had on a real XY scope from a binary counter, such as a 74HC393, with its outputs summed through resistors into one amplifier for X and through other resistors into a second for Y. We have not built it.

Notes light numbers. A note's number is the harmonic it is of a very low C, to the nearest whole one: middle C is 16, D 18, E 20, F 21, G 24, A 27 and B 30.
An octave up doubles the number, so with PRIME at 2 playing the same note higher and higher climbs one fork nearer to 0 each time. A fifth up is a factor of 3, so at 3 it is C, G, D, A that climb. At 5 it is major thirds: C, E, G sharp.
A number past the last leaf lights the twig it would grow from.

What is proved: that this way of measuring is a sound one, and that it is a tree. It is the p-adic size of numbers.
It is here because OpenAI's "Arithmetic tensor geometry" (9 December 2026) lets an error be small in either way: by its ordinary size, or by how many times 2 divides it. We read that in its abstract and introduction.
What is only our picture: where the branches are drawn, and the numbers given to the notes.

Sources: R. Paterson, Introduction to the p-adic numbers, course notes, Bristol, 2024, sections 1.1 and 1.2 (https://ramifiedprime.github.io/Teaching/BristolpAdics/Notes.pdf).
The tree of the 2-adic numbers is figure 6 of D. Harlow, S. Shenker, D. Stanford and L. Susskind, Eternal Symmetree, arXiv:1110.0496, section 3.3.

### Rubber Bands

<!-- key: model.bands -->
Rubber Bands — what it costs for several places to share one piece of information, as the length of a rubber band.
Each band goes round the dots that share something.
In the plane its cost is half its length when it is pulled tight round the dots' middles, times the number of yes-or-no questions it takes to say what is shared (the base 2 logarithm of VALS).
Two dots pay their distance. Three dots a unit apart pay 1.50 for one yes or no, where joining all three in pairs would pay 3. A dot inside a band is free.

Each band is a closed loop that one beam runs round, and a dot is where it rests. Drag the dots, on the page or in the native rack. They rest a unit apart, and wander only with DRIFT turned up. SHARE chooses who shares with whom. COST, under the knobs, is the sum over the bands.
A chord on the Keys takes the dots for its notes, with one band round them all. In the plane they lie on the circle of fifths and in 3-D on Elaine Chew's spiral of fifths, a quarter turn to each, with a fifth one unit, so a chord of closely related notes is cheap and a cluster of semitones is dear.

In 3-D the cost is the mean width of the shape stretched over the dots: how wide its shadow is along a direction, averaged over every direction and scaled so that two dots still pay their distance.
It is the sum over the shape's edges of each one's length times the turn between its two faces, as a part of a full turn.
Four dots a unit apart pay 1.82. The mean width is the paper's own cost, in any number of dimensions, and not our extension. The bands drawn as nets are only our way of showing it.

What is claimed, in "Euclidean geometry in the asymptotic spectrum of tensors" (OpenAI, 24 November 2026): there is a price for everything that can be shared among places, which adds up over separate things and never rises by work done at each place alone.
In it a wire costs its length and a shared piece of information this much (Theorem 1.1). Every such price list says the same (Theorem 5.3).
So wires that are to do the work of a band must be at least this long in all. That is a floor, and not a way to get there: the shortest wires joining three dots a unit apart are 1.73 long, over the 1.50.
"Arithmetic tensor geometry" (OpenAI, 9 December 2026) uses it in the plane, for copies that are only nearly right. Of that one we read the abstract and the start of the introduction.
On 22 December 2026 both were preprints, and we know of no referee's report. Both are in their authors' list of results checked in Lean, a proof checker. That does not by itself show that the statements checked are the ones the papers make.
What is certain: the arithmetic of the costs shown. What is only our picture: the moving dots, who shares with whom, and the notes as places.

Sources: https://github.com/openai/math, the first paper's sections 1 and 5. The sum over the edges is Lemma 1 of S. Tan, Computing Shapley Values for Mean Width in 3-D, arXiv:2002.05252, section 2.
The spiral is from E. Chew, Towards a Mathematical Model of Tonality, MIT, 2000, section 3.1. Its rise is the least that section 4.1 allows, where a major third is as long as a fifth.

### Unit Distances

<!-- key: model.unitdist -->
Unit Distances — dots, with a line between every two that are exactly one step apart, and how many such pairs there are.
How many can n dots in the plane have? Paul Erdős asked in 1946. He believed that a grid, with the step well chosen, can hardly be beaten.

SET chooses the dots. The square and the triangular grid are the classics: turn STEP and see how a longer step such as 5 or √65 joins more pairs, since it fits the grid in more directions.
The added triangles take one triangle, put a turned copy of it at each corner, and so on: 9 dots have 18 pairs, the most that 9 can have, and 27 have 81, the most known at the end of 2024.
The number field is a set of the new kind, at the smallest size there is after the square grid.
In 3-D the four are cubes, closely stacked balls, an icosahedron's version of the number field, and added tetrahedra.

SIZE 8 gives a square grid of 14 by 14 dots, or a cube of 6 by 6 by 6.
One beam draws every line, running on along a direction where the dots allow it, and rests on every dot. PTS, PAIR and STEP under the knobs count them. SWEEP turned up sends rings of light out from the middle. Each note of the octave has a direction, C level and each semitone 15 degrees on, and lights the lines nearest to it.
Every distance is compared in whole numbers and whole multiples of a square root, so a pair a hair off is not joined.

What is proved: in 2026 an OpenAI model showed Erdős wrong. There are sets, of endlessly many sizes n, with at least n to the power 1 + δ pairs, δ being fixed and above 0. Nine mathematicians checked the proof and wrote a simpler one, which came out in May.
What this picture does not show: those sets. The recipe takes the whole numbers of a number field that are small in all of its views at once, and lays one view on the plane. It beats the grids only as the field's degree grows without end.
In the checked proof's worked example δ is about 6 divided by 1 followed by 38 zeros, and its bound on the number of dots has some 6 billion billion digits for each degree. Nobody can draw that.
The square grid is the recipe at degree 1, and the set here is degree 2, the field of i and √3. At this size it is no better than the triangular grid, as the counts show: 1200 pairs of 277 dots against 1296 of 271.
The 3-D sets are our own choice. The proof is about the plane, and one of the nine sees serious obstacles in space.

Sources: OpenAI, Planar Point Sets with Many Unit Distances, 2026, of which we read the abstract and section 1.
N. Alon, T. F. Bloom, W. T. Gowers, D. Litt, W. Sawin, A. Shankar, J. Tsimerman, V. Wang and M. Matchett Wood, Remarks on the disproof of the unit distance conjecture, arXiv:2605.20695, sections 1 and 2, and W. Sawin's remarks in section 7.
The small counts: B. Alexeev, D. G. Mixon and H. Parshall, arXiv:2412.11914, Theorem 1.

### Coupled Pair

<!-- key: model.coupled -->
Coupled Pair — two copies of one chaotic flow that listen to each other, and fall into step when they listen closely enough.
Both have the same equations and start in different places. With COUPLE at 0 each goes its own way: chaos takes the smallest difference and makes it large. Turn COUPLE up and each is drawn toward the other, and past the middle of the knob the two figures become one. It is one chaotic path then, and still as hard to foretell as before.

Two beams draw it, or one beam chopped between two channels as a two-channel scope does, on the colors of the MAP at a third and at four fifths of the way. Where both beams are the light adds up, so on the page a green and an orange line that meet are nearly white. The native rack draws one over the other, so there they become one orange line.
VIEW at x1 x2 draws x of one across and x of the other up, as a scope in XY would. Apart they fill a square, and in step they are a straight diagonal line. APART under the knobs is the distance between the two over the last turn, in hundredths of the attractor's width.

To hear it, pin MODEL X to the left speaker and MODEL Y to the right on the Mixer. Each ear has the x of one of the two, and as they fall into step the two voices become one in the middle of your head. MODEL Z is half the difference, which falls silent. The sound runs at SPD, much faster than the picture, so it is there first.
SPEED sets the picture's pace, 2 turns of the flow a second at 1, and each beam keeps a seventh of TRAIL, about eleven turns at first.

Where they fall into step: each is drawn toward the other along x, y and z alike, by K times the gap. A small gap in a chaotic flow grows at a known mean rate, the flow's largest Lyapunov exponent, and K takes away from that rate, so the gap closes when K is larger than the exponent.
COUPLE is K divided by the exponent, so for every flow the two fall into step at 1. We checked it on the pair as it runs here, one or both listening: at 0.9 a small gap grows, and at 1.1 it closes. For the Lorenz flow the rates were +0.09 and -0.09, where the theory has 0.1 times the exponent, 0.906.
Just under 1 they run together for a while and burst apart. Just over 1 they need a long time to meet, and part for a moment now and then, since they are not quite alike.

That rule speaks of small gaps only. With one listening they met from every start we tried, though just past 1 it can take some minutes. With both listening, a wide gap can hold itself open.
Two Lorenz flows then stop dead in about one try of five, each at rest in a wing of its own, and are silent. That belongs to the equations and is not a fault. To free them turn COUPLE to 0, turn NUDGE, wait some 20 seconds and turn COUPLE up again. Rössler, Halvorsen and Arneodo pairs can keep apart as well, but go on moving.

Two copies that were exactly alike could never part again once they had met, in a computer: the same sums give the same rounding. No two real circuits are alike, so here the second always runs a little faster, by DIFFER, which cannot be 0.
Nothing is hidden in it: with COUPLE back at 0 that small difference grows, and after some 10 to 50 turns they have parted.

Sources: H. Fujisaka and T. Yamada, Stability Theory of Synchronized Motion in Coupled-Oscillator Systems, Progress of Theoretical Physics 69 (1983), pages 32 to 47, for flows that are drawn toward each other.
L. M. Pecora and T. L. Carroll, Synchronization in Chaotic Systems, Physical Review Letters 64 (1990), pages 821 to 824, where one flow drives a copy of a part of itself. That is another way of joining them than the one here, and has another condition.

### Chair Tiling

<!-- key: model.chair -->
Chair Tiling — one solid that fills space without a gap, and can only do it in a way that never repeats.
It is seven cubes: a block of two by two by two with one corner missing, a chair. Tiny pyramids on its 24 square faces, bumps and dents, say which face may meet which. It was found in 2026 and is called Chair44, for the 44 ways in which two of them can touch.

Eight chairs make a chair twice as large, with one of the eight in its middle. Eight of those make one twice as large again, and so on without end.
LEVEL is how many times, up to 512 solids. LIT is which size is drawn bright, and APART pulls the chairs of that size away from each other, so that you see how they sit. The color is the way a chair's missing corner points, one of eight.

SHIFT shows that it never repeats.
It lays a second copy of the endless pattern over the first, moved to the side by so many cubes, and brightens each solid that lies exactly on another. An ordinary pattern lights up whole at some step. Here an odd step lights nothing.
A step of 4, 8 or 16 lights more and more, for the larger chairs nearly fall on each other, but never all. FIT under the knobs says how much, and PCS how many solids there are.
MARKS draws the pyramids, on LEVEL 0 and 1 only. The bumps are red and the dents green when COLORS is a rainbow along the trail. They are drawn 5 times as wide and 80 times as high as they are, or you would not see them.

One beam draws it, edge by edge, and is blanked on its way to the next. A note lights one solid and the larger chair it is part of, and the next semitone the next solid.

What is proved: the marked chair fills space, and no way of filling space with it can be laid on itself by a move. I. Tsiokos published it on 16 September 2026, found with the help of an OpenAI model. C. Goodman-Strauss, with the marks as arrows in three colors, gives a proof a person can follow, in the manner of Robert Berger's of 1966.
Without its marks the chair fills space in repeating ways too. The marks do the work.
What was checked by computer: that of 2388 ways to put two together just 44 fit, by Tsiokos and again, on his own, by F. Flicker. We did it a third time, from the table of the 192 pyramids, and got the same 44.
Tsiokos's proof is also checked in Lean, a proof checker, apart from named steps where Lean trusts a compiled program. Flicker notes that such a check does not by itself show that the proof is of the right statement.
Our tests also show for the solids drawn here that they leave no gap, do not overlap, and that every bump sits in a dent of its own height.
What is only claimed: nothing that this picture needs. The three papers were preprints when we read them.
What is only our picture: the pulling apart, the colors, and which note lights which solid. SHIFT tries 16 steps on a small piece. It shows what the proof says, and does not prove it.

Sources: I. Tsiokos, arXiv:2609.19214, sections 2, 3 and 6. C. Goodman-Strauss, arXiv:2609.24779, sections 1 and 2. F. Flicker, arXiv:2609.23783.

### Zeta Path

<!-- key: model.zeta -->
Zeta Path — the Riemann zeta function as a path on an XY scope. It goes exactly through the middle at every zero.
The function adds up 1, one half, one third and so on, each to a power.
The power is a complex number, which has two parts: SIGMA and a height. The path is the function's value as the height goes up, its real part across and its imaginary part up. The zeros lie at irregular heights, 14.13, 21.02, 25.01, and they say how the prime numbers are spread.

With SIGMA at 0.50 every loop comes back to the middle. Turn SIGMA a little either way and the path misses it at once. That is the Riemann hypothesis, seen: off one half there is no zero.
FROM is the height the path starts at, up to 1000, and LONG how much of it is drawn. Turn FROM to move along it, or route a sound to it.
Nothing runs by itself. DIM at 3-D draws the height too, upward, so the path winds round an upright line and touches it at each zero.
NAME writes the zeros' heights: in 3-D beside each, and in 2-D, where they all are in one place, at the far end of the loop that follows.
ZERO under the knobs counts the zeros of one half in the stretch, and GAP is how far from the middle the path stays.
The one place where the function has no value, height 0 at SIGMA 1, is left out.

The sound: Model Out plays the path itself, there and back, evenly in height.
Then each whole number n is a tone whose pitch goes with the logarithm of n: 2 is near 220 Hz at the default SPD, 3 near 350 and 4 near 441. So you hear a chord of all whole numbers, fading upward, and larger SIGMA dims the high ones.
The Keys can play the path as their waveform, with SHP on outline.
Notes light loops. C is the first loop in the picture, and each semitone the next, round again after the last.

What is proved: that all the zeros between 0 and 1 are on the line at one half, by a proof written for a computer. L. Alpöge, with Claude, released it on 20 November 2026, some 17 million lines of Lean, a proof checker.
The people who make Lean and its library of mathematics said on 21 November that both the statement and the proof are right, after several independent checkers had passed it.
M. Rubinstein and A. Sutherland report the same of their own checks, and a much shorter proof in Lean followed on 25 November.
What was still open when we looked, on 23 December 2026: no account that a person can read from end to end was finished, and none had been through a journal. So it is as certain as Lean is, and few people yet know why it is true.
What we checked by computer: the values here are within a billionth, by the size of the first term left out and against a longer sum. The 697 zeros up to height 1060 agree with A. Odlyzko's table to its nine decimals, and a count of the changes of sign shows that none is missing.
What is only our picture: the notes on the loops, and the scale, which changes with FROM so that the path fills the screen.

Sources: Lean FRO and Mathlib Initiative, joint statement of 21 November 2026 (https://leanprover-community.github.io/blog/posts/riemann-hypothesis/). A. Sutherland, https://math.mit.edu/~drew/grh/. L. Alpöge, https://alpo.ge/remark.pdf.
NIST Digital Library of Mathematical Functions, sections 25.2 and 25.10. A. Odlyzko, tables of zeros of the zeta function (https://www-users.cse.umn.edu/~odlyzko/zeta_tables/).

### Elliptic Curve

<!-- key: model.elliptic -->
Elliptic Curve — the curve y² = x³ + ax + b, and how its points are added. Many of the keys that sign messages and payments are made this way.
To add two points, draw the line through them. It meets the curve in a third place. Go straight across the mirror line from there, and that is the sum. To add a point to itself, take the line that just touches the curve.

POINT picks a point P, and STEPS adds it again and again: 2P, 3P, 4P. The beam draws each line and each step across the mirror, the last one brightest. A and B bend the curve, which is one piece or a loop and an open branch. NAME writes the names. A line or a point that is outside the picture is cut off at its edge.
There is one more point, at infinity, straight up and down. It is this addition's zero: a point and its mirror image add up to it.
Where 4a³ + 27b² is 0 the curve crosses itself or has a sharp tip, as at A −3 and B 2. The adding breaks down there, so only the curve is drawn, and PTS reads SING.

Behind it is a circle. Each point has a hidden angle, and adding points adds their angles, so P, 2P, 3P go round in equal steps. TURN under the knobs is the step, in degrees. Gone round evenly, the x and the y of the loop are two smooth waveforms, Weierstrass's function and its slope.
That is the sound: Model Out plays them as X and Y, one round to a cycle, 110 Hz at the default SPD, and the Keys play them with SHP on outline. A and B change the tone. A curve in one piece runs off to infinity once a round and is held at the picture's edge, which sounds sharper.

OVER at prime counts as a clock does, with a prime number of hours. A and B are taken to the nearest whole number. The curve falls apart into dots, and still each has its mirror image and the same addition works.
The beam goes from P to 2P to 3P, and they jump about with no pattern to see. PTS is how many points there are, with the one at infinity, and TURN how many steps bring P round to it.
Model Out plays the dots in that order, which is a rough buzz.
Notes light multiples: C is P, C sharp 2P, D 3P and so on.

A public key is such a dot. The curve that Bitcoin and Skycoin use, secp256k1, is y² = x³ + 7, so set A to 0 and B to 7. Its prime has 256 bits, 78 digits, where the largest here is 499.
The secret key is the number of steps, the public key is the dot they end on, and in what looks like noise nobody knows a quick way back from the dot to the number. No key is read in or shown here.

What is proved: the addition, the hidden angle and the count of the dots are textbook mathematics. We checked them by computer: the angle against the chords, and over every prime here that each round's length divides the number of points.
What is not proved: that there is no quick way back from a public key. It is believed, because nobody has shown one. A large enough quantum computer would have one.
What is claimed: on 19 December 2026 OpenAI published a preprint that proves the part of the Birch and Swinnerton-Dyer conjecture that is about how many independent points with fractions for x and y a curve has.
It does not settle the rest of the conjecture in general. A. Sutherland's checks of its Lean proof all passed. We know of no referee's report. It does not touch the safety of keys.
What is only our picture: the notes, and the dots' mirror line laid through the middle.

Sources: NIST Digital Library of Mathematical Functions, section 23.20(ii). Certicom, SEC 2: Recommended Elliptic Curve Domain Parameters, version 2, section 2.4.1.
https://github.com/openai/math, lean/docs/386.md. A. Sutherland, https://math.mit.edu/~drew/openai-bsd/.

### Foldless Map

<!-- key: model.foldless -->
Foldless Map — a way of bending space that folds it nowhere, and still puts three different points in one place.
In 1939 O. Keller asked about maps made of plain multiplying and adding. Say that one changes the volume of every tiny box by the same amount, wherever it is, and crushes none flat. Can it then always be undone? That stayed open for 87 years. In July 2026 this map showed that the answer is no.

BEND goes from the plain grid, at 0, to what the map makes of it, at 1. The three bright dots lie on the grid's middle line, far apart. On the bent grid they are one dot, where the line runs through itself for the second and the third time.
Look for a crease and you find none: the sheet only curves and passes through itself. WIDE is how far the grid goes to each side. Below 1.00 only the middle dot is on it, and nothing shows that anything is wrong. SHEETS puts more sheets in front and behind.
The beam draws one line after another. A note lights a line up, from C at the left to B at the right, and a line across, from C at the bottom, round again after the last.

The map takes x, y and z to
(1 + xy)³z + y²(1 + xy)(4 + 3xy),
y + 3x(1 + xy)²z + 3xy²(4 + 3xy) and
2x − 3x²y − x³z.
The points 0, 0, −1/4 and 1, −3/2, 13/2 and −1, 3/2, 13/2 all go to −1/4, 0, 0.

What is proved: that this map makes every box twice its volume, its determinant being −2 everywhere, and that the three points land together. So the Jacobian conjecture is false in three dimensions and more.
L. Alpöge announced the map on 19 July 2026 and gave the credit to the AI model Claude Fable 5. It is checked in Isabelle, a proof checker.
What we checked by computer: the same two things, multiplied out in whole numbers and fractions with no rounding.
What is not known: the same question in the plane, with two variables only. It is still open.
What is only our picture: the grid. Most of the map is far too wild to draw, so we chose the piece round the three points, and slanted the grid so that they lie on one line. That slanting changes no volume and can be undone, so what you see at BEND 1 is still a map that never folds.
The stages in between are only a slide from one picture to the other, not such maps. The three directions are drawn at different scales.

Sources: A. Freitas Ramos, D. Barros Hulak and R. de Queiroz, https://isa-afp.org/entries/Jacobian_Counterexample.html. S. Gao, arXiv:2608.00222, section 3, for why it works.
T. Tao, https://terrytao.wordpress.com/2026/07/21/a-digestion-of-the-jacobian-conjecture-counterexample/.

### Billiards

<!-- key: model.billiard -->
Billiards — a ball that rolls for ever, on a table without pockets. The path it takes is the beam.
It goes straight and leaves each wall at the angle it came at. That is the whole rule, and all the rest is the shape of the table.

TABLE has four. SHAPE changes the table, START is where across it the ball begins, the bright dot, AIM the way it goes, in degrees, and BOUNCE how many times it meets the wall. The color runs along the path.
On the ellipse the path never fills the table. All its lines just touch one curve inside, a smaller ellipse or a pair of curves round the ends. SHAPE at 0 is the circle.
On the stadium, two half circles with straight walls between, the path has no order at all. Turn AIM by half a degree and after some seven bounces it is another path.
On the triangle the path runs in a few directions only, if the corners' angles are simple parts of a half turn. SHAPE leans the top corner over, and at 0.50 all sides are alike. The smooth table has three soft bulges, with order near its wall and disorder farther in.
HOME under the knobs is after how many bounces the ball is back on its first line, going the same way. Try the triangle at SHAPE 0.50 and AIM 60: it is home after 6.

The sound: Model Out plays the ball itself, X and Y, at an even pace. A path that comes home is a steady tone. Any other is played there and back, and its bounces make a rough or a singing sound, by the table.
SPD is the ball's speed, and straight across the circle and back is 110 Hz at the default. The Keys play it with SHP on outline. Fewer bounces make a clearer note.
Notes light stretches of the path: C the first, each semitone the next, and round again every twelve.

What is proved: that in an ellipse every path keeps to one curve inside, which is old. That in the stadium nearly every path comes to every part of the table evenly, by L. Bunimovich in 1979.
Also proved: that a table smooth enough and round everywhere has paths that stay near its wall for ever, by V. Lazutkin in 1973. That a triangle with no angle over 112.3 degrees has a path that comes home, with the help of a computer.
What we checked by computer: that each bounce drawn is on the wall and leaves at the angle it came at, and that the ellipse's paths keep to their curve.
What is claimed: OpenAI published in September 2026 that in a triangle with an angle that is no fraction of a half turn, nearly every path fills the table evenly.
Its proof in Lean, a proof checker, comes from the same authors. In a companion it says that among smooth tables only the ellipse has such orderly paths all along its wall. We know of no referee's report for either.
What is not known: whether every triangle has a path that comes home.
What is only our picture: the notes, and that a path stops after 200 bounces. On the stadium the rounding in the computer doubles or more with each bounce, so after some forty the path is no longer the one from exactly this start.

Sources: L. Bunimovich, Communications in Mathematical Physics 65 (1979), pages 295 to 312. G. Tokarsky, J. Garber, B. Marinov and K. Moore, arXiv:1808.06667. S. Tabachnikov, Geometry and Billiards (2005), chapters 4 and 5.
https://github.com/openai/math, lean/docs/150.md and families 147 and 150 in CONTENTS.md.

### Billiard Room

<!-- key: model.billiard3 -->
Billiard Room — a ball that flies for ever in a closed room, without weight or friction. The path it takes is the beam.
It goes straight and leaves each wall at the angle it came at, as in the Billiards, but with a third direction. From many straight lines come round, hollow forms, as with thread stretched between nails.

ROOM has four, drawn in a few faint lines. SHAPE changes the room, START is where in it the ball begins, the bright dot, TURN and TILT the way it goes, and BOUNCE how many times it meets a wall. The color runs along the path, and what is farther away is darker.
In the ellipsoid no path is ever without order. All its lines touch the same two curved surfaces, so they leave a clear space.
The way it opens is nearly a path that closes: each time round lies a little beside the last, and the lines weave a sheet. SHAPE is a ball at 0, a flat cake at 0.50 and a long egg at 1. At 0 the path stays flat.
In the box the ball only ever goes in eight directions. SHAPE at 0.50 is the cube.
In the tetrahedron, four triangles, there is a path that meets each wall once and closes. START at 0.50 with TURN and TILT at 0 is on it, at every SHAPE, and in the box they give the like of it with six walls.
HOME under the knobs is after how many bounces the ball is back on its first line, going the same way, and there the path ends.
Move START a little and the ball winds round that path like a rope, and never closes. Move it far and the order is gone.
In the capsule, a pipe with round ends, there is order and disorder side by side. The path stays clear of the long axis, unless it begins by crossing it.
Some to try, as SHAPE, START, TURN and TILT: 0.15, 0.75, 30, 77 and 1.00, 0.65, 49, 48 in the ellipsoid, 0.41, 0.65, 179, 49 in the capsule, 0.69, 0.25, 79, 23 in the box, and 0.50, 0.70, 0, 0 in the tetrahedron.

Nothing moves by itself. The rack's rotation turns it, and a sound may turn any knob through the Mod matrix.
The sound: Model Out plays the ball, across on X and up on Y, at an even pace. A path that comes home is a steady tone, and the tetrahedron's is the clearest. Any other is played there and back. SPD is the ball's speed. The Keys play it with SHP on outline.
Notes light stretches of the path: C the first, each semitone the next, and round again every twelve.

What is proved: that a path in an ellipsoid touches the same two surfaces for ever, which is old. That in the regular tetrahedron the ball on the closed path comes home, and one beside it that goes the same way meets the walls in the same order for ever and never comes home, by N. Bédaride.
What we checked by computer: that each bounce drawn is on the wall and leaves at the angle it came at, that the paths in the ellipsoid keep to their surfaces, that those in the capsule keep off the axis, and that the closed paths close.
What is only seen: the order and disorder in the capsule, and what a path looks like far from the closed one.
What is only our picture: the notes, and that a path stops after 400 bounces. Where there is no order, the rounding in the computer grows with each bounce, and a long path is then no longer the one from exactly this start.

Sources: V. Dragović and M. Radnović, Geometry of integrable billiards and pencils of quadrics, arXiv:math-ph/0512049. N. Bédaride, Periodic billiard trajectories in polyhedra, arXiv:1104.1051, theorem 11, which names F. Stenman (1975) and, by way of H. Steinhaus, J. Conway.

### Flat Chords

<!-- key: model.flatchord -->
Flat Chords — many overtones of one note, all equally strong, that together hardly get louder or softer. Only plus and minus signs do it.
Add up the first 23 overtones of a note and they all pull the same way once in each cycle: a spike, nearly five times the mean loudness. Take the right ones away instead of adding them, and the spike is gone. The overtones and their strength are the same.

The figure at the left is that flat chord, drawn as X and Y. How far it is from its middle is how loud it is at that moment, so an even chord would stay on the red circle. BESIDE puts another choice next to it, at the same size: plain adds all of them, random throws a coin for each, THROW being which throw, and shapiro is an old recipe.
COUNT is how many overtones there are. PEAK under the knobs is how loud the flat chord gets, and SIDE the one next to it, with 1.00 the mean. DIM at 3-D draws time upward, so the flat chord is a tube and a spike sticks out.
Notes light a moment: C is the first twelfth of the cycle, and each semitone the next.

The sound: Model Out plays the chord, 110 Hz at the default SPD. HEAR is which of the two, the flat one or the one beside it. Both have the same overtones and the same power, and only the peak differs. The plain one is a sharp buzz, a click for each cycle, and the flat one a smoother drone. The Keys play it with SHP on outline.
That is of use too: a radio or a loudspeaker with a limit to its swing can send more power with a flat chord.

What is proved: that plain signs always spike to the root of COUNT, and that shapiro's never pass 1.42 at 2, 4, 8 and so on up to any doubling. Also that for every COUNT there is a choice that stays between two fixed numbers, both above 0. P. Balister, B. Bollobás, R. Morris, J. Sahasrabudhe and M. Tiba proved that in 2020.
What we checked by computer: the peaks named here, and that each choice has the same power. The flat signs are the best we found in a minute of searching for each COUNT, and there may be better ones.
What is claimed: OpenAI published in the autumn of 2026 that with enough overtones the loudness can be made as even as you like, up and down. The part about the peak is checked in Lean, a proof checker. For the full claim we found no such check, and no referee's report for either.
It gives no recipe, and says nothing about the numbers here. With up to 64 overtones the loudness still goes from about a half to 1.4 times the mean, so this picture is near the idea and not the theorem.
What is only our picture: the notes, and the two side by side.

Sources: P. Balister and others, Flat Littlewood polynomials exist, Annals of Mathematics 192 (2020), pages 977 to 1004, arXiv:1907.09464.
https://github.com/openai/math, lean/docs/076.md and family 076 in CONTENTS.md. https://erdosproblems.ai/wiki/problems/polynomials/E1150.

### Double Cover

<!-- key: model.dcover -->
Double Cover — closed loops that run over every line of a network exactly twice between them.
Think of a network of streets. Is there always a set of round tours, none of which comes to a crossing twice, so that each street is on just two of them? On a solid such as the cube it is easy: go round each face. On other networks there are no faces to help.

NET has eight networks: the tetrahedron, the cube and the dodecahedron, drawn flat, then K5, where each of five corners is joined to all others, K3,3, the puzzle of three houses and three wells, and the Petersen and Heawood networks. The last is a flower snark, one of a kind on which the question is hardest.
Each loop has a color, and the two loops of a line run on its two sides. APART is how far. LOOP picks one, 0 being all. DIM at 3-D puts each loop on a floor of its own, with a thread up through each corner.
LOOPS under the knobs is how many loops there are.
Notes light a loop: C the first, and each semitone the next, round again after the last.

The sound: Model Out plays the loop picked, as X and Y at an even pace, 110 Hz at the default SPD. With LOOP at 0 it is all of them in one go. Where one loop meets another the beam changes over, so it goes along every line twice without a jump and ends where it began. The Keys play it with SHP on outline.

What is proved: that every network has such loops, if it has no bridge, a line that alone holds two parts together. This was a guess of the 1970s, by G. Szekeres, P. Seymour and others.
OpenAI published a proof of three pages on 10 July 2026, by its AI model GPT-5.6. Mathematicians have read it, written it out and called it right, and it is checked in Lean, a proof checker, several times over.
We found no word of it having been through a journal.
What we checked by computer: that the loops drawn here cover every line exactly twice, that none comes to a corner twice, and that the networks are the ones they are called.
What is only our picture: which loops. Most networks have many such sets, and ours came from a search and not from the proof. The flat drawings, the colors and the notes are ours too.

Sources: S. Oum, arXiv:2607.16356, and J. Geelen, arXiv:2607.15399, for the proof in plain steps. The Matroid Union, https://matroidunion.org/?p=6255.
https://github.com/openai/cdc-lean.

### Mandelbrot Loop

<!-- key: model.mandelbrot -->
Mandelbrot Loop — the Mandelbrot set with one point at work in it. Square a number, add C, and do that again and again: the bright line is where it goes.
It starts at 0. All these are complex numbers, so each is a place on the plane, and C is one too: the pink dot. X and Y move it. The thin outline is the edge of the set, which is every C whose point never runs away.

In the heart the point settles on one place. In each round bulb on the edge it ends up going round between a fixed number of places: 2 in the big one at the left, 3 in the ones at the top and the bottom, 5 and 7 in smaller ones. LOOP under the knobs counts them.
BULB takes you there: at 3 it puts C in a bulb of three places, whatever X and Y say, up to 12, and at 0 X and Y are in charge. EDGE goes from the bulb's middle to its edge, where the point takes ever longer to settle, and ROUND goes about the middle.
STEPS is how much of the way in is drawn. Off the set the point runs away, on the step OUT shows, and the line leaves the picture and goes dark. DIM at 3-D draws the steps upward, over the set.
Notes light the outline: C is the first twelfth of the way round from the notch at the right, and each semitone the next, so an octave is once round. The twelfths are equal as seen from far away, and so not equal in length.

The sound: Model Out plays the loop, across on X and up on Y, resting on each place. The point takes 660 steps a second at the default SPD, so a loop of 2 is 330 Hz, one of 3 is 220 and one of 5 is 132: the more places, the lower.
One place makes no sound, and a loop grows louder as it opens. Where the point never settles you hear 96 of its steps over and over, a rough buzz. Off the set you hear it leave, softer the sooner it goes. The loudness always takes a tenth of a second to change.
The Keys play the loop with SHP on outline.

What is proved: that a point once farther out than 2 never comes back, that the set is all in one piece (A. Douady and J. Hubbard, 1982), and that C anywhere in a bulb leads to the same number of places.
What we checked by computer: the outline, each place of it within about a hundredth of the set and mostly much nearer, and the number of places all over the bulbs that BULB knows. A loop of more than 64 places counts as none here.
What is not proved: whether the set is locally connected, which would mean that it has no hidden tangles and that its map is known in full. It is called the MLC conjecture.
News: D. Dudko and M. Lyubich proved it at one more family of places, among them the best known one, where the bulbs double without end toward the left. It is a paper of 2023 that came out in a journal in 2026. The whole question is still open, as far as we found in December 2026.
What is only our picture: the notes, the rests in the sound, and its loudness.

Sources: Publications Mathématiques de l'IHÉS, https://doi.org/10.5802/pmihes.2 and arXiv:2309.02107. D. Dudko, a survey for the congress of 2026, arXiv:2512.24171.
A. Douady and J. Hubbard, Comptes Rendus 294 (1982), pages 123 to 126.

### Basins of Attraction

<!-- key: model.basins -->
Basins of Attraction — where does it end up? Each place on the map is a start, and its color is the final pattern that start leads to. All that lead to one pattern are its basin.
The cross is one start, and the bright line its way. X and Y move it, or press on the map and drag. The darker a place, the longer it takes to settle, as far as SHADE says. Gray has not settled in the time given, and nearly black flies away for good.

SYSTEM chooses what is mapped, A and B its constants, and SLICE which cut through the starts you see:
Magnets: a pendulum hangs over three magnets and stops at one of them. A is how high it hangs, 0.1 to 0.6, B the drag, 0.08 to 0.6. The map is where you let go, and SLICE a push around the middle, up to 2 either way.
Newton's method: guess a solution of z to the power A = 1, from 2 to 8, and let each step improve the guess. B is how much of the step is taken, 0.3 to 1.9, 1 being Newton's own. The map is the first guess.
Halley's method and Chebyshev's solve the same, and also use how the slope changes. Near a root both are faster than Newton's, and Halley's has less of a border.
Duffing: a weight between two wells, shaken. A is the shaking, 0 to 0.4, B the drag, 0.03 to 0.4. The map is where it starts across and how fast up, and SLICE where in its round the shaking begins. Four different swings are possible as it opens.
Hénon: x becomes 1 - A x² + y and y becomes -B x. A is 0.2 to 1.5, B 0.3 to 0.98. As it opens it can end in one place, go round three or round nine, or fly away.
Newton-Leipnik: a turning rigid body with two strange attractors at once. A is 0.3 to 0.8, B 0.1 to 0.2. The map is x and y, and SLICE is z, -1 to 1.
Lorenz: at r = 24.2, where it can go round for ever or come to rest in the middle of either wing. A is r, 14 to 28, B is b, 1.6 to 3.4. The map is x and y, and SLICE is z, -20 to 66.
MID X, MID Y and ZOOM go into the map. It is coarse at first and gets finer by itself. DIM at 3-D has the starts that take long stand high.
Notes light the ends, each the next semitone from C, and the way, its beginning at C.

The sound: Model Out plays the way over and over, across on X and up on Y, with z on Z for the last two.
A pendulum's long hunt is a long rough round, and a quick one a buzz that is higher. HEAR at end plays the final pattern alone: silence for a place, a steady note for a swing or a loop, noise for a strange attractor. The Keys play it with SHP on outline.

What is proved: that Newton's basins for the powers from 3 up share one border, so that wherever two of them meet, all do. For the magnets it is known that the border only looks like a fractal: magnified far enough it is lines again (Motter and others, 2013).
What we checked by computer: the final patterns are not written in but found, by running the system from places all over the map, and an end counts only if everything placed close around it falls in. We find what the sources have: 3 magnets, 4 swings, loops of 1, 3 and 9, 2 strange attractors, and for Lorenz 2 rests beside one that never rests.
The maps turn into themselves as the systems do, by a third for the magnets and by a half for Lorenz, and away from the borders a step four times finer ends the same.
What to be careful with: at a fractal border one more digit can change the color, so there a single dot means little, and the page, whose graphics card counts in fewer digits, has other dots there than the native rack. A strange attractor is told by the small boxes it goes through, so a start can be taken for settled a little early.
Close to where a pattern is born or dies, starts can take longer than they are given, and stay gray.
What is only our picture: the colors, the notes, the speed of the sound and that small swings are played louder than they are.

Sources: A. Motter, M. Gruiz, G. Károlyi and T. Tél, Physical Review Letters 111, 194101 (2013), arXiv:1310.4209, for the magnets. A. Cayley, American Journal of Mathematics 2 (1879), page 97, asked which guess leads where.
A. Wagemakers, Basins of Attraction: A Dynamical Zoo, arXiv:2504.01580, for the Duffing and Hénon constants. M. Hénon, Communications in Mathematical Physics 50 (1976), page 69.
R. Leipnik and T. Newton, Physics Letters A 86 (1981), page 63. J. Kaplan and J. Yorke, Communications in Mathematical Physics 67 (1979), page 93, for Lorenz between r = 24.06 and 24.74.

### Escape Map

<!-- key: model.escape -->
Escape Map — take a number of the plane, put it through the same small rule again and again, and see how long it stays. What flies away is colored by how soon, and what never does is nearly black.
TYPE is the rule for z, with a constant c:
Mandelbrot is z² + c, and cubic z³ + c. Burning Ship takes the size of both parts of z first, and stands on its masts here. Celtic takes the size of z²'s first part, and Tricorn mirrors z. Spider changes c too, to half of it and the new z.
Magnet is ((z² + c − 1)/(2z + c − 2))², from the theory of magnets near the heat where they stop being any. Lambda is c z (1 − z), the logistic map with complex numbers, and sine c sin z.
McMullen's rings are z² + c/z², a carpet with a hole for every place that falls on 0. Glynn is z to the power 1.5, + c, a tree. Phoenix is z² + a + b times the z before.
Buffalo takes the size of both parts of z², Burning Ship's idea a step later. Magnet II is the longer rule of the same theory, ((z³ + 3(c − 1)z + (c − 1)(c − 2))/(3z² + 3(c − 2)z + (c − 1)(c − 2) + 1))². Nova is one step of Newton's method for z³ = 1, + c. In both a place can also come to rest, and is colored by how soon.
Collatz is (2 + 7z − (2 + 5z) cos πz)/4 + c. On whole numbers it halves the even ones and takes three times the odd ones and 1, the rule of a famous riddle: does every number get to 1?
The teardrop is z² + 1/c, the Mandelbrot set inside out. The ringlets are z² + c/z, the twin discs z(c + (1 − c)z²), and √(z⁴) + c is z² with its first part never under 0.

JULIA goes between the two maps such a rule has, which are two slices through the same four dimensions. In the first each place is its own c, and z starts at the same number everywhere: that is the Mandelbrot set. In the other each place is a start for z, and c is the same everywhere, A and B: that is a Julia set.
At 0 a TYPE stands at the more beautiful of its two: sine to Glynn, Collatz, the ringlets, the twin discs and √(z⁴) + c at a Julia set, whose Mandelbrot sets are at JULIA -1, and the others at a Mandelbrot set, whose Julia sets are at JULIA 1. Phoenix has only the one.
MID X, MID Y and ZOOM go into the map. It is coarse at first and gets finer by itself. DIM at 3-D has the places that stay long stand high.
The cross is one place, and the bright line the way z takes from there. X and Y move it, or press on the map and drag. A note lights the way, its beginning at C.

The sound: Model Out plays the way over and over, across on X and up on Y. A place where z goes round a loop of three plays a note of three steps, and one that flies away a short burst. The Keys play it with SHP on outline.

What to be careful with: a place gets 300 steps, so close to the edge some would still leave. The page's graphics card counts in fewer digits than the native rack, and far in, past ZOOM 7 or so, its picture gets coarse.
What is only our picture: the colors, the slices between the two maps, and the sound's speed.

Sources: Paul Bourke, https://paulbourke.net/fractals/, and Meier's pages, http://www.3d-meier.de/. M. Michelitsch and O. E. Rössler, The "burning ship" and its quasi-Julia sets, Computers & Graphics 16 (1992), pages 435 to 438.
S. Ushiki, Phoenix, IEEE Transactions on Circuits and Systems 35 (1988), pages 788 and 789. Ultra Fractal's manual, https://ultrafractal.com/help/formulas/standard/magnet.html, for Magnet II, and Wikipedia, Collatz conjecture.
Buffalo is as the manual of Kalles Fraktaler has it, https://mathr.co.uk/kf/manual.html. Another rule goes by the same name.

### Hopf Rings

<!-- key: model.hopf -->
Hopf Rings — circles that fill all of space so that any two of them are linked, like two links of a chain. H. Hopf found them in 1931.
They belong to a sphere in four dimensions, which can be sliced into circles with none left over. Seen from its pole in our three, each is still a circle. The one through the pole is a straight line.

RINGS is how many are drawn, all on one torus, a ring-shaped tube. TORUS makes the tube thin or fat, and TORI puts up to three of them inside one another. The rings on one go through all the rings of the others too.
4-D turns the sphere in four dimensions. That is no turn you could make with an object: the torus swells on one side, opens, and turns inside out, and still all rings are circles and linked. A ring that goes very far away is cut off where it gets dark.
LINKS under the knobs is how many pairs there are, and so how many links.
Notes light rings: C is ring 1, and an octave is once round the torus. So a note and its octave are the same ring, a fifth is a little more than half way round, and a chord of three notes is three rings, each through the two others. With more TORI, the next octave is on the next torus.

The sound: Model Out goes round the ring that RING picks, the brighter one, as X, Y and Z, 110 Hz at the default SPD. It goes at the even pace it has in four dimensions, so in the picture it hurries where the ring is large, and that is what gives it overtones. TORUS and 4-D change the tone.
RING at 0 goes round all of them in turn, sliding along the torus from each to the next, which sounds as the same tone, slowly wavering. The Keys play it with SHP on outline, best with one ring.

What is proved: all of it but the notes. That the circles fill the sphere, that they stay circles in our space and that any two are linked once is textbook mathematics.
What we checked by computer: that the rings drawn are circles to a millionth and go through each other exactly once, before and after a turn in four dimensions.
What is only our picture: the notes, the colors, which go with the place round the torus, and the sound, in which far places are pulled in so that a ring through the pole makes no spike.
News of 2026: a conjecture of J. Eells says that these circles are the only way, but for a change of the map they are read from, to send this sphere to the ordinary one with the least strain, in the sense of a stretched skin. Four authors proved it under extra conditions. In general it is open.

Sources: H. Hopf, Mathematische Annalen 104 (1931), pages 637 to 665. D. Lyons, An elementary introduction to the Hopf fibration, Mathematics Magazine 76 (2003), pages 87 to 98.
A. Georgakopoulos, M. Magliaro, L. Mari and A. Savas-Halilaj, arXiv:2511.16522, a preprint.

### Hilbert Curve

<!-- key: model.hilbert -->
Hilbert Curve — one line that fills a square, with the pitches laid along it. D. Hilbert drew it in 1891.
Cut the square in four and go through the four parts in a U. Do the same in each part, and again in the parts of those. ORDER is how often. The line never crosses itself, and with every order it comes nearer to every place in the square.

Along the line are the pitches, from C1 at the bottom left to B8 at the bottom right, and a sound lights the line where its pitches are. The dots are the eight Cs, and NAME writes them.
Each quarter of the square is two octaves. The point of it: pitches that are near each other are always near on the square, so a note is one small lit patch and a slide wanders. The other way round it does not hold. Two places side by side may be octaves apart, as at the bottom in the middle.
SHOW at sound lights all that sounds, and brighter where it is stronger: a note with its overtones is a row of patches. At notes it lights the notes alone.
BEND unfolds the line. At 0 it is straight, a plain scale of pitches, and on the way to 1 you see it fold up.
DIM at 3-D fills a cube, one octave to each of its eight corners. A cube has at most ORDER 4. CELLS is how many places the line goes through, and LONG how long it is, the side being 1.

The sound: Model Out goes along the line and back, as X, Y and in a cube Z, 110 Hz at the default SPD. Straight, that is a plain triangle wave. Each order adds a finer wiggle, two octaves higher in the square and half as strong, until it is too high to hear. The Keys play it with SHP on outline.

What is proved: that the line, folded on for ever, goes through every place of the square and is unbroken, though it then goes through some places more than once. Also how near is near: two places on it are never farther apart than the root of 6 times the part of the line between them (K. Bauman, 2006).
What we checked by computer: at every ORDER here the line goes through each cell once, always to a neighbor, and at order 5 no two cells break Bauman's bound.
What is only our picture: the pitches, how loud a light is, and BEND. The curve for the cube is one of very many possible ones.
We found no news of 2026 about it.

Sources: D. Hilbert, Mathematische Annalen 38 (1891), pages 459 and 460. K. Bauman, The dilation factor of the Peano-Hilbert curve, Mathematical Notes 80 (2006), pages 609 to 620, https://doi.org/10.1007/s11006-006-0182-8.
J. Skilling, Programming the Hilbert curve, AIP Conference Proceedings 707 (2004), pages 381 to 387.

### Fractal Curve

<!-- key: model.fractalcurve -->
Fractal Curve — take a line, replace it by a small pattern of lines, and do the same to each of those, over and over. ORDER is how often.
TYPE has 21 kinds, and the first eighteen are such patterns. Koch's of 1904 is the oldest here: a line with a tooth on it. On the three sides of a triangle it is the snowflake, with the teeth out, or the anti-snowflake, with them in. Cesàro's has the tooth nearly closed, at 85°. The quadratic one and the Minkowski sausage have square teeth.
Lévy's C and Heighway's dragon replace a line by the two short sides of a right triangle, always on one side or on both in turn.
Heighway's is what a strip of paper folded in half many times looks like when each fold is opened to a right angle. Two of them make the twindragon, and with sides in the golden ratio it is the golden dragon. The terdragon has three lines in a zigzag.
Gosper's flowsnake and Peano's curve of 1890 go through all of a piece of the plane, and Sierpiński's arrowhead through all of his triangle. The pentadentrite and McWorter's pentigree have five-sided patterns.
Dekking's quintet curve also goes through all of its piece of the plane, five short lines for each one, and the 32-segment curve has square teeth on its teeth.
The last three go by other rules. The Moore curve is Hilbert's with its ends joined, through every cell of a square and home again. The Z-order curve takes the same cells by the digits of their number, as computers lay out pictures, and jumps.
The Fibonacci word curve follows the letters of the word 0, 01, 010, 01001, where each is the last two joined: on at each letter, and a turn at each 0, left and right by turns of the count.

BEND goes from the plain line at 0 to the curve at 1, and between them you see it fold up.
The colors go along the line, and so do the notes: C lights the first twelfth of it, and each semitone the next.

The sound: Model Out goes along the line and back, or once round where it closes, across on X and up on Y, 55 Hz at the default SPD. Unbent it is a plain tone, and each order adds finer overtones, spread as evenly as the figure is alike at every size. The Keys play it with SHP on outline.

What is known: how rough such a curve is, as a dimension between 1, a smooth line, and 2, all of the plane. If a pattern has parts of the same size, it is the logarithm of how many over that of how much smaller they are: 1.26 for Koch's, 1.5 for the Minkowski sausage, 2 for the dragons. We check that every pattern here has the published one.
What is only our picture: BEND, the notes and the sound. There is room for about 12000 lines, so a TYPE with many parts stops at a lower ORDER than 7.

Sources: Wikipedia, List of fractals by Hausdorff dimension. Larry Riddle, Classic Iterated Function Systems, https://larryriddle.agnesscott.org/ifs/ifs.htm. H. von Koch, Arkiv för Matematik, Astronomi och Fysik 1 (1904), pages 681 to 702.
J. Arndt and J. Handl, Plane-filling curves on all uniform grids, https://arxiv.org/abs/1607.02433, has Dekking's curve. R. Dickau, Two-dimensional L-systems, https://www.robertdickau.com/lsys2d.html, has the one of 32 segments. Wikipedia, Moore curve, Z-order curve and Fibonacci word fractal.

### Rough Wave

<!-- key: model.roughwave -->
Rough Wave — a wave with a smaller, faster one on it, and a smaller, faster one on that, and so on. TIMES is how many times faster each is, ROUGH how high against the last, and TERMS how many there are.
Weierstrass adds up cosines. In 1872 he showed with them that a line can be unbroken and still have no direction anywhere, which nobody had believed. Takagi's of 1901 adds up zigzags, and is called the blancmange, after the pudding, at TIMES 2 and ROUGH 0.5.
The random walk adds up zigzags to heights that were taken by dice, always the same ones, and looks like mountains or a share price. ROUGH is how wild: under 0.5 it is gentle hills.
Cantor's staircase climbs in TIMES short pieces with level ones between, and each piece is a staircase again. ROUGH is how much of it is level. At TIMES 2 and ROUGH 0.333 it is his, which is level nearly everywhere and still gets to the top.

A note lights its twelfth of the wave, C on the left.

The sound: this is a waveform, and Model Out plays it as it is: up on Y, with an even sweep on X, 55 Hz at the default SPD. At TIMES 2 each term is an octave over the last, at 3 an octave and a fifth, and ROUGH is how bright it is. The Keys play it with SHP on outline.

What is proved: Weierstrass's line has no direction anywhere if ROUGH times TIMES is at least 1 (G. H. Hardy, 1916). For less it is smooth. Takagi's at 0.5 is 2/3 high.
What to be careful with: the picture has 4096 lines, so terms faster than a quarter of that are left out, and a real one never gets smooth however far you zoom in.

Sources: Wikipedia, Weierstrass function, Blancmange curve and Cantor function. G. H. Hardy, Weierstrass's non-differentiable function, Transactions of the American Mathematical Society 17 (1916), pages 301 to 325.

### Whitney's Dots

<!-- key: model.whitney -->
Whitney's Dots — while the first dot goes round once, the second goes round twice, the third three times, and so on. John Whitney, who made some of the first computer films, called it differential motion.
All DOTS start on the line to the right. PHASE is how far the first dot has come. Turn it: the dots fan out into spirals, and at a third of a round they stand in three arms, at two fifths in five. Every simple fraction is a star.
At a whole round all of them are back. The second half is the first in a mirror, backward.
Nothing moves by itself. RUN has the first dot go round, in rounds a minute. AT under the knobs is where it is, and ARMS how many arms there are, when there are some.

SPRD at 1 has the fastest dot outermost, as Whitney drew it, and at -1 the slowest, as in the Whitney Music Box. At 0 all are on one circle.
LOBES has the distance from the middle swing as well as the angle, as Whitney also did. With SPRD at 0 all dots are then on one rose, a flower with that many petals, or twice as many if the number is even.
LIFT gives the third dimension: the faster a dot, the higher it is. Its angle grows with its speed too, so all dots are on one screw, wound tighter as PHASE grows. The stars are that screw seen from its end. JOIN at curve draws the screw, and at lines joins each dot to the next.

PLAY gives each dot a key of the Keys, which it plays when it comes to the line. It is off until you turn it. Then turn PHASE by hand, or RUN: 0.33 is the three minutes a round of the Music Box.
Dot 1 is the lowest note, which LOW sets, and the scale goes up from there. Dots that meet on the line are a chord, so the stars are heard as well as seen: every other dot at half a round, every third at a third.
A jump to another PHASE plays nothing. Of more than 16 notes at once 16 are played. The Keys' own knobs set the sound and how loud it is, and with no level there they are silent.
A note, played by a dot or not, lights the dots of its name, and a dot lights up on the line.

The sound: Model Out goes through the dots from the slowest to the fastest, across on X, up on Y and LIFT on Z, 110 times a second at the default SPD. The Keys play it with SHP on outline.

What is known: at a fraction p/q in lowest terms the dots stand in q arms, and dot k comes to the line k times in a round. We check both by computer, and the places against the program in Whitney's book.
What is only our choice: LIFT, the lights, and which dot has the low note.

Sources: J. Whitney, Digital Harmony, 1980, page 50 and chapters VI and XII, https://archive.org/details/DigitalHarmony_201611.
J. Bumgardner, The Whitney Music Box, https://jbum.com/papers/whitney_paper.pdf, and the thing itself, https://whitneymusicbox.org/.

### Fractal Tree

<!-- key: model.fractaltree -->
Fractal Tree — each branch grows smaller ones at its end, and those do the same. ORDER is how often, ANGLE how far they lean out, and RATIO how long they are against the branch they grow from.
TYPE has two branches from each, or three with one straight on, or the Pythagoras tree, made of squares: on top of each stands a triangle, with a square on both of its other sides. A. E. Bosman drew it in 1942. ANGLE and RATIO are where the triangle's tip is, and at 45 and 0.707 it is a right one.
With two branches, 90 and 0.707 it is the H tree, whose tips come to every place of a rectangle.

The colors go from the trunk to the tips. A note lights its twelfth of the tree across, C on the left.

The sound: Model Out goes from end to end of the branches and back, across on X and up on Y, 55 Hz at the default SPD. The Keys play it with SHP on outline.

What is known: where the tips just touch without crossing. For two branches at an angle of 60 that is at RATIO 0.618, the golden ratio (B. Mandelbrot and M. Frame, 1999).

Sources: Wikipedia, Pythagoras tree and H tree. Larry Riddle, Symmetric Binary Trees, https://larryriddle.agnesscott.org/ifs/pythagorean/symbinarytree.htm. B. B. Mandelbrot and M. Frame, The canopy and shortest path in a self-contacting fractal tree, The Mathematical Intelligencer 21 (1999), pages 18 to 27.

### Circle Packing

<!-- key: model.circlepacking -->
Circle Packing — two circles in a third, all touching, and then in every gap the one circle that touches the three round it. SIZE is the first circle's against the outer one, and COUNT how many are drawn, the largest first.
TYPE at the Apollonian gasket fills every gap. The Pappus chain fills only those between the first circle and the outer one, a row of ever smaller circles both ways.

A small circle is high and a large one low: each is taken as a pitch, an octave up for half the size, and a note lights those that are nearest to it, in any octave. The outer one is C.

The sound: Model Out goes round the circles one after another, across on X and up on Y, 55 times a second for all of them at the default SPD. The Keys play it with SHP on outline.

What is known: R. Descartes wrote in 1643 how the sizes of four circles that touch are bound together, so that three give the fourth. One over the radius is the circle's curvature.
At SIZE 0.5 the curvatures are all whole numbers: 2, 2, 3, 3, 6, 11, 14 and so on.
The chain has a rule of its own: the middle of circle n is n times its width off the line through the middles of the first ones, as Pappus knew.
We check that no two circles overlap and that they begin as they should.

Sources: Wikipedia, Apollonian gasket and Pappus chain. Meier's page on the gasket, http://www.3d-meier.de/tut24/Apollonian/Seite1.html.

### DLA Cluster

<!-- key: model.dla -->
DLA Cluster — a shape that grows by chance: a speck wanders about at random until it touches the cluster, and stays there. Then the next one comes. T. A. Witten and L. M. Sander found in 1981 that this makes branches, as in soot, in metal that settles from a solution, and in sparks. DLA is for diffusion-limited aggregation.
A branch that is ahead catches more specks than the gaps behind it, which few ever get into, and so it stays ahead.

GROW is how many specks there are. It shows the cluster as it was at that count, so turning it up is watching it grow, and turning it back undoes it. It does not grow by itself. Put a clock or a wander on GROW to have it do so.
FEED lets the sound do it: the louder it is, the more of the specks above GROW come, up to all 10000 at FEED 1, and in silence they go again. At 0 sound adds none.
SEED is what it grows from: a dot, a line, a ring, or a ring that is grown into from its middle, in space a ball. STICK is how likely a speck stays where it touches. Below 1 it gets deeper into the gaps, and the branches are thick and close.
WIND blows the specks down, or up below 0, and the cluster grows against it. CHANCE is another cluster of the same kind for each number. The same knobs always give the same cluster, on the page and in the native rack.
DIM 3-D grows it in space. That is a cluster of its own, and its far side is dimmer. It ends at the edge of the picture, for some kinds before all specks are used.
PTS under the knobs is how many specks there are. FILL is its dimension, how the cluster gets wider with more of them, measured from a dot only: 2 would fill the plane.

A note lights a twelfth of the specks by their age, C the first that came.
COLOR says what the color goes by: when each speck came, which arm it is on, counted from the seed, or how many hang on it, as a river is wider downstream.

The sound: Model Out goes out along every branch and back, across on X, up on Y and in space its depth on Z, 55 times a second at the default SPD. It takes the first 1000 specks, so GROW changes it below that alone. The Keys play it with SHP on outline.

What is known: in the plane the dimension is about 1.71, and in space 2.50.
What we checked by computer: both, to 0.05 and 0.08 for the mean of five clusters; that every speck touches the one it is on and lies in no other; and that specks that wander far out come back as often, and where, as they must.
A speck is not moved in tiny steps. It goes at once as far as nothing can be in its way, to any place around that is as likely.
What is only our picture: the colors, that the specks are drawn as the lines between them, and the sound.

Sources: T. A. Witten and L. M. Sander, Physical Review Letters 47, 1400, 1981. Wikipedia, Diffusion-limited aggregation. Paul Bourke, DLA, https://paulbourke.net/fractals/dla/, for the seeds and the stickiness. N. E. Bowler and R. C. Ball, https://arxiv.org/abs/cond-mat/0404650, for space.

### Sound Tube

<!-- key: model.soundtube -->
Sound Tube — the path a sound makes against its own past, wound round by the beam as a coil: wide where the sound is loud, narrow where it is quiet.
The path is the Quad Embedding's. One signal is drawn against itself a quarter and a half of a turn ago, which is the Takens Embedding; with MOD A and B or two different sides, each signal has a direction of its own.

One note is a ring. For chords, turn SPREAD on beside the Mixer: each note gets a row to itself and every kind of chord is a knot of its own that stands still while you hold it.

The coil is what a scope shows when a small fast circle, as large as the sound is loud, is added to the slow path. It goes round 56 times in each turn of the lowest note, so it stands still when the note does.
As a note dies away the coil grows narrow while the figure keeps its size, and in silence it is gone.

The colors of the MAP the panel is on go across the figure from one side to the other, so where turns meet they have the same color. LOOK solid draws a shaded tube in place of the coil.

### Graphic Artist

<!-- key: model.graphicartist -->
Graphic Artist — a digital re-creation of Mitchell Waite's "Oscilloscope Graphic Artist" (Popular Electronics, November 1975), which drove a scope's X/Y inputs with harmonically related signals to draw 3-D-looking wireframes.
Four relaxation oscillators A/B/C/D, each square or triangle: A is the fixed master at about 60 Hz and B/C/D sync to it at integer harmonics — the sync the original circuit was meant to enforce, and which a wiring error on real builds defeated, leaving them drawing an unstable blur.
Carrier C is split ±45° and the B envelope modulates each phase;
the two perpendicular components are what create the volume illusion on a flat scope, and here that component is lifted onto a real Z so the figure genuinely has depth.

```text
VERT = levelA·A + levelB·(B · C₊₄₅)
HORIZ = levelD·D + levelB·(B · C₋₄₅)
```

B, C and D each slip slowly against A, as the circuit's imperfect sync let them: D tumbles the base, C crawls the coils along the tube and B moves the bulge along it. SLIP sets each one's rate, and 0 holds it still.
As the article allows, any oscillator can be replaced: past triangle and square, its WAVE knob puts a generator, the rack's signal or a Mixer send in its place.
A generator is evaluated at the figure's own time points with its wave, frequency, level and envelope, and one in A's place sets the master frequency; the rack's signal and the sends are drawn from their newest A period, triggered at a rising zero crossing and scaled to their recent peak.
SYNC on resets an oscillator at every A cycle, so the figure closes on itself, and an oscillator off a whole harmonic changes timbre as a hard-synced one does. Off, it runs free at its own frequency (HARMONIC for the internal one, which turns continuously across the article's ranges) and the figure rolls, as unsynced builds did.
SPLIT can be the article's RC networks, C9-R24 and C10-R25, which give exactly ±45° only at one frequency each, so the split and with it the depth change with C's frequency.

### X/Y Scope

<!-- key: model.xy -->
X/Y Scope — the classic two-channel oscilloscope figure, drawing the live audio's (left, right) sample pairs as a line strip.
This is the goniometer, or stereo vectorscope, that sits on a mastering desk:
correlated channels lie on a diagonal, anti-correlated on the other, and a phase difference opens the diagonal into an ellipse —
which is how the display doubles as a stereo phase meter and a mono compatibility check, since what lies along the anti-correlated diagonal is exactly what disappears when the mix is summed to mono.
The deflection is squared against the shorter side of the window, so the mono diagonal reads at 45° and a quarter-cycle phase difference draws a circle — not an ellipse the window's shape put there.
An angle that cannot be trusted is the one thing a phase display may not have.
A mono source is plotted against a lagged copy of itself, since a raw mono signal would otherwise be a featureless diagonal;
the Stereo Embedding next door is the same figure with a third axis, and it does not fake a channel that is not there.

AXES turns the display 45° into mid/side — M=(L+R)/2 and S=(L−R)/2, the orientation broadcast goniometers ship in, where center content lies along one axis and difference content along the other, so width is an extent rather than the eccentricity of a tilted ellipse.

GAIN is the deflection;
WIN the time base in milliseconds, short for the instantaneous phase relationship and long for the width of a whole mix;
GLOW the afterglow, which is the control a hardware vectorscope is actually used through — at zero the frame is cleared as it always was, above it the trace decays instead, so a transient leaves something to read.
LAG is how far a mono source is delayed against itself and SMTH how hard the beam is slew-limited between samples.

CORR is the correlation meter: +1.00 means the channels are identical and the figure is the diagonal line, 0 means unrelated and a round cloud, −1.00 means one is the other's polarity inverted — which is exactly the content that disappears when the mix is summed to mono, and the reason this display is a mono-compatibility check.
It reads L against R whatever AXES is set to, because it is a property of the channels rather than of the way they are drawn.

### Shader

<!-- key: model.shader -->
Shader — a full-screen fragment shader, drawn on the GPU and moved by the sound.
The rack reads four kinds: its own (GLSL ES 3.00 under an ISF style header), ISF files (.fs), Shadertoy's (a mainImage in a .glsl or .frag, or Shadertoy's JSON export with its buffers) and Synesthesia scenes (a folder or .zip with main.glsl, scene.json and script.js).
Every shader is given the rack's time and the sound as Synesthesia measures it: four bands each with a level, hits, presence and a clock, the beat counted, and the spectrum and waveform as textures.

SHDR picks one of the four the rack carries, or the file last dropped on the page or named with ?shader=.
MIX fades it and SPD runs its time faster or slower.
Knobs A to H are the shader's own controls, in its order, each named when the shader loads.
A Synesthesia scene's controls go on knobs A to H with their smooth, speed and counter motions, and its script.js runs each frame: in the browser's own JavaScript on the page, and in goja, a JavaScript engine in Go, in the Gio window.
The same shader can be drawn behind any other model: BEHIND's shader position.
It needs WebGL 2, or GL ES 3 in the Gio window; the CPU picture shows a message instead.
docs/shaders.md has the format, the uniforms and what the importers take in.

### Waterfall

<!-- key: model.waterfall -->
Waterfall — Cumulative Spectral Decay.
The measurement a loudspeaker is characterized by, and the one display here that could only exist in this app: every other analyzer draws its own flat panel and this is a genuine 3-D surface, so it rides the same pipeline the attractors do and drags, rotates, zooms and takes the gradient like any other model.
Frequency runs left to right, logarithmically, because hearing is organized in ratios;
level runs up;
and TIME runs into the screen.
Each line is the spectrum of what is left of the impulse response from a moment onwards, so a flat loudspeaker's surface falls away evenly and a RESONANCE is a ridge running back into the screen at one frequency.
That is what this is for: a frequency response cannot tell a resonance from a broad lift, because they are identical in magnitude and nothing alike in time.

Feed it a generator's log sweep (its swp wave), with the sweep in one channel as the reference and what came back in the other.
The impulse response is recovered by deconvolution and the surface rebuilt each time a sweep pass completes — so unlike every other audio mode the picture HOLDS STILL between passes, which is what makes it something to rotate and look at rather than something to freeze first.
The decay surface stays black until a whole four-second log sweep has passed, and nothing on the screen says it is waiting.
The Console's Measure module does it with one press, one microphone and no patching. SRC at last shows what it found, and holds still until the next.

LINE is how many slices the surface has and STEP how far apart they are in milliseconds, so the two are how deep it reaches in TIME: sixteen at 5 ms is the 80 ms a loudspeaker's resonances live in, thirty-two at 40 ms the 1.3 seconds a bar of music takes.
FFT is the transform each slice is taken through, and it is a genuine trade — 1k resolves time best and the bass worst, 8k the other way, and a window longer than STEP means consecutive slices see the same audio.
TOP and RNGE place the level scale in dBFS as they do on the RTA.
DPTH is how far back the surface reaches on screen, which is geometry rather than time.
CHAN is the channel the live surface analyses;
REF is which channel the decay surface calls the reference, because that one needs both.
LINE, STEP and FFT follow the SRC switch to what each surface wants, and stop following once you turn one.

Turn SRC on Layers · Colors to Y: it colors by LEVEL across exactly the decibels TOP and RNGE show, which is how every published CSD plot is colored.
Z and trail color by age, X repeats the frequency axis, and AUDIO is one flat tint here.

A sweep takes four seconds to cross the band, so the measurement needs a whole pass: a third of one is 20 Hz to 200 Hz and recovers an impulse five milliseconds wide.

SRC PICKS WHICH SURFACE.
DCAY is the decay above, which is a measurement and needs the sweep.
LIVE is the other thing the word waterfall means: successive spectra of whatever is playing, stacked into the screen as they age, so the depth axis stops being time-since-the-impulse and becomes time-ago.
Live is the one for music — a note is a ridge that rises at the front and travels back as it decays — and decay is the one for a measurement rig.

RT60 is the room's reverberation time from the same impulse, by Schroeder backward integration as T20 between -5 and -25 dB: the one number the surface is far too shallow to show.
Blank on the live surface and blank through a wire, neither of which has a decay to measure.

### Pitch Spiral

<!-- key: model.pitchspiral -->
Pitch Spiral — the spectrum wound on a helix, one turn to the octave, after the figure M. W. Drobisch gave pitch in 1855 and R. N. Shepard's 1982 paper took up.
Height is how high a note is and the way round is which note it is, C toward you, so every note stands straight above its own octave below. A spike is as long as its note is loud, and a note with its octaves is a column of spikes.
The loudest notes are joined, LINK of them, so a chord is a figure with a corner for each note: a triad is a triangle, the same one in every key, only turned. A note that is just the overtone of a louder one is left out of it.

The levels are a constant-Q spectrum from C1 to B8 with three readings a semitone, so the bottom turn is as finely divided as the top one.
TOP is the level of a full-length spike and RNGE how far under it a spike has shrunk to nothing. AVG steadies them. RISE is the height of a turn: at 0 the octaves lie on one circle and only the note is left.
It comes up colored by NOTE through the hue sweep, a hue for each of the twelve; the same setting gives Takens, Stereo and Polar the same colors.

### Video

<!-- key: model.video -->
Video — what the Video bay has on, as it is, on a flat plane in space: a station, a video of your own, a shared screen or the camera, from whichever SOURCE.
The bay's effects are on it. What KEY makes transparent is seen through, to what BEHIND has there.
Drag it to turn it. From behind it is seen the other way round, as a slide is.
The plane has the picture's own shape and is never stretched. The view is framed to a box that holds pictures of any shape, so another video does not move it.
F, beside BEHIND, fills the screen with it face-on, cut to the screen's shape.
Its colors are the picture's own, so the Colors module does nothing to it. It has no knobs: the bay has them.
With nothing on it shows a test picture, color bars under a disc going round, and says how to put something on. A station that lets no page read its picture is on the bay's monitor only, and the line under the status there says so.

BEHIND and SKIN put the same picture behind any other model and on a model's surface, and Rutt-Etra beside this one stands its lines out by how bright it is.

### Video Solids

<!-- key: model.videocube -->
Video Solids — a solid with the picture of the Video bay on its faces: a station, a video of your own, the camera or a model. It is a cube until SOLID makes it another.
With SOURCE on model, FACES picks what they show. same has the picture on each face. cameras has a camera behind each face, all looking at the model in the middle, so each shows another side of it, and the bay's monitor shows them side by side.
window shows the model where you would see it through the faces, as if it stood in the solid. Turn the solid and look at it from the side.
With FACES on channels each face has a picture of its own: CHAN picks the channel, and SOURCE what is on it. Models are on the first six to begin with.
HEAR has each face heard as it turns to you and fade as it turns away.
OPEN unfolds the cube until its six faces lie flat, as a cross, and moves the faces of the others apart.
FRAME has the model inside stand still in the rack while the solid turns round it, or turn with the solid.
With FACES on models each face has a model of its own, and with SOLID on sphere and SIZE high enough there is room for all of them. TV has live stations on as many of the faces.
Click a face to have what is on it at the Video bay's knobs, a station with its sound. A drag turns the solid.
With nothing on it shows the test picture.

On row, grid and ring there is no solid. The channels stand beside one another with nothing between them, and what is black in a picture is clear, so that models stand in one scene, each with its own knobs, and a station can stand among them. COUNT is how many.
Press on one to have it at the bay's knobs. With LAYER on inner the drag then turns that model alone, and on outer it turns them all about the middle. FRAME on picture has each model turn with the scene, and on rack keep its own side to you.

ENDLESS has a face take the next channel while it is turned away from you, so that turning the solid goes on through every channel that is on.
SHATTER breaks the faces into pieces that fly apart as it is turned up. At the far end they are gone and the faces take the next channel, so that turning it out and back changes the picture.

### Rutt-Etra

<!-- key: model.ruttetra -->
Rutt-Etra — the picture scanned line by line, each line drawn in depth, pushed toward you as far as the picture is bright under it, after the Rutt/Etra Scan Processor of the 1970s.
It scans what the Video bay has on, or the camera CAM turns on (Console, Video): the browser's on the page, a V4L2 device or a video file natively (--camera).
With neither it scans a test picture, color bars under a disc going round, and says how to put something on.
LINE is how many lines, DISP how far the brightest point stands out, THR the darkness below which a line is not drawn, and CONT the contrast the brightness is read with.
SRC in the Colors module colors the lines, as on every model. On VIDEO each point has the color of the picture under it.
With a model of the rack as the picture, COLOR says what the Colors module colors. On model it is that model, each source meaning there what it means on that model by itself, and the lines have the picture's colors. On lines it is the lines, and that model has the colors it opens with.
The lines are drawn as a wireframe is, so they turn, persist and export as the globe's do.

HEIGHT is what lifts the lines. On bright it is how bright the picture is, whatever the colors do.
On color each point stands as high as its color is up the ramp, after MAP, PERIOD, SHIFT, DRIFT and REVERSE, so that the relief and the colors are one thing and move together.
In a rainbow, which has no top, red is the lowest and the cyan opposite it the highest. DISP is still how far, CONT how steep, and THR still leaves out the dark of the picture.
With SRC on X or Y the picture is a ramp or a wave across it or down it, which SHIFT and DRIFT roll along. On Z the color is that of the brightness, so MAP and PERIOD fold bright's relief. TRAIL goes down the picture as Y does, along the scan.
On AUDIO, LEVEL, DB, CORRELATION, BALANCE, NOTE and the other sources of sound each line is one moment. The lowest is now, and what the source says moves up a line every STEP, so correlation is a landscape that rolls away from you.
On VIDEO the colors are the picture's own and have no ramp, so the lines are lifted by how bright they are, as on bright, and so they are with COLOR on model. With SRC off there is one color and the lines lie flat.
On depth the lines are a true relief of the model that the Inside module has in the picture, as the face on a coin is: each point stands as near as that part of the model does. At DISP 2 it is as deep as the model, and less makes it shallower.
CONT makes it steeper too, and it is still the brightness that THR leaves lines out by, so THR 0 shows the flat ground round the model.
The effects of the Picture module change the colors and not the relief. With any other picture there is no depth to follow, and the lines are lifted by brightness.

SRC on sound draws what the rack hears instead, with no camera: each line is the wave of one moment, WIN milliseconds of it across, and a new one comes in at the bottom every STEP and moves up.
Each is held in step with the one before, so a note is a row of even ridges, and a chord is ridges that cross and lean where its notes slide past one another.
DISP is how high the wave stands, CONT steepens it, THR cuts its deepest troughs away, and the Colors module's SRC on NOTE gives each line the color of its lowest note.
Tip it back with X for a landscape.
In silence the lines lie flat.
docs/camera.md has more on the picture.

### Scanimate

<!-- key: model.scanimate -->
Scanimate — a text or a picture on a television tube whose beam is bent on its way, so that the letters wave, swell and fly. It is after the machine of that name, which made the moving logos of the 1970s.
Three oscillators do it: X moves the lines sideways, Y moves them up and down, and SIZE makes them wider and narrower. Each has a knob for how far, and one for how many waves.
To the right of the middle the waves go down the picture, from its first line to its last. To the left they go along each line. In the middle there is no wave, and the whole picture is moved.
ART is the text of the TEXT field, which Fourier Text writes too, or the Video bay's picture. SECT cuts the picture into up to five sections, each a part of a wave further on. Each word of the text has a line of its own, so with as many sections as words every word moves by itself.
Nothing moves until you turn RATE. The oscillators then run a little faster or slower than the picture, and the waves travel through it. Back at 0 they are held again.

WAVE on sound makes it a Wobbulator, the television that Nam June Paik and Shuya Abe bent with sound: the left channel moves the lines sideways and the right one up and down. Turn X and Y well up, set their waves to 1 or more, and play. A note of 60 Hz is one wave down the picture, and in silence the picture stands straight.
Its neighbor Rutt-Etra lifts each line where the picture is bright. Here what is on the picture bends nothing.

The machine's picture was black and white, and a second one, the colorizer, gave each gray a color. Here that is the Colors module. SRC on TRAIL colors by the brightness on the tube, as the colorizer did, X and Y color by the place on the screen, and VIDEO leaves the picture its own colors.

Where it comes from: Lee Harrison III and his Computer Image Corporation built the Scanimate from 1969 on, and eight were made. US patent 3,700,792 has the three oscillators, sideways, up and down and for the size, and the sections.
Dave Sieg, who kept two of them running, tells on scanimate.com how its oscillators were held to the line or to the picture, and that a raster could be cut into as many as five sections, so that five words could move apart.
The Wobbulator is as the Experimental Television Center's manual of 1980 describes it: a television with more coils round its tube, driven by audio amplifiers.
Our own are the letters, the triangle and square waves' names on one knob, and that sound bends the size as well. The real machine had some 250 knobs and patch cords, and ramps that carried a logo from one place to another. Here the Mod matrix and a scene do that.
It is a beam's path, so PNG and GIF take it as it looks.

### Atari Video Music

<!-- key: model.videomusic -->
Atari Video Music — the left and the right channel as colored diamonds, as Atari's box of 1977 (C-240) put them on a television. Play the Keys, a song or the radio and it answers at once. In silence the screen is dark, as the box leaves it.
Each channel is a diamond as large as the channel is loud. The one that is louder is outside, and the other is drawn over it. The box hears the middle of the sound best, from about 100 to 1100 Hz.
gainL and gainR are the sizes. contL and contR are how long a channel's loudness is held: low, the edge follows the wave itself and is rough, and high it is smooth.
SHAPE is solid, hole (what one channel has and the other has not), ring (outlines that are always as wide) or auto. HORIZ and VERT put up to 5 pictures across and 8 down. The screen cuts the first and the last of 8 in half.
With SHAPE on auto the box chooses the numbers across and down by itself, about every RATE seconds. SCAN keeps it to one shape, or has it choose that too, which is its AUTO ALL. It draws its luck from the sound, so in silence it stands still.
With the same sound left and right, as the Keys have it, the two gains have to differ, or hole and ring have nothing to draw.

A channel's color goes by its pitch, counted as how often the wave crosses zero: 16 steps, narrow at the low end and wider higher up, and round again above 3840 Hz.
The box has one more knob, COLOR. Here that is the Colors module: SHIFT moves every color along, and PERIOD has them spread more or less. MAP comes up on the hue sweep, which has the box's own colors.
DEPTH is ours and not the box's. It brings a diamond out of the screen where it is loudest. At 0 the picture is flat, as Atari's.

Where it comes from: the diamonds, shapes, numbers across and down, color steps and auto are as in Robert Brown's patent, US 4,081,829. The filter, the detector and how long CONTOUR holds are worked out from the parts in Atari's schematic CA010270. RATE's order is the owner's manual's, where 1 is the fastest. The patent has it the other way round.
What neither says is measured in a film of a real box from 2021: the colors themselves, how they change from the middle of a diamond to its edge, and where on the screen the pictures stand.
Our own guesses are how strong a signal GAIN expects, and which part of the sound auto draws its luck from first. A real box also shows gray stripes in places. We do not know what makes them, and they are not drawn here.

### Color Cloud

<!-- key: model.colorcloud -->
Color Cloud — every color of the picture at its own place in space, in that color. It is the vectorscope of the Video scopes with a depth.
Height is brightness, black at the bottom and white at the top. The colors stand round that line by their hue, and the stronger a color is the farther out it is. Seen from straight above it is the vectorscope itself, so tip it with X.
It is of what the Video bay has on, or the camera, with the picture's effects on it, or of a test picture with neither.
CAGE is the outline of all the colors a screen can show, GAIN spreads weak colors out, WAYS lights the way from each color to the next one along a line of the picture, and MATRIX is how brightness and color are taken apart.
A picture without color is a straight line up the middle. The color bars of the TV's SOURCE on TEST are eight points, joined where one bar meets the next.
The view is framed for the cage at GAIN 1 and holds, so with more GAIN the strong colors go out of it.
It is loose points, so it has no STL: PNG and GIF take it as it looks.

### Waveform 3-D

<!-- key: model.waveform3d -->
Waveform 3-D — the waveform monitor of the Video scopes with a depth, each point in the picture's color. Across is the picture's width, and height is brightness, black at the bottom.
DEPTH is what goes into the distance. On lines it is the picture's lines, the top one farthest, so from straight above you see the picture itself and from the front its waveform.
On rgb the waveforms of red, green and blue stand one behind the other, and on time those of the last seconds, the newest in front and the older ones thinner and darker.
It is of what the Video bay has on, or the camera, with the picture's effects on it, or of a test picture with neither.
MATRIX is how brightness is worked out from red, green and blue.
It is loose points, so it has no STL: PNG and GIF take it as it looks.

### Slow-scan TV

<!-- key: model.slowscan -->
Slow-scan TV — a picture drawn from sound, line by line, as radio amateurs send them. The module Slow scan, beside the Broadcast, sends what the Video bay has on and has the receiver's knobs.
Turn its SEND to robot36 and the picture comes in 37 seconds. A recording of a real transmission played on this machine is drawn as well.
What the rack does to the sound is done to the picture: with SOURCE of the Effects at all, try the tape, the crusher or the frequency shifter. Until a signal comes the screen is dark, and then the last picture stays.
It is a picture on a plane, which X, Y and Z turn and ZOOM brings nearer. It has no STL.

### Oscilloscope

<!-- key: model.oscilloscope -->
Oscilloscope — one beam on a tube with one phosphor, which a picture, a model or the sound steers.
INPUT on video draws what the Video bay has on line by line, the beam as bright as the picture is there. With nothing on it is a test picture.
On model the beam goes along the line of the model that MODEL of the module Inside has on, sharp and with no picture lines. That module turns and sizes it.
A model that is a solid or a picture has no line, and is drawn as its picture. The display BEAM says so.
On sound left moves the beam sideways and right up: it is the XY Scope with this tube's knobs. AXES, GAIN, WIN, LAG and SMTH are for the sound alone.
PHOS has the phosphors of the Style module, INT is how bright the beam is, FOCUS how sharp, and GRAT lights the graticule of ten by eight.
The Magnet of the Video bay throws this beam as well. With one phosphor there is no other color for it to land on. Speed of the beam does not change how bright it is.
It is seen from straight ahead, so X, Y, Z and ZOOM do nothing here. It has no STL.

### Transfer Function

<!-- key: model.xfer -->
Transfer Function — what the thing between two channels did to the sound.
Every other measurement here asks about ONE signal;
this one asks about the RELATIONSHIP between two, which is the question a system is actually tuned by.
Send a signal into a loudspeaker, a room, a filter or a cable, capture what comes back, and read what happened in between.
That is what a system-tuning rig does, and chaosrack already carries two channels end to end.

MAGNITUDE is the frequency response in dB — flat is a system that changed nothing.
PHASE is how far the output lags the input;
a pure DELAY is a phase that falls linearly with frequency, and the slope IS the delay, which is what the DLY readout fits and what gets dialed into a delay line to line a speaker up.
COHERENCE is the number that says whether to believe the other two: 1 means the output is fully explained by the input, and noise, a second source, a nonlinearity or a system that moved during the measurement all drive it down.
A dip in the magnitude with the coherence still high is the system;
the same dip with the coherence collapsed is the measurement giving up, and the curves are drawn together so the two can be told apart.

AVERAGING IS NOT OPTIONAL.
From a single window coherence is exactly 1 at every frequency — for any two signals whatever, including two unrelated noises — so a display built on one window is a row of perfect scores that means nothing.
AVG sets how many windows are folded in before the result is shown, and the curves are drawn only where the coherence clears COH and the stimulus actually reached the band.

REF says which channel is the reference, BAND how finely the bands are smoothed, RNGE the magnitude scale, SHOW which curves are drawn.
Feed it pink noise or the log sweep from a generator (its pink and swp waves).

SHOW at last draws the last measurement of the Console's Measure module, which needs one press, one microphone and no patching.
The curves that it kept are under it, each in the color of its slot. The middle of the magnitude is the newest curve's level from 500 Hz to 2 kHz, so the others stand as far over or under it as they were measured.
The phase is without the delay, which DLY shows. The coherence is how far each band stands out of the room's noise, and COH hides what does not. Only BAND, RNGE and COH matter here.

### RTA

<!-- key: model.rta -->
RTA — Octave Bands.
The real-time analyzer a room is measured with: the spectrum split into fractional-octave bands and shown as a bar per band.
A spectrogram shows every bin, which is right for watching sound move and wrong for asking what a room is doing to it — linearly spaced bins put nine-tenths of the picture above 2 kHz and squeeze the bass into a few pixels.
Bands of equal RATIO drawn at equal widths is a logarithmic frequency axis, which is how hearing is organized and how every acoustics standard reports.

BAND picks the width: 1/1 is a hi-fi graphic equalizer's ten, 1/3 is what room measurement and ISO use, and the two finer settings find a single narrow resonance — a 1/12-octave band is about 6% wide, roughly the ear's own resolution in the midrange.
The centers are the standard ones (ISO 266 / ANSI S1.11, the base-ten series), so a reading here is comparable with anybody else's.

FEED IT PINK NOISE from a generator's pink wave: fractional-octave bands get wider in hertz as they go up, so equal power per octave is what reads FLAT — a flat display on pink noise is the definition of a flat system, and it is the convention room measurement is done in.
White noise rises 3 dB per octave on the same display, which is the difference between the two and the reason pink is the one used.

TOP and RNGE place the scale in dBFS;
AVG is the meter's averaging, quick to rise and slow to fall as every level meter is;
HOLD is the peak-hold decay in dB per second, which is what makes the display readable on music rather than only on noise — music excites part of the band at a time and the held peaks are the envelope that accumulates into the answer.
SRC picks the channel.

### Spectrogram

<!-- key: model.spectrogram -->
Spectrogram — a scrolling short-time Fourier transform of the live audio: frequency up the plane, time scrolling right to left, magnitude as color.
It is a display inspired by Vanya Sergeev's audioprism, written in Go (github.com/0magnet/audioprism-go) and drawn here as a texture on a plane in the same 3-D pipeline as every other model, so it rotates and zooms like one — and the same texture can be painted onto other geometry with the skin switch.
Its controls in the model bank expose the whole chain: transform size, overlap, window function, channel, magnitude scale and limits.

### Custom Equations

<!-- key: model.custom -->
Custom Equations — type your own system.
The Equation module takes dx/dt, dy/dt and dz/dt (plus dw/dt for a 4-D system) as text and integrates them with forward Euler, the same way the classic attractors are stepped.
The iter switch under the monitor reads the same expressions as a discrete MAP instead — x = f(x,y,z) rather than x += dt·f(x,y,z) — which has no dt and no path between iterates, so it draws as a cloud of points the way Henon and Ikeda do.
The surf switch draws the surface where the first line is zero.
kind has these and one more, shape: x, y and z in terms of u and v. A shape is drawn and not run, and holds still. cos(3u), sin(2u) and sin(5u) are a curve, and with v in any line it is a surface, drawn as a net.
Each kind has an example to start with, which is there when you turn kind before typing.

There is no eval: expressions are tokenized, converted to RPN and interpreted over a small value stack, so nothing but arithmetic can run.
Grammar is + − × ÷ ^ with grouping and implicit multiplication (2x, 3(x+1)), the functions sin cos tan asin acos atan exp log ln sqrt abs sign sinh cosh tanh floor, the constants pi e tau, and the variables x y z w t, or u and v in a shape.
Any other name becomes a free parameter and is auto-exposed as its own knob.

### Recurrence Plot

<!-- key: model.recurrence -->
Recurrence Plot — the picture of when a signal returns to where it has already been (J.-P. Eckmann, S. O. Kamphorst and D. Ruelle, "Recurrence Plots of Dynamical Systems", 1987).
Time runs along both axes, and the cell (i, j) is lit when the two samples are within ε of each other, so the main diagonal is always lit and everything else says how the signal repeats.
A steady tone draws unbroken diagonals spaced by its period;
a chaotic or noisy source breaks them into short segments;
a held sound is a solid block, and the instant the source changes is an edge running across the square.

SRC picks what is being plotted:
audio is the raw samples,
embed is the Takens delay vector (s, s−τ, … s−(m−1)τ) of that same audio — the reconstructed phase space a recurrence plot is properly defined on, which removes the anti-diagonals a scalar signal shows because sin t equals sin(T/2 − t) —
and traj is the most recent attractor's own trajectory, the way the Bifurcation explorer picks its system.
τ is the Takens mode's own τ knob, so its MEAS button measures the delay for this plot too, and m is the embedding dimension.

WIN is how much history the square covers: milliseconds for the audio sources, tenths of that in the system's own time units for a trajectory.
ε is the threshold as a fraction of the source's scale — full scale for audio, the attractor's own diameter for a trajectory, which is what makes one default readable across systems that differ in width by fifty times.
It is never taken from the current level, deliberately: a threshold that follows the music makes the plot's density pulse with it instead of describing it.

RQA reads the picture back as three numbers — RR, the percentage lit and the number to turn ε by;
DET, the share of that lying on diagonals, which is what separates a system from noise;
and LAM, the share on verticals, which is states it sat in rather than passed through.
Drawn as a texture on a square plane in the same 3-D pipeline as every other model.

### Bifurcation Explorer

<!-- key: model.bifurcation -->
Bifurcation Explorer — the fig-tree diagram, computed live.
One parameter of the most recent flow mode sweeps its whole knob range across the x axis;
each column integrates the system fresh at that value and plots the local maxima of z.
Thin branches are periodic orbits, fan-outs are period-doubling cascades, filled bands are chaos — the route between them is the route to chaos.
Pick the swept parameter on the sweep selector in the model bank, with drive beside it;
visit an attractor and tune it to change the source system.

### Fractal Flame

<!-- key: model.flame -->
Fractal Flame — a point thrown from place to place by a few simple maps, one of them picked at random every time, and where it has been shown as light.
Each map turns, stretches and moves the plane, and then bends it by a blend of curves. Every place the point comes to is counted, and the picture is as bright there as the logarithm of the count, which shows the fine threads beside the bright ones. Every map has a color, and the point takes on a little of it with each throw.
form picks one of eight flames made for this rack, and morph takes it to the next. vari and bend bend all its maps by one more curve, apart and turn move and turn them, and sym repeats the flame round its middle.
A turned knob begins the picture again, coarse at once, and it fills in within a few seconds. Then it stands: it moves only as a knob does. The dice always fall the same way, so the same settings make the same picture, and all of the knobs can be turned from the sound on the Mod matrix.
Its sound on Model Out is the first 64 places the point comes to, round and round: a steady tone at rest, and another for every setting.
The algorithm is Scott Draves's, written here from S. Draves and E. Reckase, "The Fractal Flame Algorithm" (2008).

### Poincaré Section

<!-- key: model.poincare -->
Poincaré Section — the continuous flow read as a discrete point set.
The most recent flow mode is integrated privately and sampled only where it pierces a plane, going one way through it;
what is left is the cross-section of the attractor, and the sheets that are invisible in the tangle are the whole picture here.

AXIS and POS place the plane (POS is a fraction of the attractor's own reach along that axis, so 0 is through the middle whatever the system's size);
DIR chooses which way through it counts.
On the Duffing ring POS 0 is not the middle but θ = 0 itself, so the default section there is its stroboscopic map.
One way is the default, and it is not a preference: a bounded flow that goes up through a plane has to come back down through it, so keeping both superimposes two different sections and the return map stops being a function.

VIEW picks the picture — PLANE draws the crossings where they physically are, FLAT lays the section out face on in the plane's own coordinates, and MAP is the FIRST-RETURN MAP: each crossing plotted against the next one.
That last is where the route to chaos is legible — a periodic orbit is a handful of dots, a period-doubling is that set doubling, and a chaotic attractor is a single-humped curve, which is the logistic map's parabola surfacing inside a differential equation.
The dotted 45° line is y = x, where the map's fixed points are.

The crossing point is INTERPOLATED between the two samples that straddle the plane rather than snapped to the nearer of them — snapping smears the section by up to half a step of arc, which on these attractors is the same size as the gap between the sheets it is supposed to show.

The same section is available as an overlay on any flow: the S button on LINE (Display), or ON on AXIS in the model bank.

### Hénon Map

<!-- key: model.henon -->
Hénon map (M. Hénon, "A two-dimensional mapping with a strange attractor", 1976) — the example that showed a strange attractor needs neither a flow nor three dimensions, only a stretch and a fold.
Zoom in anywhere on a filament and it resolves into more filaments: locally a line crossed with a Cantor set.
Its Jacobian determinant is −b, so area contracts by exactly b every iterate no matter where you are.

```text
x' = 1 − a·x² + y
y' = b·x
```

### Ikeda map (K. Ikeda, 1979)

<!-- key: model.ikeda -->
Ikeda map (K. Ikeda, 1979) — light circulating in a nonlinear optical cavity, where each pass rotates the complex field by an amount that depends on its own intensity.
That intensity-dependent rotation is the whole mechanism: the more energetic part of the beam turns further, and the attractor's hook is the result.

```text
t = 0.4 − 6/(1 + x² + y²)
x' = 1 + u·(x·cos t − y·sin t)
y' = u·(x·sin t + y·cos t)
```

### Clifford attractor (Clifford Pickover)

<!-- key: model.clifford -->
Clifford attractor (Clifford Pickover) — a trigonometric map with no physical derivation, kept because of what it draws.
Every parameter change reshapes it entirely, which makes the four knobs worth turning slowly.

```text
x' = sin(a·y) + c·cos(a·x)
y' = sin(b·x) + d·cos(b·y)
```

### Peter de Jong attractor

<!-- key: model.dejong -->
Peter de Jong attractor — the same idea as Clifford's with the terms paired differently, and a different family of figures for it.
Four knobs, an enormous space of shapes, and no way to predict which you will get.

```text
x' = sin(a·y) − cos(b·x)
y' = sin(c·x) − cos(d·y)
```

### Gumowski-Mira Map

<!-- key: model.mira -->
Gumowski-Mira map (I. Gumowski and C. Mira, CERN, 1980) — written to study how a particle beam drifts turn after turn around an accelerator ring, and it produces organic, almost biological figures that look nothing like their origin.
The shared nonlinearity g is applied twice per iterate, to x and then to the NEW x.
Unlike the others here it is QUASI-PERIODIC at these settings rather than chaotic: the curves it draws are invariant curves the orbit winds around forever, not a fractal dust.
Two orbits started a hair apart drift apart slowly instead of separating exponentially, which is why the figure looks woven rather than sprayed.

```text
g(v) = μ·v + 2(1−μ)·v²/(1+v²)
x' = y + a(1 − b·y²)·y + g(x)
y' = −x + g(x')
```

### Tinkerbell map

<!-- key: model.tinkerbell -->
Tinkerbell map — a quadratic map of the plane whose orbit sweeps a curved, wing-like region.
Bounded only for a narrow band of parameters;
push the knobs and it escapes to infinity, which the renderer catches and reseeds rather than drawing NaNs.

```text
x' = x² − y² + a·x + b·y
y' = 2·x·y + c·x + d·y
```

### Hopalong

<!-- key: model.hopalong -->
Hopalong — Barry Martin's map of the plane, made famous by A. K. Dewdney's Computer Recreations column (Scientific American, September 1986).
It preserves area, so despite the usual name it attracts nothing: the figure is the footprint of one orbit from the origin, and other starting points draw other figures.
The defaults (a −30, b 2, c −40) keep Dewdney's rings and are chaotic; his own −55, −1, −42 draw an orbit that is regular.
It fills in slowly, a few thousand points a frame; a long trail, or the density view (Display, POINTS D), brings out the whole figure.
The orbit goes farther out for as long as it runs. What is drawn is its first TRAIL points, so that the figure stands still; the density view lets it run on.

```text
x' = y − sgn(x)·√|b·x − c|
y' = a − x
```

### Chirikov Standard Map

<!-- key: model.standardmap -->
Chirikov standard map (B. Chirikov, 1979) — the canonical AREA-PRESERVING map, and the one system here with no attractor at all.
A kicked rotor: each iterate kicks the momentum by K·sin θ and lets the angle advance.
Because area is preserved nothing contracts onto anything, so it is drawn as an ensemble of orbits rather than one — a single orbit would trace its own invariant curve and tell you nothing about the rest.
Turn K up and watch the intact curves break into a chaotic sea with islands of stability stranded in it;
near K ≈ 0.9716 the last curve spanning the phase space goes, and orbits can wander in momentum without bound.

```text
p' = p + K·sin θ
θ' = θ + p'   (both mod 2π)
```

### Logistic Map

<!-- key: model.logisticmap -->
Logistic Map — the simplest path to chaos: next year's population from this year's, when there is room for only so many. Robert May made it famous in 1976.
A map of one number is a dull picture alone, so this one is drawn at many values of its constant side by side: r in the middle, up to SPAN less on the left and SPAN more on the right. Each column is where one of them settles. One line doubles into two, four, eight and so on, then comes chaos, with calm windows in it.

```text
x' = x
y' = (r + span·x)·y·(1 − y)
```

Source: R. M. May, Simple mathematical models with very complicated dynamics, Nature 261 (1976), pages 459 to 467.

### Tent Map

<!-- key: model.tentmap -->
Tent Map — stretch a line to μ times its length and fold it over in the middle. It is chaotic as soon as μ is over 1, with none of the calm windows of the logistic map.
It is drawn as the Logistic Map is, from μ less SPAN on the left to μ and SPAN on the right.

```text
x' = x
y' = (μ + span·x)·min(y, 1 − y)
```

Source: Wikipedia, Tent map.

### Ricker Map

<!-- key: model.rickermap -->
Ricker Map — how many fish come back, given how many spawned, by W. E. Ricker in 1954. Too many spawning at once leave few young, so the numbers can swing and turn chaotic.
It is drawn as the Logistic Map is, from r less SPAN on the left to r and SPAN on the right.

```text
x' = x
y' = y·exp(r + span·x/3 − y)
```

Source: W. E. Ricker, Stock and Recruitment, Journal of the Fisheries Research Board of Canada 11 (1954), pages 559 to 623.

### Mouse Map

<!-- key: model.mousemap -->
Mouse Map — a bell curve used over and over, also called the Gauss map. Drawn at many β side by side it can look like a mouse. Its doublings undo themselves again on the right.
It is drawn as the Logistic Map is, from β less SPAN on the left to β and SPAN on the right.

```text
x' = x
y' = exp(−α·y²) + β + span·x
```

Source: Wikipedia, Gauss iterated map.

### Chebyshev Map

<!-- key: model.chebyshevmap -->
Chebyshev Map — an angle multiplied by a, seen as its cosine. For a whole number a it is Chebyshev's polynomial, and over 1 it is chaotic at once, the more the larger a is.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = cos((a + span·x)·arccos y)
```

Source: T. Geisel and V. Fairen, Statistical properties of chaos in Chebyshev maps, Physics Letters A 105 (1984), pages 263 to 266.

### Circle Map

<!-- key: model.circlemap -->
Circle Map — a pointer that goes on by Ω of a turn at each step, and is pushed by K depending on where it is. V. I. Arnold studied it. It locks onto simple fractions of a turn, and pushed harder it is chaotic.
It is drawn as the Logistic Map is, from K less SPAN on the left to K and SPAN on the right.

```text
x' = x
y' = y + Ω + (K + span·x)/2π·sin(2π·y)   mod 1
```

Source: Wikipedia, Arnold tongue.

### Cubic Map

<!-- key: model.cubicmap -->
Cubic Map — alike above and below 0. At first a start stays on its own side, and at a certain a the two halves join.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right. Every other column starts below 0.

```text
x' = x
y' = (a + span·x)·y·(1 − y²)
```

Source: T. D. Rogers and D. C. Whitley, Chaos in the cubic mapping, Mathematical Modelling 4 (1983), pages 9 to 25.

### Pinchers Map

<!-- key: model.pinchersmap -->
Pinchers Map — from a study of chaos in networks of artificial neurons that no small change can break. Its figure over s has two claws.
It is drawn as the Logistic Map is, from s less SPAN on the left to s and SPAN on the right.

```text
x' = x
y' = |tanh((s + span·x)·(y − c))|
```

Source: A. B. Potapov and M. K. Ali, Robust chaos in neural networks, Physics Letters A 277 (2000), pages 310 to 322.

### Rational Map (1D)

<!-- key: model.rationalline -->
Rational Map (1D) — found in 2004 by a program that let equations evolve. One hump that goes far out and is thrown back.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = 1/(0.1 + y²) − (a + span·x/8)·y
```

Source: J. Lu and others, 2004, as quoted by E. Zeraoulia and J. C. Sprott, International Journal of Bifurcation and Chaos 21 (2011), https://doi.org/10.1142/S0218127411028325.

### Intermittency Map

<!-- key: model.intermittencymap -->
Intermittency Map — two lines, one that creeps upward just above the diagonal and one that throws it back down. The smaller ε is, the longer the calm stretches between the outbursts, which is called intermittency.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = ε + y + (1 − ε − A)·(y/A)²   for y ≤ A
     (y − A)/(1 − A)   for y > A
A = a + span·x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite162.html. He names where he has it from, which we haven't read.

### Piecewise Map

<!-- key: model.piecewisemap -->
Piecewise Map — four straight lines up and down, two steep and two less so, whose place a sets. Every start goes everywhere, evenly, whatever a is, so the figure is a full rectangle.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = u/A   for u < A
     (u − A)/(½ − A)   for u ≥ A
u = min(y, 1 − y),  A = a + span·x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite163.html. He names where he has it from, which we haven't read.

### Iterative Sine Map

<!-- key: model.iterativesine -->
Iterative Sine Map — a sine of one over y, which goes up and down without end near 0. Calm windows open in it, two of them wide ones.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = sin((a + span·x)·π/y)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite164.html. He names where he has it from, which we haven't read.

### Ricker-Clark Map

<!-- key: model.rickerclark -->
Ricker-Clark Map — Ricker's map of a fish stock where a part b of the old ones lives on into the next year.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = b·y + (1 − b)·y·exp((a + span·x/5)·(1 − y))
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite172.html. He names where he has it from, which we haven't read.

### Ricker-Schreiber Map

<!-- key: model.rickerschreiber -->
Ricker-Schreiber Map — Ricker's map where few animals have trouble finding a mate. Too few, and they die out: turn a up to 5 and the right side of the figure is empty.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = b·y/(1 + b·y) · y·exp((a + span·x/3)·(1 − y))
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite173.html. He names where he has it from, which we haven't read.

### Bellows Map

<!-- key: model.bellowsmap -->
Bellows Map — insects that are more in each other's way the more there are. b is how suddenly that sets in.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = (a + span·x/4)·y/(1 + y^b)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite174.html. He names where he has it from, which we haven't read.

### Varley-Gradwell-Hassell Map

<!-- key: model.vghmap -->
Varley-Gradwell-Hassell Map — insects again: they multiply freely up to a number c, and above it the losses set in at once, the more the larger b is. G. C. Varley, G. R. Gradwell and M. P. Hassell's.
It is drawn as the Logistic Map is, from b less SPAN on the left to b and SPAN on the right.

```text
x' = x
y' = a·y   for y ≤ c
     a·y^(1 − b − span·x/2)   for y > c
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite175.html. He names where he has it from, which we haven't read.

### Avrutin-Schanz Map

<!-- key: model.avrutinschanz -->
Avrutin-Schanz Map — a line that goes down by a at each step, and below 0 is thrown up again to near c.
It is drawn as the Logistic Map is, from c less SPAN on the left to c and SPAN on the right.

```text
x' = x
y' = b·y + c + span·x   for y < 0
     y − a   for y ≥ 0
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite177.html. He names where he has it from, which we haven't read.

### Squared Sine Logistic Map

<!-- key: model.sinelogistic -->
Squared Sine Logistic Map — the Logistic Map with a sine squared added to it, which gives its hump a dent. Chaos comes and goes twice over a.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = (a + span·x)·y·(1 − y) + b·sin²(2πy)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite180.html. He names where he has it from, which we haven't read.

### Schuster Map

<!-- key: model.schustermap -->
Schuster Map — a line that leaves 0 very slowly and goes round when it is past 1. With a at 1 it is the map he has as Schuster's, and with others the one he has as Pomeau and Manneville's. The larger p, the longer it stays near 0.
It is drawn as the Logistic Map is, from z less SPAN on the left to z and SPAN on the right.

```text
x' = x
y' = y + a·y^(p + span·x), without its whole part
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite185.html. He names where he has it from, which we haven't read.

### Glendinning Map

<!-- key: model.glendinningmap -->
Glendinning Map — a slope on one side of 0 and a square root on the other, which is steep without end where it begins. It stands for something that just touches a wall as it swings.
It is drawn as the Logistic Map is, from c less SPAN on the left to c and SPAN on the right.

```text
x' = x
y' = c + 2·span·x + a·y   for y < 0
     c + 2·span·x − b·√y   for y ≥ 0
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite186.html. He names where he has it from, which we haven't read.

### Wavelet Map

<!-- key: model.waveletmap -->
Wavelet Map — a hump between two dips, moved aside by a. Over a it branches and closes again in bubbles; turn b from 1 up to 3 to see them come.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = b·(1 − y²)·exp(−(y + a + span·x/2)²/2)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite195.html. He names where he has it from, which we haven't read.

### Wada-Kitatsuji-Nishio Map

<!-- key: model.wadamap -->
Wada-Kitatsuji-Nishio Map — an odd curve of the fifth degree with four humps. Turn c down to 3.5 and a up to 8 for other bands.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = (a + span·x)·y⁵ − b·y³ + c·y
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite196.html. He names where he has it from, which we haven't read.

### Double Tent Map

<!-- key: model.datmap -->
Double Tent Map — two tents, one above 0 and one hung below it. Up to a = 2 the point stays in the tent it began in, and past it, it goes between the two.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = 1 − (a + span·x)·|y − ½|   for y ≥ 0
     −1 + (a + span·x)·|y + ½|   for y < 0
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite201.html. He names where he has it from, which we haven't read.

### Sine Square Map

<!-- key: model.sinesquaremap -->
Sine Square Map — a sine squared, a times as high and moved aside by b.
It is drawn as the Logistic Map is, from a less SPAN on the left to a and SPAN on the right.

```text
x' = x
y' = (a + span·x/2)·sin²(y − b)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite203.html. He names where he has it from, which we haven't read.

### Lozi Map

<!-- key: model.lozi -->
Lozi Map — Hénon's map with the bend made a fold: |x| stands where x² was. R. Lozi gave it in 1978, and its strange attractor of straight pieces was the first of the kind to be proved.

```text
x' = 1 − a·|x| + y
y' = b·x
```

Source: R. Lozi, Un attracteur étrange (?) du type attracteur de Hénon, Journal de Physique Colloques 39 (1978), C5, pages 9 and 10.

### Multifold Hénon Map

<!-- key: model.multifold -->
Multifold Hénon Map — Hénon's map with a sine for the bend, so that it folds again and again. The larger a is, the more folds.

```text
x' = 1 − a·sin x + b·y
y' = x
```

Source: E. Zeraoulia and J. C. Sprott, A Two-dimensional Discrete Mapping with C∞ Multifold Chaotic Attractors, Electronic Journal of Theoretical Physics 5, number 17 (2008), pages 111 to 124.

### Minimal Quadratic Map

<!-- key: model.minimalmap -->
Minimal Quadratic Map — as few terms as Hénon's map, but the bend acts on the value before last. It goes to chaos by way of loops that fray, and not by doubling.

```text
x' = 1 − a·y² + b·x
y' = x
```

Source: E. Zeraoulia and J. C. Sprott, A minimal 2-D quadratic map with quasi-periodic route to chaos, International Journal of Bifurcation and Chaos 18 (2008), pages 1567 to 1577.

### Duffing Map

<!-- key: model.duffingmap -->
Duffing Map — a map that behaves as the driven Duffing oscillator does, seen once in each round of its drive. It is also called the Holmes map.

```text
x' = y
y' = −b·x + a·y − y³
```

Source: P. Holmes, A nonlinear oscillator with a strange attractor, Philosophical Transactions of the Royal Society A 292 (1979), pages 419 to 448.

### Maynard Smith Map

<!-- key: model.maynardsmith -->
Maynard Smith Map — a population held back by how many there were a generation ago, from J. Maynard Smith's book of 1968.

```text
x' = y
y' = a·y + b − x²
```

Source: J. Maynard Smith, Mathematical Ideas in Biology (1968).

### Forced Hénon Map

<!-- key: model.forcedhenon -->
Forced Hénon Map — Hénon's map pushed in a rhythm that never fits its own: the push goes on by the golden ratio of a turn at each step. That phase is Y, so the figure is seen unrolled along it.

```text
x' = a − x² + z + ε·cos(2π·y)
y' = y + (√5 − 1)/2   mod 1
z' = b·x
```

Source: A. Yu. Jalnine, S. P. Kuznetsov and A. H. Osbaldestin, Dynamics of small perturbations of orbits on a torus in a quasiperiodically forced 2D dissipative map, arXiv:nlin/0506047.

### Modified Lozi Map

<!-- key: model.modifiedlozi -->
Modified Lozi Map — the Lozi Map with y² taken from |x|. Its attractor is a narrow arrowhead.

```text
x' = 1 + a·(|x| − y²) + y
y' = b·x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite55.html. He names where he has it from, which we haven't read.

### Marotto-Lorenz Map

<!-- key: model.marottolorenz -->
Marotto-Lorenz Map — the Logistic Map with its step given the last two values mixed, a of one and b of the other. A sail with threads that cross.

```text
x' = (1 − a·x − b·y)·(a·x + b·y)
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite129.html. He names where he has it from, which we haven't read.

### Business Cycle Map

<!-- key: model.businesscycle -->
Business Cycle Map — an economy's ups and downs: x is the income and y its growth, which feeds itself and is held back by its own cube. Eight islands of chaos at first; b at 0.5 joins them to a ragged ring.

```text
x' = x + y
y' = a·y − (a + 1)·y³ − b·x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite182.html. He names where he has it from, which we haven't read.

### Belykh Map (Signs)

<!-- key: model.belykhline -->
Belykh Map (Signs) — a step of 1 up or down, by which side of 0 x is on, and straight lines for the rest. V. N. Belykh's other map.

```text
x' = sgn x − a·x + b·y
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite200.html. He names where he has it from, which we haven't read.

### Kaneko's Map

<!-- key: model.kanekolozi -->
Kaneko's Map — K. Kaneko's map with a fold for its bend, a square of four woven bands. His other, with a square in place of the fold, is the Maynard Smith Map in other units, at a 0.3 and b 1.

```text
x' = a·x + (1 − a)·(1 − d·|y|)
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut5/Seite18.html. He names where he has it from, which we haven't read.

### Svensson

<!-- key: model.svensson -->
Svensson — Johnny Svensson's variation of Peter de Jong's map: bands of silk folded over each other.

```text
x' = d·sin(a·x) − sin(b·y)
y' = c·cos(a·x) + cos(b·y)
```

Source: Paul Bourke, Peter de Jong Attractors, https://paulbourke.net/fractals/peterdejong/.

### Bedhead

<!-- key: model.bedhead -->
Bedhead — Ivan Emrich's map, hair that has been slept on. Small turns of a and b comb it quite differently.

```text
x' = y·sin(x·y/b) + cos(a·x − y)
y' = x + sin(y)/b
```

Source: the source code of JWildfire, and of dysts.

### Popcorn

<!-- key: model.popcorn -->
Popcorn — Clifford Pickover's map. A point creeps along by small steps h, and the tangents throw it about, so that it draws rows of curls.
It wanders for as long as it runs. What is drawn is its first TRAIL points, so that the figure stands still.

```text
x' = x − h·sin(y + tan(c·y))
y' = y − h·sin(x + tan(c·x))
```

Source: C. A. Pickover's formula in the documentation of Fractint.

### Martin's Sine Map

<!-- key: model.martinmap -->
Martin's Sine Map — Barry Martin's other map, beside Hopalong. Close to a = π it lays out a carpet of small rings that grows for as long as it runs.
What is drawn is its first TRAIL points, so that the figure stands still.

```text
x' = y − sin x
y' = a − x
```

Source: Barry Martin's formula in the documentation of Fractint.

### Pickover (3D)

<!-- key: model.pickoverspace -->
Pickover (3D) — Clifford Pickover's map of three numbers, from his book of 1990. Turn the view: it is a body of folded sheets.

```text
x' = sin(a·y) − z·cos(b·x)
y' = z·sin(c·x) − cos(d·y)
z' = sin x
```

Source: C. A. Pickover, Computers, Pattern, Chaos and Beauty (1990), as in the documentation of Fractint.

### Kakadu Map

<!-- key: model.kakadumap -->
Kakadu Map — Barry Martin's map of 1987 with the crest of a cockatoo, which is what the German name means.

```text
x' = y·(1 + sin(a·x)) − b·√|x|
y' = c − x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut5/Seite14.html. He names where he has it from, which we haven't read.

### Popcorn (Square)

<!-- key: model.popcornsquare -->
Popcorn (Square) — Pickover's popcorn without the memory of where it was: both numbers are new at each step. It fills a square with a plaid, and a sets how large.

```text
x' = a·sin(y + tan(b·y))
y' = a·sin(x + tan(b·x))
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite61.html. He names where he has it from, which we haven't read.

### Sine Map (2D)

<!-- key: model.sinedelay -->
Sine Map (2D) — a sine of the value before last and a part of the last one. At a 2 it is a closed curve, and further up it tears into veils.

```text
x' = y
y' = a·sin x + b·y
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite114.html. He names where he has it from, which we haven't read.

### Cao-Lai Map

<!-- key: model.caolai -->
Cao-Lai Map — the Logistic Map across, which drives a sine upward. The larger b, the higher it is thrown; at 1.5 nearly all lies on the line y = 0. Named by Meier after the authors of a paper on it.

```text
x' = a·x·(1 − x)
y' = b/2π·x·sin(2πy)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite120.html. He names where he has it from, which we haven't read.

### Nishikawa-Kaneko Map

<!-- key: model.nishikawakaneko -->
Nishikawa-Kaneko Map — the Logistic Map with a sine added to it whose turns never fit its own steps. The curve is torn at every place and yet isn't chaotic: its Lyapunov exponent is below 0. At b 0.1 it is still smooth.

```text
x' = a·x·(1 − x) + b·sin(2πy)
y' = y + (√5 − 1)/2, without its whole part
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite122.html. He names where he has it from, which we haven't read.

### Sine Sine Map

<!-- key: model.sinesine -->
Sine Sine Map — the difference of two sines, of the last value and of the one before. a 1.6 to 6 gives other veils.

```text
x' = sin x − sin(a·y)
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite187.html. He names where he has it from, which we haven't read.

### Serpentine Map

<!-- key: model.serpentinemap -->
Serpentine Map — two numbers that know nothing of each other, each stretched by 2ᵃ and folded back. Made to scramble pictures, so it fills its rectangle nearly evenly; at a 3.5 only two lines are left.

```text
x' = arctan(cot(2ᵃ·x))
y' = sin(2ᵃ·y)·cos(2ᵃ·y)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite188.html. He names where he has it from, which we haven't read.

### Cross Chaotic Map

<!-- key: model.crosschaotic -->
Cross Chaotic Map — a parabola and a Chebyshev curve, each fed with what the other gave. Also made to scramble pictures. It fills a square.

```text
x' = 1 − a·y²
y' = cos(b·arccos x)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite189.html. He names where he has it from, which we haven't read.

### Burgers Map

<!-- key: model.burgersmap -->
Burgers Map — made from J. M. Burgers's simple model of a swirling fluid. Its picture has a ring, a line and the way back between them.

```text
x' = a·x − y²
y' = b·y + x·y
```

Source: R. R. Whitehead and N. Macdonald, A chaotic mapping that displays its own homoclinic structure, Physica D 13 (1984), pages 401 to 407.

### Rational Map (2D)

<!-- key: model.rationalplane -->
Rational Map (2D) — two loops that the point changes between. It is one of the simplest maps with a fraction in it that are chaotic, for a from about 3 to 4.

```text
x' = −a·x/(1 + y²)
y' = x + b·y
```

Source: E. Zeraoulia and J. C. Sprott, On the dynamics of a new simple 2-D rational discrete mapping, International Journal of Bifurcation and Chaos 21 (2011), https://doi.org/10.1142/S0218127411028325.

### Sinai Map

<!-- key: model.sinaimap -->
Sinai Map — a square stretched, cut and laid on itself again, and a little bent. With δ at 0 the point is spread evenly over the square, and with more it gathers in threads.

```text
x' = x + y + δ·cos(2π·y)   mod 1
y' = x + 2·y   mod 1
```

Source: Ya. G. Sinai, Gibbs measures in ergodic theory, Russian Mathematical Surveys 27 (1972), pages 21 to 69.

### Joshi-Blackmore Map

<!-- key: model.joshiblackmore -->
Joshi-Blackmore Map — each step turns the point round the middle and moves it out or in, less and less the farther it is. With a turn that never closes, the rings it is chaotic on are filled all round.
TURN is the part of a full turn, as it opens the golden ratio's.

```text
x' = a·exp(−x² − y²)·(x·cos(2π·turn) − y·sin(2π·turn))
y' = a·exp(−x² − y²)·(x·sin(2π·turn) + y·cos(2π·turn))
```

Source: Y. Joshi and D. Blackmore, Strange Attractors for Asymptotically Zero Maps, arXiv:1310.5417. The paper's line for y repeats the signs of its line for x, which would be no turn. Here it is the turn its text describes.

### Kaplan-Yorke Map

<!-- key: model.kaplanyorke -->
Kaplan-Yorke Map — x doubles and forgets, and y remembers a part α of itself and adds a wave. J. Kaplan and J. Yorke used it to show how the dimension of an attractor follows from its exponents.
A computer doubles a number exactly, and after some fifty times has no digits left, so here it is 1.99999999.

```text
x' = 2·x   mod 1
y' = α·y + cos(4π·x)
```

Source: J. L. Kaplan and J. A. Yorke, Chaotic behavior of multidimensional difference equations, Lecture Notes in Mathematics 730 (1979), pages 204 to 227.

### Baker's Map

<!-- key: model.bakermap -->
Baker's Map — dough rolled out to twice its length, cut, and laid one half on the other. With a below 1 it gets thinner too, and becomes layers of layers. With a at 1 it fills the square.
A computer doubles a number exactly, and after some fifty times has no digits left, so here it is 1.99999999.

```text
x' = 2·x   mod 1
y' = (a·y + ⌊2·x⌋)/2
```

Source: Wikipedia, Baker's map.

### Zaslavskii Map

<!-- key: model.zaslavskii -->
Zaslavskii Map — something that turns, is slowed by r and gets a kick ε once in each step. G. M. Zaslavskii gave it in 1978 as the simplest case of a strange attractor. X is the angle, eight to a turn so that the figure is not too narrow, and Y how much faster it turns.
The published r is 2. At 0.6, as it opens, more of its layers are apart.

```text
x' = x + 8·ν·(1 + μ·(y + ε·cos(2π·x/8)))   mod 8,   μ = (1 − exp(−r))/r
y' = exp(−r)·(y + ε·cos(2π·x/8))
```

Source: G. M. Zaslavskii, The simplest case of a strange attractor, Physics Letters A 69 (1978), pages 145 to 147, as in Wikipedia.

### Forced Logistic Map

<!-- key: model.forcedlogistic -->
Forced Logistic Map — the logistic map whose constant is moved in a rhythm that never fits its own. As it opens it is something in between: its figure is a fractal, and yet two starts close together stay together. Such an attractor is called strange and not chaotic.
Y is the rhythm's phase. With more ε or α it turns chaotic.

```text
x' = α·(1 − ε·cos(2π·y))·x·(1 − x)
y' = y + (√5 − 1)/2   mod 1
```

Source: J. F. Heagy and S. M. Hammel, The birth of strange nonchaotic attractors, Physica D 70 (1994), pages 140 to 153, as in arXiv:nlin/0208028.

### Coupled Logistic Maps

<!-- key: model.coupledlogistic -->
Coupled Logistic Maps — two populations of the logistic map, one on X and one on Y, with a part ε of each going over to the other. With enough of it they fall into step, and the figure is a line.

```text
x' = (1 − ε)·r·x·(1 − x) + ε·r·y·(1 − y)
y' = (1 − ε)·r·y·(1 − y) + ε·r·x·(1 − x)
```

Source: K. Kaneko, Progress of Theoretical Physics 69 (1983), pages 1427 to 1442, as in arXiv:1512.08947.

### Metzler Map

<!-- key: model.metzlermap -->
Metzler Map — two parabolas that each lean on the other, a flow taken in steps that are too long, h. An ellipse with a cone in it.

```text
x' = x + h·(x − x² + y)
y' = y + h·(y − y² + x)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut5/Seite12.html. He names where he has it from, which we haven't read.

### Lauwerier Map

<!-- key: model.lauweriermap -->
Lauwerier Map — a hook of threads after H. A. Lauwerier.

```text
x' = y
y' = x − y + a·x·y − b·y²
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut5/Seite15.html. He names where he has it from, which we haven't read.

### Knitting Map

<!-- key: model.knitmap -->
Knitting Map — turns about three places, by which side x is on or whether it is near 0: two rings knitted together. Meier calls it Strick, knitting.

```text
x' = a·x − b·y + (1 − a)·s
y' = b·x + a·y − b·s
s = 2x, but no less than −1 and no more than 1
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut5/Seite24.html. He names where he has it from, which we haven't read.

### Hourglass Map

<!-- key: model.hourglassmap -->
Hourglass Map — the last value times a, less the square of the one before: an hourglass, tied in the middle.

```text
x' = x·(a − y²)
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite71.html. He names where he has it from, which we haven't read.

### Sunflower Map

<!-- key: model.sunflowermap -->
Sunflower Map — a fraction of the last two values. The petals open and close with a, from −1.9 to −1.3.

```text
x' = (a + b·x)·(x + y)/(1 + c·x² + d·y²)
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite72.html. He names where he has it from, which we haven't read.

### Flames Map

<!-- key: model.flamesmap -->
Flames Map — each of the last two values is held back by the square of the other. Four long flames and small ones between.

```text
x' = a·x/(1 + y²) − y/(1 + x²)
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite73.html. He names where he has it from, which we haven't read.

### Ushiki Map

<!-- key: model.ushikimap -->
Ushiki Map — two kinds of animal, each a Logistic Map, in each other's way. S. Ushiki's. The two bands touch or part as b turns.

```text
x' = (a − x − b·y)·x
y' = (c − y − d·x)·y
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite74.html. He names where he has it from, which we haven't read.

### Wu-Yang Map

<!-- key: model.wuyangmap -->
Wu-Yang Map — two Logistic Maps that feed each other, the second with what the first has just become. A horn with veils in it.

```text
x' = r·(3y + 1)·x·(1 − x)
y' = r·(3x' + 1)·y·(1 − y)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite152.html. He names where he has it from, which we haven't read.

### Provenzale-Balmforth Map

<!-- key: model.provenzale -->
Provenzale-Balmforth Map — a Logistic Map x at its wildest, which sets the strength of another, y. With b small, y is nearly 0 for long times and then breaks out, which is called on-off intermittency. Named by Meier after the authors of a paper on it. His x and y are the other way round.

```text
x' = 4x·(1 − x)
y' = (a·x + b)·y·(1 − y)
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite194.html. He names where he has it from, which we haven't read.

### Belykh Map

<!-- key: model.belykhmap -->
Belykh Map — the plane cut by a slanted line, with each side drawn in across and stretched upward about its own corner. V. N. Belykh's.

```text
x' = a·x,  y' = b·y   for L ≤ 0
x' = a·(x − 1) + 1,  y' = b·(y − 1) + 1   for L > 0
L = k·(2x − 1) + 2y − 1
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite199.html. He names where he has it from, which we haven't read.

### Rulkov Map

<!-- key: model.rulkovmap -->
Rulkov Map — a nerve cell in two lines, by N. F. Rulkov: x is its voltage, and y changes a thousand times more slowly. At a 4.1 it fires in bursts, seen here as a band along the top; at 2.2 it only swings.

```text
x' = a/(1 + x²) + y
y' = y − b·x − c
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite207.html. He names where he has it from, which we haven't read.

### Strelkova-Anishchenko Map

<!-- key: model.strelkovamap -->
Strelkova-Anishchenko Map — two parabola maps, one on X and one on Y, each drawn toward the other by b times how far apart they are. V. S. Anishchenko and G. I. Strelkova, 1998, in a paper on attractors that are irregular but not quite strange.
A is how high the parabolas are. The equations are as J. Meier's pages print them.

```text
x' = 1 − ax² + b(y − x)
y' = 1 − ay² + b(x − y)
```

Source: V. S. Anishchenko and G. I. Strelkova, Irregular attractors, Discrete Dynamics in Nature and Society 2 (1998), pages 53 to 72, https://doi.org/10.1155/s1026022698000041.

### Gingerbreadman

<!-- key: model.gingerbread -->
Gingerbreadman — a simple fold that keeps area, by R. L. Devaney. One orbit fills the figure and leaves out islands with six sides, where others go round for ever.
At a = 1 it is the published map.

```text
x' = 1 − y + a·|x|
y' = x
```

Source: R. L. Devaney, A piecewise linear model for the zones of instability of an area-preserving map, Physica D 10 (1984), pages 387 to 393.

### Hénon's Area-Preserving Map

<!-- key: model.henonarea -->
Hénon's Area-Preserving Map — M. Hénon's map of 1969, seven years before his strange attractor: bend, then turn by a. It keeps area, so nothing settles. Many starts are drawn at once, round the middle on closed rings, then on chains of islands, with a little chaos between them.
Fractint calls it kamtorus.

```text
x' = x·cos a − (y − x²)·sin a
y' = x·sin a + (y − x²)·cos a
```

Source: M. Hénon, Numerical study of quadratic area-preserving mappings, Quarterly of Applied Mathematics 27 (1969), pages 291 to 312.

### McMillan Map

<!-- key: model.mcmillan -->
McMillan Map — with ε at 0 every start stays on a smooth curve for ever, which E. McMillan looked for so that particles would stay in their ring. A little ε breaks the curve that crosses itself, and chaos comes in there. Many starts are drawn at once.

```text
x' = y
y' = −x + 2·μ·y/(1 + y²) + ε·y
```

Source: the source code of JWildfire, and Meier's page.

### Bogdanov Map

<!-- key: model.bogdanov -->
Bogdanov Map — a map that goes on as a flow does near the point where a swing is born and dies at once, by R. I. Bogdanov. With ε and μ at 0 it keeps area, and many starts are drawn at once: rings round the middle and islands further out.

```text
x' = x + y'
y' = (1 + ε)·y + k·x·(x − 1) + μ·x·y
```

Source: R. I. Bogdanov, Bifurcations of a limit cycle for a family of vector fields on the plane, Selecta Mathematica Sovietica (1981), as in Wikipedia.

### Elhadj-Sprott Map

<!-- key: model.elhadjsprott -->
Elhadj-Sprott Map — the Hénon Map with |x| for its second line and nothing lost: it keeps area. Many starts are drawn at once, rings in the middle and a star of chaos about them.

```text
x' = y − a·x²
y' = b − |x|
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite184.html. He names where he has it from, which we haven't read.

### Cubic Hénon Map

<!-- key: model.cubichenon -->
Cubic Hénon Map — the Hénon Map with a cube, and nothing lost. Many starts at once: rings, islands, and islands about the islands. It is the Duffing Map at b = 1.

```text
x' = a·x − x³ − y
y' = x
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite154.html. He names where he has it from, which we haven't read.

### Separatrix Map

<!-- key: model.separatrixmap -->
Separatrix Map — what happens close to the way that parts two kinds of motion, as a pendulum's that just goes over the top. Many starts at once, in a sea of chaos with islands.

```text
x' = x + sin(2πy/4)
y' = y + 4·a/2π·ln|x'|, less 4 when it is past 4
```

The page prints the line for y with the x before the step. That keeps no area and has none of the islands of its picture. With the x after the step they are there, so that is what is drawn. A whole turn of y is 4 here, so that the picture isn't flat.

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite160.html. He names where he has it from, which we haven't read.

### Modified Mira Map

<!-- key: model.modifiedmira -->
Modified Mira Map — Gumowski and Mira's idea with another bend. Foam: circles of islands of every size about a hole. The smaller a, down to 0.04, the wider the foam. Nothing holds the dots in, and in a long run a few get far out.

```text
x' = b·y + f(x)
y' = −x + f(x')
f(x) = a·x − (3 − a)/(a + exp(b·x))
```

Source: only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite176.html. He names where he has it from, which we haven't read.

### Symmetric Icons

<!-- key: model.symmetricicon -->
Symmetric Icons — a map that treats every turn by one nth alike, so that its chaos draws a flower with n petals. Mike Field and Martin Golubitsky filled a book with such figures, Symmetry in Chaos (1992).
TYPE has 25 of the book's settings by their names there. The other knobs are added to what the setting has, so at 0 you see the book's figure. All are drawn as large as each other.

With z = x + iy the next point is (λ + α|z|² + β Re(zⁿ) + δ cos(np arg z)|z| + iω) z + γ conj(z)ⁿ⁻¹. N is how many petals there are, and P matters only with a δ. OMEGA takes the mirror away and leaves the turns.

The orbit goes from petal to petal with no order, and only after thousands of points is the figure as symmetric as its map. Fish and Eye and Conjugate Attractor never get so far: their orbit keeps to one part, and the map's other turns of it are other orbits'.

It is made to be counted: press D in POINTS, and the places the orbit comes to most often are the brightest, as in the book. An orbit that a knob sends away starts again near the middle.

It is flat from the front. Turned, each point is as deep as the point before it was far out, which no turn changes, so the solid has the same petals.

Sources: M. Field and M. Golubitsky, Symmetry in Chaos (1992), which we haven't read.
The equation is on Paul Bourke's page, https://paulbourke.net/fractals/symmetryinchaos/, and the settings are in two projects that took them from the book: https://github.com/sophonet/symmetryinchaos and https://github.com/Nicetouuuu/symmetry-in-chaos-matlab.
The two differ in Wild Chaos, where β is −0.02 in the first, as here, and −0.2 in the second.

### Symmetric Quilts

<!-- key: model.symmetricquilt -->
Symmetric Quilts — chaos on a square tile whose edges meet, by a map that treats the tile's four quarter turns and its mirrors alike, laid out three by three. From Field and Golubitsky's Symmetry in Chaos (1992), as the Symmetric Icons.
TYPE has the book's twelve settings by their names there. The other knobs are added to what the setting has.

The next x is m x + s + λ sin 2πx − ω sin 2πy + α sin 2πx cos 2πy + β sin 4πx + γ sin 6πx cos 4πy without its whole part, and the next y is the same with x and y changed over and + ω. With OMEGA at 0 the tile has mirrors, and otherwise only its turns.

Each of the nine tiles has an orbit of its own, all from the same place of the tile. Press D in POINTS to count where they come most often. That is the picture of the book. Turned, each point is as deep as the point before it was far from the middle of its tile.

Sources: M. Field and M. Golubitsky, Symmetry in Chaos (1992) and Symmetric Chaos, Computers in Physics 4 (1990) 470, https://doi.org/10.1063/1.4822939, neither of which we have read.
The equation and the settings are in two projects that took them from there: https://github.com/metawops/quilts and https://github.com/Nicetouuuu/symmetry-in-chaos-matlab.
The two differ in Cathedral Attractor, where γ is −0.05 in the first, as here, and 0.05 in the second. The book's quilts of hexagons aren't here, as the two do not agree on their equation.

### Chaos Game

<!-- key: model.pointfractal -->
Chaos Game — a figure made of smaller copies of itself, drawn by dice: a point jumps to its place in one of the copies, taken by chance, over and over. M. F. Barnsley showed how much can be drawn so.
TYPE has 44 of them: Sierpiński's triangle, pentagon and carpet, Dürer's pentagon and Vicsek's cross; a pyramid and Menger's sponge, which are solid, so turn the view; Barnsley's fern and a maple leaf; Hata's tree; and tiles that fit together or curl up, such as the fudgeflake, the quintet and the tame twindragon.
Then the hexagon and the hexaflake; the regular solids, built as the triangle is, and Vicsek's cross in space; three dendrites, a leaf and a triangle's flake; three spirals, two trees and a second fern; a ring of twelve circles; and two of G. de Rham's curves.

SIZE makes the copies smaller, and the figure falls to dust, or larger, and they overlap. TURN turns every copy about the one place it leaves alone. At 1 and 0 it is the figure of its source.

The dice are the last digits of where the point is, so the same settings always draw the same dots. It has no Lyapunov exponent: which way it goes is chance, not chaos.

Sources: M. F. Barnsley, Fractals Everywhere (1988), and Wikipedia, Barnsley fern. Larry Riddle, Classic Iterated Function Systems, https://larryriddle.agnesscott.org/ifs/ifs.htm. Wikipedia, n-flake, has how large the copies in a polygon and in a solid are.
The tiles, the maple leaf, the labyrinth, and all from the dendrites on are on Meier's pages of curves and IFS, http://www.3d-meier.de/tut24/Seite1.html.

### Lyapunov Map

<!-- key: model.lyapunovmap -->
Lyapunov Map — a number goes through one small rule again and again, and two settings of it take turns. The map shows for which pairs of them it settles into a round, and for which it is chaos.
The rule is x' = r x (1 − x), the logistic map: how many animals there are next year, if few of them breed well and many starve. WORD says whose turn it is to be r: in AAB it is A twice, then B once, and over again. A goes across the map, and B up.

A place is colored by its Lyapunov exponent, the mean of log |r (1 − 2x)| over all steps. It says how fast two numbers that begin side by side come together, below 0, or part, above it.
Below 0 is order, in the warm end of the colors and darker the firmer it is: the dark threads are where the round goes through 1/2 and any slip is gone at once. Above 0 is chaos, in the cold end, brighter the wilder. Where an r is over 4 the numbers go away for good, and it is black.

WORD has twelve words. The last, BBBBBBAAAAAA, is M. Markus's Zircon Zity, from A = 3.1 to 4 and B = 2.5 to 3.4. The others show 2 to 4 both ways.
X0 is the number it starts with. Where two rounds are possible it decides between them, and an overlap of two bands changes places.
MID X, MID Y and ZOOM go into the map. It is coarse at first and gets finer by itself. SHADE is how dark the firm places are, and DIM at 3-D has the exponent as height, so chaos is the high ground.
The cross is one place, and EXP under the knobs its exponent. X and Y move it, or press on the map and drag. The bright line is where its numbers go once they have settled: each step is a dot, as far across as x is and as far up as the next x, 0 to 1. A note lights the way, its beginning at C.

The sound: Model Out plays that way over and over, across on X and up on Y, 660 steps a second at the default SPD. So a round of two is 330 Hz and one of four 165. Chaos plays 192 of its steps, a rough buzz. One place makes no sound. The Keys play it with SHP on outline.

What is proved: the exponent for A = B = 4 is log 2, that of a place that rests at 1 − 1/r is log |2 − r|, and that of a round of two is half of log |4 + 2r − r²|.
What we checked by computer: that the map has these, and the exponents of longer words against two million steps.
What to be careful with: a place gets 400 steps to settle and 1600 to count, so the exponent of chaos is right to about 0.02, and at an edge a place may still be on its way. The page's graphics card counts in fewer digits than the native rack: the grain of the chaos is another there, and far in, past ZOOM 7 or so, the picture gets coarse.
What is only our picture: the colors, the line and the sound's speed. The line lies over the map and has nothing to do with the place it covers.

Sources: M. Markus and B. Hess, Lyapunov exponents of the logistic map with periodic forcing, Computers & Graphics 13 (1989), pages 553 to 558, which we know from others. Wikipedia, Lyapunov fractal, for the words AB, AABAB and the Zircon Zity with its place on the map.
Fractint's help has the same picture as its type lyapunov, after A. K. Dewdney, Scientific American, September 1991. I. Quilez, https://iquilezles.org/articles/lyapunovfractals/, has the logarithm taken once for many steps.

### Knob Map

<!-- key: model.knobmap -->
Knob Map — a landscape of two knobs. Take a flow, Lorenz for example, and two of its knobs. Each place on the map is one setting of the two, and its color says what the figure does there. So you see where the good settings are before you turn anything.
Blue is a figure that comes to rest at a point. Green goes round and round. Orange to red is chaos, redder the wilder. Dark gray runs away for good. These are the colors as the model opens, and MAP under Colors changes them.

The cross is where the two knobs stand in the rack now, and beside the map is the figure they make, in the color of what it does.
Press on the map and drag, and the two knobs go there. They are the flow's own knobs: choose that flow with MODEL, and it stands at the setting you picked. With HAND at go the rack changes to the flow by itself when you let the mouse button go. Come back to the Knob Map and the cross is where you left the knobs.
FLOW has seventeen flows and ten maps. X and Y say which of its constants go across and up, and their names and ends are written along the map. The other constants are as the rack has them: set the Lorenz's β on the Lorenz, and its Knob Map is another.
MID X, ZOOM X, MID Y and ZOOM Y choose the part of each knob's range that is shown. Black is past the end of a knob.
The map comes coarse at first and gets finer by itself. Without a graphics card, as on the native rack, that is a few large squares within a second, shapes you can read after five, and minutes until it is as fine as it gets. RUN is how long each place is followed. HEIGHT lifts chaos into hills, and SHADE darkens faint chaos and slow rests.

What is counted is the largest Lyapunov exponent: how fast two runs that begin side by side part, as a logarithm for one unit of time, or for one step of a map.
EXP under the knobs has it for the cross. More than 0 is chaos, 0 is a round of a flow, less than 0 a rest. A map that goes round between a few places has less than 0 too, and is told from a rest by whether it moves.

The sound: Model Out plays the figure beside the map, 10,000 of a flow's steps a second or 2640 of a map's. The Keys play it with SHP on outline, and a note lights a part of it.

What is known, and what the map has: with σ at 10 and β at 8/3 the Lorenz system is chaotic for good from ρ 24.74 on, and its exponent at ρ 28 is 0.906. The Hénon map at a 1.4 and b 0.3 has 0.419. We checked these and the periodic windows of both.
What to be careful with: a run that ends can not prove chaos. Each place is called chaos when two runs have parted e³, about 20, times farther than they began, on average over the time counted. A longer RUN tells more.
Near an edge between two colors a place may still be on its way: just below ρ 24.74 the Lorenz system can look chaotic for a long time and then come to rest. It also depends on where a run starts, and here that is where the rack starts the flow. Another start may end elsewhere.
The exponent of chaos, EXP too, is right to about a tenth at RUN 1 and nearer the longer the RUN. The page's graphics card counts in fewer digits than the native rack, so single dots in the chaos differ. EXP and the color of the figure are of the very setting, and where the map is in fine streaks the dot under the cross may be another.
What is only our picture: the colors, the hills, and the size of the figure beside the map, which is always fitted to its place.

Sources: E. N. Lorenz, Deterministic nonperiodic flow, Journal of the Atmospheric Sciences 20 (1963), page 130. C. Sparrow, The Lorenz Equations, Springer 1982, for its periodic windows, and J. C. Sprott, Chaos and Time-Series Analysis, Oxford 2003, for the exponents, both of which we know from others.
S. Das, Y. Saiki, E. Sander and J. A. Yorke, Quantitative quasiperiodicity, https://arxiv.org/abs/1601.06051, for the weights that make a round's exponent come out at 0 soon.
ChaosVision, https://github.com/Sheng254/ChaosVision, has such a map of any of its 27 systems, in blue and amber, whose dot is dragged.

### Buddhabrot

<!-- key: model.buddhabrot -->
Buddhabrot — the Mandelbrot set seen by the ways of its numbers. Take a number c anywhere, follow z' = z² + c from 0, and count every place it comes by. After millions of them a figure sits there. Melinda Green found it in 1993, and Lori Gardi gave it its name.
TYPE is whose ways are counted:
Buddhabrot counts the c that fly away. Anti-Buddhabrot counts those that stay, and is brightest where they come to rest.
Nebulabrot is three Buddhabrots in one: red has all ways up to LIMIT, green those up to a tenth of it and blue up to a hundredth, as astronomers color a nebula. Its colors are its own, whatever Colors says.
Burning Ship is the same count for that rule, which takes the size of both parts of z before it squares.

LIMIT is how many steps a way may have. One that is not gone by then counts as staying. A high limit has fine threads from a few long ways, a low one soft clouds.
The figure sits upright: the real part goes down, and the imaginary one across. MID X, MID Y and ZOOM go into it. SHADE is the contrast, and DIM at 3-D has the places come by most stand high.
It is a sum over millions of numbers, so it begins as a coarse cloud, gets finer and smoother by itself, and rests after about half a minute. The numbers are always the same ones, so the same settings end in the same picture on every machine. Colors, SHADE, DIM and turning it do not start it anew.
The cross is one c, and the bright line the way z takes from there. RE and IM under the knobs are its parts, and OUT the step it is gone on. X and Y move it, or press on the map and drag. A note lights the way, its beginning at C.

The sound: Model Out plays the way of the cross over and over, across on X and up on Y, 660 steps a second at the default SPD. Near the edge of the set the ways are long, and wind and jump before they leave. One that flies off at once is a short burst. The Keys play it with SHP on outline.

What we checked by computer: that the picture has its light in the same places as a plain count of c picked by chance, on the whole and magnified eight times.
What to be careful with: how much light there is in all says nothing, each picture is as bright as its brightest places. One half is counted and the other is its mirror image, but for the Burning Ship.
Far in, few ways come by, so from ZOOM 3 on the c are looked for beside those that do, by a walk of chance. That takes two minutes, it stays more grainy, and some places can be a little too bright. ZOOM ends at 5 for that reason.
The Anti-Buddhabrot follows a c only until it goes round, and counts that round as often as it would be gone.
What is only our picture: the colors, that the light is a root of the count, and the sound's speed.

Sources: Melinda Green, The Buddhabrot Technique, https://superliminal.com/fractals/bbrot/. Alexander Boswell, The Buddhabrot, http://www.steckles.com/buddha/, for looking beside what comes by. Wikipedia, Buddhabrot, for the anti-Buddhabrot and the name Nebulabrot.

### Mandelbulb

<!-- key: model.mandelbulb -->
Mandelbulb — a solid with the Mandelbrot set's rule, carried over to space. Take a place c, start at it, and again and again raise the place to a power and add c. The solid is all c from which this never flies away.
There are no numbers in space that multiply as those of the plane do, so POWER is made of what multiplying does there: the distance from the middle is raised to the power n, and the two angles, down from the pole and round the axis, are taken n times. Daniel White and Paul Nylander found the picture so in 2009.
POWER 8 is the famous one. Whole powers have n − 1 equal parts round the axis: seven at 8. The powers between are seamed on one side, where the angle round begins. Below 0 the angles go the other way, and there are n + 1 parts. Between -2 and 2 the solid stays the one of 2 or of -2.

DETAIL is how many steps the picture looks ahead: few give a smooth body, more give buds on buds. CUT takes away what lies in front of a flat face, so the inside shows.
X, Y and Z are a place, in halves of the ball round the solid. The bright line is the way from there. OUT under the knobs is the step it is gone on, or a dash if it stays for 200. Press on the solid and drag to pick a place on it. A note lights the way, its beginning at C.
The solid turns with the view and by nothing else, and its light turns with it. While it turns or a knob moves the picture is coarser, and it gets finer once it rests.

The sound: Model Out plays the way over and over, x, y and z on their channels, 660 steps a second at the default SPD. Near the surface ways are long before they leave. One that is gone at once is a short burst, and a place that hardly moves makes no sound. The Keys play it with SHP on outline.

The color is how near the way came to the middle, and the dark in the hollows is how little open space is about them.
What we checked by computer: where the solid ends on its axis, which can be worked out, for the powers 2, 4, 8 and 12; the equal parts round the axis; and that the picture takes no step through the solid, in 3000 places for each of four powers. It does so in fewer than one of a hundred.
What to be careful with: the distance to the solid is an estimate, not proved for this rule. The page's graphics card counts in fewer digits than the native rack, so the finest grain is another there.
What is only our picture: the colors, the light, and the sound's speed.

Sources: Wikipedia, Mandelbulb, for the formula. I. Quilez, https://iquilezles.org/articles/mandelbulb/, for the estimate of the distance and for coloring by how near a way comes.

### Mandelbox

<!-- key: model.mandelbox -->
Mandelbox — a solid made by folding. Take a place c, start at it, and again and again fold it in, make it larger and add c. The solid is all c from which this never flies away. Tom Lowe found it in 2010.
There are two folds. The box fold turns back each of x, y and z that is farther out than FOLD, as in a mirror there. The ball fold turns inside out what is nearer the middle than 1, and what is nearer than INNER is only made larger. Then all is taken SCALE times.

SCALE 2 is a sponge of rooms and gates, and 3 is loose dust round a frame. -1.5 is known for having bits of many other fractals in it. Between -1.1 and 1.1 the solid stays that of 1.1 or of -1.1.
It is always shown as large as the ball it fits in, whatever SCALE and FOLD are.

DETAIL is how many steps the picture looks ahead. CUT takes away what lies in front of a flat face, and shows the rooms inside.
X, Y and Z are a place, in halves of the ball round the solid. The bright line is the way from there. OUT under the knobs is the step it is gone on, or a dash if it stays for 200. Press on the solid and drag to pick a place on it. A note lights the way, its beginning at C.
The solid turns with the view and by nothing else, and its light turns with it. While it turns or a knob moves the picture is coarser, and it gets finer once it rests.

The sound: Model Out plays the way over and over, x, y and z on their channels, 660 steps a second at the default SPD. The folds make it jump from side to side. One that is gone at once is a short burst, and a place that hardly moves makes no sound. The Keys play it with SHP on outline.

The color is how near the way came to the middle, and the dark in the hollows is how little open space is about them.
What is known: for a SCALE s over 1 and FOLD 1 the box is 4 (s + 1) / (s − 1) wide, and 4 wide for one under -1.
What we checked by computer: that its corner is there, for the scales 2, 3, -1.5 and -2, and that the picture took no step through the solid from 3000 places.
What to be careful with: a thin wall can be seen as dust where a pixel is wider than it is. The page's graphics card counts in fewer digits than the native rack.
What is only our picture: the colors, the light, and the sound's speed.

Sources: Wikipedia, Mandelbox, for the rule, its sizes and Tom Lowe. He wrote a book on such folds, Exploring Scale Symmetry, World Scientific 2021, https://doi.org/10.1142/11219, which we have not read.

### Quaternion Julia

<!-- key: model.quatjulia -->
Quaternion Julia — a Julia set in four dimensions, of which you see a slice. Quaternions are numbers of four parts, r, i, j and k. Take one, square it, add the constant c, and do it again and again. The Julia set here is all numbers from which this never flies away.
The picture has r across, i up and j toward you as it begins. The fourth part, k, is the same for the whole picture: SLICE sets it, and goes through the solid along the direction that space has no room for.

FORM is one of 14 constants from Paul Bourke's gallery. R, I, J and K go from there to others. OUT under the knobs is the step the way of the picked place is gone on, or a dash if it stays for 200. With J, K and SLICE 0 in c, a cut through the middle is the plain Julia set of r + i. A constant that is only r gives a body as round as from a lathe.
Some constants leave nothing but dust, too fine to be seen, and the picture is empty.

DETAIL is how many steps the picture looks ahead. CUT takes away what lies in front of a flat face, so the inside shows.
X, Y and Z are a place, in halves of the ball round the solid. The bright line is the way from there, by its parts r, i and j. Press on the solid and drag to pick a place on it. A note lights the way, its beginning at C.
The solid turns with the view and by nothing else, and its light turns with it. While it turns or a knob moves the picture is coarser, and it gets finer once it rests.

The sound: Model Out plays the way over and over, r, i and j on their channels, 660 steps a second at the default SPD. One that comes to rest rings and fades within the round. One that is gone at once is a short burst, and a place that hardly moves makes no sound. The Keys play it with SHP on outline.

The color is how near the way came to the middle, and the dark in the hollows is how little open space is about them.
What we checked by computer: that the slice is the plain Julia set, against complex numbers at 6400 places; that the bodies of r alone are round; and that the picture took no step through the solid, for all 14 constants from 3000 places each.
What to be careful with: the solid is drawn as DETAIL steps see it, a little fatter than it is.
What is only our picture: the colors, the light, and the sound's speed.

Sources: Paul Bourke, Quaternion Julia Fractals, https://paulbourke.net/fractals/quatjulia/, for the constants.
Keenan Crane, Ray Tracing Quaternion Julia Sets on the GPU, https://www.cs.cmu.edu/~kmcrane/Projects/QuaternionJulia/, who drew them so. Hart, Sandin and Kauffman, Ray tracing deterministic 3-D fractals, 1989, had the estimate of the distance, which we know from others.

### Kleinian Groups

<!-- key: model.kleinian -->
Kleinian Groups — the limit sets of groups made by two maps, as in the book Indra's Pearls. A Möbius map takes circles to circles. Take two of them, a and b, and do them and their inverses one after another in every order. Wherever you begin you are drawn to the same set, which is what is shown.
Every word in the letters a, b, A and B (the inverses) leads to a place of it, and words that begin alike lead to places that are near. A search through the words in order goes along the whole set as one line, which the beam draws.

GROUP picks one of 15. A map's trace is a number that says what it does, and the traces of a, of b and of both one after the other say which group it is.
1 is the Apollonian gasket. 2 to 4 are cusps: at 1/15 the word of fifteen a and one B leaves one place alone, and the set pinches there into circles that wind round in spirals. 5, by the golden mean, is what such cusps come to that never end, and one side of it has closed up altogether.
6 and 7 are pinched on both sides. 8 to 11 are single closed lines, from wild to almost a circle. 12 is the group of the figure-eight knot, whose line goes to every place of the sphere. 13 to 15 are of the Riley slice, where a and b leave one place each and the sets are packings of circles too.

A RE and A IM go from the group's trace of a to others, and B RE and B IM from that of b. The trace of both follows so that the line stays closed. AB RE and AB IM move it away from there, and the line breaks into dust.
A small step inward from a cusp opens its pinches. A step outward leaves the groups that have such a set: the line then runs over itself or fills the picture, which is what the search finds and no limit set.
DETAIL is how often the line is made finer, up to some 22000 places. DIM 3-D shows the set on the sphere, where it lies by nature: the plane is that sphere seen from its top. The far side is dimmer.
WORD under the knobs is how many letters the longest word has. FILL is the dimension of the line, how much the line grows as it is made finer: 1 for a plain line, 2 for one that fills the plane.

A note lights a twelfth of the set, C those whose words begin with a, and so on in the order of the words.
COLOR says what the color goes by: where the word stands in their order, its first letter, or how many letters it has. The first letters show which quarter of the set each map makes of the rest.
Nothing here moves by itself. The line gets finer for a moment after a knob is turned.

The sound: Model Out goes once along the line and round, across on X, up on Y and on the sphere its height on Z, 55 times a second at the default SPD. It takes a coarse line, so DETAIL does not change it. The Keys play it with SHP on outline.

What we checked by computer: that group 1 lies on the first nine circles of the gasket and in none of them; that the word of every cusp has the trace 2 or -2, as it must to leave one place; that the commutator has the trace -2 where the line is to be closed; and that the cusps 5/13, 8/21 and on go to our golden mean.
The gasket's dimension comes out within 0.03 of the known 1.306.
What to be careful with: the search stops after 1500 letters, so the tightest spirals are cut short. For groups 12 to 15 the places where parts of the line meet are not all joined.
What is only our picture: the colors, and that some groups are turned on the sphere so that none of the set is far out.

Sources: D. Mumford, C. Series and D. Wright, Indra's Pearls, Cambridge 2002, https://en.wikipedia.org/wiki/Indra%27s_Pearls_(book), which we know by the recipes that others took from it. H. Apfelmus, Quasifuchsian, https://diagrams.github.io/gallery/Quasifuchsian.html, for the recipe and how to stop the search. Wikipedia, Riley slice.

### Terminal

<!-- key: model.terminal -->
Terminal — a live terminal, drawn as a model.
It is the same texture-on-a-plane path the spectrogram and the recurrence plot use, so it rotates, zooms and takes a gradient like any other model;
what is on the texture is [xterm-go](https://github.com/0magnet/xterm-go), a Go port of xterm.js, rendering a real terminal grid with WebGL2.
That last part is what makes this possible rather than merely desirable: a terminal drawn as DOM could not be sampled into a texture at all, and rasterizing DOM every frame is not a thing worth doing.
xterm-go renders into a canvas, and a canvas is a texture source.
Behind it runs [websh](https://github.com/0magnet/websh), a Bash interpreter compiled to wasm over an in-memory filesystem, so this is a session you can work in and not a picture of one: pipes, globs, redirection, \`for\` loops, all of it rotating with the model.
**Double-click** the canvas to type into it and **Esc** to give the keyboard back — a double click because a single one is how you rotate the model, and the two must not be the same gesture.
Focusing it silences the app's own key bindings automatically, since Pong, the Keys module and the hovered-knob arrows all already stand aside for a focused textarea, which is what a terminal captures keys on.
It can also be the BACKDROP behind another model, the way the spectrogram can.

### Terminal Animation

<!-- key: model.termanim -->
Terminal Animation — the same terminal-on-a-plane, with a drawing program on it instead of a shell.
The catalog is [tuiwasm](https://github.com/0magnet/tuiwasm): animations — fire, plasma, a matrix rain, an aquarium, a bonsai growing branch by branch, Langton's ant, falling sand — plus charts, tables and styled text.
Pick one from the prog selector on this model's panel.
The animations draw at half-block resolution: every cell is an upper or lower block glyph carrying its own foreground and background, which is two independently colored pixels per cell and roughly square ones, since a terminal cell is about twice as tall as it is wide.
They run at the frame rate — the cells are written straight into xterm-go's buffer rather than encoded as escape sequences and parsed back, which is the difference between sixty frames a second and a wedged tab.
Nothing is wired to the keyboard here, unlike the Terminal model: these draw, they do not read, and the animations quit on a keystroke.
Like the terminal it can also be the BACKDROP behind another model.

### Host Shell

<!-- key: model.hostterm -->
Host Shell — a real shell on the machine serving this page, drawn as a model.
The Terminal model beside it is [websh](https://github.com/0magnet/websh), a Bash interpreter compiled into the wasm over a filesystem that exists only in the browser;
this one is a pty on the host, reached through the same agent the desk's host pane uses.
It needs the server to have been started with **--shell**, which also forces a loopback bind — the server refuses that flag on a listener the network can reach rather than warning about it.
Without the flag the terminal still opens and says so, because an empty rectangle with no explanation is the worse answer.
**Double-click** the canvas to type into it and **Esc** to give the keyboard back, exactly as for the Terminal model.
It reached the screen before this as a window inside the Desk;
as a model it is the shell without the window manager around it.

### Desk

<!-- key: model.desk -->
Desk — a window manager, drawn as a model.
The same texture-on-a-plane path the spectrogram, the recurrence plot and the Terminal use, with a whole [desk](https://github.com/0magnet/desk) on it: winbox windows, a [websh](https://github.com/0magnet/websh) shell in each, a file manager, all of them running while you rotate them.

It needed something from desk to be possible at all.
A window is more than its pane — its title, buttons and border are DOM, and DOM cannot be sampled into a texture — so texturing the panes alone would give a desk of frameless rectangles.
desk's WebGL compositor can now REDRAW the frames instead: each title bar is rasterized with Canvas2D, text and buttons and all, into the same canvas it draws the panes into, and that canvas is a complete picture of the desk.

Nothing types into it while it is a model, and that is the arrangement rather than an omission for the MOUSE: a click on a rotated quad would have to be cast through it to a texture coordinate and synthesized back into a DOM event at a place nothing is.
What you get instead are two gestures.
**Ctrl-drag** reaches the desk, so ctrl-dragging a title bar moves a window while an ordinary drag still turns the model;
the **pass** switch under the monitor (Pass-through) swaps the two if you would rather drag windows directly and hold ctrl to turn.
And the KEYBOARD does reach it: **double-click** the canvas to type into the focused window and **Esc** to give the keyboard back, the same pair the Terminal and Host Shell models use.

Aiming is the honest limitation — you are pointing at a projection, so a title bar is not where the pointer says it is.
The Desk switch (Console → Rack) puts the same windows on the page as ordinary DOM, which is the one to use for arranging them;
rearrange there, then come back here to look at it.
Flatten to work, rotate to admire.
It can also be the BACKDROP behind another model, the way the spectrogram and the terminal can.

### Lattice

<!-- key: model.lattice -->
Lattice — a solid drawn in depth by terminals.
[lattice](https://github.com/0magnet/lattice) is an ordinary terminal program that draws one cross-section of a turning solid in characters.
Here 3N copies of it run, each in a terminal of its own, and the terminals are stacked as transparent sheets: N across each axis, three families each perpendicular to the other two.
Whichever way the stack is turned, one family faces you and the other two are edge on, so the solid has depth from every side, and each family is brightened as it comes face on and dimmed as it goes edge on, so the solid stays as bright as it turns.

The terminals are real: each is xterm-go's emulator, and each program writes into it the same escape sequences it writes into any terminal.
Only the drawing is the rack's, every character on a clear sheet, because a cell at the default background is clear, as it is in a translucent terminal.
Seen from behind, a sheet reads mirrored, as glass does.

The solid is turned by the time of day, not by the rack: `lattice -axis z -slice 6` in a real terminal of 24 columns by 12 rows beside the page draws the same slice at the same moment, because a terminal's size is the resolution — zoom it out and it draws a finer one.

Its cells in bay 1 are how the sheets are drawn: their rows, style, look, opacity, which families there are and what the view turns.
SRC, the first of them, chooses what is drawn: one of the lattice's own solids, or any other model, drawn the same way from its trail, mesh or dots while it runs as itself, its constants in the bank beside the lattice's.
The Turtle is the exception that fits: it walks the same integer grid, so without weight it is drawn from its walk rather than its trail, every step a whole number of voxels (or every voxel a whole number of steps) along an axis, and every corner the end of a straight run.
