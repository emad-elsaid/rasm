// SPDX-License-Identifier: GPL-3.0-or-later

package lists

import (
	"maps"
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
)

// ListViewOpts is ListView.
type ListViewOpts struct {
	kit.Opts
	Rows     int      // visible rows; 0 keeps upstream's 5
	Icons    []string // parallel to the items
	OnChange func(index int)
	OnRename func(index int, name string)
}

// NewListView builds a scrollable, renameable list with value selected.
func NewListView(items []string, value int, o ListViewOpts) *List {
	widget := NewList()
	o.Apply(widget)
	rows := o.Rows
	if rows <= 0 {
		rows = 5
	}
	widget.SetRows(rows)
	widget.SetItems(items)
	if len(o.Icons) > 0 {
		widget.SetIconNames(o.Icons)
	}
	widget.SetValueInitial(float64(value))
	if o.OnChange != nil || o.OnRename != nil {
		cb, ren := o.OnChange, o.OnRename
		kit.On(widget, kit.Handlers{
			Change: func(kit.Widget) {
				if cb != nil {
					cb(int(widget.Value))
				}
			},
			Rename: func(_ kit.Widget, index int, text string) {
				if ren != nil {
					ren(index, text)
				}
			},
		})
	}

	return widget
}

// ListViewItems is upstream's ListView.items.
func ListViewItems(n *List) []string {
	if n == nil {
		return nil
	}

	return append([]string(nil), n.Items...)
}

// SetListViewItems is upstream's items setter; the selected index clamps.
func SetListViewItems(n *List, items []string) {
	if n != nil {
		n.SetItems(items)
	}
}

// SetTreeViewRoots is upstream's TreeView.roots setter: replace the roots, skipping nil items.
func SetTreeViewRoots(n *Tree, roots []*TreeItem) {
	if n == nil {
		return
	}
	if n.data.names == nil {
		n.data.names = []string{}
	}

	items := make([]*TreeItem, 0, len(roots))
	for _, r := range roots {
		if r == nil {
			continue
		}
		items = append(items, r)
	}
	TreeSetRoots(n, items)
}

// TreeViewRoots is upstream's TreeView.roots.
func TreeViewRoots(w *Tree) []*TreeItem {
	return TreeRoots(w)
}

// GridViewItems is upstream's GridView.items: label, preview icon or color.
func GridViewItems(n *Gridview) []GridItem {
	if n == nil {
		return nil
	}
	labels := n.Items

	icons := n.ItemIconsS
	colors := n.colors

	out := make([]GridItem, len(labels))
	for i, label := range labels {
		out[i].Label = label
		if i < len(icons) {
			out[i].Icon = icons[i]
		}
		if i < len(colors) && colors[i] != [4]float32{} {
			c := kit.Color(colors[i])
			out[i].Color = &c
		}
	}

	return out
}

// SetGridViewItems is upstream's items setter: labels, icons and colors.
func SetGridViewItems(n *Gridview, items []GridItem) {
	if n == nil {
		return
	}
	labels := make([]string, len(items))
	icons := make([]string, len(items))

	colors := make([][4]float32, len(items))
	for i, it := range items {
		labels[i] = it.Label
		icons[i] = it.Icon
		if it.Color != nil {
			colors[i] = [4]float32(*it.Color)
		}
	}
	n.SetItems(labels)
	n.SetIconNames(icons)
	GridviewSetColors(n, colors)
}

// ListScroll is upstream's ListView.scroll.
func ListScroll(w *List) int {
	if w == nil {
		return 0
	}

	return w.Scroll
}

// ListEditing is upstream's ListView.editing.
func ListEditing(w *List) bool {
	return w != nil && w.Edit != nil
}

// TreeItemOpts is NewTreeItem.
type TreeItemOpts struct {
	Icon     string
	Expanded *bool // nil keeps upstream's default open
	Data     any
	Toggles  map[string]bool
}

// NewTreeItemWith builds a tree row and its children.
func NewTreeItemWith(label string, o TreeItemOpts, children ...*TreeItem) *TreeItem {
	it := NewTreeItem(label, kit.IconsLookup(o.Icon))
	it.Data = o.Data
	it.Toggles = map[string]bool{}
	it.SetRef(it)
	if o.Expanded != nil {
		it.SetExpanded(*o.Expanded)
	}
	maps.Copy(it.Toggles, o.Toggles)
	it.Add(children...)

	return it
}

// Add appends children; one child is returned, as upstream's TreeItem.add.
func (t *TreeItem) Add(children ...*TreeItem) *TreeItem {
	if t == nil {
		return nil
	}
	var added *TreeItem
	count := 0

	for _, c := range children {
		if c != nil {
			if t.Toggles != nil && c.Ref() == nil {
				c.SetRef(c)
			}
			t.addChild(c)
			added = c
			count++
		}
	}
	if count == 1 {
		return added
	}

	return t
}

// SetExpanded folds or opens the row.
func (t *TreeItem) SetExpanded(v bool) {
	if t != nil {
		t.Expanded = v
	}
}

// IsExpanded is upstream's TreeItem.expanded.
func (t *TreeItem) IsExpanded() bool {
	return t != nil && t.Expanded
}

