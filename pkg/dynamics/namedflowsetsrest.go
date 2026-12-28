package dynamics

// namedFlowsRest are the sets of flows whose places of rest are unusual.
var namedFlowsRest = []*NamedFlow{
	{
		Key: "ne3", Label: "Sprott NE3", Family: FamilyRest, Set: "ne", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 0.1, 0.09, 0.11, 0.0001}, {"b", "b", 1.1, 0.99, 1.21, 0.001}, {"c", "c", 1, 0.9, 1.1, 0.001}},
		Equations: [4]string{"y", "z", "-y + a*x^2 + b*x*z + c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -y + float64(k[0])*x*x + float64(k[1])*x*z + float64(k[2]), 0
		},
		Start: [4]float32{1, 1, -1}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne4", Label: "Sprott NE4", Family: FamilyRest, Set: "ne", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 0.1, 0.09, 0.11, 0.0001}, {"b", "b", 1, 0.9, 1.1, 0.001}, {"c", "c", 3, 2.7, 3.3, 0.002}},
		Equations: [4]string{"-a*y + b", "x + z", "x*z - c*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -float64(k[0])*y + float64(k[1]), x + z, x*z - float64(k[2])*y, 0
		},
		Start: [4]float32{-8.2, 0, -5}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne5", Label: "Sprott NE5", Family: FamilyRest, Set: "ne", Ring: "5",
		Constants: []FlowConstant{{"a", "a", 2, 1.8, 2.2, 0.002}, {"b", "b", 2, 1.8, 2.2, 0.002}, {"c", "c", 2, 1.8, 2.2, 0.002}},
		Equations: [4]string{"a*y", "-b*x - z", "-y^2 + z^2 + c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * y, -float64(k[1])*x - z, -y*y + z*z + float64(k[2]), 0
		},
		Start: [4]float32{0.98, 1.8, -0.7}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne6", Label: "Sprott NE6", Family: FamilyRest, Set: "ne", Ring: "6",
		Constants: []FlowConstant{{"a", "a", 0.75, 0.68, 0.86, 0.001}},
		Equations: [4]string{"y", "z", "-y - x*z - y*z - a", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -y - x*z - y*z - float64(k[0]), 0
		},
		Start: [4]float32{0, 3, -0.1}, Step: 0.05, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne7", Label: "Sprott NE7", Family: FamilyRest, Set: "ne", Ring: "7",
		Constants: []FlowConstant{{"a", "a", 0.8, 0.72, 0.88, 0.001}, {"b", "b", 2, 1.8, 2.2, 0.002}},
		Equations: [4]string{"y", "-x + z", "-a*x^2 + z^2 + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + z, -float64(k[0])*x*x + z*z + float64(k[1]), 0
		},
		Start: [4]float32{0, 2.3, 0}, Step: 0.04, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne8", Label: "Sprott NE8", Family: FamilyRest, Set: "ne", Ring: "8",
		Constants: []FlowConstant{{"a", "a", 0.5, 0.35, 0.59, 0.001}, {"b", "b", 1.3, 1.2, 1.7, 0.002}},
		Equations: [4]string{"y", "-x - y*z", "x*y + a*x^2 - b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x - y*z, x*y + float64(k[0])*x*x - float64(k[1]), 0
		},
		Start: [4]float32{0.07, 0.22, -0.82}, Step: 0.03, Pose: [3]float64{-69, 0, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne9", Label: "Sprott NE9", Family: FamilyRest, Set: "ne", Ring: "9",
		Constants: []FlowConstant{{"a", "a", 7, 6, 8, 0.01}, {"b", "b", 0.55, 0.5, 0.67, 0.001}},
		Equations: [4]string{"y", "-x - y*z", "-x*z + a*x^2 - b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x - y*z, -x*z + float64(k[0])*x*x - float64(k[1]), 0
		},
		Start: [4]float32{0.5, 0, 0}, Step: 0.05, Pose: [3]float64{-69, 0, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne10", Label: "Sprott NE10", Family: FamilyRest, Set: "ne", Ring: "10",
		Constants: []FlowConstant{{"a", "a", 0.9, 0.81, 0.99, 0.001}, {"b", "b", 0.6, 0.54, 0.66, 0.0005}},
		Equations: [4]string{"z", "z - y", "-a*y - x*y + x*z + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, z - y, -float64(k[0])*y - x*y + x*z + float64(k[1]), 0
		},
		Start: [4]float32{1, 0.7, 0.8}, Step: 0.05, Pose: [3]float64{-69, 0, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne11", Label: "Sprott NE11", Family: FamilyRest, Set: "ne", Ring: "11",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.2, 0.005}, {"b", "b", 1.8, 1.6, 2.3, 0.002}, {"c", "c", 1, 0.7, 1.1, 0.002}},
		Equations: [4]string{"y", "-x + z", "z - a*x*y - b*x*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + z, z - float64(k[0])*x*y - float64(k[1])*x*z - float64(k[2]), 0
		},
		Start: [4]float32{0, 1.6, 3}, Step: 0.03, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne12", Label: "Sprott NE12", Family: FamilyRest, Set: "ne", Ring: "12",
		Constants: []FlowConstant{{"a", "a", 4, 2.9, 4.4, 0.01}, {"b", "b", 8, 7.2, 10, 0.01}, {"c", "c", 0.1, 0.07, 0.13, 0.0002}},
		Equations: [4]string{"z", "x - y", "-a*x^2 + b*x*y + y*z + c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, x - y, -float64(k[0])*x*x + float64(k[1])*x*y + y*z + float64(k[2]), 0
		},
		Start: [4]float32{0.5, 0, -1}, Step: 0.03, Pose: [3]float64{-69, 0, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne13", Label: "Sprott NE13", Family: FamilyRest, Set: "ne", Ring: "13",
		Constants: []FlowConstant{{"a", "a", 0.2, 0.18, 0.22, 0.0002}, {"b", "b", 0.4, 0.36, 0.46, 0.0005}},
		Equations: [4]string{"-y", "x + z", "x*y + x*z + a*y*z - b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -y, x + z, x*y + x*z + float64(k[0])*y*z - float64(k[1]), 0
		},
		Start: [4]float32{2.5, 0, 0}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne14", Label: "Sprott NE14", Family: FamilyRest, Set: "ne", Ring: "14",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}, {"b", "b", 1, 0.7, 1.2, 0.002}},
		Equations: [4]string{"y", "z", "x^2 - y^2 + a*x*z + y*z + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, x*x - y*y + float64(k[0])*x*z + y*z + float64(k[1]), 0
		},
		Start: [4]float32{1, 0, -4}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne15", Label: "Sprott NE15", Family: FamilyRest, Set: "ne", Ring: "15",
		Constants: []FlowConstant{{"a", "a", 0.4, 0.28, 0.44, 0.001}, {"b", "b", 1, 0.76, 1.2, 0.002}},
		Equations: [4]string{"y", "z", "x^2 - y^2 + x*y + a*x*z + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, x*x - y*y + x*y + float64(k[0])*x*z + float64(k[1]), 0
		},
		Start: [4]float32{0, 1, -4.9}, Step: 0.03, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne16", Label: "Sprott NE16", Family: FamilyRest, Set: "ne", Ring: "16",
		Constants: []FlowConstant{{"a", "a", 0.8, 0.6, 1, 0.002}, {"b", "b", 0.5, 0.4, 0.6, 0.002}, {"c", "c", 1, 0.5, 1.5, 0.01}},
		Equations: [4]string{"-a*x - b*y^2 + x*z + c", "-a*y - b*z^2 + y*x + c", "-a*z - b*x^2 + z*y + c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			a, b, c := float64(k[0]), float64(k[1]), float64(k[2])
			return -a*x - b*y*y + x*z + c, -a*y - b*z*z + y*x + c, -a*z - b*x*x + z*y + c, 0
		},
		Start: [4]float32{0, 1, -1}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "ne17", Label: "Sprott NE17", Family: FamilyRest, Set: "ne", Ring: "17",
		Constants: []FlowConstant{{"a", "a", 2.3, 2, 2.6, 0.005}, {"b", "b", 2, 1.5, 2.5, 0.01}},
		Equations: [4]string{"-y - z^2 + a*x*y + b", "-z - x^2 + a*y*z + b", "-x - y^2 + a*z*x + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return -y - z*z + a*x*y + b, -z - x*x + a*y*z + b, -x - y*y + a*z*x + b, 0
		},
		Start: [4]float32{1, -1, 0}, Step: 0.02, Pose: [3]float64{0, 0, 0},
		Source: "Jafari, Sprott, Golpayegani, Phys. Lett. A 377 (2013) 699", Check: FlowCheckRead,
	},
	{
		Key: "se1", Label: "Sprott SE1", Family: FamilyRest, Set: "se", Ring: "1",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.54, 0.78, 0.001}, {"b", "b", 2, 1.8, 2.6, 0.005}, {"c", "c", 0.4, 0.36, 0.52, 0.001}},
		Equations: [4]string{"y", "z", "-x - a*y - b*z + z^2 - c*x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -x - float64(k[0])*y - float64(k[1])*z + z*z - float64(k[2])*x*y, 0
		},
		Start: [4]float32{4, -2, 0}, Step: 0.03, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se2", Label: "Sprott SE2", Family: FamilyRest, Set: "se", Ring: "2",
		Constants: []FlowConstant{{"a", "a", 0.5, 0.35, 0.55, 0.001}, {"b", "b", 0.55, 0.5, 0.72, 0.001}, {"c", "c", 1.2, 0.84, 1.32, 0.002}},
		Equations: [4]string{"y", "z", "-a*x - y - b*z - c*z^2 - x*z - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*x - y - float64(k[1])*z - float64(k[2])*z*z - x*z - y*z, 0
		},
		Start: [4]float32{-1, 0, 1}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se3", Label: "Sprott SE3", Family: FamilyRest, Set: "se", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 3.4, 2.4, 3.74, 0.005}, {"b", "b", 4, 3.6, 5.2, 0.01}},
		Equations: [4]string{"y", "z", "-a*x - y - b*z + y^2 + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*x - y - float64(k[1])*z + y*y + x*y, 0
		},
		Start: [4]float32{-2, 0, 2.4}, Step: 0.04, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se4", Label: "Sprott SE4", Family: FamilyRest, Set: "se", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 1.7, 1.5, 2.2, 0.005}, {"b", "b", 0.6, 0.51, 0.66, 0.001}, {"c", "c", 1, 0.9, 1.3, 0.002}},
		Equations: [4]string{"y", "z", "-x - a*z + y^2 + b*x*y - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -x - float64(k[0])*z + y*y + float64(k[1])*x*y - float64(k[2]), 0
		},
		Start: [4]float32{0.5, 1, 0}, Step: 0.05, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se6", Label: "Sprott SE6", Family: FamilyRest, Set: "se", Ring: "6",
		Constants: []FlowConstant{{"a", "a", 2.9, 2, 3.19, 0.005}, {"b", "b", 1.1, 0.99, 1.4, 0.002}, {"c", "c", 1, 0.9, 1.3, 0.002}},
		Equations: [4]string{"y", "z", "-x - a*z^2 + x*y + b*x*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -x - float64(k[0])*z*z + x*y + float64(k[1])*x*z - float64(k[2]), 0
		},
		Start: [4]float32{-2.2, 0.6, 0}, Step: 0.03, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se8", Label: "Sprott SE8", Family: FamilyRest, Set: "se", Ring: "8",
		Constants: []FlowConstant{{"a", "a", 0.7, 0.63, 0.91, 0.001}, {"b", "b", 0.1, 0.07, 0.13, 0.0002}},
		Equations: [4]string{"y", "-x + y*z", "-z - a*x^2 + y^2 - b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, -z - float64(k[0])*x*x + y*y - float64(k[1]), 0
		},
		Start: [4]float32{0, 0.9, 0}, Step: 0.04, Pose: [3]float64{-29, 34, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se9", Label: "Sprott SE9", Family: FamilyRest, Set: "se", Ring: "9",
		Constants: []FlowConstant{{"a", "a", 2, 1.8, 2.2, 0.002}, {"b", "b", 2, 1.8, 2.2, 0.002}, {"c", "c", 0.3, 0.27, 0.39, 0.0005}},
		Equations: [4]string{"y", "-x + y*z", "a*x - b*z + y^2 - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, float64(k[0])*x - float64(k[1])*z + y*y - float64(k[2]), 0
		},
		Start: [4]float32{0, 0.8, -0.2}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se10", Label: "Sprott SE10", Family: FamilyRest, Set: "se", Ring: "10",
		Constants: []FlowConstant{{"a", "a", 0.3, 0.27, 0.39, 0.0005}, {"b", "b", 2, 1.8, 2.2, 0.002}, {"c", "c", 0.1, 0.085, 0.13, 0.0002}},
		Equations: [4]string{"y", "-x + y*z", "x - a*y - b*z + x*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, x - float64(k[0])*y - float64(k[1])*z + x*z - float64(k[2]), 0
		},
		Start: [4]float32{3.9, 0, 1}, Step: 0.005, Pose: [3]float64{0, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se11", Label: "Sprott SE11", Family: FamilyRest, Set: "se", Ring: "11",
		Constants: []FlowConstant{{"a", "a", 12, 9.5, 13.2, 0.02}, {"b", "b", 9, 8.1, 11, 0.01}, {"c", "c", 1, 0.88, 1.3, 0.002}},
		Equations: [4]string{"y", "-x + y*z", "-y - a*z + x^2 + b*x*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, -y - float64(k[0])*z + x*x + float64(k[1])*x*z - float64(k[2]), 0
		},
		Start: [4]float32{-2, 0, 0.1}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se13", Label: "Sprott SE13", Family: FamilyRest, Set: "se", Ring: "13",
		Constants: []FlowConstant{{"a", "a", 4.9, 4.4, 5.39, 0.005}, {"b", "b", 0.4, 0.28, 0.44, 0.001}, {"c", "c", 1, 0.9, 1.3, 0.002}},
		Equations: [4]string{"y", "-x + y*z", "-a*z + b*y^2 + x*y - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, -float64(k[0])*z + float64(k[1])*y*y + x*y - float64(k[2]), 0
		},
		Start: [4]float32{0, -2.2, 0}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se14", Label: "Sprott SE14", Family: FamilyRest, Set: "se", Ring: "14",
		Constants: []FlowConstant{{"a", "a", 3, 2.1, 3.3, 0.005}, {"b", "b", 0.7, 0.63, 0.78, 0.001}},
		Equations: [4]string{"z", "x + z", "-y - a*z^2 + x*y + y*z - b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, x + z, -y - float64(k[0])*z*z + x*y + y*z - float64(k[1]), 0
		},
		Start: [4]float32{0.5, -1, 0}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se15", Label: "Sprott SE15", Family: FamilyRest, Set: "se", Ring: "15",
		Constants: []FlowConstant{{"a", "a", 0.9, 0.7, 1.1, 0.002}, {"b", "b", 0.2, 0.1, 0.3, 0.001}, {"c", "c", 1, 0.7, 1.3, 0.005}},
		Equations: [4]string{"-z", "x - z", "a*y + b*x^2 + x*z + y*z + c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -z, x - z, float64(k[0])*y + float64(k[1])*x*x + x*z + y*z + float64(k[2]), 0
		},
		Start: [4]float32{3, 2, 0}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se16", Label: "Sprott SE16", Family: FamilyRest, Set: "se", Ring: "16",
		Constants: []FlowConstant{{"a", "a", 7, 4.9, 7.7, 0.01}, {"b", "b", 1.4, 1.3, 1.8, 0.002}},
		Equations: [4]string{"-z", "-x + z", "-a*y - b*z + x^2 + x*z - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -z, -x + z, -float64(k[0])*y - float64(k[1])*z + x*x + x*z - y*z, 0
		},
		Start: [4]float32{1, 6, -6}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se17", Label: "Sprott SE17", Family: FamilyRest, Set: "se", Ring: "17",
		Constants: []FlowConstant{{"a", "a", 3.1, 2.8, 4, 0.005}, {"b", "b", 0.3, 0.21, 0.33, 0.0005}, {"c", "c", 0.2, 0.18, 0.22, 0.0002}, {"d", "d", 0.57, 0.51, 0.74, 0.001}},
		Equations: [4]string{"z", "x - y", "-a*x - b*x*z + c*y*z + d", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, x - y, -float64(k[0])*x - float64(k[1])*x*z + float64(k[2])*y*z + float64(k[3]), 0
		},
		Start: [4]float32{7.5, 0, -5}, Step: 0.03, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se18", Label: "Sprott SE18", Family: FamilyRest, Set: "se", Ring: "18",
		Constants: []FlowConstant{{"a", "a", 2.1, 1.8, 2.4, 0.005}, {"b", "b", 0.1, 0, 0.2, 0.001}, {"c", "c", 0.11, 0.08, 0.14, 0.0005}, {"d", "d", 0.5, 0.4, 0.6, 0.001}},
		Equations: [4]string{"z", "-y + z", "-a*x - b*z - y^2 + c*x*z + d*y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -y + z, -float64(k[0])*x - float64(k[1])*z - y*y + float64(k[2])*x*z + float64(k[3])*y*z, 0
		},
		Start: [4]float32{-28, 0, 0}, Step: 0.015, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se19", Label: "Sprott SE19", Family: FamilyRest, Set: "se", Ring: "19",
		Constants: []FlowConstant{{"a", "a", 2, 1.8, 2.2, 0.002}, {"b", "b", 1.7, 1.5, 2, 0.002}, {"c", "c", 0.3, 0.27, 0.39, 0.0005}},
		Equations: [4]string{"z", "-y + z", "-x - a*x*y + b*x*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -y + z, -x - float64(k[0])*x*y + float64(k[1])*x*z - float64(k[2]), 0
		},
		Start: [4]float32{0.2, 6, 7}, Step: 0.01, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se20", Label: "Sprott SE20", Family: FamilyRest, Set: "se", Ring: "20",
		Constants: []FlowConstant{{"a", "a", 11, 7.7, 12.1, 0.02}, {"b", "b", 2, 1.8, 2.6, 0.005}, {"c", "c", 2, 1.8, 2.6, 0.005}},
		Equations: [4]string{"z", "-y - z", "-a*x + b*y - c*y^2 - z^2 - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -y - z, -float64(k[0])*x + float64(k[1])*y - float64(k[2])*y*y - z*z - y*z, 0
		},
		Start: [4]float32{-2.1, 0, 5}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se21", Label: "Sprott SE21", Family: FamilyRest, Set: "se", Ring: "21",
		Constants: []FlowConstant{{"a", "a", 7.1, 6.4, 7.81, 0.005}, {"b", "b", 2, 1.8, 2.6, 0.005}},
		Equations: [4]string{"z", "-y - z", "-a*x + y - b*y^2 + x*z - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -y - z, -float64(k[0])*x + y - float64(k[1])*y*y + x*z - y*z, 0
		},
		Start: [4]float32{0, -3, 8.2}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se22", Label: "Sprott SE22", Family: FamilyRest, Set: "se", Ring: "22",
		Constants: []FlowConstant{{"a", "a", 6, 4.2, 6.6, 0.01}, {"b", "b", 2, 1.8, 2.6, 0.005}, {"c", "c", 0.9, 0.81, 1.2, 0.002}},
		Equations: [4]string{"z", "-y - z", "-a*x - b*y^2 + x*z - y*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -y - z, -float64(k[0])*x - float64(k[1])*y*y + x*z - y*z - float64(k[2]), 0
		},
		Start: [4]float32{-6, 3.8, 0}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "se23", Label: "Sprott SE23", Family: FamilyRest, Set: "se", Ring: "23",
		Constants: []FlowConstant{{"a", "a", 4, 3.4, 5.2, 0.01}, {"b", "b", 0.2, 0.18, 0.22, 0.0002}, {"c", "c", 2, 1.8, 2.6, 0.005}},
		Equations: [4]string{"-z", "-y - z", "a*x - b*z^2 + x*y - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -z, -y - z, float64(k[0])*x - float64(k[1])*z*z + x*y - float64(k[2]), 0
		},
		Start: [4]float32{-0.4, 1, -9}, Step: 0.01, Pose: [3]float64{-69, 0, 0},
		Source: "Molaie, Jafari, Sprott, Golpayegani, IJBC 23 (2013) 1350188", Check: FlowCheckRead,
	},
	{
		Key: "le1", Label: "Sprott LE1", Family: FamilyRest, Set: "le", Ring: "1",
		Constants: []FlowConstant{{"a", "a", 15, 13, 17, 0.05}, {"b", "b", 1, 0.8, 1.2, 0.005}},
		Equations: [4]string{"y", "-x + y*z", "-x - a*x*y - b*x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, -x - float64(k[0])*x*y - float64(k[1])*x*z, 0
		},
		Start: [4]float32{0, 0.5, 0.5}, Step: 0.035, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Chaos Solitons Fractals 57 (2013) 79", Check: FlowCheckRead,
	},
	{
		Key: "le2", Label: "Sprott LE2", Family: FamilyRest, Set: "le", Ring: "2",
		Constants: []FlowConstant{{"a", "a", 17, 12, 22, 0.05}, {"b", "b", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"y", "-x + y*z", "-y - a*x*y - b*x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, -y - float64(k[0])*x*y - float64(k[1])*x*z, 0
		},
		Start: [4]float32{0, 0.4, 0}, Step: 0.04, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Chaos Solitons Fractals 57 (2013) 79", Check: FlowCheckRead,
	},
	{
		Key: "le3", Label: "Sprott LE3", Family: FamilyRest, Set: "le", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 18, 14, 23, 0.05}, {"b", "b", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"y", "-x + y*z", "x^2 - a*x*y - b*x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, x*x - float64(k[0])*x*y - float64(k[1])*x*z, 0
		},
		Start: [4]float32{0, -0.4, 0.5}, Step: 0.04, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Chaos Solitons Fractals 57 (2013) 79", Check: FlowCheckRead,
	},
	{
		Key: "le4", Label: "Sprott LE4", Family: FamilyRest, Set: "le", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 4, 3.2, 5.2, 0.01}, {"b", "b", 0.6, 0.42, 0.78, 0.002}},
		Equations: [4]string{"y", "-x + y*z", "-a*x*y - b*x*z - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, -float64(k[0])*x*y - float64(k[1])*x*z - y*z, 0
		},
		Start: [4]float32{0.2, 0.7, 0}, Step: 0.04, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Chaos Solitons Fractals 57 (2013) 79", Check: FlowCheckRead,
		Corrected: "The paper prints a term xy twice in the last line. The second is xz here, which gives the exponent it prints.",
	},
	{
		Key: "le8", Label: "Sprott LE8", Family: FamilyRest, Set: "le", Ring: "8",
		Constants: []FlowConstant{{"a", "a", 3, 2.5, 3.9, 0.005}, {"b", "b", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"z", "-x - y*z", "-a*x^2 - x*y + b*x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -x - y*z, -float64(k[0])*x*x - x*y + float64(k[1])*x*z, 0
		},
		Start: [4]float32{0, -0.3, -1}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Chaos Solitons Fractals 57 (2013) 79", Check: FlowCheckRead,
		Corrected: "The signs in the last line are not the printed ones, which fly off. These give the printed exponent.",
	},
	{
		Key: "le9", Label: "Sprott LE9", Family: FamilyRest, Set: "le", Ring: "9",
		Constants: []FlowConstant{{"a", "a", 1.62, 1.3, 2.1, 0.005}, {"b", "b", 0.2, 0.14, 0.26, 0.0005}},
		Equations: [4]string{"z", "-a*y + x*z", "z - b*z^2 - x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -float64(k[0])*y + x*z, z - float64(k[1])*z*z - x*y, 0
		},
		Start: [4]float32{0, 1, 0.8}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Chaos Solitons Fractals 57 (2013) 79", Check: FlowCheckRead,
		Corrected: "The sign of xy in the last line is the one that gives the eigenvalues and the exponent it prints.",
	},
	{
		Key: "ce2", Label: "Sprott CE2", Family: FamilyRest, Set: "ce", Ring: "2",
		Constants: []FlowConstant{{"a", "a", 1, 0.9, 1.1, 0.001}},
		Equations: [4]string{"-z", "z*(z^2 - 1)", "x^2 - y^2 - a + z*(y^2 - z^2)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -z, z * (z*z - 1), x*x - y*y - float64(k[0]) + z*(y*y-z*z), 0
		},
		Start: [4]float32{0.75, -0.9, 0}, Step: 0.035, Pose: [3]float64{-69, 0, 0},
		Source: "Barati, Jafari, Sprott, Pham, IJBC 26 (2016) 1630034", Check: FlowCheckRead,
	},
	{
		Key: "ce3", Label: "Sprott CE3", Family: FamilyRest, Set: "ce", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.42, 0.78, 0.002}, {"b", "b", 0.3, 0.21, 0.39, 0.001}, {"c", "c", 0.5, 0.35, 0.65, 0.002}},
		Equations: [4]string{"a*z", "z*(b*y^2 + c*x*z)", "y^2 - 1 - x*y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * z, z * (float64(k[1])*y*y + float64(k[2])*x*z), y*y - 1 - x*y*z, 0
		},
		Start: [4]float32{0, 0.7, -1.3}, Step: 0.03, Pose: [3]float64{-69, 0, 0},
		Source: "Barati, Jafari, Sprott, Pham, IJBC 26 (2016) 1630034", Check: FlowCheckRead,
	},
	{
		Key: "ce4", Label: "Sprott CE4", Family: FamilyRest, Set: "ce", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.5, 0.005}},
		Equations: [4]string{"-a*z", "-z^3", "x^2 + y + z*(z - x*y)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -float64(k[0]) * z, -z * z * z, x*x + y + z*(z-x*y), 0
		},
		Start: [4]float32{0.23, 3.89, 2}, Step: 0.004, Pose: [3]float64{0, 69, 0},
		Source: "Barati, Jafari, Sprott, Pham, IJBC 26 (2016) 1630034", Check: FlowCheckRead,
	},
	{
		Key: "es2", Label: "Sprott ES2", Family: FamilyRest, Set: "es", Ring: "2",
		Constants: []FlowConstant{{"a", "a", 3, 2.1, 3.3, 0.005}},
		Equations: [4]string{"x*y", "x*(-x + z)", "x*(a*y^2 - x*z)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x * y, x * (-x + z), x * (float64(k[0])*y*y - x*z), 0
		},
		Start: [4]float32{0.15, 0, 0.8}, Step: 0.005, Pose: [3]float64{0, 0, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es3", Label: "Sprott ES3", Family: FamilyRest, Set: "es", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}, {"b", "b", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"x*(y^2 + a*x*y)", "-x*z", "x*(b + x*y)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x * (y*y + float64(k[0])*x*y), -x * z, x * (float64(k[1]) + x*y), 0
		},
		Start: [4]float32{0.87, 0.4, 0}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es4", Label: "Sprott ES4", Family: FamilyRest, Set: "es", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.5, 0.005}, {"b", "b", 0.35, 0.24, 0.45, 0.001}},
		Equations: [4]string{"-z*y", "z*(x + z)", "z*(a*y^2 + x*z - b)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -z * y, z * (x + z), z * (float64(k[0])*y*y + x*z - float64(k[1])), 0
		},
		Start: [4]float32{0, 0.46, 0.7}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es5", Label: "Sprott ES5", Family: FamilyRest, Set: "es", Ring: "5",
		Constants: []FlowConstant{{"a", "a", 0.4, 0.28, 0.46, 0.001}, {"b", "b", 1, 0.76, 1.3, 0.002}},
		Equations: [4]string{"-a*(x*y)*z", "(x*y)*(b + z^2 - x*y)", "(x*y)*(x^2 - x*y)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			f := x * y
			return -float64(k[0]) * f * z, f * (float64(k[1]) + z*z - x*y), f * (x*x - x*y), 0
		},
		Start: [4]float32{1, 1.44, 0}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es6", Label: "Sprott ES6", Family: FamilyRest, Set: "es", Ring: "6",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}, {"b", "b", 8, 5.6, 10, 0.02}, {"c", "c", 7, 4.9, 9.1, 0.02}},
		Equations: [4]string{"(x*y*z)*(y + a*y*z)", "(x*y*z)*(b*z + y^2 + c*z^2)", "(x*y*z)*(x^2 - y^2)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			f := x * y * z
			return f * (y + float64(k[0])*y*z), f * (float64(k[1])*z + y*y + float64(k[2])*z*z), f * (x*x - y*y), 0
		},
		Start: [4]float32{1, -1.3, -1}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es8", Label: "Sprott ES8", Family: FamilyRest, Set: "es", Ring: "8",
		Constants: []FlowConstant{{"a", "a", 5, 4, 6, 0.01}},
		Equations: [4]string{"(1 - x^2 - y^2 - z^2)*(z + y^2)", "(1 - x^2 - y^2 - z^2)*(-y + a*x^2)", "-(1 - x^2 - y^2 - z^2)*x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			f := 1 - x*x - y*y - z*z
			return f * (z + y*y), f * (-y + float64(k[0])*x*x), -f * x * y, 0
		},
		Start: [4]float32{0.24, 0.2, 0}, Step: 0.12, Pose: [3]float64{-29, 34, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es9", Label: "Sprott ES9", Family: FamilyRest, Set: "es", Ring: "9",
		Constants: []FlowConstant{{"a", "a", 5, 3.5, 6.5, 0.02}, {"b", "b", 7, 4.9, 9.1, 0.02}},
		Equations: [4]string{"(1 - x^2 - y^2)*(y^2 - a*x*y)", "(1 - x^2 - y^2)*x*z", "(1 - x^2 - y^2)*(1 - b*y^2)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			f := 1 - x*x - y*y
			return f * (y*y - float64(k[0])*x*y), f * x * z, f * (1 - float64(k[1])*y*y), 0
		},
		Start: [4]float32{0.06, 0, 1}, Step: 0.05, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es10", Label: "Sprott ES10", Family: FamilyRest, Set: "es", Ring: "10",
		Constants: []FlowConstant{{"a", "a", 0.1, 0.05, 0.15, 0.0005}},
		Equations: [4]string{"(1 + x^2 - y^2)*(a - z^2)", "(1 + x^2 - y^2)*x*z", "(1 + x^2 - y^2)*(y + x*z)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			f := 1 + x*x - y*y
			return f * (float64(k[0]) - z*z), f * x * z, f * (y + x*z), 0
		},
		Start: [4]float32{0, -0.08, 0}, Step: 0.08, Pose: [3]float64{-69, 0, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es11", Label: "Sprott ES11", Family: FamilyRest, Set: "es", Ring: "11",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.5, 0.7, 0.001}},
		Equations: [4]string{"(z + x^2 + y^2)*y*z", "(z + x^2 + y^2)*(x - x*z)", "(z + x^2 + y^2)*(x - a*z^2)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			f := z + x*x + y*y
			return f * y * z, f * (x - x*z), f * (x - float64(k[0])*z*z), 0
		},
		Start: [4]float32{0.46, 0, 0.8}, Step: 0.04, Pose: [3]float64{0, 0, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "es12", Label: "Sprott ES12", Family: FamilyRest, Set: "es", Ring: "12",
		Constants: []FlowConstant{{"a", "a", 0.1, 0.07, 0.13, 0.0002}, {"b", "b", 6, 4.2, 7.8, 0.02}},
		Equations: [4]string{"(z + x^2 - y^2)*y*z", "-a*(z + x^2 - y^2)*x", "(z + x^2 - y^2)*(-z + b*y^2 + x*z)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			f := z + x*x - y*y
			return f * y * z, -float64(k[0]) * f * x, f * (-z + float64(k[1])*y*y + x*z), 0
		},
		Start: [4]float32{1, 0, 1}, Step: 0.02, Pose: [3]float64{-69, 0, 0},
		Source: "Jafari, Sprott, Pham, Volos, Li, Nonlinear Dyn. 86 (2016) 1349", Check: FlowCheckRead,
	},
	{
		Key: "nha", Label: "Sprott NHA", Family: FamilyRest, Set: "nh", Ring: "A",
		Constants: []FlowConstant{{"a", "a", 7, 4.9, 9.1, 0.02}, {"b", "b", 4.5, 3.1, 5.9, 0.01}, {"c", "c", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"y", "z", "-a*y + b*z + x^2 + c*x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*y + float64(k[1])*z + x*x + float64(k[2])*x*z, 0
		},
		Start: [4]float32{-4.5, -3, -2.5}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Wei, Sprott, Chen, Phys. Lett. A 379 (2015) 2184", Check: FlowCheckRead,
	},
	{
		Key: "nhb", Label: "Sprott NHB", Family: FamilyRest, Set: "nh", Ring: "B",
		Constants: []FlowConstant{{"a", "a", 4, 2.8, 4.4, 0.01}, {"b", "b", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"y", "z", "-y - z - a*x^2 + b*y^2 - x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -y - z - float64(k[0])*x*x + float64(k[1])*y*y - x*z, 0
		},
		Start: [4]float32{6.38, 4.22, -3.15}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Wei, Sprott, Chen, Phys. Lett. A 379 (2015) 2184", Check: FlowCheckRead,
	},
	{
		Key: "nhc", Label: "Sprott NHC", Family: FamilyRest, Set: "nh", Ring: "C",
		Constants: []FlowConstant{{"a", "a", 3, 2.1, 3.4, 0.005}},
		Equations: [4]string{"y", "z", "-y + x^2 - a*y^2 + x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -y + x*x - float64(k[0])*y*y + x*z, 0
		},
		Start: [4]float32{-3.19, 1.38, 1.43}, Step: 0.04, Pose: [3]float64{0, 69, 0},
		Source: "Wei, Sprott, Chen, Phys. Lett. A 379 (2015) 2184", Check: FlowCheckRead,
	},
	{
		Key: "nhf", Label: "Sprott NHF", Family: FamilyRest, Set: "nh", Ring: "F",
		Constants: []FlowConstant{{"a", "a", 4, 3, 5.2, 0.01}, {"b", "b", 3, 2.7, 3.9, 0.005}},
		Equations: [4]string{"y", "z", "y + a*z - x^2 - b*x*y - x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, y + float64(k[0])*z - x*x - float64(k[1])*x*y - x*z, 0
		},
		Start: [4]float32{1.58, -1.22, 10.35}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Wei, Sprott, Chen, Phys. Lett. A 379 (2015) 2184", Check: FlowCheckRead,
	},
	{
		Key: "nhg", Label: "Sprott NHG", Family: FamilyRest, Set: "nh", Ring: "G",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.54, 0.78, 0.001}},
		Equations: [4]string{"y", "z", "-z + x^2 - y^2 + a*x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -z + x*x - y*y + float64(k[0])*x*z, 0
		},
		Start: [4]float32{-1.55, 3.41, -5.37}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Wei, Sprott, Chen, Phys. Lett. A 379 (2015) 2184", Check: FlowCheckRead,
	},
	{
		Key: "nhh", Label: "Sprott NHH", Family: FamilyRest, Set: "nh", Ring: "H",
		Constants: []FlowConstant{{"a", "a", 0.5, 0.35, 0.65, 0.002}, {"b", "b", 7, 4.9, 8.5, 0.02}, {"c", "c", 4.5, 4, 5.9, 0.01}, {"d", "d", 2, 1.4, 2.2, 0.005}},
		Equations: [4]string{"y", "z", "a*z + b*x^2 + c*x*y - d*y^2 + x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, float64(k[0])*z + float64(k[1])*x*x + float64(k[2])*x*y - float64(k[3])*y*y + x*z, 0
		},
		Start: [4]float32{-4.5, -3, -2.5}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Wei, Sprott, Chen, Phys. Lett. A 379 (2015) 2184", Check: FlowCheckRead,
	},
	{
		Key: "nhi", Label: "Sprott NHI", Family: FamilyRest, Set: "nh", Ring: "I",
		Constants: []FlowConstant{{"a", "a", 9, 6.3, 10, 0.02}, {"b", "b", 4.5, 4, 5.9, 0.01}, {"c", "c", 2.5, 1.8, 2.9, 0.005}},
		Equations: [4]string{"y", "z", "a*x^2 + b*x*y - c*y^2 + x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, float64(k[0])*x*x + float64(k[1])*x*y - float64(k[2])*y*y + x*z, 0
		},
		Start: [4]float32{-8.54, -3.85, 2.32}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Wei, Sprott, Chen, Phys. Lett. A 379 (2015) 2184", Check: FlowCheckRead,
	},
}
