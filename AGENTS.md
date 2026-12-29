# AGENTS.md

Guidance for AI coding agents working in this repository.

## Communication style

Use simple direct language everywhere outside the code. That includes commit
messages, issues and review comments.

Lead with the change and the reason for it. Include a measurement, a table or
a log excerpt only where it is the evidence for a claim.

Avoid extra colons, semicolons and dashes. Write plain sentences instead.

## Comments

Omit redundant comments. Where a comment is needed, keep it short. Where a
comment records a specific requirement, cite the source.

## Naming

Every name says what it is. A reader should know what a function does or what
a type holds from its name alone, without opening the definition.

Build names from the general to the specific, so related names share a prefix
and sort next to each other. The package name is part of every call site, so
do not repeat it in the names inside it.

These names do not describe anything and are not used for new code: `Data`,
`Info`, `Tmp`, `Temp`, `Item`, `Thing`, `Stuff`, `Misc`, `Do`, `Handle`,
`Handler`, `Process`, `Manager`, `Helper` and `Util`, alone or as the whole
meaning of a longer name. Name a package after its subject, never `util`,
`common`, `helpers` or `misc`. A bare `Get` is only acceptable on a type whose
name already says what it returns.

Booleans take no `is` or `has` prefix. Write `sorted`, not `isSorted`.

Abbreviations are allowed only where they are the usual name, such as `ID`,
`URL` or `JSON`.

Go keeps a few conventions that these rules do not override. Error types keep
the `Error`, `Unwrap`, `Is` and `As` methods that the standard library calls.
Receivers and loop indexes keep their short names.

Renaming an exported identifier is a change of its own, with a table of the
old and new names in the commit message. Never rename anything that leaves the
process: CLI commands, flags, file formats and JSON fields are used by other
programs.

In this repository, `formLink`, `formStill` and `formsGallery` in pkg/uitool share
their prefix and sort together, and a caller writes `chester.Intersect`, not
`chester.ChesterIntersect`.

## No coding tool attributions

Never add `Co-Authored-By`, a "Generated with" footer, or any other coding tool
attribution to a commit, issue or comment.

## Verify before you submit

Run the change. Do not submit code that is only plausibly correct. Where
something was not verified, say so plainly rather than implying it was.

