# Model bays

Bay 1 holds the models: a monitor, the switches under it, and the bank of
knobs beside it, headed by the MODEL knob that chooses which model is playing.

## Empty places

<!-- key: empty-place -->
Empty — no module is here

<!-- key: empty-place-control -->
Empty — no control is here

## Monitor

<!-- key: bay-monitor -->
Monitor — the model on a screen of its own, a copy of the picture.
It stands by while the MODEL knob is at OFF, and is dark while the rack has no power.
The scrn switch under it turns the copy off, and with it what the copy costs.

### scrn

<!-- key: bay-screen -->
scrn — power to this monitor.
Its picture is a copy out of the drawing buffer every frame; off, the glass goes dark and costs nothing.

## Choosing the model

<!-- key: bay-model-cell -->
Model — the model playing: its category on the upper display and its name on the lower one.
The large knob and the small one turn through the models, and past the last of a category on into the next. The cap in the middle of the large knob turns through the categories, and the ring round it shows which one it is.
A press on the upper display lists the categories, and one on the lower, or on the name of the cell, every model of every category. By finger a tap on either knob lists the models too.
The name of the cell says which page of the bank is up, as pg 1/2, where the model has more knobs than there are places. The 0 button turns the page.
At OFF, at the bottom of the large knob's ring, no model is drawn and the rest of the rack stays on. The Console's Power switch turns all of it off.

<!-- key: bay-model -->
Model — pick a model of any category from the list, or turn either knob

<!-- key: bay-model-knob -->
Model — turn through the models; past the last of this category it goes on into the next

<!-- key: bay-model-first -->
Back to the first model of this category

<!-- key: bay-category -->
Category — which kind of model, or OFF for no model: the cap in the middle of the large knob

<!-- key: bay-model-all -->
Model — every model, by category. The number beside each is how many of the bank's controls it has.

### Model buttons

- <!-- key: trio.bay-model=0 --> +: the next model, and past the last the first of the next category
- <!-- key: trio.bay-model=1 --> 0: the next page of the bank, and after the last the first (lit while a page after the first is up). It is dark, and does nothing, where all the knobs fit on one. A knob on a page that is not up keeps its value, and so do its routes
- <!-- key: trio.bay-model=2 --> −: the model before, and before the first the last of the category before

### The TV's knobs in the bank

With Video or Rutt-Etra as the model, the bank has the knobs of the Video bay that say what picture it is: SOURCE, and KIND and TUNE where the source has them. Each is the same control as the one on the Video bay, and turning either turns the other.
With SOURCE on MODEL a second cell like MODEL stands in the place of KIND, and picks the model that is the picture. After it come SIZE, in the place of TUNE, and FRAME of the Inside module and the knobs of that model itself, and X, Y and Z, which turn it, are the last column before the step. On Rutt-Etra its COLOR stands before SOURCE.
Where those knobs do not all fit there is a second page, and only they change with it. The 0 button of either MODEL cell turns to it and back.
What the source does not use is dark, and stays in its place.

<!-- key: bank-inside-cell -->
Inside — the model that is the picture on the Video plane or under the Rutt-Etra: its category on the upper display and its name on the lower one.
The large knob and the small one turn through the models, and the cap in the middle of the large one through the categories. It turns KIND and TUNE of the Video bay, and MODEL of the Inside module follows.
The knobs of that model are after X, Y, Z, SIZE and FRAME, with values of their own, apart from those of the same model on the screen. Another model starts with its knobs where it has them at first.
The Spectrogram has no knobs of its own there: the rack has one analysis, and its knobs in the bank turn it for the picture too

<!-- key: bank-inside-category -->
Category — which kind of model: the cap in the middle of the large knob

<!-- key: bank-inside-model -->
Model — pick the model that is the picture from the list, or turn either knob

<!-- key: bank-inside-knob -->
Model — turn through the models that can be the picture; past the last of the category it goes on into the next

<!-- key: bank-inside-all -->
Model — every model that can be the picture, by category

- <!-- key: trio.bank-inside=0 --> +: the next model as the picture, and past the last the first of the next category
- <!-- key: trio.bank-inside=2 --> −: the model before, and before the first the last of the category before

## Families

A family is a set of systems that share one position on the MODEL knob, with
a selector of their own in the bank, sys, to choose among them. The Sprott
systems A to S are one: turn MODEL to Sprott A in the Sprott category, then sys to
the letter, and the MODEL cell names the one that plays. `{family}` below is the
family's name.

<!-- key: fam-cell -->
{family} — the system the MODEL knob's {family} position plays

<!-- key: fam-select -->
{family} — which system the MODEL knob's {family} position plays

## Categories

<!-- key: cat.Visual -->
Visual — every model, in one bay: flows, maps, fractals, solids, geometry and sequences drawn in three dimensions, and the scope pictures, embeddings and audio displays drawn from a signal.
The large knob of the MODEL cell picks the model, the cap in its middle which kind, and the bank beside it is reprogrammed to that model's constants

<!-- key: cat.Classics -->
Classics — the chaotic flows everyone knows and their near relatives: Lorenz, Rössler, Chen, Lü, Aizawa, Thomas, Halvorsen and the rest, and last the system you type in yourself

<!-- key: cat.Sprott -->
Sprott — chaotic flows found by searching for the simplest equations that make them: the nineteen systems of J. C. Sprott, 1994, a morph between them, and the searches that followed, down to flows with no point of rest or a whole line of them

