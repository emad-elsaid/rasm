<script setup>
import DemoFrame from '../.vitepress/theme/DemoFrame.vue'
</script>

# Renderers

The kit always draws through `gpu.Raster`. By default the raster fills pixels.
Attach a `gpu.Sink` and it emits an instance stream instead, which a backend
consumes. Software stays the pixel reference for every other renderer.

## Software raster

`gpu.NewRaster(w, h)` is the default and needs no display or driver.

```go
r := gpu.NewRaster(480, 360)
ctx := kit.NewContext(root)
defer ctx.Free()
ctx.Render(r, 480, 360, true)
```

`Raster` records damage while drawing. `ctx.Render(..., true)` forces a full
redraw; use `false` for subsequent damage-only frames. Damage is
readable with `r.Damage()`; `r.Invalidate()` makes the next `EndFrame` report
full-frame damage, but does not itself redraw a context. `r.Pixels()`
is the ARGB word buffer, `r.Image()` exports NRGBA, and `r.BeginFrame`,
`r.EndFrame`, `r.SetClip` and `r.Clear` are the frame primitives.

`gpu.SoftwareBackend` is the reference consumer: it turns the stream back into
pixels in a target raster, with exact area coverage per triangle. It is how
backend parity is measured.

## Native GPU targets in widgets

Drag Suzanne to stop the spin and orbit. Scroll to zoom, click **Front** to
reset the camera, or click **Spin** to resume rotation.

<DemoFrame class="viewport-demo" name="viewport" title="Orbit Suzanne in a depth-tested 3D viewport" />

<style>
.viewport-demo iframe { height: clamp(300px, 48vw, 460px); }
</style>

