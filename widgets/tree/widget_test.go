// SPDX-License-Identifier: GPL-3.0-or-later

package tree

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/internal/rowview"
	"github.com/stretchr/testify/require"
)

func listRig(t *testing.T, n *Tree, w, h int) (*rasm.Context, *Tree) {
	t.Helper()
	require.NoError(t, rasm.SetTheme("dark"))
	rasm.SetScale(1)
	rasm.MeasureReset()
	require.NotNil(t, n)
	ctx := rasm.NewContext(n)
	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ctx, n
}

var testRD = rasm.NewRenderer()

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func drawRig(w, h int) {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)
}

func TestTreeIndent(t *testing.T) {
	rasm.SetScale(1)
	rasm.MeasureReset()
	tr := New(nil, Opt{})
	require.NotNil(t, tr)
	require.Equal(t, 8, tr.Rows)
	require.True(t, tr.data.guides)
	require.Equal(t, rasm.Unit(), tr.RowHeight())
	require.Equal(t, rasm.IRound(0.7*float32(rasm.Unit())), treeIndent(tr))

	_, h := rasm.Natural(tr, testRD)
	require.Equal(t, 8*tr.RowHeight()+2*rowview.Pad(), h)

	tr.SetRowHeight(24)
	require.Equal(t, 24, tr.RowHeight())
	_, h = rasm.Natural(tr, testRD)
	require.Equal(t, 8*24+2*rowview.Pad(), h)

	tr.SetIndent(22)
	require.Equal(t, 22, treeIndent(tr))
	require.Equal(t, 22, tr.Indent())

	tr.SetGuides(false)
	require.False(t, tr.data.guides)
	require.False(t, tr.Guides())

	// a non-positive or NaN metric restores the defaults
	tr.SetRowHeight(0)
	require.Equal(t, rasm.Unit(), tr.RowHeight())
	tr.SetIndent(mathNaN())
	require.Equal(t, rasm.IRound(0.7*float32(rasm.Unit())), treeIndent(tr))
}

func mathNaN() float64 {
	var zero float64

	return zero / zero
}

func boolToFloat(v bool) float64 {
	if v {
		return 1
	}

	return 0
}

func TestTreeFlatten(t *testing.T) {
	ctx, tr := listRig(t, New(nil, Opt{}), 220, 180)
	root := Item("Scene", TreeItemOpts{})
	cam := Item("Camera", TreeItemOpts{})
	mesh := Item("Mesh", TreeItemOpts{})
	cube := Item("Cube", TreeItemOpts{})
	root.Add(cam)
	root.Add(mesh)
	mesh.Add(cube)
	TreeSetRoots(tr, []*TreeItem{root})
	ctx.Layout()
	ctx.Hover = &tr.Base

	require.Equal(t, 4, TreeRowCount(tr))
	require.Equal(t, root, TreeRow(tr, 0))
	require.Equal(t, mesh, TreeRow(tr, 2))
	require.Equal(t, cube, TreeRow(tr, 3))
	require.Equal(t, 1, mesh.ChildCount())
	require.Equal(t, cube, mesh.Child(0))
	require.Equal(t, mesh, cube.Parent())
	require.Equal(t, "Mesh", TreeRow(tr, 2).Label())

	// clicking the disclosure of the mesh row collapses it
	ind := treeIndent(tr)
	y := tr.RowY(2) + tr.RowHeight()/2
	x := tr.X + rowview.Pad() + ind + ind/2 // the mesh row sits at depth 1
	tr.Press(&rasm.InputEvent{X: x, Y: y})
	require.False(t, mesh.Expanded)
	require.Equal(t, 3, TreeRowCount(tr))
	require.Equal(t, mesh, TreeRow(tr, 2))

	// Click to select, Right to expand, Left to collapse and Left again to select the parent.
	require.Equal(t, -1, model{tr}.Selected())
	lx := tr.X + rowview.Pad() + 2*ind
	tr.Press(&rasm.InputEvent{X: lx, Y: y})
	require.Equal(t, 2, model{tr}.Selected())
	require.Equal(t, 1, ctx.Key("", "Right", 0))
	require.True(t, mesh.Expanded)
	require.Equal(t, 1, ctx.Key("", "Left", 0))
	require.False(t, mesh.Expanded)
	require.Equal(t, 1, ctx.Key("", "Left", 0))
	require.Equal(t, 0, model{tr}.Selected())
	require.Equal(t, root, TreeSelected(tr))
}

