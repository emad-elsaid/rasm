---
title: Example Go apps built with Rasm
description: Run a task list, streaming chat or split-pane text editor in Go. Try the WebAssembly demos and inspect the source for each app.
---

# Run example apps

Try a [task list](https://rasm.emadelsaid.com/demo.html#todo) or [streaming chat](https://rasm.emadelsaid.com/demo.html#chat) in your browser.
To open the same apps on your desktop, run either command with Go 1.27.5 or later. You don't need a local clone.

```sh
go run github.com/emad-elsaid/rasm/docs/examples/todo@latest
go run github.com/emad-elsaid/rasm/docs/examples/chat@latest
```

- [Task list source](https://github.com/emad-elsaid/rasm/tree/main/docs/examples/todo): add a task, move it up, and mark it complete. The count updates as you work.
- [Chat source](https://github.com/emad-elsaid/rasm/tree/main/docs/examples/chat): send `/table` to stream a Markdown table. The app generates replies locally.

To edit files side by side, pass two existing text files to the [text editor](https://github.com/emad-elsaid/rasm/tree/main/docs/examples/editor).
Replace `README.md` and `go.mod` with your own paths:

```sh
go run github.com/emad-elsaid/rasm/docs/examples/editor@latest README.md go.mod
```

## Run from a clone

Run these commands from the repository root. Windowed demos use the
[selected host](/guide/hosts). On Linux, choose Wayland or X11.

| Demo | Shows | Display |
|---|---|---|
| `go run ./cmd/showcase` | [Widget showcase](/guide/showcase) with editors, animation, media, and custom widgets | window |
| `go run ./docs/examples/todo` | [To-do app](/guide/first-app) with task cards, reordering, and a completion count | window |
| `go run ./docs/examples/chat` | [Streaming chat](/guide/chat) with a local response generator | window |
| `go run ./docs/examples/editor README.md go.mod` | Text editor with two files open side by side | window |
| `go run ./cmd/demo -mode ui` | Configured widgets: panels, tabs, scroll, inputs, numbers, colors | window |
| `go run ./cmd/demo -mode rasm` | A raw node tree through `Context.Render` | headless |
| `go run ./cmd/demo -mode raster` | Pure `gpu` drawing: shapes, text, images, meshes | headless |
| `go run ./cmd/listdemo` | List, tree, and grid views with selection and hover | window |
| `go run ./cmd/textareademo` | Multiline text, spans, selection, and caret | window |
| `go run ./cmd/nodedemo` | Node editor with sockets, controls, and links | window |
| `go run ./cmd/menudemo` | Menus, submenus, checkboxes, a tooltip, and a pie menu | window |
| `go run ./cmd/filedemo` | File browser with a sample folder and filters | window |
| `go run ./cmd/colordemo -mode picker` | Color picker popup. Use `-mode editors` for the ramp, curve, normal ball, and histogram. | window |
| `go run ./cmd/editordemo` | Editors and templates, headless | headless |
| `go run ./cmd/screendemo` | Screen, areas, headers, sidebar, footer | window |
| `go run ./cmd/regiondemo` | Regions, sidebar tabs, canvas display list | window |
| `go run ./cmd/windowdemo` | The Rasm demo in a real window | window |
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

1. `demo -mode ui`: build widgets with struct literals.
2. `demo -mode rasm`: set widget properties directly.
3. `listdemo`: explore data views and selection.
4. `nodedemo`: try the node editor.
5. `screendemo`: explore Blender's area layout.
6. `showcase`: see the widgets together.
7. `gpudemo`: explore the rendering interface.

## Reading the source

The demos check the pixels they draw, so you can use them as integration tests:

```bash
go run ./cmd/demo -mode ui -timeout 2s -dump /tmp/ui.png
```

Open `/tmp/ui.png` and compare the image with the widget checks on standard
output. See `cmd/*` for working combinations of widgets and callbacks.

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
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region name
	label := rasm.Init(&text.Text{String: "Hello"})
	// #endregion name
	example.Show("name", 320, 120, label)
}
```

Import the widget packages the example constructs, as in any program.

2. Build the player. To build every example, run `npm run build` from `docs/`.
   To build only `hello`, run this command from the repository root:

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
standard variant returns `false`. The alternate player sets the canvas
`data-variant="alternate"` before starting Go.

`example.Show` wraps the children in a padded app. `example.Run` runs an app
you built yourself. The build generates `.wasm` files and `wasm_exec.js`.
Git ignores these files.

Each `npm run build` includes the [Showcase](/guide/showcase) from `cmd/showcase`
alongside the other examples. To build it separately, run
`go run ./cmd/docsexamples -only showcase`. To include another command,
add it to the `programs` function in `cmd/docsexamples/main.go`.
