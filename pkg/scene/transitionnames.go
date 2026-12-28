package scene

import "github.com/0magnet/chaosrack/pkg/transition"

// The pieces of a transition are those of pkg/transition, by the names that a
// scene's hosts use.
type (
	// TransitionStep is a transition as it stands at a moment.
	TransitionStep = transition.Step
	// TransitionCanvas is what a transition is drawn on.
	TransitionCanvas = transition.Canvas
	// MaskLevels is a mask as levels.
	MaskLevels = transition.MaskLevels
	// MaskImages is a mask as pictures.
	MaskImages = transition.MaskImages
)

// TransitionKinds are the kinds a transition may be.
var TransitionKinds = transition.Kinds

// The functions of pkg/transition.
var (
	TransitionOf       = transition.Of
	TransitionStepOf   = transition.StepOf
	TransitionParse    = transition.Parse
	TransitionUniforms = transition.UniformsOf
	TransitionBlend    = transition.Blend
	MaskImagesNew      = transition.MaskImagesNew
)
