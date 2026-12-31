package attractor

// The mode registry: the selector's groups and what is asked of a mode. A
// model is described once, by its Model (model.go); modelGroups below is where
// it stands in the selector, and everything else derives. Untagged so the
// native rack, the tests and chaosrack uitool read it too.

// ModeClass is the mode's broad behavior family.
type ModeClass int

// The mode classes.
const (
	ClassFlow3D     ModeClass = iota // 3-D ODE flow with a persistent trail
	ClassFlow4D                      // 4-D flow (hidden state) — equation-engine or bespoke
	ClassParametric                  // parametric curve traced in time (lissajou, graphic artist)
	ClassGeometry                    // static geometry (polyhedra, spheres, field lines)
	ClassAudio                       // audio display modes (spectrogram, xy scope)
	ClassMap                         // discrete map: x_{n+1} = f(x_n), drawn as points
)

// ModeInfo carries the derivable per-mode facts. Skin is explicit because it
// doesn't follow class exactly (magnetosphere is Geometry but not skinnable).
type ModeInfo struct {
	Label string
	Class ModeClass
	Skin  bool // spectrogram skin can be painted onto it
}

// modelGroups are the models in the selector's order: ordered headings of
// ordered models, which the nested category/model selector knobs derive from
// too. A model is registered by standing in this list.
var modelGroups = []modelGroup{
	// The flows and the maps, by kind (modelkinds.go).
	{"Classics", modelsClassic},
	{"Sprott", modelsSprott},
	{"Jerk", modelsJerk},
	{"4-D Flow", modelsFour},
	{"Circuits", modelsCircuit},
	{"Physics", modelsPhysics},
	{"Life", modelsLife},
	{"Maps", modelsMaps},
	{"Fractals", modelsFractal},
	// Nor is the STL mode a shape. It is a model browser: a loader for a file
	// off disk plus a catalog of built-in solids — the rack, the geometry and
	// every attractor swept as a tube — generated in the browser.
	{"Solids", []Model{modelSTLFile, modelTerminal, modelTermAnim, modelHostTerm, modelDesk, modelLattice}},
	// The Polyhedron is geometry — built, not integrated — and shares
	// Geometry's monitor and selector. It was five models (the Platonic
	// solids, one knob each) and the Sphere a sixth; the solids are one model
	// with knobs between them now (conway_js.go), and the Sphere was the
	// Globe without its parallels. The Chestahedron sits beside it: Frank
	// Chester's seven-faced solid and its forms (chester_js.go).
	// The Minimal Surfaces and the Algebraic Surface are those given by an
	// equation (implicitsurface.go), several to a model on its FORM knob.
	{"Geometry", []Model{
		modelPolyhedron, modelChestahedron, modelSacred, modelPolychora, modelQuasicrystal,
		modelGyroid, modelSoapFilm, modelAlgebraic, modelOneSided, modelKnots,
		modelNestedCube, modelGlobe, modelTorus, modelMagnetosphere, modelVibration,
	}},
	// The turtle is not geometry. It is an integer sequence read as
	// turn-and-step — arithmetic that happens to draw — with its own camera,
	// tinting, physics and closure classification. Filed next to "globe" and
	// "torus" it read as one more primitive, which is the wrong thing to tell
	// someone about the most distinctive model in the app.
	{"Sequences", []Model{modelTurtle, modelRemainderCircle, modelCurlicues}},
	// The scope is the line between the rack's two halves (domainLine in
	// racksection.go): everything above is drawn in three dimensions, and
	// everything below is signal. The generators are the bay under it.
	{"Scope", []Model{
		modelLissajous, modelGraphicArtist, modelPong, modelScopeText, modelScopeClock,
		modelBounceBall, modelXY,
	}},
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
	{"Embeddings", []Model{modelTakens, modelStereo, modelPolar, modelQuad, modelSoundTube}},
	{"Audio", []Model{
		modelSpectrogram, modelRecurrence, modelRTA, modelTransfer, modelWaterfall,
		modelPitchSpiral, modelHarmony, modelSongSphere, modelPlayedString, modelShader,
	}},
	// Ideas from mathematics, drawn. The notes light all but the last
	// (mathfigures.go, coupledpair.go).
	{"Math", []Model{modelNumberTree, modelRubberBands, modelUnitDistances, modelChairTiling, modelZetaPath, modelEllipticCurve, modelFoldlessMap, modelBilliards, modelBilliardRoom, modelFlatChord, modelDoubleCover, modelBasins, modelHopfRings, modelHilbertCurve, modelRoughWave, modelWhitneyDots, modelCoupledPair}},
	// What the Video bay or the camera shows (docs/camera.md).
	{"Video", []Model{modelVideo, modelVideoCube, modelRuttEtra, modelScanimate, modelVideoMusic, modelColorCloud, modelWaveform3D, modelSlowScan, modelOscilloscope}},
}

