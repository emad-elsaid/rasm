# bui-go

A faithful port of [BUI](https://github.com/ppmpreetham/BUI) to pure Go.

BUI is Blender's UI engine, decoupled from Blender: a C runtime that holds a
widget tree, lays it out, handles input by Blender's rules and draws it. This
project re-implements it in Go with **no cgo**, keeping pixel- and
behavior-fidelity with upstream where feasible.

## Quick start

Add `github.com/emad-elsaid/bui-go` to your Go module and run:

```go
package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	app := ui.New("Hello",
		widgets.Label("Hello, BUI"),
		widgets.Button("Click me", widgets.ButtonOpts{OnClick: func() { fmt.Println("clicked") }}),
	)
	defer app.Close()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

The root `ui` package provides app lifecycle and shared core helpers. Import
feature packages such as `ui/widgets` explicitly for their constructors.

## Documentation

The guide lives in [`docs/`](docs/): installation, quick start, layout, widgets,
events, data views, node editor, screens, theming and testing.

New to the library? Follow the [step-by-step to-do app tutorial](docs/guide/first-app.md).
It builds a complete app and explains the tree, callbacks, state and rendering.
Then use the [Visual Tour](docs/guide/tour.md) to explore more components.

```bash
cd docs
npm install
npm run examples
npm run dev
```

The site is built with VitePress and deployed from `docs/.vitepress/dist`.
Each `::: example` block embeds a live canvas that runs
`docs/public/examples/<name>.wasm`, loaded lazily when it nears the viewport.
`npm run build` builds the wasm modules first (needs Go); `npm run examples`
does only that step. Every started example keeps its own Go runtime and heap for the life of the page
(tens of MB each), which is why the canvases only start on approach.

## Why

- One toolchain: no CMake, no gcc, no cross-compile pain; `GOOS` just works
- GC replaces the kit's retain/release tables and the cgo handle registries
- Software, WebGL, native GL and Vulkan backends consume the same drawing stream
- It follows the same pattern as my other pure-Go rewrites (`alpm`, `stow`,
  `diffutils` in [fest](https://github.com/emad-elsaid/fest))

## Status

**Not yet at feature parity.** Windows and macOS hosts, video and audio
decoders, EXR/AVIF/JXL/HEIC images, native accessibility adapters, desktop
shell transports (tray, notifications, taskbar progress), color glyphs and
variable font axes are deferred; see the full list in
[ARCHITECTURE.md](ARCHITECTURE.md). "Done" below means the port phase is
delivered, not that every upstream capability is available.

The ten port phases are done (raster, blenlib subset, text, node tree, input,
widgets and theme, X11 host, editors, the `ui` facade, and the GPU seam). On
top of the faithful port, the Go native rework replaced the C runtime shape:
per-context renderers instead of global draw state, typed events, typed
properties, a single `Class` callback table (optional function fields) instead of the class vtable, GC-owned host
objects, and thread-safe font caches and parallel contexts (each context on its own
goroutine). The physical architecture is split: `ui/core` components, `ui/app`
lifecycle and default host wiring, kernel widget plugins (typed constructors;
each `ui` package imports the ones it builds), X11/Wayland/WASM hosts selected
explicitly through `kit/host`, and software/WebGL/native GL/Vulkan presenters
over `gpu.Sink` (software remains the pixel reference; Wayland Vulkan uses
dmabuf zero-copy with a readback fallback). Window factories, file pickers and
menu openers are configured per app or context. Accessibility hooks are
published process-wide without import side effects.
Known deviations live in [ARCHITECTURE.md](ARCHITECTURE.md).

## License

GPL-3.0-or-later. This is a translation of Blender's and BUI's GPL code, so
the port inherits the license. Blender is a trademark of the Blender
Foundation; this project is independent of both Blender and BUI.
