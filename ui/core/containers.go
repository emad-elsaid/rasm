// Containers: the declarative half of kit's layout, panel, tabs and
// scroll widgets. Each maps the upstream component arguments to
// node properties.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
)

// Column stacks its children vertically.
func Column(children ...*kit.Node) *kit.Node {
	return ColumnWith(StackOpts{}, children...)
}

// ColumnWith stacks children with options.
func ColumnWith(o StackOpts, children ...*kit.Node) *kit.Node {
	return NewStack(kit.NewColumn, o, children)
}

// Row lays its children out horizontally; they share the width by
// Weight unless Fixed.
func Row(children ...*kit.Node) *kit.Node {
	return RowWith(StackOpts{}, children...)
}

// RowWith lays out children with options.
func RowWith(o StackOpts, children ...*kit.Node) *kit.Node {
	return NewStack(kit.NewRow, o, children)
}

// SplitOpts is Split.
type SplitOpts struct {
	StackOpts
	Factor *float64 // nil uses 0.4, as Blender's layout.split
}

// Split is a Row where left takes Factor of the width.
func Split(left, right *kit.Node, opts ...SplitOpts) *kit.Node {
	o := OneOption(opts)
	f := 0.4
	if o.Factor != nil {
		f = *o.Factor
	}
	if left != nil {
		left.SetWeight(float32(f))
	}
	if right != nil {
		right.SetWeight(float32(1 - f))
	}

	return NewStack(kit.NewSplit, o.StackOpts, []*kit.Node{left, right})
}

// Box is a padded column on the theme's box background.
func Box(children ...*kit.Node) *kit.Node {
	return BoxWith(StackOpts{}, children...)
}

// BoxWith creates a box with options.
func BoxWith(o StackOpts, children ...*kit.Node) *kit.Node {
	return NewStack(kit.NewBox, o, children)
}

// GridOpts is Grid.
type GridOpts struct {
	StackOpts
	Columns *int // nil keeps the kit's two columns
}

// Grid flows its children through Columns equal-width columns.
func Grid(children ...*kit.Node) *kit.Node {
	return GridWith(GridOpts{}, children...)
}

// GridWith creates a grid with options.
func GridWith(o GridOpts, children ...*kit.Node) *kit.Node {
	n := NewStack(kit.NewGrid, o.StackOpts, children)
	if o.Columns != nil {
		n.SetColumns(*o.Columns)
	}

	return n
}

// PanelOpts is Panel.
type PanelOpts struct {
	Opts
	Icon      string
	Collapsed bool
	Category  string      // in a Sidebar: the tab it shows under
	Pinned    bool        // in a Sidebar: shown under every tab
	Header    []*kit.Node // header widgets, before the title's body
	OnToggle  func(bool)  // opened or closed
	OnPin     func(bool)  // the pin toggled
	OnMove    func(from, to int)
}

// Panel is a collapsible panel. Children go into the panel body, as the
// upstream Panel does.
func Panel(title string, children ...*kit.Node) *kit.Node {
	return PanelWith(title, PanelOpts{}, children...)
}

// PanelWith creates a panel with options.
func PanelWith(title string, o PanelOpts, children ...*kit.Node) *kit.Node {
	n := panel.NewPanel().BaseWidget()
	o.Apply(n)
	n.SetText(title)
	if o.Category != "" {
		n.SetCategory(o.Category)
	}
	if o.Pinned {
		n.SetPinned(true)
	}
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.Collapsed {
		n.SetCollapsed(true)
	}

	for _, h := range o.Header {
		n.Add(h)
	}

	body := panel.Body(n)
	for _, c := range children {
		body.Add(c)
	}
	if o.OnToggle != nil || o.OnPin != nil || o.OnMove != nil {
		attach(n, &handler{toggle: o.OnToggle, pin: o.OnPin, move: o.OnMove})
	}

	return n
}

// PanelBody is the node that holds a panel's children.
func PanelBody(p *kit.Node) *kit.Node {
	if p == nil || !kit.Is[*panel.Panel](p) {
		return nil
	}

	return panel.Body(p)
}

// PanelTitle is upstream's Panel.title.
func PanelTitle(pn *kit.Node) string {
	if pn == nil || !kit.Is[*panel.Panel](pn) {
		return ""
	}

	return pn.Text
}

// PanelCollapsed is upstream's Panel.collapsed.
func PanelCollapsed(panel *kit.Node) bool {
	return panel != nil && panel.Flags&kit.NFCollapsed != 0
}

// SetPanelCollapsed is upstream's Panel.collapsed setter.
func SetPanelCollapsed(panel *kit.Node, collapsed bool) {
	if panel != nil {
		panel.SetCollapsed(collapsed)
	}
}

// TogglePanel flips the panel's open state: upstream's Panel.toggle.
func TogglePanel(panel *kit.Node) {
	SetPanelCollapsed(panel, !PanelCollapsed(panel))
}

// PanelPinned is upstream's Panel.pinned.
func PanelPinned(panel *kit.Node) bool {
	return panel != nil && panel.Flags&kit.NFPinned != 0
}

