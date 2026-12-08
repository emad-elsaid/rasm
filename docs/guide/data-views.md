# Lists, Trees, Grids and File Browsers

These components wrap Blender's indexed data views. The `kit` classes hold the
rows; the `ui` constructors map slices and callbacks onto them.

::: example data-views
:::

## List view

```go
list := ui.ListView([]string{"Cube", "Camera", "Light"}, 0, ui.ListViewOpts{
	Rows:  5,
	Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT"},
	OnChange: func(i int) {
		fmt.Println("selected", i)
	},
	OnRename: func(i int, name string) {
		fmt.Println("renamed", i, name)
	},
})
```

`Icons` is parallel to the items. `Rows` is the visible row count. Double click
or `F2` starts a rename.

Read and replace the rows with `ui.ListViewItems` and
`ui.SetListViewItems`. `ui.ListScroll` and `ui.ListEditing` report view state.

## Tree view

```go
root := ui.NewTreeItem("Scene", ui.TreeItemOpts{Icon: "SCENE_DATA", Data: "scene"},
	ui.NewTreeItem("Cube", ui.TreeItemOpts{
		Icon:    "MESH_CUBE",
		Toggles: map[string]bool{"hide": true},
	}),
	ui.NewTreeItem("Camera", ui.TreeItemOpts{Icon: "CAMERA_DATA"}),
)

tree := ui.TreeView([]*ui.TreeItem{root}, ui.TreeViewOpts{
	Rows:    8,
	Columns: []string{"hide", "render"},
	OnChange: func(it *ui.TreeItem) {
		fmt.Println("selected", it.Label())
	},
	OnToggle: func(it *ui.TreeItem, column string, value bool) {
		fmt.Println(it.Label(), column, value)
	},
	OnRename: func(it *ui.TreeItem, name string) {
		fmt.Println("renamed", name)
	},
})
```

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

```go
grid := ui.GridView([]ui.GridItem{
	{Label: "Material", Icon: "MATERIAL"},
	{Label: "Red", Color: &ui.Color{0.9, 0.2, 0.2, 1}},
}, 0, ui.GridViewOpts{
	Tile: 3,
	Rows: 2,
	OnActivate: func(i int) {
		fmt.Println("activated", i)
	},
})
```

A non-nil `Color` wins over `Icon` and draws a color tile. `Tile` is the tile
size in widget units; `Rows` is the number of tile rows of height.

```go
items := ui.GridViewItems(grid)
ui.SetGridViewItems(grid, items)
tile := ui.GridTileRect(grid, 1)
```

## File browser

```go
browser := ui.FileBrowser(home, ui.FileBrowserOpts{
	Mode:     kit.FBModeOpen,
	Multiple: true,
	Filters:  []string{"Images\t*.png *.jpg", "All Files\t*"},
	OnChange: func(dir string) {
		fmt.Println("directory", dir)
	},
	OnSubmit: func(paths []string) {
		fmt.Println("chosen", paths)
	},
})
```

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
