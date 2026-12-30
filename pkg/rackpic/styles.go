//go:build !js

package rackpic

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// The styles of the panel, and what becomes of each in its picture. The page can
// style a part in a way that collect.js does not know, and a front end without the
// page then draws it wrong with nothing to tell of it, as the degrees round a dial
// were drawn upright. So every style that can change how a part looks is on a list,
// styles.txt, and one that is not is a fault (StylesUnknownCall, uitool parity).

//go:embed styles.js
var stylesScript string

//go:embed styles.txt
var stylesText string

// Style is a line of styles.txt.
type Style struct {
	Kind  string `json:"kind"`  // "recorded", "placed", "unseen" or "left"
	Style string `json:"style"` // the property, * for any part of its name
	Where string `json:"where"` // the parts that it is so for, as a selector, or *
	Why   string `json:"why"`
}

// Styles are the lines of styles.txt.
func Styles() (out []Style, err error) {
	for n, line := range strings.Split(stylesText, "\n") {
		if strings.TrimSpace(line) == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "\t")
		why := ""
		if len(f) == 4 {
			why = f[3]
		}
		switch {
		case len(f) < 3 || len(f) > 4:
			return nil, fmt.Errorf("styles.txt:%d: %d fields, want kind, style, where and perhaps why", n+1, len(f))
		case f[0] == "left" && why == "":
			return nil, fmt.Errorf("styles.txt:%d: %s is left out with no reason", n+1, f[1])
		}
		for _, style := range strings.Fields(f[1]) {
			out = append(out, Style{f[0], style, f[2], why})
		}
	}
	return out, nil
}

// StylesUnknownCall is the expression, for a page with Script, that gives as a JSON
// list the styles of the panel's parts that are neither recorded nor on the list.
func StylesUnknownCall() (string, error) {
	styles, err := Styles()
	if err != nil {
		return "", err
	}
	table, err := json.Marshal(styles)
	if err != nil {
		return "", err
	}
	_, script, _ := strings.Cut(stylesScript, "(function")
	return "(function" + strings.TrimRight(script, " \n") + "(" + string(table) + ")", nil
}
