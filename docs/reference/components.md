# Component Index

Browse the [component catalog](/components/text) or use the tables to find
a Go type or function. Each component links to its examples and fields.
To build a custom widget, see the [Widget Plugins guide](/guide/plugins).
For a runnable gallery, see [Custom Components](/guide/custom-components).

## Inputs

| Component | Go type or function | Purpose |
|---|---|---|
| [Text](/components/text) | `text.Text` | Static text with an optional icon or line wrapping |
| [Tooltip](/components/tooltip) | `tooltip.Tooltip` | Preview a hover hint |
| [Badge](/components/badge) | `badge.Badge` | Compact status label |
| [Button](/components/button) | `button.Button` | Operator button |
| [Icon Button](/components/icon-button) | `button.Button` | Icon-only button |
| [Checkbox](/components/checkbox) | `checkbox.Checkbox` | Checkbox |
| [Radio](/components/radio) | `radio.Radio` | Single-selection button |
| [Toggle](/components/toggle) | `toggle.Toggle` | Toggle switch |
| [Range Slider](/components/rangeslider) | `rangeslider.RangeSlider` | Adjust two endpoints |
| [XY Pad](/components/xypad) | `xypad.XYPad` | Edit two coordinates together |
| [Dial](/components/dial) | `dial.Dial` | Rotate a numeric control |
| [Tag Input](/components/taginput) | `taginput.TagInput` | Add and remove tags |
| [Breadcrumb](/components/breadcrumb) | `breadcrumb.Breadcrumb` | Navigate a hierarchy |
| [Toast](/components/toast) | `toast.Toast` | Show a dismissible notification |
| [Decorator](/components/decorator) | `decorator.Decorator` | Checkmark without a box |
| [Number Field](/components/number-field) | `number.Number` | Floating-point field |
| [Vector Field](/components/vector-field) | `vectorfield.VectorField` | Linked numeric axes |
| [Number Slider](/components/number-slider) | `slider.Slider` | Numeric slider |
| [Int](/components/int) | `number.Number` | Integer field |
| [Num](/components/num) | `number.Number` | Integer or floating-point field |
| [Text Field](/components/text-field) | `textfield.TextField` | Edit one line of text |
| [Text Area](/components/text-area) | `textarea.Textarea` | Multi-line text |
| [Selection handles](/components/selection-handles) | `selectionhandles.SelectionHandles` | Drag the ends of a selection |
| [Selection menu](/components/selection-menu) | `selectionmenu.SelectionMenu` | Floating editing commands |
| [Search Field](/components/search-field) | `search.Search` | Search box |
| [Hotkey Field](/components/hotkey-field) | `hotkey.Hotkey` | Shortcut capture field |
| [Dropdown](/components/dropdown) | `dropdown.Dropdown` | Dropdown menu |
| [Enum Row](/components/enum-row) | `enum.Enum` | Inline enum buttons |
| [Color Swatch](/components/color-swatch) | `swatch.Swatch` | Compact color field |
| [Color Picker](/components/color-picker) | `colorpicker.ColorPicker` | Full color picker popup |
| [Eyedropper](/components/eyedropper) | `eyedropper.Eyedropper` | Sample a window pixel |
| [Color control](/components/hsv-control) | `hsvcontrol.HSVControl` | Choose hue, saturation, or brightness |
| [Progress](/components/progress) | `progress.Progress` | Progress bar |
| [Meter](/components/meter) | `meter.Meter` | Threshold meter |
| [Scrollbar](/components/scrollbar) | `scrollbar.Scrollbar` | Standalone scrollbar |

## Layout

