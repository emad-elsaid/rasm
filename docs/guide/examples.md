# Examples Tour

Feature examples use `github.com/emad-elsaid/bui-go/ui/widgets`.

Run these commands from the repository root. Windowed demos use the
[selected host](/guide/hosts): Wayland or X11 on Linux.

| Demo | Shows | Display |
|---|---|---|
| `go run ./cmd/showcase` | Kitchen sink: 13 tabs, variants, motion, editors, media, custom nodes | window |
| `go run ./cmd/demo -mode ui` | The facade: panels, tabs, scroll, inputs, numbers, colors | window |
| `go run ./cmd/demo -mode kit` | A raw node tree through `Context.Render` | headless |
| `go run ./cmd/demo -mode raster` | Pure `gpu` drawing: shapes, text, images, meshes | headless |
| `go run ./cmd/listdemo` | List, tree and grid views with selection and hover | window |
| `go run ./cmd/textareademo` | Multi-line text, spans, selection and caret | window |
| `go run ./cmd/nodedemo` | Node editor with sockets, controls and links | window |
| `go run ./cmd/menudemo` | Menus, submenus, checkboxes, tooltip and pie menu | window |
| `go run ./cmd/filedemo` | File browser with a sample folder and filters | window |
| `go run ./cmd/colordemo -mode picker` | Picker popup; use `-mode editors` for the ramp, curve, normal ball and histogram | window |
| `go run ./cmd/editordemo` | Editors and templates, headless | headless |
| `go run ./cmd/screendemo` | Screen, areas, headers, sidebar, footer | window |
| `go run ./cmd/regiondemo` | Regions, sidebar tabs, canvas display list | window |
| `go run ./cmd/windowdemo` | The kit demo in a real window | window |
| `go run ./cmd/gpudemo` | CPU raster versus the instance-stream seam | window or headless |

## Flags

Most demos accept:

```bash
-timeout 4s     # run for four seconds; 0 waits for the window to close
-dump out.png   # write the rendered frame (cmd demos)
-tab 7          # showcase: start on the Motion tab
-dump-tabs dir  # showcase: render every tab headlessly
```

Headless demos write to `/tmp/opencode/` by default.

## Suggested order

1. `demo -mode ui` — how the facade feels.
2. `demo -mode kit` — what the facade builds underneath.
3. `listdemo` — data views and selection.
4. `nodedemo` — the node editor.
5. `screendemo` — Blender's area layout.
6. `showcase` — everything together.
7. `gpudemo` — the rendering seam.

## Reading the source

The demos check pixels as well as drawing. They are useful as integration tests:

```bash
go run ./cmd/demo -mode ui -timeout 2s -dump /tmp/ui.png
```

Open the PNG and compare it with the widget checks printed on stdout. The
`cmd/*` source is also the best place to copy accurate option combinations.

## Interactive examples

Some guide pages show a highlighted code block followed by a live player. The
code is a real program under `docs/examples/<name>/main.go`, compiled to
WebAssembly. The directive imports a `// #region <name>` block from that file,
so the page shows only the usage code, not the whole program. Browsers without
WebAssembly see a short notice instead.

Add one:

1. Create `docs/examples/<name>/main.go`:

```go
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region name
	label := widgets.Label("Hello")
	// #endregion name
	example.Show("name", 320, 120, label)
}
```

Import the widget packages the example constructs, as in any program.

2. Build the player (`npm run build` does this for every example):

```bash
go run ./cmd/docsexamples -only hello # docs/public/examples/hello.wasm
```

3. Add the directive to a page:

```md
::: example name
:::
```

An optional alternate variant shares the same `.wasm` file and can select a
different `main.go` region. Use `example.Alternate()` at startup to choose the
alternate UI:

```md
::: example name alternate
:::
```

Put its code in `// #region name-alternate` in the same `main.go` file. The
standard variant returns `false`; the alternate player sets the canvas
`data-variant="alternate"` before starting Go.

`example.Show` wraps the children in a padded app. `example.Run` runs an app
you built yourself. The `.wasm` files and `wasm_exec.js` are generated and
git-ignored.

The [Showcase](/guide/showcase) is built the same way from `cmd/showcase`
(`go run ./cmd/docsexamples -only showcase`), so every `npm run build` ships it
with the other examples. A command can be added to the same page by listing it
in `extraPrograms` in `cmd/docsexamples/main.go`.
