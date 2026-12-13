package shader

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// CompileError is a pass that did not compile, its log in the file's lines.
type CompileError struct {
	Pass string
	Log  string
}

func (e *CompileError) Error() string {
	return fmt.Sprintf("%s does not compile:\n%s", e.Pass, e.Log)
}

// logPlace is where a compiler's log line points: "ERROR: 2:14:" as ANGLE
// and glslang write it, or "2:14(7):" as Mesa does.
var logPlace = regexp.MustCompile(`(?m)^((?:ERROR|WARNING): )?(\d+):(\d+)(\(\d+\))?:`)

// ErrorLines is log with each place written as the file and line it is
// in, from the pass's Sources.
func (p *Pass) ErrorLines(log string) string {
	log = strings.TrimRight(strings.ReplaceAll(log, "\x00", ""), "\n ")
	return logPlace.ReplaceAllStringFunc(log, func(m string) string {
		s := logPlace.FindStringSubmatch(m)
		src, _ := strconv.Atoi(s[2]) //nolint:errcheck // digits, by the pattern
		name, ok := p.Sources[src]
		if !ok {
			return m
		}
		return fmt.Sprintf("%s%s line %s:", s[1], name, s[3])
	})
}
