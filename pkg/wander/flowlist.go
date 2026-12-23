package wander

// Loops is how many loops LOOP can hold each flow on.
const Loops = 4

// Flows are FLOW's positions, in order. The loops were found by Newton's
// method from places the flow came back near to, and TestLoopsClose holds each
// to its place.
var Flows = []Flow{
	{
		Key: "lorenz", Label: "lrnz", field: lorenz, turn: 0.7508, up: 2,
		start:  [3]float64{4.32911, 1.13221, 27},
		middle: [3]float64{0, 0, 24.2}, reach: [3]float64{19.9, 27.5, 24.3},
		loops: [Loops]loopStart{
			{2, 1.5586522291, [3]float64{2.14736766525, -2.07804821193, 27}},
			{3, 2.30590728865, [3]float64{-3.78264746438, -0.280599837869, 27}},
			{4, 3.02358373212, [3]float64{-4.54156878109, -1.47261308497, 27}},
			{5, 3.82025420229, [3]float64{-3.40002380045, 0.298135247104, 27}},
		},
	},
	{
		Key: "rossler", Label: "rosl", field: rossler, turn: 5.8557, up: 1,
		start:  [3]float64{6.88045, 0, 0.373854},
		middle: [3]float64{1.16, -1.47, 11.43}, reach: [3]float64{10.5, 9.55, 11.7},
		loops: [Loops]loopStart{
			{1, 5.88108838016, [3]float64{9.26908468844, 0, 2.58159189867}},
			{2, 11.7586255099, [3]float64{6.28732713089, 0, 0.264242492185}},
			{3, 17.5157889995, [3]float64{3.98214084362, 0, 0.0940392786284}},
			{4, 23.5085566098, [3]float64{5.61715684874, 0, 0.186372454961}},
		},
	},
	{
		Key: "halvorsen", Label: "halv", field: halvorsen, turn: 1.4097, up: 1,
		start:  [3]float64{-3, 0.845253, -8.62325},
		middle: [3]float64{-3.48, -3.48, -3.48}, reach: [3]float64{10.1, 10.1, 10.1},
		loops: [Loops]loopStart{
			{1, 1.55582717412, [3]float64{-3, 0.540470858919, -8.72604634165}},
			{2, 3.06032733645, [3]float64{-3, -5.30865283127, -11.5198350031}},
			{3, 4.65752564066, [3]float64{-3, 0.210796374362, -8.98736122912}},
			{4, 5.6661850396, [3]float64{-3, -0.652653180324, -6.66807331811}},
		},
	},
	{
		Key: "chua", Label: "chua", field: chua, turn: 1.4669, up: 2,
		start:  [3]float64{1.1611, 0, -0.22253},
		middle: [3]float64{0, 0, 0}, reach: [3]float64{2.31, 0.397, 3.72},
		loops: [Loops]loopStart{
			{1, 1.62692971533, [3]float64{-0.0042278390119, 0, 0.998898897343}},
			{2, 3.13051132957, [3]float64{1.09116327886, 0, -0.0300903801691}},
			{3, 4.6093087124, [3]float64{-1.8178986968, 0, 2.69834438593}},
			{6, 8.78010736831, [3]float64{-1.94857606452, 0, 3.19089565513}},
		},
	},
	{
		Key: "arneodo", Label: "arnd", field: arneodo, turn: 3.4587, up: 1,
		start:  [3]float64{1.36622, 0, 1.787},
		middle: [3]float64{0, 0, 0}, reach: [3]float64{3.62, 6.13, 11.65},
		loops: [Loops]loopStart{
			{1, 3.54810118989, [3]float64{0.0827425352617, 0, 4.48721499999}},
			{3, 9.14635534263, [3]float64{-3.4332463557, 0, 8.4549445236}},
			{4, 12.7612798508, [3]float64{-3.36335456585, 0, 8.28784276442}},
			{5, 18.576447706, [3]float64{-3.1832654642, 0, 6.15686569827}},
		},
	},
}

// FlowByKey is the place in Flows of key, or 0 for one there is not.
func FlowByKey(key string) int {
	for i := range Flows {
		if Flows[i].Key == key {
			return i
		}
	}
	return 0
}
