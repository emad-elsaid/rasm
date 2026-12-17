// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/app"
	"github.com/emad-elsaid/bui-go/ui/core"
)

// Align is a label's text alignment.
type Align = core.Align

// Label text alignments.
const (
	AlignLeft   = core.AlignLeft
	AlignCenter = core.AlignCenter
	AlignRight  = core.AlignRight
)

// Color is RGBA in 0..1.
type Color = core.Color

// Color3 is an opaque RGB color.
func Color3(r, g, b float32) Color {
	return core.Color3(r, g, b)
}

// Opts is the property set every component shares.
type Opts = core.Opts

// Motion is the metadata Opts stores for a component's motion props.
type Motion = core.Motion

// StackOpts is Column, Row, Split and Box.
type StackOpts = core.StackOpts

// Handlers is the typed event set On installs on a node.
type Handlers = core.Handlers

// On adds h to the node's callbacks.
func On(n *kit.Node, h Handlers) {
	core.On(n, h)
}

// MotionOf is the motion metadata Opts stored on n, or nil.
func MotionOf(n *kit.Node) *Motion {
	return core.MotionOf(n)
}

// Bind installs the context-level dispatcher (menu callables and
// hotkeys).
func Bind(ctx *kit.Context) {
	core.Bind(ctx)
}

// Unbind stops context-level event delivery for ctx.
func Unbind(ctx *kit.Context) {
	core.Unbind(ctx)
}

// Replace swaps old for replacement and returns the inserted node, or nil on failure.
func Replace(parent, old, replacement *kit.Node) *kit.Node {
	return core.Replace(parent, old, replacement)
}

// Click invokes n's OnClick as the upstream Button.click does, when n is
// enabled.
func Click(n *kit.Node) {
	core.Click(n)
}

// -- containers --------------------------------------------------------

// Column stacks its children vertically.
func Column(children ...*kit.Node) *kit.Node {
	return core.Column(children...)
}

// ColumnWith stacks children with options.
func ColumnWith(o StackOpts, children ...*kit.Node) *kit.Node {
	return core.ColumnWith(o, children...)
}

// Row lays its children out horizontally.
func Row(children ...*kit.Node) *kit.Node {
	return core.Row(children...)
}

// RowWith lays out children with options.
func RowWith(o StackOpts, children ...*kit.Node) *kit.Node {
	return core.RowWith(o, children...)
}

// SplitOpts is Split.
type SplitOpts = core.SplitOpts

// Split is a Row where left takes Factor of the width.
func Split(left, right *kit.Node, opts ...SplitOpts) *kit.Node {
	return core.Split(left, right, opts...)
}

// Box is a padded column on the theme's box background.
func Box(children ...*kit.Node) *kit.Node {
	return core.Box(children...)
}

// BoxWith creates a box with options.
func BoxWith(o StackOpts, children ...*kit.Node) *kit.Node {
	return core.BoxWith(o, children...)
}

// GridOpts is Grid.
type GridOpts = core.GridOpts

// Grid flows its children through Columns equal-width columns.
func Grid(children ...*kit.Node) *kit.Node {
	return core.Grid(children...)
}

// GridWith creates a grid with options.
func GridWith(o GridOpts, children ...*kit.Node) *kit.Node {
	return core.GridWith(o, children...)
}

// PanelOpts is Panel.
type PanelOpts = core.PanelOpts

// Panel is a collapsible panel.
func Panel(title string, children ...*kit.Node) *kit.Node {
	return core.Panel(title, children...)
}

// PanelWith creates a panel with options.
func PanelWith(title string, o PanelOpts, children ...*kit.Node) *kit.Node {
	return core.PanelWith(title, o, children...)
}

// PanelBody is the node that holds a panel's children.
func PanelBody(panel *kit.Node) *kit.Node {
	return core.PanelBody(panel)
}

// PanelTitle is upstream's Panel.title.
func PanelTitle(panel *kit.Node) string {
	return core.PanelTitle(panel)
}

// PanelCollapsed is upstream's Panel.collapsed.
func PanelCollapsed(panel *kit.Node) bool {
	return core.PanelCollapsed(panel)
}

// SetPanelCollapsed is upstream's Panel.collapsed setter.
func SetPanelCollapsed(panel *kit.Node, collapsed bool) {
	core.SetPanelCollapsed(panel, collapsed)
}

// TogglePanel flips the panel's open state.
func TogglePanel(panel *kit.Node) {
	core.TogglePanel(panel)
}

// PanelPinned is upstream's Panel.pinned.
func PanelPinned(panel *kit.Node) bool {
	return core.PanelPinned(panel)
}

// SetPanelPinned is upstream's Panel.pinned setter.
func SetPanelPinned(panel *kit.Node, pinned bool) {
	core.SetPanelPinned(panel, pinned)
}

// Tab is one Tabs page.
type Tab = core.Tab

// TabsOpts is Tabs and SideTabs.
type TabsOpts = core.TabsOpts

// Tabs is a tab strip over pages; the current page shows below it.
func Tabs(pages []Tab, opts ...TabsOpts) *kit.Node {
	return core.Tabs(pages, opts...)
}

// TabsCurrent is upstream's Tabs.current.
func TabsCurrent(tabs *kit.Node) int {
	return core.TabsCurrent(tabs)
}

// TabsTitles is upstream's Tabs.titles.
func TabsTitles(tabs *kit.Node) []string {
	return core.TabsTitles(tabs)
}

// TabsPage is upstream's Tabs.page(): the current page node.
func TabsPage(tabs *kit.Node) *kit.Node {
	return core.TabsPage(tabs)
}

// TabsSelect shows page i and calls its OnChange.
func TabsSelect(tabs *kit.Node, i int) {
	core.TabsSelect(tabs, i)
}

// SideTab is one SideTabs page.
type SideTab = core.SideTab

// SideTabs is the properties editor's icon tab strip on the left.
func SideTabs(pages []SideTab, opts ...TabsOpts) *kit.Node {
	return core.SideTabs(pages, opts...)
}

// SidebarOpts is Sidebar.
type SidebarOpts = core.SidebarOpts

// Sidebar is an editor's N-panel.
func Sidebar(panels []*kit.Node, opts ...SidebarOpts) *kit.Node {
	return core.Sidebar(panels, opts...)
}

// ScrollOpts is ScrollView.
type ScrollOpts = core.ScrollOpts

// ScrollView is a fixed-height viewport over a taller child.
func ScrollView(child *kit.Node, opts ...ScrollOpts) *kit.Node {
	return core.ScrollView(child, opts...)
}

// ScrollViewScroll is upstream's ScrollView.scroll (pixels).
func ScrollViewScroll(n *kit.Node) int {
	return core.ScrollViewScroll(n)
}

// SetScrollViewScroll is upstream's scroll setter.
func SetScrollViewScroll(n *kit.Node, px int) {
	core.SetScrollViewScroll(n, px)
}

// -- app ---------------------------------------------------------------

// AppOpts is App's optional arguments; nil pointers keep the upstream
// defaults.
type AppOpts = app.AppOpts

// App is a window hosting a component tree.
type App = app.App

// ErrAppClosed is returned by Open once the app is closed or has no
// context.
var ErrAppClosed = app.ErrAppClosed

// NewApp builds an app with the default size and options.
func NewApp(title string, children ...*kit.Node) *App {
	return app.NewApp(title, children...)
}

// NewAppWith builds the root column and its bound context.
func NewAppWith(title string, size [2]int, o AppOpts, children ...*kit.Node) *App {
	return app.NewAppWith(title, size, o, children...)
}
