// Package framegl draws a model's frame (pkg/sceneframe) with WebGL 2: its
// lines and models with pkg/linedraw's shaders, and the passes past them
// that the Gio window draws (glow, persist, backdrop, tint, water and the
// phosphor tube). The canvas-only rack (pkg/canvasrack) draws its panel and
// its model with it, and the standalone scene player (pkg/sceneplayer) its
// model alone. It uses no syscall/js: a front end gives it GL.
package framegl
