# What is bui-go?

`bui-go` is a pure-Go port of [BUI](https://github.com/ppmpreetham/BUI). BUI is
Blender's UI engine decoupled from Blender: a tree of widgets, Blender's layout
rules, Blender's input rules, and the drawing code that turns all of it into
pixels.

The Go port keeps the same tree, the same widget classes and the same drawing
pipeline. It replaces the C runtime with Go, and it builds without cgo.

## What you get

- A widget tree (`*kit.Node`) with panels, tabs, lists, trees, grids, color
  fields, menus, a node editor and Blender's screen/area system.
- A `kit.Context` that lays the tree out, handles input and tracks damage.
- A CPU raster (`gpu.Raster`) that draws the same widgets as the C version.
- An X11 window host (`kit.Window`) that presents the raster and delivers events.
- A declarative facade (`ui`) with constructors and typed callbacks.
- Headless rendering: no display is needed to render, test or export a frame.

## Layers

| Package | Use it for |
|---|---|
| `ui` | Building an application: widgets, callbacks, higher-level components. Start here. |
| `kit` | The widget tree, context, layout, input, window loop and themes. |
| `gpu` | The software raster, text, images, meshes and the GPU stream seam. |
| `core` | The blenlib subset: rects, colors, strings, expression evaluation. |

Most applications live entirely in `ui`. Drop to `kit` when you need a class
the facade does not wrap, or exact control over a context. Drop to `gpu` only
for custom drawing.

## What it is not

- It is not a browser or HTML UI toolkit. `NFHTML` widgets use Blender's look.
- It is not cgo. The library builds with the standard Go toolchain.
- The GPU backend is a seam, not a complete renderer yet. The CPU raster is the
  reference.
- Wayland is not native; XWayland works. Windows and macOS hosts are future work.

## Status

The raster, text stack, widget kit, input rules, X11 host and `ui` facade are
implemented. `ARCHITECTURE.md` tracks the per-file port and the deliberate
deviations. The upstream C source is the authority when in doubt.

## License

GPL-3.0-or-later. This is a derivative of GPL code from Blender and BUI.

## Next

- [Installation](/guide/installation)
- [Quick Start](/guide/quick-start)
- [Visual Tour](/guide/tour)
- [Mental Model](/guide/mental-model)