func TestTreeSetRoots(t *testing.T) {
	t.Run("TreeSetRootsReplacedItemsStayReusable", func(t *testing.T) {
		ctx, tr := listRig(t, New(nil, Opt{}), 220, 180)
		a := Item("A", TreeItemOpts{})
		kid := Item("Kid", TreeItemOpts{})
		a.Add(kid)
		b := Item("B", TreeItemOpts{})

		TreeSetRoots(tr, []*TreeItem{a})
		TreeSetRoots(tr, []*TreeItem{b})
		TreeSetRoots(tr, []*TreeItem{a}) // the caller's item survives the swap
		require.Equal(t, "A", a.Label())
		require.Equal(t, 1, a.ChildCount())
		require.Equal(t, a, kid.Parent())
		ctx.Layout()
		require.Equal(t, 2, TreeRowCount(tr))
		require.Equal(t, a, TreeRow(tr, 0))
	})

	t.Run("TreeStripes", func(t *testing.T) {
		tr := New(nil, Opt{})
		TreeSetRoots(tr, []*TreeItem{Item("Scene", TreeItemOpts{}), Item("Cube", TreeItemOpts{})})
		ctx := rasm.NewContext(tr)
		t.Cleanup(ctx.Free)
		require.True(t, ctx.SetTheme("dark"))
		ctx.SetScale(1)
		r := gpu.NewRaster(200, 120)
		_, drawErr := ctx.Render(r, 200, 120, true)
		require.NoError(t, drawErr)

		for i, want := range []uint32{40, 43, 40, 43} {
			require.Equal(t, want, pixel(r, 150, tr.RowY(i)+10)&255)
		}
	})
}

func TestTree_ContextItems(t *testing.T) {
	ctx, tr := listRig(t, New(nil, Opt{}), 220, 180)
	root := Item("Root", TreeItemOpts{})
	kid := Item("Kid", TreeItemOpts{})
	root.Add(kid)
	TreeSetRoots(tr, []*TreeItem{root})
	ctx.Layout()

	var toggles []struct{ a, b float64 }
	tr.On = func(e rasm.Event) {
		if t, ok := e.(rasm.ToggleEvent); ok {
			toggles = append(toggles, struct{ a, b float64 }{float64(t.Column), boolToFloat(t.On)})
		}
	}
	ind := treeIndent(tr)
	openX, openY := tr.X+rowview.Pad()+ind/2, tr.RowY(0)+tr.RowHeight()/2
	tr.Press(&rasm.InputEvent{X: openX, Y: openY})
	require.False(t, root.Expanded)
	require.Equal(t, 1, len(toggles))
	require.InDelta(t, -1, toggles[0].a, 0)
	require.InDelta(t, 0, toggles[0].b, 0)
	tr.Press(&rasm.InputEvent{X: openX, Y: openY})
	require.True(t, root.Expanded)
	require.Equal(t, 2, len(toggles))
	require.InDelta(t, 1, toggles[1].b, 0)

	// the tree's context menu appears only with a selection
	require.Nil(t, tr.ContextItems())
	TreeSelect(tr, root)
	items := tr.ContextItems()
	require.Equal(t, 4, len(items))
	require.Equal(t, "Expand All", items[0].Text)
	require.Equal(t, "Collapse All", items[1].Text)
	require.Equal(t, "-", items[2].Text)
	require.Equal(t, "Rename", items[3].Text)
	require.Equal(t, "F2", items[3].Shortcut)

	// Collapse All of the selected root folds its subtree
	items[1].Fn(items[1].Data)
	require.False(t, root.Expanded)
	items[0].Fn(items[0].Data)
	require.True(t, root.Expanded)
}

