// Package foldless is the map of space that refutes the Jacobian conjecture: a
// polynomial map that makes every little box exactly twice its volume and crushes
// none flat, and still sends different points to one place.
//
// L. Alpöge announced it on 19 July 2026. It is checked in Isabelle by A.
// Freitas Ramos, D. Barros Hulak and R. de Queiroz,
// https://isa-afp.org/entries/Jacobian_Counterexample.html, whose way of
// writing it is the one used here.
package foldless

import "github.com/0magnet/chaosrack/pkg/beampath"

// Point is a place in space.
type Point = beampath.Point

// MapAt is where the map sends p.
func MapAt(p Point) Point {
	x, y, z := p[0], p[1], p[2]
	u, v := 1+x*y, 4+3*x*y
	return Point{
		u*u*u*z + y*y*u*v,
		y + 3*x*u*u*z + 3*x*y*y*v,
		2*x - 3*x*x*y - x*x*x*z,
	}
}

// Slopes are the map's partial derivatives at p, a row for each part of it. The
// determinant is -2 everywhere.
func Slopes(p Point) [3]Point {
	x, y, z := p[0], p[1], p[2]
	u, v := 1+x*y, 4+3*x*y
	return [3]Point{
		{3*y*u*u*z + y*y*y*(v+3*u), 3*x*u*u*z + 2*y*u*v + x*y*y*(v+3*u), u * u * u},
		{3*u*u*z + 6*x*y*u*z + 3*y*y*v + 9*x*y*y*y, 1 + 6*x*x*u*z + 6*x*y*v + 9*x*x*y*y, 3 * x * u * u},
		{2 - 6*x*y - 3*x*x*z, -3 * x * x, -x * x * x},
	}
}

// Meeting is where the three points of Together all land.
var Meeting = Point{-0.25, 0, 0}

// Together are the three points the announcement gives, which land on Meeting.
var Together = [3]Point{{0, 0, -0.25}, {1, -1.5, 6.5}, {-1, 1.5, 6.5}}

// Determinant is that of three rows.
func Determinant(m [3]Point) float64 {
	return m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
		m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
		m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
}
