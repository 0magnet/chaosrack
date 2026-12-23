package dynamics

// The integration step and parameters of the Chen system.
var (
	ChenDT float32 = 0.0005
	ChenA  float32 = 35.0
	ChenB  float32 = 3.0
	ChenC  float32 = 28.0
)

// chenDeriv is the vector field — single definition shared with flowreg.
func chenDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return F(ChenA) * (y - x), (F(ChenC)-F(ChenA))*x - x*z + F(ChenC)*y, x*y - F(ChenB)*z
}
