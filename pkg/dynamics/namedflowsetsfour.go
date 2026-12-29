package dynamics

import "math"

// namedFlowsFour are the flows of four variables.
var namedFlowsFour = []*NamedFlow{
	{
		Key: "hyperjerk7", Label: "Hyperjerk 7 (4D)", Family: FamilyFour, Set: "hyperjerks", Ring: "7",
		Constants: []FlowConstant{{"a", "a", 5.2, 4.7, 6.8, 0.01}, {"b", "b", 2.7, 2.4, 3.1, 0.005}, {"c", "c", 4.5, 3.1, 4.95, 0.01}},
		Equations: [4]string{"y", "z", "w", "-w - a*z - b*y + c*(x^2 - 1)"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return y, z, w, -w - float64(k[0])*z - float64(k[1])*y + float64(k[2])*(x*x-1)
		},
		Start: [4]float32{-1.7, -0.413, 2.01, 2.21}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Chlouverakis, Sprott, Chaos Solitons Fractals 28 (2006) 739", Check: FlowCheckRead,
	},
	{
		Key: "hyperjerk10a", Label: "Hyperjerk 10a (4D)", Family: FamilyFour, Set: "hyperjerks", Ring: "10a",
		Constants: []FlowConstant{{"a", "a", 1.87, 1.3, 2.4, 0.005}, {"b", "b", 2.34, 1.6, 3, 0.005}, {"c", "c", 5.45, 3.8, 7.1, 0.02}},
		Equations: [4]string{"y", "z", "w", "-w - a*z - b*y - c*x - x^2*z"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return y, z, w, -w - float64(k[0])*z - float64(k[1])*y - float64(k[2])*x - x*x*z
		},
		Start: [4]float32{-1.98, -0.359, 3.37, 1.5}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Chlouverakis, Sprott, Chaos Solitons Fractals 28 (2006) 739", Check: FlowCheckRead,
		Corrected: "The paper prints 5.45x + x²x″ on the right. With a minus before both, as in its next equation, the path stays and has the exponent it prints.",
	},
	{
		Key: "hyperjerk12", Label: "Hyperjerk 12 (4D)", Family: FamilyFour, Set: "hyperjerks", Ring: "12",
		Constants: []FlowConstant{{"a", "a", 0.1, 0.07, 0.13, 0.0002}, {"b", "b", 3, 2.1, 3.9, 0.01}, {"c", "c", 4, 2.8, 5.2, 0.01}, {"d", "d", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"y", "z", "w", "-a*w + (b*x - c*z)*z^2 - y^3 - d*x^3"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return y, z, w, -float64(k[0])*w + (float64(k[1])*x-float64(k[2])*z)*z*z - y*y*y - float64(k[3])*x*x*x
		},
		Start: [4]float32{-0.276, 0.153, -1.79, 14.6}, Step: 0.003, Pose: [3]float64{-69, 0, 0},
		Source: "Chlouverakis, Sprott, Chaos Solitons Fractals 28 (2006) 739", Check: FlowCheckRead,
	},
	{
		Key: "hyperjerk13", Label: "Hyperjerk 13 (4D)", Family: FamilyFour, Set: "hyperjerks", Ring: "13",
		Constants: []FlowConstant{{"a", "a", 3.6, 3.2, 4.7, 0.01}},
		Equations: [4]string{"y", "z", "w", "-x^4*w - a*z - y - x"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return y, z, w, -x*x*x*x*w - float64(k[0])*z - y - x
		},
		Start: [4]float32{0.151, 1.62, -0.875, -5.71}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Chlouverakis, Sprott, Chaos Solitons Fractals 28 (2006) 739", Check: FlowCheckRead,
	},
	{
		Key: "hyperjerk15", Label: "Hyperjerk 15 (4D)", Family: FamilyFour, Set: "hyperjerks", Ring: "15",
		Constants: []FlowConstant{{"a", "a", 3.48, 3.1, 4.5, 0.005}},
		Equations: [4]string{"y", "z", "w", "-w - a*z - y^2 - x"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return y, z, w, -w - float64(k[0])*z - y*y - x
		},
		Start: [4]float32{-3.17, -1.34, 0.23, 0.414}, Step: 0.03, Pose: [3]float64{0, 0, 0},
		Source: "Chlouverakis, Sprott, Chaos Solitons Fractals 28 (2006) 739", Check: FlowCheckRead,
	},
	{
		Key: "hyperlichen", Label: "Hyper-Li-Chen (4D)", Family: FamilyFour, Set: "hyper", Ring: "LiChen",
		Constants: []FlowConstant{{"a", "a", 35, 25, 46, 0.1}, {"d", "d", 7, 4.9, 9.1, 0.02}, {"c", "c", 12, 8.8, 16, 0.05}, {"b", "b", 3, 2.1, 3.9, 0.01}, {"r", "r", 0.5, 0.35, 0.65, 0.002}},
		Equations: [4]string{"a*(y - x) + w", "d*x + c*y - x*z", "x*y - b*z", "y*z + r*w"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + w, float64(k[1])*x + float64(k[2])*y - x*z, x*y - float64(k[3])*z, y*z + float64(k[4])*w
		},
		Start: [4]float32{0.566, -1.39, 15.8, 44.3}, Step: 0.004, Pose: [3]float64{0, 69, 0},
		Source: "Li, Tang, Chen, IJBC 15 (2005) 3367; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hypergao", Label: "Hyper-Gao (4D)", Family: FamilyFour, Set: "hyper", Ring: "Gao",
		Constants: []FlowConstant{{"a", "a", 36, 30, 47, 0.1}, {"d", "d", -16, -21, -11, 0.05}, {"c", "c", 28, 20, 35, 0.1}, {"b", "b", 3, 2.1, 3.9, 0.01}, {"k", "k", 0.2, 0.14, 0.26, 0.0005}},
		Equations: [4]string{"a*(y - x)", "d*x - x*z + c*y - w", "x*y - b*z", "x + k"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*x - x*z + float64(k[2])*y - w, x*y - float64(k[3])*z, x + float64(k[4])
		},
		Start: [4]float32{-1.35, 3.11, 17.9, -6.49}, Step: 0.002, Pose: [3]float64{0, 69, 0},
		Source: "Gao, Chen, Yuan, Chen, Int. J. Mod. Phys. C 17 (2006) 471; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperwangliu", Label: "Hyper-Wang-Liu (4D)", Family: FamilyFour, Set: "hyper", Ring: "Wang",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"b", "b", 40, 28, 52, 0.1}, {"k", "k", 1, 0.7, 1.3, 0.002}, {"c", "c", 2.5, 1.8, 3.3, 0.005}, {"h", "h", 4, 2.8, 5.2, 0.01}, {"d", "d", 10.6, 7.4, 14, 0.02}},
		Equations: [4]string{"a*(y - x)", "b*x - k*x*z + w", "-c*z + h*x^2", "-d*x"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*x - float64(k[2])*x*z + w, -float64(k[3])*z + float64(k[4])*x*x, -float64(k[5]) * x
		},
		Start: [4]float32{0.0189, -2.18, 22.4, -38}, Step: 0.003, Pose: [3]float64{-69, 0, 0},
		Source: "Wang, Liu, Chin. Phys. 15 (2006) 963; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperjia", Label: "Hyper-Lorenz (4D)", Family: FamilyFour, Set: "hyper", Ring: "Jia",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"c", "c", 28, 20, 36, 0.1}, {"b", "b", 2.667, 1.9, 3.5, 0.01}, {"r", "r", 1.1, 0.77, 1.4, 0.002}},
		Equations: [4]string{"a*(y - x) + w", "c*x - y - x*z", "x*y - b*z", "-x*z + r*w"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + w, float64(k[1])*x - y - x*z, x*y - float64(k[2])*z, -x*z + float64(k[3])*w
		},
		Start: [4]float32{-13.7, 4.06, 35.6, -28}, Step: 0.003, Pose: [3]float64{-69, 0, 0},
		Source: "Jia, Phys. Lett. A 366 (2007) 217; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hypergao2", Label: "Hyper-Gao 2 (4D)", Family: FamilyFour, Set: "hyper", Ring: "Gao 2",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"c", "c", 28, 20, 36, 0.1}, {"b", "b", 2.667, 1.9, 3.5, 0.01}, {"k", "k", 0.1, 0.07, 0.13, 0.0002}},
		Equations: [4]string{"a*(y - x)", "c*x + y - x*z - w", "x*y - b*z", "k*y*z"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*x + y - x*z - w, x*y - float64(k[2])*z, float64(k[3]) * y * z
		},
		Start: [4]float32{12.1, 5.77, 39.6, -3.75}, Step: 0.003, Pose: [3]float64{0, 69, 0},
		Source: "Gao, Chen, Chen, Cang, Phys. Lett. A 361 (2007) 78; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperniu", Label: "Hyper-Niu (4D)", Family: FamilyFour, Set: "hyper", Ring: "Niu",
		Constants: []FlowConstant{{"a", "a", 35, 25, 46, 0.1}, {"c", "c", 55, 39, 72, 0.2}, {"b", "b", 2.667, 1.9, 3.5, 0.01}, {"r", "r", 1.5, 1, 2, 0.005}},
		Equations: [4]string{"a*(y - x) + y*z", "c*x - y - x*z + w", "x*y - b*z", "-x*z + r*w"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + y*z, float64(k[1])*x - y - x*z + w, x*y - float64(k[2])*z, -x*z + float64(k[3])*w
		},
		Start: [4]float32{-17.2, -3.19, 63.2, -52.4}, Step: 0.002, Pose: [3]float64{-69, 0, 0},
		Source: "Niu and others, Commun. Nonlinear Sci. 15 (2010) 3518; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperdadras", Label: "Hyper-Dadras (4D)", Family: FamilyFour, Set: "hyper", Ring: "Dadras",
		Constants: []FlowConstant{{"a", "a", 8, 5.6, 10, 0.02}, {"b", "b", 40, 28, 52, 0.1}, {"c", "c", 14.9, 10, 19, 0.05}},
		Equations: [4]string{"a*x - y*z + w", "x*z - b*y", "x*y - c*z + x*w", "-y"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*x - y*z + w, x*z - float64(k[1])*y, x*y - float64(k[2])*z + x*w, -y
		},
		Start: [4]float32{38, -0.243, -0.896, -1.07}, Step: 0.002, Pose: [3]float64{-69, 0, 0},
		Source: "Dadras, Momeni, Qi, Wang, Nonlinear Dyn. 67 (2012) 1161; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperli", Label: "Hyper-Li (4D)", Family: FamilyFour, Set: "hyper", Ring: "Li",
		Constants: []FlowConstant{{"a", "a", 12, 8.4, 16, 0.05}, {"b", "b", 23, 16, 30, 0.05}, {"c", "c", 1, 0.7, 1.3, 0.002}, {"d", "d", 2.1, 1.5, 2.7, 0.005}, {"k", "k", 5, 3.5, 6.5, 0.02}, {"r", "r", 0.2, 0.14, 0.26, 0.0005}},
		Equations: [4]string{"a*(y - x)", "-x*z + b*x - c*y + w", "x*y - d*z", "-k*y - r*w"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), -x*z + float64(k[1])*x - float64(k[2])*y + w, x*y - float64(k[3])*z, -float64(k[4])*y - float64(k[5])*w
		},
		Start: [4]float32{-5.99, -8.42, 13.8, 7.55}, Step: 0.004, Pose: [3]float64{-69, 0, 0},
		Source: "Li, Liu, Chen, Liao, Int. J. Circuit Theory Appl. 39 (2011) 865; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperwan", Label: "Hyper-Wan (4D)", Family: FamilyFour, Set: "hyper", Ring: "Wan",
		Constants: []FlowConstant{{"a", "a", 4, 2.8, 5.2, 0.01}, {"c", "c", 5.5, 3.8, 7.2, 0.02}, {"d", "d", 10, 7, 13, 0.02}, {"b", "b", 2, 1.4, 2.6, 0.005}, {"h", "h", 19, 13, 25, 0.05}},
		Equations: [4]string{"-a*x + y*z + y", "c*y - x*z + d*z - w", "b*x*y - h*z + y*w", "y"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return -float64(k[0])*x + y*z + y, float64(k[1])*y - x*z + float64(k[2])*z - w, float64(k[3])*x*y - float64(k[4])*z + y*w, y
		},
		Start: [4]float32{10.9, -2.41, -0.955, 7.29}, Step: 0.002, Pose: [3]float64{-69, 0, 0},
		Source: "Wan and others, Optik 125 (2014) 1371; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperli14", Label: "Hyper-Li-Xiong (4D)", Family: FamilyFour, Set: "hyper", Ring: "Xiong",
		Constants: []FlowConstant{{"a", "a", 30, 21, 39, 0.1}, {"c", "c", 35, 25, 46, 0.1}, {"k", "k", 0.2, 0.14, 0.26, 0.0005}, {"b", "b", 2.5, 1.8, 3.3, 0.005}, {"h", "h", 0.5, 0.35, 0.65, 0.002}, {"d", "d", 20, 14, 26, 0.05}},
		Equations: [4]string{"a*(y - x) + y*z", "c*x - x*z + k*w", "-b*z + x*y + h*w", "-d*y"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + y*z, float64(k[1])*x - x*z + float64(k[2])*w, -float64(k[3])*z + x*y + float64(k[4])*w, -float64(k[5]) * y
		},
		Start: [4]float32{4.41, 2.29, 30.6, -43.6}, Step: 0.002, Pose: [3]float64{-69, 0, 0},
		Source: "Li, Xiong, Li, Optik 125 (2014) 575; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperpang", Label: "Hyper-Pang (4D)", Family: FamilyFour, Set: "hyper", Ring: "Pang",
		Constants: []FlowConstant{{"a", "a", 36, 25, 47, 0.1}, {"c", "c", 20, 14, 26, 0.05}, {"b", "b", 3, 2.1, 3.9, 0.01}, {"k", "k", 2, 1.4, 2.6, 0.005}, {"h", "h", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"a*(y - x)", "c*y - x*z + w", "x*y - b*z", "-k*x - h*y"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*y - x*z + w, x*y - float64(k[2])*z, -float64(k[3])*x - float64(k[4])*y
		},
		Start: [4]float32{-3.66, -3.78, 15.7, 7.1}, Step: 0.005, Pose: [3]float64{-69, 0, 0},
		Source: "Pang, Liu, J. Comput. Appl. Math. 235 (2011) 2775; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "hyperbao", Label: "Hyper-Bao (4D)", Family: FamilyFour, Set: "hyper", Ring: "Bao",
		Constants: []FlowConstant{{"a", "a", 36, 25, 47, 0.1}, {"c", "c", 20, 14, 26, 0.05}, {"b", "b", 3, 2.1, 3.9, 0.01}, {"k", "k", 21, 15, 27, 0.05}, {"d", "d", 0.1, 0.07, 0.13, 0.0002}},
		Equations: [4]string{"a*(y - x) + w", "c*y - x*z", "x*y - b*z", "k*x + d*y*z"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + w, float64(k[1])*y - x*z, x*y - float64(k[2])*z, float64(k[3])*x + float64(k[4])*y*z
		},
		Start: [4]float32{9.73, 10.3, 18.6, 19.2}, Step: 0.005, Pose: [3]float64{0, 69, 0},
		Source: "Bao, Liu, Chin. Phys. Lett. 25 (2008) 2396; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "hypercai", Label: "Hyper-Cai (4D)", Family: FamilyFour, Set: "hyper", Ring: "Cai",
		Constants: []FlowConstant{{"a", "a", 27.5, 19, 36, 0.1}, {"b", "b", 3, 2.1, 3.9, 0.01}, {"c", "c", 19.3, 14, 25, 0.05}, {"d", "d", 2.9, 2, 3.8, 0.01}, {"k", "k", 3.3, 2.3, 4.3, 0.01}},
		Equations: [4]string{"a*(y - x)", "b*x + c*y - x*z + w", "-d*z + y^2", "-k*x"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*x + float64(k[2])*y - x*z + w, -float64(k[3])*z + y*y, -float64(k[4]) * x
		},
		Start: [4]float32{5.39, 4.14, 24.4, 3.77}, Step: 0.005, Pose: [3]float64{0, 69, 0},
		Source: "Cai, Huang, Int. J. Nonlinear Sci. (2007); as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "hyperqi", Label: "Hyper-Qi (4D)", Family: FamilyFour, Set: "hyper", Ring: "Qi",
		Constants: []FlowConstant{{"a", "a", 50, 44, 65, 0.1}, {"b", "b", 24, 17, 30, 0.05}, {"c", "c", 13, 9.1, 17, 0.05}, {"k", "k", 33, 23, 43, 0.1}, {"d", "d", 8, 5.6, 10, 0.02}, {"h", "h", 30, 21, 39, 0.1}},
		Equations: [4]string{"a*(y - x) + y*z", "b*(x + y) - x*z", "-c*z - k*w + x*y", "-d*w + h*z + x*y"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + y*z, float64(k[1])*(x+y) - x*z, -float64(k[2])*z - float64(k[3])*w + x*y, -float64(k[4])*w + float64(k[5])*z + x*y
		},
		Start: [4]float32{19.4, 29.9, 16.4, 71}, Step: 0.0003, Pose: [3]float64{-29, 34, 0},
		Source: "Qi, van Wyk, van Wyk, Chen, Phys. Lett. A 372 (2008) 124; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "qi4", Label: "Qi (4D)", Family: FamilyFour, Set: "hyper", Ring: "Qi 05",
		Constants: []FlowConstant{{"a", "a", 45, 31, 59, 0.1}, {"b", "b", 10, 7, 13, 0.02}, {"c", "c", 1, 0.7, 1.3, 0.002}, {"d", "d", 10, 7, 13, 0.02}},
		Equations: [4]string{"a*(y - x) + y*z*w", "b*(x + y) - x*z*w", "-c*z + x*y*w", "-d*w + x*y*z"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + y*z*w, float64(k[1])*(x+y) - x*z*w, -float64(k[2])*z + x*y*w, -float64(k[3])*w + x*y*z
		},
		Start: [4]float32{0.367, 0.393, 7.37, 1.56}, Step: 0.002, Pose: [3]float64{0, 0, 0},
		Source: "Qi, Du, Chen, Chen, Chaos Solitons Fractals 23 (2005) 1671; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "lorenzstenflo", Label: "Lorenz-Stenflo (4D)", Family: FamilyFour, Set: "hyper", Ring: "Stenf",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}, {"d", "d", 1.5, 1, 2, 0.005}, {"c", "c", 26, 18, 34, 0.1}, {"b", "b", 0.7, 0.49, 0.91, 0.002}},
		Equations: [4]string{"a*(y - x) + d*w", "c*x - x*z - y", "x*y - b*z", "-x - a*w"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + float64(k[1])*w, float64(k[2])*x - x*z - y, x*y - float64(k[3])*z, -x - float64(k[0])*w
		},
		Start: [4]float32{3.16, 0.728, 26.8, -2.05}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Stenflo, Phys. Scr. 53 (1996) 83; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "quadrupole", Label: "Nuclear Quadrupole (4D)", Family: FamilyFour, Set: "hyper", Ring: "quad",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 1.1667, 0.83, 1.53, 0.005}, {"d", "d", 0.4, 0.28, 0.52, 0.001}},
		Equations: [4]string{"a*z", "a*w", "-a*x + b*(x^2 - y^2) - d*x*(x^2 + y^2)", "-a*y - 2*b*x*y - d*y*(x^2 + y^2)"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * z, float64(k[0]) * w, -float64(k[0])*x + float64(k[1])*(x*x-y*y) - float64(k[2])*x*(x*x+y*y), -float64(k[0])*y - 2*float64(k[1])*x*y - float64(k[2])*y*(x*x+y*y)
		},
		Start: [4]float32{-1.36, -1.15, -0.862, 0.687}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Baran, Raduta, Int. J. Mod. Phys. E 7 (1998) 527; as in DynamicalSystems.jl", Check: FlowCheckSecond,
	},
	{
		Key: "hyperyan", Label: "Hyper-Yan (4D)", Family: FamilyFour, Set: "hyper", Ring: "Yan",
		Constants: []FlowConstant{{"a", "a", 37, 26, 48, 0.1}, {"b", "b", 3, 2.1, 3.9, 0.005}, {"c", "c", 26, 18, 34, 0.1}, {"d", "d", 38, 27, 49, 0.1}},
		Equations: [4]string{"a*(y - x)", "(c - a)*x - x*z + c*y", "-b*z + x*y - y*z + x*z - w", "-d*w + y*z - x*z"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			a, c := float64(k[0]), float64(k[2])
			return a * (y - x), (c-a)*x - x*z + c*y, -float64(k[1])*z + x*y - y*z + x*z - w, -float64(k[3])*w + y*z - x*z
		},
		Start: [4]float32{5, 8, 12, 21}, Step: 0.002, Pose: [3]float64{90, 0, 0},
		Source: "Yan, Appl. Math. Comput. 168 (2005) 1239; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "hyperyang", Label: "Hyper-Yang-Chen (4D)", Family: FamilyFour, Set: "hyper", Ring: "YangCh",
		Constants: []FlowConstant{{"a", "a", 35, 25, 45, 0.1}, {"b", "b", 3, 2.1, 3.9, 0.005}, {"c", "c", 35, 25, 45, 0.1}, {"d", "d", 8, 5.6, 10.4, 0.02}},
		Equations: [4]string{"a*(y - x)", "c*x - x*z + w", "-b*z + x*y", "-d*x"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[2])*x - x*z + w, -float64(k[1])*z + x*y, -float64(k[3]) * x
		},
		Start: [4]float32{5, 1, 30, 1}, Step: 0.002, Pose: [3]float64{0, 90, 0},
		Source: "only on Jürgen Meier's page, http://www.3d-meier.de/tut19/Seite111.html, with Yang and Chen's flow of 2008 as its first three", Check: FlowCheckPage,
	},
	{
		Key: "sprottcwings", Label: "Multi-Wing Sprott C (4D)", Family: FamilyFour, Set: "hyper", Ring: "MultiC",
		Constants: []FlowConstant{{"a", "a", 2.5, 1.8, 3.3, 0.005}, {"b", "b", 1.5, 1, 2, 0.005}, {"g", "g", 5, 3.5, 6.5, 0.01}},
		Equations: [4]string{"a*(y - x)", "x*z - x*w", "b - y^2", "g*sign(z) - w"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			s := 0.0
			if z != 0 {
				s = math.Copysign(1, z)
			}
			return float64(k[0]) * (y - x), x*z - x*w, float64(k[1]) - y*y, float64(k[2])*s - w
		},
		Start: [4]float32{1, 1, 1, 1}, Step: 0.01, Pose: [3]float64{0, 45, 0},
		Source: "Lai and others, Pramana 90 (2018) 6; as in Meier", Check: FlowCheckSecond,
	},
}
