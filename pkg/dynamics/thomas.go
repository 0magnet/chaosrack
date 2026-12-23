package dynamics

// The integration step and parameters of Thomas' cyclically symmetric attractor.
var (
	ThomasDT float32 = 0.05
	ThomasB  float32 = 0.185
)

// thomasDeriv is the vector field — single definition shared with flowreg.
func thomasDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return -F(ThomasB)*x + F(sinFast(float64(y))),
		-F(ThomasB)*y + F(sinFast(float64(z))),
		-F(ThomasB)*z + F(sinFast(float64(x)))
}
