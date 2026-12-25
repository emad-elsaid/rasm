# Component Index

Browse the [component catalog](/components/label) or use the tables to find
a Go constructor. Each component name links to its examples and options.
To build a custom widget, see the [Widget Plugins guide](/guide/plugins).
For a runnable gallery, see [Custom Components](/guide/custom-components).

## Inputs

| Component | Go constructor | Purpose |
|---|---|---|
| [Text line](/components/textline) | `textline.New(text)` | Single line without padding |
| [Tooltip](/components/tooltip) | `tooltip.New(content)` | Preview a hover hint |
| [Label](/components/label) | `label.New(text, opt)` | Static text and optional icon |
| [Badge](/components/badge) | `badge.New(text, opt)` | Compact status label |
| [Button](/components/button) | `button.New(text, opt)` | Operator button |
| [Icon Button](/components/icon-button) | `button.New("", button.Opt{Icon: icon})` | Icon-only button |
| [Checkbox](/components/checkbox) | `checkbox.New(label, value, opt)` | Checkbox |
| [Radio](/components/radio) | `radio.New()` | Single-selection button |
| [Toggle](/components/toggle) | `toggle.New(label, value, opt)` | Toggle switch |
| [Range Slider](/components/rangeslider) | `rangeslider.New(label, low, high, opt)` | Adjust two endpoints |
| [XY Pad](/components/xypad) | `xypad.New(label, x, y, opt)` | Edit two coordinates together |
| [Dial](/components/dial) | `dial.New(label, value, opt)` | Rotate a numeric control |
| [Tag Input](/components/taginput) | `taginput.New(tags, opt)` | Add and remove tags |
| [Breadcrumb](/components/breadcrumb) | `breadcrumb.New(path, opt)` | Navigate a hierarchy |
| [Toast](/components/toast) | `toast.New(message, opt)` | Show a dismissible notification |
| [Decorator](/components/decorator) | `decorator.New(value, opt)` | Checkmark without a box |
| [Number Field](/components/number-field) | `number.New(label, value, opt)` | Floating-point field |
| [Vector Field](/components/vector-field) | `vectorfield.New(title, value, opt)` | Linked numeric axes |
| [Number Slider](/components/number-slider) | `slider.New(label, value, opt)` | Numeric slider |
| [Int](/components/int) | `number.New(label, value, number.Opt{Integer: true})` | Integer field |
| [Num](/components/num) | `number.New(label, value, opt)` | Integer or floating-point field |
| [Text Field](/components/text-field) | `text.New(label, value, opt)` | Single-line text |
| [Text Area](/components/text-area) | `textarea.New(value, opt)` | Multi-line text |
| [Selection handles](/components/selection-handles) | `selectionhandles.New(editor)` | Drag the ends of a selection |
| [Selection menu](/components/selection-menu) | `selectionmenu.New(editor)` | Floating editing commands |
| [Search Field](/components/search-field) | `search.New(value, opt)` | Search box |
| [Hotkey Field](/components/hotkey-field) | `hotkey.New(label, value, opt)` | Shortcut capture field |
| [Dropdown](/components/dropdown) | `dropdown.New(label, items, value, opt)` | Dropdown menu |
| [Enum Row](/components/enum-row) | `enum.New(label, items, value, opt)` | Inline enum buttons |
| [Color Swatch](/components/color-swatch) | `swatch.New(label, value, opt)` | Compact color field |
| [Color Picker](/components/color-picker) | `colorpicker.New(swatch)` | Full color picker popup |
| [Eyedropper](/components/eyedropper) | `eyedropper.New(pick)` | Sample a window pixel |
| [Color control](/components/hsv-control) | `hsvcontrol.New(picker, opt)` | Choose hue, saturation, or brightness |
| [Progress](/components/progress) | `progress.New(value, opt)` | Progress bar |
| [Meter](/components/meter) | `meter.New(value, opt)` | Threshold meter |
| [Scrollbar](/components/scrollbar) | `scrollbar.New(opt)` | Standalone scrollbar |

## Layout

