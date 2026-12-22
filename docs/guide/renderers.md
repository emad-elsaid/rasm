<script setup>
import DemoFrame from '../.vitepress/theme/DemoFrame.vue'
</script>

# Renderers

Rasm always draws through `gpu.Raster`. By default the raster fills pixels.
Attach a `gpu.Sink` and it emits an instance stream instead, which a backend
consumes. Software stays the pixel reference for every other renderer.

## Software raster

`gpu.NewRaster(w, h)` is the default and needs no display or driver.

```go
r := gpu.NewRaster(480, 360)
ctx := rasm.NewContext(root)
defer ctx.Free()
if _, err := ctx.Render(r, 480, 360, true); err != nil {
    panic(err)
}
```

`Raster` records damage while drawing. `ctx.Render(..., true)` forces a full
redraw. Pass `false` to redraw only damaged regions on later frames.
Read the damage with `r.Damage()`. Calling `r.Invalidate()` makes the next
`EndFrame` report full-frame damage but doesn't redraw the context.

`r.Pixels()` returns a buffer of `0xAARRGGBB` words. `r.Image()` exports
an `image.NRGBA`. The frame primitives are `r.BeginFrame`, `r.EndFrame`,
`r.SetClip`, and `r.Clear`.

`gpu.SoftwareBackend` is the reference consumer: it turns the stream back into
pixels in a target raster, with exact area coverage per triangle. Parity tests
compare other backends against these pixels.

## Native GPU targets in widgets

Drag Suzanne to stop the spin and orbit. Scroll to zoom, click **Front** to
reset the camera, or click **Spin** to resume rotation.

<DemoFrame class="viewport-demo" name="viewport" title="Orbit Suzanne in a depth-tested 3D viewport" />

<style>
.viewport-demo iframe { height: clamp(300px, 48vw, 460px); }
</style>

