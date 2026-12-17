// SPDX-License-Identifier: GPL-3.0-or-later
package lists

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/coretest"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/stretchr/testify/require"
)

func TestListViewMappingAndCallbacks(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	changed, renamed := -1, -1
	name := ""
	lv := NewListView([]string{"One", "Two"}, 1, ListViewOpts{
		Rows:     3,
		Icons:    []string{"FILE", "FOLDER"},
		OnChange: func(i int) { changed = i },
		OnRename: func(i int, text string) { renamed, name = i, text },
	})
	root.Add(lv)
	require.Equal(t, "list", lv.Type())
	require.Equal(t, []string{"One", "Two"}, lv.Items)
	require.Equal(t, 3, lv.Rows)
	require.Equal(t, []string{"FILE", "FOLDER"}, lv.ItemIconsS)
	require.Equal(t, 1, int(lv.Value))
	require.Zero(t, ListScroll(lv))
	require.False(t, ListEditing(lv))

	lv.SetValue(0)
	require.Equal(t, 0, changed)
	ctx.Deliver(lv, kit.NewEvent(lv, kit.EvRename, nil, 1, 0))
	require.Equal(t, 1, renamed)
	require.Equal(t, "Two", name)

	def := NewListView(nil, 0, ListViewOpts{})
	require.Equal(t, 5, def.Rows)
}

func TestListAndGridKeepValue(t *testing.T) {
	// the kit clamps below its minimum (list/grid min is 0), as C does
	require.Equal(t, 0, int(NewListView([]string{"a", "b"}, -1, ListViewOpts{}).Value))
	require.Equal(t, 7, int(NewListView([]string{"a"}, 7, ListViewOpts{}).Value),
		"the kit clamps on interaction, not in the constructor")
	require.Equal(t, 0, int(NewGridView([]GridItem{{Label: "a"}}, -1, GridViewOpts{}).Value))
}

func treeFixture(t *testing.T) (*kit.Context, *kit.Column, *TreeItem, *TreeItem) {
	t.Helper()
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	child := NewTreeItemWith("Child", TreeItemOpts{Icon: "MESH_DATA"})
	top := NewTreeItemWith("Top", TreeItemOpts{Data: "payload"},
		child,
		NewTreeItemWith("Leaf", TreeItemOpts{Expanded: new(false)}))

	return ctx, root, top, child
}

func TestTreeViewMappingAndCallbacks(t *testing.T) {
	ctx, root, top, child := treeFixture(t)
	var changed *TreeItem
	toggledName := ""
	toggledValue := false
	renamedName := ""
	tv := NewTreeView([]*TreeItem{top}, TreeViewOpts{
		Rows:     6,
		Columns:  []string{"hide", "render"},
		OnChange: func(it *TreeItem) { changed = it },
		OnToggle: func(it *TreeItem, column string, value bool) {
			require.Same(t, top, it)
			toggledName, toggledValue = column, value
		},
		OnRename: func(it *TreeItem, name string) {
			require.NotNil(t, it)
			renamedName = name
		},
	})
	root.Add(tv)
	require.Equal(t, "tree", tv.Type())
	require.Equal(t, 6, tv.Rows)
	require.Equal(t, 3, TreeRowCount(tv))
	require.Nil(t, SelectedTreeItem(tv))
	require.Equal(t,
		[]string{"HIDE_OFF", "HIDE_ON", "RESTRICT_RENDER_OFF", "RESTRICT_RENDER_ON"},
		tv.ItemIconsS)
	require.Equal(t, "payload", top.Data)
	require.Equal(t, 2, top.ChildCount())
	require.Equal(t, kit.IconsLookup("MESH_DATA"), top.Child(0).Icon)
	require.Equal(t, "Child", top.Child(0).Label())
	require.False(t, top.Child(1).Expanded)

	ctx.Deliver(tv, kit.NewEvent(tv, kit.EvToggle, top, 0, 1))
	require.Equal(t, "hide", toggledName)
	require.True(t, toggledValue)
	require.True(t, top.Toggles["hide"])

	ctx.Deliver(tv, kit.NewEvent(tv, kit.EvRename, nil, 1, 0))
	require.Equal(t, "Child", renamedName)
	require.Same(t, child, TreeRowAt(tv, 1))

	TreeSelect(tv, child)
	ctx.Deliver(tv, kit.NewEvent(tv, kit.EvChange, child, 1, 0))
	require.Same(t, child, changed)

	require.Equal(t, 0, SelectTreeItem(tv, top))
	require.Same(t, top, SelectedTreeItem(tv))
	require.Equal(t, -1, SelectTreeItem(nil, top))

	ok := false
	small := NewTreeView(nil, TreeViewOpts{Columns: []string{"custom"}, OnChange: func(*TreeItem) { ok = true }})
	require.Equal(t, []string{"CHECKMARK", "X"}, small.ItemIconsS)
	ctx.Deliver(small, kit.NewEvent(small, kit.EvChange, nil, 0, 0))
	require.True(t, ok)
}

