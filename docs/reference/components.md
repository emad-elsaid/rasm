# Component Index

Every constructor returns a `*kit.Node`. Run `go doc` on the owning package
(`ui/widgets`, `ui/views`, `ui/editors`, ...) for the full signature and options.

## App and plumbing

| API | Purpose |
|---|---|
| `New(title, children...)` | App with the default size and options |
| `NewWith(title, size, opts, children...)` | Root column, context, `Bind`, window runner |
| `App.Run`, `App.RunFor` | Open and run the window loop |
| `App.Open`, `App.Close` | Window lifecycle |
| `App.Render`, `App.RenderRaster` | Draw with or without a window |
| `Bind(ctx)`, `Unbind(ctx)` | Install or remove the facade dispatcher |
| `On(node, Handlers)` | Raw kit event handlers |
| `Click(node)` | Invoke a node's click callback |
| `new(value)` | Builtin pointer for an optional option field |

## Layout

| API | Purpose |
|---|---|
| `Column(opts, children...)` | Vertical stack |
| `Row(opts, children...)` | Horizontal stack |
| `Box(opts, children...)` | Padded box background |
| `Grid(opts, children...)` | Fixed-column grid |
| `Split(left, right, factor, opts)` | Two panes with a draggable divider |
| `Panel(title, opts, children...)` | Collapsible panel with a header |
| `Tabs(pages, opts)` | Tabbed pages |
| `SideTabs(pages, opts)` | Icon tab strip for a sidebar |
| `Sidebar(panels, opts)` | Category tabs plus panels |
| `ScrollView(child, opts)` | Fixed-height viewport |
| `Separator(opts)`, `Spacer(opts)` | Dividers and empty space |
| `Canvas(opts)` | Empty custom drawing node |

## Leaves

| API | Purpose |
|---|---|
| `Label(text, opts)` | Static text and optional icon |
| `Button(text, opts)` | Operator button |
| `IconButton(icon, opts)` | Icon-only button |
| `Checkbox(label, value, opts)` | Checkbox |
| `Toggle(label, value, opts)` | Toggle switch |
| `Decorator(value, opts)` | Checkmark without a box |
| `NumberField(label, value, opts)` | Numeric field |
| `NumberSlider(label, value, opts)` | Numeric slider |
| `Int(label, value, opts)` | Integer field |
| `Num(label, value, opts)` | Generic numeric field |
| `TextField(label, value, opts)` | Single-line text |
| `TextArea(value, opts)` | Multi-line text |
| `SearchField(value, opts)` | Search box |
| `HotkeyField(label, value, opts)` | Shortcut capture field |
| `Dropdown(label, items, value, opts)` | Dropdown menu |
| `EnumRow(label, items, value, opts)` | Inline enum buttons |
| `ColorSwatch(label, value, opts)` | Compact color field |
| `ColorPicker(label, value, opts)` | Full color picker popup |
| `Progress(value, opts)` | Progress bar |
| `Meter(value, opts)` | Threshold meter |
| `Scrollbar(opts)` | Standalone scrollbar |

## Data views

| API | Purpose |
|---|---|
| `ListView(items, value, opts)` | Blender UI list |
| `TreeView(roots, opts)` | Outliner tree |
| `GridView(items, value, opts)` | Preview tiles |
| `FileBrowser(directory, opts)` | Embedded file browser |
| `NewTreeItem(label, opts, children...)` | Tree row |

## Node editor

| API | Purpose |
|---|---|
| `GraphNode(title, opts)` | Node with sockets and controls |
| `NodeEditor(nodes, opts)` | Pan/zoom canvas with links |
| `NodeEditorAddNode`, `RemoveNode`, `Replace` | Edit the node set |
| `SetNodeEditorLinks`, `NodeEditorLinks` | Edit/read links |

## Editors and templates

| API | Purpose |
|---|---|
| `ColorRamp(stops, opts)` | Gradient ramp editor |
| `CurveMapping(points, opts)` | Curve editor |
| `NormalBall(label, value, opts)` | Normal direction ball |
| `Histogram(bins, opts)` | Histogram display |
| `IDSelector(items, value, opts)` | Data-block selector |
| `PathField(label, value, opts)` | Path with a browse button |

## Menus and popovers

| API | Purpose |
|---|---|
| `MenuBar(opts, menus...)` | Header menu bar |
| `MenuButton(text, items, opts)` | Pulldown menu button |
| `MenuShow(ctx, owner, items, opts)` | Open a menu from code |
| `PieMenuShow(ctx, items, title, x, y)` | Open a pie menu |
| `Popover(text, opts, children...)` | Button with a floating body |
| `MenuSeparator()` | Separator item |

## Screens

| API | Purpose |
|---|---|
| `Screen(opts, areas...)` | Split area layout |
| `Area(editor, body, opts, regions...)` | One editor area |
| `Region(node, opts)` | Named area region |
| `TwoAreaScreen(opts, first, second)` | Common two-pane screen |
| `SplitArea`, `JoinArea`, `CloseArea`, `DockArea` | Area operations |
| `ScreenLayout`, `SetScreenLayout` | Persist the arrangement |

## Media

| API | Purpose |
|---|---|
| `Image(src, opts)` | Image or animated image |
| `Video(src, opts)` | Video player and controls |
| `SetImageSource`, `SetImageFrame` | Change image state |
| `VideoPlay`, `VideoPause`, `VideoSeek` | Drive the player |

## Reading more

```bash
go doc ./ui
go doc ./ui ButtonOpts
go doc ./kit
```