// modeGroups are modelGroups' headings and keys. The audio rack leaves only
// its own (audioRackGroups).
var modeGroups = func() (out []modeGroup) {
	for _, g := range modelGroups {
		keys := make([]string, len(g.Models))
		for i, m := range g.Models {
			keys[i] = m.Key
		}
		out = append(out, modeGroup{g.Label, keys})
	}
	return out
}()

// modeGroup is a heading of the selector and the keys under it.
type modeGroup struct {
	Label string
	Keys  []string
}

// modeInfo is each registered mode's ModeInfo.
var modeInfo = func() map[string]ModeInfo {
	out := make(map[string]ModeInfo, len(modelsByKey))
	for k, m := range modelsByKey {
		out[k] = ModeInfo{m.Label, m.Class, m.Skin}
	}
	return out
}()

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

// PhosphorBeam is how many points of a trail are drawn a frame on a phosphor. Its afterglow
// makes the trail of that short piece moving on.
const PhosphorBeam = 600

// PhosphorBeamed reports whether mode is drawn so: one whose points are how far it has run,
// and not how finely a window of the sound is drawn.
func PhosphorBeamed(mode string) bool { return isAttractorMode(mode) && !ModelOf(mode).Window }

// isSpectroSurface: audio modes drawn as the textured spectrogram plane.
func isSpectroSurface(mode string) bool { return mode == "spectrogram" } //nolint:unused // only the js build draws, so the native one never calls it

// isTexturePlane: every mode that is a texture on a quad rather than geometry
// — the spectrogram family and the recurrence plot. They share a camera: face
// on, still, and framed to the quad, because a picture read as a picture is
// unreadable edge-on and worse tumbling.
func isTexturePlane(mode string) bool { return ModelOf(mode).Plane } //nolint:unused // only the js build draws, so the native one never calls it

// isFlatScope: the plane figures, which come up face-on and still when
// chosen and at boot rather than in a random pose or another model's
// (faceFlatModel, and the native rack's pose). docs/controls.md says which.
//
// The maps are 2-D — the third coordinate is only there because the
// pipeline is 3-D — so they boot face-on for the same reason the scope
// screens do: edge-on, a plane figure is a line.
func isFlatScope(mode string) bool {
	m := ModelOf(mode)
	return m.Class == ClassMap || m.FaceOn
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
	m := ModelOf(mode)
	return m.Class == ClassFlow3D || m.Class == ClassFlow4D || m.Clocked
}

// IsSplit reports whether the Fore knob cuts mode in two: an attractor's trace or a
// solid, and no picture on a plane, which is all at one depth.
func IsSplit(mode string) bool {
	return isAttractorMode(mode) || modeInfo[mode].Class == ClassGeometry && !isTexturePlane(mode)
}

// IsFlatScope reports whether a model is a plane figure that comes up
// face-on (isFlatScope).
func IsFlatScope(mode string) bool { return isFlatScope(mode) }

// IsAttractorMode reports whether mode integrates a trajectory: a flow, a
// map or a traced curve.
func IsAttractorMode(mode string) bool { return isAttractorMode(mode) }
