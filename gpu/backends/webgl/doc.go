// Package webgl is a GPU presenter: it consumes the gpu.Sink primitive
// stream and draws it with WebGL in the browser. It is the Phase F backend
// behind gpu.Backend, the real replacement for the recording seam.
//
// Build it for the browser:
//
//	GOOS=js GOARCH=wasm go build ./gpu/backends/webgl
//
// On every other platform the package still compiles, but New and
// NewWithConfig return ErrUnsupported and Capabilities is empty.
//
// # Usage
//
//	b, err := webgl.New("canvas-id")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer b.Close()
//
//	src := gpu.NewRaster(w, h) // the stream source, never rasterized
//	src.SetFont(family, 0)
//	src.AttachSink(b.Sink())
//	ctx.Render(src, w, h, true) // BeginFrame .. EndFrame reach the GPU
//
// The backend owns the canvas backing size: BeginFrame sets canvas.width
// and canvas.height to the frame size and the viewport to match, so the
// canvas must not be resized by anyone else.
//
// # Coordinates and alpha
//
// Positions are pixels, y down, exactly as the sink documents. Colors are
// straight alpha in the stream and are premultiplied at upload/vertex
// build time; blending is premultiplied source-over (ONE,
// ONE_MINUS_SRC_ALPHA) and the context is created with premultipliedAlpha.
// The default drawing buffer keeps alpha so transparent window regions
// show the page; Config.Opaque turns that off.
//
// # Implemented callbacks
//
//	BeginFrame  canvas resize (when needed), viewport, scissor reset
//	Scissor     GL scissor, translated to bottom-left origin
//	ClearRect   scissored glClear with the premultiplied clear color
//	Triangles   one interleaved vertex buffer, premultiplied vertex colors
//	Lines       each 1px segment expanded to a quad (the sink carries no width)
//	Points      12..64-gon fans, radius max(size/2, 0.5), like Raster.Points
//	Font        the CSS family list and flags used by the text fallback
//	Image       *gpu.Pixmap uploaded as an RGBA texture, textured quad
//	Text        per-string Canvas2D texture, see the limitation below
//	EndFrame    one buffer upload, then the batched draw ranges
//
// Capabilities reports Text only when the text fallback could be created
// (document/OffscreenCanvas plus a 2D context, and not Config.NoText). If
// it is unavailable the Text callback stays nil, so the stream skips text
// instead of silently drawing nothing.
//
// # Text limitation
//
// There is no glyph atlas: atlas sizing, hinting and subpixel placement are
// out of scope for this phase. Instead the fallback rasterizes each distinct
// string with Canvas2D fillText into an offscreen canvas and uploads it as a
// premultiplied texture, cached by (family, flags, size, text) with an LRU
// bound. Text is therefore the browser's text stack, not the software
// raster's, so glyph shapes and advances do not match the CPU reference
// pixel for pixel; the software raster remains the reference. Spaces and
// other zero-ink strings still get a texture (the quad just draws nothing).
//
// # Image limitation
//
// Pixmaps are uploaded and cached by Pixmap.Key (content identity). A zero
// Key means the presenter cannot prove the pixels are unchanged, so it
// re-uploads on every draw, keyed by the pixel slice identity. NV12 frames
// are converted on the CPU to premultiplied ARGB (gpu.PixmapRead) before
// upload. Config.MaxTextures bounds each cache; evicted textures are
// deleted after the frame is flushed.
//
// # Frame-stability contract
//
// Uploads happen when a draw call arrives, but the draws are issued at
// EndFrame and sample the slot's texture then. A volatile pixmap
// (Key == 0) or a gpu texture updated between two draws of the same frame
// therefore shows its later contents in both draws. Callers must keep those
// contents unchanged until EndFrame, or give each version its own Key or
// texture id. Fonts the browser cannot underline are drawn without it:
// Canvas2D text has no underline here.
//
// # What is not implemented
//
//   - damage-preserving presentation by default: the browser clears the
//     drawing buffer after each composite, so the stream must redraw the
//     full frame. Hosts that stream partial updates (the wasm window) set
//     Config.PreserveDrawingBuffer; the backend never clears outside the
//     stream's own scissored ClearRect, so damaged-only frames are exact.
//   - MSAA control beyond the context attribute, sRGB, mipmaps, texture
//     atlasing, HiDPI scaling (the host sets the frame size in device pixels).
//   - GPU-instanced draws: every frame is uploaded once and drawn with
//     drawArrays ranges.
//   - WebGL context loss: the backend does not rebuild programs or
//     textures after a lost context; the host must recreate the backend.
//
// Canvas, GL and WebGL2 are browser-only accessors (js.Value); they do not
// exist in the non-JS stub. A Backend must come from New, NewWithConfig or
// NewFromElement; the zero value cannot draw.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package webgl
