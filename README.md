# <img src="docs/public/rasm.svg" width="36" height="36" align="center" alt=""> Rasm

Rasm is a **pure-Go UI toolkit** for building interactive tools like node editors, timelines and property panels.
It brings Blender-style controls to Go without requiring cgo or a C build system.
The same widget tree can run in a desktop window, in a browser or in a headless test that checks individual pixels.

**Alpha:** The public API will change, including breaking changes. Pin a commit if you need a reproducible build.

**[Interactive documentation](https://rasm.emadelsaid.com/)** · [First app](docs/guide/first-app.md) · [Visual tour](docs/guide/tour.md) · [Contributing](CONTRIBUTING.md)

![Rasm showcase with connected nodes, a color ramp, a curve editor, a normal ball and a histogram](docs/public/showcase.png)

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
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	a := app.New()
	root := column.New(column.Opt{Padding: 18, Spacing: new(12)},
		label.New("Hello, Rasm", label.Opt{}),
		button.New("Click me", button.Opt{OnClick: func() { fmt.Println("clicked") }}),
	)
	a.NewWindow("Hello", root)
	defer a.Close()
	if err := a.Run(); err != nil {
		log.Print(err)
	}
}
```

The window shows a greeting and a button. Press **Click me** to print `clicked` in your terminal.
On macOS, open windows from `main`.

## Examples

Run these commands from the repository root. Follow the example names to read the Go source.

| Example | Run | Try it |
| --- | --- | --- |
| [Widget showcase](cmd/showcase) | `go run ./cmd/showcase -tab 6` | Open the editors pictured above. Drag a color stop or add a point to the curve. |
| [To-do list](docs/examples/todo/main.go) | `go run ./docs/examples/todo` | Add a task and mark it complete to see the completion count change. |
| [Streaming chat](docs/examples/chat) | `go run ./docs/examples/chat` | Send `/long`, then press **Stop** mid-response. The replies are simulated locally. |
| [Text editor](docs/examples/editor/main.go) | `go run ./docs/examples/editor README.md go.mod` | Open two files side by side and drag the divider to resize the panes. |

## Documentation

Start with [Build a to-do app](docs/guide/first-app.md). It takes you from an empty Go module
to a working task list, then shows how to test a button click without opening a window.

- **Arrange controls:** [Layout](docs/guide/layout.md#sizing-rules) explains how to keep a button at its natural width while a text field fills the rest of a row.
- **Connect controls:** [Events](docs/guide/events.md#silent-and-notifying-setters) shows how to update a value with or without firing `OnChange`.
- **Build a custom widget:** [Lamp](docs/guide/custom-components.md#lamp-a-minimal-custom-widget) shows how to draw a control and handle clicks. [Fireball](docs/guide/custom-components.md#fireball) shows how to display pixels from your own renderer.
- **Debug a layout:** Press **Ctrl+Shift+I** in the desktop showcase to [inspect the widget tree](docs/guide/architecture.md#inspect-a-frame).

## Platforms and rendering

| Platform | Window system | Rendering backends |
| --- | --- | --- |
| Linux | X11 or XWayland | Vulkan, OpenGL ES via EGL, software |
| Linux | Wayland | Vulkan, software |
| macOS | AppKit | Metal, software |
| Windows 10 (1703+) | Win32 | Direct3D 11, software |
| Browser | WebAssembly and canvas | WebGL, software |
| Android ARM64 | NativeActivity | Vulkan, software |
| Headless tests | No display | Software |

See [hosts and renderer selection](docs/guide/hosts.md) and [headless testing](docs/guide/testing.md).

## Status

Audio playback,
video beyond H.264 MP4, EXR/AVIF/JXL/HEIC images, native accessibility adapters,
color glyphs and variable font axes are deferred.
See [desktop shell support](docs/guide/hosts.md#desktop-shell) for platform requirements
and [Architecture](ARCHITECTURE.md) for the current design.

Blender is a trademark of the Blender Foundation. Rasm is independent of Blender and BUI.
