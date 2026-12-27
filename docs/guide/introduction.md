---
title: Is Rasm the right Go GUI toolkit for your app?
titleTemplate: false
description: Check platform support, licensing and API stability. Try Go examples for sortable tables, streaming chat, dockable editors, timelines and headless tests.
---

# Rasm for Go developers {#what-is-rasm}

Rasm is a cross-platform GUI toolkit written in pure Go. Build desktop
apps for Windows, macOS, and Linux without cgo, a C compiler, or a webview.
The same Go code can draw widgets in a browser with WebAssembly or in a test without a display.

## Match the toolkit to your app

| What your app needs | How it works | Try it |
|---|---|---|
| A desktop tool with forms and tables | Typed callbacks update Go values. Tables sort and filter records without rearranging the source slice. | [Task list](/guide/first-app) and [sortable table](/components/table) |
| A chat client or log viewer | A virtual list creates widgets for visible rows. A worker can stream data to the UI goroutine. | [Streaming chat](/guide/chat) |
| An editor with dockable panels | Split areas, move editors between them, and save the layout. | [Docking](/guide/screens) and [node editor](/components/node-editor) |
| A network inspector or animation editor | Use a timeline to show request durations in milliseconds or to scrub through animation frames. | [Timeline examples](/components/timeline) |
| A 3D viewport alongside controls | Your renderer draws the scene. Rasm handles input, clipping, and composition. | [External renderers](/guide/external-renderers) |
| Headless UI tests in Go | Render a frame in software, simulate a click, and check the callback or pixels with `go test`. | [Click a widget](/guide/testing#click-a-widget) |

## Check project requirements

- **Toolchain.** Use Go 1.27.5 or later for desktop and browser builds. [Android ARM64](/guide/android) requires Go 1.27.5.
- **Stability.** The API is in alpha. Pin a revision for reproducible builds.
- **Controls.** Rasm opens native desktop windows and draws its own widgets. It doesn't provide native platform controls or native accessibility adapters.
- **Browser.** Rasm draws to a [canvas](/guide/hosts#wasm). Use HTML controls if each field needs its own browser element.
- **Distribution.** If you distribute an app linked with Rasm, you must make its corresponding source available to recipients under `GPL-3.0-or-later`.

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
| `theme` | Palettes, presets, and named theme definitions. |

See the [component directory](/reference/components) for all constructors, or
jump to [List View](/components/list-view),
[Number Slider](/components/number-slider), or
[Color Picker](/components/color-picker).

## Choose a platform {#what-it-is-not}

The window host displays frames and delivers events. It selects a renderer
automatically, but you can [choose one explicitly](/guide/renderers).

- On Windows, `host/win32` uses Direct3D 11 or the Graphics Device Interface (GDI).
- On Linux, use `host/wayland` or `host/x11`. The X11 host also supports XWayland.
- On macOS, `host/cocoa` prefers Metal and falls back to software.
  Call `Open` or `Run` from the main goroutine.
- In a browser, `host/wasm` draws to a canvas.
- On [Android ARM64](/guide/android), use `NativeActivity`.
- For offscreen rendering, set `RASM_HOST=headless`.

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
