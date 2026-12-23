package dynamics

// The integration step and parameters of the Rössler system.
var (
	RosslerDT float32 = 0.005
	RosslerA  float32 = 0.2
	RosslerB  float32 = 0.2
	RosslerC  float32 = 5.7
)

// rosslerDeriv is the vector field — single definition shared with flowreg.
func rosslerDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return -y - z, x + F(RosslerA)*y, F(RosslerB) + z*(x-F(RosslerC))
}
