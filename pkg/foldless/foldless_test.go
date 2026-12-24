package foldless

import (
	"math"
	"math/big"
	"testing"
)

// polynomial is one in x, y and z with whole numbers in front, by the powers.
type polynomial map[[3]int]*big.Int

func whole(n int64) polynomial { return polynomial{{}: big.NewInt(n)} }

func (a polynomial) plus(b polynomial, times int64) polynomial {
	out := polynomial{}
	for _, part := range []struct {
		p polynomial
		k int64
	}{{a, 1}, {b, times}} {
		for powers, c := range part.p {
			if out[powers] == nil {
				out[powers] = new(big.Int)
			}
			out[powers].Add(out[powers], new(big.Int).Mul(c, big.NewInt(part.k)))
			if out[powers].Sign() == 0 {
				delete(out, powers)
			}
		}
	}
	return out
}

func product(factors ...polynomial) polynomial {
	out := whole(1)
	for _, f := range factors {
		next := polynomial{}
		for p, c := range out {
			for q, d := range f {
				one := polynomial{{p[0] + q[0], p[1] + q[1], p[2] + q[2]}: new(big.Int).Mul(c, d)}
				next = next.plus(one, 1)
			}
		}
		out = next
	}
	return out
}

func (a polynomial) slope(axis int) polynomial {
	out := polynomial{}
	for p, c := range a {
		if p[axis] > 0 {
			q := p
			q[axis]--
			out[q] = new(big.Int).Mul(c, big.NewInt(int64(p[axis])))
		}
	}
	return out
}

func (a polynomial) at(p [3]*big.Rat) *big.Rat {
	sum := new(big.Rat)
	for powers, c := range a {
		term := new(big.Rat).SetInt(c)
		for axis, n := range powers {
			for range n {
				term.Mul(term, p[axis])
			}
		}
		sum.Add(sum, term)
	}
	return sum
}

// mapExact is the map as the Isabelle proof writes it.
func mapExact() [3]polynomial {
	x, y, z := polynomial{{1}: big.NewInt(1)}, polynomial{{0, 1}: big.NewInt(1)}, polynomial{{0, 0, 1}: big.NewInt(1)}
	u := whole(1).plus(product(x, y), 1)
	v := whole(4).plus(product(x, y), 3)
	return [3]polynomial{
		product(u, u, u, z).plus(product(y, y, u, v), 1),
		y.plus(product(x, u, u, z), 3).plus(product(x, y, y, v), 3),
		whole(0).plus(x, 2).plus(product(x, x, y), -3).plus(product(x, x, x, z), -1),
	}
}

// The determinant of the partial derivatives, multiplied out in whole numbers,
// is -2 and nothing else: no x, y or z is left in it.
func TestDeterminantIsMinusTwo(t *testing.T) {
	var d [3][3]polynomial
	for r, f := range mapExact() {
		for axis := range 3 {
			d[r][axis] = f.slope(axis)
		}
	}
	sum := polynomial{}
	for a := range 3 {
		b, c := (a+1)%3, (a+2)%3
		sum = sum.plus(product(d[0][a], d[1][b], d[2][c]), 1)
		sum = sum.plus(product(d[0][a], d[1][c], d[2][b]), -1)
	}
	if len(sum) != 1 || sum[[3]int{}] == nil || sum[[3]int{}].Int64() != -2 {
		t.Errorf("the determinant is %v", sum)
	}
}

// Three different points land on one place, in exact fractions.
func TestThreePointsLandTogether(t *testing.T) {
	exact := func(p Point) (out [3]*big.Rat) {
		for i, v := range p {
			out[i] = new(big.Rat).SetFloat64(v) // quarters and halves are exact
		}
		return out
	}
	want := exact(Meeting)
	for i, p := range Together {
		for r, f := range mapExact() {
			if got := f.at(exact(p)); got.Cmp(want[r]) != 0 {
				t.Errorf("part %d of %v is %v, want %v", r, p, got, want[r])
			}
		}
		if MapAt(p) != Meeting {
			t.Errorf("MapAt(%v) = %v", p, MapAt(p))
		}
		if i > 0 && p == Together[i-1] {
			t.Error("two of the points are one")
		}
	}
}

// What is drawn is that map, and its slopes are its own.
func TestMapAtIsTheExactMap(t *testing.T) {
	for i := range 200 {
		p := Point{1.2 * math.Sin(float64(i)), 2 * math.Sin(1.7*float64(i)), 7 * math.Cos(2.3*float64(i))}
		var at [3]*big.Rat
		for k := range p {
			at[k] = new(big.Rat).SetFloat64(p[k])
		}
		got, slopes := MapAt(p), Slopes(p)
		for r, f := range mapExact() {
			if want, _ := f.at(at).Float64(); math.Abs(want-got[r]) > 1e-9*(1+math.Abs(want)) {
				t.Fatalf("part %d at %v is %v, want %v", r, p, got[r], want)
			}
			for axis := range 3 {
				want, _ := f.slope(axis).at(at).Float64()
				if math.Abs(want-slopes[r][axis]) > 1e-9*(1+math.Abs(want)) {
					t.Fatalf("slope %d of part %d at %v is %v, want %v", axis, r, p, slopes[r][axis], want)
				}
			}
		}
	}
}
