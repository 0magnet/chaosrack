package attractor

// The descriptors (Model) of the curves traced in time: the Turtle Path and
// the Scope group's figures. The XY scope is with the models drawn from
// sound (modelsounds.go).

// The turtle is a walk on a lattice, not a flow — nothing is integrated, so it
// is not in the flow registry and FLOW sonification has no field to run.
// It is a curve traced in time all the same, which is what gets it the
// trail, the persist painting and Model Out SCAN.
var modelTurtle = Model{Key: "turtle", Label: "Turtle Path", Class: ClassParametric, Traced: true, Clocked: true}

var modelLissajous = Model{Key: "lissajou", Label: "Lissajous", Class: ClassParametric, Traced: true, Clocked: true}

var modelGraphicArtist = Model{Key: "graphicartist", Label: "Graphic Artist", Class: ClassParametric, Traced: true, Clocked: true}

var modelPong = Model{Key: "pong", Label: "Scope Pong", Class: ClassParametric, Traced: true, Clocked: true, FaceOn: true}

var modelScopeText = Model{Key: "scopetext", Label: "Fourier Text", Class: ClassParametric, Traced: true, Clocked: true, FaceOn: true}

var modelScopeClock = Model{Key: "scopeclock", Label: "Scope Clock", Class: ClassParametric, Traced: true, FaceOn: true}

var modelBounceBall = Model{Key: "bounceball", Label: "Bouncing Ball", Class: ClassParametric, Traced: true, Clocked: true, FaceOn: true}
