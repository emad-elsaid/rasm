# Component Index

Use the [Components catalog](/components/label) for a browsable component reference. Every entry below links to its component page; constructor names match the current Go API.
To build a custom widget, see the [Widget Plugins guide](/guide/plugins).
For a runnable gallery, see [Custom Components](/guide/custom-components).

## Inputs

| Component | Go constructor | Purpose |
|---|---|---|
| [Label](/components/label) | `kit.NewLabel(text, options...)` | Static text and optional icon |
| [Button](/components/button) | `controls.NewButton(text, options...)` | Operator button |
| [Icon Button](/components/icon-button) | `controls.NewIconButton(icon, options...)` | Icon-only button |
| [Checkbox](/components/checkbox) | `controls.NewCheckbox(label, value, options...)` | Checkbox |
| [Toggle](/components/toggle) | `controls.NewToggle(label, value, options...)` | Toggle switch |
| [Decorator](/components/decorator) | `controls.NewDecorator(value, options...)` | Checkmark without a box |
| [Number Field](/components/number-field) | `number.NewNumberField(label, value, options...)` | Floating-point field |
| [Number Slider](/components/number-slider) | `number.NewNumberSlider(label, value, options...)` | Numeric slider |
| [Int](/components/int) | `number.NewInt(label, value, options...)` | Integer field |
| [Num](/components/num) | `number.NewNum(label, value, options...)` | Generic integer or floating-point field |
| [Text Field](/components/text-field) | `text.NewTextField(label, value, options...)` | Single-line text |
| [Text Area](/components/text-area) | `text.NewTextArea(value, options...)` | Multi-line text |
| [Search Field](/components/search-field) | `text.NewSearchField(value, options...)` | Search box |
| [Hotkey Field](/components/hotkey-field) | `text.NewHotkeyField(label, value, options...)` | Shortcut capture field |
| [Dropdown](/components/dropdown) | `menus.NewDropdown(label, items, value, options...)` | Dropdown menu |
| [Enum Row](/components/enum-row) | `menus.NewEnumRow(label, items, value, options...)` | Inline enum buttons |
| [Color Swatch](/components/color-swatch) | `colorpicker.NewColorSwatch(label, value, options...)` | Compact color field |
| [Color Picker](/components/color-picker) | `colorpicker.NewColorSwatch(label, value, options...)` | Full color picker popup |
| [Progress](/components/progress) | `meter.NewProgress(value, options...)` | Progress bar |
| [Meter](/components/meter) | `meter.NewMeter(value, options...)` | Threshold meter |
| [Scrollbar](/components/scrollbar) | `kit.NewScrollbar(options...)` | Standalone scrollbar |

## Layout

| Component | Go constructor | Purpose |
|---|---|---|
| [Column](/components/column) | `kit.NewColumn(children...)` | Vertical stack |
| [Row](/components/row) | `kit.NewRow(children...)` | Horizontal stack |
| [Box](/components/box) | `kit.NewBox(children...)` | Padded box background |
| [Grid](/components/grid) | `kit.NewGrid(children...)` | Fixed-column grid |
| [Split](/components/split) | `kit.NewSplitWith(left, right, options...)` | Two panes with proportional widths |
| [Panel](/components/panel) | `panel.NewPanel(title, children...)` | Collapsible panel with a header |
| [Tabs](/components/tabs) | `panel.NewTabsWith(pages, options...)` | Tabbed pages |
| [Side Tabs](/components/side-tabs) | `panel.NewSideTabs(pages, options...)` | Icon tab strip for a sidebar |
| [Sidebar](/components/sidebar) | `screen.NewSidebarWith(panels, options...)` | Category tabs and panels |
| [Scroll View](/components/scroll-view) | `kit.NewScrollView(child, options...)` | Scrollable viewport |
| [Separator](/components/separator) | `kit.NewSeparator(options...)` | Divider |
| [Spacer](/components/spacer) | `kit.NewSpacer(options...)` | Empty space |
| [Canvas](/components/canvas) | `kit.NewCanvas(options...)` | Empty custom-drawing node |

## Data Views

| Component | Go constructor | Purpose |
|---|---|---|
| [List View](/components/list-view) | `lists.NewListView(items, value, options)` | Selectable list |
| [Tree View](/components/tree-view) | `lists.NewTreeView(roots, options)` | Outliner tree |
| [Tree Item](/components/tree-item) | `lists.NewTreeItemWith(label, options, children...)` | Tree row |
| [Grid View](/components/grid-view) | `lists.NewGridView(items, value, options)` | Preview tiles |
| [File Browser](/components/file-browser) | `filebrowser.NewFileBrowser(directory, options)` | Embedded file browser |

