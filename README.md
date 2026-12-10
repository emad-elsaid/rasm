# bui-go

A faithful port of [BUI](https://github.com/ppmpreetham/BUI) to pure Go.

BUI is Blender's UI engine, decoupled from Blender: a C runtime that holds a
widget tree, lays it out, handles input by Blender's rules and draws it. This
project re-implements it in Go with **no cgo**, keeping pixel- and
behavior-fidelity with upstream where feasible.

## Documentation

The guide lives in [`docs/`](docs/): installation, quick start, layout, widgets,
events, data views, node editor, screens, theming and testing.

New to the library? Start with the **Visual Tour**: one label, then one new
concept per step, every step with its source and rendered image.

```bash
cd docs
npm install
npm run dev
```

The site is built with VitePress and deployed from `docs/.vitepress/dist`.
Each `::: example` block embeds a live canvas that runs
`docs/public/examples/<name>.wasm`, loaded lazily when it nears the viewport.
Build the wasm modules and copy the toolchain's `wasm_exec.js` with
`npm run examples` (needs Go) before `npm run build`; `npm run examples:png`
still renders the static `docs/public/examples/<name>.png` fallbacks. Every
started example keeps its own Go runtime and heap for the life of the page
(tens of MB each), which is why the canvases only start on approach.

## Why

- One toolchain: no CMake, no gcc, no cross-compile pain; `GOOS` just works
- GC replaces the kit's retain/release tables and the cgo handle registries
- Long horizon: a GPU backend drawing the same instance stream as the raster
- It follows the same pattern as my other pure-Go rewrites (`alpm`, `stow`,
  `diffutils` in [fest](https://github.com/emad-elsaid/fest))

## Status

The ten port phases are done (raster, blenlib subset, text, node tree, input,
widgets and theme, X11 host, editors, the `ui` facade, and the GPU seam). On
top of the faithful port, the Go native rework replaced the C runtime shape:
per-context renderers instead of global draw state, typed events, typed
properties, a `Behaviour` interface instead of the class vtable, GC-owned host
objects, and thread-safe font caches and parallel contexts (each context on its own
goroutine). The physical architecture is split: `ui/core` plus widget packages,
kernel widget plugins wired through `builtin`, X11/Wayland/WASM hosts behind one
factory, and software/WebGL/native GL/Vulkan presenters over `gpu.Sink` (software
remains the pixel reference; Vulkan on Wayland is blocked by the pure-Go client).
Known deviations live in [ARCHITECTURE.md](ARCHITECTURE.md).

## License

GPL-3.0-or-later. This is a translation of Blender's and BUI's GPL code, so
the port inherits the license. Blender is a trademark of the Blender
Foundation; this project is independent of both Blender and BUI.
