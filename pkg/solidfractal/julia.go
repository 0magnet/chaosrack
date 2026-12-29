package solidfractal

// JuliaConstants are constants of quaternion Julia sets known for their looks: the
// ones of the gallery of Paul Bourke's page, https://paulbourke.net/fractals/quatjulia/,
// in an order of our own.
var JuliaConstants = [][4]float64{
	{-0.2, 0.8, 0, 0},
	{-1, 0.2, 0, 0},
	{-0.291, -0.399, 0.339, 0.437},
	{-0.2, 0.4, -0.4, -0.4},
	{-0.213, -0.041, -0.563, -0.56},
	{-0.2, 0.6, 0.2, 0.2},
	{-0.162, 0.163, 0.56, -0.599},
	{-0.445, 0.339, -0.0889, -0.562},
	{0.185, 0.478, 0.125, -0.392},
	{-0.45, -0.447, 0.181, 0.306},
	{-0.218, -0.113, -0.181, -0.496},
	{-0.137, -0.63, -0.475, -0.046},
	{-0.125, -0.256, 0.847, 0.0895},
	{-0.08, 0, -0.8, -0.03},
}

// JuliaNames are what the dial says of each: its number.
var JuliaNames = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14"}
