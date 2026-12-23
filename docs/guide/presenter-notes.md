# Presenter and host notes

Use these notes to trace how a host delivers input and presents a frame.
The decision numbers refer to the [original port record](/history/port).
For app settings, see [Hosts](/guide/hosts) and [Renderers](/guide/renderers).

## Browser host: decision 97 {#decision-97}

`host/wasm` copies damaged regions from `gpu.Raster` to canvas `ImageData`.
It takes the scale from `devicePixelRatio` and schedules frames with
`requestAnimationFrame`. It forwards mouse, wheel, key, and paste events
from the DOM to the context. It also forwards `touchstart`, `touchmove`,
`touchend`, and `touchcancel`.

Clipboard reads are asynchronous. `ClipGet` returns text cached by `ClipSet`
or a paste event. `ClipSet` writes through `navigator.clipboard` or falls
back to `execCommand`.
The host has no pointer warp, hidden editable element for input method editors,
taskbar progress, or native window ID. `Handle` returns 0.

## Wayland host: decision 99 {#decision-99}

`host/wayland` ports `kit_window_wayland.c` to Linux without cgo.
It uses `github.com/rajveermalviya/go-wayland/wayland` and `unxed/xkb-go`.

### Window and input protocols

The host registers `wl_compositor` and `wl_shm` and creates xdg-shell
toplevels. It handles frame callbacks, configuration, resize, close, timers,
and wakeups. Two shared memory buffers alternate. The host copies the current
damage and the damage the other buffer received on the previous frame.

The host tracks outputs and uses `wp_viewporter` for fractional scaling.
It falls back to integer `wl_surface.set_buffer_scale`. It supports
xdg-decoration, touchscreen contacts, pinch gestures, and keyboard repeat.
The compositor draws the pointer through `wp_cursor_shape_manager_v1` when
available. Otherwise the host loads xcursor theme cursors.

The pinned client needs three workarounds:

- Rasm writes registry and string requests directly because libwayland rejects
  the client's padded string lengths.
- Rasm dispatches pointer, keyboard, `wl_touch`, data device, and text input events
  directly. The client's type assertions can fail on destroyed surfaces and
  server-created offers. It can also lose a keymap file descriptor attached
  to an earlier message in the same flush.
- Rasm uses fixed X Keyboard Extension indices for Shift, Control, and Mod1 because xkb-go
  doesn't read KWin's `modifier_map` names.

### Text, clipboard, and drag operations {#text-clipboard-and-drag-operations}

Text focus enables `zwp_text_input_v3`. A keyboard or text input leave event
disables it. On `done`, the host applies preedit, commit, and surrounding text
deletion in protocol order through `ctx.IME.Event` and `ctx.IME.DeleteSurrounding`.
It divides the caret rectangle from the focused widget's draw by the buffer scale.

`wl_data_device` handles the clipboard. `zwp_primary_selection_v1` tracks
offers separately and pastes into a focused text field on middle click.
Copy sets both selections because Rasm reports selections only through clipboard calls.

Drag operations share `wl_data_device` but track their own offers.
`Window.DragStart` offers text, `text/uri-list` or both through `start_drag`.
`Window.SetDragHandler` registers a callback for enter, motion, leave, and drop events.
The callback receives window-local coordinates. Only `DragDrop` carries the payload.
A drop within the process reads its own payload.

### Popups and layers

Menus, pie menus, tooltips and popovers draw inside the window, so the host
doesn't bind `xdg_popup`. Rasm supplies bindings for `zwlr_layer_shell_v1`
and `zwlr_layer_surface_v1` when the compositor advertises them.

- `WM("layer", -1..3, keyboard)` recreates the surface as a toplevel or a
  background, bottom, top, or overlay layer.
- `WM("anchor", edges, exclusive)` sets the anchor bits and exclusive zone.
  Anchoring both ends of an axis asks the compositor to choose its size.
- `WMGet("layer")` reports protocol support and the window's layer.

### Choose a presentation path

