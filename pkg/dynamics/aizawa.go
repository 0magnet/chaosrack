package dynamics

// The integration step and parameters of the Aizawa attractor.
var (
	AizawaDT float32 = 0.0052
	AizawaA  float32 = 0.95
	AizawaB  float32 = 0.7
	AizawaC  float32 = 0.6
	AizawaD  float32 = 3.5
	AizawaE  float32 = 0.25
	AizawaF  float32 = 0.1
)

// aizawaDeriv is the vector field — single definition shared with flowreg.
func aizawaDeriv[F float32 | float64](x, y, z F) (F, F, F) {
	return (z-F(AizawaB))*x - F(AizawaD)*y,
		F(AizawaD)*x + (z-F(AizawaB))*y,
		F(AizawaC) + F(AizawaA)*z - (z*z*z)/3 - (x*x+y*y)*(1+F(AizawaE)*z) + F(AizawaF)*z*x*x*x
}
