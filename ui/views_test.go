// Tests for the data views, the node editor, popovers and the menu
// helpers: property mapping and typed callbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"os"
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestListViewMappingAndCallbacks(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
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
	require.Equal(t, []string{"FILE", "FOLDER"}, lv.ItemIconsS.V)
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

func TestListAndGridKeepPythonValue(t *testing.T) {
	// the kit clamps below its minimum (list/grid min is 0), as C does
	require.Equal(t, 0, int(ListView([]string{"a", "b"}, -1, ListViewOpts{}).Value))
	require.Equal(t, 7, int(ListView([]string{"a"}, 7, ListViewOpts{}).Value),
		"the kit clamps on interaction, not in the constructor")
	require.Equal(t, 0, int(GridView([]GridItem{{Label: "a"}}, -1, GridViewOpts{}).Value))
}

func treeFixture(t *testing.T) (*kit.Context, *kit.Node, *TreeItem, *TreeItem) {
	t.Helper()
	root := Column(StackOpts{})
	ctx := bind(root)
	child := NewTreeItem("Child", TreeItemOpts{Icon: "MESH_DATA"})
	top := NewTreeItem("Top", TreeItemOpts{Data: "payload"},
		child,
		NewTreeItem("Leaf", TreeItemOpts{Expanded: Ptr(false)}))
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
	require.Equal(t, 3, kit.TreeRowCount(tv))
	require.Nil(t, SelectedTreeItem(tv))
	require.Equal(t,
		[]string{"HIDE_OFF", "HIDE_ON", "RESTRICT_RENDER_OFF", "RESTRICT_RENDER_ON"},
		tv.ItemIconsS.V)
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

	kit.TreeSelect(tv, child.TreeItem)
	ctx.Deliver(tv, kit.NewEvent(tv, kit.EvChange, child, 1, 0))
	require.Same(t, child, changed)

	require.Equal(t, 0, SelectTreeItem(tv, top))
	require.Same(t, top, SelectedTreeItem(tv))
	require.Equal(t, -1, SelectTreeItem(nil, top))

	ok := false
	small := TreeView(nil, TreeViewOpts{Columns: []string{"custom"}, OnChange: func(*TreeItem) { ok = true }})
	require.Equal(t, []string{"CHECKMARK", "X"}, small.ItemIconsS.V)
	ctx.Deliver(small, kit.NewEvent(small, kit.EvChange, nil, 0, 0))
	require.True(t, ok)
}

func TestGridViewMappingAndCallbacks(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
	changed, activated := -1, -1
	gv := GridView([]GridItem{
		{Label: "mat", Icon: "NODE_MATERIAL"},
		{Label: "red", Color: &Color{1, 0, 0, 1}},
	}, 1, GridViewOpts{Tile: 3, Rows: 4,
		OnChange:   func(i int) { changed = i },
		OnActivate: func(i int) { activated = i },
	})
	root.Add(gv)
	require.Equal(t, "gridview", gv.Type())
	require.Equal(t, []string{"mat", "red"}, gv.Items.V)
	require.Equal(t, []string{"NODE_MATERIAL", ""}, gv.ItemIconsS.V)
	require.InDelta(t, 3, gv.Tile, 1e-6)
	require.InDelta(t, 4, gv.HeightUnits, 1e-6)
	require.Equal(t, 1, int(gv.Value))
	require.Equal(t, 4, GridRowCount(gv))

	gv.SetValue(0)
	require.Equal(t, 0, changed)
	ctx.Deliver(gv, kit.NewEvent(gv, kit.EvActivate, nil, 1, 0))
	require.Equal(t, 1, activated)

	ctx.Configure(240, 200)
	r := GridTileRect(gv, 0)
	require.Equal(t, roundTo(3*float64(kit.Unit())), r.W())
	require.Equal(t, r.W(), r.H())
}

func TestFileBrowserMappingAndCallbacks(t *testing.T) {
	dir := t.TempDir()
	root := Column(StackOpts{})
	ctx := bind(root)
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
	require.Equal(t, kit.FBModeSave, kit.FBMode(kit.FBGetMode(fb)))
	require.Equal(t, 1, boolToIntTest(kit.FBIsMultiple(fb)))
	require.Equal(t, kit.FBStateBrowsing, FileBrowserState(fb))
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
	require.Equal(t, kit.FBStateCancelled, FileBrowserState(fb))
	require.Empty(t, FileBrowserResult(fb))

	exp := expandUser("~/renders")
	require.NotEqual(t, "~/renders", exp)
	require.Equal(t, "plain/path", expandUser("plain/path"))
}

func TestPopoverAndColorPicker(t *testing.T) {
	label := Label("inside", LabelOpts{})
	pop := Popover("Open", PopoverOpts{Icon: "FILE"}, label)
	require.Equal(t, "popover", pop.Type())
	require.Equal(t, "Open", pop.Text)
	require.Equal(t, kit.IconsLookup("FILE"), pop.Icon)
	body := PopoverBody(pop)
	require.NotNil(t, body)
	require.Len(t, body.Kids, 1)
	require.Same(t, label, body.Kids[0])
	require.Nil(t, PopoverBody(nil))

	root := Column(StackOpts{})
	ctx := bind(root)
	cp := ColorPicker("Color", Color{0.2, 0.4, 0.6, 1}, ColorPickerOpts{})
	root.Add(cp)
	require.Equal(t, "swatch", cp.Type())
	ctx.Configure(300, 200)
	ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	require.Equal(t, 1, ctx.PopupCount())
	picker := ctx.Popup(0)
	require.Equal(t, "picker", picker.Type())
	for _, part := range []string{"area", "strip", "tabs", "slider0", "alpha", "hex", "dropper"} {
		require.NotNil(t, ColorPickerPart(picker, part), part)
	}
	require.Nil(t, ColorPickerPart(cp, "area"))
}

func TestGraphNodeAndNodeEditor(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
	a := GraphNode("Value", GraphNodeOpts{
		Outputs:  []Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-200, 0},
		Kind:     "input",
	})
	v := 0.5
	b := GraphNode("Math", GraphNodeOpts{
		Inputs:  []Socket{{Name: "Value", Type: "float", Value: &v}},
		Outputs: []Socket{{Name: "Value", Type: "float"}},
		Kind:    "converter",
		Controls: []Control{
			{Kind: "button", Label: "Run"},
			{Kind: "checkbox", Label: "On", Checked: true},
			{Kind: "dropdown", Label: "Mode", Options: []string{"Fast", "Exact"}, Index: 1},
		},
	})
	require.Equal(t, "graphnode", a.Type())
	require.Equal(t, "Value", a.Label)
	require.Equal(t, -200.0, GraphNodeLocation(a)[0])
	require.Equal(t, []string{"o|Value|float"}, a.Items.V)
	require.Equal(t, 1, GraphNodeOutputs(a))
	require.Equal(t, 0, GraphNodeInputs(a))
	require.Equal(t, 1, GraphNodeInputs(b))
	require.Equal(t, 1, GraphNodeOutputs(b))
	require.Equal(t,
		[]string{"o|Value|float", "b|Run", "c|On|1", "d|Mode|1|Fast;Exact", "i|Value|float|0.500"},
		b.Items.V)
	require.Equal(t, 0.5, GraphNodeInputValue(b, 0))
	require.Nil(t, GraphNodeControlValue(b, 0))
	require.Equal(t, true, GraphNodeControlValue(b, 1))
	require.Equal(t, 1, GraphNodeControlValue(b, 2))
	require.False(t, GraphNodeSelected(a))
	SetGraphNodeSelected(a, true)
	require.True(t, GraphNodeSelected(a))
	SetGraphNodeCollapsed(b, true)
	require.True(t, GraphNodeCollapsed(b))

	var what string
	var value any
	On(b, Handlers{ChangeArgs: func(_ *kit.Node, kind, payload float64) {
		switch int(kind) {
		case NodeEventValue:
			what, value = "value", GraphNodeInputValue(b, int(payload))
		case NodeEventControl:
			what, value = "control", NodeValue{Index: int(payload), Value: GraphNodeControlValue(b, int(payload))}
		}
	}})
	ctx.Deliver(b, kit.NewEvent(b, kit.EvChange, nil, NodeEventValue, 0))
	require.Equal(t, "value", what)
	require.Equal(t, 0.5, value)
	ctx.Deliver(b, kit.NewEvent(b, kit.EvChange, nil, NodeEventControl, 2))
	require.Equal(t, "control", what)
	require.Equal(t, NodeValue{Index: 2, Value: 1}, value)

	links := []NodeLink{{From: a, Out: 0, To: b, In: 0}}
	linked := false
	editor := NodeEditor([]*kit.Node{a, b}, NodeEditorOpts{
		Links:   links,
		OnLinks: func(l []NodeLink) { linked = len(l) == 1 },
	})
	root.Add(editor)
	require.Equal(t, "nodeeditor", editor.Type())
	require.Len(t, editor.Kids, 2)
	got := NodeEditorLinks(editor)
	require.Len(t, got, 1)
	require.Same(t, a, got[0].From)
	require.Same(t, b, got[0].To)
	require.Equal(t, 0, got[0].Out)
	require.Equal(t, 0, got[0].In)

	ctx.Deliver(editor, kit.NewEvent(editor, kit.EvChange, nil, NodeEventLinks, 1))
	require.True(t, linked)

	SetGraphNodeSelected(a, true)
	ctx.Deliver(editor, kit.NewEvent(editor, kit.EvChange, nil, NodeEventDelete, 0))
	require.Len(t, editor.Kids, 1)
	require.Same(t, b, editor.Kids[0])
	require.Empty(t, NodeEditorLinks(editor), "a deleted node takes its links with it")

	SetNodeEditorLinks(editor, nil)
	require.Empty(t, NodeEditorLinks(editor))
	require.Len(t, NodeEditorNodes(editor), 1)
	NodeEditorAddNode(editor, a)
	require.Len(t, NodeEditorNodes(editor), 2)
	NodeEditorRemoveNode(editor, b)
	require.Equal(t, []*kit.Node{a}, NodeEditorNodes(editor))
	NodeEditorRemoveNode(editor, nil)
	require.Equal(t, 1.0, NodeEditorZoom(editor))
	SetNodeEditorZoom(editor, 2)
	require.InDelta(t, 2, NodeEditorZoom(editor), 1e-6)
	NodeEditorViewAll(editor)
}

