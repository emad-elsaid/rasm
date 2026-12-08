// Containers: the declarative half of kit's layout, panel, tabs,
// scroll and vector widgets. Each maps the Python binding's component
// arguments to node properties.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"math"
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
)

// Column stacks its children vertically.
func Column(o StackOpts, children ...*kit.Node) *kit.Node {
	return newStack("column", o, children)
}

// Row lays its children out horizontally; they share the width by
// Weight unless Fixed.
func Row(o StackOpts, children ...*kit.Node) *kit.Node {
	return newStack("row", o, children)
}

// Split is a Row where left takes factor of the width; nil uses 0.4,
// as Blender's layout.split.
func Split(left, right *kit.Node, factor *float64, o StackOpts) *kit.Node {
	f := 0.4
	if factor != nil {
		f = *factor
	}
	if left != nil {
		kit.SetNum(left, "weight", f)
	}
	if right != nil {
		kit.SetNum(right, "weight", 1-f)
	}
	return newStack("split", o, []*kit.Node{left, right})
}

// Box is a padded column on the theme's box background.
func Box(o StackOpts, children ...*kit.Node) *kit.Node {
	return newStack("box", o, children)
}

// GridOpts is Grid.
type GridOpts struct {
	StackOpts
	Columns *int // nil keeps the kit's two columns
}

// Grid flows its children through Columns equal-width columns.
func Grid(o GridOpts, children ...*kit.Node) *kit.Node {
	n := newStack("grid", o.StackOpts, children)
	if o.Columns != nil {
		kit.SetNum(n, "columns", float64(*o.Columns))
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
// Python Panel does.
func Panel(title string, o PanelOpts, children ...*kit.Node) *kit.Node {
	n := kit.NewNode("panel")
	o.Opts.apply(n)
	kit.SetStr(n, "text", title)
	if o.Category != "" {
		kit.SetStr(n, "category", o.Category)
	}
	if o.Pinned {
		kit.SetNum(n, "pinned", 1)
	}
	if o.Icon != "" {
		kit.SetStr(n, "icon", o.Icon)
	}
	if o.Collapsed {
		kit.SetNum(n, "collapsed", 1)
	}
	for _, h := range o.Header {
		n.Add(h)
	}
	body := PanelBody(n)
	for _, c := range children {
		body.Add(c)
	}
	if o.OnToggle != nil || o.OnPin != nil || o.OnMove != nil {
		attach(n, &handler{toggle: o.OnToggle, pin: o.OnPin, move: o.OnMove})
	}
	return n
}

// PanelBody is the node that holds a panel's children.
func PanelBody(panel *kit.Node) *kit.Node {
	if panel == nil || panel.Type() != "panel" {
		return nil
	}
	body, _ := panel.Ext.(*kit.Node)
	return body
}

// PanelTitle is Python's Panel.title.
func PanelTitle(panel *kit.Node) string {
	if panel == nil || panel.Type() != "panel" {
		return ""
	}
	return panel.Text
}

// PanelCollapsed is Python's Panel.collapsed.
func PanelCollapsed(panel *kit.Node) bool {
	return panel != nil && panel.Flags&kit.NFCollapsed != 0
}

// SetPanelCollapsed is Python's Panel.collapsed setter.
func SetPanelCollapsed(panel *kit.Node, collapsed bool) {
	if panel != nil {
		kit.SetNum(panel, "collapsed", onOff(collapsed))
	}
}

// TogglePanel flips the panel's open state: Python's Panel.toggle.
func TogglePanel(panel *kit.Node) {
	SetPanelCollapsed(panel, !PanelCollapsed(panel))
}

// PanelPinned is Python's Panel.pinned.
func PanelPinned(panel *kit.Node) bool {
	return panel != nil && panel.Flags&kit.NFPinned != 0
}

// SetPanelPinned is Python's Panel.pinned setter.
func SetPanelPinned(panel *kit.Node, pinned bool) {
	if panel != nil {
		kit.SetNum(panel, "pinned", onOff(pinned))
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
func Tabs(pages []Tab, o TabsOpts) *kit.Node {
	n := kit.NewNode("tabs")
	o.Opts.apply(n)
	titles := make([]string, len(pages))
	for i, p := range pages {
		titles[i] = p.Title
	}
	kit.SetStrs(n, "items", titles)
	for _, p := range pages {
		if p.Page != nil {
			n.Add(p.Page)
		} else {
			n.Add(Column(StackOpts{})) // keep title/page indices aligned
		}
	}
	if o.Current != 0 {
		kit.SetNum(n, "current", float64(o.Current))
	}
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) { cb(n.Current) }})
	}
	return n
}

