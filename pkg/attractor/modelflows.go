package attractor

import "github.com/0magnet/chaosrack/pkg/analysis"

// The dynamical systems' descriptors (Model), in the order the MODEL knob
// turns through them. A system's constants, its field and its step are
// pkg/dynamics's (params.go, moreflows.go, mapdata.go). Its equations here are
// the parseable form of that field: what "Edit equations" seeds the editor
// with, and what the constants' tooltips quote. A test holds the two together.
//
// e, pi and tau are reserved constant names in them, so no parameter may be
// called one: Aizawa's and Dadras's e is k.

// modelFlows are the flows.
//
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
var modelFlows = []Model{
	{Key: "rossler", Label: "Rossler", Class: ClassFlow3D, Opens: opens(-10, 320, 90, 0, 8), Equations: builtinEq{[4]string{"-(y + z)", "x + a*y", "b + z*(x - c)", ""}, map[string]float32{"a": 0.2, "b": 0.2, "c": 5.7}, false, 0.005}},
	{Key: "lorenz", Label: "Lorenz", Class: ClassFlow3D, Opens: opens(-10, 230, 315, 2, 8), Equations: builtinEq{[4]string{"sigma*(y - x)", "x*(rho - z) - y", "x*y - beta*z", ""}, map[string]float32{"sigma": 10, "rho": 28, "beta": 2.7}, false, 0.005}},
	{Key: "chua", Label: "Chua", Class: ClassFlow3D, Opens: opens(10, 100, 0, 2, 8), Equations: builtinEq{[4]string{"alpha*(y - x - (m1*x + 0.5*(m0 - m1)*(abs(x + 1) - abs(x - 1))))", "x - y + z", "-beta*y", ""}, map[string]float32{"alpha": 15.6, "beta": 28.0, "m0": -1.143, "m1": -0.714}, false, 0.005}},
	{Key: "aizawa", Label: "Aizawa", Class: ClassFlow3D, Opens: opens(-10, 0, 0, 2, 8), Equations: builtinEq{[4]string{"(z - b)*x - d*y", "d*x + (z - b)*y", "c + a*z - z^3/3 - (x^2 + y^2)*(1 + k*z) + f*z*x^3", ""}, map[string]float32{"a": 0.95, "b": 0.7, "c": 0.6, "d": 3.5, "k": 0.25, "f": 0.1}, false, 0.0052}},
	{Key: "sprott", Label: "Sprott", Class: ClassFlow3D, Opens: opens(10, 180, 90, 2, 8), Equations: builtinEq{[4]string{"y + a*x*y + x*z", "1 - b*x^2 + y*z", "x - x^2 - y^2", ""}, map[string]float32{"a": 1.6, "b": 1.85}, false, 0.04}},
	{Key: "thomas", Label: "Thomas", Class: ClassFlow3D, Opens: opens(-10, 0, 120, 2, 8), Equations: builtinEq{[4]string{"-b*x + sin(y)", "-b*y + sin(z)", "-b*z + sin(x)", ""}, map[string]float32{"b": 0.185}, false, 0.05}},
	{Key: "halvorsen", Label: "Halvorsen", Class: ClassFlow3D, Opens: opens(-10, 160, 15, 2, 8), Equations: builtinEq{[4]string{"-a*x - 4*y - 4*z - y^2", "-a*y - 4*z - 4*x - z^2", "-a*z - 4*x - 4*y - x^2", ""}, map[string]float32{"a": 1.4}, false, 0.003}},
	{Key: "chen", Label: "Chen", Class: ClassFlow3D, Opens: opens(-20, 190, 135, 2, 8), Equations: builtinEq{[4]string{"a*(y - x)", "(c - a)*x - x*z + c*y", "x*y - b*z", ""}, map[string]float32{"a": 35, "b": 3, "c": 28}, false, 0.0005}},
	{Key: "dadras", Label: "Dadras", Class: ClassFlow3D, Opens: opens(-10, 330, 0, 2, 8), Equations: builtinEq{[4]string{"y - p*x + q*y*z", "r*y - x*z + z", "s*x*y - k*z", ""}, map[string]float32{"p": 3, "q": 2.7, "r": 1.7, "s": 2, "k": 9}, false, 0.005}},
	{Key: "rabinovich", Label: "Rabinovich-Fabrikant", Class: ClassFlow3D, Opens: opens(10, 0, 285, 2, 8), Equations: builtinEq{[4]string{"y*(z - 1 + x^2) + gamma*x", "x*(3*z + 1 - x^2) + gamma*y", "-2*z*(alpha + x*y)", ""}, map[string]float32{"alpha": 1.1, "gamma": 0.87}, false, 0.001}},
	{Key: "burkeshaw", Label: "Burke-Shaw", Class: ClassFlow3D, Opens: opens(-10, 50, 210, 2, 8), Equations: builtinEq{[4]string{"-s*(x + y)", "-y - s*x*z", "s*x*y + v", ""}, map[string]float32{"s": 10, "v": 4.272}, false, 0.005}},
	{Key: "lu", Label: "Lü", Class: ClassFlow3D, Opens: opens(-30, 310, 135, 2, 8), Equations: builtinEq{[4]string{"a*(y - x)", "c*y - x*z", "x*y - b*z", ""}, map[string]float32{"a": 36, "b": 3, "c": 20}, false, 0.005}},
	{Key: "newtonleipnik", Label: "Newton-Leipnik", Class: ClassFlow3D, Opens: opens(-10, 340, 0, 2, 8), Equations: builtinEq{[4]string{"-a*x + y + 10*y*z", "-x - 0.4*y + 5*x*z", "b*z - 5*x*y", ""}, map[string]float32{"a": 0.4, "b": 0.175}, false, 0.005}},
	{Key: "arneodo", Label: "Arneodo", Class: ClassFlow3D, Opens: opens(-10, 90, 0, 2, 8), Equations: builtinEq{[4]string{"y", "z", "-a*x - b*y - z + d*x^3", ""}, map[string]float32{"a": -5.5, "b": 3.5, "d": -1}, false, 0.005}},
	{Key: "chenlee", Label: "Chen-Lee", Class: ClassFlow3D, Opens: opens(-10, 160, 135, 2, 8), Equations: builtinEq{[4]string{"a*x - y*z", "b*y + x*z", "c*z + x*y/d", ""}, map[string]float32{"a": 5, "b": -10, "c": -0.38, "d": 3}, false, 0.002}},
	{Key: "dequanli", Label: "Dequan Li", Class: ClassFlow3D, Opens: opens(-10, 350, 120, 2, 8), Equations: builtinEq{[4]string{"a*(y - x) + c*x*z", "k*x + f*y - x*z", "b*z + x*y - d*x^2", ""}, map[string]float32{"a": 40, "b": 1.833, "c": 0.16, "d": 0.65, "k": 55, "f": 20}, false, 0.0001}},
	{Key: "threescroll", Label: "Three-Scroll", Class: ClassFlow3D, Opens: opens(-10, 170, 150, 2, 8), Equations: builtinEq{[4]string{"a*(y - x) + c*x*z", "k*y - x*z", "b*z + x*y - d*x^2", ""}, map[string]float32{"a": 40, "b": 0.833, "c": 0.6, "d": 0.65, "k": 20}, false, 0.0008}},
	{Key: "wangsun", Label: "Wang-Sun", Class: ClassFlow3D, Opens: opens(10, 340, 90, 2, 8), Equations: builtinEq{[4]string{"a*x + c*y*z", "b*x + d*y - x*z", "k*z + f*x*y", ""}, map[string]float32{"a": 0.2, "b": -0.01, "c": 1, "d": -0.4, "k": -1, "f": -1}, false, 0.01}},
	{Key: "lorenzmod2", Label: "Lorenz Mod 2", Class: ClassFlow3D, Opens: opens(10, 70, 90, 2, 8), Equations: builtinEq{[4]string{"-a*x + y^2 - z^2 + a*c", "x*(y - b*z) + d", "-z + x*(b*y + z)", ""}, map[string]float32{"a": 0.9, "b": 5, "c": 9.9, "d": 1}, false, 0.002}},
	{Key: "simone", Label: "Simone", Class: ClassFlow3D, Opens: opens(-10, 320, 60, 2, 8), Equations: builtinEq{[4]string{"s*(sin(a*y) + cos(b*z)) - x", "s*(sin(a*z) + cos(b*x)) - y", "s*(sin(a*x) + cos(b*y)) - z", ""}, map[string]float32{"a": 5.4, "b": 2.4, "s": 2}, false, 0.005}},
	{Key: "rucklidge", Label: "Rucklidge", Class: ClassFlow3D, Opens: opens(-10, 270, 30, 2, 8), Equations: builtinEq{[4]string{"-kappa*x + lambda*y - y*z", "x", "-z + y^2", ""}, map[string]float32{"kappa": 2, "lambda": 6.7}, false, 0.005}},
	{Key: "genesiotesi", Label: "Genesio-Tesi", Class: ClassFlow3D, Opens: opens(-10, 300, 0, 2, 8), Equations: builtinEq{[4]string{"y", "z", "-c*x - b*y - a*z + x^2", ""}, map[string]float32{"a": 0.44, "b": 1.1, "c": 1}, false, 0.01}},
	{Key: "shimizumorioka", Label: "Shimizu-Morioka", Class: ClassFlow3D, Opens: opens(10, 90, 15, 2, 8), Equations: builtinEq{[4]string{"y", "x - lambda*y - x*z", "-alpha*z + x^2", ""}, map[string]float32{"alpha": 0.375, "lambda": 0.81}, false, 0.01}},
	{Key: "rikitake", Label: "Rikitake Dynamo", Class: ClassFlow3D, Opens: opens(-10, 170, 345, 2, 8), Equations: builtinEq{[4]string{"-mu*x + z*y", "-mu*y + (z - a)*x", "1 - x*y", ""}, map[string]float32{"mu": 2, "a": 5}, false, 0.005}},
	{Key: "moorespiegel", Label: "Moore-Spiegel", Class: ClassFlow3D, Opens: opensHeld(0, 40, 0, 2, 8), Equations: builtinEq{[4]string{"y", "z", "-z - (T - R + R*x^2)*y - T*x", ""}, map[string]float32{"T": 6, "R": 20}, false, 0.005}},
	{Key: "bouali", Label: "Bouali", Class: ClassFlow3D, Opens: opens(-10, 170, 90, 2, 8), Equations: builtinEq{[4]string{"x*(a - y) + alpha*z", "-y*(b - x^2)", "-x*(c - s*z) - beta*z", ""}, map[string]float32{"a": 4, "b": 1, "c": 1.5, "s": 1, "alpha": 0.3, "beta": 0.05}, false, 0.005}},
	{Key: "lorenz84", Label: "Lorenz-84", Class: ClassFlow3D, Opens: opens(-10, 290, 90, 2, 8), Equations: builtinEq{[4]string{"-y^2 - z^2 - a*x + a*F", "x*y - b*x*z - y + G", "b*x*y + x*z - z", ""}, map[string]float32{"a": 0.25, "b": 4, "F": 8, "G": 1}, false, 0.005}},
	{Key: "finance", Label: "Finance", Class: ClassFlow3D, Opens: opens(-10, 140, 0, 2, 8), Equations: builtinEq{[4]string{"z + (y - a)*x", "1 - b*y - x^2", "-x - c*z", ""}, map[string]float32{"a": 0.9, "b": 0.2, "c": 1.2}, false, 0.005}},
	{Key: "hindmarshrose", Label: "Hindmarsh-Rose", Class: ClassFlow3D, Opens: opensHeld(-10, 0, 270, 2, 8), Equations: builtinEq{[4]string{"y - x^3 + 3*x^2 - z + I", "1 - 5*x^2 - y", "r*(s*(x + 1.6) - z)", ""}, map[string]float32{"I": 3.25, "r": 0.006, "s": 4}, false, 0.01}},
	{Key: "wei", Label: "Wei (no equilibrium)", Class: ClassFlow3D, Opens: opens(-10, 140, 225, 2, 8), Equations: builtinEq{[4]string{"-y", "x + z", "2*y^2 + x*z - a", ""}, map[string]float32{"a": 0.35}, false, 0.005}},
	{Key: "sprottjerk", Label: "Sprott Jerk", Class: ClassFlow3D, Opens: opens(-10, 130, 0, 2, 8), Equations: builtinEq{[4]string{"y", "z", "-A*z + y^2 - x", ""}, map[string]float32{"A": 2.017}, false, 0.005}},
	// On the ring it is drawn round, 4 out from the axis, so that what is typed is
	// the same figure: x and x′ of the oscillator are sqrt(x^2 + z^2) - 4 and y.
	{Key: "duffing", Label: "Duffing Oscillator", Class: ClassFlow3D, Opens: opens(-10, 320, 0, 2, 8), Equations: builtinEq{[4]string{"y*x/sqrt(x^2 + z^2) - omega*z", "-delta*y - alpha*(sqrt(x^2 + z^2) - 4) - beta*(sqrt(x^2 + z^2) - 4)^3 + gamma*x/sqrt(x^2 + z^2)", "y*z/sqrt(x^2 + z^2) + omega*x", ""}, map[string]float32{"delta": 0.3, "alpha": -1, "beta": 1, "gamma": 0.5, "omega": 1.2}, false, 0.01}},
	{Key: "hyperrossler", Label: "Hyper-Rössler (4D)", Class: ClassFlow4D, Opens: opensHeld(0, 20, 40, 0, 8), Equations: builtinEq{[4]string{"-y - z", "x + a*y + w", "b + x*z", "-c*z + d*w"}, map[string]float32{"a": 0.25, "b": 3, "c": 0.5, "d": 0.05}, true, 0.001}},
	{Key: "sprottmorph", Label: "Sprott Morph", Class: ClassFlow3D, Opens: opens(-10, 270, 45, 2, 8), Native: NativeMoving, Knobs: []ModelKnob{
		// Position in the A…S catalog cycle + self-step rate.
		modelKnob("smorph-sys", "sys", 3, 0, 19, 0.01),
		modelKnob("smorph-rate", "rate", 3, 0, 10, 0.1),
	}},
	{Key: "sprotta", Label: "Sprott A", Class: ClassFlow3D, Opens: opens(-10, 350, 270, 2, 8), Equations: builtinEq{[4]string{"y", "-x + y*z", "1 - y^2", ""}, nil, false, 0.01}},
	{Key: "sprottb", Label: "Sprott B", Class: ClassFlow3D, Opens: opens(-40, 140, 150, 2, 8), Equations: builtinEq{[4]string{"y*z", "x - y", "1 - x*y", ""}, nil, false, 0.01}},
	{Key: "sprottc", Label: "Sprott C", Class: ClassFlow3D, Opens: opens(-40, 140, 150, 2, 8), Equations: builtinEq{[4]string{"y*z", "x - y", "1 - x^2", ""}, nil, false, 0.01}},
	{Key: "sprottd", Label: "Sprott D", Class: ClassFlow3D, Opens: opens(-10, 10, 45, 2, 8), Equations: builtinEq{[4]string{"-y", "x + z", "x*z + 3*y^2", ""}, nil, false, 0.01}},
	{Key: "sprotte", Label: "Sprott E", Class: ClassFlow3D, Opens: opens(-10, 200, 90, 2, 8), Equations: builtinEq{[4]string{"y*z", "x^2 - y", "1 - 4*x", ""}, nil, false, 0.01}},
	{Key: "sprottf", Label: "Sprott F", Class: ClassFlow3D, Opens: opens(-10, 180, 135, 2, 8), Equations: builtinEq{[4]string{"y + z", "-x + 0.5*y", "x^2 - z", ""}, nil, false, 0.01}},
	{Key: "sprottg", Label: "Sprott G", Class: ClassFlow3D, Opens: opens(-10, 290, 255, 2, 8), Equations: builtinEq{[4]string{"0.4*x + z", "x*z - y", "-x + y", ""}, nil, false, 0.01}},
	{Key: "sprotth", Label: "Sprott H", Class: ClassFlow3D, Opens: opens(-10, 140, 195, 2, 8), Equations: builtinEq{[4]string{"-y + z^2", "x + 0.5*y", "x - z", ""}, nil, false, 0.01}},
	{Key: "sprotti", Label: "Sprott I", Class: ClassFlow3D, Opens: opens(-10, 340, 90, 2, 8), Equations: builtinEq{[4]string{"-0.2*y", "x + z", "x + y^2 - z", ""}, nil, false, 0.01}},
	{Key: "sprottj", Label: "Sprott J", Class: ClassFlow3D, Opens: opens(-40, 140, 165, 2, 8), Equations: builtinEq{[4]string{"2*z", "-2*y + z", "-x + y + y^2", ""}, nil, false, 0.01}},
	{Key: "sprottk", Label: "Sprott K", Class: ClassFlow3D, Opens: opens(-10, 200, 165, 2, 8), Equations: builtinEq{[4]string{"x*y - z", "x - y", "x + 0.3*z", ""}, nil, false, 0.01}},
	{Key: "sprottl", Label: "Sprott L", Class: ClassFlow3D, Opens: opens(-10, 0, 90, 2, 8), Equations: builtinEq{[4]string{"y + 3.9*z", "0.9*x^2 - y", "1 - x", ""}, nil, false, 0.01}},
	{Key: "sprottm", Label: "Sprott M", Class: ClassFlow3D, Opens: opens(-10, 100, 60, 2, 8), Equations: builtinEq{[4]string{"-z", "-x^2 - y", "1.7 + 1.7*x + y", ""}, nil, false, 0.005}},
	{Key: "sprottn", Label: "Sprott N", Class: ClassFlow3D, Opens: opens(-10, 330, 15, 2, 8), Equations: builtinEq{[4]string{"-2*y", "x + z^2", "1 + y - 2*z", ""}, nil, false, 0.01}},
	{Key: "sprotto", Label: "Sprott O", Class: ClassFlow3D, Opens: opens(-10, 50, 0, 2, 8), Equations: builtinEq{[4]string{"y", "x - z", "x + x*z + 2.7*y", ""}, nil, false, 0.005}},
	{Key: "sprottp", Label: "Sprott P", Class: ClassFlow3D, Opens: opens(-10, 210, 45, 2, 8), Equations: builtinEq{[4]string{"2.7*y + z", "-x + y^2", "x + y", ""}, nil, false, 0.01}},
	{Key: "sprottq", Label: "Sprott Q", Class: ClassFlow3D, Opens: opens(10, 280, 120, 2, 8), Equations: builtinEq{[4]string{"-z", "x - y", "3.1*x + y^2 + 0.5*z", ""}, nil, false, 0.002}},
	{Key: "sprottr", Label: "Sprott R", Class: ClassFlow3D, Opens: opens(-10, 280, 180, 2, 8), Equations: builtinEq{[4]string{"0.9 - y", "0.4 + z", "x*y - z", ""}, nil, false, 0.01}},
	{Key: "sprotts", Label: "Sprott S", Class: ClassFlow3D, Opens: opens(-10, 160, 195, 2, 8), Equations: builtinEq{[4]string{"-x - 4*y", "x + z^2", "1 + x", ""}, nil, false, 0.002}},
	// The system you type, last: every other entry is a system someone
	// published and this one is whichever you write, but it is a flow and
	// this is where the flows are. It was a category of its own, whose
	// head was a screen and a knob with one position on it; here it is
	// one more position on the Attractors 2 knob, and its Equation and
	// Parameters panels come up in that bay when it runs.
	{Key: customKey, Label: "Custom equation", Class: ClassFlow4D, Opens: opens(0, 0, 0, 2, 8)},
}

