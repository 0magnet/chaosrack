package dynamics

// The integration step and parameters of the second modified Lorenz system,
// a variant whose two wings are drawn as one rotating body.
var (
	LorenzMod2DT float32 = 0.002
	LorenzMod2A  float32 = 0.9
	LorenzMod2B  float32 = 5.0
	LorenzMod2C  float32 = 9.9
	LorenzMod2D  float32 = 1.0
)

// lorenzMod2Deriv is the vector field.
func lorenzMod2Deriv[F float32 | float64](x, y, z F) (F, F, F) {
	return -F(LorenzMod2A)*x + y*y - z*z + F(LorenzMod2A)*F(LorenzMod2C),
		x*(y-F(LorenzMod2B)*z) + F(LorenzMod2D),
		-z + x*(F(LorenzMod2B)*y+z)
}
