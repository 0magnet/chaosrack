package main

// The knobs, each with the phrases it turns at. The track: 0 the intro, 2 the
// melody, 4 the build, 5 the break, 6 the drop, 10 the quiet middle, then all
// of it again from 12, the second drop at 16 and the last tone at 20.
var (
	// dots is where the figure is drawn as points, a line everywhere else.
	dots = [][2]float64{
		{-1, 2}, {4, 5}, {7, 7.5}, {7.75, 8}, {9.25, 9.5},
		{10.25, 13}, {14, 15.5}, {17, 18}, {19, 19.25}, {19.5, 19.75}, {20, 30},
	}
	window = keys{
		{At: 0, V: 25}, {At: 1, V: 85}, {At: 2, V: 85}, {At: 3, V: 60}, {At: 4, V: 85}, {At: 5, V: 220, Curve: step},
		{At: 5.02, V: 160}, {At: 6, V: 60, Curve: step}, {At: 6.05, V: 60}, {At: 7, V: 85, Curve: step},
		{At: 8, V: 70, Curve: step}, {At: 9, V: 24, Curve: linear}, {At: 9.6, V: 40},
		{At: 10, V: 160}, {At: 11, V: 200}, {At: 12, V: 200}, {At: 13, V: 85, Curve: step}, {At: 14, V: 85}, {At: 15, V: 320},
		{At: 15.5, V: 120}, {At: 16, V: 60, Curve: step}, {At: 17, V: 160, Curve: step},
		{At: 18, V: 18}, {At: 19, V: 85, Curve: step}, {At: 20, V: 260},
	}
	tau = keys{
		{At: 0, V: 40}, {At: 1, V: 90}, {At: 2, V: 218}, {At: 3, V: 218}, {At: 3.5, V: 420}, {At: 4, V: 160},
		{At: 5, V: 300}, {At: 6, V: 218, Curve: step}, {At: 7, V: 110}, {At: 8, V: 218},
		{At: 9, V: 90}, {At: 9.5, V: 300}, {At: 10, V: 218}, {At: 11, V: 218}, {At: 13, V: 120}, {At: 14, V: 218},
		{At: 15, V: 360}, {At: 16, V: 150}, {At: 17, V: 218}, {At: 18, V: 70}, {At: 19, V: 260}, {At: 20, V: 218}, {At: 21, V: 440},
	}
	gain = keys{
		{At: 0, V: 9}, {At: 5, V: 9}, {At: 5.4, V: 26}, {At: 5.95, V: 14}, {At: 6, V: 9}, {At: 9.5, V: 9},
		{At: 9.62, V: 11}, {At: 9.95, V: 11}, {At: 10, V: 10, Curve: step}, {At: 10.75, V: 20}, {At: 11.2, V: 13}, {At: 12, V: 10},
	}
	punch = keys{{At: 0, V: 0, Curve: step}, {At: 6, V: 0.25, Curve: step}, {At: 9.5, V: 0, Curve: step}, {At: 16, V: 0.22, Curve: step}, {At: 19.6, V: 0}}
	// Takens' own: how many delays there are and how fast the vector turns
	// through the one that is not drawn.
	delays = keys{{At: 0, V: 3, Curve: step}, {At: 8, V: 4, Curve: step}, {At: 9, V: 3}}
	turn   = keys{{At: 0, V: 0, Curve: step}, {At: 8, V: 45, Curve: step}, {At: 9, V: 0}}
	// The polar embedding's own: MAP 0 is tanh, 1 algebraic, 2 decibels, 3 direction only.
	polarMap = keys{{At: 10, V: 0, Curve: step}, {At: 14, V: 2, Curve: step}, {At: 15, V: 3, Curve: step}, {At: 16, V: 0, Curve: step}, {At: 17, V: 1, Curve: step}, {At: 18, V: 3, Curve: step}, {At: 19, V: 0}}
	drive    = keys{
		{At: 0, V: 1, Curve: step}, {At: 10.75, V: 0.5}, {At: 11, V: 0.5}, {At: 12, V: 6}, {At: 13, V: 2.5}, {At: 14, V: 2, Curve: step},
		{At: 16, V: 3}, {At: 16.5, V: 8}, {At: 17, V: 10, Curve: step}, {At: 19, V: 2}, {At: 20, V: 10}, {At: 21, V: 0.2},
	}
	smooth = keys{{At: 0, V: 4, Curve: step}, {At: 2, V: 6, Curve: step}, {At: 7, V: 12, Curve: step}, {At: 8, V: 6, Curve: step}, {At: 9, V: 12, Curve: step}, {At: 10, V: 4, Curve: step}, {At: 18, V: 14, Curve: step}, {At: 19, V: 6}}
	// Zoom steps at the handoff, where the two models stand at other distances.
	zoom = keys{{At: 0, V: 52}, {At: 2, V: 48}, {At: 4, V: 48}, {At: 5, V: 42}, {At: 5.9, V: 42}, {At: 6, V: 30, Curve: step}, {At: 6.05, V: 38}, {At: 8, V: 38}, {At: 9.4, V: 28}, {At: 10, V: 50, Curve: step}, {At: 10.75, V: 13.5}, {At: 12, V: 0}, {At: 17.5, V: 0}, {At: 18.2, V: 45}, {At: 18.8, V: 45}, {At: 19, V: 0}}
	// The colors are the sound's, 4 on SRC, swept over the hues.
	source = keys{{At: 0, V: 4, Curve: step}, {At: 8, V: 12, Curve: step}, {At: 9, V: 4, Curve: step}, {At: 17, V: 12, Curve: step}, {At: 18, V: 4}}
	period = keys{{At: 0, V: 1}, {At: 4, V: 1}, {At: 5, V: 2}, {At: 6, V: 1}, {At: 12, V: 1}, {At: 15, V: 2}, {At: 16, V: 1}, {At: 20, V: 1}, {At: 21, V: 2}}
	shift  = keys{{At: 0, V: 0, Curve: linear}, {At: 3, V: 0, Curve: linear}, {At: 6, V: 1, Curve: linear}, {At: 12, V: 2, Curve: linear}, {At: 16, V: 3, Curve: linear}, {At: 21, V: 6}}
	// The rotation in turns a second, about X, Y and Z.
	spin = [3]keys{
		{{At: 0, V: 0.01}, {At: 4, V: 0.03}, {At: 5, V: 0.01}, {At: 6, V: 0.06}, {At: 10, V: 0.02}, {At: 14, V: 0.03}, {At: 16, V: 0.07}, {At: 20, V: 0.02}},
		{{At: 0, V: 0.04}, {At: 2, V: 0.06}, {At: 4, V: 0.08}, {At: 5, V: 0.35}, {At: 5.1, V: 0.05}, {At: 6, V: 0.12}, {At: 9.5, V: 0.12}, {At: 10, V: 0.05}, {At: 12, V: 0.08}, {At: 14, V: 0.08}, {At: 15, V: 0.35}, {At: 15.1, V: 0.05}, {At: 16, V: 0.12}, {At: 19.5, V: 0.2}, {At: 20, V: 0.04}},
		{{At: 0, V: 0}, {At: 6, V: 0.03}, {At: 10, V: 0}, {At: 16, V: 0.04}, {At: 20, V: 0}},
	}
	// fade is in seconds: the picture goes with the last of the sound.
	fade = keys{{At: 0, V: 1}, {At: 0.35, V: 0}, {At: 141.5, V: 0}, {At: 144.5, V: 1}}
)