// modelMaps are the discrete maps, and the two plots that read a system as
// one.
//
// They sit with the other dynamical systems rather than after the
// geometry: they are the same subject read one iterate at a time instead of
// one integration step at a time, and burying them past the polyhedra would
// repeat the mistake that hid the turtle.
//
// The bifurcation plot and the Poincaré section are here too. The first is
// a map's, and the second is how a flow is MADE a map — the first-return
// map on a plane it keeps crossing. They were an Analysis row of their
// own, and Maps and Analysis were thirteen slots between them, one more
// than a bay; under one head they share one.
var modelMaps = []Model{
	{Key: "henon", Label: "Henon", Class: ClassMap, Opens: opens(0, 0, 0, 0, 8), Equations: builtinEq{[4]string{"1 - a*x^2 + y", "b*x", "0", ""}, map[string]float32{"a": 1.4, "b": 0.3}, false, 0.005}},
	{Key: "ikeda", Label: "Ikeda", Class: ClassMap, Opens: opens(0, 0, 0, 1, 8), Equations: builtinEq{[4]string{"1 + u*(x*cos(0.4 - 6/(1 + x^2 + y^2)) - y*sin(0.4 - 6/(1 + x^2 + y^2)))", "u*(x*sin(0.4 - 6/(1 + x^2 + y^2)) + y*cos(0.4 - 6/(1 + x^2 + y^2)))", "0", ""}, map[string]float32{"u": 0.9}, false, 0.005}},
	{Key: "clifford", Label: "Clifford", Class: ClassMap, Opens: opens(0, 0, 0, 0, 8), Equations: builtinEq{[4]string{"sin(a*y) + c*cos(a*x)", "sin(b*x) + d*cos(b*y)", "0", ""}, map[string]float32{"a": -1.4, "b": 1.6, "c": 1, "d": 0.7}, false, 0.005}},
	{Key: "dejong", Label: "Peter de Jong", Class: ClassMap, Opens: opens(0, 0, 0, 1, 8), Equations: builtinEq{[4]string{"sin(a*y) - cos(b*x)", "sin(c*x) - cos(d*y)", "0", ""}, map[string]float32{"a": 1.641, "b": 1.902, "c": 0.316, "d": 1.525}, false, 0.005}},
	{Key: "mira", Label: "Gumowski-Mira", Class: ClassMap, Opens: opens(0, 0, 0, 0, 8), Equations: miraEquations},
	{Key: "tinkerbell", Label: "Tinkerbell", Class: ClassMap, Opens: opens(0, 0, 0, 1, 8), Equations: builtinEq{[4]string{"x^2 - y^2 + a*x + b*y", "2*x*y + c*x + d*y", "0", ""}, map[string]float32{"a": 0.9, "b": -0.6013, "c": 2, "d": 0.5}, false, 0.005}},
	// sign(sign(x) + 0.5) is the sign with that of 0 as 1, where its orbit starts.
	{Key: "hopalong", Label: "Hopalong", Class: ClassMap, Opens: opens(0, 0, 0, 0, 8), Equations: builtinEq{[4]string{"y - sign(sign(x) + 0.5)*sqrt(abs(b*x - c))", "a - x", "0", ""}, map[string]float32{"a": -30, "b": 2, "c": -40}, false, 0.005}},
	{Key: "standardmap", Label: "Chirikov Standard Map", Class: ClassMap, Opens: opens(0, 0, 0, 1, 8), Equations: builtinEq{[4]string{"x + y + K*sin(x) - tau*floor((x + y + K*sin(x))/tau)", "y + K*sin(x) - tau*floor((y + K*sin(x))/tau)", "0", ""}, map[string]float32{"K": 0.971635}, false, 0.005}},
	modelBifurcation,
	modelPoincare,
	modelFlame,
}