<!-- key: cat.Jerk -->
Jerk — flows of one variable and its rate, its acceleration and the rate of that, which is called jerk: Sprott's simplest flow, Arneodo, Genesio-Tesi, Malasoma, Moore-Spiegel, and the jerk circuits

<!-- key: cat.4-D-Flow -->
4-D Flow — flows with four variables or more, three of them drawn: hyperchaotic Rössler, Chen, Lü and their like, which stretch in two directions at once, Lorenz 96 and Hénon-Heiles

<!-- key: cat.Circuits -->
Circuits — flows of an electronic circuit that can be built: Chua's circuit, the Colpitts oscillator, the memristor circuit of Muthuswamy and Chua, the first hyperchaotic circuit, and the superconducting ring

<!-- key: cat.Physics -->
Physics — flows from a thing that moves: Duffing's driven beam and the other driven oscillators, Rikitake's dynamo, a spinning top, stirred fluid, weather and lasers

<!-- key: cat.Life -->
Life — flows from living things: nerve cells, calcium in a cell, genes that switch one another, a tumor and what fights it, a chemical reaction, and a market

<!-- key: cat.Maps -->
Maps — systems that go in steps (Hénon, Ikeda, the standard map and the maps published together in sets) rather than flows, the bifurcation plot of one, and the Poincaré section that turns a flow into one

<!-- key: cat.Fractals -->
Fractals — shapes that repeat at every size: the point fractals and the fractal flame, the Fractal Curve, the Fractal Tree, the Circle Packing, the DLA Cluster and the Kleinian Groups, the Mandelbrot Loop and the Escape Map, the Lyapunov Map and the Buddhabrot, and three solids, the Mandelbulb, the Mandelbox and the Quaternion Julia

<!-- key: cat.Scope -->
Scope — what an oscilloscope draws: Lissajous figures, the Graphic Artist, Pong, Fourier Text, the Scope Clock, the Bouncing Ball and the X/Y scope

<!-- key: cat.Embeddings -->
Embeddings — a state space rebuilt from one signal by delaying it against itself: Takens against its own past, Stereo against the other channel, Polar with the delay wrapped onto an angle.
All three are steered by the delay τ

<!-- key: cat.Geometry -->
Geometry — built, not integrated: the Platonic solids under a Conway operator (17 of them, most of the Archimedeans and their duals), and the globe (the sphere too, at lat 0), the torus, the nested cube and the magnetosphere

<!-- key: cat.Sequences -->
Sequences — whole numbers, drawn: the Turtle Path, which reads a sequence as turn-and-step, the Remainder Circle, which joins its remainders on a circle, and the Curlicues, a path whose turn grows by the same amount at every step

<!-- key: cat.Solids -->
Solids — what is drawn on a surface: the STL viewer's file from disk, a terminal, a terminal animation, the host's shell, the whole desk, and the Lattice

<!-- key: cat.Audio -->
Audio — displays of the live signal: the spectrogram, the recurrence plot, the RTA, the transfer function and the waterfall

<!-- key: cat.Math -->
Math — ideas from mathematics, drawn: the Number Tree, the Rubber Bands, the Unit Distances, the Chair Tiling, the Zeta Path, the Elliptic Curve, the Foldless Map, the Billiards, the Billiard Room,
the Flat Chords, the Double Cover, the Basins of Attraction, the Hopf Rings, the Hilbert Curve, the Rough Wave, Whitney's Dots and the Coupled Pair. Notes light all but the last

<!-- key: cat.Video -->
Video — what the Video bay has on, or the camera (CAM, on the Console): Video, the picture itself on a plane, and Rutt-Etra, the picture scanned into lines that stand out as far as it is bright;
and Scanimate, a text or the picture bent by three oscillators or by sound; and Color Cloud and Waveform 3-D, the two Video scopes with a depth; and Slow-scan TV, a picture sent as sound and drawn again from it; and Oscilloscope, one beam on a tube with one phosphor, which a picture, a model or the sound steers

### The bay's head

<!-- key: cat-head -->
{what}

The head of the bay: the monitor, the switches under it, and the readouts of the model playing.
The MODEL knob and the model's step head the bank beside it, which the MODEL knob reprograms.

## Measure

<!-- key: measure-mode-stack-cell -->
Measure — pick points on the figure and measure the distances and angles between them, named when they are numbers worth naming: √3, φ, 1/φ², 108° = 3π/5.
It stands at 1.12.3 under the figures of lines (the geometry models: Polyhedron, the Chestahedron, Sacred Geometry and the rest), which have no clock, in the place Speed has under the models that do.
A press near a point that matters takes it: a center a circle was drawn about, a place where circles and lines meet (solved exactly, not read off the drawing), a corner, or a place where two lines cross in space.
A ring follows the cursor to show which point a press would take; a press on empty space still turns the view, so the figure can be turned between picks.
The first distance is the unit, and every distance after it reads as a ratio to it: measure the vesica's line of centers, then its chord, and the chord says √3. It measures in a single view.

- <!-- key: measure-mode=0 --> off — presses turn the view, as always
- <!-- key: measure-mode=1 --> dist — two points, and the distance between them
- <!-- key: measure-mode=2 --> angle — three points, and the angle at the second

<!-- key: rst-measure-mode -->
Reset measure (off)

### Measure buttons

- <!-- key: trio.measure-mode=0 --> U: unit — the last distance measured is the unit from now on (lit while there is one)
- <!-- key: trio.measure-mode=1 --> 1: forget the unit — the next distance measured becomes it
- <!-- key: trio.measure-mode=2 --> C: clear — every measurement, and the unit
