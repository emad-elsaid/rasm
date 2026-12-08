# Examples Tour

Every demo under `cmd/` is a small, runnable lesson. Start with the top rows and
work down.

| Demo | Shows | Display |
|---|---|---|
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
