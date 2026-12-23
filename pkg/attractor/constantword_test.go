package attractor

import (
	"regexp"
	"testing"

	"github.com/0magnet/chaosrack/manual"
)

// The words are found where the expressions they stand for find them, in
// every equation the rack has.
func TestConstantWordsMatchRegexp(t *testing.T) {
	names := []string{"a", "b", "e", "k", "x", "m0", "α", "μ", "beta", "σ", "x_n", "d", "S", "0.5", "a·"}
	for _, n := range greekNames {
		names = append(names, n)
	}
	lines := []string{"", "a", "aa a", "_a a_", "ba ab", "x′ = 1 − a·x² + y", "μx μ", "μ", "alphabeta alpha*beta", "éa a"}
	for _, be := range builtinEquations {
		lines = append(lines, be.eq[:]...)
	}
	for mode := range modeInfo {
		if e, ok := manual.Lookup("model." + mode); ok {
			lines = append(lines, printedEquations(e.Markdown)...)
		}
	}
	for _, name := range names {
		word := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
		printed := regexp.MustCompile(`(^|[^\pL\pN_])` + regexp.QuoteMeta(name) + `($|[^\pL\pN_])`)
		for _, l := range lines {
			if got, want := wordFind(l, name, 0) >= 0, word.MatchString(l); got != want {
				t.Errorf("wordFind(%q, %q) = %v, want %v", l, name, got, want)
			}
			if got, want := wordReplaceAll(l, name, "Ω"), word.ReplaceAllString(l, "Ω"); got != want {
				t.Errorf("wordReplaceAll(%q, %q) = %q, want %q", l, name, got, want)
			}
			if got, want := namePrinted(l, name), printed.MatchString(l); got != want {
				t.Errorf("namePrinted(%q, %q) = %v, want %v", l, name, got, want)
			}
		}
	}
}
