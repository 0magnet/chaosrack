package flame

// Our own flames, found by throwing dice for the numbers and keeping the few worth
// looking at. X, Y and Size put each in the picture as large as the others.

// one is a blend of one variation, and two of two that come to 1.
func one(v Variation) (b Blend) {
	b[v] = 1
	return b
}

func two(v Variation, much float64, with Variation) (b Blend) {
	b[v], b[with] = much, 1-much
	return b
}

// Forms are the flames FORM turns through, each morphing into the next and the last
// into the first.
var Forms = []Form{
	{Name: "galaxy", Round: 4, Size: 1.7, Maps: []Map{
		{Pose{-156, 0.55, 0.68, 0, 0.54, -0.85}, 1.26, 0, one(Swirl)},
		{Pose{-141, 0.65, 0.53, -0.04, -0.65, 0.55}, 0.93, 1, two(Swirl, 0.36, Diamond)},
	}},
	{Name: "veil", X: -0.19, Y: -0.39, Size: 1.88, Maps: []Map{
		{Pose{161, 0.63, 0.44, 0, 0.01, 0.56}, 1.65, 0, one(Horseshoe)},
		{Pose{-14, 0.69, 0.64, 0.04, -0.92, -0.39}, 0.4, 0.33, two(Linear, 0.81, Horseshoe)},
		{Pose{-158, 0.71, 0.88, 0.22, -0.82, 0.9}, 0.9, 0.67, one(Heart)},
		{Pose{-80, 0.71, 0.78, -0.01, 0.82, 0.13}, 0.4, 1, two(Horseshoe, 0.42, Heart)},
	}},
	{Name: "star", Round: 3, Size: 1.6, Maps: []Map{
		{Pose{-119, 0.75, 0.9, 0, -0.83, 0.16}, 1.03, 0, two(Linear, 0.53, Handkerchief)},
		{Pose{83, 0.9, 0.75, 0, 0.77, 0.89}, 0.31, 0.33, two(Linear, 0.81, Bubble)},
		{Pose{32, 0.96, 0.7, 0, -0.82, 0.86}, 0.23, 0.67, two(Handkerchief, 0.5, Bubble)},
		{Pose{-56, 0.77, 0.99, 0, 0.35, 0.41}, 0.71, 1, one(Handkerchief)},
	}},
	{Name: "crescent", X: -0.44, Y: 0.16, Size: 1.24, Maps: []Map{
		{Pose{-27, 0.68, 0.76, 0, -0.81, -0.4}, 2.63, 0, two(Linear, 0.34, Swirl)},
		{Pose{-78, 0.7, 0.62, 0, -0.59, -0.28}, 0.77, 0.33, two(Swirl, 0.35, Bubble)},
		{Pose{-106, 0.89, 1.08, 0.12, -0.94, -0.68}, 0.81, 0.67, two(Linear, 0.2, Swirl)},
		{Pose{69, 0.44, 0.39, 0, 0.09, -0.44}, 0.62, 1, two(Swirl, 0.64, Bubble)},
	}},
	{Name: "trefoil", Round: 3, Size: 2.16, Maps: []Map{
		{Pose{152, 0.84, 0.7, -0.11, -0.36, -0.38}, 2.98, 0, two(Linear, 0.47, Spherical)},
		{Pose{-79, 0.53, 0.42, 0.23, 0.09, -0.04}, 0.65, 1, two(Spherical, 0.82, Diamond)},
	}},
	{Name: "heart", X: 0.07, Y: 0.19, Size: 1.1, Maps: []Map{
		{Pose{-141, 0.87, 0.65, 0, -0.1, -0.16}, 1.15, 0, two(Linear, 0.72, Swirl)},
		{Pose{-105, 1.03, 1.29, -0.17, -0.07, 0.75}, 0.31, 0.5, two(Linear, 0.49, Swirl)},
		{Pose{153, 0.96, 0.81, 0, -0.16, -0.23}, 0.76, 1, one(Heart)},
	}},
	{Name: "fern", X: 0.79, Y: -0.44, Size: 0.95, Maps: []Map{
		{Pose{14, 0.44, 0.35, 0.09, 0.04, -0.6}, 1.18, 0, two(Linear, 0.97, Horseshoe)},
		{Pose{163, 0.5, 0.36, 0.05, 0.84, -0.15}, 0.24, 0.33, two(Sinusoidal, 0.57, Horseshoe)},
		{Pose{71, 0.59, 0.56, 0, 0.78, -0.83}, 0.22, 0.67, two(Sinusoidal, 0.32, Horseshoe)},
		{Pose{-5, 0.6, 0.64, 0, 0.77, -0.29}, 0.53, 1, one(Linear)},
	}},
	{Name: "rings", Round: 2, Size: 2.1, Maps: []Map{
		{Pose{127, 0.73, 0.63, 0, -0.37, -0.47}, 2.15, 0, two(Linear, 0.77, Spherical)},
		{Pose{12, 0.77, 0.82, 0, -0.77, 0.42}, 1.04, 1, two(Linear, 0.95, Spherical)},
	}},
}

// FormNames are their names.
var FormNames = func() (out []string) {
	for _, f := range Forms {
		out = append(out, f.Name)
	}
	return out
}()
