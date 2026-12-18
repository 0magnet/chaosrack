//go:build js && wasm && !canvasonly

package attractor

import (
	"os"
	"testing"
)

// TestMain registers what Run registers before the panel is built.
func TestMain(m *testing.M) {
	shaderModelRegister()
	ruttModelRegister()
	os.Exit(m.Run())
}
