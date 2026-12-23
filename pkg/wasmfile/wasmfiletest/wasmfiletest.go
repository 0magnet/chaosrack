// Package wasmfiletest makes the smallest WebAssembly files that say of
// themselves what a Go build says, for tests of what reads them.
package wasmfiletest

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// Program is a file that the Go release compiled from main package path at
// commit ("" records none), and that needs the functions of module gojs.
func Program(release, path, commit string, functions ...string) []byte {
	imports := binary.AppendUvarint(nil, uint64(len(functions)))
	for _, f := range functions {
		imports = append(imports, named("gojs", f)...)
		imports = append(imports, 0, 0) // a function, of type 0
	}
	producers := append(text("producers"), 1)
	producers = append(append(producers, text("language")...), 1)
	producers = append(producers, named("Go", release)...)
	info := "path\t" + path + "\n"
	if commit != "" {
		info += fmt.Sprintf("build\tvcs.revision=%s\n", commit)
	}
	info = "\x30\x77\xaf\x0c\x92\x74\x08\x02\x41\xe1\xc1\x07\xe6\xd6\x18\xe6" + info +
		"\xf9\x32\x43\x31\x86\x18\x20\x72\x00\x82\x42\x10\x41\x16\xd8\xf2"
	return []byte(strings.Join([]string{"\x00asm\x01\x00\x00\x00",
		section(2, imports), section(11, []byte(info)), section(0, producers)}, ""))
}

func text(s string) []byte { return append(binary.AppendUvarint(nil, uint64(len(s))), s...) }

func named(a, b string) []byte { return append(text(a), text(b)...) }

func section(id byte, body []byte) string {
	return string(append([]byte{id}, text(string(body))...))
}
