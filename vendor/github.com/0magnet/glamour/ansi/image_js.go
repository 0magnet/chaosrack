package ansi

import (
	"bufio"
	"errors"
	"image"
	"io"
)

// A browser build shows remote and SVG images as links. The HTTP client, the
// SVG renderer and its fonts would add 10 MB to it.

const svgFormat = "svg"

var (
	errRemoteImagesInBrowser = errors.New("glamour: remote images are not supported in browser builds")
	errSVGInBrowser          = errors.New("glamour: SVG images are not supported in browser builds")
)

func downloadImage(string) ([]byte, error) { return nil, errRemoteImagesInBrowser }

// SVG data fails to decode as any other unknown format does.
func isSVGURL(string) bool           { return false }
func isSVGData([]byte) bool          { return false }
func sniffHead(*bufio.Reader) []byte { return nil }

func readSVGConfig(io.Reader) (imageConfig, error) { return imageConfig{}, errSVGInBrowser }

func rasterizeSVGReader(io.Reader, int, int) (image.Image, error) { return nil, errSVGInBrowser }

func svgDisplaySize(int, int, RenderContext) (int, int) { return 0, 0 }
