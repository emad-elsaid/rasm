# Menus and Popovers

Feature examples use `github.com/emad-elsaid/bui-go/ui/menus`, `github.com/emad-elsaid/bui-go/ui/popover`, `github.com/emad-elsaid/bui-go/ui/widgets`.

Menus are ordinary kit popups owned by a context. The `ui/menus` package builds
the item list and wires the callbacks.

## Menu bar and pulldowns

::: example menus
:::

`MenuBar` places its menu buttons on the left and `Right` components on the
right edge. A `MenuButton` opens its popup when clicked.

## Item fields

```go
menus.MenuItem{
	Text:        "Wireframe",
	Icon:        "MESH_DATA",
	Shortcut:    "Z",
	Description: "Toggle wireframe",
	Checked:     new(true),
	Disabled:    false,
	Sub:         []menus.MenuItem{{Text: "Inner"}},
	OnClick:     func() {},
	Data:        "payload",
	Ref:         someCallable,
}
```

`Checked` is a `*bool`: nil means no checkbox, a value means a checkbox.
`Data` is passed to the owner class's `PopupPick` fallback; `Ref` is delivered as
an `EV_CALL` payload when `OnClick` is nil. `Text: "-"` is also a separator; `menus.MenuSeparator()` is
the named helper.

## Menus from code

::: example menu-open
:::

With `At == nil` the menu opens below `owner`. With no owner, use `At` or the
pointer position. `ctx.ClosePopups()` closes any open menu or popup.

## Pie menus

```go
menus.PieMenuShow(app.Ctx, []menus.MenuItem{
	{Text: "Model", OnClick: modelMode},
	{Text: "Edit", OnClick: editMode},
	{Text: "Object", OnClick: objectMode},
}, "Mode", x, y)
```

The pie opens at the given point and picks the item under the pointer.

## Popovers

A popover is a button that opens a panel with arbitrary children:

```go
settings := popover.Popover("Settings", popover.PopoverOpts{Icon: "PREFERENCES"},
	widgets.Checkbox("Wireframe", true, widgets.CheckOpts{}),
	widgets.NumberSlider("Size", 0.5, widgets.NumberOpts{}),
	widgets.Label("popover body", widgets.LabelOpts{}),
)
```

The body is a normal component tree, so it can contain lists, pickers or custom
nodes. `popover.PopoverBody(settings)` returns the body node.

::: example popover-open
:::

## Context menus

`kit.ContextItems` is the class hook for right-click menus. The facade's
components install their own where the Python binding has one. For your own
node, use `ui.On` with a `Press` handler or `kit`'s context hook and call
`menus.MenuShow`.

## Next

- [Screens and Areas](/guide/screens)
- [Images and Video](/guide/media)