// SetPanelPinned is upstream's Panel.pinned setter.
func SetPanelPinned(panel *kit.Node, pinned bool) {
	if panel != nil {
		panel.SetPinned(pinned)
	}
}

// Tab is one Tabs page.
type Tab struct {
	Title string
	Page  *kit.Node
}

// TabsOpts is Tabs and SideTabs.
type TabsOpts struct {
	Opts
	Current  int
	OnChange func(index int)
}

// Tabs is a tab strip over pages; the current page shows below it.
func Tabs(pages []Tab, opts ...TabsOpts) *kit.Node {
	o := OneOption(opts)
	n := panel.NewTabs().BaseWidget()
	o.Apply(n)

	titles := make([]string, len(pages))
	for i, p := range pages {
		titles[i] = p.Title
	}
	n.SetItems(titles)

	for _, p := range pages {
		if p.Page != nil {
			n.Add(p.Page)
		} else {
			n.Add(Column()) // keep title/page indices aligned
		}
	}
	if o.Current != 0 {
		n.SetCurrent(o.Current)
	}
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) { cb(n.Current) }})
	}

	return n
}

// TabsCurrent is upstream's Tabs.current.
func TabsCurrent(tabs *kit.Node) int {
	if tabs == nil {
		return 0
	}

	return tabs.Current
}

// TabsTitles is upstream's Tabs.titles.
func TabsTitles(tabs *kit.Node) []string {
	if tabs == nil {
		return nil
	}

	return append([]string(nil), tabs.Items.V...)
}

// TabsPage is upstream's Tabs.page(): the current page node.
func TabsPage(tabs *kit.Node) *kit.Node {
	if tabs == nil || tabs.Current < 0 || int(tabs.Current) >= len(tabs.Kids) {
		return nil
	}

	return tabs.Kids[tabs.Current]
}

// TabsSelect shows page i and calls its OnChange, as upstream's
// Tabs.select does; out-of-range and unchanged indexes do nothing.
func TabsSelect(tabs *kit.Node, i int) {
	if tabs == nil || i == tabs.Current || i < 0 || i >= len(tabs.Kids) {
		return
	}
	tabs.SetCurrent(i)
	if h := handlerOf(tabs); h != nil && h.change != nil {
		h.change(tabs)
	}
}

// SideTab is one SideTabs page; an empty Group starts a new tab group.
type SideTab struct {
	Icon  string
	Title string
	Page  *kit.Node
	Group bool
}

// SideTabs is the properties editor's icon tab strip on the left.
func SideTabs(pages []SideTab, opts ...TabsOpts) *kit.Node {
	o := OneOption(opts)
	n := panel.NewSidetabs().BaseWidget()
	o.Apply(n)
	items := make([]string, len(pages))
	icons := make([]string, len(pages))

	groups := make([]string, len(pages))
	for i, p := range pages {
		items[i] = p.Title
		icons[i] = p.Icon
		if p.Group {
			groups[i] = "1"
		} else {
			groups[i] = "0"
		}
	}
	n.SetItems(items)
	n.SetIconNames(icons)
	n.SetGroups(groups)

	for _, p := range pages {
		if p.Page != nil {
			n.Add(p.Page)
		} else {
			n.Add(Column())
		}
	}
	if o.Current != 0 {
		n.SetCurrent(o.Current)
	}
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) { cb(n.Current) }})
	}

	return n
}

// SidebarOpts is Sidebar.
type SidebarOpts struct {
	Opts
	Current  int // active category index
	OnChange func(index int)
}

// Sidebar is an editor's N-panel: panels with a Category show under a
// tab per category.
func Sidebar(panels []*kit.Node, opts ...SidebarOpts) *kit.Node {
	o := OneOption(opts)
	n := screen.NewSidebar().BaseWidget()
	o.Apply(n)

	for _, p := range panels {
		n.Add(p)
	}
	if o.Current != 0 {
		// upstream's Sidebar writes "value"; the kit aliases it to
		// current for tabs/sidetabs/sidebar, so "current" also works.
		n.SetCurrent(o.Current)
	}
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) { cb(n.Current) }})
	}

	return n
}

// ScrollOpts is ScrollView.
type ScrollOpts struct {
	Opts
	Height int      // viewport height in px; 0 uses Rows
	Rows   *float64 // natural height in units; nil uses 8
}

// ScrollView is a fixed-height viewport over a taller child.
func ScrollView(child *kit.Node, opts ...ScrollOpts) *kit.Node {
	o := OneOption(opts)
	n := kit.NewScroll().BaseWidget()
	o.Apply(n)
	if o.Height > 0 {
		n.SetHeight(float32(o.Height) / float32(kit.Unit()))
	} else {
		rows := 8.0
		if o.Rows != nil {
			rows = *o.Rows
		}
		n.SetRows(int(rows))
	}
	if child != nil {
		n.Add(child)
	}

	return n
}

// ScrollViewScroll is upstream's ScrollView.scroll (pixels).
func ScrollViewScroll(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return n.ScrollPos()
}

// SetScrollViewScroll is upstream's scroll setter.
func SetScrollViewScroll(n *kit.Node, px int) {
	if n != nil {
		n.SetScroll(px)
	}
}
