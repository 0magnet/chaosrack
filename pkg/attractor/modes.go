package attractor

// The mode registry — THE single source of mode identity. Before this table,
// adding a mode meant touching ~14 registration sites (the <select> HTML, the
// generateForMode switch, isAttractorMode / isSkinnable / isAudioMode, the
// hash-mode validation list, the params/IC/description maps, and the uitool
// tour lists). Now: one ModeInfo row + one modeGroups placement (+ a
// registerGenerate call beside the mode's generator), and everything else
// derives. Untagged so the native tests and chaosrack uitool can read it too.

// ModeClass is the mode's broad behavior family.
type ModeClass int

// The mode classes.
const (
	ClassFlow3D     ModeClass = iota // 3-D ODE flow with a persistent trail
	ClassFlow4D                      // 4-D flow (hidden state) — equation-engine or bespoke
	ClassParametric                  // parametric curve traced in time (lissajou, graphic artist)
	ClassGeometry                    // static geometry (polyhedra, spheres, field lines)
	ClassAudio                       // audio display modes (spectrogram, xy scope, fvf)
	ClassMap                         // discrete map: x_{n+1} = f(x_n), drawn as points
)

// ModeInfo carries the derivable per-mode facts. Skin is explicit because it
// doesn't follow class exactly (magnetosphere is Geometry but not skinnable).
type ModeInfo struct {
	Label string
	Class ModeClass
	Skin  bool // spectrogram skin can be painted onto it
}

