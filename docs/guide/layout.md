# Layout

Layout is a tree of containers. The kit decides each child's width and height
from its natural size and its weight, then arranges the children in order.

::: example layout
:::

## Columns and rows

```go
root := ui.Column(ui.StackOpts{Padding: 12, Spacing: ui.Ptr(8)},
	ui.Label("Name", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
	ui.Row(ui.StackOpts{},
		ui.Button("OK", ui.ButtonOpts{}),
		ui.Button("Cancel", ui.ButtonOpts{}),
	),
)
```

A column stacks children vertically. A row places them horizontally. `Padding`
is inside the container; `Spacing` is the gap between children in pixels.

## Sizing rules

Every component has `Opts` embedded, so these fields are available everywhere:

| Field | Meaning |
|---|---|
| `Weight` | Share of the spare space in a row or column. `0` keeps the kit default of 1. |
| `Fixed` | Ask for the natural size instead of sharing space (weight 0). |
| `Fill` | Grow into the spare height of a column. |
| `Disabled` | Start disabled. |
| `Hidden` | Start hidden. |

A typical form row gives the label its natural width and lets the field grow:

```go
ui.Row(ui.StackOpts{},
	ui.Label("File", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
	ui.TextField("", "scene.blend", ui.TextOpts{}),
)
```

## Panels, tabs and scroll views

```go
body := ui.Column(ui.StackOpts{},
	ui.Label("Body content", ui.LabelOpts{}),
)

panel := ui.Panel("Settings", ui.PanelOpts{Collapsed: false}, body)

tabs := ui.Tabs([]ui.Tab{
	{Title: "Object", Page: ui.Column(ui.StackOpts{}, ui.Label("Object", ui.LabelOpts{}))},
	{Title: "Modifiers", Page: ui.Column(ui.StackOpts{}, ui.Label("Modifiers", ui.LabelOpts{}))},
}, ui.TabsOpts{})

scroll := ui.ScrollView(
	ui.Column(ui.StackOpts{},
		ui.Label("row 1", ui.LabelOpts{}),
		ui.Label("row 2", ui.LabelOpts{}),
		ui.Label("row 3", ui.LabelOpts{}),
		ui.Label("row 4", ui.LabelOpts{}),
	),
	ui.ScrollOpts{Rows: ui.Ptr(2.0)},
)
```

`Panel` has a header, a collapsible body and an optional pin. `Tabs` shows one
page at a time. `ScrollView` gives a fixed viewport to a taller child.

## Splits and grids

```go
left := ui.Column(ui.StackOpts{}, ui.Label("left", ui.LabelOpts{}))
right := ui.Column(ui.StackOpts{}, ui.Label("right", ui.LabelOpts{}))
split := ui.Split(left, right, ui.Ptr(0.35), ui.StackOpts{})

grid := ui.Grid(ui.GridOpts{Columns: ui.Ptr(3)},
	ui.Label("a", ui.LabelOpts{}),
	ui.Label("b", ui.LabelOpts{}),
	ui.Label("c", ui.LabelOpts{}),
	ui.Label("d", ui.LabelOpts{}),
)
```

`Split` takes a factor in `0..1`; `0.35` gives the left side 35% of the space.
`Grid` wraps children into a fixed number of columns.

## Boxes and alignment

`ui.Box` is a padded column with the theme's box background. `Align` joins the
children into one block instead of spreading them:

```go
ui.Column(ui.StackOpts{Align: true},
	ui.Button("One", ui.ButtonOpts{}),
	ui.Button("Two", ui.ButtonOpts{}),
)
```

## Units

Blender's UI is built on a theme unit:

```go
unit := kit.Unit() // 18 at scale 1, plus DPI padding
```

Most `Size`, `Rows` and `Height` options are expressed in widget units, not
pixels. `kit.SetScale` changes the unit and triggers a relayout.

## Next

- [Widgets](/guide/widgets)
- [Events and State](/guide/events)