| Component | Go type or function | Purpose |
|---|---|---|
| [Column](/components/column) | `column.Column` | Vertical stack |
| [Flex](/components/flex) | `flex.Flex` | Flexible rows and columns with wrapping |
| [Row](/components/row) | `row.Row` | Horizontal stack |
| [Box](/components/box) | `box.Box` | Padded box background |
| [Grid](/components/grid) | `grid.Grid` | Fixed-column grid |
| [Frame](/components/frame) | `frame.Frame` | Pack, grid, or place children |
| [Split](/components/split) | `split.Split` | Two panes with proportional widths |
| [Divider](/components/divider) | `divider.Divider` | Drag handle for adjacent panes |
| [Panel](/components/panel) | `panel.Panel` | Collapsible panel with a header |
| [Panel Body](/components/panel-body) | `panelbody.PanelBody` | Lay out panel contents |
| [Tabs](/components/tabs) | `tabs.Tabs` | Tabbed pages |
| [Side Tabs](/components/side-tabs) | `sidetabs.Sidetabs` | Icon tab strip for a sidebar |
| [Sidebar](/components/sidebar) | `sidebar.Sidebar` | Category tabs and panels |
| [Scroll View](/components/scroll-view) | `scroll.Scroll` | Scrollable viewport |
| [Separator](/components/separator) | `separator.Separator` | Divider |
| [Spacer](/components/spacer) | `separator.Separator` | Empty space |
| [Canvas](/components/canvas) | `canvas.Canvas` | Empty custom-drawing node |
| [Viewport](/components/viewport) | `viewport.Viewport` | Embed a rendered scene |

## Data views

| Component | Go type or function | Purpose |
|---|---|---|
| [List View](/components/list-view) | `list.List` | Selectable list |
| [Table](/components/table) | `table.Table` | Sort, filter, and resize typed columns |
| [Timeline](/components/timeline) | `timeline.Timeline` | Inspect timed events, scrub keyframes, and embed clip controls |
| [Reorderable](/components/reorderable) | `reorderable.Reorderable` | Drag rows of controls into a new order |
| [Property Inspector](/components/propertyinspector) | `propertyinspector.PropertyInspector` | Edit mixed numeric values, keyframes, and links |
| [Tree View](/components/tree-view) | `tree.Tree` | Outliner tree |
| [Tree Item](/components/tree-item) | `tree.Item(label, options, children...)` | Tree row |
| [Grid View](/components/grid-view) | `gridview.Gridview` | Preview tiles |
| [File List](/components/file-list) | `filelist.Filelist` | Sortable directory rows with inline renaming |
| [File System Menu](/components/file-system-menu) | `fsmenu.Fsmenu` | File browser places and bookmarks |
| [File Browser](/components/file-browser) | `filebrowser.Filebrowser` | Embedded file browser |

## Documents and developer tools