var modeInfo = map[string]ModeInfo{
	"rossler":        {"Rossler", ClassFlow3D, false},
	"lorenz":         {"Lorenz", ClassFlow3D, false},
	"chua":           {"Chua", ClassFlow3D, false},
	"aizawa":         {"Aizawa", ClassFlow3D, false},
	"sprott":         {"Sprott", ClassFlow3D, false},
	"thomas":         {"Thomas", ClassFlow3D, false},
	"halvorsen":      {"Halvorsen", ClassFlow3D, false},
	"chen":           {"Chen", ClassFlow3D, false},
	"dadras":         {"Dadras", ClassFlow3D, false},
	"rabinovich":     {"Rabinovich-Fabrikant", ClassFlow3D, false},
	"burkeshaw":      {"Burke-Shaw", ClassFlow3D, false},
	"lu":             {"Lü", ClassFlow3D, false},
	"newtonleipnik":  {"Newton-Leipnik", ClassFlow3D, false},
	"arneodo":        {"Arneodo", ClassFlow3D, false},
	"chenlee":        {"Chen-Lee", ClassFlow3D, false},
	"dequanli":       {"Dequan Li", ClassFlow3D, false},
	"threescroll":    {"Three-Scroll", ClassFlow3D, false},
	"wangsun":        {"Wang-Sun", ClassFlow3D, false},
	"lorenzmod2":     {"Lorenz Mod 2", ClassFlow3D, false},
	"simone":         {"Simone", ClassFlow3D, false},
	"rucklidge":      {"Rucklidge", ClassFlow3D, false},
	"genesiotesi":    {"Genesio-Tesi", ClassFlow3D, false},
	"shimizumorioka": {"Shimizu-Morioka", ClassFlow3D, false},
	"rikitake":       {"Rikitake Dynamo", ClassFlow3D, false},
	"moorespiegel":   {"Moore-Spiegel", ClassFlow3D, false},
	"bouali":         {"Bouali", ClassFlow3D, false},
	"lorenz84":       {"Lorenz-84", ClassFlow3D, false},
	"finance":        {"Finance", ClassFlow3D, false},
	"hindmarshrose":  {"Hindmarsh-Rose", ClassFlow3D, false},
	"wei":            {"Wei (no equilibrium)", ClassFlow3D, false},
	"sprottjerk":     {"Sprott Jerk", ClassFlow3D, false},
	"duffing":        {"Duffing Oscillator", ClassFlow3D, false},
	"hyperrossler":   {"Hyper-Rössler (4D)", ClassFlow4D, false},
	"custom":         {"Custom equation", ClassFlow4D, false},
	"lissajou":       {"Lissajous", ClassParametric, false},
	// turtle is a walk on a lattice, not a flow — nothing is integrated, so it
	// is not in the flow registry and FLOW sonification has no field to run.
	// It is a curve traced in time all the same, which is what gets it the
	// trail, the persist painting and Model Out SCAN.
	"turtle":        {"Turtle Path", ClassParametric, false},
	"graphicartist": {"Graphic Artist", ClassParametric, false},
	"pong":          {"Scope Pong", ClassParametric, false},
	"scopetext":     {"Fourier Text", ClassParametric, false},
	"scopeclock":    {"Scope Clock", ClassParametric, false},
	"bounceball":    {"Bouncing Ball", ClassParametric, false},
	"sprottmorph":   {"Sprott Morph", ClassFlow3D, false},
	"sprotta":       {"Sprott A", ClassFlow3D, false},
	"sprottb":       {"Sprott B", ClassFlow3D, false},
	"sprottc":       {"Sprott C", ClassFlow3D, false},
	"sprottd":       {"Sprott D", ClassFlow3D, false},
	"sprotte":       {"Sprott E", ClassFlow3D, false},
	"sprottf":       {"Sprott F", ClassFlow3D, false},
	"sprottg":       {"Sprott G", ClassFlow3D, false},
	"sprotth":       {"Sprott H", ClassFlow3D, false},
	"sprotti":       {"Sprott I", ClassFlow3D, false},
	"sprottj":       {"Sprott J", ClassFlow3D, false},
	"sprottk":       {"Sprott K", ClassFlow3D, false},
	"sprottl":       {"Sprott L", ClassFlow3D, false},
	"sprottm":       {"Sprott M", ClassFlow3D, false},
	"sprottn":       {"Sprott N", ClassFlow3D, false},
	"sprotto":       {"Sprott O", ClassFlow3D, false},
	"sprottp":       {"Sprott P", ClassFlow3D, false},
	"sprottq":       {"Sprott Q", ClassFlow3D, false},
	"sprottr":       {"Sprott R", ClassFlow3D, false},
	"sprotts":       {"Sprott S", ClassFlow3D, false},
	"henon":         {"Henon", ClassMap, false},
	"ikeda":         {"Ikeda", ClassMap, false},
	"clifford":      {"Clifford", ClassMap, false},
	"dejong":        {"Peter de Jong", ClassMap, false},
	"mira":          {"Gumowski-Mira", ClassMap, false},
	"tinkerbell":    {"Tinkerbell", ClassMap, false},
	"hopalong":      {"Hopalong", ClassMap, false},
	"standardmap":   {"Chirikov Standard Map", ClassMap, false},
	"polyhedron":    {"Polyhedron", ClassGeometry, true},
	"chestahedron":  {"Chestahedron", ClassGeometry, true},
	"sacred":        {"Sacred Geometry", ClassGeometry, false},
	"gyroid":        {"Gyroid", ClassGeometry, false},
	"algebraic":     {"Algebraic Surface", ClassGeometry, false},
	"nestedcube":    {"Nested Cube", ClassGeometry, true},
	"globe":         {"Globe", ClassGeometry, true},
	"torus":         {"Torus", ClassGeometry, true},
	"magnetosphere": {"Magnetosphere", ClassGeometry, false},
	"stlfile":       {"STL File", ClassGeometry, false},
	"spectrogram":   {"Spectrogram", ClassAudio, false},
	"xy":            {"XY Scope", ClassAudio, false},
	"fvf":           {"FVF Wobbulator", ClassAudio, false},
	// takens draws a TRAIL through the normal 3D pipeline (persist, gradient,
	// beam-dwell, Model Out SCAN), so it's Parametric, not Audio — the audio
	// stream is just its parameter source.
	"takens": {"Takens Embedding", ClassParametric, false},
	// stereo is the same kind of thing as takens and Parametric for the same
	// reason: a trail through the normal 3D pipeline whose coordinates happen
	// to come from the audio. What differs is where the axes come from — two
	// recorded channels rather than one channel's own past.
	"stereo": {"Stereo Embedding", ClassParametric, false},
	// polar is the takens trail again with the bounding changed: the delay
	// vector's LENGTH goes through a curve that cannot exceed 1 while its
	// direction is left exactly as it was, so the figure lives in a sphere
	// rather than in the cube that bounding each coordinate separately
	// produces. Parametric for the same reason the other two are.
	"polar": {"Polar Embedding", ClassParametric, false},
	// bifurcation renders a progressive 2D scatter through the trail
	// pipeline; Parametric so persist/gradient/points sizing apply.
	"bifurcation": {"Bifurcation", ClassParametric, false},
	// poincare is the same kind of thing for the same reason: a scatter that
	// accumulates through the trail pipeline. Parametric and not Flow3D even
	// though a flow is what it integrates — what it DRAWS is not a trajectory,
	// and filing it as a flow would offer it to every consumer that reaches
	// for dynamics.FlowFor4 (Model Out FLOW, the ring beam, the section overlay itself)
	// as a system to integrate, which it is not.
	"poincare": {"Poincaré Section", ClassParametric, false},
	// recurrence is Audio for the same reason the spectrogram is: it is a
	// texture drawn on a plane, with no trail to persist, gradient or scan.
	"recurrence": {"Recurrence Plot", ClassAudio, false},
	// The RTA is Audio for the recurrence plot's reason: it is a picture drawn
	// on the screen rather than a trajectory, with no trail to persist, gradient
	// or scan. It draws with its own program, as the xy scope does.
	"rta": {"RTA — Octave Bands", ClassAudio, false},
	// The transfer function is the same kind of thing: curves drawn on the
	// screen with their own program, not a trajectory through the trail pipeline.
	"xfer": {"Transfer Function", ClassAudio, false},
	// The waterfall is Parametric rather than Audio: it is a genuine 3-D surface
	// and rides the same vertex pipeline the attractors do, so it gets the
	// camera, the drag-to-rotate and the gradient. It is the one analyzer here
	// that could not be a flat panel.
	"waterfall": {"Waterfall — Spectral Decay", ClassParametric, false},
	// The spectrum on a helix, an octave to the turn (pitchspiral.go).
	"pitchspiral": {"Pitch Spiral", ClassAudio, false},
	// A terminal is not audio and not a dynamical system; it is a live picture
	// on a plane, which is what ClassGeometry already covers for the modes that
	// are a surface rather than a trajectory.
	"terminal": {"Terminal", ClassGeometry, false},
	// The same kind of thing as the terminal — a live picture on a plane —
	// with one of tuiwasm's demos running on it instead of a shell.
	"termanim": {"Terminal Animation", ClassGeometry, false},
	"hostterm": {"Host Shell", ClassGeometry, false},
	"desk":     {"Desk", ClassGeometry, false},
	// Not a picture on a plane but terminals in depth: 0magnet/lattice drawn
	// across 3N transparent sheets (lattice_js.go). Geometry, so it turns.
	"lattice": {"Lattice", ClassGeometry, false},
	// A full-screen fragment shader, its own format, ISF or Shadertoy's
	// (shader_js.go). A picture drawn over the screen from the sound, as the
	// RTA is, with no trail, so Audio.
	"shader": {"Shader", ClassAudio, false},
	// The camera scanned into lines pushed out by its brightness, after the
	// Rutt/Etra Scan Processor (ruttetra.go). Lines remade each frame from
	// the picture, drawn as a wireframe is, so Geometry.
	"ruttetra": {"Rutt-Etra", ClassGeometry, false},
}