| Component | Go constructor | Purpose |
|---|---|---|
| [Column](/components/column) | `column.New(opt, children...)` | Vertical stack |
| [Flex](/components/flex) | `flex.New(opt, children...)` | Flexible rows and columns with wrapping |
| [Row](/components/row) | `row.New(opt, children...)` | Horizontal stack |
| [Box](/components/box) | `box.New(opt, children...)` | Padded box background |
| [Grid](/components/grid) | `grid.New(opt, children...)` | Fixed-column grid |
| [Frame](/components/frame) | `frame.New(children...)` | Pack, grid, or place children |
| [Split](/components/split) | `split.New(left, right, opt)` | Two panes with proportional widths |
| [Divider](/components/divider) | `divider.New(opt)` | Drag handle for adjacent panes |
| [Panel](/components/panel) | `panel.New(title, opt, children...)` | Collapsible panel with a header |
| [Panel Body](/components/panel-body) | `panelbody.New(children...)` | Lay out panel contents |
| [Tabs](/components/tabs) | `tabs.New(pages, opt)` | Tabbed pages |
| [Side Tabs](/components/side-tabs) | `sidetabs.New(pages, opt)` | Icon tab strip for a sidebar |
| [Sidebar](/components/sidebar) | `sidebar.New(opt, panels...)` | Category tabs and panels |
| [Scroll View](/components/scroll-view) | `scroll.New(child, opt)` | Scrollable viewport |
| [Separator](/components/separator) | `separator.New(opt)` | Divider |
| [Spacer](/components/spacer) | `separator.New(separator.Opt{Factor: new(1.0)})` | Empty space |
| [Canvas](/components/canvas) | `canvas.New(opt)` | Empty custom-drawing node |
| [Viewport](/components/viewport) | `viewport.New(opt)` | Embed a rendered scene |

## Data views

| Component | Go constructor | Purpose |
|---|---|---|
| [List View](/components/list-view) | `list.New(items, value, options)` | Selectable list |
| [Table](/components/table) | `table.New(columns, data, options)` | Sort, filter, and resize typed columns |
| [Timeline](/components/timeline) | `timeline.New(opt)` | Inspect timed events, scrub keyframes, and embed clip controls |
| [Reorderable](/components/reorderable) | `reorderable.New(opt, children...)` | Drag rows of controls into a new order |
| [Property Inspector](/components/propertyinspector) | `propertyinspector.New(fields, opt)` | Edit mixed numeric values, keyframes, and links |
| [Tree View](/components/tree-view) | `tree.New(roots, options)` | Outliner tree |
| [Tree Item](/components/tree-item) | `tree.Item(label, options, children...)` | Tree row |
| [Grid View](/components/grid-view) | `gridview.New(items, value, options)` | Preview tiles |
| [File List](/components/file-list) | `filelist.New()` | Sortable directory rows with inline renaming |
| [File System Menu](/components/file-system-menu) | `fsmenu.New()` | File browser places and bookmarks |
| [File Browser](/components/file-browser) | `filebrowser.New(directory, options)` | Embedded file browser |

## Documents and developer tools

