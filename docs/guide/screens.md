# Screens and Areas

Feature examples use `github.com/emad-elsaid/bui-go/ui/screen`, `github.com/emad-elsaid/bui-go/ui/widgets`.

Blender's editor is a screen split into areas. Each area has an editor type, a
body, a header and named regions such as a sidebar or footer.

::: example screen
:::

## A split screen

```go
viewport := screen.Area("3D Viewport",
	ui.Column(widgets.Label("viewport body", widgets.LabelOpts{})),
	screen.AreaOpts{
		Header: []*kit.Node{
			widgets.Label("View", widgets.LabelOpts{}),
			widgets.Separator(widgets.SeparatorOpts{}),
		},
	},
)

outliner := screen.Area("Outliner",
	ui.Column(widgets.Label("scene tree", widgets.LabelOpts{})),
	screen.AreaOpts{},
)

workspace := screen.Screen(screen.ScreenOpts{
	Axis:   screen.AxisV, // left/right
	Factor: 0.3,       // the first area's share
}, viewport, outliner)
```

`AxisV` splits left/right; `AxisH` splits top/bottom. `Factor` is the first
area's share of the space.

## Regions

```go
sidebar := ui.Column(widgets.Label("Properties"))

area := screen.Area("3D Viewport",
	ui.Column(widgets.Label("body", widgets.LabelOpts{})),
	screen.AreaOpts{},
	screen.RegionSpec{
		Node: sidebar,
		RegionOpts: screen.RegionOpts{
			Region: "sidebar",
			Side:   "right",
			Size:   new(220),
		},
	},
)
```

`screen.Region(node, opts)` applies the region properties to any node and returns
it. One region of each type is allowed per area; `"window"` is the main region.
Common region names are `header`, `toolbar`, `sidebar`, `footer` and `window`.
Sides are `top`, `bottom`, `left`, `right` and `float`.

Other region options: `Hidden`, `Overlap`, `Hotkey`, `Resizable`, `MaxSize`
and `OnResize(size int, hidden bool)`.

```go
screen.RegionName(node)
screen.RegionSide(node)
screen.RegionSize(node)
screen.RegionHidden(node)
screen.RegionHotkey(node)
screen.RegionResizable(node)
screen.RegionOverlap(node)
screen.RegionMaxSize(node)
```

## Side tabs and sidebar

::: example sidetabs
:::

`SideTabs` is the icon strip; `Sidebar` groups panels under categories and
draws rotated category labels.

## Area operations

```go
screen.SplitArea(area, screen.AxisV, 0.5)
screen.JoinArea(keep, gone)
screen.CloseArea(area)
screen.DockArea(area, target, screen.DockRight, 0.5)
screen.SwapArea(a, b)
screen.MaximizeArea(area)
screen.RestoreArea(area)
screen.FocusArea(area)
```

Not every operation is meaningful in every host. Check the return value:
`SplitArea` returns a new area or nil; `JoinArea`, `CloseArea`, `DockArea`,
and `SwapArea` return bool. `FocusArea` and `RestoreArea` return nothing.

## Layout persistence

```go
layout := screen.ScreenLayout(workspace)
screen.SetScreenLayout(workspace, layout)
```

`ScreenOpts.Saved` restores an arrangement on construction. `ScreenOpts.OnChange`
returns the layout text when the user rearranges the screen. `ScreenOpts.OnArea`
reports area notices (split, join, close, focus), and `OnWindow` fires when an
area is dragged out of the window.

## Lookup

```go
screen.ScreenAreas(workspace)
screen.AreaByEditor(workspace, "Outliner")
screen.AreasByEditor(workspace, "3D Viewport")
screen.AreaScreen(area)
screen.AreaRegionOf(area, "sidebar")
screen.AreaFull(area)
screen.SetAreaEditor(area, "Outliner")
```

## Next

- [Images and Video](/guide/media)
- [Theming](/guide/theming)
