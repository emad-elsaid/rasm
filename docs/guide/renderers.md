# Renderers

The kit always draws through `gpu.Raster`. By default the raster fills pixels.
Attach a `gpu.Sink` and it emits an instance stream instead, which a backend
consumes. Software stays the pixel reference for every other renderer.

## Software raster

`gpu.NewRaster(w, h)` is the default and needs no display or driver.

```go
r := gpu.NewRaster(480, 360)
ctx := kit.NewContext(root)
ctx.Render(r, 480, 360, true)
```

`Raster` records damage while drawing. `ctx.Render(..., full)` redraws
everything on the first call and only damaged regions afterwards. Damage is
readable with `r.Damage()`; `r.Invalidate()` forces a full frame. `r.Pixels()`
is the ARGB word buffer, `r.Image()` exports NRGBA, and `r.BeginFrame`,
`r.EndFrame`, `r.SetClip` and `r.Clear` are the frame primitives.

`gpu.SoftwareSink` is the reference consumer: it turns the stream back into
pixels in a target raster, with exact area coverage per triangle. It is how
backend parity is measured.

```go
src := gpu.NewRaster(480, 360)
dst := gpu.NewRaster(480, 360)

sink := gpu.NewSoftwareSink(dst)
src.AttachSink(sink.Sink())
ctx.Render(src, 480, 360, true)

stats := sink.Stats() // frames, triangles, lines, points, meshes, texts, scissors
```

`SoftwareSink` also consumes `Mesh`, matching the CPU mesh to within two
channel steps. `SoftwareSink.NoText` skips text and reports `Capabilities.Text`
false. The parity tests are `TestStreamParity`, `TestStreamParityAlpha`,
`TestStreamParityApprox` and the callback-order and geometry inventory tests in
`gpu/stream_test.go`.

## The Sink seam

`gpu.Sink` is the entire backend contract. Nil callbacks are skipped.

```go
type Sink struct {
	BeginFrame func(viewportW, viewportH int)
	Scissor    func(x, y, w, h int)
	ClearRect  func(x, y, w, h int, rgba [4]float32)
	Triangles  func(coords [][2]float32, colors [][4]float32)
	Lines      func(coords [][2]float32, colors [][4]float32)
	Points     func(coords [][2]float32, colors [][4]float32, size float32)
	Font       func(family string, flags int)
	Image      func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int)
	Text       func(x, y float32, text string, size float32, rgba [4]float32)
	Mesh       func(vtx []MeshVertex, idx []uint32, tex int, flags int, ox, oy float32)
	EndFrame   func()
}
```

Positions are pixels with y down; colors are straight RGBA in 0..1. `Font` is a
Go extension carrying the raster's current face; `Image` carries the pixmap so
a texture-capable backend does not fall back to an average color. `Mesh` is the
other Go extension: indexed triangles with per-vertex UVs (`MeshVertex`) and a
texture id, where `tex == 0` draws vertex colors only and `flags` carries
`gpu.MeshNearest`. The scissor is already set and `ox, oy` translate the
vertices.

Attach and detach on the raster:

```go
src.AttachSink(backend.Sink())
// draw or render frames
src.DetachSink()
src.SinkAttached() // false after detach
```

`gpu.Backend` is `Sink() *gpu.Sink` plus `Capabilities()`. `Capabilities`
reports `Text`, `Images`, `Lines`, `Points` and `Triangles`: a backend that
cannot consume a primitive leaves its callback nil and says so. `Mesh` has no
capability bit: a backend either installs the callback or leaves it nil, and
without it a textured mesh degrades to its plain triangle list (vertex colors,
no texture).

`gpu.Presenter` is a `Backend` that also has `Close()`. Frame boundaries are
`BeginFrame` and `EndFrame`, so a presenter drives exactly like
`SoftwareSink`: attach its sink and render.

### Environment

| Variable | Values | Effect |
|---|---|---|
| `BUI_GPU` | `auto`, `vulkan`, `vk`, `gl`, `webgl`, `software` | Force a presenter; `auto` walks the host priority |
| `BUI_X11_DEBUG` | any non-empty value | Print X11 setup, presenter and loop diagnostics to stderr |
| `BUI_HOST_DEBUG` | any non-empty value | Print the selected host |

`BUI_GPU` is trimmed and lowercased; `vk` is Vulkan and `cpu`/`raster` are
software. With `auto`, X11 tries Vulkan, GL and software; Wayland tries Vulkan
and software; the browser tries WebGL and software; headless is software. A
forced renderer is tried alone and fails with a clear error when unavailable.
A window can also request a presenter with `SetGPU(true)` (automatic unless a
renderer was forced) or `SetGPU(false)` (software). `kit/host` exposes
`SetRenderer`, `RendererName`, `RendererCandidates` and `Selected`, and a
window exposes `SetRenderer`, `RendererName`, `GPU` and `GPUErr`.

## Recording

`gpu/backends/recording` records the stream into a deterministic command
trace. It is backend-seam proof and a debugging tool, not a renderer.