Wayland tries Vulkan first. Force it with `RASM_GPU=vulkan` or `RASM_GPU=vk`.
The pinned client exposes object IDs, but `vkCreateWaylandSurfaceKHR` needs
`wl_display*` and `wl_surface*`. Instead of binding `VK_KHR_wayland_surface`,
the host tries these paths in order:

1. Render directly into images the compositor can sample through `zwp_linux_dmabuf_v1`.
2. Render into the headless target and copy damaged regions into the software path's `wl_shm` buffer.
3. Use the software raster if Vulkan fails.

Vulkan preserves untouched pixels on partial frames. Transparent windows keep
Vulkan and store premultiplied `0xAARRGGBB` pixels in the buffer.
The channel order is alpha, red, green, and blue.

### Discover buffer formats

`dmabuf_wayland.go` and `dmabuf_feedback_wayland.go` implement the Linux
dmabuf protocol. The host requires version 2 or later and binds at most version 4.
`dmabufMainDevice()` returns the main device's `dev_t`.
`hostState.dmabufFormats()` lists ARGB8888 and XRGB8888 modifiers by protocol version:

| Version | Modifier source |
| --- | --- |
| 4 | Ordered feedback groups called tranches, rebuilt on each `done` |
| 3 | `modifier` events |
| 2 | The invalid modifier |

`dmabufCreate` wraps planes in a `wl_buffer` through `create_immed`.
The caller owns the file descriptors and sets the release handler.
Rejection triggers a display error through `setErr`.

Use `dmabufCreateAsync` to probe without risking a display error.
It sends `params.create`. On `created(new_id)`, `hostState.srvBufs` tracks
the server-allocated buffer by ID. On `failed`, the probe returns false.
Live tests present a linear buffer from `/dev/udmabuf`.

### Negotiate and present a zero-copy frame

`dmabuf_present_wayland.go` negotiates once per size. `dmabufNegotiate`
compares compositor tranches with Vulkan `DmabufFormats` and `Backend.DrmDevices`.
Versions 2 and 3 supply a flat list instead of tranches.
The function returns ARGB8888 modifiers in tranche order.
Tiled formats come first and LINEAR comes last.

The host rejects a tranche only if it knows both devices and the target
doesn't match any Vulkan node. A different main device doesn't rule out zero-copy.
`Window.GPUInfo()` reports the match as `main`, `tranche` or `unknown`.
The host uses default feedback and ignores later changes during presentation.

1. Export three images with `NewDmabufImages` for one modifier.
2. Send `params.create` for each image. Close the plane descriptors because
   the compositor holds duplicates.
3. Wait for all three `created` events. On `failed`, free the images and try
   the next modifier. Frames can use readback while approval is pending.
4. Pick a free buffer in round-robin order and call `UseDmabufImage(i)`.
   Add changes the buffer missed during `BeginFrame`, then render the frame.
5. Wait for the GPU fence in `EndFrame` and check `Backend.Err`. Report only new damage.
   Arm the frame callback, attach and commit with the shared memory path's
   scale and viewport settings.
6. Keep the buffer busy until `wl_buffer.release`. Both paths use `doRender`
   to resume stalled rendering.

The CPU waits on the fence instead of using `wp_linux_drm_syncobj`.
On resize or scale change, the host destroys the buffers, frees the images,
and negotiates again. Detaching Vulkan releases the same resources before closing the backend.

Call `Window.GPUZeroCopy()` to check the active path and `Window.GPUInfo()`
to diagnose readback. Missing protocol support, incompatible devices or
modifiers, failed probes and `RASM_WAYLAND_DMABUF=0` all select readback.
Display errors, `UseDmabufImage` errors and `Backend.Err` also report a frame
error. Persistent Vulkan errors force software rendering.

### Verify zero-copy presentation

Tests cover negotiation, `created` and `failed` dispatch, first-modifier
rejection, total probe failure, the environment switch, and simulated Vulkan errors.
Live tests compare tiled and linear images from `Backend.ReadDmabufImage`
with the software raster. They also exercise transparent windows and check
descriptor counts across 30 resizes, scale changes, and cycles of opening and closing windows.

Run the presentation benchmark on a live Wayland display:

```sh
go test -tags=live ./host/wayland -run '^$' \
  -bench '^BenchmarkWaylandPresent$' -benchtime=200x
```