func TestMenuShowAndPieMenuShow(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
	ctx.Configure(320, 240)
	var picked string
	menu := MenuShow(ctx, root, []MenuItem{
		{Text: "New"},
		MenuSeparator(),
		{Text: "Quit", OnClick: func() { picked = "quit" }},
	}, MenuOpts{At: &[2]int{10, 10}, OnPick: func(text string) { picked = text }})
	require.NotNil(t, menu)
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, "menu", menu.Type())
	require.Equal(t, "New", kit.MenuRowText(menu, 0))
	require.Equal(t, "-", kit.MenuRowText(menu, 1))

	// lay the popup out before clicking its first row
	r := ctx.Render(gpu.NewRaster(320, 240), 320, 240, true)
	_ = r
	row := kit.MenuRowRect(menu, 0)
	ctx.Press(row.Xmin+4, row.Ymin+row.H()/2, 0)
	ctx.Release(row.Xmin+4, row.Ymin+row.H()/2, 0)
	require.Equal(t, "New", picked)
	require.Equal(t, 0, ctx.PopupCount())

	pie := PieMenuShow(ctx, []MenuItem{{Text: "North"}, {Text: "South"}}, "Mode", 50, 40)
	require.NotNil(t, pie)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
}

func TestViewSettersAndNodeEditorEdit(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)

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

	a := GraphNode("N", GraphNodeOpts{})
	b := GraphNode("N", GraphNodeOpts{})
	editor := NodeEditor([]*kit.Node{a, b}, NodeEditorOpts{
		Links: []NodeLink{{From: a, Out: 0, To: b, In: 0}},
	})
	root.Add(editor)
	c := GraphNode("N", GraphNodeOpts{})
	NodeEditorInsert(editor, 1, c)
	require.Equal(t, []*kit.Node{a, c, b}, NodeEditorNodes(editor))
	require.Len(t, NodeEditorLinks(editor), 1, "the link survives the insert")
	d := GraphNode("N", GraphNodeOpts{})
	require.True(t, NodeEditorReplace(editor, c, d))
	require.Equal(t, []*kit.Node{a, d, b}, NodeEditorNodes(editor))
	require.Len(t, NodeEditorLinks(editor), 1)
	NodeEditorClear(editor)
	require.Empty(t, NodeEditorNodes(editor))
	require.Empty(t, NodeEditorLinks(editor))
	_ = ctx
}

