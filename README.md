# <img src="docs/public/rasm.svg" width="36" height="36" align="center" alt=""> Rasm

An independent, pure-Go UI toolkit derived from [BUI](https://github.com/ppmpreetham/BUI) and Blender.
It lays out a widget tree, dispatches input and draws through software or GPU backends without cgo.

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
Import `app` for windows and `widgets/button` for buttons and `widgets/checkbox` for checkboxes.
Native windows run on [Windows](docs/guide/hosts.md#windows) with Win32, on Linux with Wayland or X11 and on macOS with
[AppKit](docs/guide/hosts.md#macos). Open macOS windows from `main`. You can also
[render headlessly](docs/guide/testing.md) or [target the browser](docs/guide/hosts.md).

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

```bash
cd docs
npm ci
npm run examples
npm run dev
```

The site is built with VitePress and deployed from `docs/.vitepress/dist`.
Each `::: example` block embeds a live canvas that runs
`docs/public/examples/<name>.wasm`, loaded lazily when it nears the viewport.
`npm run build` builds all modules in one Go invocation, then publishes
compressed copies. Unchanged modules reuse `docs/.vitepress/cache/wasm`.
`npm run examples` builds only the development modules. For one example,
run `npm run examples -- -only hello`. Every started example keeps its own Go runtime and heap for the life of the page
(tens of MB each), which is why the canvases only start on approach.

## Test dependencies

From the repository root, run `scripts/test --all` for all seven local
correctness suites on Linux x86-64. These packages are for contributors.
Building a normal app does not require Xvfb, Sway, 32-bit Mesa or a C compiler.

Use Go 1.27.5 or newer and Bash. Go's race detector needs `CGO_ENABLED=1`
and a working C compiler.

**Arch Linux** (enable `multilib` for the 32-bit tests):

```bash
sudo pacman -S --needed gcc jq dbus noto-fonts-cjk noto-fonts-emoji \
  mesa vulkan-icd-loader vulkan-swrast vulkan-validation-layers shaderc spirv-tools glslang \
  lib32-mesa lib32-libglvnd xorg-server-xvfb xorg-xauth sway wayland-utils
```

**Ubuntu** (enable `i386` for the 32-bit tests):

```bash
sudo dpkg --add-architecture i386
sudo apt update
sudo apt install build-essential jq dbus-daemon fonts-noto-cjk fonts-noto-color-emoji \
  libvulkan1 mesa-vulkan-drivers vulkan-validationlayers glslc spirv-tools glslang-tools \
  libegl1 libegl-mesa0 libgles2 libgl1-mesa-dri \
  libegl1:i386 libegl-mesa0:i386 libgles2:i386 libgl1-mesa-dri:i386 \
  xvfb xauth sway wayland-utils
```

`scripts/virtual-desktop -race` starts and stops its own Xvfb and Sway.
The native suite also needs an awake desktop with X11 (or XWayland) and
Wayland, a Vulkan 1.3 driver with DMA-BUF support, and access to `/dev/dri`
and `/dev/udmabuf`. See the [testing guide](docs/guide/testing.md#run-all-local-suites)
for individual commands and skip reporting.

To remove Xvfb and Sway **only if installed solely for testing**, use
`sudo pacman -R xorg-server-xvfb sway` on Arch or `sudo apt remove xvfb sway`
on Ubuntu. Keep Sway if it runs your desktop.

## Why

- One toolchain: no CMake, no gcc, no cross-compile pain; `GOOS` just works
- Go owns widget memory. Close apps and release motion handles when done.
- Software, WebGL, native GL, Vulkan, Metal and Direct3D 11 consume the same drawing stream.
- It follows the same pattern as my other pure-Go rewrites (`alpm`, `stow`,
  `diffutils` in [fest](https://github.com/emad-elsaid/fest))

## Status

Audio playback,
video beyond H.264 MP4, EXR/AVIF/JXL/HEIC images, native accessibility adapters,
color glyphs and variable font axes are deferred.
See [desktop shell support](docs/guide/hosts.md#desktop-shell) for platform requirements
and [Architecture](ARCHITECTURE.md) for the current design.

The Go implementation uses per-context renderers, typed events, typed
properties, instance widgets embedding `rasm.Base` with optional behavior interfaces, GC-owned host
objects, and thread-safe font caches and parallel contexts (each context on its own
goroutine). `app` wires widget trees to window hosts,
with Win32/X11/Wayland/Cocoa/WASM hosts selected
explicitly through `host`, and software/WebGL/native GL/Vulkan/Metal/D3D11 presenters
over `gpu.Sink` (software remains the pixel reference; Wayland Vulkan uses
dmabuf zero-copy with a readback fallback). File dialogs use the app's window
factory, and `menu.Bind` handles context clicks. Accessibility hooks are
published process-wide without import side effects.

## License

GPL-3.0-or-later. This is a translation of Blender's and BUI's GPL code, so
the port inherits the license. Blender is a trademark of the Blender
Foundation; this project is independent of both Blender and BUI.
