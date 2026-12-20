# What is Rasm?

`Rasm` is an independent pure-Go toolkit derived from [BUI](https://github.com/ppmpreetham/BUI) and Blender. It builds without cgo.

## What you get

- A widget tree (`rasm.Widget`) with panels, tabs, lists, trees, grids, color
  fields, menus, a node editor and Blender's screen/area system.
- A `rasm.Context` that lays the tree out, handles input and tracks damage.
- A CPU raster (`gpu.Raster`) that draws the same widgets as the C version.
- Window hosts (`host/x11`, `host/wayland`, `host/cocoa`, `host/win32`, `host/wasm`)
  that present the raster and deliver events.
- GPU presenters (`gpu/backends/gl`, `gpu/backends/vulkan`,
  `gpu/backends/webgl`, `gpu/backends/metal`, `gpu/backends/d3d11`); software remains the pixel reference.
- Declarative widget packages with constructors and typed callbacks, plus
  shared options and containers in `rasm`.
- Headless rendering: no display is needed to render, test or export a frame.

## Layers

| Package | Use it for |
|---|---|
| `app` | App lifecycle, windows and service wiring. |
| `widgets/*` | Feature constructors and callbacks; import the packages you use. |
| `rasm` | The widget tree, context, layout, input, window loop and themes. |
| `gpu` | The software raster, text, images, meshes and the GPU stream seam. |
| `core` | The blenlib subset: rects, colors, strings, expression evaluation. |

Use `app` for application wiring, `rasm` for layout and contexts, and `gpu` for custom drawing.
See the [component directory](/reference/components) for all constructors, or
jump to [List View](/components/list-view),
[Number Slider](/components/number-slider), or
[Color Picker](/components/color-picker).

## What it is not

- Widgets use Blender's look rather than browser styling.
- It is not cgo. The library builds with the standard Go toolchain.
- The GPU presenters are chosen automatically by host and can be forced; the
  CPU raster is the reference.
- Windows uses Win32 with Direct3D 11 or GDI. Wayland and X11/XWayland are native on Linux. On macOS the
  Cocoa host prefers Metal with software fallback. Call `Open` or `Run` from the main
  goroutine. Set `RASM_HOST=headless` for offscreen use.

## Status

The raster, text stack, widget kit, input rules, Win32, Cocoa, X11 and Wayland hosts, the
browser host and the widget API are implemented. The [architecture guide](/guide/architecture) explains how these parts fit together.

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