func TestTree_Key(t *testing.T) {
	ctx, tr := listRig(t, New(nil, Opt{}), 220, 180)
	root := Item("Root", TreeItemOpts{})
	a := Item("A", TreeItemOpts{})
	b := Item("B", TreeItemOpts{})
	root.Add(a)
	root.Add(b)
	TreeSetRoots(tr, []*TreeItem{root})
	TreeSelect(tr, root)
	ctx.Layout()
	ctx.Motion(100, 20, 0)

	require.Equal(t, 1, ctx.Key("", "Down", 0))
	require.Equal(t, 1, model{tr}.Selected())
	require.Equal(t, 1, ctx.Key("", "Down", 0))
	require.Equal(t, 2, model{tr}.Selected())
	require.Equal(t, 1, ctx.Key("", "Up", 0))
	require.Equal(t, 1, model{tr}.Selected())

	// F2 renames the selected item; the event names its row
	var row float64 = -1
	tr.On = func(e rasm.Event) {
		if r, ok := e.(rasm.RenameEvent); ok {
			row = float64(r.Row)
		}
	}
	require.Equal(t, 1, ctx.Key("", "F2", 0))
	require.NotNil(t, tr.Edit)
	require.Equal(t, "A", tr.Edit.Text)
	ctx.Key("Renamed", "", 0)
	ctx.Key("", "Return", 0)
	require.Nil(t, tr.Edit)
	require.Equal(t, "Renamed", a.Label())
	require.InDelta(t, 1, row, 0)
	require.Equal(t, "Renamed", model{tr}.Text(1))
}

func TestTreeItem_Toggle(t *testing.T) {
	t.Run("FifthColumn", func(t *testing.T) {
		row := Item("Object", TreeItemOpts{})
		ctx, tr := listRig(t, New([]*TreeItem{row}, Opt{
			Columns: []string{"hide", "select", "render", "lock", "custom"},
		}), 260, 200)
		ctx.Layout()
		tr.Press(&rasm.InputEvent{X: treeColX(tr, 4) + rasm.Unit()/2, Y: tr.RowY(0) + tr.RowHeight()/2})
		require.True(t, row.Toggles["custom"])
		require.False(t, row.Toggle(0))
	})

	t.Run("TreeHeadersColumnsAndToggles", func(t *testing.T) {
		ctx, tr := listRig(t, New(nil, Opt{}), 240, 200)
		root := Item("Object", TreeItemOpts{Icon: icons.ObjectData})
		kid := Item("Child", TreeItemOpts{})
		root.Add(kid)
		root.SetValues([]string{"Mesh", "Cube"})
		TreeSetRoots(tr, []*TreeItem{root})
		TreeSelect(tr, root)
		tr.SetHeaders([]string{"Name", "Type", "Data"})
		tr.SetIcons([]*icons.Icon{icons.HideOff, icons.HideOn})
		require.Equal(t, 1, tr.data.ncolumns)
		ctx.Layout()

		// the row label starts past the indent; a values column follows
		rect := TreeRowRect(tr, 0)
		require.Equal(t, tr.X+rowview.Pad(), rect.Xmin)
		require.Equal(t, tr.RowY(0), rect.Ymin)
		require.Equal(t, tr.RowHeight(), rect.H())
		require.Equal(t, rasm.Unit(), tr.HeaderHeight())
		require.Equal(t, tr.RowY(0), tr.Y+tr.Top())

		// the toggle column appears at the right edge and a click flips it
		require.False(t, root.Toggle(0))
		var toggles []struct{ a, b float64 }
		tr.On = func(e rasm.Event) {
			if t, ok := e.(rasm.ToggleEvent); ok {
				toggles = append(toggles, struct{ a, b float64 }{float64(t.Column), boolToFloat(t.On)})
			}
		}
		cx := treeColX(tr, 0)
		y := tr.RowY(0) + tr.RowHeight()/2
		tr.Press(&rasm.InputEvent{X: cx + rasm.Unit()/2, Y: y})
		require.True(t, root.Toggle(0))
		require.Equal(t, 1, len(toggles))
		require.InDelta(t, 0, toggles[0].a, 0)
		require.InDelta(t, 1, toggles[0].b, 0)

		// dragging down the column applies the same value to the row below
		require.Equal(t, 1, tr.data.toggleCol)
		lower := tr.RowY(1) + tr.RowHeight()/2
		tr.Drag(&rasm.InputEvent{X: cx + rasm.Unit()/2, Y: lower})
		require.True(t, kid.Toggle(0))
		tr.Release(&rasm.InputEvent{})
		require.Equal(t, 0, tr.data.toggleCol)
	})

	t.Run("TreeToggleSurvivesColumnBinding", func(t *testing.T) {
		child := Item("child", TreeItemOpts{Toggles: map[string]bool{"lock": true}})
		child.SetToggle(0, true)
		child.SetToggle(1, false)
		root := Item("root", TreeItemOpts{Expanded: new(false)}, child)
		tree := New([]*TreeItem{root}, Opt{Columns: []string{"hide", "lock"}})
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
		other := New(nil, Opt{Columns: []string{"lock", "hide"}})
		TreeSetRoots(other, []*TreeItem{root})
		require.True(t, child.Toggle(0))
		require.False(t, child.Toggle(1))
	})

	t.Run("TreeToggleMirrorsWithoutCallbacks", func(t *testing.T) {
		row := Item("x", TreeItemOpts{})
		col := "unset"
		tree := New([]*TreeItem{row}, Opt{
			Columns: []string{"hide", "lock"},
			OnToggle: func(_ *TreeItem, c string, _ bool) {
				col = c
			},
		})
		ctx := coretest.Bind(column.New(column.Opt{}, tree))
		ctx.Configure(300, 200)
		_, drawErr := ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)
		require.NoError(t, drawErr)

		ctx.Deliver(tree, rasm.NewEvent(tree, rasm.EvToggle, row, 0, 1))
		require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
		SetTreeViewRoots(tree, []*TreeItem{row})
		require.True(t, row.Toggle(0), "the live toggle survives the setter")

		// expand/collapse (a = -1) is not a toggle column
		ctx.Deliver(tree, rasm.NewEvent(tree, rasm.EvToggle, row, -1, 1))
		require.Equal(t, "", col, "expand reports an empty column")
		require.False(t, row.Toggles["lock"], "expand does not flip a toggle column")
	})

	t.Run("TreeToggleOwnsColumns", func(t *testing.T) {
		row := Item("x", TreeItemOpts{})
		columns := []string{"hide", "lock"}
		var col string
		tree := New([]*TreeItem{row}, Opt{
			Columns:  columns,
			OnToggle: func(_ *TreeItem, c string, _ bool) { col = c },
		})
		ctx := coretest.Bind(column.New(column.Opt{}, tree))
		ctx.Configure(300, 200)
		_, drawErr := ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)
		require.NoError(t, drawErr)

		columns[0] = "lock"
		ctx.Deliver(tree, rasm.NewEvent(tree, rasm.EvToggle, row, 0, 1))
		require.Equal(t, "hide", col)
		require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
	})
}

