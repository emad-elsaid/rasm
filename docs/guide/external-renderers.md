# Embedding an external renderer

Use `widgets/viewport` when a library can draw into a target supplied by
the app. Rasm owns the window, event loop, color target, and presentation.
Your renderer owns the scene, camera, lighting, depth buffer, and draw commands.
One callback can draw many objects, including shadow and post-processing passes.

Try the [Suzanne example](https://github.com/emad-elsaid/rasm/tree/main/cmd/viewport)
with `go run ./cmd/viewport`. On Linux, run with `RASM_GPU=gl` or
`RASM_GPU=vulkan` to exercise a specific adapter. The [live demo](/guide/renderers#native-gpu-targets-in-widgets)
uses WebGL.

## Choose the integration path

Ask whether the library can **render one frame without opening a window,
creating a separate device, or presenting**.

- **Yes:** use `viewport.Opt.Render` with a compatible backend. The result stays on the GPU.
- **Only with its own device:** check that one device can export textures,
  the other can import them, and both can synchronize access.
  Rasm has no portable foreign-texture importer. A texture ID
  or pointer from another device isn't sufficient.
- **It produces CPU pixels:** use an image widget or draw a `gpu.Pixmap`.
  GPU readback works only if the library exposes it, and adds a transfer per frame.

These are integration strategies, not bundled adapters:

| Library | What to connect or check |
|---|---|
| `go-gl/gl` | On Linux, check the binding against the actual OpenGL ES version. Resolve functions while the widget context is current. A desktop-only GL profile isn't interchangeable with OpenGL ES. |
| `vulkan-go` | Use a binding that can borrow Rasm's instance and device, load their dispatch functions and record into the supplied primary command buffer. Check enabled extensions before creating resources. |
| `g3n/engine` | Separate scene updates from the window loop. Check the renderer's GL profile and whether it can draw to a supplied framebuffer instead of framebuffer zero. Otherwise use the scene data with a compatible renderer. |
| `raylib-go` | Check whether the selected backend can initialize graphics without `InitWindow`, draw offscreen, and flush its batch without swapping. Otherwise export an image from a separately managed renderer. |
| Ebitengine | Its normal game loop owns graphics and presentation. If using that loop separately, transfer completed CPU images through a supported readback path. An `ebiten.Image` isn't a Rasm target. |
| `wgpu` / WebGPU | Check for native interop with the exact device and resource types. You can't bind a WebGPU texture directly to Rasm's WebGL context. Use a staging buffer and CPU pixels if needed. |

## Connect a renderer

Import `github.com/emad-elsaid/rasm/widgets/viewport`. For a stateless
renderer, `viewport.New(viewport.Opt{Render: draw})` is enough. For an animated
scene, connect the app's update and cleanup functions too:

```go
var view *viewport.Viewport
view = viewport.New(viewport.Opt{
    Render: scene.Render,
    Close:  scene.Close,
    OnFrame: func() {
        scene.Advance()
        view.InvalidateContent()
        view.Invalidate()
        view.RequestFrame(time.Second / 60)
    },
    OnWheel: func(e *input.Event) int {
        scene.Zoom(e.WheelY)
        view.InvalidateContent()
        view.Invalidate()
        return 1
    },
})
```

Your app provides `scene`. `OnFrame` runs after first layout, resize,
and explicit frame requests. Stop requesting frames when idle.
`InvalidateContent()` marks the scene for rendering. `Invalidate()` requests
paint without layout and reuses the texture if the scene hasn't changed.
Calling `Redraw()` on the viewport, an ancestor, or the context refreshes
both the layout and the scene.

`OnPress`, `OnMove`, and `OnRelease` receive widget-local `Lx` and `Ly`. A press
focuses a viewport with `OnKey`. Return zero for unhandled input.

### Linux adapter for OpenGL ES {#opengl-es-example}

This Linux adapter accepts a drawing function from your app. The
function receives the name and physical size of the bound framebuffer.
Put backend imports in platform-specific files such as `render_linux.go`.

```go
import (
    "github.com/emad-elsaid/rasm/gpu"
    "github.com/emad-elsaid/rasm/gpu/backends/gl"
)

func renderGL(draw func(fbo uint32, width, height int) error) gpu.RenderFunc {
    return func(ctx gpu.Context) error {
        c, ok := ctx.(*gl.Context)
        if !ok {
            return gpu.ErrNoDevice
        }
        w, h := c.Target().Size()
        return draw(c.Framebuffer(), w, h)
    }
}
```

Use `Render: renderGL(draw)` in the options. Resolve native functions with
`c.Device().(*gl.Device).ProcAddr` if needed. Set required graphics state on
each call, attach your own depth buffer if needed, and write a complete
premultiplied color image. Recheck size and attachment identity each frame.
Don't swap buffers, release Rasm handles, or retain `ctx` after returning.

### Vulkan and other command APIs

On Linux a renderer can instead accept a recording function:

```go
func renderVK(record func(cmd, view uint64, w, h int) error) gpu.RenderFunc {
    return func(ctx gpu.Context) error {
        c, ok := ctx.(*vulkan.Context)
        if !ok {
            return gpu.ErrNoDevice
        }
        w, h := c.Target().Size()
        return record(c.CommandBuffer(), c.ImageView(), w, h)
    }
}
```

Import `github.com/emad-elsaid/rasm/gpu/backends/vulkan`. Record into
the already recording command buffer. The `RGBA8 UNORM` image uses unsigned
normalized values for its four 8-bit channels. It begins and
ends in `GENERAL`. End your render pass, leaving the command buffer open
for Rasm. For Metal, D3D11 and WebGL see the
[native callback contract](/guide/renderers#native-callback-contract).

## Resource lifetime

Create device resources lazily in `Render(ctx gpu.Context) error`. Use one
renderer instance per viewport unless the library explicitly supports sharing.
On device replacement, shutdown or `view.Destroy()`, the widget calls `Close`
for its old target. Detach the old resources immediately and schedule their
release on the old device. If your app owns `Scene`, implement `Close` like this:

```go
func (s *Scene) Close(d gpu.Device) {
    if old := s.renderer; old != nil {
        s.renderer = nil
        d.Retire(old.Close)
    }
}
```

Register `app.Ctx.OnFree(view.Destroy)` if the context can close before the
device. Keep widget changes and GPU calls on the owning goroutine.
If rendering fails, the viewport retries on the next paint. `Fallback`
receives the error and can draw inside the clipped widget rectangle.
Without a fallback, the viewport leaves the area unpainted.

## CPU images and software fallback

For a renderer that only returns pixels, omit `Render` and use `Fallback`
on both GPU and software hosts. Given a completed `*gpu.Pixmap` called `frame`:

```go
view := viewport.New(viewport.Opt{
    Fallback: func(rd *rasm.Renderer, r image.Rectangle, _ error) {
        if frame != nil {
            rd.R.DrawImage(float32(r.Min.X), float32(r.Min.Y),
                float32(r.Dx()), float32(r.Dy()), frame, nil, 1, 0)
        }
    },
})
```

For `gpu.PixmapARGB`, supply premultiplied `0xAARRGGBB` pixels in `PX` and
set `W`, `H` and `Format`. Publish a new immutable frame on the UI goroutine.
With only `Fallback`, call `view.Invalidate()`. Each paint reads the current frame.
If `Render` also uses the frame, call `view.InvalidateContent()` before
`view.Invalidate()` to refresh the retained texture.