// modeLabel is a model's display name, or its key when it has none.
func modeLabel(mode string) string {
	if mode == "" {
		return ""
	}
	if info, ok := modeInfo[mode]; ok && info.Label != "" {
		return info.Label
	}
	return mode
}

// modeGroups is the mode <select>'s layout — ordered optgroups of ordered
// keys. A key may appear in more than one group (xy is in Scope and Audio;
// custom is in Attractors and Custom); the nested category/model selector
// knobs derive from this same structure at runtime.
var modeGroups = []struct {
	Label string
	Keys  []string
}{
	// The Sprott systems are in here rather than in a category of their own.
	//
	// They used to be the next heading down, on the argument that a catalog
	// from one 1994 paper is its own subject. What that produced on the panel
	// was a row holding a rotary, a monitor and TWO knobs — because nineteen
	// systems that differ only in their coefficients share one parameter set,
	// so there is almost nothing for a Sprott row to show. A bay that is
	// mostly its own monitor is a heading pretending to be an instrument.
	//
	// Folded in, they are what they always were: nineteen more attractors,
	// reached by the Attractors rotary like every other flow, with the morph
	// at the head of them because it is the one that moves between them. The
	// row that held them is gone, and so is its monitor — both derived from
	// this list, so deleting the group deletes them.
	{"Attractors", []string{"rossler", "lorenz", "chua", "aizawa", "sprott", "thomas",
		"halvorsen", "chen", "dadras", "rabinovich", "burkeshaw", "lu", "newtonleipnik",
		"arneodo", "chenlee", "dequanli", "threescroll", "wangsun", "lorenzmod2", "simone",
		"rucklidge", "genesiotesi", "shimizumorioka", "rikitake", "moorespiegel", "bouali",
		"lorenz84", "finance", "hindmarshrose", "wei", "sprottjerk", "duffing",
		"hyperrossler",
		"sprottmorph", "sprotta", "sprottb", "sprottc", "sprottd",
		"sprotte", "sprottf", "sprottg", "sprotth", "sprotti", "sprottj", "sprottk",
		"sprottl", "sprottm", "sprottn", "sprotto", "sprottp", "sprottq", "sprottr", "sprotts",
		// The system you type, last: every other entry is a system someone
		// published and this one is whichever you write, but it is a flow and
		// this is where the flows are. It was a category of its own, whose
		// head was a screen and a knob with one position on it; here it is
		// one more position on the Attractors 2 knob, and its Equation and
		// Parameters panels come up in that bay when it runs.
		"custom"}},
	// Discrete maps sit with the other dynamical systems rather than after the
	// geometry: they are the same subject read one iterate at a time instead of
	// one integration step at a time, and burying them past the polyhedra would
	// repeat the mistake that hid the turtle.
	//
	// The bifurcation plot and the Poincaré section are here too. The first is
	// a map's, and the second is how a flow is MADE a map — the first-return
	// map on a plane it keeps crossing. They were an Analysis row of their
	// own, and Maps and Analysis were thirteen slots between them, one more
	// than a bay; under one head they share one.
	{"Maps", []string{"henon", "ikeda", "clifford", "dejong", "mira",
		"tinkerbell", "hopalong", "standardmap", "bifurcation", "poincare"}},
	// Nor is the STL mode a shape. It is a model browser: a loader for a file
	// off disk plus a catalog of built-in solids — the rack, the geometry and
	// every attractor swept as a tube — generated in the browser.
	{"Solids", []string{"stlfile", "terminal", "termanim", "hostterm", "desk", "lattice"}},
	// The Polyhedron is geometry — built, not integrated — and shares
	// Geometry's monitor and selector. It was five models (the Platonic
	// solids, one knob each) and the Sphere a sixth; the solids are one model
	// with knobs between them now (conway_js.go), and the Sphere was the
	// Globe without its parallels. The Chestahedron sits beside it: Frank
	// Chester's seven-faced solid and its forms (chester_js.go).
	// The Gyroid and the Algebraic Surface are the surfaces given by an
	// equation (implicitsurface.go), several to a model on its FORM knob.
	{"Geometry", []string{"polyhedron", "chestahedron", "sacred", "gyroid", "algebraic", "nestedcube", "globe", "torus", "magnetosphere"}},
	// The turtle is not geometry. It is an integer sequence read as
	// turn-and-step — arithmetic that happens to draw — with its own camera,
	// tinting, physics and closure classification. Filed next to "globe" and
	// "torus" it read as one more primitive, which is the wrong thing to tell
	// someone about the most distinctive model in the app.
	{"Sequences", []string{"turtle"}},
	// The scope is the line between the rack's two halves (domainLine in
	// racksection.go): everything above is drawn in three dimensions, and
	// everything below is signal. The generators are the bay under it.
	{"Scope", []string{"lissajou", "graphicartist", "pong", "scopetext", "scopeclock", "bounceball", "xy"}},
	// The three embeddings are one subject, so they get one row.
	//
	// They were the tail of Scope, and adjacent there — but Scope is wider
	// than a bay, so buildCategoryRow divides it into bay-sized groups, and
	// the division fell between stereo and polar: two of them under one
	// monitor and the third alone in the next bay, which says they are
	// unrelated.
	//
	// The mode table above already argues the opposite, twice: "stereo is the
	// same kind of thing as takens", and polar "is the takens trail again with
	// the bounding changed". All three reconstruct a state space from a signal
	// and all three are steered by a delay. Giving them a category is the same
	// move Sequences and Solids are — a thing that is not what it was filed
	// under gets its own row — and it is the only way to GUARANTEE they share
	// a bay, because a category row is what a bay is cut from.
	//
	// They were in Audio as well, and xy in Scope and Audio both, while the
	// rows were cards. With every row a bank they are in one row each: a
	// model's controls are built in the first row that has it, so a second
	// row's bank showed blanks for it, and its bay played a model none of
	// whose knobs were in front of it.
	{"Embeddings", []string{"takens", "stereo", "polar"}},
	{"Audio", []string{"spectrogram", "fvf", "recurrence", "rta", "xfer", "waterfall", "pitchspiral", "shader"}},
	// What the camera shows (docs/camera.md).
	{"Video", []string{"ruttetra"}},
}