func TestTreeSetRowIcon(t *testing.T) {
	require.NoError(t, rasm.SetTheme("dark"))
	rasm.SetScale(1)
	rasm.MeasureReset()
	drawRig(240, 160)
	tr := New(nil, Opt{})
	itemIcon := icons.ObjectData
	root := Item("Root", TreeItemOpts{Icon: icons.ObjectData})
	kid := Item("Kid", TreeItemOpts{})
	root.Add(kid)
	TreeSetRoots(tr, []*TreeItem{root})
	TreeSelect(tr, root)
	ctx := rasm.NewContext(tr)
	ctx.WinW, ctx.WinH = 240, 160
	ctx.Layout()

	var marks []RowIcon
	TreeSetRowIcon(tr, func(user any, m *RowIcon) {
		marks = append(marks, *m)
	}, nil)
	rasm.DrawTree(tr, testRD)
	require.Len(t, marks, 2)
	require.Equal(t, RowIconDisclosure, marks[0].Part)
	require.Equal(t, icons.DownArrowHlt, marks[0].Icon)
	require.Equal(t, 1, marks[0].Selected)
	require.Equal(t, root, marks[0].Item)
	require.Equal(t, RowIconItem, marks[1].Part)
	require.Equal(t, 1, marks[1].Selected)
	require.Equal(t, itemIcon, marks[1].Item.Icon)
	require.Greater(t, marks[1].CX, marks[0].CX, "the item icon follows the disclosure")
	require.Equal(t, [3]uint8{255, 255, 255}, [3]uint8{marks[1].Color[0], marks[1].Color[1], marks[1].Color[2]})

	treeOpen(tr, root, false, false)
	marks = nil
	rasm.DrawTree(tr, testRD)
	require.Len(t, marks, 2)
	require.Equal(t, icons.RightArrow, marks[0].Icon)

	NodeClearMarks(tr)
	marks = nil
	rasm.DrawTree(tr, testRD)
	require.Empty(t, marks)
}

