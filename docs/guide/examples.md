# Examples Tour

Every demo under `cmd/` is a small, runnable lesson. Start with the top rows and
work down.

| Demo | Shows | Display |
|---|---|---|
| `go run ./cmd/showcase` | Kitchen sink: 13 tabs, variants, motion, editors, media, custom nodes | X11 |
| `go run ./cmd/uidemo` | The facade: panels, tabs, scroll, inputs, numbers, colors | X11 |
| `go run ./cmd/uifull` | Lists, tree, grid, node editor, file browser, menus, popovers | X11 |
| `go run ./cmd/kitdemo` | A raw node tree through `Context.Render` | headless |
| `go run ./cmd/widgetgallery` | The kit's widget primitives and icons | headless |
| `go run ./cmd/demo` | Pure `gpu` drawing: shapes, text, images, meshes | headless |
| `go run ./cmd/listdemo` | List, tree and grid views with selection and hover | X11 |
| `go run ./cmd/textareademo` | Multi-line text, spans, selection and caret | X11 |
| `go run ./cmd/nodedemo` | Node editor with sockets, controls and links | X11 |
| `go run ./cmd/menudemo` | Menus, submenus, checkboxes, tooltip and pie menu | X11 |
| `go run ./cmd/filedemo` | File browser with a sample folder and filters | X11 |
| `go run ./cmd/colordemo` | Color swatch and picker popup | X11 |
| `go run ./cmd/coloredemo` | Ramp, curve, normal ball and histogram | X11 |
| `go run ./cmd/editordemo` | Editors and templates, headless | headless |
| `go run ./cmd/screendemo` | Screen, areas, headers, sidebar, footer | X11 |
| `go run ./cmd/uifullscreen` | Two-area screen through the facade | X11 |
| `go run ./cmd/regiondemo` | Regions, sidebar tabs, canvas display list | X11 |
| `go run ./cmd/windowdemo` | The kit demo in a real window | X11 |
| `go run ./cmd/gpudemo` | CPU raster versus the instance-stream seam | X11/headless |

## Flags

Most demos accept:

```bash
-timeout 4s     # run for four seconds; 0 waits for the window to close
-dump out.png   # write the rendered frame
-tab 7          # showcase: start on the Motion tab
-dump-tabs dir  # showcase: render every tab headlessly
```

Headless demos write to `/tmp/opencode/` by default.

## Suggested order

1. `uidemo` — how the facade feels.
2. `kitdemo` — what the facade builds underneath.
3. `listdemo` — data views and selection.
4. `nodedemo` — the node editor.
5. `screendemo` — Blender's area layout.
6. `uifull` — everything together.
7. `gpudemo` — the rendering seam.

## Reading the source

The demos check pixels as well as drawing. They are useful as integration tests:

```bash
go run ./cmd/uidemo -timeout 2s -dump /tmp/uidemo.png
```

Open the PNG and compare it with the widget checks printed on stdout. The
`cmd/*` source is also the best place to copy accurate option combinations.

## Rendered examples

Some guide pages show a highlighted code block followed by its rendered image.
The code is a real program under `docs/examples/<name>/main.go`; the image is
`docs/public/examples/<name>.png`. The directive imports a `// #region <name>`
block from that file, so the page shows only the usage code, not the whole
program.

Add one:

1. Create `docs/examples/<name>/main.go`:

```go
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region name
	label := ui.Label("Hello", ui.LabelOpts{})
	// #endregion name
	example.Show("name", 320, 120, label)
}
```

The `example` helper already blank-imports `builtin`; do not import it again in
the example.

2. Build the interactive player, or render just the PNG:

```bash
go run ./cmd/docsexamples -only name        # docs/public/examples/name.wasm
go run ./cmd/docsexamples -only name -png   # docs/public/examples/name.png
```

`npm run examples` builds every wasm player; `npm run examples:png`
regenerates every PNG. `npm run build` only bundles the files that already
exist in `docs/public/examples/`.

3. Add the directive to a page:

```md
::: example name
:::
```

For an example that cannot work in the browser (host-only filesystem access,
for instance), add `static` to show the committed PNG and skip the wasm player:

```md
::: example file-browser static
:::
```

4. Build the docs and check the image:

```bash
npm run build
```

`example.Show` wraps the children in a padded app. `example.Run` runs or renders
an app you built yourself. Both open the window when you run the program
directly, and render the PNG when `BUI_DOCS_RENDER` is set. Images are
committed, so regenerate them whenever an example changes.