The [viewport example](https://github.com/emad-elsaid/bui-go/tree/main/cmd/viewport)
embeds `kit.Base` and handles input, layout and drawing directly. The browser runs the Go widget
through WebAssembly and WebGL. Run `go run ./cmd/viewport` on a desktop
with GPU acceleration. The host selects Vulkan or OpenGL ES on Linux,
Direct3D 11 on Windows, or Metal on macOS. All versions share the mesh,
camera and controls and reuse the last GPU texture while paused.

`rd.Device()` returns the current presenter's borrowed device during `Draw`.
Software, measurement and command recording return `nil`. Use a normal widget
drawing path as a fallback. A `gpu.Target` holds a color texture on that device.
`Render` updates it; `DrawTarget` samples it at the current position in UI draw
order. The texture stays on the GPU between those operations.

The example below keeps the scene across UI redraws. The widget supplies
`render` using the active backend's native bindings and draws a placeholder
when the renderer is unavailable.

```go
type Viewport struct {
    kit.Base
    target gpu.Target
    dirty  bool
    render gpu.RenderFunc
}

func (v *Viewport) Draw(rd *kit.Renderer) {
    rect := kit.R(v.X, v.Y, v.W, v.H)
    if v.W <= 0 || v.H <= 0 || !rd.ClipVisible(rect) {
        return
    }
    if err := v.drawScene(rd, rect); err != nil {
        rd.Fill(float32(v.X), float32(v.Y), float32(v.W), float32(v.H), [4]uint8{40, 40, 40, 255})
    }
}

func (v *Viewport) drawScene(rd *kit.Renderer, rect kit.Rect) error {
    device := rd.Device()
    if v.target != nil && v.target.Device() != device {
        v.Destroy()
    }
    if device == nil {
        return gpu.ErrNoDevice
    }
    if v.target == nil {
        target, err := device.NewTarget(v.W, v.H)
        if err != nil {
            return err
        }
        v.target, v.dirty = target, true
    }
    resized, err := v.target.Resize(v.W, v.H)
    if err != nil {
        return err
    }
    if resized || v.dirty {
        v.dirty = true
        if err := v.target.Render(v.render); err != nil {
            return err
        }
        v.dirty = false
    }

    return rd.DrawTarget(rect, v.target)
}

func (v *Viewport) Destroy() {
    if v.target != nil {
        v.target.Close()
        v.target = nil
    }
}
```

On a camera or scene change, set `v.dirty = true` and call `kit.Invalidate(v)`.
`DrawTargetAlpha(rect, target, opacity)` applies opacity without modifying the
target. Both draw methods scale the entire image to the rectangle and respect
the current clip. `gpu.Raster` also exposes `Device` and `DrawTarget` directly.

### Native callback contract

Type-assert the callback's `gpu.Context` in a platform-specific Go file. Use
`ctx.Device()` to obtain the corresponding `*backend.Device`. Provide shaders,
depth attachments, pipelines and synchronization between your own commands.
Write a complete image with premultiplied alpha. For example, a WebGL callback:

```go
func clearBlue(ctx gpu.Context) error {
    gl := ctx.(*webgl.Context).GL()
    gl.Call("clearColor", 0, 0, 1, 1)
    gl.Call("clear", 0x4000)

    return nil
}
```

| Context | Borrowed resources and responsibilities |
|---|---|
| `*vulkan.Context` | `CommandBuffer()`, `Image()`, `ImageView()`. RGBA8 UNORM, `GENERAL` layout on entry and exit. End render passes; leave the primary command buffer recording. `Device.ProcAddr` resolves commands. |
| `*d3d11.Context` | `DeviceContext()`, `Texture()`, `RenderTargetView()`. BGRA8 UNORM. The deferred context starts with color and viewport bound. The host finishes and executes its command list. |
| `*metal.Context` | `CommandBuffer()`, `Texture()`. Private BGRA8 UNORM. End encoders and leave submission to the host. |
| `*gl.Context` | `Framebuffer()`, `Texture()`. A shared GLES context with the RGBA framebuffer bound and viewport set. `Device.ProcAddr` resolves functions. |
| `*webgl.Context` | `GL()`, `Framebuffer()`, `Texture()`. The canvas context starts with the RGBA framebuffer bound. End active queries or transform feedback and leave the canvas size unchanged. |

Use the presenter's owning goroutine. Never submit or release borrowed handles.
An external renderer can record several passes in one callback using its own
depth buffers, textures and pipelines. Write the final pass into BUI's target.
Set all required graphics state on entry; BUI restores the state it needs
for composition. Do not assume bindings survive between callbacks.

Vulkan requests API 1.3. Use `InstanceProcAddr` for instance and physical-device
commands and `ProcAddr` for device commands. `EnabledExtensions()` returns
separate instance and device lists. BUI enables no optional core features
or feature chains. Physical-device support
alone does not mean a feature is enabled on this device.

GLES requests an ES 2 context; query `GL_VERSION` during rendering. The browser
tries WebGL 2 then WebGL 1. Check `gl.getParameter(gl.VERSION)` and required
extensions on the actual context.

### Lifetime and shutdown

Each render callback runs synchronously. Vulkan and Metal wait for the custom
submission, and GLES synchronizes shared contexts. D3D11 and WebGL order the
commands before UI sampling. `Device.Retire(fn)` schedules release of native
references after recording and queued uses; native reference-counted APIs
retain in-flight resources. This is not a CPU readback or a general GPU fence.

Render before the first visible draw of a target in a frame. Repeated draws
reuse the same contents. Nested renders, cross-device draws, and sampling
before a successful render return `gpu.ErrTarget`. A successful size change
requires another render. Resizing or closing after a draw keeps its old texture
alive through submission. Closing a device invalidates its targets. Recreate
device-dependent widget resources when the device changes.

Register a release function when creating persistent resources. For example,
an external renderer can return this function to its widget for early disposal:

```go
func own(d gpu.Device, release func()) func() {
    destroy := sync.OnceFunc(release)
    unregister := d.OnClose(destroy)

    return func() {
        d.Retire(func() {
            unregister()
            destroy()
        })
    }
}
```

`OnClose` runs remaining callbacks once in reverse registration order after
queued retirements and before BUI releases live targets and the device.
Unregistering is idempotent. Registrations after shutdown starts are ignored.
Use callbacks only for cleanup, including clearing stale device references.
GLES makes its widget context current when available; skip native deletes if
`Handle()` is zero. WebGL can already be lost; check `isContextLost()`.
An unexpected fallback can close the device before the widget is destroyed.

## Resource budgets

- `gpu.SetTextureBudget(bytes)` sets the per-texture RGBA allocation budget
  before rendering. Nonpositive values restore 1 GiB. Device dimensions still
  apply when uploading to hardware.
- `gpu.SetTextCacheBudgets(fontBytes, runBytes)` adjusts installed font and
  text caches. Width-only measurements use up to 1 MiB or half the run budget,
  whichever is smaller. Drawing uses the remainder for layouts and masks.
  Zero disables the corresponding cache; negative keeps the current value.
  Temporary glyph buffers are pooled separately and discarded above 1 MiB.
- `gl.Config`, `vulkan.Config` and `metal.Config` expose `AtlasSize` in pixels,
  `AtlasBytes` for resident glyph pages and `MaxTextures` per texture cache.
  The atlas keeps at least one valid page and falls back to whole-run masks.
- `ImageCache.SetBudget` sets the eviction threshold in bytes. Set
  `kit.Video.FrameBudget` before loading to bound RGBA conversion per frame.

```go
src := gpu.NewRaster(480, 360)
dst := gpu.NewRaster(480, 360)

backend := gpu.NewSoftwareBackend(dst)
src.AttachSink(backend.Sink())
ctx.Render(src, 480, 360, true)
src.DetachSink()

stats := backend.Stats() // frames, triangles, lines, points, meshes, texts, scissors
```

`SoftwareBackend` also consumes `Mesh`, matching the CPU mesh to within two
channel steps. `SoftwareBackend.NoText` skips text. The parity tests are
`TestRaster_AttachSink/StreamParity`, `TestRaster_AttachSink/StreamParityAlpha`,
`TestRaster_AttachSink/StreamParityApprox` and the callback-order and geometry inventory tests in
`gpu/stream_test.go`.

## Fragment shaders

Inside a widget's `Draw` method, call `rd.Shader` with a destination
rectangle, GLSL ES 3.00 source, and scalar `float` uniforms. The renderer
supplies `vec2 uResolution` in pixels. Keep the source constant and change
the uniforms so each draw can reuse the same compiled program.

```go
const tint = `#version 300 es
precision highp float;
uniform float red;
out vec4 color;
void main() {
    color = vec4(red, 0.0, 0.0, 1.0);
}`

func drawTint(rd *kit.Renderer, rect kit.Rect, red float64) error {
    return rd.Shader(rect, tint, gpu.Uniforms{"red": red},
        func(dst []byte, w, h int) {
            for i := range w * h {
                dst[4*i] = byte(255 * red)
                dst[4*i+3] = 255
            }
        },
    )
}
```

Here `red` ranges from 0 to 1. Both paths produce straight-alpha color.
The optional Go callback receives a cleared RGBA buffer, with the **top**
row first. GLSL's `gl_FragCoord` starts at the **bottom**; the renderer
flips the result before drawing it.

Linux uses offscreen GLES3 and browsers use WebGL2. If neither is
available, or the source is empty, the callback runs instead. Without a
callback the call returns `gpu.ErrShaderUnavailable`. Invalid GLSL returns
a compiler diagnostic rather than silently selecting the fallback.

The UI context owns the cache and releases it on `Free`. A standalone
renderer releases its cache on `EndFrame`. Both paths draw through the
existing image operation, so recorded commands capture pixels and replay
without a shader driver. See the [interactive Fireball](/guide/custom-components#fireball)
for animation, color presets, and the complete source.

## The Sink seam

`gpu.Sink` is the entire backend contract. `gpu.FuncSink` adapts optional
callbacks to the interface and skips callbacks that are nil.

```go
type Sink interface {
	BeginFrame(viewportW, viewportH int)
	Scissor(x, y, w, h int)
	ClearRect(x, y, w, h int, rgba [4]float32)
	Triangles(coords [][2]float32, colors [][4]float32)
	Lines(coords [][2]float32, colors [][4]float32)
	Points(coords [][2]float32, colors [][4]float32, size float32)
	Font(family string, flags int)
	MeasureText(family string, flags int, size float32, text string) (float32, bool)
	Image(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int)
	Text(x, y float32, text string, size float32, rgba [4]float32)
	Mesh(vtx []MeshVertex, idx []uint32, tex int, flags int, ox, oy float32)
	EndFrame()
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

Backends expose `Sink() gpu.Sink`. Optional operations are represented by
`gpu.FuncSink` callbacks; an unavailable callback is a no-op, and textured
meshes without `MeshFunc` degrade to their plain triangle list (vertex colors,
no texture).

Normalized constant-opacity horizontal and vertical gradients use two triangles. Bilinear
and varying-opacity gradients retain the sampled grid. Lit spheres merge smooth
cells where the interpolated color stays within one 8-bit level of the samples,
keeping pixel-sized cells along the silhouette.

Swatch backgrounds use dark-first 8-pixel checks. The stream emits one quad
per interior cell and clips boundary rows to the rounded inset. Color ramps
use light-first checks scaled to the view, with a minimum width of one pixel.

GPU backends expose `Sink()` and release resources on `Close()`. Frame boundaries are
`BeginFrame` and `EndFrame`, so a presenter drives exactly like
`SoftwareBackend`: attach its sink and render.

## Typed command capture and replay

`gpu.CommandBuffer` implements `gpu.Sink` and records owned
`gpu.DrawingCommand` values in stream order. `Commands` returns a detached
snapshot, `Reset` clears the capture, and `Replay` sends commands to a
`gpu.CommandExecutor`, such as `gpu.SoftwareBackend` or a `gpu.FuncSink`:

```go
src := gpu.NewRaster(320, 200)
capture := gpu.NewCommandBuffer()
src.AttachSink(capture)
ctx.Render(src, 320, 200, true)
src.DetachSink()

dst := gpu.NewRaster(320, 200)
err := capture.Replay(gpu.NewSoftwareBackend(dst))
```

This captures the typed primitive stream; it does not capture widget trees,
input, or guarantee device-specific replay parity.

### Environment

| Variable | Values | Effect |
|---|---|---|
| `BUI_HOST` | `auto`, `wayland`, `x11`, `xlib`, `headless` | Force the host whose renderer plan is used; `auto` is the default |
| `BUI_GPU` | `auto`, `vulkan`, `vk`, `gl`, `webgl`, `software` | Force a presenter; `auto` walks the host priority |
| `BUI_UI_SCALE` | positive float | X11/Wayland UI scale; overrides the display DPI |
| `BUI_X11_DEBUG` | any non-empty value | Print X11 setup, presenter and loop diagnostics to stderr |
| `BUI_WAYLAND_DEBUG` | any non-empty value | Print Wayland protocol and setup diagnostics to stderr |
| `BUI_WAYLAND_DMABUF` | `0` | Disable Wayland Vulkan zero-copy (dmabuf); present through readback |
| `BUI_HOST_DEBUG` | any non-empty value | On Linux, print the selected host and mode when the window factory runs |

`BUI_GPU` is trimmed and lowercased; `vk` is Vulkan, `cpu`/`raster` are
software, `gles`/`egl` are GL and `webgl2` is WebGL. The host is resolved first,
so `BUI_HOST` decides which candidates exist before `BUI_GPU` is read. With
`auto`, X11 tries Vulkan, GL and software; Wayland tries Vulkan and software;
the browser tries WebGL and software; headless is software. A forced renderer is
planned alone and fails with a clear error when unavailable; only `auto` falls
through the candidates.

Native hosts attach the automatic plan on their own. `SetGPU(false)` forces one
window to software, and `SetGPU(true)` re-arms the automatic plan unless a
renderer was forced. The X11 and Wayland windows expose `SetRenderer`,
`RendererName`, `GPU` and `GPUErr`; `kit/host` exposes `SetRenderer`,
`RendererName`, `RendererCandidates` and `Selected`. `host.SetRenderer`
validates against the current host up front and returns
`selection.ErrRendererUnavailable`, `selection.ErrRendererUnsupported` or
`selection.ErrUnknownRenderer` instead of choosing another renderer.
`host.SetRenderer("auto")` clears the override and restores the plan.

### Detecting the choice

```go
sel, err := host.Selected()
if err != nil {
	return err
}
fmt.Println(sel.Host.Name, sel.Host.Mode, sel.Host.Candidates)
fmt.Println(sel.Renderer.Name, sel.Renderer.Mode, sel.Renderer.Candidates)
```

`Available` is an optimistic load or probe, not proof of a usable device or
context. A renderer candidate is available when its libraries load
(`libEGL`/`libGLESv2`, `libvulkan`) or a detached canvas can create a WebGL
context; a window host candidate is available when its display variable is set
and the probe can connect, while headless is always available.
`HostName`/`RendererName` therefore report the planned
selection before any window exists, and attaching can still walk to the next
candidate or fall back to software.

`host.RendererName()` and `host.RendererCandidates()` are shortcuts for the
resolved host. A `kit.HostWindow` reports what actually attached with
`win.RendererName()` and `win.GPUErr()`; `GPUErr` is the last
attach or present failure before the fallback. On Linux, `BUI_HOST_DEBUG=1`
prints the host and mode when the window factory resolves the host, while
`BUI_X11_DEBUG`/`BUI_WAYLAND_DEBUG` include presenter diagnostics.

```bash
BUI_HOST_DEBUG=1 go run ./cmd/demo -mode ui
# bui host: wayland (auto)
```

`BUI_GPU=software` is the deterministic opt-out for tests and pixel
comparisons: the host keeps the software raster and never attempts an attach.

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
`Lines`, `Points`, `Font`, `Image`, `Text`, `Mesh`, `EndFrame`) and only the fields
that kind documents. Coordinates, colors, source rects and pixmap pixels are
copied at callback time, so later mutations do not rewrite the trace.
`Mesh` records the vertices, indices, texture ID, flags and offset. The ID
identifies the texture; the trace does not copy its pixels.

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

The browser host owns this path when the plan selects WebGL: it builds the
backend with `webgl.NewFromElement(canvas)` and attaches its sink to the window
raster. `BUI_GPU=software` or a failed attach leaves the host on the Canvas2D
`ImageData` presenter, with the failure in `GPUErr`.

Implemented callbacks: triangles in one interleaved buffer with premultiplied
source-over blending, 1px line quads, 12..64-gon point fans, scissored clears,
pixmap textures keyed by `Pixmap.Key`, textured meshes through `Sink.Mesh`, and
text through a Canvas2D fallback.

Text is the browser's stack: each distinct string is rasterized with `fillText`
into an offscreen canvas and uploaded as a texture. Glyph shapes and advances
therefore do not match the software raster pixel for pixel; the text callback
is unavailable when that path cannot be created or `NoText` is set. The per-glyph atlas
(`frame.GlyphAtlas` in `gpu/backends/internal/frame`) serves the native backends; WebGL keeps the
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
after Vulkan) or the window forces it with `SetRenderer("gl")`.
Software stays the fallback. Text comes from the per-glyph
atlas: `TextRun.Glyphs()` crops each glyph's coverage at its actual pen phase,
`frame.GlyphAtlas` shelf-packs the masks into pages, and each glyph draws as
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

Parity: `TestBackend_Sink/HeadlessParity` checks the headless path, and
`TestWindow_Present/LiveX11GLPresent` renders through an X11 window when a display exists.
`TestBackend_Sink/NoTextLeavesCallbackUnset` covers the text switch.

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

On Linux the Vulkan loader can load Mesa's Lavapipe and LLVM even when a
hardware device renders the window. To measure their cost on a machine with
a working hardware driver and a loader that supports driver filtering, run
`VK_LOADER_DRIVERS_DISABLE='lvp*' go run ./cmd/showcase`. This excludes matching
Lavapipe manifests for that launch. The default keeps all drivers available.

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
`BUI_GPU=vulkan` or `SetRenderer("vulkan")`. Attach failures walk to the next
candidate, then software; present failures detach the sink and drop straight to
software. Draws batch by texture and scissor; `Config.VertexBytes` presizes the
mapped vertex buffer and sets its minimum size. By default the first nonempty
upload allocates it. Growth reserves space for small changes between frames.
The shared frame builder and Vulkan release excess vertex capacity after three
consecutive frames below one quarter of capacity.
`Config.Validation` enables `VK_LAYER_KHRONOS_validation` with
`VK_EXT_debug_utils` when the layer is installed, and is ignored otherwise.

Text uses the shared per-glyph atlas: `gpu.PrepareText` lays out the run,
`TextRun.Glyphs()` crops each glyph's coverage at its pen phase,
`frame.GlyphAtlas` packs the masks into pages (sub-rect uploads through
`vkCmdCopyBufferToImage2`), and each glyph draws as a nearest-sampled quad with
the software pen snap. Runs that cannot be split (underline, oversized glyph,
full pages, overlapping ink) fall back to the whole-run mask texture, and the
text callback remains available.
true. `Info` reports the device, API and driver versions, queue family,
`HeadlessSurface`, `Surface` and `Validation`.

Vulkan on Wayland presents zero-copy when it can and falls back automatically:
zero-copy dmabuf (`zwp_linux_dmabuf_v1`), then Vulkan readback, then software.
`kit/host/wayland` renders the stream into exported dmabuf images
(`NewDmabufImages`, `UseDmabufImage`; `EndFrame` waits on the fence) and
attaches them as `wl_buffer`s; the readback fallback renders into the headless
target and calls `ReadFrame` directly into the acquired `wl_shm` buffer.
The first frame waits up to 3 seconds for compositor approval before falling back
to readback. Late approval enables zero-copy on the next frame.
`BUI_WAYLAND_DMABUF=0` forces readback; `Window.GPUZeroCopy()` and
`Window.GPUInfo()` (also logged with `BUI_WAYLAND_DEBUG`) report the choice,
modifier and device match. Negotiation and limits are in
[Hosts](/guide/hosts). Vulkan is first in the wayland plan; force it with
`BUI_GPU=vulkan` or `BUI_GPU=vk`. The host draws full frames while the sink is
attached and stays on software after any attach/present failure. Transparent
Wayland windows keep it (premultiplied `0xAARRGGBB`); X11 transparent windows
stay software. `TestWindow_Vulkan/WaylandVulkanLive` checks the readback path,
`TestWindow_GPUZeroCopy/WaylandZeroCopyLive` the dmabuf path.

Parity: `TestBackend_Sink/HeadlessParity`, `TestBackend_Sink/NoTextLeavesCallbackUnset`, `TestBackend_Resize`,
`TestNewWithConfig/TextureCacheChurn`, `TestBackend_Sink/MeshTextureParity`, `TestBackend_Sink/GlyphAtlasParity` and
`TestBackend_Sink/GlyphAtlasFallback` run headless; `TestWindow_Present/LiveX11VulkanPresent` covers the X11
swapchain and the software fallback.

## Choosing a renderer

| Renderer | Automatic priority | When to use | Force | Build |
|---|---|---|---|---|
| software | fallback on every host | tests, reference pixels, deterministic output | `BUI_GPU=software` (opt-out) | any |
| recording | never selected by a host | inspect the stream, prove a sink | attach manually | any |
| WebGL | browser first, before software | browser canvas | `BUI_GPU=webgl` (browser only) | `js/wasm` |
| native GL | X11 after Vulkan, before software | EGL/GLES2 on X11 | `BUI_GPU=gl` (X11 only) | `linux` |
| Direct3D 11 | Win32 first, before GDI | DXGI swap chain or offscreen BGRA texture | `BUI_GPU=d3d11` | `windows` |
| Vulkan | X11 first; Wayland first | Vulkan 1.3 swapchain, dmabuf zero-copy or readback | `BUI_GPU=vulkan`/`vk` | `linux` |

Host selection runs first: `auto` uses only the renderers
`selection.SupportedRenderers(host)` allows, then filters them by the
`Available` probe. `BUI_GPU` or `host.SetRenderer` replaces that priority with
one renderer; an unavailable or unsupported forced renderer is an error, not a
fallback. Software remains the authority: a GPU presenter is accepted by parity
tests against the software raster, not by matching a driver's output.

## Next

- [Hosts](/guide/hosts)
- [Raw kit and gpu](/guide/raw-kit)
- [Architecture](/guide/architecture)