func TestColNameNegative(t *testing.T) {
	require.Equal(t, "", colName([]string{"hide"}, -1), "expand is not a toggle column")
	require.Equal(t, "hide", colName([]string{"hide"}, 0))
	require.Equal(t, "3", colName([]string{"hide"}, 3))
}

func TestTreeToggleMirrorsWithoutCallbacks(t *testing.T) {
	row := NewTreeItem("x", TreeItemOpts{})
	var col = "unset"
	tree := TreeView([]*TreeItem{row}, TreeViewOpts{
		Columns: []string{"hide", "lock"},
		OnToggle: func(_ *TreeItem, c string, _ bool) {
			col = c
		},
	})
	ctx := bind(Column(StackOpts{}, tree))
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

func TestNodeEditorReplaceWithNewBeforeOld(t *testing.T) {
	a := GraphNode("A", GraphNodeOpts{})
	b := GraphNode("B", GraphNodeOpts{})
	c := GraphNode("C", GraphNodeOpts{})
	editor := NodeEditor([]*kit.Node{a}, NodeEditorOpts{})
	NodeEditorAddNode(editor, b)
	NodeEditorAddNode(editor, c) // [a b c]
	require.True(t, NodeEditorReplace(editor, c, b))
	require.Equal(t, []*kit.Node{a, b}, NodeEditorNodes(editor),
		"replacing with an earlier child keeps its slot")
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

func TestNodeEditorReplaceNewBeforeOld(t *testing.T) {
	a := GraphNode("A", GraphNodeOpts{})
	b := GraphNode("B", GraphNodeOpts{})
	c := GraphNode("C", GraphNodeOpts{})
	d := GraphNode("D", GraphNodeOpts{})
	editor := NodeEditor([]*kit.Node{a, b, c, d}, NodeEditorOpts{})
	require.True(t, NodeEditorReplace(editor, b, a))
	require.Equal(t, []*kit.Node{a, c, d}, NodeEditorNodes(editor),
		"new leaves its old place before the slot is counted")
}

func TestSelectTreeItemNilClears(t *testing.T) {
	row := NewTreeItem("x", TreeItemOpts{})
	tree := TreeView([]*TreeItem{row}, TreeViewOpts{})
	bind(Column(StackOpts{}, tree))
	require.Equal(t, 0, SelectTreeItem(tree, row))
	require.Same(t, row.TreeItem, kit.TreeSelected(tree))
	require.Equal(t, -1, SelectTreeItem(tree, nil))
	require.Nil(t, kit.TreeSelected(tree))
}

func boolToIntTest(v bool) int {
	if v {
		return 1
	}
	return 0
}