The [viewport example](https://github.com/emad-elsaid/rasm/tree/main/cmd/viewport)
uses [`widgets/viewport`](/guide/external-renderers) to embed a native renderer. The browser runs the Go widget
through WebAssembly and WebGL. Run `go run ./cmd/viewport` on a desktop
with GPU acceleration. The host selects Vulkan or OpenGL ES on Linux,
Direct3D 11 on Windows, or Metal on macOS. All versions share the mesh,
camera and controls and reuse the last GPU texture while paused.

`rd.Device()` returns the current presenter's borrowed device during `Draw`.
Software, measurement and command recording return `nil`. Use a normal widget
drawing path as a fallback. A `gpu.Target` holds a color texture on that device.
`Render` updates it. `DrawTarget` samples it at the current position in UI draw
order. The texture stays on the GPU between those operations.

Use the viewport widget to keep the scene across UI redraws. The app
supplies `render` using the active backend's native bindings.

```go
view := viewport.New(viewport.Opt{
    Render: render,
    Fallback: func(rd *rasm.Renderer, r rasm.Rect, err error) {
        rd.Fill(
            float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()),
            [4]uint8{40, 40, 40, 255},
        )
    },
})
```

On a camera or scene change, call `view.Redraw()`. For custom composition,
manage the target directly with `Device.NewTarget` and `rd.DrawTarget`.
`DrawTargetAlpha(rect, target, opacity)` applies opacity without modifying the
target. Both draw methods scale the entire image to the rectangle and respect
the current clip. `gpu.Raster` also exposes `Device` and `DrawTarget` directly.

### Native callback contract

Type-assert the callback's `gpu.Context` in a platform-specific Go file. Use
`ctx.Device()` to obtain the corresponding `*backend.Device`. Provide shaders,
depth attachments, pipelines, and synchronization between your own commands.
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
| `*vulkan.Context` | `CommandBuffer()`, `Image()`, `ImageView()`. The `VK_FORMAT_R8G8B8A8_UNORM` image uses `GENERAL` layout on entry and exit. End render passes and leave the primary command buffer recording. `Device.ProcAddr` resolves commands. |
| `*d3d11.Context` | `DeviceContext()`, `Texture()`, `RenderTargetView()`. The texture uses `DXGI_FORMAT_B8G8R8A8_UNORM`. The deferred context starts with color and viewport bound. The host finishes and executes its command list. |
| `*metal.Context` | `CommandBuffer()`, `Texture()`. The private texture uses `MTLPixelFormatBGRA8Unorm`. End encoders and leave submission to the host. |
| `*gl.Context` | `Framebuffer()`, `Texture()`. The shared OpenGL ES context starts with the `GL_RGBA` framebuffer bound and viewport set. `Device.ProcAddr` resolves functions. |
| `*webgl.Context` | `GL()`, `Framebuffer()`, `Texture()`. The canvas context starts with the `gl.RGBA` framebuffer bound. End active queries or transform feedback and leave the canvas size unchanged. |

Use the presenter's owning goroutine. Never submit or release borrowed handles.
An external renderer can record several passes in one callback using its own
depth buffers, textures, and pipelines. Write the final pass into Rasm's target.
Set all required graphics state on entry. Rasm restores the state it needs
for composition. Don't assume bindings survive between callbacks.

Vulkan requests API 1.3. Use `InstanceProcAddr` for instance and physical-device
commands and `ProcAddr` for device commands. `EnabledExtensions()` returns
separate instance and device lists. Rasm enables no optional core features
or feature chains. A physical device can support features that Rasm doesn't
enable on the logical device.

The GL backend requests an OpenGL ES 2 context. Query `GL_VERSION` during rendering. The browser
tries WebGL 2 then WebGL 1. Check `gl.getParameter(gl.VERSION)` and required
extensions on the actual context.

### Lifetime and shutdown

Each render callback runs synchronously. Vulkan and Metal wait for the custom
submission, and OpenGL ES synchronizes shared contexts. D3D11 and WebGL order the
commands before UI sampling. `Device.Retire(fn)` schedules release of native
references after recording and queued uses. Native reference-counted APIs
retain in-flight resources. `Retire` isn't a CPU readback or a general GPU fence.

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
queued retirements and before Rasm releases live targets and the device.
Unregistering is idempotent. Rasm ignores new registrations once shutdown starts.
Use callbacks only for cleanup, including clearing stale device references.

OpenGL ES makes its widget context current when available. Skip native deletes if
`Handle()` is zero. Check `isContextLost()` in case WebGL already lost its context.
An unexpected fallback can close the device before you destroy the widget.

## Resource budgets

Each renderer owns its fonts and caches. Use `fonts := rd.TextResources()`
to access them or `other.SetTextResources(fonts)` to share them.

- `gpu.NewTexture(w, h, rgba, pitch)` copies up to 1 GiB of pixel data.
  Use `gpu.NewTextureWithBudget(w, h, rgba, pitch, bytes)` to set a smaller
  limit for one allocation. Device dimensions still apply during upload.
- `fonts.SetTextCacheBudgets(fontBytes, runBytes)` adjusts the font and text budgets.
  Width-only measurements use up to 1 MiB or half the run budget,
  whichever is smaller. Drawing uses the remainder for layouts and masks.
  Zero turns off the corresponding cache. A negative value keeps the current budget.
  Rasm pools temporary glyph buffers separately and discards those larger than 1 MiB.
- `gl.Config`, `vulkan.Config` and `metal.Config` expose `AtlasSize` in pixels,
  `AtlasBytes` for resident glyph pages and `MaxTextures` per texture cache.
  The atlas keeps at least one valid page and falls back to whole-run masks.
- `ImageCache.SetBudget` sets the eviction threshold in bytes. Set
  `video.Player.FrameBudget` before loading to limit the bytes per frame
  for conversion to four-channel color with alpha.

```go
src := gpu.NewRaster(480, 360)
dst := gpu.NewRaster(480, 360)

backend := gpu.NewSoftwareBackend(dst)
src.AttachSink(backend.Sink())
if _, err := ctx.Render(src, 480, 360, true); err != nil {
    panic(err)
}
src.DetachSink()

// Counts frames, triangles, lines, points, meshes, texts, and scissors.
stats := backend.Stats()
```

`SoftwareBackend` also consumes `Mesh`, matching the CPU mesh to within two
channel steps. `SoftwareBackend.NoText` skips text. The parity tests are
`TestRaster_AttachSink/StreamParity`, `TestRaster_AttachSink/StreamParityAlpha`,
`TestRaster_AttachSink/StreamParityApprox` and the callback-order and geometry inventory tests in
`gpu/stream_test.go`.

## Fragment shaders

Inside a widget's `Draw` method, call `rd.Shader` with a destination
rectangle, OpenGL ES Shading Language 3.00 source, and scalar `float` uniforms. The renderer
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

func drawTint(rd *rasm.Renderer, rect rasm.Rect, red float64) error {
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
The optional Go callback receives a cleared buffer with channels in red,
green, blue, and alpha order and the **top** row first.
In the shader, `gl_FragCoord` starts at the **bottom**. The renderer
flips the result before drawing it.

Linux uses offscreen GLES3 and browsers use WebGL2. If neither is
available, or the source is empty, the callback runs instead. Without a
callback the call returns `gpu.ErrShaderUnavailable`. Invalid shader source returns
a compiler diagnostic rather than silently selecting the fallback.

The UI context owns the cache and releases it on `Free`. A standalone
renderer releases its cache on `EndFrame`. Both paths draw through the
existing image operation, so recorded commands capture pixels and replay
without a shader driver. See the [interactive Fireball](/guide/custom-components#fireball)
for animation, color presets, and the complete source.

## The `Sink` seam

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
	MeasureText(
		family string, flags int, size float32, text string,
	) (float32, bool)
	Image(
		x, y, w, h float32, img *Pixmap, src *[4]float32,
		alpha float32, flags int,
	)
	Text(x, y float32, text string, size float32, rgba [4]float32)
	Mesh(vtx []MeshVertex, idx []uint32, tex *Texture, flags int, ox, oy float32)
	EndFrame() error
}
```

Positions use pixels, with y increasing downward. Colors use straight alpha
with red, green, blue, and alpha values from 0 to 1. The `Font` Go extension
carries the raster's current face. `Image` carries the pixmap so a
texture-capable backend doesn't fall back to an average color.

The other Go extension, `Mesh`, draws indexed triangles with a `*gpu.Texture`.
Each `MeshVertex` supplies UV coordinates. Pass `nil` to draw vertex
colors only. The `flags` parameter carries `gpu.MeshNearest`. The raster
sets the scissor before the call, and `ox, oy` translate the vertices.

Attach and detach on the raster:

```go
src.AttachSink(backend.Sink())
// draw or render frames
src.DetachSink()
src.SinkAttached() // false after detach
```

Backends expose `Sink() gpu.Sink`. Each `gpu.FuncSink` callback implements an
optional operation. A missing callback normally does nothing. Without `MeshFunc`,
textured meshes fall back to plain triangles with vertex colors and no texture.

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
if _, err := ctx.Render(src, 320, 200, true); err != nil {
    panic(err)
}
src.DetachSink()

dst := gpu.NewRaster(320, 200)
err := capture.Replay(gpu.NewSoftwareBackend(dst))
```

The buffer captures the typed primitive stream but excludes widget trees and
input. Replay results can differ across devices.

### Environment

| Variable | Values | Effect |
|---|---|---|
| `RASM_HOST` | `auto`, `wayland`, `x11`, `xlib`, `headless` | Choose the host and its renderer plan. The default is `auto`. |
| `RASM_GPU` | `auto`, `vulkan`, `vk`, `gl`, `webgl`, `software` | Force a presenter or use `auto` to follow the host's priority order. |
| `RASM_UI_SCALE` | positive float | Override the display DPI with a UI scale on X11 or Wayland. |
| `RASM_X11_DEBUG` | any non-empty value | Print X11 setup, presenter, and loop diagnostics to stderr |
| `RASM_WAYLAND_DEBUG` | any non-empty value | Print Wayland protocol and setup diagnostics to stderr |
| `RASM_WAYLAND_DMABUF` | `0` | Use Vulkan readback instead of zero-copy dmabuf presentation on Wayland. |
| `RASM_HOST_DEBUG` | any non-empty value | On Linux, print the selected host and mode when the window factory runs |

Rasm resolves `RASM_HOST` first to determine the candidates. It then trims
whitespace from `RASM_GPU` and converts the value to lowercase. The aliases
are `vk` for Vulkan, `cpu` or `raster` for software, `gles` or `egl` for GL,
and `webgl2` for WebGL.

Only `auto` tries multiple candidates. X11 tries Vulkan, GL, and software in
that order. Wayland tries Vulkan before software, and the browser tries WebGL
before software. Headless rendering always uses software. If you force a
renderer, Rasm tries only that renderer and reports an error if it's unavailable.

Native hosts attach the automatic plan on their own. `SetGPU(false)` forces one
window to software. `SetGPU(true)` restores the automatic plan unless you
forced a renderer. The X11 and Wayland windows expose `SetRenderer`,
`RendererName`, and `GPU`.

To select a renderer for one window, set
`opts := host.Options{Renderer: "software"}` and call `opts.NewWindow`.
Call `opts.Selected()` first to check support. It returns
`selection.ErrRendererUnavailable`, `selection.ErrRendererUnsupported` or
`selection.ErrUnknownRenderer` instead of choosing another renderer.
An empty `Renderer` uses `RASM_GPU`. Set it to `"auto"` to ignore `RASM_GPU`.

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
context. The GL probe loads `libEGL` and `libGLESv2`. The Vulkan probe loads
`libvulkan`. Each WebGL probe tries to create a context on a detached canvas
and releases it through `WEBGL_lose_context` when the browser supports the extension.
A successful probe marks the renderer as available.

On Linux, X11 and Wayland check the display variable and probe the connection.
The browser host checks for `document`. Cocoa and the headless host always
report availability.
`host.Name`/`RendererName` therefore report the planned
selection before any window exists, and attaching can still walk to the next
candidate or fall back to software.

`host.RendererName()` and `host.RendererCandidates()` are shortcuts for the
resolved host. A `rasm.HostWindow` reports what actually attached with
`win.RendererName()`. Check the error returned by `RenderNow` or install
[`ctx.OnRenderError`](/guide/hosts#handling-frame-failures) for automatic fallback.
On Linux, `RASM_HOST_DEBUG=1`
prints the host and mode when the window factory resolves the host, while
`RASM_X11_DEBUG`/`RASM_WAYLAND_DEBUG` include presenter diagnostics.

```bash
RASM_HOST_DEBUG=1 go run ./cmd/demo -mode ui
# rasm host: wayland (auto)
```

`RASM_GPU=software` is the deterministic opt-out for tests and pixel
comparisons: the host keeps the software raster and never attempts an attach.

## Recording

`gpu/backends/recording` records the stream into a deterministic command
trace. Use it to debug and verify the backend interface without rendering pixels.

```go
rec := recording.New()
r.AttachSink(rec.Sink())
if _, err := ctx.Render(r, 480, 360, true); err != nil {
    panic(err)
}

ops := rec.Ops() // []recording.Op, deep-copied
rec.Reset()
```

Each `Op` has a `Kind` and only the fields that kind documents. The kinds
are `BeginFrame`, `Scissor`, `ClearRect`, `Triangles`, `Lines`, `Points`,
`Font`, `Image`, `Text`, `Mesh`, and `EndFrame`.

The recorder copies coordinates, colors, source rectangles, and pixmap pixels
during each callback so later changes don't affect the trace. `Mesh` records
the vertices, indices, texture pointer, flags, and offset. The trace borrows
the texture. Finish replay before calling `Update` or `Free` on it.

## Browser rendering {#webgl}

`gpu/backends/webgl` consumes the stream with WebGL 2 in the browser and
falls back to WebGL 1. Build it for `js/wasm`. Other builds compile and return
`webgl.ErrUnsupported`.

```go
b, err := webgl.New("canvas-id")
if err != nil {
	return err
}
defer b.Close()

src := gpu.NewRaster(480, 360)
src.SetFont(ctx.FontFamily(), 0)
src.AttachSink(b.Sink())
if _, err := ctx.Render(src, 480, 360, true); err != nil {
    panic(err)
}
```

`webgl.NewWithConfig(webgl.Config{...})` and `webgl.NewFromElement(el)` are the
other constructors. `Config` has `CanvasID`, `Opaque`, `NoAntialias`,
`PreserveDrawingBuffer`, `NoText` and `MaxTextures`. The backend owns the
canvas backing size: `BeginFrame` sets `canvas.width`/`height` and the viewport,
so nothing else may resize that canvas.

The browser host owns this path when the plan selects WebGL: it builds the
backend with `webgl.NewFromElement(canvas)` and attaches its sink to the window
raster. The host uses the Canvas2D `ImageData` presenter if you set
`RASM_GPU=software` or if automatic selection fails to attach WebGL.

WebGL draws triangles from one interleaved buffer with premultiplied source-over
blending. It draws lines as 1px quads and points as fans with 12 to 64 sides.
It clips clears with a scissor, caches textures by `Pixmap.Key` and draws
textured meshes through `Sink.Mesh`.

For nonzero text modes, including the default `gpu.TextSnap`, WebGL uploads
text masks from `TextResources.PrepareText`. With zero text-mode flags, WebGL uses
`fillText` on an offscreen Canvas2D canvas and uploads the result as a texture.
The browser's glyph shapes and advances can differ from the software raster.
The text callback is unavailable if WebGL can't create this path or you set
`NoText`. Native backends instead use the per-glyph atlas `frame.GlyphAtlas`
in `gpu/backends/internal/frame`.

WebGL caches images by `Pixmap.Key`, dimensions, format, and filtering mode.
Eviction or switching between nearest and bilinear filtering can trigger another upload.
A zero key forces a new upload on every draw. Meshes use a separate texture cache.
The CPU converts NV12 frames. If the browser loses
the context, recreate the backend.

## Native GL

`gpu/backends/gl` draws the stream with OpenGL ES 2.0 and manages contexts
through `libEGL`. This pure Go backend uses `purego` to load `libEGL`,
`libGBM`, and `libGLESv2` without cgo.

### H1: headless

`gl.New(ctx.GPU())` or `gl.NewWithConfig(gl.Config{Runtime: ctx.GPU()})` creates a surfaceless
context through `libEGL`. If that fails, the backend tries the Generic Buffer
Manager and then the default display. Frames render into
an offscreen RGBA8 framebuffer that `BeginFrame` resizes.

App windows share one `gpu.Runtime`. Use `ctx.GPU().NewShaderCache()` for
additional caches. For standalone native rendering, create one owner and
pass it to every context that uses the same display. Separate owners can
close each other's display.

```go
rt := gpu.NewRuntime()
defer rt.Close()
ctx := rasm.NewContextWithGPU(root, rt)
defer ctx.Free()
```

`rasm.NewContext` alone has no display owner. On Linux, a shader without
an owner uses its software fallback or returns an error matching `gpu.ErrNoRuntime`.

```go
b, err := gl.New(ctx.GPU())
if err != nil {
	return err
}
defer b.Close()

src := gpu.NewRaster(480, 360)
src.SetFont(ctx.FontFamily(), 0)
src.AttachSink(b.Sink())
if _, err := ctx.Render(src, 480, 360, true); err != nil {
    panic(err)
}

frame := make([]uint32, 480*360)
err = b.ReadFrame(frame) // top-down 0x00RRGGBB
```

`gl.Info` reports the platform, renderer, and maximum texture size.
Check `EGLVersion` and `GLVersion` for the API versions.
`Config` has `Width`, `Height`, `NoText`, `MaxTextures`,
`AtlasSize`, `Display` and `Visual`.

### H2: window surfaces on X11 {#h2-egl-on-x11}

Set `Config.Display` to an Xlib `Display*` and `Config.Visual` to the window's
X visual. `AttachWindow(display, window, w, h)` creates the window surface through `libEGL`
and makes it current. `BeginFrame` and the sink keep drawing into the offscreen
target. `Present()` draws that texture to the window with a full-screen quad
and calls `eglSwapBuffers`. `Detach()` returns to offscreen rendering, and
`ReadSurfacePixels` reads the window's back buffer.

`host/x11` tries GL after Vulkan by default. Call `SetRenderer("gl")`
to force GL for a window.
Software stays the fallback.

`TextRun.Glyphs()` crops each glyph's coverage at its actual pen phase.
`frame.GlyphAtlas` shelf-packs the masks into pages. GL draws each glyph as
one nearest-sampled quad with the software pen snap. `Config.AtlasSize` bounds
a page. Underlines, oversized glyphs, full pages, or overlapping ink can
prevent GL from splitting a run accurately. GL then uses a whole-run mask
texture to match the CPU raster's coverage.

GL's fill rule is binary while the raster integrates exact
coverage, so shape edges can differ by one pixel of antialiasing. One backend
is current only on the goroutine that runs the window's render loop.
Transparent 32-bit windows stay on software.

OpenGL keeps the offscreen texture between frames and redraws damaged regions.
`Present` draws the entire texture into the window with a full-screen quad.

Parity: `TestBackend_Sink/HeadlessParity` checks the headless path, and
`TestWindow_Present/LiveX11GLPresent` renders through an X11 window when a display exists.
`TestBackend_Sink/NoTextLeavesCallbackUnset` covers the text switch.

## Vulkan

`gpu/backends/vulkan` is the Phase H3 presenter. `purego` loads
`libvulkan.so.1`. The backend renders frames into an offscreen RGBA8 image
and reads them back with
`vkCmdCopyImageToBuffer2`.

```go
b, err := vulkan.New()
if err != nil {
	return err
}
defer b.Close()

src := gpu.NewRaster(480, 360)
src.SetFont(ctx.FontFamily(), 0)
src.AttachSink(b.Sink())
if _, err := ctx.Render(src, 480, 360, true); err != nil {
    panic(err)
}

frame := make([]uint32, 480*360)
err = b.ReadFrame(frame)
```

The backend requires Vulkan 1.3. The Vulkan 1.0 copy commands don't work
on Mesa's Intel Vulkan driver, `anv`, so the backend records only the `*2`
variants. `Config` has `Width`,
`Height`, `NoText`, `MaxTextures`, `AtlasSize`, `VertexBytes`, `Validation`,
`Display` and `Window`.

On Linux the Vulkan loader can load Mesa's Lavapipe and `libLLVM` even when a
hardware device renders the window. To measure their cost on a machine with
a working hardware driver and a loader that supports driver filtering, run
`VK_LOADER_DRIVERS_DISABLE='lvp*' go run ./cmd/showcase`. This excludes matching
Lavapipe manifests for that launch. The default keeps all drivers available.

With `Config.Display` and `Config.Window` set, the instance enables
`VK_KHR_surface` and `VK_KHR_xlib_surface`, the device enables
`VK_KHR_swapchain`, and `Present()` copies the frame into the acquired
swapchain image. The backend prefers RGBA8 and falls back to BGRA8. The
offscreen target matches the swapchain format for a byte-for-byte copy.
A size change recreates the swapchain. `SurfaceAttached()` reports whether a
window surface exists.

Vulkan derives the update area from draw clips and clear rectangles. It keeps
the pixels between disjoint clips, even when their bounding rectangle spans
the window. The backend copies that rectangle into the readback buffer.
When drawing directly through `Sink`, clear the whole target to start fresh.
On X11, `Present` still copies the complete image into the swapchain.

`host/x11` tries Vulkan first in automatic mode. Force Vulkan with
`RASM_GPU=vulkan` or `SetRenderer("vulkan")`. If attachment fails in automatic
mode, the host tries the next candidate and then software. If presentation
fails, the host detaches the sink and switches directly to software.

Vulkan batches draws by texture and scissor. `Config.VertexBytes` presizes the
mapped vertex buffer and sets its minimum size. By default the first nonempty
upload allocates it. Growth reserves space for small changes between frames.
The shared frame builder and Vulkan release excess vertex capacity after three
consecutive frames below one quarter of capacity.

If the system has `VK_LAYER_KHRONOS_validation`, `Config.Validation` enables
that layer with `VK_EXT_debug_utils`. Otherwise, Vulkan ignores the setting.

Vulkan uses its own `frame.GlyphAtlas`. `TextResources.PrepareText` lays out the run.
`TextRun.Glyphs()` crops each glyph's coverage at its pen phase.
`frame.GlyphAtlas` packs the masks into pages. Vulkan uploads subregions with
`vkCmdCopyBufferToImage2` and draws each glyph as a nearest-sampled quad with
the software pen snap. Underlines, oversized glyphs, full pages, or overlapping
ink can prevent Vulkan from splitting a run. Vulkan then uses the whole-run
mask texture and keeps the text callback available.

`Info` reports the device, API and driver versions, queue family,
`HeadlessSurface`, `Surface` and `Validation`.

Wayland tries zero-copy dmabuf presentation through `zwp_linux_dmabuf_v1`,
then Vulkan readback, then software. `host/wayland` uses `NewDmabufImages`
and `UseDmabufImage` to render the stream into exported dmabuf images.
`EndFrame` waits on the fence. The host attaches each image as a `wl_buffer`.

The readback fallback renders into the headless target and calls
`ReadFrameRegions` to write directly into the acquired `wl_shm` buffer.
The first frame waits up to 3 seconds for compositor approval before falling back
to readback. Late approval enables zero-copy on the next frame.

`RASM_WAYLAND_DMABUF=0` forces readback. `Window.GPUZeroCopy()` and
`Window.GPUInfo()` report the choice, modifier, and device match.
`RASM_WAYLAND_DEBUG` logs the same details. See [Hosts](/guide/hosts) for
negotiation and limits. Wayland tries Vulkan first. Force it with
`RASM_GPU=vulkan` or `RASM_GPU=vk`.

For each zero-copy image, Rasm repaints regions that changed since its last use.
Transparent Wayland windows retain zero-copy with premultiplied `0xAARRGGBB`.
Transparent X11 windows use software. `TestWindow_Vulkan/WaylandVulkanLive`
checks the readback path, and `TestWindow_GPUZeroCopy/WaylandZeroCopyLive`
checks the dmabuf path.

Parity: `TestBackend_Sink/HeadlessParity`, `TestBackend_Sink/NoTextLeavesCallbackUnset`, `TestBackend_Resize`,
`TestNewWithConfig/TextureCacheChurn`, `TestBackend_Sink/MeshTextureParity`, `TestBackend_Sink/GlyphAtlasParity` and
`TestBackend_Sink/GlyphAtlasFallback` run headless. `TestWindow_Present/LiveX11VulkanPresent` covers the X11
swapchain and the software fallback.

## Choosing a renderer

| Renderer | Automatic priority | When to use | Force | Build |
|---|---|---|---|---|
| software | fallback on every host | tests, reference pixels, deterministic output | `RASM_GPU=software` to opt out of hardware acceleration | any |
| recording | never selected by a host | inspect the stream, prove a sink | attach manually | any |
| WebGL | browser first, before software | browser canvas | `RASM_GPU=webgl` in browsers only | `js/wasm` |
| native GL | X11 after Vulkan, before software | OpenGL ES 2 through `libEGL` on X11 | `RASM_GPU=gl` on X11 only | `linux` |
| Direct3D 11 | Win32 first, before the Graphics Device Interface | DirectX Graphics Infrastructure swap chain or offscreen BGRA8 texture | `RASM_GPU=d3d11` | `windows` |
| Vulkan | first on X11 and Wayland | Vulkan 1.3 swapchain, dmabuf zero-copy, or readback | `RASM_GPU=vulkan`/`vk` | `linux` |

Host selection runs first: `auto` uses only the renderers
`selection.SupportedRenderers(host)` allows, then filters them by the
`Available` probe. `RASM_GPU` or `host.Options.Renderer` replaces that priority with
one renderer. If the host can't use that renderer, Rasm returns an error
instead of trying a fallback. Parity tests evaluate GPU presenters against
the software raster rather than a driver's output.

## Next

- [Hosts](/guide/hosts)
- [Raw Rasm and gpu](/guide/raw-rasm)
- [Architecture](/guide/architecture)
