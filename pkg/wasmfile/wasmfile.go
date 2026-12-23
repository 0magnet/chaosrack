// Package wasmfile reads what a WebAssembly file says of itself (the Go that
// compiled it, its program and its commit) and finds the wasm_exec.js that
// runs it, for serving a page the user compiled (chaosrack serve --wasm).
package wasmfile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
)

// A Build is what a Go js/wasm file says of itself.
type Build struct {
	// Go is the toolchain's release, as go1.27.3, less any experiments.
	Go string
	// Program is the main package's import path.
	Program string
	// Commit is the commit it was built from, or "" where none is recorded.
	Commit string
	// Dirty is whether the checkout had uncommitted changes.
	Dirty bool
	// Imports are the functions it needs from wasm_exec.js.
	Imports []Import
}

// An Import is one function the file takes from its host.
type Import struct{ Module, Name string }

// Read is the build in b, or an error that says why b is no Go js/wasm
// program.
func Read(b []byte) (Build, error) {
	var out Build
	if len(b) < 8 || string(b[:4]) != "\x00asm" {
		return out, errors.New("not a WebAssembly file")
	}
	for r := (reader{b: b[8:]}); len(r.b) > 0; {
		id, body := r.byte(), r.bytes()
		if r.short {
			return out, errors.New("the WebAssembly file is cut short")
		}
		s := reader{b: body}
		switch {
		case id == 2:
			out.Imports = s.imports()
		case id == 0 && string(s.bytes()) == "producers":
			out.Go = goRelease(s.producer("language", "Go"))
		}
	}
	js := false
	for _, i := range out.Imports {
		js = js || i.Module == "gojs"
	}
	if out.Go == "" {
		return out, errors.New("not built by the Go toolchain (TinyGo builds are not taken here)")
	}
	if !js {
		return out, errors.New("not built for the browser: set GOOS=js GOARCH=wasm")
	}
	out.modinfo(b)
	return out, nil
}

// The markers cmd/go puts around a program's module information
// (cmd/go/internal/modload/build.go).
const (
	modinfoStart = "\x30\x77\xaf\x0c\x92\x74\x08\x02\x41\xe1\xc1\x07\xe6\xd6\x18\xe6"
	modinfoEnd   = "\xf9\x32\x43\x31\x86\x18\x20\x72\x00\x82\x42\x10\x41\x16\xd8\xf2"
)

// modinfo fills in the program and commit, where b records them.
func (o *Build) modinfo(b []byte) {
	_, rest, ok := bytes.Cut(b, []byte(modinfoStart))
	if !ok {
		return
	}
	text, _, ok := bytes.Cut(rest, []byte(modinfoEnd))
	if !ok {
		return
	}
	info, err := debug.ParseBuildInfo(string(text))
	if err != nil {
		return
	}
	o.Program = info.Path
	o.Commit = Commit(info)
	for _, s := range info.Settings {
		if s.Key == "vcs.modified" {
			o.Dirty = s.Value == "true"
		}
	}
}

// Commit is the commit a build was made from: the checkout's, for a build in
// one, or the one in the module's pseudo-version, for go install. Empty where
// neither is recorded.
func Commit(info *debug.BuildInfo) string {
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return s.Value
		}
	}
	return PseudoCommit(info.Main.Version)
}

// PseudoCommit is the commit a pseudo-version names, v0.0.0-20261111125654-d4e28b5a5fa8.
func PseudoCommit(version string) string {
	i := strings.LastIndex(version, "-")
	if i < 0 {
		return ""
	}
	c := strings.TrimSuffix(version[i+1:], "+dirty")
	if len(c) != 12 || strings.Trim(c, "0123456789abcdef") != "" {
		return ""
	}
	return c
}

// CommitsDiffer reports whether a and b are known and name different
// commits; either may be shortened.
func CommitsDiffer(a, b string) bool {
	n := min(len(a), len(b))
	return n > 0 && a[:n] != b[:n]
}

// goRelease is a toolchain's version less its experiments and build notes,
// go1.27.3 of go1.27.3-X:nodwarf5.
func goRelease(v string) string {
	if f := strings.Fields(v); len(f) > 0 {
		v = f[0]
	}
	v, _, _ = strings.Cut(v, "-")
	return v
}

// Missing are the functions b needs that the wasm_exec.js in shim does not
// define. With any missing the browser refuses to start the program.
func (o Build) Missing(shim []byte) []string {
	var out []string
	for _, i := range o.Imports {
		if !bytes.Contains(shim, []byte(`"`+i.Name+`"`)) || !bytes.Contains(shim, []byte(i.Module)) {
			out = append(out, i.Module+" "+i.Name)
		}
	}
	return out
}

// reader reads a WebAssembly file's encoding. A read past the end gives
// nothing and sets short.
type reader struct {
	b     []byte
	short bool
}

func (r *reader) byte() byte {
	if len(r.b) == 0 {
		r.short = true
		return 0
	}
	c := r.b[0]
	r.b = r.b[1:]
	return c
}

func (r *reader) uint() uint64 {
	v, n := binary.Uvarint(r.b)
	if n <= 0 {
		r.b, r.short = nil, true
		return 0
	}
	r.b = r.b[n:]
	return v
}

// bytes is a length and that many bytes.
func (r *reader) bytes() []byte {
	n := r.uint()
	if n > uint64(len(r.b)) {
		r.b, r.short = nil, true
		return nil
	}
	v := r.b[:n]
	r.b = r.b[n:]
	return v
}

// imports are the functions of an import section. It stops at an import of
// another kind, which Go's linker does not write.
func (r *reader) imports() []Import {
	var out []Import
	for n := r.uint(); n > 0 && !r.short; n-- {
		i := Import{Module: string(r.bytes()), Name: string(r.bytes())}
		if kind := r.byte(); kind != 0 {
			break
		}
		r.uint() // its type
		out = append(out, i)
	}
	return out
}

// producer is the version of name under field in a producers section, "" when
// it is not there.
func (r *reader) producer(field, name string) string {
	for n := r.uint(); n > 0 && !r.short; n-- {
		f := string(r.bytes())
		for m := r.uint(); m > 0 && !r.short; m-- {
			k, v := string(r.bytes()), string(r.bytes())
			if f == field && k == name {
				return v
			}
		}
	}
	return ""
}

// String is the build in a few words, for a log.
func (o Build) String() string {
	c := "commit unknown"
	if o.Commit != "" {
		c = fmt.Sprintf("commit %.12s", o.Commit)
	}
	if o.Dirty {
		c += " with changes"
	}
	return o.Go + ", " + c
}
