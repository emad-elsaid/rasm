# Rasm for Go developers {#what-is-rasm}

Use Rasm to build desktop and browser interfaces in Go. You can also render
the same widgets without a display for tests or image exports.
Rasm builds with the standard Go toolchain without cgo.

## What you get

Build a `rasm.Widget` tree with typed constructors and callbacks. Combine
panels, tabs, lists, grids, trees, color fields, and menus. For larger tools,
use the node editor or split the screen into areas as in Blender.

A `rasm.Context` arranges the widgets, handles input, and tracks which parts
of the window need redrawing. The CPU renderer, `gpu.Raster`, provides the
reference pixels for tests. For GPU rendering, `gpu/backends` provides `gl`,
`vulkan`, `webgl`, `metal`, and `d3d11`.

## Layers

| Package | Use it for |
|---|---|
| `app` | App lifecycle, windows, and services. |
| `widgets/*` | Widget constructors and callbacks. Import the packages you use. |
| `rasm` | The widget tree, context, layout, input, window loop, and themes. |
| `gpu` | Custom drawing, text, images, meshes, and rendering backends. |
| `core` | The blenlib subset: rects, colors, strings, expression evaluation. |

See the [component directory](/reference/components) for all constructors, or
jump to [List View](/components/list-view),
[Number Slider](/components/number-slider), or
[Color Picker](/components/color-picker).

## Choose a platform {#what-it-is-not}

The window host displays frames and delivers events. It selects a renderer
automatically, but you can [choose one explicitly](/guide/renderers).
Widgets use Blender's look even in the browser.

- On Windows, `host/win32` uses Direct3D 11 or the Graphics Device Interface (GDI).
- On Linux, use `host/wayland` or `host/x11`. The X11 host also supports XWayland.
- On macOS, `host/cocoa` prefers Metal and falls back to software.
  Call `Open` or `Run` from the main goroutine.
- In a browser, `host/wasm` draws to a canvas.
- For offscreen rendering, set `RASM_HOST=headless`.

## Status

All five hosts share the widget API, input handling, text stack, and raster.
The [architecture guide](/guide/architecture) explains how these parts fit together.

## License

Rasm is an independent derivative of Blender and
[`BUI`](https://github.com/ppmpreetham/BUI) under the `GPL-3.0-or-later` license.

## Next

- [Installation](/guide/installation)
- [Build a to-do app](/guide/first-app): a step-by-step tutorial
- [Quick Start](/guide/quick-start): the shortest working example
- [How the pieces fit](/guide/how-it-fits)
- [Showcase](/guide/showcase): every component family, live in your browser
- [Visual Tour](/guide/tour)
- [Mental Model](/guide/mental-model)