The [streaming chat guide](/guide/chat) shows how to combine documents, a
variable-height history, a prompt, and a [command palette](/guide/menus#command-palette).

| Component | Go type or function | Purpose |
|---|---|---|
| [Rich Text](/components/rich-text) | `richtext.Richtext` | Selectable styled runs and links |
| [Markdown](/components/markdown) | `markdown.Markdown` | Formatted Markdown with tables and fenced code |
| [Virtual List](/components/virtual-list) | `virtuallist.VirtualList` | Mount rows as they enter a scrolling viewport |
| [Autocomplete](/components/autocomplete) | `autocomplete.Autocomplete` | Complete `@` mentions and `/` commands in a multiline field |
| [Code View](/components/code-view) | `codeview.Codeview` | Read highlighted source with optional line numbers |
| [Code Editor](/components/code-editor) | `codeeditor.CodeEditor` | Edit code with callback-driven diagnostics and completion |
| [Diff View](/components/diff-view) | `diffview.DiffView` | Review a unified patch in one or two columns |
| [Disclosure](/components/disclosure) | `disclosure.Disclosure` | Expand or collapse a group of widgets |
| [Log View](/components/log-view) | `logview.LogView` | Append and filter log records with terminal colors |

## Node editor

| Component | Go type or function | Purpose |
|---|---|---|
| [Graph Node](/components/graph-node) | `graphnode.GraphNode` | Node with sockets and controls |
| [Node Editor](/components/node-editor) | `nodeeditor.NodeEditor` | Pan/zoom canvas with links |

## Editors and templates

| Component | Go type or function | Purpose |
|---|---|---|
| [Color Ramp](/components/color-ramp) | `colorramp.ColorRamp` | Gradient ramp editor |
| [Ramp](/components/ramp) | `ramp.Ramp` | Editable gradient stops |
| [Curve Mapping](/components/curve-mapping) | `curvemapping.CurveMapping` | Curve editor |
| [Curve](/components/curve) | `curve.Curve` | Normalized curve editor |
| [Normal Ball](/components/normal-ball) | `normal.Normal` | Normal direction ball |
| [Histogram](/components/histogram) | `histogram.Histogram` | Histogram display |
| [Graph Editor](/components/grapheditor) | `grapheditor.GraphEditor` | Edit keyframes and Bézier handles |
| [Waveform](/components/waveform) | `waveform.Waveform` | Display audio peaks and scrub a clip |
| [Vectorscope](/components/vectorscope) | `vectorscope.Vectorscope` | Inspect chroma distribution |
| [Waveform Monitor](/components/waveformmonitor) | `waveformmonitor.WaveformMonitor` | Inspect luminance or separate red, green, and blue channels by column |
| [Gizmo](/components/gizmo) | `gizmo.Gizmo` | Translate, rotate, scale, and resize |
| [Orientation Cube](/components/orientationcube) | `orientationcube.OrientationCube` | Rotate or align a projected view |
| [Zoom View](/components/zoomview) | `zoomview.ZoomView` | Pan, zoom, measure, and select in two dimensions |
| [ID Selector](/components/id-selector) | `idselector.IDSelector` | Data-block selector |
| [Path Field](/components/path-field) | `pathfield.PathField` | Path with a browse button |

## Menus and popovers

| Component | Go type or function or API | Purpose |
|---|---|---|
| [Menu Bar](/components/menu-bar) | `menubar.Menubar` | Header menu bar |
| [Menu Button](/components/menu-button) | `menubutton.Menubutton` | Pulldown menu button |
| [Menu Show](/components/menu-show) | `menu.Show(ctx, owner, items, options)` | Open a menu from code |
| [Pie Menu Show](/components/pie-menu-show) | `pie.Show(ctx, items, title, x, y)` | Open a pie menu |
| [Popover](/components/popover) | `popover.Popover` | Button with a floating body |
| [Popover Panel](/components/popover-panel) | `popoverpanel.PopoverPanel` | Temporary popup container |
| [Menu Separator](/components/menu-separator) | `menu.Separator()` | Separate groups of actions in a menu |
| [Context Menu](/components/context-menu) | `menu.Bind(ctx)` / `a.NewWindow(...)` | Enable context-menu dispatch for a bound context |

## Screens and areas

| Component | Go type or function | Purpose |
|---|---|---|
| [Screen](/components/screen) | `screen.Screen` | Split-area layout |
| [Screen Modal](/components/screen-modal) | `screenmodal.ScreenModal` | Interactive split or join preview |
| [Area](/components/area) | `area.Area` | One editor area |
| [Area Header](/components/area-header) | `areaheader.Areaheader` | Editor toolbar |
| [Region](/components/region) | `view.AddRegion(node, options)` | Named area region |
| [Two Area Screen](/components/two-area-screen) | `screen.Screen` | Common two-pane screen |

## Media

| Component | Go type or function | Purpose |
|---|---|---|
| [Image](/components/image) | `image.Image` | Image or animated image |
| [Video](/components/video) | `video.Video` | Display video frames from an `io.ReadSeeker` |

## App and plumbing

| API | Purpose |
|---|---|
| `a := app.New()` | App and shared resources |
| `a.NewWindow(title, root)` | Window with default settings |
| `a.NewWindowWith(title, size, opts, root)` | Create a window and context for your root widget |
| `(*app.App).Run`, `(*app.App).RunFor` | Open and run the window loop |
| `(*app.Window).Open`, `(*app.Window).Close` | Window lifecycle |
| `(*app.Window).Render`, `(*app.Window).RenderRaster` | Draw with or without a window |
| `menu.Bind(ctx)`, `rasm.Unbind(ctx)` | Install or remove the context dispatcher |
| `rasm.On(node, handlers)` | Raw Rasm event handlers |
| `rasm.Click(node)` | Invoke a node's click callback |

## Other component APIs

| API | Purpose |
|---|---|
| `nodeeditor.AddNode`, `nodeeditor.RemoveNode`, `nodeeditor.Replace` | Edit the node set |
| `nodeeditor.SetNodeEditorLinks`, `nodeeditor.NodeLinks` | Edit or read node-editor links |
| `screen.SplitArea`, `screen.JoinArea`, `screen.CloseArea`, `screen.DockArea` | Change the area arrangement |
| `s.Layout()`, `s.SetLayout(saved)` | Read or restore the screen arrangement |
| `image.SetSource(path)`, `image.SetHeldFrame(frame)` | Change image state |
| `node.Video().Play()`, `node.Video().Pause()`, `node.Video().Seek(2*time.Second)` | Control video playback |

## Reading more

```bash
go doc ./app
go doc ./widgets/button
go doc ./widgets/list
```