On Intel Xe with KWin, three buttons changed per frame. Zero-copy reduced
process CPU time most at 4K:

| Resolution | Zero-copy frames/s | Readback frames/s | Zero-copy CPU ms/frame | Readback CPU ms/frame |
| --- | ---: | ---: | ---: | ---: |
| 1920 × 1080 | 460 | 185 | 0.6 | 2.2 |
| 3840 × 2160 | 340 | 75 | 0.6 | 6.8 |

The serial loop measures rendering and presentation, including the GPU fence
wait in `RenderNow`. It doesn't measure display rate or compositor latency.
Stalls on `wl_buffer.release` didn't dominate these runs. Full-frame cases
copy the whole image, while button cases update only new and missed damage.

## Browser presenter: decision 98 {#decision-98}

The WebGL presenter in `gpu/backends/webgl` consumes `gpu.Sink` directly on `js/wasm`.
Each frame uses one interleaved vertex buffer, premultiplied source-over
blending and `drawArrays` ranges with GL scissoring. `Pixmap.Key` identifies
cached textures. A zero key forces a new upload.

Lines use 1px quads because the sink carries no width. Points use fans with
12 to 64 sides. The CPU converts NV12 images. `Sink.Mesh` supplies textured meshes.

With the default `gpu.TextSnap` mode, WebGL uploads text masks from Go.
With zero text-mode flags, Canvas2D rasterizes whole strings. Its glyphs can
differ from the software raster's output. If Canvas2D initialization fails,
the text callback is unavailable. Software remains the pixel reference.

## Native GL presenter: decision 100 {#decision-100}

`gpu/backends/gl` uses `purego` to load `libEGL` and `libGLESv2` on Linux.
It supports headless framebuffer readback and window surfaces on X11.
`Config.Display` takes an Xlib `Display*` from `XOpenDisplay` in `libX11.so.6`.
The xgb window ID works on that display. Release it with `XCloseDisplay`.

1. Open the display on `EGL_PLATFORM_X11_KHR`. `AttachWindow` matches the X visual
   through `EGL_NATIVE_VISUAL_ID`, creates the surface and makes it current.
2. Attach the sink with `raster.AttachSink` before drawing. This replaces
   `XPutImage`. Use physical window dimensions for resize and scale changes.
3. Call `Present` to draw the persistent RGBA8 framebuffer texture to the
   default framebuffer. GLES2 lacks `glBlitFramebuffer`, so the presenter
   flips the vertical texture coordinate on a full-screen quad and calls `eglSwapBuffers`.
4. Use `ReadSurfacePixels` to copy and read the back buffer. Call `Detach`
   to destroy the surface.

`host/x11` can select GL automatically. Force it with `RASM_GPU=gl`.
The render goroutine locks its OS thread with `runtime.LockOSThread` to
keep the context current. On swap failure, the host detaches the sink,
tears down the presenter and marks the raster dirty for software rendering.
Transparent 32-bit windows use software.

### Glyph atlases {#share-glyphs-with-vulkan}

GL and Vulkan each own a glyph atlas. Both use the same implementation.
`TextRun.Glyphs` crops coverage at each glyph's pen phase. `frame.GlyphAtlas`
packs masks into rows on pages bounded by `Config.AtlasSize`.
Each glyph uses one nearest-sampled quad at the software pen position.
Underlines, oversized glyphs, full pages, and overlapping ink require a
whole-run mask. The text callback stays available.

## Vulkan presenter: decision 101 {#decision-101}

`gpu/backends/vulkan` loads `libvulkan.so.1` through `purego` on Linux.
The headless device renders the shared `frame.Builder` stream into an offscreen
image with one pipeline, dynamic viewport and scissor, and premultiplied
source-over blending. `vkCmdCopyImageToBuffer2` returns premultiplied
`0xAARRGGBB` pixels with `0xFF` alpha for opaque pixels.

The presenter batches by texture and scissor. It changes descriptors and
scissors only when necessary and merges contiguous ranges into one `vkCmdDraw`.
`Config.VertexBytes` sets the initial mapped vertex buffer size.
Vulkan uploads premultiplied regions of its glyph atlas with
`vkCmdCopyBufferToImage2`.

