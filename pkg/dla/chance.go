package dla

import "math"

// Every number here is made of sums, products, quotients and roots alone, which are
// the same on every machine, and products that go into a sum are rounded first,
// which float64() asks for. One cluster is so the same on the page and natively,
// though the smallest difference would have it grow otherwise.

// chance is a run of numbers that look like chance and are the same each time.
type chance uint64

func (c *chance) next() uint64 { // Vigna's splitmix64
	*c += 0x9e3779b97f4a7c15
	z := uint64(*c)
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// part is one from 0 up to 1.
func (c *chance) part() float64 { return float64(c.next()>>11) / (1 << 53) }

// vector is a place or a way, its third part 0 in the plane.
type vector [3]float64

func (v vector) dot(w vector) float64 {
	return float64(v[0]*w[0]) + float64(v[1]*w[1]) + float64(v[2]*w[2])
}

func (v vector) long() float64 { return math.Sqrt(v.dot(v)) }

func (v vector) moved(w vector, k float64) vector {
	return vector{v[0] + float64(k*w[0]), v[1] + float64(k*w[1]), v[2] + float64(k*w[2])}
}

func (v vector) times(k float64) vector { return vector{k * v[0], k * v[1], k * v[2]} }

// way is one of all ways, 1 long, none likelier than another.
func (c *chance) way(space bool) vector {
	for {
		v := vector{2*c.part() - 1, 2*c.part() - 1}
		if space {
			v[2] = 2*c.part() - 1
		}
		if d := v.dot(v); d <= 1 && d > 1e-6 {
			return v.times(1 / math.Sqrt(d))
		}
	}
}

// wayBlown is one where those along the wind are likelier, by e to the power of how
// far along it they go, wind being 1 long at most.
func (c *chance) wayBlown(space bool, wind vector) vector {
	most := wind.long()
	for {
		v := c.way(space)
		if most == 0 || c.part() < power(v.dot(wind)-most) {
			return v
		}
	}
}

// power is e to the x, for an x from -2 to 0.
func power(x float64) float64 {
	sum := 1.0
	for i := 14; i > 0; i-- {
		sum = 1 + float64(sum*x)/float64(i)
	}
	return sum
}
