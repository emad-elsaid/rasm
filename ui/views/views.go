// Data views: Blender's UI list, tree view and grid view, and the File
// Browser. This file maps the upstream constructor arguments and
// callbacks onto the typed constructors in kit/widgets.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package views

import (
	"maps"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
)

// ListViewOpts is ListView.
type ListViewOpts struct {
	core.Opts
	Rows     int      // visible rows; 0 keeps upstream's 5
	Icons    []string // parallel to the items
	OnChange func(index int)
	OnRename func(index int, name string)
}

// ListView is Blender's UI list: wheel scrolls, arrows select,
// double-click or F2 renames. Value is the selected index.
func ListView(items []string, value int, o ListViewOpts) *kit.Node {
	n := lists.NewList().BaseWidget()
	o.Apply(n)
	rows := o.Rows
	if rows <= 0 {
		rows = 5
	}
	n.SetRows(rows)
	n.SetItems(items)
	if len(o.Icons) > 0 {
		n.SetIconNames(o.Icons)
	}
	n.SetValueInitial(float64(value))
	if o.OnChange != nil || o.OnRename != nil {
		cb, ren := o.OnChange, o.OnRename
		core.On(n, core.Handlers{
			Change: func(n *kit.Node) {
				if cb != nil {
					cb(int(n.Value))
				}
			},
			Rename: func(n *kit.Node, index int, text string) {
				if ren != nil {
					ren(index, text)
				}
			},
		})
	}

	return n
}

// ListViewItems is upstream's ListView.items.
func ListViewItems(n *kit.Node) []string {
	if n == nil {
		return nil
	}

	return append([]string(nil), n.Items.V...)
}

// SetListViewItems is upstream's items setter; the selected index clamps.
func SetListViewItems(n *kit.Node, items []string) {
	if n != nil {
		n.SetItems(items)
	}
}

// treeColumnsOf returns the toggle columns a TreeView records.
func treeColumnsOf(n *kit.Node) []string {
	if n == nil {
		return nil
	}
	if s := leafOf(n); s != nil {
		return s.treeColumns
	}

	return nil
}

// SetTreeViewRoots is upstream's TreeView.roots setter: push the toggle
// states and replace the roots.
func SetTreeViewRoots(n *kit.Node, roots []*TreeItem) {
	if n == nil {
		return
	}
	cols := treeColumnsOf(n)

	items := make([]*lists.TreeItem, 0, len(roots))
	for _, r := range roots {
		if r == nil {
			continue
		}
		treePushToggles(r, cols)
		r.SetRef(r)
		items = append(items, r.TreeItem)
	}
	lists.TreeSetRoots(n, items)
}

// TreeViewRoots is upstream's TreeView.roots.
func TreeViewRoots(n *kit.Node) []*TreeItem {
	if n == nil {
		return nil
	}
	out := make([]*TreeItem, 0)

	for _, it := range lists.TreeRoots(n) {
		if w := wrapperOf(it); w != nil {
			out = append(out, w)
		}
	}

	return out
}

// GridViewItems is upstream's GridView.items: label, preview icon or color.
func GridViewItems(n *kit.Node) []GridItem {
	if n == nil {
		return nil
	}
	labels := n.Items.V

	icons := make([]string, kit.PropStrsCount(n, "icons"))
	for i := range icons {
		icons[i], _ = kit.PropStrsAt(n, "icons", i)
	}
	colors := lists.GridviewColors(n)

	out := make([]GridItem, len(labels))
	for i, label := range labels {
		out[i].Label = label
		if i < len(icons) {
			out[i].Icon = icons[i]
		}
		if i < len(colors) && colors[i] != [4]float32{} {
			c := core.Color(colors[i])
			out[i].Color = &c
		}
	}

	return out
}

// SetGridViewItems is upstream's items setter: labels, icons and colors.
func SetGridViewItems(n *kit.Node, items []GridItem) {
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
	lists.GridviewSetColors(n, colors)
}

// ListScroll is upstream's ListView.scroll.
func ListScroll(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return n.Scroll
}

// ListEditing is upstream's ListView.editing.
func ListEditing(n *kit.Node) bool {
	return n != nil && n.Edit != nil
}

// TreeItem is one tree row. Data is the caller's
// payload; Toggles mirrors the per-column states the view pushes down.
type TreeItem struct {
	*lists.TreeItem
	Data    any
	Toggles map[string]bool
}

