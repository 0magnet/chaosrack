package attractor

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// The constants' names are looked for in the equations by hand and not with
// regexp: the boot asks some hundreds of times, and compiling an expression
// for each was over half a second of it.

// wordByte is whether c is of a word as regexp's \b counts it.
func wordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

// wordBoundary is regexp's \b in s at i.
func wordBoundary(s string, i int) bool {
	return (i > 0 && wordByte(s[i-1])) != (i < len(s) && wordByte(s[i]))
}

// wordFind is where word stands in s between two \b, from i on, or -1.
func wordFind(s, word string, i int) int {
	for word != "" && i <= len(s) {
		j := strings.Index(s[i:], word)
		if j < 0 {
			return -1
		}
		i += j
		if wordBoundary(s, i) && wordBoundary(s, i+len(word)) {
			return i
		}
		i++
	}
	return -1
}

// wordReplaceAll puts with for every word in s.
func wordReplaceAll(s, word, with string) string {
	i := wordFind(s, word, 0)
	if i < 0 {
		return s
	}
	var b strings.Builder
	at := 0
	for ; i >= 0; i = wordFind(s, word, at) {
		b.WriteString(s[at:i])
		b.WriteString(with)
		at = i + len(word)
	}
	b.WriteString(s[at:])
	return b.String()
}

// nameRune is whether r is of a name as the printed equations write them.
func nameRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

// namePrinted is whether name stands in s with no letter, number or
// underscore against either end.
func namePrinted(s, name string) bool {
	for i := 0; name != ""; i++ {
		j := strings.Index(s[i:], name)
		if j < 0 {
			return false
		}
		i += j
		end := i + len(name)
		before, _ := utf8.DecodeLastRuneInString(s[:i])
		after, _ := utf8.DecodeRuneInString(s[end:])
		if (i == 0 || !nameRune(before)) && (end == len(s) || !nameRune(after)) {
			return true
		}
	}
	return false
}