```go
rec := recording.New()
r.AttachSink(rec.Sink())
ctx.Render(r, 480, 360, true)

ops := rec.Ops() // []recording.Op, deep-copied
rec.Reset()
```

Each `Op` has a `Kind` (`BeginFrame`, `Scissor`, `ClearRect`, `Triangles`,
`Lines`, `Points`, `Font`, `Image`, `Text`, `EndFrame`) and only the fields
that kind documents. Coordinates, colors, source rects and pixmap pixels are
copied at callback time, so later mutations do not rewrite the trace.
`Recorder` implements `gpu.Backend` and reports all five primitives. It leaves
`Mesh` nil, so a textured mesh appears in the trace as its plain triangle list.

## WebGL

`gpu/backends/webgl` consumes the stream with WebGL2 (falling back to WebGL1)
in the browser. Build it for `js/wasm`; other builds compile and return
`webgl.ErrUnsupported`.

```go
b, err := webgl.New("canvas-id")
if err != nil {
	return err
}
defer b.Close()

src := gpu.NewRaster(480, 360)
src.SetFont(kit.FontFamily(), 0)
src.AttachSink(b.Sink())
ctx.Render(src, 480, 360, true)
```

`webgl.NewWithConfig(webgl.Config{...})` and `webgl.NewFromElement(el)` are the
other constructors. `Config` has `CanvasID`, `Opaque`, `NoAntialias`,
`PreserveDrawingBuffer`, `NoText` and `MaxTextures`. The backend owns the
canvas backing size: `BeginFrame` sets `canvas.width`/`height` and the viewport,
so nothing else may resize that canvas.

Implemented callbacks: triangles in one interleaved buffer with premultiplied
source-over blending, 1px line quads, 12..64-gon point fans, scissored clears,
pixmap textures keyed by `Pixmap.Key`, textured meshes through `Sink.Mesh`, and
text through a Canvas2D fallback.

Text is the browser's stack: each distinct string is rasterized with `fillText`
into an offscreen canvas and uploaded as a texture. Glyph shapes and advances
therefore do not match the software raster pixel for pixel; `Capabilities.Text`
is false when that path is unavailable or `NoText` is set. The per-glyph atlas
(`webgl.GlyphAtlas`) is shared with the native backends, but WebGL keeps the
whole-string Canvas2D path. Images are uploaded per `Pixmap.Key`; a zero key
re-uploads. Meshes sample the same texture cache, with nearest or bilinear
filtering chosen per draw. NV12 frames are converted on the CPU. Context loss
must be handled by recreating the backend.

## Native GL

`gpu/backends/gl` draws the stream with EGL and OpenGL ES 2.0. It is pure Go:
`libEGL`, `libGBM` and `libGLESv2` are loaded with `purego`, never cgo.

### H1: headless

`gl.New()` or `gl.NewWithConfig(gl.Config{...})` creates a surfaceless EGL
context, falling back to GBM and then the default display. Frames render into
an offscreen RGBA8 framebuffer that `BeginFrame` resizes.

```go
b, err := gl.New()
if err != nil {
	return err
}
defer b.Close()

src := gpu.NewRaster(480, 360)
src.SetFont(kit.FontFamily(), 0)
src.AttachSink(b.Sink())
ctx.Render(src, 480, 360, true)

frame := make([]uint32, 480*360)
err = b.ReadFrame(frame) // top-down 0x00RRGGBB
```

`gl.Info` reports the platform, EGL and GL versions, renderer and maximum
texture size. `Config` has `Width`, `Height`, `NoText`, `MaxTextures`,
`AtlasSize`, `Display` and `Visual`.

### H2: EGL on X11

Set `Config.Display` to an Xlib `Display*` and `Config.Visual` to the window's
X visual. `AttachWindow(display, window, w, h)` creates the EGL window surface
and makes it current. `BeginFrame` and the sink keep drawing into the offscreen
target; `Present()` draws that texture to the window with a full-screen quad
and calls `eglSwapBuffers`. `Detach()` returns to offscreen rendering, and
`ReadSurfacePixels` reads the window's back buffer.

`kit/host/x11` drives this path when the renderer plan reaches GL (default
after Vulkan) or the window forces it with `SetGPU(true)`/`SetRenderer("gl")`.
Software stays the fallback. Text comes from the per-glyph
atlas: `TextRun.Glyphs()` crops each glyph's coverage at its actual pen phase,
`webgl.GlyphAtlas` shelf-packs the masks into pages, and each glyph draws as
one nearest-sampled quad with the software pen snap. `Config.AtlasSize` bounds
a page. Runs that cannot be split faithfully (an underline, an oversized glyph,
full pages, overlapping ink) fall back to a whole-run mask texture, so coverage still matches
the CPU raster. GL's fill rule is binary while the raster integrates exact
coverage, so shape edges can differ by one pixel of antialiasing. One backend
is current on one goroutine; the window's render loop is that goroutine.
Transparent 32-bit windows stay on software.

