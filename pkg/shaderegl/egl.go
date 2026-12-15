//go:build linux && !android && cgo && gio

package shaderegl

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>
#include <stdint.h>
#include <EGL/egl.h>
#include <EGL/eglext.h>
#include <GLES3/gl3.h>

#ifndef EGL_PLATFORM_SURFACELESS_MESA
#define EGL_PLATFORM_SURFACELESS_MESA 0x31DD
#endif

// libEGL is opened at run time, as Gio opens it, so a machine without it
// still starts the program and only drawing a shader fails.
static void *(*rack_getProc)(const char *);
static EGLDisplay rack_dpy = EGL_NO_DISPLAY;
static EGLContext rack_ctx = EGL_NO_CONTEXT;

#define P(ret, name, args) static ret (*p_##name) args;
P(EGLDisplay, eglGetDisplay, (EGLNativeDisplayType))
P(EGLDisplay, eglGetPlatformDisplayEXT, (EGLenum, void *, const EGLint *))
P(EGLBoolean, eglInitialize, (EGLDisplay, EGLint *, EGLint *))
P(EGLBoolean, eglBindAPI, (EGLenum))
P(EGLBoolean, eglChooseConfig, (EGLDisplay, const EGLint *, EGLConfig *, EGLint, EGLint *))
P(EGLContext, eglCreateContext, (EGLDisplay, EGLConfig, EGLContext, const EGLint *))
P(EGLBoolean, eglMakeCurrent, (EGLDisplay, EGLSurface, EGLSurface, EGLContext))
P(EGLBoolean, eglDestroyContext, (EGLDisplay, EGLContext))
P(EGLBoolean, eglTerminate, (EGLDisplay))
P(GLuint, glCreateShader, (GLenum))
P(void, glShaderSource, (GLuint, GLsizei, const GLchar *const *, const GLint *))
P(void, glCompileShader, (GLuint))
P(void, glGetShaderiv, (GLuint, GLenum, GLint *))
P(void, glGetShaderInfoLog, (GLuint, GLsizei, GLsizei *, GLchar *))
P(void, glDeleteShader, (GLuint))
P(GLuint, glCreateProgram, (void))
P(void, glAttachShader, (GLuint, GLuint))
P(void, glLinkProgram, (GLuint))
P(void, glGetProgramiv, (GLuint, GLenum, GLint *))
P(void, glGetProgramInfoLog, (GLuint, GLsizei, GLsizei *, GLchar *))
P(void, glDeleteProgram, (GLuint))
P(void, glUseProgram, (GLuint))
P(GLint, glGetUniformLocation, (GLuint, const GLchar *))
P(void, glUniform1f, (GLint, GLfloat))
P(void, glUniform1i, (GLint, GLint))
P(void, glUniform2f, (GLint, GLfloat, GLfloat))
P(void, glUniform3f, (GLint, GLfloat, GLfloat, GLfloat))
P(void, glUniform4f, (GLint, GLfloat, GLfloat, GLfloat, GLfloat))
P(void, glGenTextures, (GLsizei, GLuint *))
P(void, glDeleteTextures, (GLsizei, const GLuint *))
P(void, glActiveTexture, (GLenum))
P(void, glBindTexture, (GLenum, GLuint))
P(void, glTexImage2D, (GLenum, GLint, GLint, GLsizei, GLsizei, GLint, GLenum, GLenum, const void *))
P(void, glTexParameteri, (GLenum, GLenum, GLint))
P(void, glPixelStorei, (GLenum, GLint))
P(void, glGenFramebuffers, (GLsizei, GLuint *))
P(void, glDeleteFramebuffers, (GLsizei, const GLuint *))
P(void, glBindFramebuffer, (GLenum, GLuint))
P(void, glFramebufferTexture2D, (GLenum, GLenum, GLenum, GLuint, GLint))
P(GLenum, glCheckFramebufferStatus, (GLenum))
P(void, glViewport, (GLint, GLint, GLsizei, GLsizei))
P(void, glClearColor, (GLfloat, GLfloat, GLfloat, GLfloat))
P(void, glClear, (GLbitfield))
P(void, glGenVertexArrays, (GLsizei, GLuint *))
P(void, glBindVertexArray, (GLuint))
P(void, glDrawArrays, (GLenum, GLint, GLsizei))
P(void, glReadPixels, (GLint, GLint, GLsizei, GLsizei, GLenum, GLenum, void *))
P(void, glFinish, (void))
#undef P

#define L(name) p_##name = (void *)rack_getProc(#name); if (!p_##name) return #name;

