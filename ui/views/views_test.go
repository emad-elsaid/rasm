// Tests for the data views, the node editor, popovers and the menu
// helpers: property mapping and typed callbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package views

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/ui/core/coretest"

	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"
	"github.com/stretchr/testify/require"
)

func TestListViewMappingAndCallbacks(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	changed, renamed := -1, -1
	name := ""
	lv := ListView([]string{"One", "Two"}, 1, ListViewOpts{
		Rows:     3,
		Icons:    []string{"FILE", "FOLDER"},
		OnChange: func(i int) { changed = i },
		OnRename: func(i int, text string) { renamed, name = i, text },
	})
	root.Add(lv)
	require.Equal(t, "list", lv.Type())
	require.Equal(t, []string{"One", "Two"}, lv.Items.V)
	require.Equal(t, 3, lv.Rows)
	require.Equal(t, []string{"FILE", "FOLDER"}, iconNames(lv))
	require.Equal(t, 1, int(lv.Value))
	require.Zero(t, ListScroll(lv))
	require.False(t, ListEditing(lv))

	lv.SetValue(0)
	require.Equal(t, 0, changed)
	ctx.Deliver(lv, kit.NewEvent(lv, kit.EvRename, nil, 1, 0))
	require.Equal(t, 1, renamed)
	require.Equal(t, "Two", name)

	def := ListView(nil, 0, ListViewOpts{})
	require.Equal(t, 5, def.Rows)
}

func TestListAndGridKeepValue(t *testing.T) {
	// the kit clamps below its minimum (list/grid min is 0), as C does
	require.Equal(t, 0, int(ListView([]string{"a", "b"}, -1, ListViewOpts{}).Value))
	require.Equal(t, 7, int(ListView([]string{"a"}, 7, ListViewOpts{}).Value),
		"the kit clamps on interaction, not in the constructor")
	require.Equal(t, 0, int(GridView([]GridItem{{Label: "a"}}, -1, GridViewOpts{}).Value))
}

func treeFixture(t *testing.T) (*kit.Context, *kit.Node, *TreeItem, *TreeItem) {
	t.Helper()
	root := Column()
	ctx := coretest.Bind(root)
	child := NewTreeItem("Child", TreeItemOpts{Icon: "MESH_DATA"})
	top := NewTreeItem("Top", TreeItemOpts{Data: "payload"},
		child,
		NewTreeItem("Leaf", TreeItemOpts{Expanded: new(false)}))

	return ctx, root, top, child
}