Presentation is full-surface: damage only gates whether a frame is rendered,
not which area is shown. `Present` draws the whole offscreen target into the
window with a full-screen quad, so the GPU path does not preserve partially
updated buffers.

Parity: `TestHeadlessParity` checks the headless path, and
`TestLiveX11GLPresent` renders through an X11 window when a display exists.
`TestCapabilitiesHonoursNoText` covers the text switch.

## Vulkan

`gpu/backends/vulkan` is the Phase H3 presenter. `purego` loads
`libvulkan.so.1`; frames render into an offscreen RGBA8 image and read back via
`vkCmdCopyImageToBuffer2`.

```go
b, err := vulkan.New()
if err != nil {
	return err
}
defer b.Close()

src := gpu.NewRaster(480, 360)
src.SetFont(kit.FontFamily(), 0)
src.AttachSink(b.Sink())
ctx.Render(src, 480, 360, true)

frame := make([]uint32, 480*360)
err = b.ReadFrame(frame)
```

The backend requires Vulkan 1.3: on Mesa/ANV the Vulkan 1.0 copy commands are
unusable, so only the `*2` variants are recorded. `Config` has `Width`,
`Height`, `NoText`, `MaxTextures`, `AtlasSize`, `VertexBytes`, `Validation`,
`Display` and `Window`.

With `Config.Display` and `Config.Window` set, the instance enables
`VK_KHR_surface` and `VK_KHR_xlib_surface`, the device enables
`VK_KHR_swapchain`, and `Present()` copies the frame into the acquired
swapchain image. The offscreen target follows the swapchain format (RGBA8
preferred, BGRA8 fallback) so the copy is byte-for-byte. A size change recreates
the swapchain; `SurfaceAttached()` reports whether a window surface exists.

Presentation is full-surface here too: damage gates frame rendering, and
`Present` copies the complete offscreen image into the swapchain. There is no
damage-preserving swapchain path.

`kit/host/x11` walks to it first in the automatic plan; force it with
`BUI_GPU=vulkan` or `SetRenderer("vulkan")`. Attach and present failures detach
the sink and fall back to the next candidate, then software. Draws batch by
texture and scissor; `Config.VertexBytes` presizes the mapped vertex buffer.
`Config.Validation` enables `VK_LAYER_KHRONOS_validation` with
`VK_EXT_debug_utils` when the layer is installed, and is ignored otherwise.

Text uses the shared per-glyph atlas: `gpu.PrepareText` lays out the run,
`TextRun.Glyphs()` crops each glyph's coverage at its pen phase,
`webgl.GlyphAtlas` packs the masks into pages (sub-rect uploads through
`vkCmdCopyBufferToImage2`), and each glyph draws as a nearest-sampled quad with
the software pen snap. Runs that cannot be split (underline, oversized glyph,
full pages, overlapping ink) fall back to the whole-run mask texture, and `Capabilities.Text` is
true. `Info` reports the device, API and driver versions, queue family,
`HeadlessSurface`, `Surface` and `Validation`.

Vulkan on Wayland is a readback presenter, not a surface swapchain:
`kit/host/wayland` creates the same headless target, renders the stream into
it, calls `ReadFrame`, and copies the pixels into the `wl_shm` buffer the
software path presents. It is a CPU readback, not zero-copy:
`vkCreateWaylandSurfaceKHR` needs the connection's `wl_display*` and the
surface's `wl_surface*`, and the pinned pure-Go client keeps object ids only,
so `VK_KHR_wayland_surface` stays unbound. It is first in the wayland plan;
force it with `BUI_GPU=vulkan` or `BUI_GPU=vk`. The host draws full frames
while the sink is attached (the target is cleared per frame) and stays on
software for transparent windows or after any attach/present failure. The test
`TestWaylandVulkanLive` checks that the presented `wl_shm` buffer holds the
readback.

Parity: `TestHeadlessParity`, `TestNoTextCapability`, `TestFramesResize`,
`TestTextureCacheChurn`, `TestMeshTextureParity`, `TestGlyphAtlasParity` and
`TestGlyphAtlasFallback` run headless; `TestLiveX11VulkanPresent` covers the X11
swapchain and the software fallback.

## Choosing a renderer

| Renderer | When to use | Gate |
|---|---|---|
| software | tests, reference pixels, `BUI_GPU=software` | none |
| recording | inspect the stream, prove a sink | none |
| WebGL | browser canvas (automatic) | `GOOS=js GOARCH=wasm` |
| native GL | X11 with EGL/GLES2 (automatic after Vulkan) | `BUI_GPU=gl` on X11 |
| Vulkan | X11 swapchain or Wayland readback, Vulkan 1.3 (automatic first) | `BUI_GPU=vulkan` |

Software remains the authority: a GPU presenter is accepted by parity tests
against the software raster, not by matching a driver's output.

## Next

- [Hosts](/guide/hosts)
- [Raw kit and gpu](/guide/raw-kit)
- [Architecture](/guide/architecture)
