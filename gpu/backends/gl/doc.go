// Package gl is the native Linux GPU presenter: it consumes the gpu.Sink
// primitive stream and draws it with OpenGL ES 2.0 (GLSL 100) into a
// headless EGL framebuffer, with glReadPixels readback for tests and
// offscreen hosts, and an opt-in EGL-on-X11 window surface for the X11
// host. It is the Phase H1 sibling of gpu/backends/webgl; the software
// raster in gpu remains the pixel reference.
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
// RGBA8 texture and framebuffer when the viewport changes.
//
// # Window presentation (H2)
//
// A backend created with Config.Display (an Xlib Display*) opens its EGL
// display on EGL_PLATFORM_X11_KHR. AttachWindow then creates an EGL window
// surface on an X11 window and makes it current; BeginFrame and the sink
// keep drawing into the offscreen framebuffer, Present blits that texture
// to the window's back buffer with a full-screen quad (GLES2 has no
// glBlitFramebuffer) and calls eglSwapBuffers, and Detach returns to the
// offscreen target. ReadSurfacePixels blits and reads the window's back
// buffer for hosts and live tests. kit/host/x11 reaches this path in the
// automatic renderer plan (after Vulkan); BUI_GPU=gl or SetRenderer("gl")
// forces it, and software stays the fallback.
//
// # Context creation
//
// With Config.Display zero, EGL_PLATFORM_SURFACELESS_MESA is tried first
// through eglGetPlatformDisplayEXT (or eglGetPlatformDisplay on EGL 1.5),
// then a GBM display on /dev/dri/renderD*, then
// eglGetDisplay(EGL_DEFAULT_DISPLAY). With a display, EGL_PLATFORM_X11_KHR
// comes first. eglMakeCurrent uses a surfaceless context, falling back to a
// 1x1 pbuffer. A GLES2 client context is requested; Mesa may return a newer
// GLES version whose GLSL 100 compatibility keeps the WebGL shader pair
// valid.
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
//	Font        family and the full semantic flag set (bold, italic,
//	            underline, Han JA/KO); underlined runs take the whole-run
//	            mask because Glyphs declines a run-level stroke
//	Image       *gpu.Pixmap uploaded as a premultiplied RGBA texture, quad
//	            (skipped when the source rect draws nothing)
//	Text        software glyph-atlas mask uploaded as a texture, quad
//	EndFrame    one buffer upload, then the batched draw ranges
//
// Volatile pixmaps (Pixmap.Key == 0) and updated mesh textures are uploaded
// when the draw call arrives, but the presents happen at EndFrame: a caller
// must keep their contents unchanged until the frame ends (see the
// frame-stability contract in gpu/backends/webgl's documentation). A failed
// re-upload skips the quad and is kept for diagnosis instead of drawing the
// previous contents.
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
//   - damage-preserving presentation: the window path blits the persistent
//     offscreen target whole; only the sink's drawn region is redrawn.
//   - MSAA, sRGB, mipmaps, texture atlasing and GPU glyph rasterization:
//     H3 covers the atlas and Vulkan.
//   - concurrent Backends or concurrent Sink calls: one context per backend,
//     current on the creating goroutine. A host must serialize access; an
//     X11 window's render loop is that goroutine.
//   - a GL presenter for transparent (32-bit ARGB) X11 windows: they stay on
//     the software raster.
//
// A Backend must come from New or NewWithConfig; the zero value cannot draw.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl
