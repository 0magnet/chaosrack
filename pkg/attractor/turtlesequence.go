package attractor

import (
	"math/big"
	"math/bits"
	"sync"
)

// The Turtle's sequences that pisano has not got. None of them ever repeats, so
// what is walked is a stretch of it, CAP terms or as many as the modulus has by
// default.

// turtleReading is how the terms of a sequence are read.
type turtleReading int

const (
	// turtleReadsParity turns left at an odd term and right at an even one, and
	// steps. A zero does neither.
	turtleReadsParity turtleReading = iota
	// turtleReadsApart turns left at a 1 without a step, and steps at a 0
	// without a turn.
	turtleReadsApart
	// turtleReadsKeys reads the MIDI numbers of the keys struck, as they are
	// struck, by their parity. A note always steps.
	turtleReadsKeys
)

// foldTerm is which way crease n of a strip of paper goes that was folded in
// half over and over, always the same way, and then opened: 1 left, 2 right
// (OEIS A014577). Of n+1 with its factors of 2 taken out it says whether 1 or 3
// is left when it is divided by 4.
func foldTerm(n int) int {
	n++
	n >>= bits.TrailingZeros(uint(n)) //nolint:gosec // from 1 up
	return 1 + n>>1&1
}

// thueTerm is the Thue-Morse sequence, whether n has an odd number of ones in
// binary (OEIS A010060).
func thueTerm(n int) int { return bits.OnesCount(uint(n)) & 1 } //nolint:gosec // from 0 up

// turtleCapMost is the most terms the CAP knob can ask for.
const turtleCapMost = 20000

var turtlePi struct {
	sync.Mutex
	digits string
}

// piTerm is the digit n of pi, the 3 being 0.
func piTerm(n int) int {
	turtlePi.Lock()
	defer turtlePi.Unlock()
	if n >= len(turtlePi.digits) {
		count := max(1024, 2*n)
		if n < turtleCapMost {
			count = min(count, turtleCapMost)
		}
		turtlePi.digits = piDigits(count)
	}
	return int(turtlePi.digits[n] - '0')
}

// piDigits are the first count digits of pi, by J. Machin's sum:
// 4(4 arccot 5 - arccot 239).
func piDigits(count int) string {
	const spare = 10
	one := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(count+spare)), nil)
	arccot := func(x int64) *big.Int {
		sum, power, term := new(big.Int), new(big.Int).Div(one, big.NewInt(x)), new(big.Int)
		square := big.NewInt(x * x)
		for n := int64(1); power.Sign() != 0; n += 2 {
			term.Div(power, big.NewInt(n))
			if n&2 == 0 {
				sum.Add(sum, term)
			} else {
				sum.Sub(sum, term)
			}
			power.Div(power, square)
		}
		return sum
	}
	pi := new(big.Int).Mul(arccot(5), big.NewInt(4))
	pi.Sub(pi, arccot(239)).Mul(pi, big.NewInt(4))
	return pi.String()[:count]
}
