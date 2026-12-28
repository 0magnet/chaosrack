package dynamics

// The integration step and parameters of the Sprott system: Sprott, A dynamical
// system with a strange attractor and invariant tori, Phys. Lett. A 378 (2014).
//
// a=b=2 are the paper's, and which figure is drawn is up to the start: from
// (2, 0, 0), its row in InitCond, the strange attractor (λ≈0.05), and from
// nearer the middle one of the tori nested in it (λ=0).
//
// dt=0.04 rather than 0.005 is how much of the attractor a trail shows: one
// circuit takes tens of time units, and the page's 20,000-point trail is 800 of
// them at this step and 100 at that. λ is the same at both.
var (
	SprottDT float32 = 0.04
	SprottA  float32 = 2
	SprottB  float32 = 2
)

// sprottDeriv is the vector field — single definition shared with flowreg.
func sprottDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return y + F(SprottA)*x*y + x*z, 1 - F(SprottB)*x*x + y*z, x - x*x - y*y
}