func TestGridViewMappingAndCallbacks(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	changed, activated := -1, -1
	gv := NewGridView([]GridItem{
		{Label: "mat", Icon: "NODE_MATERIAL"},
		{Label: "red", Color: &kit.Color{1, 0, 0, 1}},
	}, 1, GridViewOpts{
		Tile: 3, Rows: 4,
		OnChange:   func(i int) { changed = i },
		OnActivate: func(i int) { activated = i },
	})
	root.Add(gv)
	require.Equal(t, "gridview", gv.Type())
	require.Equal(t, []string{"mat", "red"}, gv.Items)
	require.Equal(t, []string{"NODE_MATERIAL", ""}, gv.ItemIconsS)
	tile := gv.Tile
	require.InDelta(t, 3, tile, 1e-6)
	require.InDelta(t, 4, gv.HeightUnits, 1e-6)
	require.Equal(t, 1, int(gv.Value))
	require.Equal(t, 4, GridRowCount(gv))

	gv.SetValue(0)
	require.Equal(t, 0, changed)
	ctx.Deliver(gv, kit.NewEvent(gv, kit.EvActivate, nil, 1, 0))
	require.Equal(t, 1, activated)

	ctx.Configure(240, 200)
	r := GridTileRect(gv, 0)
	require.Equal(t, int(math.RoundToEven(3*float64(kit.Unit()))), r.W())
	require.Equal(t, r.W(), r.H())
}

func TestGridTileRectUsesContextScale(t *testing.T) {
	grid := NewGridView([]GridItem{{Label: "first"}, {Label: "second"}}, 0, GridViewOpts{Tile: 2})
	ctx := kit.NewContext(grid)
	t.Cleanup(ctx.Free)
	ctx.SetScale(2)
	ctx.Configure(300, 200)
	ctx.Layout()

	r := GridTileRect(grid, 1)
	require.Equal(t, 2*ctx.RD.Unit(), r.W())
	grid.Press(&kit.InputEvent{X: r.Xmax - 1, Y: r.Ymax - 1})
	require.Equal(t, 1, int(grid.Value))
}

func TestTreeToggleSurvivesColumnBinding(t *testing.T) {
	child := NewTreeItemWith("child", TreeItemOpts{Toggles: map[string]bool{"lock": true}})
	child.SetToggle(0, true)
	child.SetToggle(1, false)
	root := NewTreeItemWith("root", TreeItemOpts{Expanded: new(false)}, child)
	tree := NewTreeView([]*TreeItem{root}, TreeViewOpts{Columns: []string{"hide", "lock"}})
	require.True(t, child.Toggle(0))
	require.False(t, child.Toggle(1))
	require.True(t, child.Toggles["hide"])
	require.False(t, child.Toggles["lock"])

	child.SetToggle(0, false)
	child.Toggles["lock"] = true
	require.False(t, child.Toggles["hide"])
	require.True(t, child.Toggle(1))
	SetTreeViewRoots(tree, []*TreeItem{root})
	require.False(t, child.Toggle(0))
	require.True(t, child.Toggle(1))

	TreeSetRoots(tree, nil)
	other := NewTreeView(nil, TreeViewOpts{Columns: []string{"lock", "hide"}})
	TreeSetRoots(other, []*TreeItem{root})
	require.True(t, child.Toggle(0))
	require.False(t, child.Toggle(1))
}

func TestColNameNegative(t *testing.T) {
	require.Equal(t, "", colName([]string{"hide"}, -1), "expand is not a toggle column")
	require.Equal(t, "hide", colName([]string{"hide"}, 0))
	require.Equal(t, "3", colName([]string{"hide"}, 3))
}