// rack_start opens EGL and makes a GL ES 3 context current on this thread
// with no surface, or names what failed.
static const char *rack_start(void) {
	void *lib = dlopen("libEGL.so.1", RTLD_NOW | RTLD_LOCAL);
	if (!lib) lib = dlopen("libEGL.so", RTLD_NOW | RTLD_LOCAL);
	if (!lib) return "libEGL.so.1 is not installed";
	rack_getProc = dlsym(lib, "eglGetProcAddress");
	if (!rack_getProc) return "eglGetProcAddress";
	L(eglGetDisplay) L(eglInitialize) L(eglBindAPI) L(eglChooseConfig)
	L(eglCreateContext) L(eglMakeCurrent) L(eglDestroyContext) L(eglTerminate)
	p_eglGetPlatformDisplayEXT = (void *)rack_getProc("eglGetPlatformDisplayEXT");
	if (p_eglGetPlatformDisplayEXT)
		rack_dpy = p_eglGetPlatformDisplayEXT(EGL_PLATFORM_SURFACELESS_MESA, EGL_DEFAULT_DISPLAY, NULL);
	if (rack_dpy == EGL_NO_DISPLAY) rack_dpy = p_eglGetDisplay(EGL_DEFAULT_DISPLAY);
	if (rack_dpy == EGL_NO_DISPLAY) return "no EGL display";
	if (!p_eglInitialize(rack_dpy, NULL, NULL)) return "eglInitialize failed";
	if (!p_eglBindAPI(EGL_OPENGL_ES_API)) return "eglBindAPI failed";
	EGLint want[] = {EGL_RENDERABLE_TYPE, EGL_OPENGL_ES3_BIT, EGL_SURFACE_TYPE, 0, EGL_NONE};
	EGLConfig cfg; EGLint n = 0;
	if (!p_eglChooseConfig(rack_dpy, want, &cfg, 1, &n) || n < 1) {
		want[3] = EGL_PBUFFER_BIT;
		if (!p_eglChooseConfig(rack_dpy, want, &cfg, 1, &n) || n < 1) return "no GL ES 3 config";
	}
	EGLint attrs[] = {EGL_CONTEXT_MAJOR_VERSION, 3, EGL_NONE};
	rack_ctx = p_eglCreateContext(rack_dpy, cfg, EGL_NO_CONTEXT, attrs);
	if (rack_ctx == EGL_NO_CONTEXT) return "no GL ES 3 context";
	if (!p_eglMakeCurrent(rack_dpy, EGL_NO_SURFACE, EGL_NO_SURFACE, rack_ctx)) return "a context with no surface cannot be made current";
	L(glCreateShader) L(glShaderSource) L(glCompileShader) L(glGetShaderiv) L(glGetShaderInfoLog)
	L(glDeleteShader) L(glCreateProgram) L(glAttachShader) L(glLinkProgram) L(glGetProgramiv)
	L(glGetProgramInfoLog) L(glDeleteProgram) L(glUseProgram) L(glGetUniformLocation)
	L(glUniform1f) L(glUniform1i) L(glUniform2f) L(glUniform3f) L(glUniform4f)
	L(glGenTextures) L(glDeleteTextures) L(glActiveTexture) L(glBindTexture) L(glTexImage2D)
	L(glTexParameteri) L(glPixelStorei) L(glGenFramebuffers) L(glDeleteFramebuffers)
	L(glBindFramebuffer) L(glFramebufferTexture2D) L(glCheckFramebufferStatus) L(glViewport)
	L(glClearColor) L(glClear) L(glGenVertexArrays) L(glBindVertexArray) L(glDrawArrays)
	L(glReadPixels) L(glFinish)
	return NULL;
}

static void rack_stop(void) {
	if (rack_dpy == EGL_NO_DISPLAY) return;
	p_eglMakeCurrent(rack_dpy, EGL_NO_SURFACE, EGL_NO_SURFACE, EGL_NO_CONTEXT);
	if (rack_ctx != EGL_NO_CONTEXT) p_eglDestroyContext(rack_dpy, rack_ctx);
	p_eglTerminate(rack_dpy);
	rack_dpy = EGL_NO_DISPLAY;
	rack_ctx = EGL_NO_CONTEXT;
}

// rack_compile gives the program, or 0 with the log in buf.
static GLuint rack_shader(GLenum kind, const char *src, char *buf, int n) {
	GLuint s = p_glCreateShader(kind);
	p_glShaderSource(s, 1, &src, NULL);
	p_glCompileShader(s);
	GLint ok = 0;
	p_glGetShaderiv(s, GL_COMPILE_STATUS, &ok);
	if (!ok) { p_glGetShaderInfoLog(s, n, NULL, buf); p_glDeleteShader(s); return 0; }
	return s;
}