The [streaming chat guide](/guide/chat) shows how to combine documents, a
variable-height history, a prompt, and a [command palette](/guide/menus#command-palette).

| Component | Go constructor | Purpose |
|---|---|---|
| [Rich Text](/components/rich-text) | `richtext.New(runs, opt)` | Selectable styled runs and links |
| [Markdown](/components/markdown) | `markdown.New(source, opt)` | Formatted Markdown with tables and fenced code |
| [Virtual List](/components/virtual-list) | `virtuallist.New(count, build, opt)` | Mount rows as they enter a scrolling viewport |
| [Autocomplete](/components/autocomplete) | `autocomplete.New(value, opt)` | Complete `@` mentions and `/` commands in a multiline field |
| [Code View](/components/code-view) | `codeview.New(source, opt)` | Read highlighted source with optional line numbers |
| [Code Editor](/components/code-editor) | `codeeditor.New(source, opt)` | Edit code with callback-driven diagnostics and completion |
| [Diff View](/components/diff-view) | `diffview.New(patch, opt)` | Review a unified patch in one or two columns |
| [Disclosure](/components/disclosure) | `disclosure.New(title, opt, children...)` | Expand or collapse a group of widgets |
| [Log View](/components/log-view) | `logview.New(opt)` | Append and filter log records with terminal colors |

## Node editor

| Component | Go constructor | Purpose |
|---|---|---|
| [Graph Node](/components/graph-node) | `graphnode.New(title, options)` | Node with sockets and controls |
| [Node Editor](/components/node-editor) | `nodeeditor.New(opt, nodes...)` | Pan/zoom canvas with links |

## Editors and templates

| Component | Go constructor | Purpose |
|---|---|---|
| [Color Ramp](/components/color-ramp) | `colorramp.New(stops, options)` | Gradient ramp editor |
| [Ramp](/components/ramp) | `ramp.New()` | Editable gradient stops |
| [Curve Mapping](/components/curve-mapping) | `curvemapping.New(points, options)` | Curve editor |
| [Curve](/components/curve) | `curve.New()` | Normalized curve editor |
| [Normal Ball](/components/normal-ball) | `normal.New(label, value, options)` | Normal direction ball |
| [Histogram](/components/histogram) | `histogram.New(bins, options)` | Histogram display |
| [Graph Editor](/components/grapheditor) | `grapheditor.New(opt)` | Edit keyframes and Bézier handles |
| [Waveform](/components/waveform) | `waveform.New(samples, opt)` | Display audio peaks and scrub a clip |
| [Vectorscope](/components/vectorscope) | `vectorscope.New(frame, opt)` | Inspect chroma distribution |
| [Waveform Monitor](/components/waveformmonitor) | `waveformmonitor.New(frame, opt)` | Inspect luminance or separate red, green, and blue channels by column |
| [Gizmo](/components/gizmo) | `gizmo.New(transform, opt)` | Translate, rotate, scale, and resize |
| [Orientation Cube](/components/orientationcube) | `orientationcube.New(view, opt)` | Rotate or align a projected view |
| [Zoom View](/components/zoomview) | `zoomview.New(child, opt)` | Pan, zoom, measure, and select in two dimensions |
| [ID Selector](/components/id-selector) | `idselector.New(items, value, options)` | Data-block selector |
| [Path Field](/components/path-field) | `pathfield.New(label, value, options)` | Path with a browse button |

## Menus and popovers

| Component | Go constructor or API | Purpose |
|---|---|---|
| [Menu Bar](/components/menu-bar) | `menubar.New(options, items...)` | Header menu bar |
| [Menu Button](/components/menu-button) | `menubutton.New(text, items, options)` | Pulldown menu button |
| [Menu Show](/components/menu-show) | `menu.Show(ctx, owner, items, options)` | Open a menu from code |
| [Pie Menu Show](/components/pie-menu-show) | `pie.Show(ctx, items, title, x, y)` | Open a pie menu |
| [Popover](/components/popover) | `popover.New(text, options, children...)` | Button with a floating body |
| [Popover Panel](/components/popover-panel) | `popoverpanel.New(owner, body)` | Temporary popup container |
| [Menu Separator](/components/menu-separator) | `menu.Separator()` | Separate groups of actions in a menu |
| [Context Menu](/components/context-menu) | `menu.Bind(ctx)` / `a.NewWindow(...)` | Enable context-menu dispatch for a bound context |

## Screens and areas

| Component | Go constructor | Purpose |
|---|---|---|
| [Screen](/components/screen) | `screen.New(options, areas...)` | Split-area layout |
| [Screen Modal](/components/screen-modal) | `screenmodal.New(host)` | Interactive split or join preview |
| [Area](/components/area) | `area.New(editor, body, options)` | One editor area |
| [Area Header](/components/area-header) | `areaheader.New(opt, children...)` | Editor toolbar |
| [Region](/components/region) | `view.AddRegion(node, options)` | Named area region |
| [Two Area Screen](/components/two-area-screen) | `screen.New(options, first, second)` | Common two-pane screen |

## Media

| Component | Go constructor | Purpose |
|---|---|---|
| [Image](/components/image) | `image.New(src, options)` | Image or animated image |
| [Video](/components/video) | `video.New(src, options)` | Display video frames from an `io.ReadSeeker` |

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
