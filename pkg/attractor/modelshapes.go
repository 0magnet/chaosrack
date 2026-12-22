package attractor

// The descriptors (Model) of what is built rather than integrated: the solids
// and terminals of the Solids group, and the shapes of the Geometry group.
// The Gyroid's and the Algebraic Surface's are in implicitsurface.go.

var modelSTLFile = Model{Key: "stlfile", Label: "STL File", Class: ClassGeometry, Solid: true}

// A terminal is not audio and not a dynamical system; it is a live picture
// on a plane, which is what ClassGeometry already covers for the modes that
// are a surface rather than a trajectory.
var modelTerminal = Model{Key: "terminal", Label: "Terminal", Class: ClassGeometry, Plane: true}

// The same kind of thing as the terminal — a live picture on a plane —
// with one of tuiwasm's demos running on it instead of a shell.
var modelTermAnim = Model{Key: "termanim", Label: "Terminal Animation", Class: ClassGeometry, Plane: true}

var modelHostTerm = Model{Key: "hostterm", Label: "Host Shell", Class: ClassGeometry, Plane: true}

var modelDesk = Model{Key: "desk", Label: "Desk", Class: ClassGeometry, Plane: true}

// Not a picture on a plane but terminals in depth: 0magnet/lattice drawn
// across 3N transparent sheets (lattice_js.go). Geometry, so it turns.
var modelLattice = Model{Key: "lattice", Label: "Lattice", Class: ClassGeometry}

var modelPolyhedron = Model{Key: "polyhedron", Label: "Polyhedron", Class: ClassGeometry, Skin: true, Solid: true}

var modelChestahedron = Model{Key: "chestahedron", Label: "Chestahedron", Class: ClassGeometry, Skin: true, Solid: true}

var modelSacred = Model{Key: "sacred", Label: "Sacred Geometry", Class: ClassGeometry, Solid: true}

var modelNestedCube = Model{Key: "nestedcube", Label: "Nested Cube", Class: ClassGeometry, Skin: true, Solid: true}

var modelGlobe = Model{Key: "globe", Label: "Globe", Class: ClassGeometry, Skin: true, Solid: true}

var modelTorus = Model{Key: "torus", Label: "Torus", Class: ClassGeometry, Skin: true, Solid: true}

var modelMagnetosphere = Model{Key: "magnetosphere", Label: "Magnetosphere", Class: ClassGeometry, Solid: true}
