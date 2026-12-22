// SPDX-License-Identifier: GPL-3.0-or-later

// Config and errors shared by every build; Linux code is tagged.

package gl

import "github.com/emad-elsaid/rasm/gpu"

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

const (
	// ErrUnsupported is returned by the non-Linux stub.
	ErrUnsupported sentinel = "gl: backend requires linux"
	// ErrNoEGL means libEGL could not be loaded or bound.
	ErrNoEGL sentinel = "gl: cannot load libEGL"
	// ErrNoDisplay means no EGL display could be initialized.
	ErrNoDisplay sentinel = "gl: no EGL display"
	// ErrNoConfig means eglChooseConfig found no usable framebuffer config.
	ErrNoConfig sentinel = "gl: no EGL config"
	// ErrNoContext means eglCreateContext failed.
	ErrNoContext sentinel = "gl: no EGL context"
	// ErrNoSurface means surfaceless current and the pbuffer fallback both
	// failed.
	ErrNoSurface sentinel = "gl: cannot make the context current"
	// ErrNoGL means libGLESv2 could not be loaded or a required entry point
	// is missing.
	ErrNoGL sentinel = "gl: cannot load GLES2"
	// ErrNoFramebuffer means the offscreen framebuffer is incomplete.
	ErrNoFramebuffer sentinel = "gl: incomplete framebuffer"
	// ErrNoFrame means there is no frame to read back.
	ErrNoFrame sentinel = "gl: no frame rendered"
	// ErrShortBuffer means the readback destination is too small.
	ErrShortBuffer sentinel = "gl: readback buffer too small"
	// ErrNoWindowSurface means the native window surface is absent or the
	// backend's EGL display is not the window's X11 display.
	ErrNoWindowSurface sentinel = "gl: no window surface"
	// ErrPresent means eglSwapBuffers failed.
	ErrPresent sentinel = "gl: cannot present"
	// ErrContextLost means the EGL context was lost; the backend must be
	// recreated or the host must fall back to software.
	ErrContextLost sentinel = "gl: context lost"
)

// Config selects the offscreen framebuffer and the optional text path.
type Config struct {
	// Runtime is required and must be shared by clients of the same display.
	Runtime *gpu.Runtime

	// Width and Height size the offscreen target before the first frame.
	// BeginFrame resizes it to the stream's viewport, so these only matter
	// for hosts that want a target before rendering.
	Width, Height int

	// NoText disables the software-glyph text path, leaving TextFunc nil.
	NoText bool

	// MaxTextures bounds each image, mesh and text cache; zero uses 256.
	MaxTextures int

	// AtlasSize sets the glyph page side in pixels; zero uses 512 and one forces whole-run masks.
	AtlasSize int
	// AtlasBytes budgets resident glyph pages; zero uses 8 MiB.
	AtlasBytes int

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
