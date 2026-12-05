package scenekit

// Scene is a scene's functions. Frame is required; Init, when nil, answers
// a scene that is not a loop, on black.
type Scene struct {
	Init  func(Setup) Plan
	Frame func(In) Out
}

// registered is the scene Use was given.
var registered Scene

// Use registers the scene. Call it from a package-level variable, which runs
// as the module starts: a WASI reactor never calls main.
//
//	var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})
func Use(s Scene) struct{} {
	registered = s
	return struct{}{}
}

// Registered is the scene Use was given, for a host that calls it in
// process rather than through the module's exports.
func Registered() Scene { return registered }