### Driver requirements

Two observations on Mesa 26.3.1 with Intel's Vulkan driver `anv` explain the backend's requirements:

- `vkCmdCopyBufferToImage` faulted in blorp with an uninitialized surface
  format, and `vkCmdCopyImageToBuffer` copied nothing. Rasm requires Vulkan
  1.3 and uses the `*2` copy commands.
- The loader advertised `VK_EXT_headless_surface`, but `vkCreateHeadlessSurfaceEXT`
  returned `VK_ERROR_EXTENSION_NOT_PRESENT`. `Info.HeadlessSurface` reports
  the probe result. Offscreen readback works without the extension.

`Config.Validation` requests `VK_LAYER_KHRONOS_validation` and `VK_EXT_debug_utils`
for warnings and errors on stderr. Check `Info.Validation` because the request
has no effect if the layer is missing.

### X11 presentation {#present-on-x11}

`host/x11` tries Vulkan first. Force it with `RASM_GPU=vulkan`.
The render goroutine attaches the sink in place of `XPutImage`.
Presentation requires `VK_KHR_surface`, `VK_KHR_xlib_surface` and `VK_KHR_swapchain`.

The offscreen format matches the swapchain for byte-for-byte copies.
Rasm prefers RGBA8 and falls back to BGRA8. `Present` acquires an image in first-in, first-out mode,
copies or blits with `vkCmdCopyImage2` or `vkCmdBlitImage2`, then calls
`vkQueuePresentKHR`. Resizing recreates the swapchain.

### Wayland image export {#export-images-for-wayland}

`dmabuf_linux.go` uses `B8G8R8A8_UNORM` for the headless target to match the
Direct Rendering Manager's ARGB8888/XRGB8888 byte order.
Readback keeps the same pixel format.
At device creation, Rasm enables `VK_EXT_image_drm_format_modifier`,
`VK_KHR_external_memory_fd` and `VK_EXT_external_memory_dma_buf` when available.

`Backend.DmabufFormats` lists exportable color attachment modifiers using
`vkGetPhysicalDeviceFormatProperties2` and `vkGetPhysicalDeviceImageFormatProperties2`.
`Backend.DrmDevices` uses `VK_EXT_physical_device_drm` to report the primary
and render nodes' `dev_t` values.

`NewDmabufImages` allocates dedicated images from a modifier list and exports
memory with `vkGetMemoryFdKHR`. Each plane gets a duplicate descriptor and
the offset and stride from `vkGetImageSubresourceLayout`. Mesa's `anv` driver chose
the three-plane color control surface modifier `0x100000000000008` and also offered linear images.

`UseDmabufImage(i)` selects the next frame's target. A compatible second
render pass leaves the image in `GENERAL` layout. `EndFrame` waits up to
two seconds on the fence so the compositor can sample after `wl_surface.commit`.

`ReadFrame` returns `ErrDmabufFrame` while the frame targets an exported image.
Call `UseDmabufImage(-1)` to resume readback. A size mismatch sets
`ErrDmabufSize`. `Backend.Err` retains the frame error.

### Check rendering accuracy

The original parity runs recorded these results:

- Glyph atlas: all 3,293 edge-free pixels matched, with mean difference 0.04
  and coverage 152 versus 151.
- Triangles, lines, points, cached pixmaps and meshes: maximum edge-free
  channel difference 1, mean difference 1.9 and line centroid within one pixel.
- `TestWindow_Present/LiveX11VulkanPresent`: at 96 × 96, the worst edge-free
  difference was 2, the mean was 0.195 and 24 of 9,216 pixels exceeded tolerance.
  At 120 × 100 the worst difference was 2 and the mean was 0.168.
  After closing the presenter, the X capture matched the software raster exactly.

`ReadDmabufImage(i, dst)` asks the driver to untile an exported image for CPU
inspection. Tests import descriptors into a second Vulkan image and memory-map
linear images for exact comparison with readback. A 1080p frame took about
1.3 ms with dmabuf and 6 ms with readback.