// TabsCurrent is Python's Tabs.current.
func TabsCurrent(tabs *kit.Node) int {
	if tabs == nil {
		return 0
	}
	return tabs.Current
}

// TabsTitles is Python's Tabs.titles.
func TabsTitles(tabs *kit.Node) []string {
	if tabs == nil {
		return nil
	}
	return append([]string(nil), tabs.Items.V...)
}

// TabsPage is Python's Tabs.page(): the current page node.
func TabsPage(tabs *kit.Node) *kit.Node {
	if tabs == nil || tabs.Current < 0 || int(tabs.Current) >= len(tabs.Kids) {
		return nil
	}
	return tabs.Kids[tabs.Current]
}

// TabsSelect shows page i and calls its OnChange, as Python's
// Tabs.select does; out-of-range and unchanged indexes do nothing.
func TabsSelect(tabs *kit.Node, i int) {
	if tabs == nil || i == tabs.Current || i < 0 || i >= len(tabs.Kids) {
		return
	}
	kit.SetNum(tabs, "current", float64(i))
	if h := handlerOf(tabs); h != nil && h.change != nil {
		h.change(tabs)
	}
}

// SideTab is one SideTabs page; Group starts a new tab group, as None
// does between the Python binding's pages.
type SideTab struct {
	Icon  string
	Title string
	Page  *kit.Node
	Group bool
}