static GLuint rack_program(const char *vs, const char *fs, char *buf, int n) {
	GLuint v = rack_shader(GL_VERTEX_SHADER, vs, buf, n);
	if (!v) return 0;
	GLuint f = rack_shader(GL_FRAGMENT_SHADER, fs, buf, n);
	if (!f) { p_glDeleteShader(v); return 0; }
	GLuint p = p_glCreateProgram();
	p_glAttachShader(p, v);
	p_glAttachShader(p, f);
	p_glLinkProgram(p);
	p_glDeleteShader(v);
	p_glDeleteShader(f);
	GLint ok = 0;
	p_glGetProgramiv(p, GL_LINK_STATUS, &ok);
	if (!ok) { p_glGetProgramInfoLog(p, n, NULL, buf); p_glDeleteProgram(p); return 0; }
	return p;
}

static void rack_deleteProgram(GLuint p) { p_glDeleteProgram(p); }
static void rack_useProgram(GLuint p) { p_glUseProgram(p); }
static GLint rack_uniform(GLuint p, const char *name) { return p_glGetUniformLocation(p, name); }
static void rack_u1f(GLint l, float a) { p_glUniform1f(l, a); }
static void rack_u1i(GLint l, int a) { p_glUniform1i(l, a); }
static void rack_u2f(GLint l, float a, float b) { p_glUniform2f(l, a, b); }
static void rack_u3f(GLint l, float a, float b, float c) { p_glUniform3f(l, a, b, c); }
static void rack_u4f(GLint l, float a, float b, float c, float d) { p_glUniform4f(l, a, b, c, d); }

static GLuint rack_texture(int w, int h, int fl) {
	GLuint t;
	p_glGenTextures(1, &t);
	p_glActiveTexture(GL_TEXTURE0);
	p_glBindTexture(GL_TEXTURE_2D, t);
	if (fl) p_glTexImage2D(GL_TEXTURE_2D, 0, GL_RGBA16F, w, h, 0, GL_RGBA, GL_HALF_FLOAT, NULL);
	else p_glTexImage2D(GL_TEXTURE_2D, 0, GL_RGBA8, w, h, 0, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	p_glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MIN_FILTER, GL_LINEAR);
	p_glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MAG_FILTER, GL_LINEAR);
	p_glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_WRAP_S, GL_CLAMP_TO_EDGE);
	p_glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_WRAP_T, GL_CLAMP_TO_EDGE);
	return t;
}

static void rack_upload(GLuint t, int w, int h, const void *px) {
	p_glActiveTexture(GL_TEXTURE0);
	p_glBindTexture(GL_TEXTURE_2D, t);
	p_glPixelStorei(GL_UNPACK_ALIGNMENT, 1);
	p_glTexImage2D(GL_TEXTURE_2D, 0, GL_RGBA8, w, h, 0, GL_RGBA, GL_UNSIGNED_BYTE, px);
}

static void rack_deleteTexture(GLuint t) { p_glDeleteTextures(1, &t); }

static void rack_bindTexture(int unit, GLuint t) {
	p_glActiveTexture(GL_TEXTURE0 + unit);
	p_glBindTexture(GL_TEXTURE_2D, t);
}

static GLuint rack_framebuffer(GLuint t) {
	GLuint fb;
	p_glGenFramebuffers(1, &fb);
	p_glBindFramebuffer(GL_FRAMEBUFFER, fb);
	p_glFramebufferTexture2D(GL_FRAMEBUFFER, GL_COLOR_ATTACHMENT0, GL_TEXTURE_2D, t, 0);
	if (p_glCheckFramebufferStatus(GL_FRAMEBUFFER) != GL_FRAMEBUFFER_COMPLETE) {
		p_glDeleteFramebuffers(1, &fb);
		return 0;
	}
	return fb;
}

static void rack_deleteFramebuffer(GLuint fb) { p_glDeleteFramebuffers(1, &fb); }

static void rack_drawInto(GLuint fb, int w, int h) {
	p_glBindFramebuffer(GL_FRAMEBUFFER, fb);
	p_glViewport(0, 0, w, h);
}

static void rack_clear(void) {
	p_glClearColor(0, 0, 0, 0);
	p_glClear(GL_COLOR_BUFFER_BIT);
}

static GLuint rack_vertexArray(void) {
	GLuint va;
	p_glGenVertexArrays(1, &va);
	return va;
}

static void rack_fullscreen(GLuint va) {
	p_glBindVertexArray(va);
	p_glDrawArrays(GL_TRIANGLES, 0, 3);
	p_glBindVertexArray(0);
}

static void rack_read(GLuint fb, int w, int h, void *px) {
	p_glBindFramebuffer(GL_FRAMEBUFFER, fb);
	p_glPixelStorei(GL_PACK_ALIGNMENT, 1);
	p_glReadPixels(0, 0, w, h, GL_RGBA, GL_UNSIGNED_BYTE, px);
	p_glFinish();
}
*/
import "C" //nolint:gocritic // cgo's pseudo-package, not a second unsafe

import (
	"errors"
	"unsafe" //nolint:gocritic // cgo's import "C" reads as a second unsafe

	"github.com/0magnet/chaosrack/pkg/shaderdraw"
)

