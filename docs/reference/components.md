# Component Index

Use the [Components catalog](/components/label) for a browsable component reference. Every entry below links to its component page; constructor names match the current Go API.
To build a custom widget, see the [Widget Plugins guide](/guide/plugins).
For a runnable gallery, see [Custom Components](/guide/custom-components).

## Inputs

| Component | Go constructor | Purpose |
|---|---|---|
| [Label](/components/label) | `widgets.Label(text, options...)` | Static text and optional icon |
| [Button](/components/button) | `widgets.Button(text, options...)` | Operator button |
| [Icon Button](/components/icon-button) | `widgets.IconButton(icon, options...)` | Icon-only button |
| [Checkbox](/components/checkbox) | `widgets.Checkbox(label, value, options...)` | Checkbox |
| [Toggle](/components/toggle) | `widgets.Toggle(label, value, options...)` | Toggle switch |
| [Decorator](/components/decorator) | `widgets.Decorator(value, options...)` | Checkmark without a box |
| [Number Field](/components/number-field) | `widgets.NumberField(label, value, options...)` | Floating-point field |
| [Number Slider](/components/number-slider) | `widgets.NumberSlider(label, value, options...)` | Numeric slider |
| [Int](/components/int) | `widgets.Int(label, value, options...)` | Integer field |
| [Num](/components/num) | `widgets.Num(label, value, options...)` | Generic integer or floating-point field |
| [Text Field](/components/text-field) | `widgets.TextField(label, value, options...)` | Single-line text |
| [Text Area](/components/text-area) | `widgets.TextArea(value, options...)` | Multi-line text |
| [Search Field](/components/search-field) | `widgets.SearchField(value, options...)` | Search box |
| [Hotkey Field](/components/hotkey-field) | `widgets.HotkeyField(label, value, options...)` | Shortcut capture field |
| [Dropdown](/components/dropdown) | `widgets.Dropdown(label, items, value, options...)` | Dropdown menu |
| [Enum Row](/components/enum-row) | `widgets.EnumRow(label, items, value, options...)` | Inline enum buttons |
| [Color Swatch](/components/color-swatch) | `widgets.ColorSwatch(label, value, options...)` | Compact color field |
| [Color Picker](/components/color-picker) | `popover.ColorPicker(label, value, options...)` | Full color picker popup |
| [Progress](/components/progress) | `widgets.Progress(value, options...)` | Progress bar |
| [Meter](/components/meter) | `widgets.Meter(value, options...)` | Threshold meter |
| [Scrollbar](/components/scrollbar) | `widgets.Scrollbar(options...)` | Standalone scrollbar |

## Layout

| Component | Go constructor | Purpose |
|---|---|---|
| [Column](/components/column) | `ui.Column(children...)` | Vertical stack |
| [Row](/components/row) | `ui.Row(children...)` | Horizontal stack |
| [Box](/components/box) | `ui.Box(children...)` | Padded box background |
| [Grid](/components/grid) | `ui.Grid(children...)` | Fixed-column grid |
| [Split](/components/split) | `ui.Split(left, right, options...)` | Two panes with proportional widths |
| [Panel](/components/panel) | `ui.Panel(title, children...)` | Collapsible panel with a header |
| [Tabs](/components/tabs) | `ui.Tabs(pages, options...)` | Tabbed pages |
| [Side Tabs](/components/side-tabs) | `ui.SideTabs(pages, options...)` | Icon tab strip for a sidebar |
| [Sidebar](/components/sidebar) | `ui.Sidebar(panels, options...)` | Category tabs and panels |
| [Scroll View](/components/scroll-view) | `ui.ScrollView(child, options...)` | Scrollable viewport |
| [Separator](/components/separator) | `widgets.Separator(options...)` | Divider |
| [Spacer](/components/spacer) | `widgets.Spacer(options...)` | Empty space |
| [Canvas](/components/canvas) | `widgets.Canvas(options...)` | Empty custom-drawing node |

## Data Views

| Component | Go constructor | Purpose |
|---|---|---|
| [List View](/components/list-view) | `views.ListView(items, value, options)` | Selectable list |
| [Tree View](/components/tree-view) | `views.TreeView(roots, options)` | Outliner tree |
| [Tree Item](/components/tree-item) | `views.NewTreeItem(label, options, children...)` | Tree row |
| [Grid View](/components/grid-view) | `views.GridView(items, value, options)` | Preview tiles |
| [File Browser](/components/file-browser) | `views.FileBrowser(directory, options)` | Embedded file browser |