// TreeItemOpts is NewTreeItem.
type TreeItemOpts struct {
	Icon     string
	Expanded *bool // nil keeps upstream's default open
	Data     any
	Toggles  map[string]bool
}

// NewTreeItem builds a tree row and its children.
func NewTreeItem(label string, o TreeItemOpts, children ...*TreeItem) *TreeItem {
	it := &TreeItem{
		TreeItem: lists.NewTreeItem(label, kit.IconsLookup(o.Icon)),
		Data:     o.Data,
		Toggles:  map[string]bool{},
	}
	it.SetRef(it)
	if o.Expanded != nil {
		it.Set("expanded", core.OnOff(*o.Expanded))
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
	var added []*TreeItem

	for _, c := range children {
		if c != nil {
			c.SetRef(c)
			t.TreeItem.Add(c.TreeItem)
			added = append(added, c)
		}
	}
	if len(added) == 1 {
		return added[0]
	}

	return t
}

// SetExpanded folds or opens the row.
func (t *TreeItem) SetExpanded(v bool) {
	if t != nil {
		t.Set("expanded", core.OnOff(v))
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
	core.Opts
	Rows     int      // visible rows; 0 keeps upstream's 8
	Columns  []string // outliner toggle columns: hide, select, render, lock
	OnChange func(item *TreeItem)
	OnToggle func(item *TreeItem, column string, value bool)
	OnRename func(item *TreeItem, name string)
}

// TreeView is Blender's outliner. Arrows expand, double-click or F2
// renames, the toggle columns are clicked or dragged.
func TreeView(roots []*TreeItem, o TreeViewOpts) *kit.Node {
	n := lists.NewTree().BaseWidget()
	o.Apply(n)
	rows := o.Rows
	if rows <= 0 {
		rows = 8
	}
	n.SetRows(rows)

	icons := make([]string, 0, 2*len(o.Columns))
	for _, c := range o.Columns {
		pair, ok := treeToggleIcons[c]
		if !ok {
			pair = [2]string{"CHECKMARK", "X"}
		}
		icons = append(icons, pair[0], pair[1])
	}
	if len(icons) > 0 {
		n.SetIconNames(icons)
	}
	cols := append([]string(nil), o.Columns...)

	items := make([]*lists.TreeItem, 0, len(roots))
	for _, r := range roots {
		if r == nil {
			continue
		}
		treePushToggles(r, cols)
		r.SetRef(r)
		items = append(items, r.TreeItem)
	}
	lists.TreeSetRoots(n, items)
	bindTree(n, o, cols)
	setLeaf(n, &leafState{treeColumns: cols})

	return n
}

func bindTree(n *kit.Node, o TreeViewOpts, cols []string) {
	cb, tog, ren := o.OnChange, o.OnToggle, o.OnRename
	core.On(n, core.Handlers{ // always: the handler carries the columns and mirror
		Change: func(n *kit.Node) {
			if cb != nil {
				cb(itemOf(n, lists.TreeSelected(n)))
			}
		},
		TreeToggle: func(n *kit.Node, ref any, col int, value bool) {
			// real toggle columns mirror into the item; Column -1 is
			// expand/collapse and must not flip the last column
			if it := itemOfRef(ref); it != nil && col >= 0 {
				if it.Toggles == nil {
					it.Toggles = map[string]bool{}
				}
				it.Toggles[colName(treeColumnsOf(n), col)] = value
			}
			if tog != nil {
				tog(itemOfRef(ref), colName(cols, col), value)
			}
		},
		Rename: func(n *kit.Node, row int, text string) {
			if ren != nil {
				ren(itemOf(n, lists.TreeRow(n, row)), text)
			}
		},
	})
}

// treePushToggles writes every item's named toggles into its column bits.
func treePushToggles(t *TreeItem, columns []string) {
	if t == nil {
		return
	}
	t.SetRef(t)

	for k, name := range columns {
		t.Set("toggle"+strconv.Itoa(k), core.OnOff(t.Toggles[name]))
	}

	for i := range t.ChildCount() {
		treePushToggles(wrapperOf(t.Child(i)), columns)
	}
}

// wrapperOf is the Go wrapper on a kit item's ref.
func wrapperOf(it *lists.TreeItem) *TreeItem {
	if it == nil {
		return nil
	}
	w, _ := it.Ref().(*TreeItem)

	return w
}

func itemOfRef(ref any) *TreeItem {
	w, _ := ref.(*TreeItem)

	return w
}

// itemOf prefers the event's item, then the row's.
func itemOf(n *kit.Node, it *lists.TreeItem) *TreeItem {
	if w := wrapperOf(it); w != nil {
		return w
	}
	if w := wrapperOf(lists.TreeSelected(n)); w != nil {
		return w
	}

	return nil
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

// SelectedTreeItem is the selected row's wrapper, or nil.
func SelectedTreeItem(n *kit.Node) *TreeItem {
	if n == nil {
		return nil
	}

	return wrapperOf(lists.TreeSelected(n))
}

// SelectTreeItem selects an item and returns the row index, or -1.
func SelectTreeItem(n *kit.Node, item *TreeItem) int {
	if n == nil {
		return -1
	}
	if item == nil { // a nil item clears the selection
		lists.TreeSelect(n, nil)

		return -1
	}
	lists.TreeSelect(n, item.TreeItem)

	for i := range lists.TreeRowCount(n) {
		if lists.TreeRow(n, i) == item.TreeItem {
			return i
		}
	}

	return -1
}

// TreeRowCount is upstream's TreeView.row_count.
func TreeRowCount(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return lists.TreeRowCount(n)
}

// TreeRowRect is the visible row's rect.
func TreeRowRect(n *kit.Node, row int) kit.Rect {
	if n == nil {
		return kit.Rect{}
	}

	return lists.TreeRowRect(n, row)
}

// TreeRowAt is the visible row's item wrapper, or nil.
func TreeRowAt(n *kit.Node, row int) *TreeItem {
	if n == nil {
		return nil
	}

	return wrapperOf(lists.TreeRow(n, row))
}

// GridItem is one grid tile: a label with an icon or an RGBA preview.
// A non-nil Color wins over Icon, as upstream's tuple previews do.
type GridItem struct {
	Label string
	Icon  string
	Color *core.Color
}

// GridViewOpts is GridView.
type GridViewOpts struct {
	core.Opts
	Tile       float64 // widget units per tile; 0 keeps upstream's 4
	Rows       float64 // tile rows of height; 0 keeps upstream's 2
	OnChange   func(index int)
	OnActivate func(index int)
}

// GridView is Blender's preview-tile grid; double-click or Return
// activates a tile.
func GridView(items []GridItem, value int, o GridViewOpts) *kit.Node {
	n := lists.NewGridview().BaseWidget()
	o.Apply(n)
	tile, rows := o.Tile, o.Rows
	if tile <= 0 {
		tile = 4
	}
	if rows <= 0 {
		rows = 2
	}
	n.SetTile(float32(tile))
	n.SetHeight(float32(rows))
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
	lists.GridviewSetColors(n, colors)
	if len(icons) > 0 {
		n.SetIconNames(icons)
	}
	n.SetValueInitial(float64(value))
	if o.OnChange != nil || o.OnActivate != nil {
		cb, act := o.OnChange, o.OnActivate
		core.On(n, core.Handlers{
			Change: func(n *kit.Node) {
				if cb != nil {
					cb(int(n.Value))
				}
			},
			Activate: func(n *kit.Node, index int) {
				if act != nil {
					act(index)
				}
			},
		})
	}

	return n
}

// GridTileRect mirrors the kit's tile layout, as upstream's tile_rect.
func GridTileRect(n *kit.Node, i int) kit.Rect {
	if n == nil {
		return kit.Rect{}
	}
	u := kit.Unit()
	tile := kit.GetPropNum(n, "tile")
	t := int(math.RoundToEven(tile * float64(u)))
	pad := kit.Pad()
	cols := max((n.W-pad)/(t+pad), 1)
	gap := float64(n.W-cols*t) / float64(cols+1)
	r, c := i/cols, i%cols
	x := int(math.RoundToEven(float64(n.X) + gap + float64(c)*(float64(t)+gap)))

	return kit.R(x, n.Y+pad+(r-n.Scroll)*(t+pad), t, t)
}

// GridRowCount is upstream's GridView rows of height.
func GridRowCount(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(n.HeightUnits)
}

// FileBrowserOpts is FileBrowser.
type FileBrowserOpts struct {
	core.Opts
	File     string
	Mode     kit.FBMode // upstream's "open", "save" or "directory"
	Multiple bool
	Filters  []string // "Label\tpattern ..." entries
	Button   string
	OnChange func(directory string)
	OnSubmit func(paths []string)
}

// FileBrowser is Blender's File Browser composite. It fills the rect it
// gets; browsing reads the real file system. OnSubmit gets the chosen
// paths, or an empty slice when cancelled.
func FileBrowser(directory string, o FileBrowserOpts) *kit.Node {
	n := filebrowser.NewFilebrowser().BaseWidget()
	o.Apply(n)
	filebrowser.FBSetMode(n, int(o.Mode))
	if o.Multiple {
		filebrowser.FBSetMultiple(n, true)
	}
	if len(o.Filters) > 0 {
		filebrowser.FBSetFilters(n, o.Filters)
	}
	if o.Button != "" {
		filebrowser.FBSetButton(n, o.Button)
	}
	if directory != "" {
		filebrowser.FBSetDir(n, expandUser(directory))
	}
	if o.File != "" {
		filebrowser.FBSetFile(n, o.File)
	}
	if o.OnChange != nil || o.OnSubmit != nil {
		ch, sub := o.OnChange, o.OnSubmit
		core.On(n, core.Handlers{
			Change: func(n *kit.Node) {
				if ch != nil {
					dir := filebrowser.FBDir(n)
					ch(dir)
				}
			},
			Submit: func(n *kit.Node, a, b float64) {
				if sub == nil {
					return
				}
				paths := []string{}
				if a > 0 {
					paths = FileBrowserResult(n)
				}
				sub(paths)
			},
		})
	}

	return n
}

// expandUser is os.path.expanduser for a leading "~".
func expandUser(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	end := strings.IndexByte(path, '/')
	if end < 0 {
		end = len(path)
	}
	name := path[1:end]
	if name == "" { // "~" or "~/..."
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		if end == len(path) {
			return home
		}

		return filepath.Join(home, path[end+1:])
	}
	// "~user": /etc/passwd, as os.path.expanduser does (no cgo lookup)
	if data, err := os.ReadFile("/etc/passwd"); err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			f := strings.Split(line, ":")
			if len(f) >= 6 && f[0] == name {
				return filepath.Join(f[5], path[end:])
			}
		}
	}

	return path
}

// FileBrowserDirectory is upstream's FileBrowser.directory.
func FileBrowserDirectory(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s := filebrowser.FBDir(n)

	return s
}

// SetFileBrowserDirectory navigates to path; a different folder reports
// a change, as upstream's setter does.
func SetFileBrowserDirectory(n *kit.Node, path string) {
	if n == nil {
		return
	}
	path = expandUser(path)
	if strings.TrimSuffix(path, "/") != strings.TrimSuffix(FileBrowserDirectory(n), "/") {
		filebrowser.FBSetDir(n, path)
	}
}

// FileBrowserFile is upstream's FileBrowser.file.
func FileBrowserFile(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s := filebrowser.FBFile(n)

	return s
}

// SetFileBrowserFile is upstream's FileBrowser.file setter.
func SetFileBrowserFile(n *kit.Node, name string) {
	if n != nil {
		filebrowser.FBSetFile(n, name)
	}
}

// FileBrowserHidden reports whether hidden entries are shown.
func FileBrowserHidden(n *kit.Node) bool {
	return n != nil && filebrowser.FBIsHidden(n)
}

// SetFileBrowserHidden shows or hides hidden entries.
func SetFileBrowserHidden(n *kit.Node, show bool) {
	if n != nil {
		screen.RegionSetHidden(n, show)
	}
}

// FileBrowserState is 0 browsing, 1 chosen, -1 cancelled.
func FileBrowserState(n *kit.Node) filebrowser.FBState {
	if n == nil {
		return filebrowser.FBStateBrowsing
	}

	return filebrowser.FBState(filebrowser.FBStateValue(n))
}

// FileBrowserResult is the chosen paths (empty until chosen).
func FileBrowserResult(n *kit.Node) []string {
	if n == nil {
		return nil
	}
	count := filebrowser.FBResultCount(n)

	out := make([]string, 0, count)
	for i := range count {
		if s, ok := filebrowser.FBResultAt(n, i); ok {
			out = append(out, s)
		}
	}

	return out
}

// FileBrowserExecute presses the execute button (Open / Save / Select
// Folder), as upstream's execute does.
func FileBrowserExecute(n *kit.Node) {
	if n != nil {
		filebrowser.FBExecute(n)
	}
}

// FileBrowserCancel presses Cancel.
func FileBrowserCancel(n *kit.Node) {
	if n != nil {
		filebrowser.FBCancel(n)
	}
}

// FileBrowserRefresh reads the folder again.
func FileBrowserRefresh(n *kit.Node) {
	if n != nil {
		filebrowser.FBRefresh(n)
	}
}