func eglStart() error {
	if msg := C.rack_start(); msg != nil {
		C.rack_stop()
		return errors.New("headless GL: " + C.GoString(msg))
	}
	return nil
}

func eglStop() { C.rack_stop() }

// glES is shaderdraw's GL on the EGL context; out is the framebuffer the
// frame is drawn into.
type glES struct {
	empty   C.GLuint
	out     C.GLuint
	floatOK int
}

func (g *glES) ProgramNew(fragment string) (any, string, bool) {
	vs, fs := C.CString(shaderdraw.VertexShader), C.CString(fragment)
	defer C.free(unsafe.Pointer(vs))
	defer C.free(unsafe.Pointer(fs))
	buf := make([]byte, 8192)
	p := C.rack_program(vs, fs, (*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf)))
	if p == 0 {
		return nil, C.GoString((*C.char)(unsafe.Pointer(&buf[0]))), false
	}
	return p, "", true
}

func (g *glES) ProgramDelete(p any) { C.rack_deleteProgram(p.(C.GLuint)) }

func (g *glES) ProgramUse(p any) { C.rack_useProgram(p.(C.GLuint)) }

func (g *glES) UniformLocation(p any, name string) (any, bool) {
	n := C.CString(name)
	defer C.free(unsafe.Pointer(n))
	l := C.rack_uniform(p.(C.GLuint), n)
	return l, l >= 0
}

func (g *glES) Uniform1f(l any, v float32) { C.rack_u1f(l.(C.GLint), C.float(v)) }

func (g *glES) Uniform1i(l any, v int) { C.rack_u1i(l.(C.GLint), C.int(v)) }

func (g *glES) Uniform2f(l any, a, b float32) { C.rack_u2f(l.(C.GLint), C.float(a), C.float(b)) }

func (g *glES) Uniform3f(l any, a, b, c float32) {
	C.rack_u3f(l.(C.GLint), C.float(a), C.float(b), C.float(c))
}

func (g *glES) Uniform4f(l any, a, b, c, d float32) {
	C.rack_u4f(l.(C.GLint), C.float(a), C.float(b), C.float(c), C.float(d))
}

func (g *glES) TextureNew(w, h int, float bool) any {
	fl := 0
	if float {
		fl = 1
	}
	return C.rack_texture(C.int(w), C.int(h), C.int(fl))
}

func (g *glES) TextureUpload(t any, w, h int, rgba []byte) {
	if len(rgba) < 4*w*h || w*h == 0 {
		return
	}
	C.rack_upload(t.(C.GLuint), C.int(w), C.int(h), unsafe.Pointer(&rgba[0]))
}

func (g *glES) TextureDelete(t any) { C.rack_deleteTexture(t.(C.GLuint)) }

func (g *glES) TextureBind(unit int, t any) { C.rack_bindTexture(C.int(unit), t.(C.GLuint)) }

func (g *glES) FramebufferNew(t any) any {
	fb := C.rack_framebuffer(t.(C.GLuint))
	if fb == 0 {
		return nil
	}
	return fb
}

func (g *glES) FramebufferDelete(fb any) { C.rack_deleteFramebuffer(fb.(C.GLuint)) }

func (g *glES) DrawInto(fb any, w, h int) {
	f := g.out
	if fb != nil {
		f = fb.(C.GLuint)
	}
	C.rack_drawInto(f, C.int(w), C.int(h))
}

func (g *glES) Clear() { C.rack_clear() }

func (g *glES) Fullscreen() { C.rack_fullscreen(g.empty) }

func (g *glES) FloatTargets() bool {
	if g.floatOK == 0 {
		g.floatOK = 2
		t := g.TextureNew(4, 4, true)
		if fb := g.FramebufferNew(t); fb != nil {
			g.floatOK = 1
			g.FramebufferDelete(fb)
		}
		g.TextureDelete(t)
	}
	return g.floatOK == 1
}

// outNew makes the w by h target the frame is drawn into.
func (g *glES) outNew(w, h int) (tex, fb C.GLuint, err error) {
	if g.empty == 0 {
		g.empty = C.rack_vertexArray()
	}
	tex = C.rack_texture(C.int(w), C.int(h), 0)
	fb = C.rack_framebuffer(tex)
	if fb == 0 {
		C.rack_deleteTexture(tex)
		return 0, 0, errors.New("headless GL: no framebuffer to draw into")
	}
	return tex, fb, nil
}

func (g *glES) read(fb C.GLuint, px []byte, w, h int) {
	C.rack_read(fb, C.int(w), C.int(h), unsafe.Pointer(&px[0]))
}

func (g *glES) outDelete(tex, fb C.GLuint) {
	C.rack_deleteFramebuffer(fb)
	C.rack_deleteTexture(tex)
}