// defaultMode is the <select>'s initially-selected entry.
const defaultMode = "globe" //nolint:unused // only the js build draws, so the native one never calls it

// knownMode reports whether a key names a registered mode (hash validation).
func knownMode(key string) bool { _, ok := modeInfo[key]; return ok }

// isAttractorMode: modes that integrate/trace into the trail buffer (and so
// support trail-length, sonification SCAN, persist painting, …).
func isAttractorMode(mode string) bool {
	switch modeInfo[mode].Class {
	case ClassFlow3D, ClassFlow4D, ClassParametric, ClassMap:
		return true
	}
	return false
}

// isSkinnable: the spectrogram skin can be painted onto it.
func isSkinnable(mode string) bool { return modeInfo[mode].Skin } //nolint:unused // only the js build draws, so the native one never calls it

// isSpectroSurface: audio modes drawn as the textured spectrogram plane.
func isSpectroSurface(mode string) bool { return mode == "spectrogram" || mode == "fvf" } //nolint:unused // only the js build draws, so the native one never calls it

// isTexturePlane: every mode that is a texture on a quad rather than geometry
// — the spectrogram family and the recurrence plot. They share a camera: face
// on, still, and framed to the quad, because a picture read as a picture is
// unreadable edge-on and worse tumbling.
func isTexturePlane(mode string) bool { //nolint:unused // only the js build draws, so the native one never calls it
	return isSpectroSurface(mode) || mode == "recurrence" || mode == "terminal" ||
		mode == "termanim" || mode == "hostterm" || mode == "desk"
}