func TestTree_Guides(t *testing.T) {
	t.Run("TreeDrawTriangleAndGuides", func(t *testing.T) {
		require.NoError(t, rasm.SetTheme("dark"))
		rasm.SetScale(1)
		rasm.MeasureReset()
		drawRig(220, 160)
		tr := New(nil, Opt{})
		root := Item("", TreeItemOpts{})
		kid := Item("", TreeItemOpts{})
		root.Add(kid)
		TreeSetRoots(tr, []*TreeItem{root})
		ctx := rasm.NewContext(tr)
		ctx.WinW, ctx.WinH = 220, 160
		ctx.Layout()
		rasm.DrawTree(tr, testRD)

		ind := treeIndent(tr)
		bandX := tr.X + rowview.Pad()
		parentY := tr.RowY(0)
		childY := tr.RowY(1)
		tri := brightPixels(bandX, ind, parentY, parentY+tr.RowHeight())
		require.Greater(t, tri, 3, "the disclosure triangle paints in the parent row")
		require.Zero(t, brightPixels(bandX, ind, childY+2, childY+tr.RowHeight()-2), "the leaf row has no triangle")
		// the hierarchy guide runs under the parent's indent in the child row
		guide := 0

		for y := childY + 2; y < childY+tr.RowHeight()-2; y++ {
			if pixel(testRD.R, bandX+ind/2, y)&0xFF > 30 {
				guide++
			}
		}
		require.Greater(t, guide, 0, "the guide line draws in the child row")
	})

	t.Run("TreeCollapseHidesGuides", func(t *testing.T) {
		require.NoError(t, rasm.SetTheme("dark"))
		rasm.SetScale(1)
		rasm.MeasureReset()
		drawRig(220, 120)
		tr := New(nil, Opt{})
		root := Item("", TreeItemOpts{})
		kid := Item("", TreeItemOpts{})
		root.Add(kid)
		TreeSetRoots(tr, []*TreeItem{root})
		root.Expanded = false
		ctx := rasm.NewContext(tr)
		ctx.WinW, ctx.WinH = 220, 120
		ctx.Layout()
		rasm.DrawTree(tr, testRD)
		require.Equal(t, 1, TreeRowCount(tr))
		// the collapsed row still draws its right-pointing triangle
		ind := treeIndent(tr)
		y := tr.RowY(0)
		bright := brightPixels(tr.X+rowview.Pad(), ind, y, y+tr.RowHeight())
		require.Greater(t, bright, 3)
	})
}

func TestTree_IconsChanged(t *testing.T) {
	rasm.SetScale(1)
	rasm.MeasureReset()
	tr := New(nil, Opt{})
	_, ok := tr.Widget.(*Tree)
	require.True(t, ok)

	tr.SetIcons([]*icons.Icon{icons.Add, icons.Add, icons.Remove, icons.Remove})
	require.Equal(t, 2, tr.data.ncolumns)
	require.Equal(t, icons.Add, tr.ItemIconAt(0))
	require.Equal(t, icons.Remove, tr.ItemIconAt(2))
}

func TestSetTreeViewRoots(t *testing.T) {
	t.Run("OwnedTreeProperties", func(t *testing.T) {
		tree := New(nil, Opt{})
		require.Equal(t, -1, tree.RenameRow)
		tree.SetSelMode(3)
		require.Equal(t, 3, tree.SelectionMode())
	})

	t.Run("ViewSetters", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)

		tree := New([]*TreeItem{Item("a", TreeItemOpts{})}, Opt{Columns: []string{"hide"}})
		root.Add(tree)
		row := Item("b", TreeItemOpts{Toggles: map[string]bool{"hide": true}})
		SetTreeViewRoots(tree, []*TreeItem{row})
		require.Equal(t, 1, TreeRowCount(tree))
		require.Equal(t, "b", TreeRowAt(tree, 0).Label())
		require.True(t, row.Toggle(0), "columns survive without callbacks")

		_ = ctx
	})

	t.Run("OnKeepsTreeState", func(t *testing.T) {
		row := Item("x", TreeItemOpts{Toggles: map[string]bool{"hide": true}})
		tree := New([]*TreeItem{row}, Opt{Columns: []string{"hide"}})
		rasm.On(tree, rasm.Handlers{Click: func() {}})
		SetTreeViewRoots(tree, []*TreeItem{row})
		require.True(t, row.Toggle(0), "columns survive On")
	})
}

