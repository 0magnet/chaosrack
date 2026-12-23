package dynamics

// The integration step and parameters of the three-scroll unified chaotic
// system (TSUCS), the Dequan Li system without its x term in dy/dt.
//
// c=0.6 rather than the 0.5 it had: under RK4 at 0.5 the system
// settles onto a cycle at every step tried (λ≈0), chaotic only under forward
// Euler at this one. At 0.6, λ≈0.2 to t=9300, at a quarter step and at every
// neighbor too (analysis.MeasureLongRun).
var (
	ThreeScrollDT float32 = 0.0008
	ThreeScrollA  float32 = 40.0
	ThreeScrollB  float32 = 0.833
	ThreeScrollC  float32 = 0.6
	ThreeScrollD  float32 = 0.65
	ThreeScrollE  float32 = 20.0
)

// threeScrollDeriv is the vector field.
func threeScrollDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return F(ThreeScrollA)*(y-x) + F(ThreeScrollC)*x*z, F(ThreeScrollE)*y - x*z, F(ThreeScrollB)*z + x*y - F(ThreeScrollD)*x*x
}