// Outliner toggle columns and their (off, on) icons, as the upstream tree view.
var treeToggleIcons = map[string][2]string{
	"hide":   {"HIDE_OFF", "HIDE_ON"},
	"select": {"RESTRICT_SELECT_OFF", "RESTRICT_SELECT_ON"},
	"render": {"RESTRICT_RENDER_OFF", "RESTRICT_RENDER_ON"},
	"lock":   {"UNLOCKED", "LOCKED"},
}

// TreeViewOpts is TreeView.
type TreeViewOpts struct {
	kit.Opts
	Rows     int      // visible rows; 0 keeps upstream's 8
	Columns  []string // outliner toggle columns: hide, select, render, lock
	OnChange func(item *TreeItem)
	OnToggle func(item *TreeItem, column string, value bool)
	OnRename func(item *TreeItem, name string)
}

// NewTreeView builds an outliner with expandable rows and optional toggle columns.
func NewTreeView(roots []*TreeItem, o TreeViewOpts) *Tree {
	widget := NewTree()
	o.Apply(widget)
	rows := o.Rows
	if rows <= 0 {
		rows = 8
	}
	widget.SetRows(rows)

	icons := make([]string, 0, 2*len(o.Columns))
	for _, c := range o.Columns {
		pair, ok := treeToggleIcons[c]
		if !ok {
			pair = [2]string{"CHECKMARK", "X"}
		}
		icons = append(icons, pair[0], pair[1])
	}
	if len(icons) > 0 {
		widget.SetIconNames(icons)
	}
	widget.data.names = append([]string{}, o.Columns...)
	SetTreeViewRoots(widget, roots)
	bindTree(widget, o)

	return widget
}

func bindTree(widget *Tree, o TreeViewOpts) {
	cb, tog, ren := o.OnChange, o.OnToggle, o.OnRename
	kit.On(widget, kit.Handlers{
		Change: func(kit.Widget) {
			if cb != nil {
				cb(widget.data.selected)
			}
		},
		TreeToggle: func(_ kit.Widget, ref any, col int, value bool) {
			// Column -1 reports expansion, not a toggle.
			it := widget.toggling
			if it == nil {
				it, _ = ref.(*TreeItem)
			}
			if it != nil && col >= 0 {
				it.SetToggle(col, value)
			}
			if tog != nil {
				tog(it, colName(widget.data.names, col), value)
			}
		},
		Rename: func(_ kit.Widget, row int, text string) {
			if ren != nil {
				ren(itemOf(widget, TreeRow(widget, row)), text)
			}
		},
	})
}

// itemOf prefers the event's item, then the row's.
func itemOf(n *Tree, it *TreeItem) *TreeItem {
	if it != nil {
		return it
	}

	return n.data.selected
}

func colName(columns []string, i int) string {
	if i < 0 {
		return "" // expand/collapse is not a toggle column
	}
	if i < len(columns) {
		return columns[i]
	}

	return strconv.Itoa(i)
}

// SelectedTreeItem is the selected row, or nil.
func SelectedTreeItem(w *Tree) *TreeItem {
	return TreeSelected(w)
}

// SelectTreeItem selects an item and returns the row index, or -1.
func SelectTreeItem(n *Tree, item *TreeItem) int {
	if n == nil {
		return -1
	}
	TreeSelect(n, item)

	return n.selected()
}

// TreeRowAt is the visible row's item, or nil.
func TreeRowAt(w *Tree, row int) *TreeItem {
	return TreeRow(w, row)
}

// GridItem describes a preview tile where Color takes precedence over Icon.
type GridItem struct {
	Label string
	Icon  string
	Color *kit.Color
}

// GridViewOpts is GridView.
type GridViewOpts struct {
	kit.Opts
	Tile       float64 // widget units per tile; 0 keeps upstream's 4
	Rows       float64 // tile rows of height; 0 keeps upstream's 2
	OnChange   func(index int)
	OnActivate func(index int)
}

// NewGridView is Blender's preview-tile grid; double-click or Return activates a tile.
func NewGridView(items []GridItem, value int, o GridViewOpts) *Gridview {
	widget := NewEmptyGridView()
	o.Apply(widget)
	tile, rows := o.Tile, o.Rows
	if tile <= 0 {
		tile = 4
	}
	if rows <= 0 {
		rows = 2
	}
	widget.SetTile(float32(tile))
	widget.SetHeight(float32(rows))
	SetGridViewItems(widget, items)
	widget.SetValueInitial(float64(value))
	if o.OnChange != nil || o.OnActivate != nil {
		cb, act := o.OnChange, o.OnActivate
		kit.On(widget, kit.Handlers{
			Change: func(kit.Widget) {
				if cb != nil {
					cb(int(widget.Value))
				}
			},
			Activate: func(_ kit.Widget, index int) {
				if act != nil {
					act(index)
				}
			},
		})
	}

	return widget
}

// GridTileRect returns the tile bounds used for drawing and hit testing.
func GridTileRect(n *Gridview, i int) kit.Rect {
	if n == nil {
		return kit.Rect{}
	}

	return gridTile(n, i)
}

// GridRowCount is upstream's GridView rows of height.
func GridRowCount(n *Gridview) int {
	if n == nil {
		return 0
	}

	return int(n.HeightUnits)
}