func TestTreeItem_Add(t *testing.T) {
	t.Run("moving a painted root releases its descendants from the old tree", func(t *testing.T) {
		kid := Item("Kid", TreeItemOpts{})
		root := Item("Root", TreeItemOpts{}, kid)
		root.SetExpanded(true)
		old := New([]*TreeItem{root}, Opt{})
		s := coretest.New(old, 220, 180)
		defer s.Close()
		s.Frame()
		require.Same(t, old, kid.tree)
		Item("New", TreeItemOpts{}).Add(root)
		require.Nil(t, kid.tree)
	})
	t.Run("nil is rejected", func(t *testing.T) {
		a := Item("A", TreeItemOpts{})
		require.NotPanics(t, func() { a.Add(nil) })
		require.Equal(t, 0, a.ChildCount())
	})
	t.Run("moves from the old parent", func(t *testing.T) {
		a, b, kid := Item("A", TreeItemOpts{}), Item("B", TreeItemOpts{}), Item("Kid", TreeItemOpts{})
		a.Add(kid)
		b.Add(kid)
		require.Equal(t, 0, a.ChildCount())
		require.Equal(t, 1, b.ChildCount())
		require.Same(t, b, kid.Parent())
	})
	t.Run("same parent twice keeps one entry", func(t *testing.T) {
		a, kid := Item("A", TreeItemOpts{}), Item("Kid", TreeItemOpts{})
		a.Add(kid)
		a.Add(kid)
		require.Equal(t, 1, a.ChildCount())
	})
	t.Run("cycles are rejected", func(t *testing.T) {
		a, b := Item("A", TreeItemOpts{}), Item("B", TreeItemOpts{})
		a.Add(b)
		b.Add(a)
		a.Add(a)
		require.Equal(t, 1, a.ChildCount())
		require.Equal(t, 0, b.ChildCount())
		require.Nil(t, a.Parent())
	})
	t.Run("a tree root becomes a child", func(t *testing.T) {
		ctx, tr := listRig(t, New(nil, Opt{}), 220, 180)
		a, b := Item("A", TreeItemOpts{}), Item("B", TreeItemOpts{})
		TreeSetRoots(tr, []*TreeItem{a, b})
		a.Add(b)
		require.Equal(t, []*TreeItem{a}, TreeRoots(tr))
		require.Same(t, a, b.Parent())
		ctx.Layout()
		require.Equal(t, 2, TreeRowCount(tr))
	})
}

func treeFixture(t *testing.T) (*rasm.Context, *column.Column, *TreeItem, *TreeItem) {
	t.Helper()
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	child := Item("Child", TreeItemOpts{Icon: icons.MeshData})
	top := Item("Top", TreeItemOpts{Data: "payload"},
		child,
		Item("Leaf", TreeItemOpts{Expanded: new(false)}))

	return ctx, root, top, child
}