// miraEquations write the map's new x out in its y, which needs it: once in the
// line it adds and once in the bend.
var miraEquations = func() builtinEq {
	const next = "y + a*(1 - b*y^2)*y + mu*x + 2*(1 - mu)*x^2/(1 + x^2)"
	return builtinEq{[4]string{next, "-x + mu*(" + next + ") + 2*(1 - mu)*(1 - 1/(1 + (" + next + ")^2))", "0", ""}, map[string]float32{"a": 0.008, "b": 0.05, "mu": -0.496}, false, 0.005}
}()

// modelBifurcation renders a progressive 2D scatter through the trail
// pipeline; Parametric so persist/gradient/points sizing apply. It is a plot,
// parameter against value, and unreadable at an angle.
var modelBifurcation = Model{
	Key: "bifurcation", Label: "Bifurcation", Class: ClassParametric, Opens: opens(0, 0, 0, 3, 8), FaceOn: true, Native: NativeMoving,
	Knobs: []ModelKnob{
		modelKnob("bif-depth", "depth", 0.33, 0, 1, 0.01),
	},
}

// modelPoincare is the same kind of thing for the same reason: a scatter that
// accumulates through the trail pipeline. Parametric and not Flow3D even
// though a flow is what it integrates — what it DRAWS is not a trajectory,
// and filing it as a flow would offer it to every consumer that reaches
// for dynamics.FlowFor4 (Model Out FLOW, the ring beam, the section overlay itself)
// as a system to integrate, which it is not.
var modelPoincare = Model{
	Key: "poincare", Label: "Poincaré Section", Class: ClassParametric, Opens: opensHeld(0, 0, 310, 0, 4), Native: NativeMoving,
	Knobs: []ModelKnob{
		// All three are short enough to ring a dial as they stand.
		modelDial("sect-axis", "axis", sectAxisZ, sectAxisNames, nil),
		modelKnob("sect-pos", "pos", 0, -1, 1, 0.01),
		modelDial("sect-dir", "dir", analysis.CrossRising, analysis.PoincareDirNames, nil),
		modelDial("sect-view", "view", sectViewPlane, sectViewNames, nil),
	},
}
