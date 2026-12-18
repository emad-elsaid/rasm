# bui-go

An independent, pure-Go UI toolkit derived from [BUI](https://github.com/ppmpreetham/BUI) and Blender.
It lays out a widget tree, dispatches input and draws through software or GPU backends without cgo.

## Quick start

Use Go 1.27.5 or newer. In a Go module, run
`go get github.com/emad-elsaid/bui-go`, save this as `main.go`, then run `go run .`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	app := app.NewApp("Hello",
		label.New("Hello, BUI", label.Opt{}),
		button.New("Click me", button.Opt{OnClick: func() { fmt.Println("clicked") }}),
	)
	defer app.Close()
	if err := app.Run(); err != nil {
		log.Print(err)
	}
}
```

Constructors return concrete widget pointers. Containers accept any `kit.Widget`.
Import `kit/app` for windows and `kit/widgets/button` for buttons and `kit/widgets/checkbox` for checkboxes.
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
Run `go run ./cmd/inspector` to select widgets, inspect layout and step through a transition.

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

Windows and macOS hosts, audio playback,
video beyond H.264 MP4, EXR/AVIF/JXL/HEIC images, native accessibility adapters, desktop
shell transports (tray, notifications, taskbar progress), color glyphs and
variable font axes are deferred. See [Architecture](ARCHITECTURE.md) for the current design.

The Go implementation uses per-context renderers, typed events, typed
properties, instance widgets embedding `kit.Base` with optional behavior interfaces, GC-owned host
objects, and thread-safe font caches and parallel contexts (each context on its own
goroutine). `kit/app` wires widget trees to window hosts,
with X11/Wayland/WASM hosts selected
explicitly through `kit/host`, and software/WebGL/native GL/Vulkan presenters
over `gpu.Sink` (software remains the pixel reference; Wayland Vulkan uses
dmabuf zero-copy with a readback fallback). File dialogs use the app's window
factory, and `menu.Bind` handles context clicks. Accessibility hooks are
published process-wide without import side effects.

## License

GPL-3.0-or-later. This is a translation of Blender's and BUI's GPL code, so
the port inherits the license. Blender is a trademark of the Blender
Foundation; this project is independent of both Blender and BUI.
