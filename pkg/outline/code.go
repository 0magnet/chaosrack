package outline

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// A frozen outline as text, for a link and a saved preset: the harmonics that
// matter most, in ten bits a number, in letters a link takes as they are.
//
//	4-5-6.3AEB..
//
// Before the dot is which harmonics are the strongest, to be read. After it
// are how many numbers there are to a harmonic's place (2 for a flat curve, 3
// for one in space), the harmonic at the key's pitch in two letters, and for
// each harmonic kept how far on it is from the last and its cosine and sine
// parts on each axis.

// CodeHarmonicsMost is how many harmonics a frozen outline keeps, and
// CodeLettersMost how long that makes it.
const (
	CodeHarmonicsMost = 24
	CodeLettersMost   = 4 + 3 + CodeHarmonicsMost*(1+4*3) + 16
)

const (
	codeLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	codeWhole   = 511   // a part of the strongest, as a number
	codeShare   = 1e-6  // of the power, what a harmonic has to have to be kept
	codeNamed   = 0.1   // of the strongest's power, what it has to have to be named
	codeStep    = 63    // the letter for this many on, and more to come
	codeMost    = 16383 // the highest harmonic read back
)

// strengths is the power of each harmonic, all axes together.
func (c *Cycle) strengths() (each []float64, whole float64) {
	each = make([]float64, len(c.Harmonics))
	for k, h := range c.Harmonics {
		for _, x := range h {
			each[k] += real(x)*real(x) + imag(x)*imag(x)
		}
		whole += each[k]
	}
	return each, whole
}

// kept is the harmonics worth keeping, at most most of them, in order.
func (c *Cycle) kept(most int) []int {
	each, whole := c.strengths()
	var out []int
	for k, x := range each {
		if x > whole*codeShare {
			out = append(out, k)
		}
	}
	slices.SortStableFunc(out, func(a, b int) int {
		switch {
		case each[a] > each[b]:
			return -1
		case each[a] < each[b]:
			return 1
		}
		return 0
	})
	out = out[:min(most, len(out))]
	slices.Sort(out)
	return out
}

// Name is the strongest harmonics of c, at most four, such as 4-5-6.
func (c *Cycle) Name() string {
	each, _ := c.strengths()
	loudest := slices.Max(append(each, 0))
	var out []string
	for _, k := range c.kept(4) {
		if each[k] >= codeNamed*loudest {
			out = append(out, strconv.Itoa(k+1))
		}
	}
	return strings.Join(out, "-")
}

// Encode is c as text, empty for a curve that is only a point.
func (c *Cycle) Encode() string {
	keep := c.kept(CodeHarmonicsMost)
	if len(keep) == 0 {
		return ""
	}
	loud, axes := 0.0, 2
	for _, k := range keep {
		for _, x := range c.Harmonics[k] {
			loud = max(loud, math.Abs(real(x)), math.Abs(imag(x)))
		}
	}
	part := func(x float64) int { return int(math.Round(x / loud * codeWhole)) }
	for _, k := range keep {
		if z := c.Harmonics[k][2]; part(real(z)) != 0 || part(imag(z)) != 0 {
			axes = 3
		}
	}
	b := []byte(c.Name() + ".")
	b = strconv.AppendInt(b, int64(axes), 10)
	b = codePair(b, max(c.Note, 1))
	at := 0
	for _, k := range keep {
		for ; k+1-at >= codeStep; at += codeStep {
			b = append(b, codeLetters[codeStep])
		}
		b = append(b, codeLetters[k+1-at])
		at = k + 1
		for _, x := range c.Harmonics[k][:axes] {
			b = codePair(codePair(b, part(real(x))+codeWhole), part(imag(x))+codeWhole)
		}
	}
	return string(b)
}

// codeBetween is between two frozen outlines in one text, the one MORPH starts
// from and the one it goes to. Either may be empty.
const codeBetween = "~"

// CodeTextMost is how long the two are together.
const CodeTextMost = 2*CodeLettersMost + len(codeBetween)

// CodeSplit is the two frozen outlines that text s has.
func CodeSplit(s string) (from, to string) {
	from, to, _ = strings.Cut(s, codeBetween)
	return from, to
}

// CodeJoin is from and to as one text.
func CodeJoin(from, to string) string {
	if to == "" {
		return from
	}
	return from + codeBetween + to
}

func codePair(b []byte, x int) []byte { return append(b, codeLetters[x>>6&63], codeLetters[x&63]) }

// errCode is a frozen outline that does not read.
var errCode = errors.New("not a frozen outline")

// Decode is the outline s has, as Encode writes it.
func Decode(s string) (*Cycle, error) {
	_, code, _ := strings.Cut(s, ".")
	bad := func(why string) (*Cycle, error) { return nil, fmt.Errorf("%w: %s", errCode, why) }
	if len(code) < 3 || len(code) > 4*CodeLettersMost || code[0] != '2' && code[0] != '3' {
		return bad("its beginning is missing")
	}
	axes, x := int(code[0]-'0'), make([]int, len(code)-1)
	for i := range x {
		if x[i] = strings.IndexByte(codeLetters, code[i+1]); x[i] < 0 {
			return bad("a letter it cannot have")
		}
	}
	c := &Cycle{Note: x[0]<<6 | x[1]}
	at := 0
	for x = x[2:]; len(x) > 0; {
		for ; len(x) > 0 && x[0] == codeStep; x = x[1:] {
			at += codeStep
		}
		if len(x) < 1+4*axes || x[0] == 0 {
			return bad("it is cut short")
		}
		if at += x[0]; at > codeMost {
			return bad("a harmonic too high")
		}
		var h [3]complex128
		for a := range axes {
			p := x[1+4*a:]
			h[a] = complex(float64(p[0]<<6|p[1])-codeWhole, float64(p[2]<<6|p[3])-codeWhole) / codeWhole
		}
		c.Harmonics = append(c.Harmonics, make([][3]complex128, at-len(c.Harmonics))...)
		c.Harmonics[at-1] = h
		x = x[1+4*axes:]
	}
	if len(c.Harmonics) == 0 || c.Note < 1 || c.Note > 4*len(c.Harmonics) {
		return bad("it has no harmonics")
	}
	return c, nil
}

// lowestStrong is the lowest harmonic of c within share of the strongest's
// power.
func (c *Cycle) lowestStrong(share float64) int {
	each, _ := c.strengths()
	loudest := slices.Max(append(each, 0))
	for k, x := range each {
		if x >= share*loudest && x > 0 {
			return k + 1
		}
	}
	return 1
}
