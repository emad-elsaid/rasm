# Menus and Popovers

Menus are ordinary kit popups owned by a context. The `ui` layer builds the
item list and wires the callbacks.

## Menu bar and pulldowns

```go
file := ui.MenuButton("File", []ui.MenuItem{
	{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: newFile},
	{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O", OnClick: openFile},
	ui.MenuSeparator(),
	{Text: "Quit", Icon: "X", OnClick: quit},
}, ui.MenuButtonOpts{})

bar := ui.MenuBar(ui.MenuBarOpts{
	Right: []*kit.Node{
		ui.Label("ready", ui.LabelOpts{}),
	},
}, file)
```

`MenuBar` places its menu buttons on the left and `Right` components on the
right edge. A `MenuButton` opens its popup when clicked.

## Item fields

```go
ui.MenuItem{
	Text:        "Wireframe",
	Icon:        "MESH_DATA",
	Shortcut:    "Z",
	Description: "Toggle wireframe",
	Checked:     ui.Checked(true),
	Disabled:    false,
	Sub:         []ui.MenuItem{{Text: "Inner"}},
	OnClick:     func() {},
	Data:        "payload",
	Ref:         someCallable,
}
```

`Checked` is a `*bool`: nil means no checkbox, a value means a checkbox.
`Data` is delivered to `OnPick`; `Ref` is delivered as an `EV_CALL` payload
when `OnClick` is nil. `Text: "-"` is also a separator; `ui.MenuSeparator()` is
the named helper.

## Menus from code

```go
ui.MenuShow(app.Ctx, nil, []ui.MenuItem{
	{Text: "One"},
	{Text: "Two"},
}, ui.MenuOpts{
	Title: "From code",
	At:    &[2]int{900, 40},
	OnPick: func(text string) {
		fmt.Println("picked", text)
	},
})
```

With `At == nil` the menu opens below `owner`. With no owner, use `At` or the
pointer position. `ctx.ClosePopups()` closes any open menu or popup.

## Pie menus

```go
ui.PieMenuShow(app.Ctx, []ui.MenuItem{
	{Text: "Model", OnClick: modelMode},
	{Text: "Edit", OnClick: editMode},
	{Text: "Object", OnClick: objectMode},
}, "Mode", x, y)
```

The pie opens at the given point and picks the item under the pointer.

## Popovers

A popover is a button that opens a panel with arbitrary children:

```go
settings := ui.Popover("Settings", ui.PopoverOpts{Icon: "PREFERENCES"},
	ui.Checkbox("Wireframe", true, ui.CheckOpts{}),
	ui.NumberSlider("Size", 0.5, ui.NumberOpts{}),
	ui.Label("popover body", ui.LabelOpts{}),
)
```

The body is a normal component tree, so it can contain lists, pickers or custom
nodes. `ui.PopoverBody(popover)` returns the body node.

## Context menus

`kit.ContextItems` is the class hook for right-click menus. The facade's
components install their own where the Python binding has one. For your own
node, use `ui.On` with a `Press` handler or `kit`'s context hook and call
`ui.MenuShow`.

## Next

- [Screens and Areas](/guide/screens)
- [Images and Video](/guide/media)