A speed claim about a hot loop needs more than one build to back it. Where the
linker places a loop can move a benchmark by 30 to 40 percent with no change
to the code (skycoin-cx #470). Compare medians over several builds, or count
the operations, before calling a change faster or slower.

## Commits

The subject line is `package: lowercase summary` with no trailing period. Use
`all:` for a repository wide change. Any behavior change gets a body giving the
symptom, the cause and the fix.

Commits go to `main` directly.

## Working in this repository

`make check` runs the linters, `go vet`, the tests, `readme-check` (the pages of
`docs/models` and `docs/modules`) and the guards. `make test-wasm` runs the js/wasm tests under
Node.

The wasm builds are not committed. CI publishes them to the `wasm` release.
`make wasm` rebuilds the Go one that a local `chaosrack serve` embeds, so run it
after a change to the page. `make tinywasm` takes a long time and belongs on a
big machine or CI.

`make check-names` enforces the Naming section, and `make check-inits` fails on
a `func init()` outside package main. Today's violations are listed in
`scripts/guard/`, and those allowlists only shrink.

## The documentation

README.md is the front page, for someone who has never heard of chaosrack. Keep
it short and in plain words. Everything else goes on a page of its own under
`docs/`, or in the manual, with a line in the README's "Where to read more".

`docs/models` and `docs/modules` are written whole by `chaosrack uitool readme`.
Change what they say in the manual's text or in pkg/uitool, not in the pages. A
module in a new bay needs a page in `modulePageList` (modulepages.go).

Every document is a page of the website too, made from the markdown at the deploy
(`uitool documents`). Its links are written for GitHub, and HTML in it has to be
closed in its place.

A test follows every relative link, picture and heading in every page, so a
page or a heading that moves takes its links with it. The `<a name>` marks in
README.md keep the addresses of its old sections working. Leave them there.

## Adding a model

A model is described once, by a `Model` value in pkg/attractor (model.go says
what each field means). The selector, the panel, the Mod matrix, the Grid's
sweeps, the native rack, `chaosrack render` and the pages of `docs/models` read
it from there.

For a model drawn as lines, such as the Minimal Surfaces (implicitsurface.go):

1. Write one new file in pkg/attractor with a `Model`: its key, label, class
   and flags, its `Knobs`, and `Lines`, a function from the knobs' values to a
   wireframe. `Equation` gives the Equation module's four lines. Mathematics of
   any size goes in a package of its own, as pkg/implicit is. Knob ids start
   with the model's key and are never changed later, because links hold them.
2. Add the value to `modelGroups` in modes.go, in its group. That line is its
   place in the selector.
3. Write its entry in manual/models.md (`model.KEY`) and one for each knob in
   manual/parameters.md (`p.ID`). Tests fail until they are there.
4. Say in `Picture` which knob its loop on the model pages swings. A picture that
   needs a sound, a link's settings or more than one knob goes in uitool's
   portraittable.go instead.
5. Run `make catalog MODELS=KEY`, which captures the model's bank for the native
   rack on top of the last capture (it refuses, and says why, when more of the
   panel has changed: run `make catalog` then), `chaosrack uitool portraits` for
   the pictures, and `chaosrack uitool readme`, which writes its entry on its
   group's page in `docs/models` and its picture in the index there. Raise the
   count of the models in README.md by one.

A flow or a map needs no `Lines`. Its equations and constants go in
pkg/dynamics, and a one line `Model` with them as text goes in modelflows.go.

A model drawn from the sound, the camera or its own running state also needs a
generator on the page (`registerGenerate`), the variables its controls write
(`paramValues` in paramdefs_js.go), and drawing code in pkg/rackhost for the
`Native` way it names. A model that the spectrogram skin can cover needs a
mesh in `buildSkinMesh`.

A model drawn from the sound that remembers what it has heard (`SoundFigure`)
needs none of that when it is a `BeamFigure`. Its `Model` names the function that
makes the figure and its `Readouts`, whose texts are the figure's
(`ReadoutFigure`), and the page, the native rack and `chaosrack render` run it. A
Math model says so by `mathModel`.

Knobs added to a model later go at the end of its list, with `Unswept` set, so
that the positions links hold stay where they are.

## Adding a module

A module of the rack is described once, by a `RackModule` value in pkg/attractor
(module.go says what each field means). The page builds its panel from it. Its
bay and place, its links, Reset All, the native rack's screens and readouts and
the pages of `docs/modules` read it too.

1. Write one new file in pkg/attractor with a `RackModule`: its title, section
   and page, its element's `ID`, and its `Cells`, one `ControlDesc` for each knob
   or selector with its id, range, default and `PermaKey`. A picture goes in
   `Screen`, and the switches and buttons under it in `Switches` and `Presses`. A
   switch with a cell to itself says which with `Cell`.
   Ids and link keys are never changed later, because links hold them.
2. Add the value to `rackModules` in module.go. That line is its place in the
   rack.
3. Write what its controls do on the page, a `modulePage` by control id, in one
   file, and name it in `modulePages` (modulepages_js.go). A module that is more
   than cells and a screen builds the rest in its `face`. What moves by itself
   goes in `frame`, and `screened` is given its canvas.
4. Write what they do in the native rack, in a file of pkg/rackhost, and name it
   in `moduleSounds` (sound.go) with `attractor.ModuleOf(key).Has`, which says
   which controls are its own. Its screen goes in `moduleScreens`
   (canvases.go). Mathematics and sound that both racks need go in a package of
   their own, as pkg/wander is, so that the two agree.
5. Write its entries in the manual: the module's `Doc`, one for each control by
   its id, and one for each position as `ID=VALUE`. Add its place to
   manual/bays.md. Tests fail until the entries are there.
6. Run `make catalog`, which captures the panel for the native rack, `chaosrack
   uitool modules` for its picture, and `chaosrack uitool readme`. Raise the
   counts in rackcatalog_test.go. A control with no effect until another is
   turned needs a line in `trialRules` (rackhost's controleffect_test.go).

A knob added to a module is a line in its `Cells`, what it does on the page and
natively, its entry in the manual, and `make catalog`. A knob of the synth's needs
a case in `Params.Field` and, for a Looper's layer to keep it, a line in
`stateNumbers`, both in pkg/keysynth.

A module that is a column of the Mixer or a source of the Mod matrix is named
there too: `mixSources` (mixer_js.go) with `mixKeys` (rackhost's sound.go), and
`modChannels` (modroute.go).