func TestTreeViewMappingAndCallbacks(t *testing.T) {
	ctx, root, top, child := treeFixture(t)
	var changed *TreeItem
	toggledName := ""
	toggledValue := false
	renamedName := ""
	tv := TreeView([]*TreeItem{top}, TreeViewOpts{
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
	require.Equal(t, 3, lists.TreeRowCount(tv))
	require.Nil(t, SelectedTreeItem(tv))
	require.Equal(t,
		[]string{"HIDE_OFF", "HIDE_ON", "RESTRICT_RENDER_OFF", "RESTRICT_RENDER_ON"},
		iconNames(tv))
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

	lists.TreeSelect(tv, child.TreeItem)
	ctx.Deliver(tv, kit.NewEvent(tv, kit.EvChange, child, 1, 0))
	require.Same(t, child, changed)

	require.Equal(t, 0, SelectTreeItem(tv, top))
	require.Same(t, top, SelectedTreeItem(tv))
	require.Equal(t, -1, SelectTreeItem(nil, top))

	ok := false
	small := TreeView(nil, TreeViewOpts{Columns: []string{"custom"}, OnChange: func(*TreeItem) { ok = true }})
	require.Equal(t, []string{"CHECKMARK", "X"}, iconNames(small))
	ctx.Deliver(small, kit.NewEvent(small, kit.EvChange, nil, 0, 0))
	require.True(t, ok)
}

func TestGridViewMappingAndCallbacks(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	changed, activated := -1, -1
	gv := GridView([]GridItem{
		{Label: "mat", Icon: "NODE_MATERIAL"},
		{Label: "red", Color: &Color{1, 0, 0, 1}},
	}, 1, GridViewOpts{
		Tile: 3, Rows: 4,
		OnChange:   func(i int) { changed = i },
		OnActivate: func(i int) { activated = i },
	})
	root.Add(gv)
	require.Equal(t, "gridview", gv.Type())
	require.Equal(t, []string{"mat", "red"}, gv.Items.V)
	require.Equal(t, []string{"NODE_MATERIAL", ""}, iconNames(gv))
	tile := kit.GetPropNum(gv, "tile")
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

func iconNames(n *kit.Node) []string {
	names := make([]string, kit.PropStrsCount(n, "icons"))
	for i := range names {
		names[i], _ = kit.PropStrsAt(n, "icons", i)
	}

	return names
}

func TestFileBrowserMappingAndCallbacks(t *testing.T) {
	dir := t.TempDir()
	root := Column()
	ctx := coretest.Bind(root)
	changedDir := ""
	var submitted []string
	submittedSet := false
	fb := FileBrowser(dir, FileBrowserOpts{
		Mode:     kit.FBModeSave,
		File:     "out.png",
		Multiple: true,
		Filters:  []string{"Images\t*.png *.jpg"},
		OnChange: func(d string) { changedDir = d },
		OnSubmit: func(paths []string) { submitted, submittedSet = paths, true },
	})
	root.Add(fb)
	require.Equal(t, "filebrowser", fb.Type())
	require.Equal(t, dir, strings.TrimSuffix(FileBrowserDirectory(fb), "/"))
	require.Equal(t, "out.png", FileBrowserFile(fb))
	require.Equal(t, kit.FBModeSave, kit.FBMode(filebrowser.FBGetMode(fb)))
	require.Equal(t, 1, kit.Btoi(filebrowser.FBIsMultiple(fb)))
	require.Equal(t, filebrowser.FBStateBrowsing, FileBrowserState(fb))
	require.False(t, FileBrowserHidden(fb))

	ctx.Deliver(fb, kit.NewEvent(fb, kit.EvChange, nil, 0, 0))
	require.Equal(t, dir, strings.TrimSuffix(changedDir, "/"))
	ctx.Deliver(fb, kit.NewEvent(fb, kit.EvSubmit, nil, 0, 0))
	require.True(t, submittedSet)
	require.Empty(t, submitted)

	other := t.TempDir()
	SetFileBrowserDirectory(fb, other)
	require.Equal(t, other, strings.TrimSuffix(FileBrowserDirectory(fb), "/"))
	SetFileBrowserFile(fb, "next.png")
	require.Equal(t, "next.png", FileBrowserFile(fb))
	SetFileBrowserHidden(fb, true)
	require.True(t, FileBrowserHidden(fb))
	FileBrowserRefresh(fb)
	FileBrowserCancel(fb)
	require.Equal(t, filebrowser.FBStateCancelled, FileBrowserState(fb))
	require.Empty(t, FileBrowserResult(fb))

	exp := expandUser("~/renders")
	require.NotEqual(t, "~/renders", exp)
	require.Equal(t, "plain/path", expandUser("plain/path"))
}

func TestColNameNegative(t *testing.T) {
	require.Equal(t, "", colName([]string{"hide"}, -1), "expand is not a toggle column")
	require.Equal(t, "hide", colName([]string{"hide"}, 0))
	require.Equal(t, "3", colName([]string{"hide"}, 3))
}

func TestTreeToggleMirrorsWithoutCallbacks(t *testing.T) {
	row := NewTreeItem("x", TreeItemOpts{})
	col := "unset"
	tree := TreeView([]*TreeItem{row}, TreeViewOpts{
		Columns: []string{"hide", "lock"},
		OnToggle: func(_ *TreeItem, c string, _ bool) {
			col = c
		},
	})
	ctx := coretest.Bind(Column(tree))
	ctx.Configure(300, 200)
	ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)

	ctx.Deliver(tree, kit.NewEvent(tree, kit.EvToggle, row, 0, 1))
	require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
	SetTreeViewRoots(tree, []*TreeItem{row})
	require.Equal(t, 1.0, row.Get("toggle0"), "the live toggle survives the setter")

	// expand/collapse (a = -1) is not a toggle column
	ctx.Deliver(tree, kit.NewEvent(tree, kit.EvToggle, row, -1, 1))
	require.Equal(t, "", col, "expand reports an empty column")
	require.False(t, row.Toggles["lock"], "expand does not flip a toggle column")
}

func TestExpandUserLooksUpPasswd(t *testing.T) {
	if _, err := os.Stat("/etc/passwd"); err != nil {
		t.Skip("no /etc/passwd")
	}
	if got := expandUser("~root/renders"); got == "~root/renders" {
		t.Skip("no root entry")
	} else {
		require.True(t, strings.HasSuffix(got, "/renders"))
		require.NotContains(t, got, "~")
	}
}

func TestSelectTreeItemNilClears(t *testing.T) {
	row := NewTreeItem("x", TreeItemOpts{})
	tree := TreeView([]*TreeItem{row}, TreeViewOpts{})
	coretest.Bind(Column(tree))
	require.Equal(t, 0, SelectTreeItem(tree, row))
	require.Same(t, row.TreeItem, lists.TreeSelected(tree))
	require.Equal(t, -1, SelectTreeItem(tree, nil))
	require.Nil(t, lists.TreeSelected(tree))
}

func TestViewSetters(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)

	tree := TreeView([]*TreeItem{NewTreeItem("a", TreeItemOpts{})}, TreeViewOpts{Columns: []string{"hide"}})
	root.Add(tree)
	row := NewTreeItem("b", TreeItemOpts{Toggles: map[string]bool{"hide": true}})
	SetTreeViewRoots(tree, []*TreeItem{row})
	require.Equal(t, 1, TreeRowCount(tree))
	require.Equal(t, "b", TreeRowAt(tree, 0).Label())
	require.Equal(t, 1.0, row.Get("toggle0"), "columns survive without callbacks")

	grid := GridView([]GridItem{{Label: "x"}}, 0, GridViewOpts{})
	root.Add(grid)
	SetGridViewItems(grid, []GridItem{{Label: "p"}, {Label: "q"}})
	got := GridViewItems(grid)
	require.Len(t, got, 2)
	require.Equal(t, "p", got[0].Label)
	require.Equal(t, "q", got[1].Label)

	_ = ctx
}

func TestOnKeepsTreeState(t *testing.T) {
	row := NewTreeItem("x", TreeItemOpts{Toggles: map[string]bool{"hide": true}})
	tree := TreeView([]*TreeItem{row}, TreeViewOpts{Columns: []string{"hide"}})
	On(tree, Handlers{Click: func() {}})
	SetTreeViewRoots(tree, []*TreeItem{row})
	require.Equal(t, 1.0, row.Get("toggle0"), "columns survive On")
}

func TestTreeToggleOwnsColumns(t *testing.T) {
	row := NewTreeItem("x", TreeItemOpts{})
	columns := []string{"hide", "lock"}
	var col string
	tree := TreeView([]*TreeItem{row}, TreeViewOpts{
		Columns:  columns,
		OnToggle: func(_ *TreeItem, c string, _ bool) { col = c },
	})
	ctx := coretest.Bind(Column(tree))
	ctx.Configure(300, 200)
	ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)

	columns[0] = "lock"
	ctx.Deliver(tree, kit.NewEvent(tree, kit.EvToggle, row, 0, 1))
	require.Equal(t, "hide", col)
	require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
}