func TestSelectedTreeItem(t *testing.T) {
	ctx, root, top, child := treeFixture(t)
	var changed *TreeItem
	toggledName := ""
	toggledValue := false
	renamedName := ""
	tv := New([]*TreeItem{top}, Opt{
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
		[]*icons.Icon{icons.HideOff, icons.HideOn, icons.RestrictRenderOff, icons.RestrictRenderOn},
		tv.ItemIcons)
	require.Equal(t, "payload", top.Data)
	require.Equal(t, 2, top.ChildCount())
	require.Equal(t, icons.MeshData, top.Child(0).Icon)
	require.Equal(t, "Child", top.Child(0).Label())
	require.False(t, top.Child(1).Expanded)

	ctx.Deliver(tv, rasm.NewEvent(tv, rasm.EvToggle, top, 0, 1))
	require.Equal(t, "hide", toggledName)
	require.True(t, toggledValue)
	require.True(t, top.Toggles["hide"])

	ctx.Deliver(tv, rasm.NewEvent(tv, rasm.EvRename, nil, 1, 0))
	require.Equal(t, "Child", renamedName)
	require.Same(t, child, TreeRowAt(tv, 1))

	TreeSelect(tv, child)
	ctx.Deliver(tv, rasm.NewEvent(tv, rasm.EvChange, child, 1, 0))
	require.Same(t, child, changed)

	require.Equal(t, 0, SelectTreeItem(tv, top))
	require.Same(t, top, SelectedTreeItem(tv))
	require.Equal(t, -1, SelectTreeItem(nil, top))

	ok := false
	small := New(nil, Opt{Columns: []string{"custom"}, OnChange: func(*TreeItem) { ok = true }})
	require.Equal(t, []*icons.Icon{icons.Checkmark, icons.X}, small.ItemIcons)
	ctx.Deliver(small, rasm.NewEvent(small, rasm.EvChange, nil, 0, 0))
	require.True(t, ok)
}

func TestColName(t *testing.T) {
	require.Equal(t, "", colName([]string{"hide"}, -1), "expand is not a toggle column")
	require.Equal(t, "hide", colName([]string{"hide"}, 0))
	require.Equal(t, "3", colName([]string{"hide"}, 3))
}

func TestTreeItem_Ref(t *testing.T) {
	item := Item("child", TreeItemOpts{})
	payload := []string{"external"}
	item.SetRef(payload)
	root := Item("parent", TreeItemOpts{}, item)
	var toggled *TreeItem
	tree := New([]*TreeItem{root}, Opt{
		Columns:  []string{"hide"},
		OnToggle: func(it *TreeItem, _ string, _ bool) { toggled = it },
	})
	ctx := coretest.Bind(tree)
	var received any
	ctx.Tap = func(event rasm.Event) {
		if e, ok := event.(rasm.ToggleEvent); ok {
			received = e.Item
		}
	}
	treeSetToggle(tree, item, 0, 1)
	require.Same(t, item, toggled)
	require.Equal(t, payload, received)
	require.Equal(t, payload, item.Ref())
}

func TestSelectTreeItem(t *testing.T) {
	row := Item("x", TreeItemOpts{})
	tree := New([]*TreeItem{row}, Opt{})
	coretest.Bind(column.New(column.Opt{}, tree))
	require.Equal(t, 0, SelectTreeItem(tree, row))
	require.Same(t, row, TreeSelected(tree))
	require.Equal(t, -1, SelectTreeItem(tree, nil))
	require.Nil(t, TreeSelected(tree))
}

func init() {
	a11y.Install()
}

func a11yRig() (*rasm.Context, *column.Column) {
	rasm.SetScale(1)
	rasm.MeasureReset()
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func a11yByName(t *testing.T, nodes []rasm.A11yNode, name string) rasm.A11yNode {
	t.Helper()

	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}
	t.Fatalf("no accessibility node named %q", name)

	return rasm.A11yNode{}
}

func a11yByRole(t *testing.T, nodes []rasm.A11yNode, role uint16) rasm.A11yNode {
	t.Helper()

	for _, n := range nodes {
		if n.Role == role {
			return n
		}
	}
	t.Fatalf("no accessibility node with role %d", role)

	return rasm.A11yNode{}
}

func TestItem(t *testing.T) {
	ctx, root := a11yRig()
	tree := New(nil, Opt{})
	tree.X, tree.Y, tree.W = 20, 140, 150
	tree.H = 4*rowview.Pad() + 4*tree.RowHeight()
	r := Item("Scene", TreeItemOpts{})
	cam := Item("Camera", TreeItemOpts{})
	mesh := Item("Mesh", TreeItemOpts{})
	r.Add(cam)
	r.Add(mesh)
	TreeSetRoots(tree, []*TreeItem{r})
	root.Add(tree)

	nodes, _ := a11y.Tree(ctx, "")
	require.Equal(t, uint16(rasm.RoleTree), a11yByRole(t, nodes, uint16(rasm.RoleTree)).Role)
	camItem := a11yByName(t, nodes, "Camera")
	require.Equal(t, uint16(rasm.RoleTreeItem), camItem.Role)
	require.True(t, a11y.Action(ctx, &rasm.A11yRequest{ID: camItem.ID, Action: rasm.A11yClick}))
	require.Equal(t, cam, TreeSelected(tree))
}

func brightPixels(bandX, ind, y0, y1 int) int {
	n := 0

	for y := y0; y < y1; y++ {
		for x := bandX; x < bandX+ind; x++ {
			px := pixel(testRD.R, x, y)
			if px&0xFF > 120 {
				n++
			}
		}
	}

	return n
}
