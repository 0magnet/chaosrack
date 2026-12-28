# chaosrack Operator's Manual

This manual describes the chaosrack front panel: its bays, the modules
mounted in them, and the function of each control. It is the same text as
the panel's tooltips and the Info window. Served by the instrument at
**/manual**, it is generated from the panel as currently configured, so each
control is listed at its present address.

The manual is in three parts:

1. **Introduction**: conventions, addressing and signal flow (this section).
2. **The rack, bay by bay**: each bay as mounted, with every module and
   control in it.
3. **Models**: each model and the function of each of its parameters.

## Using this page

Each bay is shown as installed, and its controls are live: operating a
control here operates the instrument. **⧉ window** beside a bay's heading
detaches the bay into a resizable window, which stays in place while the
text scrolls beneath it; closing the window returns the bay to the page.
The page opens with the rack on and the display in a window of its own.
Closing that window turns the MODEL knob to OFF; **⧉ the model**, at the top
of the side bar, opens it again and brings the model back. The rest of the
rack stays on until the Console's Power switch is turned off.

Each control carries an address tag. Pointing at an entry in the text
highlights the tag of the control it describes.

## On a phone

A narrow upright screen, 600 pixels wide or less, shows the rack one
module at a time: the model on top, a strip of tabs naming the modules,
and the module under it as wide as the screen. The page and the native
rack (Gio, and the Android app) lay it out the same way.

- **Swipe** left or right to go to the next module or back. A drag down
  scrolls a module taller than the screen.
- **A tab** goes straight to its module.
- **Wide modules** keep their knobs big enough for a finger. A module
  wider than about three slots on a phone is shown a few whole slots at a
  time, in pages, and its tab says which page shows, as in
  **Visual · Model 2/4**. A swipe goes through its pages before moving to
  the next module.
- **◐** at the strip's right end hides the model and gives the whole
  screen to the module. Pressed again, it brings the model back.
- **▦** goes back to the whole rack. A **▯** button then brings the phone
  layout back.

The page remembers the choice of layout. Adding `?phone=1` to the address
asks for the phone layout on any screen and `?phone=0` for the whole rack.
A native rack takes the same choice from `CHAOSRACK_PHONE`: `auto`,
`phone` or `rack`.

## Addresses

Every control has an address of the form **bay.column.row**. The address
begins the control's tooltip and indexes the bay listings below.

- **bay**: the number on the bay's left ear.
- **column**: the slot the control occupies, counted from the bay's left
  edge. A bay is twelve slots wide, one slot being the narrowest module
  width, so columns run 1 to 12.
- **row**: the bay's control row, 1 (top) to 3 (bottom).

Examples: 1.3.1 is row 1 of column 3 in bay 1, and the control to its right
is 1.4.1. A module is addressed by its first column: the Visual monitor
occupies two slots and is 1.1, so the bank beside it begins at 1.3.

Where two or more controls share a cell (a knob and its readout, a column
of switches), each is given a letter, top to bottom and then left to right:
4.2.1.a, 4.2.1.b. A part spanning several cells (a monitor screen, a scope
tube, a pin matrix, the keybed) takes the address of its top-left cell.

Modules are repositioned when the rack is fitted to a window, so addresses
describe the current layout. They are read from the panel each time this
page is generated and are not stored.

## The P-unit

Most panel positions use one standard control, the **P-unit** (program
unit). Each P-unit has:

- a legend display along its left edge;
- a setting display above an endless encoder with an LED ring (click the
  setting display to list every position);
- a step readout with its own trim knob, and a reset;
- three buttons, **+ 0 −**, along its right edge.

A P-unit is programmable. In a model bank, the MODEL selector assigns each
P-unit to a parameter of the selected model, and the displays show the
current assignment. A selector or a switch is the same unit operating in
detented steps. Every position of the model bank, and every cell of the Grid, Lattice,
Display and Layers · Colors modules, is a P-unit.

## Signal flow

```text
 SOURCES                        MIXER                         DESTINATIONS
                        a pin at a column/row
                        intersection routes the
                        source to that bus
 CAP L, CAP R ──────────────┐                     ┌──▶ SPK L, SPK R ──▶ speakers
   system audio             │                     │     (capture excluded)
   or microphone            │   ┌─────────────┐   │
 GEN 1 2 3 4 ───────────────┼──▶│  pin matrix │───┼──▶ RACK L, RACK R ─▶ rack bus
 MODEL X Y Z (Model Out) ───┤   └─────────────┘   │         │
 KEYS, DRUMS, MATRIX,       │                     └──▶ MOD A, MOD B ──▶ Mod matrix only
   SOUNDS (model voices) ───┘                                │
                         ┌───────────────────────────────────┤
                         ▼                  ▼                ▼
                     meters           audio models      Mod matrix ──▶ any knob
                    (Console)      (Audio, Scope rows)  (RACK, A, B, HEAD)

 Scope inputs: RACK L/R, or any single source: CAP L/R, GEN 1–4, MODEL X–Z.
```

Every audio source is a column of the **Mixer**, and goes only where it is
pinned. At power-up the capture is pinned to the rack bus and the four
instrument columns to the speakers. The rows are buses:

- **SPK L, SPK R**: monitor output to the speakers.
- **RACK L, RACK R**: the rack bus, read by the meters, the audio-driven
  models, the scopes' RACK inputs and the Mod matrix.
- **MOD A, MOD B**: modulation sends, read only by the Mod matrix. A
  generator or the model can drive a parameter through them without being
  heard or appearing on the meters.

A source may be pinned to any number of buses. The capture inputs (system
audio or microphone) have no speaker pins: the speakers already carry that
signal, and routing it back to them would form a feedback loop.

The **Effects** bay changes a sound on its way: one source before its pins, or
with SRC on all the speakers and the rack bus after theirs. Every effect in it
has a switch and is off until switched on, and with none on the bay is a
straight wire. SRC and WET, on the Effects module, are for all of them.

The **Mod** matrix converts signals into control movement. Its columns are
sources (the rack bus, MOD A or B, or the model's own x, y, z and r at the
head of its trail); its rows are destination parameters.

## Maintaining this manual

The text is held in the markdown files in the repository's `manual/`
directory, one per area of the panel. Each entry is a paragraph or list item
preceded by a comment giving its key, the identifier the panel looks it up
by:

```markdown
### Solo

<!-- key: gen-solo -->
Solo: routes only this generator to the rack bus and the speakers.

- <!-- key: color-map=5 --> heat: black through red and orange to white
```

A key containing `=` names one position of a selector. `{name}` in an entry
is substituted by the panel (a generator number, a model name). The comments
are not rendered, so the files remain readable as plain markdown, and the
tests verify that every key the panel's code names literally is present.

Run the server with `--manual-dir manual` to generate this page from the
files on disk rather than the built-in copy; edits then appear on reload.
