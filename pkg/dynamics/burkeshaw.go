package dynamics

// The integration step and parameters of the Burke–Shaw system.
var (
	BurkeDT float32 = 0.005
	BurkeS  float32 = 10.0
	BurkeV  float32 = 4.272
)

// burkeShawDeriv is the vector field — single definition shared with flowreg.
func burkeShawDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return -F(BurkeS) * (x + y), -y - F(BurkeS)*x*z, F(BurkeS)*x*y + F(BurkeV)
}
