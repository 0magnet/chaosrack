package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

const step = scenekit.CurveStep

// The knobs, each with the phrases it turns at. The track: 0 the intro, 2 the
// melody, 4 the build, 5 the break, 6 the drop, 10 the quiet middle, then all
// of it again from 12, the second drop at 16 and the last tone at 20.
var (
	// dots is 1 where the figure is points and 0 where it is a line.
	dots = keys{
		{At: 0, V: 1, Curve: step}, {At: 2, V: 0, Curve: step}, {At: 3, V: 1, Curve: step}, {At: 3.5, V: 0, Curve: step},
		{At: 4, V: 1, Curve: step}, {At: 5, V: 0, Curve: step}, {At: 7, V: 1, Curve: step}, {At: 8, V: 0, Curve: step},
		{At: 10, V: 1, Curve: step}, {At: 11, V: 0, Curve: step}, {At: 12, V: 1, Curve: step}, {At: 13, V: 0, Curve: step},
		{At: 14, V: 1, Curve: step}, {At: 15, V: 0, Curve: step}, {At: 17, V: 1, Curve: step}, {At: 18, V: 0, Curve: step},
		{At: 19, V: 1, Curve: step}, {At: 19.5, V: 0, Curve: step}, {At: 20, V: 1},
	}
	window = keys{
		{At: 0, V: 25}, {At: 1, V: 85}, {At: 3, V: 60}, {At: 4, V: 85}, {At: 5, V: 220, Curve: step},
		{At: 5.02, V: 160}, {At: 6, V: 60, Curve: step}, {At: 7, V: 85, Curve: step}, {At: 8, V: 40, Curve: step},
		{At: 9, V: 24}, {At: 9.6, V: 50}, {At: 10, V: 160}, {At: 11, V: 200}, {At: 11.9, V: 60},
		{At: 12, V: 120, Curve: step}, {At: 13, V: 35}, {At: 14, V: 70}, {At: 15, V: 300, Curve: step}, {At: 15.02, V: 180},
		{At: 16, V: 85, Curve: step}, {At: 17, V: 140, Curve: step}, {At: 18, V: 20}, {At: 19, V: 60, Curve: step}, {At: 20, V: 200},
	}
	tau = keys{
		{At: 0, V: 40}, {At: 1, V: 90}, {At: 2, V: 218}, {At: 3, V: 218}, {At: 3.5, V: 420}, {At: 4, V: 160},
		{At: 5, V: 300}, {At: 6, V: 218, Curve: step}, {At: 7, V: 110}, {At: 8, V: 218},
		{At: 9, V: 90}, {At: 9.5, V: 300}, {At: 10, V: 218}, {At: 11, V: 218}, {At: 11.5, V: 440}, {At: 12, V: 300},
		{At: 13, V: 60}, {At: 14, V: 240}, {At: 15, V: 400}, {At: 16, V: 150}, {At: 17, V: 300}, {At: 18, V: 60},
		{At: 19, V: 260}, {At: 20, V: 218}, {At: 21, V: 480},
	}
	gain = keys{
		{At: 0, V: 9}, {At: 5, V: 9}, {At: 5.4, V: 26}, {At: 5.95, V: 14}, {At: 6, V: 10}, {At: 10, V: 10}, {At: 11, V: 12}, {At: 12, V: 10},
		{At: 15, V: 9}, {At: 15.4, V: 26}, {At: 15.95, V: 14}, {At: 16, V: 10}, {At: 19.5, V: 10}, {At: 20.4, V: 20},
	}
	smooth = keys{{At: 0, V: 4, Curve: step}, {At: 2, V: 6, Curve: step}, {At: 7, V: 12, Curve: step}, {At: 8, V: 8, Curve: step}, {At: 10, V: 4, Curve: step}, {At: 11, V: 6, Curve: step}, {At: 17, V: 10, Curve: step}, {At: 18, V: 14, Curve: step}, {At: 19, V: 6}}
	// With a fourth and a fifth delay, AXES picks which three of them are drawn:
	// another view of the same sound without a turn.
	delays = keys{{At: 0, V: 3, Curve: step}, {At: 8, V: 5, Curve: step}, {At: 9, V: 3, Curve: step}, {At: 16, V: 5, Curve: step}, {At: 17, V: 3}}
	axes   = keys{
		{At: 0, V: 0, Curve: step}, {At: 8, V: 2, Curve: step}, {At: 8.25, V: 5, Curve: step}, {At: 8.5, V: 7, Curve: step}, {At: 8.75, V: 9, Curve: step},
		{At: 9, V: 0, Curve: step}, {At: 16, V: 3, Curve: step}, {At: 16.25, V: 6, Curve: step}, {At: 16.5, V: 8, Curve: step}, {At: 16.75, V: 2, Curve: step}, {At: 17, V: 0},
	}
	zoom = keys{{At: 0, V: 52}, {At: 2, V: 48}, {At: 5, V: 42}, {At: 6, V: 38}, {At: 9.4, V: 25}, {At: 10, V: 50}, {At: 12, V: 48}, {At: 15, V: 42}, {At: 16, V: 38}, {At: 19.4, V: 34}, {At: 20, V: 44}}
	// The colors are the sound's, swept over the hues: its brightness on 4, its
	// pitch on 12.
	source = keys{{At: 0, V: 4, Curve: step}, {At: 8, V: 12, Curve: step}, {At: 9, V: 4, Curve: step}, {At: 17, V: 12, Curve: step}, {At: 18, V: 4}}
	period = keys{{At: 0, V: 1}, {At: 4, V: 1}, {At: 5, V: 2}, {At: 6, V: 1}, {At: 14, V: 1}, {At: 15, V: 2}, {At: 16, V: 1}, {At: 20, V: 1}, {At: 21, V: 2}}
	shift  = keys{{At: 0, V: 0}, {At: 4, V: 0}, {At: 6, V: 1}, {At: 10, V: 1}, {At: 12, V: 1.6}, {At: 16, V: 2.5}, {At: 21, V: 4}}
	// pose is the rack's angles about X, Y and Z, held between the turns.
	pose = [3]keys{
		{{At: 0, V: 0.62}, {At: 3.5, V: 0.62}, {At: 3.8, V: 1.3}, {At: 6.95, V: 1.3}, {At: 7.2, V: 0.62}, {At: 13, V: 0.62}, {At: 13.3, V: -0.55}, {At: 18.9, V: -0.55}, {At: 19.2, V: 0.62}},
		{{At: 0, V: 0.4}, {At: 1.5, V: 0.4}, {At: 1.9, V: 1.7}, {At: 5.1, V: 1.7}, {At: 5.9, V: 1.25 + 3.14159}, {At: 8.95, V: 1.25 + 3.14159}, {At: 9.2, V: 5.7}, {At: 10.2, V: 5.7}, {At: 11.2, V: 6.683}, {At: 15.1, V: 6.683}, {At: 15.9, V: 8.9}, {At: 17.95, V: 8.9}, {At: 18.2, V: 10.6}},
		{{At: 0, V: 0}},
	}
	// fade is in seconds: the picture goes with the last of the sound.
	fade = keys{{At: 0.6, V: 1}, {At: 0.9, V: 0}, {At: 142, V: 0}, {At: 144.5, V: 1}}
)
