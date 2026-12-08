# Screens and Areas

Blender's editor is a screen split into areas. Each area has an editor type, a
body, a header and named regions such as a sidebar or footer.

::: example screen
:::

## A split screen

```go
viewport := ui.Area("3D Viewport",
	ui.Column(ui.StackOpts{}, ui.Label("viewport body", ui.LabelOpts{})),
	ui.AreaOpts{
		Header: []*kit.Node{
			ui.Label("View", ui.LabelOpts{}),
			ui.Separator(ui.SeparatorOpts{}),
		},
	},
)

outliner := ui.Area("Outliner",
	ui.Column(ui.StackOpts{}, ui.Label("scene tree", ui.LabelOpts{})),
	ui.AreaOpts{},
)

screen := ui.Screen(ui.ScreenOpts{
	Axis:   kit.AxisV, // left/right
	Factor: 0.3,       // the first area's share
}, viewport, outliner)
```

`AxisV` splits left/right; `AxisH` splits top/bottom. `Factor` is the first
area's share of the space.

## Regions

```go
sidebar := ui.Column(ui.StackOpts{},
	ui.Label("Properties", ui.LabelOpts{}),
)

area := ui.Area("3D Viewport",
	ui.Column(ui.StackOpts{}, ui.Label("body", ui.LabelOpts{})),
	ui.AreaOpts{},
	ui.RegionSpec{
		Node: sidebar,
		RegionOpts: ui.RegionOpts{
			Region: "sidebar",
			Side:   "right",
			Size:   ui.Ptr(220),
		},
	},
)
```

`ui.Region(node, opts)` applies the region properties to any node and returns
it. One region of each type is allowed per area; `"window"` is the main region.
Common region names are `header`, `toolbar`, `sidebar`, `footer` and `window`.
Sides are `top`, `bottom`, `left`, `right` and `float`.

Other region options: `Hidden`, `Overlap`, `Hotkey`, `Resizable`, `MaxSize`
and `OnResize(size int, hidden bool)`.

```go
ui.RegionName(node)
ui.RegionSide(node)
ui.RegionSize(node)
ui.RegionHidden(node)
ui.RegionHotkey(node)
ui.RegionResizable(node)
ui.RegionOverlap(node)
ui.RegionMaxSize(node)
```

## Side tabs and sidebar

```go
tabs := ui.SideTabs([]ui.SideTab{
	{Icon: "OBJECT_DATAMODE", Title: "Object", Page: objectPage},
	{Icon: "MODIFIER", Title: "Modifiers", Page: modifierPage},
	{Icon: "MATERIAL", Title: "Material", Page: materialPage, Group: true},
}, ui.TabsOpts{})

sidebar := ui.Sidebar([]*kit.Node{
	ui.Panel("Object", ui.PanelOpts{Category: "Object"}, objectFields),
	ui.Panel("Modifiers", ui.PanelOpts{Category: "Modifiers"}, modifierFields),
}, ui.SidebarOpts{Current: 0})
```

`SideTabs` is the icon strip; `Sidebar` groups panels under categories and
draws rotated category labels.

## Area operations

```go
ui.SplitArea(area, kit.AxisV, 0.5)
ui.JoinArea(keep, gone)
ui.CloseArea(area)
ui.DockArea(area, target, kit.DockRight, 0.5)
ui.SwapArea(a, b)
ui.MaximizeArea(area)
ui.RestoreArea(area)
ui.FocusArea(area)
```

Not every operation is meaningful in every host. Check the return value:
`SplitArea` returns a new area or nil; `JoinArea`, `CloseArea`, `DockArea`,
`SwapArea`, `FocusArea` and `RestoreArea` return bool.

## Layout persistence

```go
layout := ui.ScreenLayout(screen)
ui.SetScreenLayout(screen, layout)
```

`ScreenOpts.Saved` restores an arrangement on construction. `ScreenOpts.OnChange`
returns the layout text when the user rearranges the screen. `ScreenOpts.OnArea`
reports area notices (split, join, close, focus), and `OnWindow` fires when an
area is dragged out of the window.

## Lookup

```go
ui.ScreenAreas(screen)
ui.AreaByEditor(screen, "Outliner")
ui.AreasByEditor(screen, "3D Viewport")
ui.AreaScreen(area)
ui.AreaRegionOf(area, "sidebar")
ui.AreaFull(area)
ui.SetAreaEditor(area, "Outliner")
```

## Next

- [Images and Video](/guide/media)
- [Theming](/guide/theming)