## Node Editor

| Component | Go constructor | Purpose |
|---|---|---|
| [Graph Node](/components/graph-node) | `nodes.GraphNode(title, options)` | Node with sockets and controls |
| [Node Editor](/components/node-editor) | `nodes.NodeEditor(nodes, options)` | Pan/zoom canvas with links |

## Editors and Templates

| Component | Go constructor | Purpose |
|---|---|---|
| [Color Ramp](/components/color-ramp) | `editors.ColorRamp(stops, options)` | Gradient ramp editor |
| [Curve Mapping](/components/curve-mapping) | `editors.CurveMapping(points, options)` | Curve editor |
| [Normal Ball](/components/normal-ball) | `editors.NormalBall(label, value, options)` | Normal direction ball |
| [Histogram](/components/histogram) | `editors.Histogram(bins, options)` | Histogram display |
| [ID Selector](/components/id-selector) | `templates.IDSelector(items, value, options)` | Data-block selector |
| [Path Field](/components/path-field) | `templates.PathField(label, value, options)` | Path with a browse button |

## Menus and Popovers

| Component | Go constructor or API | Purpose |
|---|---|---|
| [Menu Bar](/components/menu-bar) | `menus.MenuBar(options, items...)` | Header menu bar |
| [Menu Button](/components/menu-button) | `menus.MenuButton(text, items, options)` | Pulldown menu button |
| [Menu Show](/components/menu-show) | `menus.MenuShow(ctx, owner, items, options)` | Open a menu from code |
| [Pie Menu Show](/components/pie-menu-show) | `menus.PieMenuShow(ctx, items, title, x, y)` | Open a pie menu |
| [Popover](/components/popover) | `popover.Popover(text, options, children...)` | Button with a floating body |
| [Menu Separator](/components/menu-separator) | `menus.MenuSeparator()` | Separator menu item |
| [Context Menu](/components/context-menu) | `ui.Bind(ctx)` / `app.NewApp(...)` | Enable context-menu dispatch for a bound context |

## Screens and Areas

| Component | Go constructor | Purpose |
|---|---|---|
| [Screen](/components/screen) | `screen.Screen(options, areas...)` | Split-area layout |
| [Area](/components/area) | `screen.Area(editor, body, options, regions...)` | One editor area |
| [Region](/components/region) | `screen.Region(node, options)` | Named area region |
| [Two Area Screen](/components/two-area-screen) | `screen.TwoAreaScreen(options, first, second)` | Common two-pane screen |

## Media

| Component | Go constructor | Purpose |
|---|---|---|
| [Image](/components/image) | `media.Image(src, options)` | Image or animated image |
| [Video](/components/video) | `media.Video(src, options)` | Video player and controls |

## App and plumbing

| API | Purpose |
|---|---|
| `app.NewApp(title, children...)` | App with the default size and options |
| `app.NewAppWith(title, size, opts, children...)` | Root column, context, binding, and window runner |
| `(*app.App).Run`, `(*app.App).RunFor` | Open and run the window loop |
| `(*app.App).Open`, `(*app.App).Close` | Window lifecycle |
| `(*app.App).Render`, `(*app.App).RenderRaster` | Draw with or without a window |
| `ui.Bind(ctx)`, `ui.Unbind(ctx)` | Install or remove the facade dispatcher |
| `ui.On(node, handlers)` | Raw kit event handlers |
| `ui.Click(node)` | Invoke a node's click callback |

## Other component APIs

| API | Purpose |
|---|---|
| `nodes.NodeEditorAddNode`, `nodes.NodeEditorRemoveNode`, `nodes.NodeEditorReplace` | Edit the node set |
| `nodes.SetNodeEditorLinks`, `nodes.NodeEditorLinks` | Edit or read node-editor links |
| `screen.SplitArea`, `screen.JoinArea`, `screen.CloseArea`, `screen.DockArea` | Change the area arrangement |
| `screen.ScreenLayout`, `screen.SetScreenLayout` | Read or persist the arrangement |
| `media.SetImageSource`, `media.SetImageFrame` | Change image state |
| `media.VideoPlay`, `media.VideoPause`, `media.VideoSeek` | Control video playback |

## Reading more

```bash
go doc ./ui
go doc ./ui/widgets
go doc ./ui/views
```
