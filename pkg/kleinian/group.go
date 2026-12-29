package kleinian

import (
	"math"
	"math/cmplx"
)

// Group is one of the groups on the dial.
type Group struct {
	Name, Ring string
	Traces     Traces
	// Word is one that moves all but one place, as the letters alone may, so that
	// the set pinches there.
	Word string
	// Trousers is a group of two maps that leave one place each and whose
	// commutator does not.
	Trousers bool
	// Hole is a place in a gap of the set. The sphere is turned to have it on top,
	// or the set would reach out to infinity. 0 is one that does not.
	Hole complex128
	// Middle and Wide are the circle round the set in the plane.
	Middle complex128
	Wide   float64
}

// Groups are the groups in the dial's order.
var Groups = []Group{
	{Name: "Apollonian gasket", Ring: "gask", Traces: once(2, 2), Wide: 1},
	{Name: "1/15 cusp", Ring: "1/15", Traces: once(1.958591030112-0.011278560612i, 2), Word: FareyWord(1, 15), Wide: 1},
	{Name: "3/10 cusp", Ring: "3/10", Traces: once(1.658312395178-0.5i, 2), Word: FareyWord(3, 10), Wide: 1},
	{Name: "2/5 cusp", Ring: "2/5", Traces: once(1.642138768653-0.766588417465i, 2), Word: FareyWord(2, 5), Wide: 1},
	{Name: "golden mean", Ring: "gold", Traces: once(1.6168866453-0.7056734968i, 2), Wide: 1},
	{Name: "double cusp 1/10", Ring: "2x10", Traces: once(1.913257797175-0.035464520597i, 1.913257797175+0.035464520597i), Word: FareyWord(1, 10), Hole: 2.356 - 0.011i, Middle: 0.0591 + 0.0338i, Wide: 2.4156},
	{Name: "double cusp 1/3", Ring: "2x3", Traces: once(1.658312395178-0.5i, 1.658312395178+0.5i), Word: FareyWord(1, 3), Hole: -2.297 + 0.745i, Middle: 0.0523 + 0.0682i, Wide: 2.3445},
	{Name: "double spirals", Ring: "spir", Traces: once(1.90378+0.03958i, 1.90378-0.03958i), Hole: -1.835 + 0.013i, Middle: -0.0156 + 0.1072i, Wide: 3.3831},
	{Name: "seahorses", Ring: "sea", Traces: once(1.87+0.1i, 1.87-0.1i), Hole: -2.923 - 0.293i, Middle: -0.0967 - 0.0239i, Wide: 1.934},
	{Name: "curls", Ring: "curl", Traces: once(1.9+0.1i, 2.4+0.1i), Wide: 1.07},
	{Name: "sails", Ring: "sail", Traces: once(2.2, 2.2), Wide: 1},
	{Name: "figure-eight knot", Ring: "fig8", Traces: once(1.5-0.8660254037844386i, 1.5+0.8660254037844386i), Wide: 2.4},
	{Name: "Riley 1/3", Ring: "R1/3", Traces: riley(-1.5 + 1.3228756555322954i), Trousers: true, Word: RileyWord(1, 3), Hole: 1.363 + 1.231i, Middle: 0.0326 + 0.0002i, Wide: 1.8608},
	{Name: "Riley 1/4", Ring: "R1/4", Traces: riley(-2.272019649514 + 0.786151377757i), Trousers: true, Word: RileyWord(1, 4), Hole: 0.747 + 0.97i, Middle: 0.0591 - 0.0074i, Wide: 2.7669},
	{Name: "Riley 2/5", Ring: "R2/5", Traces: riley(-0.773301174242 + 1.467711508710i), Trousers: true, Word: RileyWord(2, 5), Hole: 1 + 1.95i, Middle: 0.035 - 0.0145i, Wide: 2.2204},
}

// once is a group whose commutator leaves one place.
func once(a, b complex128) Traces { return Traces{a, b, Parabolic(a, b)} }

// riley is the group of z + 1 and z / (rho z + 1).
func riley(rho complex128) Traces { return Traces{2, 2, 2 + rho} }

// turned is the turn of the sphere that brings the hole to the top.
func (g *Group) turned() moebius {
	if g.Hole == 0 {
		return moebius{1, 0, 0, 1}
	}
	k := complex(1/math.Sqrt(1+square(g.Hole)), 0)
	return moebius{k * cmplx.Conj(g.Hole), k, -k, k * g.Hole}
}

// GroupNames are the Groups' names, and round a dial.
func GroupNames() (names, ring []string) {
	for i := range Groups {
		names, ring = append(names, Groups[i].Name), append(ring, Groups[i].Ring)
	}
	return names, ring
}
