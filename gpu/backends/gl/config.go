// Config and errors shared by every build; Linux code is tagged.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import "errors"

// Constructor and readback errors. Linux wraps them with driver detail
// (EGL error code, missing symbol, framebuffer status).
var (
	// ErrUnsupported is returned by the non-Linux stub.
	ErrUnsupported = errors.New("gl: backend requires linux")
	// ErrNoEGL means libEGL could not be loaded or bound.
	ErrNoEGL = errors.New("gl: cannot load libEGL")
	// ErrNoDisplay means no EGL display could be initialized.
	ErrNoDisplay = errors.New("gl: no EGL display")
	// ErrNoConfig means eglChooseConfig found no usable framebuffer config.
	ErrNoConfig = errors.New("gl: no EGL config")
	// ErrNoContext means eglCreateContext failed.
	ErrNoContext = errors.New("gl: no EGL context")
	// ErrNoSurface means surfaceless current and the pbuffer fallback both
	// failed.
	ErrNoSurface = errors.New("gl: cannot make the context current")
	// ErrNoGL means libGLESv2 could not be loaded or a required entry point
	// is missing.
	ErrNoGL = errors.New("gl: cannot load GLES2")
	// ErrNoFramebuffer means the offscreen framebuffer is incomplete.
	ErrNoFramebuffer = errors.New("gl: incomplete framebuffer")
	// ErrNoFrame means there is no frame to read back.
	ErrNoFrame = errors.New("gl: no frame rendered")
	// ErrShortBuffer means the readback destination is too small.
	ErrShortBuffer = errors.New("gl: readback buffer too small")
	// ErrNoWindowSurface means the native window surface is absent or the
	// backend's EGL display is not the window's X11 display.
	ErrNoWindowSurface = errors.New("gl: no window surface")
	// ErrPresent means eglSwapBuffers failed.
	ErrPresent = errors.New("gl: cannot present")
	// ErrContextLost means the EGL context was lost; the backend must be
	// recreated or the host must fall back to software.
	ErrContextLost = errors.New("gl: context lost")
)

// Config selects the offscreen framebuffer and the optional text path.
// The zero value is valid: NewWithConfig creates the context on first use
// and Sink.BeginFrame sets the real frame size.
type Config struct {
	// Width and Height size the offscreen target before the first frame.
	// BeginFrame resizes it to the stream's viewport, so these only matter
	// for hosts that want a target before rendering.
	Width, Height int

	// NoText disables the software-glyph text path. Capabilities.Text is
	// then false and the Text callback stays nil, so the stream skips text
	// instead of silently dropping it.
	NoText bool

	// MaxTextures bounds each texture cache (images, text). Zero uses
	// defaultMaxTextures.
	MaxTextures int

	// AtlasSize is the glyph-atlas page side in pixels; zero uses the
	// shared default. Small pages force page rollover, 1 disables packing
	// (runs fall back to the whole-run mask).
	AtlasSize int

	// Display is an Xlib Display* for a window-attached context. When it is
	// non-zero the EGL display is opened on EGL_PLATFORM_X11_KHR and
	// AttachWindow can create a window surface. Zero uses the headless
	// surfaceless/GBM display, where AttachWindow reports
	// ErrNoWindowSurface.
	Display uintptr

	// Visual is the X visual id a window config must match for
	// AttachWindow. Zero accepts any window-capable config.
	Visual uint32
}

// defaultMaxTextures caps the cached image and text textures.
const defaultMaxTextures = 256
