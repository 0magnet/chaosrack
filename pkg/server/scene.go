//go:build !js

package server

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/shader"
)

// sceneFiles is --scene: the scenes the page plays, one served at
// /scene.wasm, several at /scene/1.wasm and on as a playlist.
var sceneFiles []string

// sceneEach, sceneCrossfade and sceneTransition are --each, --crossfade and
// --transition: how a playlist of several --scene plays.
var (
	sceneEach, sceneCrossfade float64
	sceneTransition           string
)

// sceneFlags adds --scene, --each, --crossfade and --transition to serve.
func sceneFlags(cmd *cobra.Command) {
	cmd.Flags().StringArrayVar(&sceneFiles, "scene", nil, "play this scene, a Go program compiled to wasm with pkg/scenekit, in the page at /?scene=/scene.wasm (docs/scenes.md); several play one after another as a playlist, each crossfading into the next")
	cmd.Flags().Float64Var(&sceneEach, "each", 0, "with several --scene, the seconds each plays, fades included (default: its loop, its length or its track)")
	cmd.Flags().Float64Var(&sceneCrossfade, "crossfade", scene.SetCrossfadeDefault, "with several --scene, the seconds each crossfades into the next over")
	cmd.Flags().StringVar(&sceneTransition, "transition", "", "with several --scene, how each gives way to the next: dissolve (the default), fade[:#rrggbb], zoom[:GROWTH], wipe[:DEGREES] or cut (docs/scenes.md)")
}

// sceneCheck refuses a --transition that is not one.
func sceneCheck() error {
	if sceneTransition == "" {
		return nil
	}
	if _, err := scene.TransitionParse(sceneTransition); err != nil {
		return fmt.Errorf("--transition: %w", err)
	}
	return nil
}

// sceneURL is the page that plays --scene, or its playlist.
func sceneURL() string {
	if len(sceneFiles) < 2 {
		return "/?scene=/scene.wasm"
	}
	urls := make([]string, len(sceneFiles))
	for i := range sceneFiles {
		urls[i] = "/scene/" + strconv.Itoa(i+1) + ".wasm"
	}
	q := url.Values{}
	if sceneEach > 0 {
		q.Set("each", strconv.FormatFloat(sceneEach, 'g', -1, 64))
	}
	if sceneCrossfade != scene.SetCrossfadeDefault {
		q.Set("crossfade", strconv.FormatFloat(sceneCrossfade, 'g', -1, 64))
	}
	if sceneTransition != "" {
		q.Set("transition", sceneTransition)
	}
	u := "/?scene=" + strings.Join(urls, ",")
	if len(q) > 0 {
		u += "&" + q.Encode()
	}
	return u
}

// mountScene serves --scene at /scene.wasm, and each of several at
// /scene/N.wasm, read fresh each time, so a scene rebuilt while the page is
// open plays as it now is on the next load.
func mountScene(r *gin.Engine) {
	if len(sceneFiles) == 0 {
		return
	}
	serve := func(c *gin.Context, file string) {
		b, err := os.ReadFile(file) //nolint:gosec // a file the operator named with --scene
		if err != nil {
			c.String(http.StatusNotFound, err.Error())
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "application/wasm", b)
	}
	r.GET("/scene.wasm", func(c *gin.Context) { serve(c, sceneFiles[0]) })
	r.GET("/scene/:file", func(c *gin.Context) {
		n, err := strconv.Atoi(strings.TrimSuffix(c.Param("file"), ".wasm"))
		if err != nil || n < 1 || n > len(sceneFiles) {
			c.String(http.StatusNotFound, "no such scene")
			return
		}
		serve(c, sceneFiles[n-1])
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
