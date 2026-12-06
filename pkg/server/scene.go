//go:build !js

package server

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// sceneFile is --scene: a scene the page plays, served at /scene.wasm.
var sceneFile string

// sceneURL is the page that plays --scene.
const sceneURL = "/?scene=/scene.wasm"

// mountScene serves --scene at /scene.wasm, read fresh each time, so a scene
// rebuilt while the page is open plays as it now is on the next load.
func mountScene(r *gin.Engine) {
	if sceneFile == "" {
		return
	}
	r.GET("/scene.wasm", func(c *gin.Context) {
		b, err := os.ReadFile(sceneFile) //nolint:gosec // the file the operator named with --scene
		if err != nil {
			c.String(http.StatusNotFound, err.Error())
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "application/wasm", b)
	})
}
