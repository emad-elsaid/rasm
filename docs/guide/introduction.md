# What is bui-go?

`bui-go` is a pure-Go port of [BUI](https://github.com/ppmpreetham/BUI). BUI is
Blender's UI engine decoupled from Blender: a tree of widgets, Blender's layout
rules, Blender's input rules, and the drawing code that turns all of it into
pixels.

The Go port keeps the same tree, the same widget classes and the same drawing
pipeline. It replaces the C runtime with Go, and it builds without cgo.

## What you get

- A widget tree (`kit.Widget`) with panels, tabs, lists, trees, grids, color
  fields, menus, a node editor and Blender's screen/area system.
- A `kit.Context` that lays the tree out, handles input and tracks damage.
- A CPU raster (`gpu.Raster`) that draws the same widgets as the C version.
- Native window hosts (`kit/host/x11`, `kit/host/wayland`, `kit/host/wasm`)
  that present the raster and deliver events.
- GPU presenters (`gpu/backends/gl`, `gpu/backends/vulkan`,
  `gpu/backends/webgl`); software remains the pixel reference.
- Declarative feature packages with constructors and typed callbacks, plus
  shared options and containers in `kit`.
- Headless rendering: no display is needed to render, test or export a frame.

## Layers

| Package | Use it for |
|---|---|
| `kit/app` | App lifecycle, windows and service wiring. |
| `kit/widgets/*` | Feature constructors and callbacks; import the packages you use. |
| `kit` | The widget tree, context, layout, input, window loop and themes. |
| `gpu` | The software raster, text, images, meshes and the GPU stream seam. |
| `core` | The blenlib subset: rects, colors, strings, expression evaluation. |

Use `kit/app` for application wiring, `kit` for layout and contexts, and `gpu` for custom drawing.
See the [component directory](/reference/components) for all constructors, or
jump to [List View](/components/list-view),
[Number Slider](/components/number-slider), or
[Color Picker](/components/color-picker).

## What it is not

- Widgets use Blender's look rather than browser styling.
- It is not cgo. The library builds with the standard Go toolchain.
- The GPU presenters are chosen automatically by host and can be forced; the
  CPU raster is the reference.
- Wayland and X11/XWayland are native on Linux. Windows and macOS hosts are
  future work.

## Status

The raster, text stack, widget kit, input rules, X11 and Wayland hosts, the
browser host and the widget API are implemented. `ARCHITECTURE.md` tracks the
per-file port and the deliberate deviations. The upstream C source is the
authority when in doubt.

## License

GPL-3.0-or-later. This is a derivative of GPL code from Blender and BUI.

## Next

- [Installation](/guide/installation)
- [Build a to-do app](/guide/first-app): a step-by-step first application
- [Quick Start](/guide/quick-start): the shortest working example
- [How the pieces fit](/guide/how-it-fits)
- [Showcase](/guide/showcase): every component family, live in your browser
- [Visual Tour](/guide/tour)
- [Mental Model](/guide/mental-model)
