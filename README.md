# <img src="docs/public/rasm.svg" width="36" height="36" align="center" alt=""> Rasm

Rasm is a **pure-Go UI toolkit** for building interactive tools like node editors, timelines and property panels.
It brings Blender-style controls to Go without requiring cgo or a C build system.
The same widget tree can run in a desktop window, in a browser or in a headless test that checks individual pixels.

**Alpha:** The public API will change, including breaking changes. Pin a commit if you need a reproducible build.

**[Interactive documentation](https://www.emadelsaid.com/rasm/)** · [First app](docs/guide/first-app.md) · [Visual tour](docs/guide/tour.md) · [Contributing](CONTRIBUTING.md)

![Rasm showcase with connected nodes, a color ramp, a curve editor, a normal ball and a histogram](docs/public/showcase.png)

Run `go run ./cmd/showcase -tab 6` from a clone to try these editors.

**License for application developers:** Rasm derives from Blender through [BUI](https://github.com/ppmpreetham/BUI)
and inherits the GNU GPL. Rasm uses [GPL-3.0-or-later](LICENSE).
If you distribute an application linked with Rasm, you must distribute the combined work under the GPL
and make its corresponding source available to recipients. See [third-party notices](THIRD_PARTY_NOTICES.md).

## Quick start

Use Go 1.27.5 or newer. In a Go module, run
`go get github.com/emad-elsaid/rasm`, save this as `main.go`, then run `go run .`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	a := app.New()
	a.NewWindow("Hello",
		label.New("Hello, Rasm", label.Opt{}),
		button.New("Click me", button.Opt{OnClick: func() { fmt.Println("clicked") }}),
	)
	defer a.Close()
	if err := a.Run(); err != nil {
		log.Print(err)
	}
}
```

Constructors return concrete widget pointers. Containers accept any `rasm.Widget`.
On macOS, open windows from `main`.

## Platforms and rendering

| Platform | Window system | Rendering backends |
| --- | --- | --- |
| Linux | X11 or XWayland | Vulkan, OpenGL ES via EGL, software |
| Linux | Wayland | Vulkan, software |
| macOS | AppKit | Metal, software |
| Windows 10 (1703+) | Win32 | Direct3D 11, software |
| Browser | WebAssembly and canvas | WebGL, software |
| Android ARM64 (experimental) | NativeActivity | Software |
| Headless tests | No display | Software |

See [hosts and renderer selection](docs/guide/hosts.md) and [headless testing](docs/guide/testing.md).

## Examples

For animation, import [`anim`](anim) directly. Nodes implement
`anim.PlaybackTarget`, so you can pass them to `anim.Tween` without an adapter.
See [Animations](docs/guide/theming.md#animations) for a working example.

Run `go run ./docs/examples/chat` for a [streaming chat demo](docs/guide/chat.md)
with a simulated provider, Markdown responses and a searchable command palette.

## Documentation

The guide lives in [`docs/`](docs/): installation, quick start, layout, widgets,
events, data views, node editor, screens, theming and testing.

New to the library? Follow the [step-by-step to-do app tutorial](docs/guide/first-app.md).
It builds a complete app and explains the tree, callbacks, state and rendering.
Then use the [Visual Tour](docs/guide/tour.md) to explore more components.
Run `go run ./cmd/showcase` and press Ctrl+Shift+I to [inspect the running window](docs/guide/architecture.md#inspect-a-frame).
Open **Creative** (`go run ./cmd/showcase -tab 14`) for linked animation editors, transform tools, multi-object properties and image scopes.
Open **Workspace** (`go run ./cmd/showcase -tab 15`) for code review, task logs, virtual history and a viewport fallback.

Run the [text editor](docs/examples/editor) with `go run ./docs/examples/editor`
or pass two file paths to open them side by side. Use **Ctrl+N**, **Ctrl+O**, **Ctrl+S**
and **Ctrl+Shift+S** for New, Open, Save and Save As. Split or join areas
with the icons on the right of each header. Click the filename to switch
documents, including drafts from joined areas.

## Status

Audio playback,
video beyond H.264 MP4, EXR/AVIF/JXL/HEIC images, native accessibility adapters,
color glyphs and variable font axes are deferred.
See [desktop shell support](docs/guide/hosts.md#desktop-shell) for platform requirements
and [Architecture](ARCHITECTURE.md) for the current design.

Blender is a trademark of the Blender Foundation. Rasm is independent of Blender and BUI.
