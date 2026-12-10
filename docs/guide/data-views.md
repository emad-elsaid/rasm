# Lists, Trees, Grids and File Browsers

These components wrap Blender's indexed data views. The `kit` classes hold the
rows; the `ui` constructors map slices and callbacks onto them.

::: example data-views
:::

## List view

::: example list-basic
:::

`Icons` is parallel to the items. `Rows` is the visible row count. Double click
or `F2` starts a rename.

Read and replace the rows with `ui.ListViewItems` and
`ui.SetListViewItems`. `ui.ListScroll` and `ui.ListEditing` report view state.

## Tree view

::: example tree-basic
:::

`Data` is your payload. `Toggles` holds the per-column boolean state. Expanding
or collapsing a row reports an empty column name; it is not a toggle column.

Programmatic API:

```go
roots := ui.TreeViewRoots(tree)
ui.SetTreeViewRoots(tree, roots)
selected := ui.SelectedTreeItem(tree)
ui.SelectTreeItem(tree, root)
row := ui.TreeRowAt(tree, 2)
```

## Grid view

::: example grid-basic
:::

A non-nil `Color` wins over `Icon` and draws a color tile. `Tile` is the tile
size in widget units; `Rows` is the number of tile rows of height.

```go
items := ui.GridViewItems(grid)
ui.SetGridViewItems(grid, items)
tile := ui.GridTileRect(grid, 1)
```

## File browser

::: example file-browser static
:::

This example is a static render: it seeds its sample folder through `os`, and
the browser host has no filesystem, so the live WASM canvas would show an empty
directory.

Modes are `kit.FBModeOpen`, `kit.FBModeSave` and `kit.FBModeDirectory`.
Filters are `"Label\tpattern ..."` entries. The component browses in place; for
a modal dialog use `kit.FileDialog`, which opens its own window and pumps it.

Read and drive it with:

```go
ui.FileBrowserDirectory(browser)
ui.SetFileBrowserDirectory(browser, home)
ui.SetFileBrowserFile(browser, "scene.blend")
ui.FileBrowserExecute(browser)
ui.FileBrowserCancel(browser)
ui.FileBrowserRefresh(browser)
ui.FileBrowserResult(browser)
ui.FileBrowserState(browser)
```

## Next

- [Node Editor](/guide/node-editor)
- [Editors and Templates](/guide/editors)
