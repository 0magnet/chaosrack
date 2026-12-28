package scene

import "github.com/0magnet/chaosrack/pkg/transition"

// A scene's transitions by the names its hosts use. They are pkg/transition's.
type (
	TransitionStep   = transition.Step
	TransitionCanvas = transition.Canvas
	MaskLevels       = transition.MaskLevels
	MaskImages       = transition.MaskImages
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