func TestTreeTogglePreservesExternalReference(t *testing.T) {
	item := NewTreeItemWith("child", TreeItemOpts{})
	payload := []string{"external"}
	item.SetRef(payload)
	root := NewTreeItemWith("parent", TreeItemOpts{}, item)
	var toggled *TreeItem
	tree := NewTreeView([]*TreeItem{root}, TreeViewOpts{
		Columns:  []string{"hide"},
		OnToggle: func(it *TreeItem, _ string, _ bool) { toggled = it },
	})
	ctx := coretest.Bind(tree)
	var received any
	ctx.Tap = func(event kit.Event) {
		if e, ok := event.(kit.ToggleEvent); ok {
			received = e.Item
		}
	}
	treeSetToggle(tree, item, 0, 1)
	require.Same(t, item, toggled)
	require.Equal(t, payload, received)
	require.Equal(t, payload, item.Ref())
}

func TestTreeToggleMirrorsWithoutCallbacks(t *testing.T) {
	row := NewTreeItemWith("x", TreeItemOpts{})
	col := "unset"
	tree := NewTreeView([]*TreeItem{row}, TreeViewOpts{
		Columns: []string{"hide", "lock"},
		OnToggle: func(_ *TreeItem, c string, _ bool) {
			col = c
		},
	})
	ctx := coretest.Bind(kit.NewColumn(tree))
	ctx.Configure(300, 200)
	ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)

	ctx.Deliver(tree, kit.NewEvent(tree, kit.EvToggle, row, 0, 1))
	require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
	SetTreeViewRoots(tree, []*TreeItem{row})
	require.True(t, row.Toggle(0), "the live toggle survives the setter")

	// expand/collapse (a = -1) is not a toggle column
	ctx.Deliver(tree, kit.NewEvent(tree, kit.EvToggle, row, -1, 1))
	require.Equal(t, "", col, "expand reports an empty column")
	require.False(t, row.Toggles["lock"], "expand does not flip a toggle column")
}

func TestSelectTreeItemNilClears(t *testing.T) {
	row := NewTreeItemWith("x", TreeItemOpts{})
	tree := NewTreeView([]*TreeItem{row}, TreeViewOpts{})
	coretest.Bind(kit.NewColumn(tree))
	require.Equal(t, 0, SelectTreeItem(tree, row))
	require.Same(t, row, TreeSelected(tree))
	require.Equal(t, -1, SelectTreeItem(tree, nil))
	require.Nil(t, TreeSelected(tree))
}

func TestViewSetters(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)

	tree := NewTreeView([]*TreeItem{NewTreeItemWith("a", TreeItemOpts{})}, TreeViewOpts{Columns: []string{"hide"}})
	root.Add(tree)
	row := NewTreeItemWith("b", TreeItemOpts{Toggles: map[string]bool{"hide": true}})
	SetTreeViewRoots(tree, []*TreeItem{row})
	require.Equal(t, 1, TreeRowCount(tree))
	require.Equal(t, "b", TreeRowAt(tree, 0).Label())
	require.True(t, row.Toggle(0), "columns survive without callbacks")

	grid := NewGridView([]GridItem{{Label: "x"}}, 0, GridViewOpts{})
	root.Add(grid)
	SetGridViewItems(grid, []GridItem{{Label: "p"}, {Label: "q"}})
	got := GridViewItems(grid)
	require.Len(t, got, 2)
	require.Equal(t, "p", got[0].Label)
	require.Equal(t, "q", got[1].Label)

	_ = ctx
}

func TestOnKeepsTreeState(t *testing.T) {
	row := NewTreeItemWith("x", TreeItemOpts{Toggles: map[string]bool{"hide": true}})
	tree := NewTreeView([]*TreeItem{row}, TreeViewOpts{Columns: []string{"hide"}})
	kit.On(tree, kit.Handlers{Click: func() {}})
	SetTreeViewRoots(tree, []*TreeItem{row})
	require.True(t, row.Toggle(0), "columns survive On")
}

func TestTreeToggleOwnsColumns(t *testing.T) {
	row := NewTreeItemWith("x", TreeItemOpts{})
	columns := []string{"hide", "lock"}
	var col string
	tree := NewTreeView([]*TreeItem{row}, TreeViewOpts{
		Columns:  columns,
		OnToggle: func(_ *TreeItem, c string, _ bool) { col = c },
	})
	ctx := coretest.Bind(kit.NewColumn(tree))
	ctx.Configure(300, 200)
	ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)

	columns[0] = "lock"
	ctx.Deliver(tree, kit.NewEvent(tree, kit.EvToggle, row, 0, 1))
	require.Equal(t, "hide", col)
	require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
}
