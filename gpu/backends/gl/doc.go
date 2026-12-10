// Package gl is the native Linux GPU presenter: it consumes the gpu.Sink
// primitive stream and draws it with OpenGL ES 2.0 (GLSL 100) into a
// headless EGL framebuffer, with glReadPixels readback for tests and
// offscreen hosts. It is the Phase H1 sibling of gpu/backends/webgl; the
// software raster in gpu remains the pixel reference.
//
// There is no cgo: libEGL, libGBM and libGLESv2 are loaded at run time with
// github.com/ebitengine/purego, and every entry point comes from dlsym or
// eglGetProcAddress.
//
// # Usage
//
//	b, err := gl.New()            // headless EGL context
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer b.Close()
//
//	src := gpu.NewRaster(w, h)    // the stream source, never rasterized
//	src.AttachSink(b.Sink())
//	src.SetFont(family, 0)
//	src.BeginFrame(w, h)
//	...                           // draw widgets, emit Sink calls
//	src.EndFrame()
//
//	dst := make([]uint32, w*h)    // optional readback, top-down 0x00RRGGBB
//	if err := b.ReadFrame(dst); err != nil {
//		log.Fatal(err)
//	}
//
// BeginFrame owns the target size: the backend recreates the offscreen
// RGBA8 texture and framebuffer when the viewport changes. Nothing is
// presented to a window in H1; this is a readback/offscreen presenter.
//
// # Context creation
//
// EGL_PLATFORM_SURFACELESS_MESA is tried first through
// eglGetPlatformDisplayEXT (or eglGetPlatformDisplay on EGL 1.5), then a
// GBM display on /dev/dri/renderD*, then eglGetDisplay(EGL_DEFAULT_DISPLAY).
// eglMakeCurrent uses a surfaceless context, falling back to a 1x1 pbuffer.
// A GLES2 client context is requested; Mesa may return a newer GLES version
// whose GLSL 100 compatibility keeps the WebGL shader pair valid.
//
// # Coordinate and blending contract
//
// Positions are pixels, y down, exactly as gpu.Sink documents. The frame
// builder (shared with WebGL) premultiplies vertex colors; blending is
// premultiplied source-over (ONE, ONE_MINUS_SRC_ALPHA) and the offscreen
// target is RGBA8. Scissors are translated to GL's bottom-left origin, and
// readback flips rows so callers see the same top-down order as Raster.
//
// # Implemented callbacks
//
//	BeginFrame  target resize, viewport, uniform, scissor reset
//	Scissor     GL scissor, translated to bottom-left origin
//	ClearRect   scissored glClear with the premultiplied clear color
//	Triangles   one interleaved VBO, premultiplied vertex colors
//	Lines       each 1px segment expanded to a quad, as WebGL does
//	Points      12..64-gon fans, radius max(size/2, 0.5), like Raster.Points
//	Font        kept for the text path (family, flags)
//	Image       *gpu.Pixmap uploaded as a premultiplied RGBA texture, quad
//	Text        software glyph-atlas mask uploaded as a texture, quad
//	EndFrame    one buffer upload, then the batched draw ranges
//
// Capabilities reports all five primitives. Text is the software text
// engine's coverage mask, so its shape, advance and placement match the CPU
// raster; Config.NoText turns that path off and reports Text=false rather
// than claiming support it does not have.
//
// # Differences from the software raster
//
// GL's fixed-function fill rule is binary while the software sink integrates
// exact pixel coverage, so shape edges differ by one pixel of antialiasing.
// The software line path also centers a 1px line at y-0.5 while the shared
// quad builder centers it at y. The parity test measures these explicitly
// (edge-free pixels must match exactly; the global mean and the line
// centroid are bounded). Texture filtering is linear unless ImageNearest is
// set; text masks use nearest to stay 1:1 with the atlas.
//
// # Not implemented here
//
//   - window presentation / swap chains: H2 wires this context into
//     kit/host/x11 (EGL-on-X11 or GLX); H1 is offscreen only.
//   - damage-preserving presentation: the stream redraws the full frame per
//     BeginFrame.
//   - MSAA, sRGB, mipmaps, texture atlasing and GPU glyph rasterization:
//     H3 covers the atlas and Vulkan.
//   - concurrent Backends or concurrent Sink calls: one context per backend,
//     current on the creating goroutine. A host must serialize access.
//
// A Backend must come from New or NewWithConfig; the zero value cannot draw.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl
