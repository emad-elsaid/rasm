// The ui package: is the declarative facade over kit: constructor functions
// return kit.Node trees the kit lays out, draws and handles input.
//
// Build a tree, make a context, then Bind the context so component
// callbacks receive the kit's events:
//
//	root := ui.Column(
//	    ui.Label("Name", ui.LabelOpts{Bold: true}),
//	    ui.TextField("", "Cube", ui.TextOpts{OnChange: func(s string) {
//	        log.Println(s)
//	    }}),
//	)
//	ctx := kit.NewContext(root)
//	ui.Bind(ctx)
//
// # Options
//
// Basic control constructors take zero or one trailing option struct; omitting it
// means the kit's defaults (ui.Label("Name"), ui.Button("Save")). A
// container takes its children and offers a With form for options
// (ui.Column(children...), ui.ColumnWith(opts, children...)). Opts carries
// the common properties (tooltip, weight, fill). A component starts enabled
// and visible; Disabled and Hidden turn those off. A zero Weight means the
// kit's default of 1, so a child shares its row's width; Fixed asks for its
// natural width instead (the kit's weight 0). Optional numeric properties
// take a pointer (Ptr) so the zero value itself stays reachable.
//
// # Callbacks
//
// OnClick, OnChange and OnToggle map the Python binding's EV_CLICK,
// EV_CHANGE and EV_TOGGLE subscriptions. Value components pass their
// typed value to OnChange; a panel's OnToggle gets its open state and
// OnPin gets the pinned state. Each component installs a typed handler
// on its node, so its lifetime follows the tree. Bind enables delivery
// and installs the context-level dispatcher for menu items and hotkeys;
// call it once after NewContext and before NewWindow. Unbind turns
// delivery off again.
//
// # Components
//
// Beyond the widgets and containers, the facade carries the Python
// binding's data views (ListView, TreeView, GridView, FileBrowser), the
// node editor (GraphNode, NodeEditor), the data editors (ColorRamp,
// CurveMapping, NormalBall, Histogram), the templates (IDSelector,
// PathField), Image, Video, Popover, ColorPicker and App. Handlers
// carries every event kind a node can receive, and wrappers install the
// typed callbacks their Python component defines.
//
// # Screens
//
// Screen and Area lay out Blender's areas on kit's screen subsystem:
// splits, joins, docks, the editor name, headers and named regions with
// their size, side, hotkey, overlap, resizability and resize callbacks.
// Screen's OnArea reports the area notices, and OnChange returns the
// layout text to store and restore.
//
// The shared foundation lives in ui/core and the widget implementations in
// the ui/widgets, ui/views, ui/editors, ui/nodes, ui/menus, ui/screen,
// ui/media, ui/templates and ui/popover packages; this package re-exports
// them for the declarative facade.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/app"
	"github.com/emad-elsaid/bui-go/ui/core"
)

// Ptr returns a pointer to v, for the optional option fields.
func Ptr[T any](v T) *T { return core.Ptr(v) }

// Align is a label's text alignment.
type Align = core.Align

const (
	AlignLeft   = core.AlignLeft
	AlignCenter = core.AlignCenter
	AlignRight  = core.AlignRight
)

// Color is RGBA in 0..1.
type Color = core.Color

// Color3 is an opaque RGB color.
func Color3(r, g, b float32) Color { return core.Color3(r, g, b) }

// Opts is the property set every component shares.
type Opts = core.Opts

// Motion is the metadata Opts stores for a component's motion props.
type Motion = core.Motion

// StackOpts is Column, Row, Split and Box.
type StackOpts = core.StackOpts

// Handlers is the typed event set On installs on a node.
type Handlers = core.Handlers

// On adds h to the node's callbacks.
func On(n *kit.Node, h Handlers) { core.On(n, h) }

// MotionOf is the motion metadata Opts stored on n, or nil.
func MotionOf(n *kit.Node) *Motion { return core.MotionOf(n) }

// Bind installs the context-level dispatcher (menu callables and
// hotkeys).
func Bind(ctx *kit.Context) { core.Bind(ctx) }

// Unbind stops context-level event delivery for ctx.
func Unbind(ctx *kit.Context) { core.Unbind(ctx) }

// Replace puts new where old is among parent's children and returns new,
// or nil when old is not a child.
func Replace(parent, old, new *kit.Node) *kit.Node { return core.Replace(parent, old, new) }

// Click invokes n's OnClick as the Python Button.click does, when n is
// enabled.
func Click(n *kit.Node) { core.Click(n) }

// -- containers --------------------------------------------------------

// Column stacks its children vertically.
func Column(children ...*kit.Node) *kit.Node { return core.Column(children...) }

// ColumnWith stacks children with options.
func ColumnWith(o StackOpts, children ...*kit.Node) *kit.Node { return core.ColumnWith(o, children...) }

// Row lays its children out horizontally.
func Row(children ...*kit.Node) *kit.Node { return core.Row(children...) }

// RowWith lays out children with options.
func RowWith(o StackOpts, children ...*kit.Node) *kit.Node { return core.RowWith(o, children...) }

// SplitOpts is Split.
type SplitOpts = core.SplitOpts

// Split is a Row where left takes Factor of the width.
func Split(left, right *kit.Node, opts ...SplitOpts) *kit.Node {
	return core.Split(left, right, opts...)
}

// Box is a padded column on the theme's box background.
func Box(children ...*kit.Node) *kit.Node { return core.Box(children...) }

// BoxWith creates a box with options.
func BoxWith(o StackOpts, children ...*kit.Node) *kit.Node { return core.BoxWith(o, children...) }

// GridOpts is Grid.
type GridOpts = core.GridOpts

// Grid flows its children through Columns equal-width columns.
func Grid(children ...*kit.Node) *kit.Node { return core.Grid(children...) }

// GridWith creates a grid with options.
func GridWith(o GridOpts, children ...*kit.Node) *kit.Node { return core.GridWith(o, children...) }

// PanelOpts is Panel.
type PanelOpts = core.PanelOpts

// Panel is a collapsible panel.
func Panel(title string, children ...*kit.Node) *kit.Node { return core.Panel(title, children...) }

// PanelWith creates a panel with options.
func PanelWith(title string, o PanelOpts, children ...*kit.Node) *kit.Node {
	return core.PanelWith(title, o, children...)
}

// PanelBody is the node that holds a panel's children.
func PanelBody(panel *kit.Node) *kit.Node { return core.PanelBody(panel) }

// PanelTitle is Python's Panel.title.
func PanelTitle(panel *kit.Node) string { return core.PanelTitle(panel) }

// PanelCollapsed is Python's Panel.collapsed.
func PanelCollapsed(panel *kit.Node) bool { return core.PanelCollapsed(panel) }

// SetPanelCollapsed is Python's Panel.collapsed setter.
func SetPanelCollapsed(panel *kit.Node, collapsed bool) { core.SetPanelCollapsed(panel, collapsed) }

// TogglePanel flips the panel's open state.
func TogglePanel(panel *kit.Node) { core.TogglePanel(panel) }

// PanelPinned is Python's Panel.pinned.
func PanelPinned(panel *kit.Node) bool { return core.PanelPinned(panel) }

// SetPanelPinned is Python's Panel.pinned setter.
func SetPanelPinned(panel *kit.Node, pinned bool) { core.SetPanelPinned(panel, pinned) }

// Tab is one Tabs page.
type Tab = core.Tab

// TabsOpts is Tabs and SideTabs.
type TabsOpts = core.TabsOpts

// Tabs is a tab strip over pages; the current page shows below it.
func Tabs(pages []Tab, opts ...TabsOpts) *kit.Node { return core.Tabs(pages, opts...) }

// TabsCurrent is Python's Tabs.current.
func TabsCurrent(tabs *kit.Node) int { return core.TabsCurrent(tabs) }

// TabsTitles is Python's Tabs.titles.
func TabsTitles(tabs *kit.Node) []string { return core.TabsTitles(tabs) }

// TabsPage is Python's Tabs.page(): the current page node.
func TabsPage(tabs *kit.Node) *kit.Node { return core.TabsPage(tabs) }

// TabsSelect shows page i and calls its OnChange.
func TabsSelect(tabs *kit.Node, i int) { core.TabsSelect(tabs, i) }

// SideTab is one SideTabs page.
type SideTab = core.SideTab

// SideTabs is the properties editor's icon tab strip on the left.
func SideTabs(pages []SideTab, opts ...TabsOpts) *kit.Node { return core.SideTabs(pages, opts...) }

// SidebarOpts is Sidebar.
type SidebarOpts = core.SidebarOpts

// Sidebar is an editor's N-panel.
func Sidebar(panels []*kit.Node, opts ...SidebarOpts) *kit.Node { return core.Sidebar(panels, opts...) }

// ScrollOpts is ScrollView.
type ScrollOpts = core.ScrollOpts

// ScrollView is a fixed-height viewport over a taller child.
func ScrollView(child *kit.Node, opts ...ScrollOpts) *kit.Node {
	return core.ScrollView(child, opts...)
}

// ScrollViewScroll is Python's ScrollView.scroll (pixels).
func ScrollViewScroll(n *kit.Node) int { return core.ScrollViewScroll(n) }

// SetScrollViewScroll is Python's scroll setter.
func SetScrollViewScroll(n *kit.Node, px int) { core.SetScrollViewScroll(n, px) }

// -- app ---------------------------------------------------------------

// AppOpts is App's optional arguments; nil pointers keep the Python
// defaults.
type AppOpts = app.AppOpts

// App is a window hosting a component tree.
type App = app.App

// ErrAppClosed is returned by Open once the app is closed or has no
// context.
var ErrAppClosed = app.ErrAppClosed

// New builds an app with the default size and options.
func New(title string, children ...*kit.Node) *App {
	return app.New(title, children...)
}

// NewWith builds the root column and its bound context.
func NewWith(title string, size [2]int, o AppOpts, children ...*kit.Node) *App {
	return app.NewWith(title, size, o, children...)
}
