package dynamics

// The integration step and parameters of the Chen–Lee system (Chen and Lee,
// 2004), derived from the rigid body's Euler equations with feedback.
var (
	ChenLeeDT float32 = 0.002
	ChenLeeA  float32 = 5.0
	ChenLeeB  float32 = -10.0
	ChenLeeC  float32 = -0.38
	ChenLeeD  float32 = 3.0
)

// chenLeeDeriv is the vector field.
func chenLeeDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return F(ChenLeeA)*x - y*z, F(ChenLeeB)*y + x*z, F(ChenLeeC)*z + x*y/F(ChenLeeD)
}