// isFlatScope: the plane figures, which come up face-on and still when
// chosen and at boot rather than in a random pose or another model's
// (faceFlatModel, and the native rack's pose). docs/controls.md says which.
func isFlatScope(mode string) bool {
	// The maps are 2-D — the third coordinate is only there because the
	// pipeline is 3-D — so they boot face-on for the same reason the scope
	// screens do: edge-on, a plane figure is a line. The bifurcation diagram
	// is a plot, parameter against value, and unreadable at an angle.
	if modeInfo[mode].Class == ClassMap {
		return true
	}
	switch mode {
	case "pong", "scopetext", "scopeclock", "bounceball", "bifurcation":
		return true
	}
	return false
}

// ModeKeys returns every registered key whose class is in the given set, in
// stable modeGroups order without duplicates — exported for chaosrack uitool's
// tour/gallery lists.
func ModeKeys(classes ...ModeClass) []string {
	want := map[ModeClass]bool{}
	for _, c := range classes {
		want[c] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, g := range modeGroups {
		for _, k := range g.Keys {
			if !seen[k] && want[modeInfo[k].Class] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	return out
}

// runsOnSpeed reports whether the Speed control does anything to mode: a
// flow integrates Speed's sub-steps (or its dt scaled below ×1), and an
// animation plays at Speed's rate. Geometry, maps and the analysis displays
// have no clock of their own for it to set, and their bank shows Speed's
// position dark (rackcategory_js.go).
func runsOnSpeed(mode string) bool { //nolint:unused // only the js build has a bank
	switch modeInfo[mode].Class {
	case ClassFlow3D, ClassFlow4D:
		return true
	}
	switch mode {
	case "lissajou", "pong", "scopetext", "bounceball", "sprottmorph", "graphicartist", "turtle", "custom":
		return true
	}
	return false
}

// IsFlatScope reports whether a model is a plane figure that comes up
// face-on (isFlatScope).
func IsFlatScope(mode string) bool { return isFlatScope(mode) }

// IsAttractorMode reports whether mode integrates a trajectory: a flow, a
// map or a traced curve.
func IsAttractorMode(mode string) bool { return isAttractorMode(mode) }
