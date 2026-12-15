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
// served at /shader/ under its own name, read fresh each time. A folder,
// a Synesthesia scene's, is served whole under its name.
var shaderFile string

// shaderFolder reports whether --shader names a folder.
func shaderFolder() bool {
	fi, err := os.Stat(shaderFile)
	return err == nil && fi.IsDir()
}

// shaderURL is the page that plays --shader.
func shaderURL() string {
	u := "/?shader=/shader/" + url.PathEscape(filepath.Base(shaderFile))
	if shaderFolder() {
		u += "/main.glsl"
	}
	return u
}

// mountShader serves --shader at /shader/NAME, and the ISF vertex shader
// beside it at /shader/NAME.vs; a folder's files at /shader/NAME/FILE.
func mountShader(r *gin.Engine) {
	if shaderFile == "" {
		return
	}
	r.GET("/shader/*rest", func(c *gin.Context) {
		rest := strings.TrimPrefix(c.Param("rest"), "/")
		file := shaderFile
		switch {
		case shaderFolder():
			inside := strings.TrimPrefix(rest, filepath.Base(shaderFile)+"/")
			clean := filepath.Clean("/" + inside)
			if inside == rest || clean == "/" {
				c.String(http.StatusNotFound, "not in the scene's folder")
				return
			}
			file = filepath.Join(shaderFile, clean)
		case strings.HasSuffix(rest, ".vs"):
			file = shader.VertexName(shaderFile)
		}
		b, err := os.ReadFile(file) //nolint:gosec // the file or folder the operator named with --shader, or its .vs
		if err != nil {
			c.String(http.StatusNotFound, err.Error())
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "text/plain; charset=utf-8", b)
	})
}
