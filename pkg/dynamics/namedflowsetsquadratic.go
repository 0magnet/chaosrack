package dynamics

// namedFlowsQuadratic are the M and SL sets.
var namedFlowsQuadratic = []*NamedFlow{
	{
		Key: "m1", Label: "Casas-García M1", Family: FamilyQuadratic, Set: "m", Ring: "1",
		Constants: []FlowConstant{{"a", "a", 60, 42, 78, 0.2}, {"b", "b", 75, 53, 98, 0.2}, {"c", "c", 65, 46, 85, 0.2}, {"d", "d", 57.5, 40, 75, 0.2}, {"k", "k", 42.5, 30, 55, 0.1}, {"g", "g", 10, 7, 13, 0.02}},
		Equations: [4]string{"x*y - a*y - b*z - x - x*z + y^2", "x^2 + c*x + y - d*z - y*z", "y^2 + k*y - g*x - z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x*y - float64(k[0])*y - float64(k[1])*z - x - x*z + y*y, x*x + float64(k[2])*x + y - float64(k[3])*z - y*z, y*y + float64(k[4])*y - float64(k[5])*x - z, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.0005, Pose: [3]float64{0, 0, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m2", Label: "Casas-García M2", Family: FamilyQuadratic, Set: "m", Ring: "2",
		Constants: []FlowConstant{{"a", "a", 50, 35, 65, 0.1}, {"b", "b", 90, 63, 120, 0.2}, {"c", "c", 87.5, 61, 110, 0.2}, {"d", "d", 80, 66, 100, 0.2}, {"k", "k", 20, 14, 25, 0.05}},
		Equations: [4]string{"a*z - x - x*y - x^2", "-x^2 - x*y - b*x - y^2 + y*z - c*y + z^2", "x^2 - d*x - y^2 + k*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*z - x - x*y - x*x, -x*x - x*y - float64(k[1])*x - y*y + y*z - float64(k[2])*y + z*z, x*x - float64(k[3])*x - y*y + float64(k[4])*z, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.0003, Pose: [3]float64{-29, 34, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m3", Label: "Casas-García M3", Family: FamilyQuadratic, Set: "m", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 65, 46, 71.5, 0.1}, {"b", "b", 20, 17, 26, 0.05}, {"c", "c", 60, 42, 73, 0.2}, {"d", "d", 75, 53, 82.5, 0.1}, {"k", "k", 85, 77, 110, 0.2}, {"g", "g", 50, 35, 56, 0.1}},
		Equations: [4]string{"a*y - b*x + c*z - x*z + y^2 - z^2", "d*x - k*y + g*z", "-y^2 - 50*y - 55*x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*y - float64(k[1])*x + float64(k[2])*z - x*z + y*y - z*z, float64(k[3])*x - float64(k[4])*y + float64(k[5])*z, -y*y - 50*y - 55*x, 0
		},
		Start: [4]float32{5, 5, 5}, Step: 0.0005, Pose: [3]float64{-69, 0, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m4", Label: "Casas-García M4", Family: FamilyQuadratic, Set: "m", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 72.5, 51, 94, 0.2}, {"b", "b", 95, 84, 120, 0.2}, {"c", "c", 52.5, 37, 68, 0.2}, {"d", "d", 77.5, 54, 100, 0.2}, {"k", "k", 45, 31, 59, 0.1}, {"g", "g", 42.5, 30, 55, 0.1}, {"h", "h", 67.5, 47, 88, 0.2}},
		Equations: [4]string{"a*y - b*x + c*z", "x*z - d*y - z - k*x + y*z - x^2", "g*z - y - h*x - x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*y - float64(k[1])*x + float64(k[2])*z, x*z - float64(k[3])*y - z - float64(k[4])*x + y*z - x*x, float64(k[5])*z - y - float64(k[6])*x - x*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.0005, Pose: [3]float64{0, 69, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m6", Label: "Casas-García M6", Family: FamilyQuadratic, Set: "m", Ring: "6",
		Constants: []FlowConstant{{"a", "a", 52.5, 47, 68, 0.1}, {"b", "b", 17.5, 12, 19.3, 0.05}, {"c", "c", 67.5, 47, 88, 0.2}, {"d", "d", 30, 21, 39, 0.1}},
		Equations: [4]string{"a*y - b*z", "c*z - d*x + x*z", "-y^2 + x + x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*y - float64(k[1])*z, float64(k[2])*z - float64(k[3])*x + x*z, -y*y + x + x*z, 0
		},
		Start: [4]float32{-20, 5, 30}, Step: 0.001, Pose: [3]float64{-29, 34, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m7", Label: "Casas-García M7", Family: FamilyQuadratic, Set: "m", Ring: "7",
		Constants: []FlowConstant{{"a", "a", 95, 85, 105, 0.1}, {"b", "b", 87.5, 78, 97, 0.1}, {"c", "c", 15, 12, 18, 0.05}},
		Equations: [4]string{"x^2 + x - a*y - z - y*z", "b*x - z - x*z + y*z + x^2 + z^2", "z - c*x + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x*x + x - float64(k[0])*y - z - y*z, float64(k[1])*x - z - x*z + y*z + x*x + z*z, z - float64(k[2])*x + x*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.0005, Pose: [3]float64{-29, 34, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m8", Label: "Casas-García M8", Family: FamilyQuadratic, Set: "m", Ring: "8",
		Constants: []FlowConstant{{"a", "a", 52.5, 37, 59, 0.1}, {"b", "b", 40, 28, 52, 0.1}, {"c", "c", 77.5, 54, 100, 0.2}, {"d", "d", 80, 66, 100, 0.2}, {"k", "k", 67.5, 47, 88, 0.2}, {"g", "g", 30, 21, 39, 0.1}},
		Equations: [4]string{"x + a*y + z + y*z - y^2", "b*x - y - c*z - x*z - x^2", "y^2 + d*y + k*x - g*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x + float64(k[0])*y + z + y*z - y*y, float64(k[1])*x - y - float64(k[2])*z - x*z - x*x, y*y + float64(k[3])*y + float64(k[4])*x - float64(k[5])*z, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.001, Pose: [3]float64{0, 69, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m9", Label: "Casas-García M9", Family: FamilyQuadratic, Set: "m", Ring: "9",
		Constants: []FlowConstant{{"a", "a", 82.5, 58, 110, 0.2}, {"b", "b", 70, 49, 77, 0.1}, {"c", "c", 55, 50, 72, 0.1}, {"d", "d", 82.5, 58, 90.8, 0.2}, {"k", "k", 80, 70, 100, 0.1}},
		Equations: [4]string{"-a*x - b*y - z - y*z - y^2", "c*z - d*x", "y*z - k*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -float64(k[0])*x - float64(k[1])*y - z - y*z - y*y, float64(k[2])*z - float64(k[3])*x, y*z - float64(k[4])*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.0003, Pose: [3]float64{-69, 0, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m10", Label: "Casas-García M10", Family: FamilyQuadratic, Set: "m", Ring: "10",
		Constants: []FlowConstant{{"a", "a", 32.5, 23, 35.8, 0.05}, {"b", "b", 12.5, 11, 16, 0.02}, {"c", "c", 47.5, 33, 62, 0.1}, {"d", "d", 47.5, 33, 62, 0.1}},
		Equations: [4]string{"z - a*y - b*x - x*y + y*z + z^2", "-z", "c*y - d*x + x*z - x^2 + y^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z - float64(k[0])*y - float64(k[1])*x - x*y + y*z + z*z, -z, float64(k[2])*y - float64(k[3])*x + x*z - x*x + y*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.004, Pose: [3]float64{-29, 34, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41", Check: FlowCheckRead,
	},
	{
		Key: "m5", Label: "Casas-García M5", Family: FamilyQuadratic, Set: "m", Ring: "5",
		Constants: []FlowConstant{{"a", "a", 65, 46, 85, 0.2}, {"b", "b", 70, 49, 91, 0.2}, {"c", "c", 17.5, 12, 23, 0.05}},
		Equations: [4]string{"z + x*y", "y*z - z - x*z - a*x - x^2 - z^2", "-x^2 - x*y + b*y - c*z + y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z + x*y, y*z - z - x*z - float64(k[0])*x - x*x - z*z, -x*x - x*y + float64(k[1])*y - float64(k[2])*z + y*z, 0
		},
		Start: [4]float32{0.1, 0.1, 0.1}, Step: 0.002, Pose: [3]float64{0, 45, 0},
		Source: "Casas-Garcia and others, Nova Scientia 8 (2016) 41; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "sl1", Label: "Sprott SL1", Family: FamilyQuadratic, Set: "sl", Ring: "1",
		Constants: []FlowConstant{{"a", "a", 2, 1.5, 2.5, 0.01}},
		Equations: [4]string{"-x + a*y^2 - x*y", "x*z", "z^2 - x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -x + float64(k[0])*y*y - x*y, x * z, z*z - x*y, 0
		},
		Start: [4]float32{3.4, 3, 0}, Step: 0.015, Pose: [3]float64{0, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl2", Label: "Sprott SL2", Family: FamilyQuadratic, Set: "sl", Ring: "2",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"-a*x + x*y", "z^2 + x*z", "y^2 - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -float64(k[0])*x + x*y, z*z + x*z, y*y - y*z, 0
		},
		Start: [4]float32{-2, 0, 3}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl3", Label: "Sprott SL3", Family: FamilyQuadratic, Set: "sl", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 2.4, 2.1, 2.9, 0.005}},
		Equations: [4]string{"x + a*y^2 - z^2", "x^2 - y^2", "x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x + float64(k[0])*y*y - z*z, x*x - y*y, x * z, 0
		},
		Start: [4]float32{0, 0.9, 0.6}, Step: 0.005, Pose: [3]float64{-69, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl4", Label: "Sprott SL4", Family: FamilyQuadratic, Set: "sl", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 0.1, 0.05, 0.2, 0.001}},
		Equations: [4]string{"-x + y^2 + x*z", "x*z", "-a*x*y + y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -x + y*y + x*z, x * z, -float64(k[0])*x*y + y*z, 0
		},
		Start: [4]float32{8, 0, 0.7}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl5", Label: "Sprott SL5", Family: FamilyQuadratic, Set: "sl", Ring: "5",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"-x + z^2", "z^2 - a*x*z", "x*y - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -x + z*z, z*z - float64(k[0])*x*z, x*y - y*z, 0
		},
		Start: [4]float32{1.92, 2.06, -1.45}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl6", Label: "Sprott SL6", Family: FamilyQuadratic, Set: "sl", Ring: "6",
		Constants: []FlowConstant{{"a", "a", 0.9, 0.81, 1.2, 0.002}},
		Equations: [4]string{"y - z^2", "-a*x*z", "x^2 - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y - z*z, -float64(k[0]) * x * z, x*x - y*z, 0
		},
		Start: [4]float32{0, 0, 1.4}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl7", Label: "Sprott SL7", Family: FamilyQuadratic, Set: "sl", Ring: "7",
		Constants: []FlowConstant{{"a", "a", 14, 9.8, 18, 0.05}},
		Equations: [4]string{"-y - y*z", "x^2 + a*x*z", "z^2 + y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -y - y*z, x*x + float64(k[0])*x*z, z*z + y*z, 0
		},
		Start: [4]float32{0, 1, -0.7}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl8", Label: "Sprott SL8", Family: FamilyQuadratic, Set: "sl", Ring: "8",
		Constants: []FlowConstant{{"a", "a", 0.3, 0.21, 0.39, 0.001}},
		Equations: [4]string{"y - y^2", "a*z^2 + x*y", "-x^2 - x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y - y*y, float64(k[0])*z*z + x*y, -x*x - x*y, 0
		},
		Start: [4]float32{0, 1.3, -1}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl9", Label: "Sprott SL9", Family: FamilyQuadratic, Set: "sl", Ring: "9",
		Constants: []FlowConstant{{"a", "a", 0.4, 0.28, 0.45, 0.001}},
		Equations: [4]string{"y", "a*y^2 - x*z", "x^2 + x*y - x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, float64(k[0])*y*y - x*z, x*x + x*y - x*z, 0
		},
		Start: [4]float32{0, 4, 5}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl10", Label: "Sprott SL10", Family: FamilyQuadratic, Set: "sl", Ring: "10",
		Constants: []FlowConstant{{"a", "a", 0.2, 0.1, 0.3, 0.001}, {"b", "b", 3, 2.5, 3.5, 0.005}},
		Equations: [4]string{"y + a*x*z", "x*y - x*z", "x^2 + b*x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y + float64(k[0])*x*z, x*y - x*z, x*x + float64(k[1])*x*y, 0
		},
		Start: [4]float32{0.35, -0.12, 0.42}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl11", Label: "Sprott SL11", Family: FamilyQuadratic, Set: "sl", Ring: "11",
		Constants: []FlowConstant{{"a", "a", 0.9, 0.81, 1.2, 0.002}},
		Equations: [4]string{"y + y^2 - a*y*z", "-z^2 + y*z", "x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y + y*y - float64(k[0])*y*z, -z*z + y*z, x * y, 0
		},
		Start: [4]float32{0.8, -2, 0}, Step: 0.03, Pose: [3]float64{-69, 0, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
	{
		Key: "sl12", Label: "Sprott SL12", Family: FamilyQuadratic, Set: "sl", Ring: "12",
		Constants: []FlowConstant{{"a", "a", 0.3, 0.21, 0.38, 0.001}},
		Equations: [4]string{"-y + x^2 - y^2", "-x*z", "a*x^2 + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -y + x*x - y*y, -x * z, float64(k[0])*x*x + x*y, 0
		},
		Start: [4]float32{0, -0.3, 2}, Step: 0.03, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Phys. Lett. A 378 (2014) 178", Check: FlowCheckRead,
	},
}