## Node Editor

| Component | Go constructor | Purpose |
|---|---|---|
| [Graph Node](/components/graph-node) | `nodeedit.NewGraphNodeWith(title, options)` | Node with sockets and controls |
| [Node Editor](/components/node-editor) | `nodeedit.NewNodeEditorWith(nodes, options)` | Pan/zoom canvas with links |

## Editors and Templates

| Component | Go constructor | Purpose |
|---|---|---|
| [Color Ramp](/components/color-ramp) | `templates.NewColorRamp(stops, options)` | Gradient ramp editor |
| [Curve Mapping](/components/curve-mapping) | `templates.NewCurveMapping(points, options)` | Curve editor |
| [Normal Ball](/components/normal-ball) | `coloreditors.NewNormalBall(label, value, options)` | Normal direction ball |
| [Histogram](/components/histogram) | `coloreditors.NewHistogramView(bins, options)` | Histogram display |
| [ID Selector](/components/id-selector) | `templates.NewIDSelector(items, value, options)` | Data-block selector |
| [Path Field](/components/path-field) | `templates.NewPathField(label, value, options)` | Path with a browse button |

## Menus and Popovers

| Component | Go constructor or API | Purpose |
|---|---|---|
| [Menu Bar](/components/menu-bar) | `menus.NewMenuBar(options, items...)` | Header menu bar |
| [Menu Button](/components/menu-button) | `menus.NewMenuButton(text, items, options)` | Pulldown menu button |
| [Menu Show](/components/menu-show) | `menus.MenuShow(ctx, owner, items, options)` | Open a menu from code |
| [Pie Menu Show](/components/pie-menu-show) | `menus.PieMenuShow(ctx, items, title, x, y)` | Open a pie menu |
| [Popover](/components/popover) | `menus.NewPopoverButton(text, options, children...)` | Button with a floating body |
| [Menu Separator](/components/menu-separator) | `menus.MenuSeparator()` | Separator menu item |
| [Context Menu](/components/context-menu) | `menus.Bind(ctx)` / `app.NewApp(...)` | Enable context-menu dispatch for a bound context |

## Screens and Areas

| Component | Go constructor | Purpose |
|---|---|---|
| [Screen](/components/screen) | `screen.NewScreenWith(options, areas...)` | Split-area layout |
| [Area](/components/area) | `screen.NewAreaWith(editor, body, options, regions...)` | One editor area |
| [Region](/components/region) | `screen.ApplyRegion(node, options)` | Named area region |
| [Two Area Screen](/components/two-area-screen) | `screen.NewTwoAreaScreen(options, first, second)` | Common two-pane screen |

## Media

| Component | Go constructor | Purpose |
|---|---|---|
| [Image](/components/image) | `media.NewImageWith(src, options)` | Image or animated image |
| [Video](/components/video) | `media.NewVideoWith(src, options)` | Video player and controls |

## App and plumbing

| API | Purpose |
|---|---|
| `app.NewApp(title, children...)` | App with the default size and options |
| `app.NewAppWith(title, size, opts, children...)` | Root column, context, binding, and window runner |
| `(*app.App).Run`, `(*app.App).RunFor` | Open and run the window loop |
| `(*app.App).Open`, `(*app.App).Close` | Window lifecycle |
| `(*app.App).Render`, `(*app.App).RenderRaster` | Draw with or without a window |
| `menus.Bind(ctx)`, `kit.Unbind(ctx)` | Install or remove the context dispatcher |
| `kit.On(node, handlers)` | Raw kit event handlers |
| `kit.Click(node)` | Invoke a node's click callback |

## Other component APIs

| API | Purpose |
|---|---|
| `nodeedit.NodeEditorAddNode`, `nodeedit.NodeEditorRemoveNode`, `nodeedit.NodeEditorReplace` | Edit the node set |
| `nodeedit.SetNodeEditorLinks`, `nodeedit.NodeEditorNodeLinks` | Edit or read node-editor links |
| `screen.SplitArea`, `screen.JoinArea`, `screen.CloseArea`, `screen.DockArea` | Change the area arrangement |
| `s.Layout()`, `s.SetLayout(saved)` | Read or restore the screen arrangement |
| `image.SetSource(path)`, `image.SetHeldFrame(frame)` | Change image state |
| `node.Video().Play()`, `node.Video().Pause()`, `node.Video().Seek(seconds)` | Control video playback |

## Reading more

```bash
go doc ./kit/app
go doc ./kit/widgets/controls
go doc ./kit/widgets/lists
```
