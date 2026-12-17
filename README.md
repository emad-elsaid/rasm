# bui-go

A faithful port of [BUI](https://github.com/ppmpreetham/BUI) to pure Go.

BUI is Blender's UI engine, decoupled from Blender: a C runtime that holds a
widget tree, lays it out, handles input by Blender's rules and draws it. This
project re-implements it in Go with **no cgo**, keeping pixel- and
behavior-fidelity with upstream where feasible.

## Quick start

Use Go 1.27.4 or newer. In a Go module, run
`go get github.com/emad-elsaid/bui-go`, save this as `main.go`, then run `go run .`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	app := ui.NewApp("Hello",
		widgets.Label("Hello, BUI"),
		widgets.Button("Click me", widgets.ButtonOpts{OnClick: func() { fmt.Println("clicked") }}),
	)
	defer app.Close()
	if err := app.Run(); err != nil {
		log.Print(err)
	}
}
```

The root `ui` package provides app lifecycle and shared core helpers. Import
feature packages such as `ui/widgets` explicitly for their constructors.
Native windows run on Linux with Wayland or X11. You can also
[render headlessly](docs/guide/testing.md) or [target the browser](docs/guide/hosts.md).

For animation, import [`kit/anim`](kit/anim) directly. Nodes implement
`anim.Target`, so you can pass them to `anim.Tween` without an adapter.
See [Animations](docs/guide/theming.md#animations) for a working example.

## Documentation

The guide lives in [`docs/`](docs/): installation, quick start, layout, widgets,
events, data views, node editor, screens, theming and testing.

New to the library? Follow the [step-by-step to-do app tutorial](docs/guide/first-app.md).
It builds a complete app and explains the tree, callbacks, state and rendering.
Then use the [Visual Tour](docs/guide/tour.md) to explore more components.

Run the [text editor](docs/examples/editor) with `go run ./docs/examples/editor`
or pass two file paths to open them side by side. Use **Ctrl+N**, **Ctrl+O**, **Ctrl+S**
and **Ctrl+Shift+S** for New, Open, Save and Save As. Split or join areas
with the icons on the right of each header. Click the filename to switch
documents, including drafts from joined areas.

```bash
cd docs
npm ci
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
- Go owns widget memory. Close apps and release motion handles when done.
- Software, WebGL, native GL and Vulkan backends consume the same drawing stream
- It follows the same pattern as my other pure-Go rewrites (`alpm`, `stow`,
  `diffutils` in [fest](https://github.com/emad-elsaid/fest))

## Status

**Not yet at feature parity.** Windows and macOS hosts, audio playback,
video beyond H.264 MP4, EXR/AVIF/JXL/HEIC images, native accessibility adapters, desktop
shell transports (tray, notifications, taskbar progress), color glyphs and
variable font axes are deferred; see the full list in
[ARCHITECTURE.md](ARCHITECTURE.md). "Done" below means the port phase is
delivered, not that every upstream capability is available.

The ten port phases are done (raster, blenlib subset, text, node tree, input,
widgets and theme, X11 host, editors, the `ui` facade, and the GPU seam).
The Go implementation uses per-context renderers, typed events, typed
properties, instance widgets embedding `kit.Base` with optional behavior interfaces, GC-owned host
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
