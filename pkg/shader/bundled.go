package shader

import (
	"embed"
	"fmt"
)

//go:embed bundled/*.fs
var bundledFiles embed.FS

// BundledNames are the shaders the rack carries, in the order its picker
// lists them. Each is chaosrack's own, under the MIT license.
var BundledNames = []string{"plasma", "tunnel", "scope", "kaleido"}

// BundledSource is a carried shader's text.
func BundledSource(name string) ([]byte, error) {
	b, err := bundledFiles.ReadFile("bundled/" + name + ".fs")
	if err != nil {
		return nil, fmt.Errorf("no shader %q is carried: %w", name, err)
	}
	return b, nil
}

// Bundled is a carried shader, parsed.
func Bundled(name string) (*Program, error) {
	b, err := BundledSource(name)
	if err != nil {
		return nil, err
	}
	return Parse(name+".fs", b)
}
