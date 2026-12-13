# Lists, Trees, Grids and File Browsers

Feature examples use `github.com/emad-elsaid/bui-go/ui/views`.

These components wrap Blender's indexed data views. The `kit` classes hold the
rows; the `ui` constructors map slices and callbacks onto them.

::: example data-views
:::

## List view

::: example list-basic
:::

`Icons` is parallel to the items. `Rows` is the visible row count. Double click
or `F2` starts a rename.

Read and replace the rows with `views.ListViewItems` and
`views.SetListViewItems`. `views.ListScroll` and `views.ListEditing` report view state.

## Tree view

::: example tree-basic
:::

`Data` is your payload. `Toggles` holds the per-column boolean state. Expanding
or collapsing a row reports an empty column name; it is not a toggle column.

Programmatic API:

```go
roots := views.TreeViewRoots(tree)
views.SetTreeViewRoots(tree, roots)
selected := views.SelectedTreeItem(tree)
views.SelectTreeItem(tree, root)
row := views.TreeRowAt(tree, 2)
```

## Grid view

::: example grid-basic
:::

A non-nil `Color` wins over `Icon` and draws a color tile. `Tile` is the tile
size in widget units; `Rows` is the number of tile rows of height.

```go
items := views.GridViewItems(grid)
views.SetGridViewItems(grid, items)
tile := views.GridTileRect(grid, 1)
```

## File browser

::: example file-browser
:::

Modes are `kit.FBModeOpen`, `kit.FBModeSave` and `kit.FBModeDirectory`.
Filters are `"Label\tpattern ..."` entries. The component browses in place; for
a modal dialog use `filebrowser.FileDialog` from `kit/widgets/filebrowser`,
which opens its own window and pumps it.

Read and drive it with:

```go
views.FileBrowserDirectory(browser)
views.SetFileBrowserDirectory(browser, home)
views.SetFileBrowserFile(browser, "scene.blend")
views.FileBrowserExecute(browser)
views.FileBrowserCancel(browser)
views.FileBrowserRefresh(browser)
views.FileBrowserResult(browser)
views.FileBrowserState(browser)
```

## Next

- [Node Editor](/guide/node-editor)
- [Editors and Templates](/guide/editors)