// SideTabs is the properties editor's icon tab strip on the left.
func SideTabs(pages []SideTab, o TabsOpts) *kit.Node {
	n := kit.NewNode("sidetabs")
	o.Opts.apply(n)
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
	kit.SetStrs(n, "items", items)
	kit.SetStrs(n, "icons", icons)
	kit.SetStrs(n, "groups", groups)
	for _, p := range pages {
		if p.Page != nil {
			n.Add(p.Page)
		} else {
			n.Add(Column(StackOpts{}))
		}
	}
	if o.Current != 0 {
		kit.SetNum(n, "current", float64(o.Current))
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
func Sidebar(panels []*kit.Node, o SidebarOpts) *kit.Node {
	n := kit.NewNode("sidebar")
	o.Opts.apply(n)
	for _, p := range panels {
		n.Add(p)
	}
	if o.Current != 0 {
		// Python's Sidebar writes "value"; the kit aliases it to
		// current for tabs/sidetabs/sidebar, so "current" also works.
		kit.SetNum(n, "current", float64(o.Current))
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
func ScrollView(child *kit.Node, o ScrollOpts) *kit.Node {
	n := kit.NewNode("scroll")
	o.Opts.apply(n)
	if o.Height > 0 {
		kit.SetNum(n, "height", float64(o.Height)/float64(kit.Unit()))
	} else {
		rows := 8.0
		if o.Rows != nil {
			rows = *o.Rows
		}
		kit.SetNum(n, "rows", float64(int(rows)))
	}
	if child != nil {
		n.Add(child)
	}
	return n
}

// VectorOpts is VectorField.
type VectorOpts struct {
	Opts
	Axes      string // per-field labels; "" uses Python's "XYZW"
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64 // each field's reset value
	Suffix    string
	OnChange  func(value []float64)
}

// ScrollViewScroll is Python's ScrollView.scroll (pixels).
func ScrollViewScroll(n *kit.Node) int {
	if n == nil {
		return 0
	}
	return int(kit.GetNum(n, "scroll"))
}

// SetScrollViewScroll is Python's scroll setter.
func SetScrollViewScroll(n *kit.Node, px int) {
	if n != nil {
		kit.SetNum(n, "scroll", float64(px))
	}
}

// VectorValue is Python's VectorField.value.
func VectorValue(n *kit.Node) []float64 {
	fields := vectorFields(n)
	out := make([]float64, len(fields))
	for i, f := range fields {
		out[i] = f.Value
	}
	return out
}

// SetVectorValue is Python's value setter (notify=True): one number field
// per axis, then the VectorField's OnChange.
func SetVectorValue(n *kit.Node, value []float64) {
	SetVectorValueSilent(n, value)
	if h := handlerOf(n); h != nil && h.vectorNotify != nil {
		h.vectorNotify()
	}
}

// SetVectorValueSilent writes the fields without notifying.
func SetVectorValueSilent(n *kit.Node, value []float64) {
	fields := vectorFields(n)
	for i, f := range fields {
		if i < len(value) {
			kit.SetNum(f, "value", value[i])
		}
	}
}

// vectorFields finds VectorField's number children.
func vectorFields(n *kit.Node) []*kit.Node {
	if n == nil || len(n.Kids) == 0 {
		return nil
	}
	block := n.Kids[len(n.Kids)-1]
	if block == nil {
		return nil
	}
	return block.Kids
}

// ResetValue is ValueComponent.reset: the class's reset action.
func ResetValue(n *kit.Node) {
	if n != nil && n.Class.Reset != nil {
		n.Class.Reset(n)
	}
}

// VectorField is a label over aligned number fields (X/Y/Z). Alt-drag
// edits every field together, as the kit's linked fields. The common
// options apply to every axis field, as Python passes number_kw to each.
func VectorField(label string, value []float64, o VectorOpts) *kit.Node {
	axes := []rune(o.Axes)
	if len(axes) == 0 {
		axes = []rune("XYZW") // Python's default; Go cannot tell "" from omitted
	}
	fields := make([]*kit.Node, len(value))
	for i, v := range value {
		name := strconv.Itoa(i)
		if i < len(axes) {
			name = string(axes[i])
		}
		fields[i] = numberNode("number", name, v, NumberOpts{
			Opts: o.Opts, Min: o.Min, Max: o.Max, Step: o.Step,
			Precision: o.Precision, Integer: o.Integer, Default: o.Default,
			Suffix: o.Suffix,
		})
	}
	block := Column(StackOpts{Align: true}, fields...)
	if len(fields) > 0 {
		linkFields(fields)
	}
	children := make([]*kit.Node, 0, 2)
	if label != "" {
		children = append(children, Label(label, LabelOpts{}))
	}
	children = append(children, block)
	spacing := int(math.RoundToEven(float64(kit.Unit()) * 0.1)) // Python's round()
	if spacing < 1 {
		spacing = 1
	}
	out := Column(StackOpts{Spacing: &spacing}, children...)
	if o.OnChange != nil {
		cb := o.OnChange
		read := func(*kit.Node) {
			vals := make([]float64, len(fields))
			for i, f := range fields {
				vals[i] = f.Value
			}
			cb(vals)
		}
		for _, f := range fields {
			attach(f, &handler{change: read})
		}
		attach(out, &handler{vectorNotify: func() { read(out) }})
	}
	return out
}

// linkFields is BK_link_fields: every field links to the others and the
// parent block is marked as a vector.
func linkFields(fields []*kit.Node) {
	for i, f := range fields {
		f.Linked = make([]*kit.Node, 0, len(fields)-1)
		for j, other := range fields {
			if j != i {
				f.Linked = append(f.Linked, other)
			}
		}
		f.LinkedStart = make([]float64, len(f.Linked))
	}
	if parent := fields[0].Parent; parent != nil {
		parent.Flags |= kit.NFVector
	}
}
