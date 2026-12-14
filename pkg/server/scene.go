//go:build !js

package server

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/shader"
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

// shaderFile is --shader: a shader the page's Shader model starts on,
// served at /shader/ under its own name, read fresh each time.
var shaderFile string

// shaderURL is the page that plays --shader.
func shaderURL() string { return "/?shader=/shader/" + url.PathEscape(filepath.Base(shaderFile)) }

// mountShader serves --shader at /shader/NAME, and the ISF vertex shader
// beside it at /shader/NAME.vs.
func mountShader(r *gin.Engine) {
	if shaderFile == "" {
		return
	}
	r.GET("/shader/:name", func(c *gin.Context) {
		file := shaderFile
		if strings.HasSuffix(c.Param("name"), ".vs") {
			file = shader.VertexName(shaderFile)
		}
		b, err := os.ReadFile(file) //nolint:gosec // the file the operator named with --shader, or its .vs
		if err != nil {
			c.String(http.StatusNotFound, err.Error())
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "text/plain; charset=utf-8", b)
	})
}
