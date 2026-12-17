// Tests for the list, tree and grid view ports: measure, selection,
// keyboard navigation, expand/collapse, hover, scrolling, renaming,
// multi-selection, toggle columns, host row marks and drawn pixels.
// SPDX-License-Identifier: GPL-3.0-or-later
package lists

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func listRig(t *testing.T, class string, items []string, w, h int) (*kit.Context, *kit.Node) {
	t.Helper()
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	kit.MeasureReset()
	n := newByName(class)
	require.NotNil(t, n)
	n.Items.V = append([]string(nil), items...)
	ctx := kit.NewContext(n)
	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ctx, n
}

func TestListMeasureRowsAndHeaders(t *testing.T) {
	kit.SetScale(1)
	kit.MeasureReset()
	l := NewList().BaseWidget()
	require.NotNil(t, l)
	w, h := kit.Natural(l, testRD)
	require.Equal(t, 8*kit.Unit(), w)
	require.Equal(t, 5*rvRowH(l)+2*rvPad(), h)

	require.True(t, kit.SetPropNum(l, "rows", 3))
	_, h = kit.Natural(l, testRD)
	require.Equal(t, 3*rvRowH(l)+2*rvPad(), h)

	require.True(t, kit.SetPropStrs(l, "headers", []string{"Name", "Kind"}))
	_, h = kit.Natural(l, testRD)
	require.Equal(t, 3*rvRowH(l)+2*rvPad()+kit.Unit(), h)
	require.Equal(t, kit.Unit(), rvHeaderH(l))
}

func TestTreeMeasureAndMetrics(t *testing.T) {
	kit.SetScale(1)
	kit.MeasureReset()
	tr := NewTree().BaseWidget()
	require.NotNil(t, tr)
	require.Equal(t, 8, tr.Rows)
	require.True(t, treeOf(tr).guides)
	require.Equal(t, kit.Unit(), rvRowH(tr))
	require.Equal(t, kit.IRound(0.7*float32(kit.Unit())), treeIndent(tr))

	_, h := kit.Natural(tr, testRD)
	require.Equal(t, 8*rvRowH(tr)+2*rvPad(), h)

	require.True(t, kit.SetPropNum(tr, "row_h", 24))
	require.Equal(t, 24, rvRowH(tr))
	_, h = kit.Natural(tr, testRD)
	require.Equal(t, 8*24+2*rvPad(), h)

	require.True(t, kit.SetPropNum(tr, "indent", 22))
	require.Equal(t, 22, treeIndent(tr))
	require.InDelta(t, 22, kit.GetPropNum(tr, "indent"), 0)

	require.True(t, kit.SetPropNum(tr, "guides", 0))
	require.False(t, treeOf(tr).guides)
	require.InDelta(t, 0, kit.GetPropNum(tr, "guides"), 0)

	// a non-positive or NaN metric restores the defaults
	kit.SetPropNum(tr, "row_h", 0)
	require.Equal(t, kit.Unit(), rvRowH(tr))
	kit.SetPropNum(tr, "indent", mathNaN())
	require.Equal(t, kit.IRound(0.7*float32(kit.Unit())), treeIndent(tr))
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

func TestListSelectionKeyboardAndWheel(t *testing.T) {
	ctx, l := listRig(t, "list", []string{
		"Alpha", "Beta", "Gamma", "Delta", "Epsilon",
		"Zeta", "Eta", "Theta", "Iota", "Kappa",
	}, 200, 140)
	require.Equal(t, 10, l.Widget.(*List).count())

	var changes []float64
	l.On = func(e kit.Event) {
		if c, ok := e.(kit.ChangeEvent); ok {
			changes = append(changes, c.A)
		}
	}

	// the pointer over the list makes it the key target
	ctx.Motion(100, 20, 0)
	require.Equal(t, 0, l.Hot)

	require.Equal(t, 1, ctx.Key("", "Down", 0))
	require.InDelta(t, 1, l.Value, 0)
	require.Equal(t, 1, ctx.Key("", "Down", 0))
	require.InDelta(t, 2, l.Value, 0)
	require.Equal(t, 1, ctx.Key("", "Up", 0))
	require.InDelta(t, 1, l.Value, 0)
	require.Equal(t, 1, ctx.Key("", "End", 0))
	require.InDelta(t, 9, l.Value, 0)
	require.Equal(t, 1, ctx.Key("", "Home", 0))
	require.InDelta(t, 0, l.Value, 0)
	require.Equal(t, []float64{1, 2, 1, 9, 0}, changes)

	// a click selects the row under the pointer
	row := kit.R(l.X+rvPad(), rvRowY(l, 3), l.W-2*rvPad(), rvRowH(l))
	ctx.Press(row.Xmin+30, row.Ymin+row.H()/2, 0)
	ctx.Release(row.Xmin+30, row.Ymin+row.H()/2, 0)
	require.InDelta(t, 3, l.Value, 0)

	// wheel scrolls without moving the selection; kit.Ctrl+wheel steps it
	require.Equal(t, 1, ctx.Wheel(100, 60, -1, 0))
	require.Equal(t, 1, l.Scroll)
	require.InDelta(t, 3, l.Value, 0)
	require.Equal(t, 1, ctx.Wheel(100, 60, 1, 0))
	require.Equal(t, 0, l.Scroll)
	l.Scroll = 0
	require.Equal(t, 1, ctx.Wheel(100, 60, 1, kit.Ctrl))
	require.InDelta(t, 2, l.Value, 0)
}

func TestListScrollViewFractions(t *testing.T) {
	_, l := listRig(t, "list", []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}, 200, 140)
	vis := rvVisible(l)
	require.Equal(t, 6, vis)

	require.True(t, kit.SetPropNum(l, "yview", 0.5))
	require.Equal(t, 6, l.Scroll)
	first, last := kit.ViewFractions(l, 0)
	require.InDelta(t, 0.5, first, 0.01)
	require.InDelta(t, 1.0, last, 0.01)
	require.InDelta(t, 12, kit.GetPropNum(l, "ytotal"), 0)
	require.InDelta(t, float64(vis), kit.GetPropNum(l, "yvisible"), 0)

	require.True(t, kit.SetPropNum(l, "yscroll", -3))
	require.Equal(t, 3, l.Scroll)
	require.True(t, kit.SetPropNum(l, "yview", 1)) // clamps to total-visible
	require.Equal(t, 6, l.Scroll)
}

func TestListMultiSelectionAndMarks(t *testing.T) {
	ctx, l := listRig(t, "list", []string{"a", "b", "c", "d", "e"}, 200, 140)
	require.True(t, kit.SetPropNum(l, "selmode", 1))

	ctx.Motion(100, 20, 0)
	row1 := kit.R(l.X+rvPad(), rvRowY(l, 1), l.W-2*rvPad(), rvRowH(l))
	row3 := kit.R(l.X+rvPad(), rvRowY(l, 3), l.W-2*rvPad(), rvRowH(l))
	click := func(r kit.Rect) {
		l.Widget.(*List).Press(&kit.InputEvent{X: r.Xmin + 30, Y: r.Ymin + r.H()/2})
	}
	click(row1)
	require.InDelta(t, 1, kit.GetPropNum(l, "mark1"), 0)
	click(row3)
	require.InDelta(t, 1, kit.GetPropNum(l, "mark3"), 0)
	require.InDelta(t, 1, kit.GetPropNum(l, "mark1"), 0) // multiple: the first stays
	// a second click toggles the mark off
	click(row3)
	require.InDelta(t, 0, kit.GetPropNum(l, "mark3"), 0)

	// the mark properties
	require.True(t, kit.SetPropNum(l, "mark4", 1))
	require.InDelta(t, 1, kit.GetPropNum(l, "mark4"), 0)
	require.True(t, kit.SetPropNum(l, "clearmarks", 0))
	require.InDelta(t, 0, kit.GetPropNum(l, "mark1"), 0)
	require.InDelta(t, 0, kit.GetPropNum(l, "mark4"), 0)
}

func TestListRenameAndText(t *testing.T) {
	ctx, l := listRig(t, "list", []string{"Alpha", "Beta"}, 200, 100)
	var renamed []float64
	l.On = func(e kit.Event) {
		if r, ok := e.(kit.RenameEvent); ok {
			renamed = append(renamed, float64(r.Row))
		}
	}
	ctx.Motion(100, 20, 0)
	require.Equal(t, 1, ctx.Key("", "F2", 0))
	require.NotNil(t, l.Edit)
	require.Equal(t, "Alpha", l.Edit.Text)
	ctx.Key("Renamed", "", 0)
	ctx.Key("", "Return", 0)
	require.Nil(t, l.Edit)
	require.Equal(t, "Renamed", l.Items.V[0])
	require.Equal(t, []float64{0}, renamed)

	s, ok := kit.GetPropStr(l, "value") // value is the row index, to_text reads the label
	require.True(t, ok)
	require.Equal(t, "", s)
	text, ok := l.Widget.(*List).ToText()
	require.True(t, ok)
	require.Equal(t, "Renamed", text)
}

func TestTreeFlattenExpandCollapse(t *testing.T) {
	ctx, tr := listRig(t, "tree", nil, 220, 180)
	root := NewTreeItem("Scene", 0)
	cam := NewTreeItem("Camera", 0)
	mesh := NewTreeItem("Mesh", 0)
	cube := NewTreeItem("Cube", 0)
	root.Add(cam)
	root.Add(mesh)
	mesh.Add(cube)
	TreeSetRoots(tr, []*TreeItem{root})
	ctx.Layout()
	ctx.Hover = tr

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
	y := rvRowY(tr, 2) + rvRowH(tr)/2
	x := tr.X + rvPad() + ind + ind/2 // the mesh row sits at depth 1
	tr.Widget.(*Tree).Press(&kit.InputEvent{X: x, Y: y})
	require.False(t, mesh.Expanded)
	require.Equal(t, 3, TreeRowCount(tr))
	require.Equal(t, mesh, TreeRow(tr, 2))

	// a label click selects; Right expands, Left collapses, Left again
	// walks to the parent
	require.Equal(t, -1, tr.Widget.(*Tree).selected())
	lx := tr.X + rvPad() + 2*ind
	tr.Widget.(*Tree).Press(&kit.InputEvent{X: lx, Y: y})
	require.Equal(t, 2, tr.Widget.(*Tree).selected())
	require.Equal(t, 1, ctx.Key("", "Right", 0))
	require.True(t, mesh.Expanded)
	require.Equal(t, 1, ctx.Key("", "Left", 0))
	require.False(t, mesh.Expanded)
	require.Equal(t, 1, ctx.Key("", "Left", 0))
	require.Equal(t, 0, tr.Widget.(*Tree).selected())
	require.Equal(t, root, TreeSelected(tr))
}

func TestTreeSetRootsReplacedItemsStayReusable(t *testing.T) {
	ctx, tr := listRig(t, "tree", nil, 220, 180)
	a := NewTreeItem("A", 0)
	kid := NewTreeItem("Kid", 0)
	a.Add(kid)
	b := NewTreeItem("B", 0)

	TreeSetRoots(tr, []*TreeItem{a})
	TreeSetRoots(tr, []*TreeItem{b})
	TreeSetRoots(tr, []*TreeItem{a}) // the caller's item survives the swap
	require.Equal(t, "A", a.Label())
	require.Equal(t, 1, a.ChildCount())
	require.Equal(t, a, kid.Parent())
	ctx.Layout()
	require.Equal(t, 2, TreeRowCount(tr))
	require.Equal(t, a, TreeRow(tr, 0))
}

func TestListMarkBeyondRowsGrowsBounded(t *testing.T) {
	_, l := listRig(t, "list", []string{"one"}, 220, 180)
	kit.SetPropNum(l, "mark5", 1) // C grows the mark slice to the row
	require.True(t, l.Widget.(*List).marked(5))
	require.Equal(t, 6, len(l.Widget.(*List).Marks))
	before := len(l.Widget.(*List).Marks)
	kit.SetPropNum(l, "mark1048576", 1) // the cap rejects the unbounded row
	require.Equal(t, before, len(l.Widget.(*List).Marks))
	require.False(t, l.Widget.(*List).marked(listMarkMax))
	l.Widget.(*List).clearMarks()
	require.False(t, l.Widget.(*List).marked(5))
}

func TestTreeExpandCollapseEventsAndContext(t *testing.T) {
	ctx, tr := listRig(t, "tree", nil, 220, 180)
	root := NewTreeItem("Root", 0)
	kid := NewTreeItem("Kid", 0)
	root.Add(kid)
	TreeSetRoots(tr, []*TreeItem{root})
	ctx.Layout()

	var toggles []struct{ a, b float64 }
	tr.On = func(e kit.Event) {
		if t, ok := e.(kit.ToggleEvent); ok {
			toggles = append(toggles, struct{ a, b float64 }{float64(t.Column), boolToFloat(t.On)})
		}
	}
	ind := treeIndent(tr)
	openX, openY := tr.X+rvPad()+ind/2, rvRowY(tr, 0)+rvRowH(tr)/2
	tr.Widget.(*Tree).Press(&kit.InputEvent{X: openX, Y: openY})
	require.False(t, root.Expanded)
	require.Equal(t, 1, len(toggles))
	require.InDelta(t, -1, toggles[0].a, 0)
	require.InDelta(t, 0, toggles[0].b, 0)
	tr.Widget.(*Tree).Press(&kit.InputEvent{X: openX, Y: openY})
	require.True(t, root.Expanded)
	require.Equal(t, 2, len(toggles))
	require.InDelta(t, 1, toggles[1].b, 0)

	// the tree's context menu appears only with a selection
	require.Nil(t, tr.Widget.(*Tree).ContextItems())
	TreeSelect(tr, root)
	items := tr.Widget.(*Tree).ContextItems()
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

func TestTreeKeyboardNavigationAndRename(t *testing.T) {
	ctx, tr := listRig(t, "tree", nil, 220, 180)
	root := NewTreeItem("Root", 0)
	a := NewTreeItem("A", 0)
	b := NewTreeItem("B", 0)
	root.Add(a)
	root.Add(b)
	TreeSetRoots(tr, []*TreeItem{root})
	TreeSelect(tr, root)
	ctx.Layout()
	ctx.Motion(100, 20, 0)

	require.Equal(t, 1, ctx.Key("", "Down", 0))
	require.Equal(t, 1, tr.Widget.(*Tree).selected())
	require.Equal(t, 1, ctx.Key("", "Down", 0))
	require.Equal(t, 2, tr.Widget.(*Tree).selected())
	require.Equal(t, 1, ctx.Key("", "Up", 0))
	require.Equal(t, 1, tr.Widget.(*Tree).selected())

	// F2 renames the selected item; the event names its row
	var row float64 = -1
	tr.On = func(e kit.Event) {
		if r, ok := e.(kit.RenameEvent); ok {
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
	require.Equal(t, "Renamed", tr.Widget.(*Tree).text(1))
}

func TestTreeHeadersColumnsAndToggles(t *testing.T) {
	ctx, tr := listRig(t, "tree", nil, 240, 200)
	root := NewTreeItem("Object", kit.IconsLookup("OBJECT_DATA"))
	kid := NewTreeItem("Child", 0)
	root.Add(kid)
	root.SetValues([]string{"Mesh", "Cube"})
	TreeSetRoots(tr, []*TreeItem{root})
	TreeSelect(tr, root)
	require.True(t, kit.SetPropStrs(tr, "headers", []string{"Name", "Type", "Data"}))
	require.True(t, kit.SetPropStrs(tr, "icons", []string{"HIDE_OFF", "HIDE_ON"}))
	require.Equal(t, 1, treeOf(tr).ncolumns)
	ctx.Layout()

	// the row label starts past the indent; a values column follows
	rect := TreeRowRect(tr, 0)
	require.Equal(t, tr.X+rvPad(), rect.Xmin)
	require.Equal(t, rvRowY(tr, 0), rect.Ymin)
	require.Equal(t, rvRowH(tr), rect.H())
	require.Equal(t, kit.Unit(), rvHeaderH(tr))
	require.Equal(t, rvRowY(tr, 0), tr.Y+rvTop(tr))

	// the toggle column appears at the right edge and a click flips it
	require.InDelta(t, 0, root.Get("toggle0"), 0)
	var toggles []struct{ a, b float64 }
	tr.On = func(e kit.Event) {
		if t, ok := e.(kit.ToggleEvent); ok {
			toggles = append(toggles, struct{ a, b float64 }{float64(t.Column), boolToFloat(t.On)})
		}
	}
	cx := treeColX(tr, 0)
	y := rvRowY(tr, 0) + rvRowH(tr)/2
	tr.Widget.(*Tree).Press(&kit.InputEvent{X: cx + kit.Unit()/2, Y: y})
	require.InDelta(t, 1, root.Get("toggle0"), 0)
	require.Equal(t, 1, len(toggles))
	require.InDelta(t, 0, toggles[0].a, 0)
	require.InDelta(t, 1, toggles[0].b, 0)

	// dragging down the column applies the same value to the row below
	require.Equal(t, 1, treeOf(tr).toggleCol)
	lower := rvRowY(tr, 1) + rvRowH(tr)/2
	tr.Widget.(*Tree).Drag(&kit.InputEvent{X: cx + kit.Unit()/2, Y: lower})
	require.InDelta(t, 1, kid.Get("toggle0"), 0)
	tr.Widget.(*Tree).Release(&kit.InputEvent{})
	require.Equal(t, 0, treeOf(tr).toggleCol)
}

func TestTreeRowIconCallback(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	kit.MeasureReset()
	drawRig(240, 160)
	tr := NewTree().BaseWidget()
	itemIcon := kit.IconsLookup("OBJECT_DATA")
	root := NewTreeItem("Root", itemIcon)
	kid := NewTreeItem("Kid", 0)
	root.Add(kid)
	TreeSetRoots(tr, []*TreeItem{root})
	TreeSelect(tr, root)
	ctx := kit.NewContext(tr)
	ctx.WinW, ctx.WinH = 240, 160
	ctx.Layout()

	var marks []RowIcon
	TreeSetRowIcon(tr, func(user any, m *RowIcon) {
		marks = append(marks, *m)
	}, nil)
	kit.DrawTree(tr, testRD)
	require.Len(t, marks, 2)
	require.Equal(t, RowIconDisclosure, marks[0].Part)
	require.Equal(t, kit.IconsLookup("DOWNARROW_HLT"), marks[0].Icon)
	require.Equal(t, 1, marks[0].Selected)
	require.Equal(t, root, marks[0].Item)
	require.Equal(t, RowIconItem, marks[1].Part)
	require.Equal(t, 1, marks[1].Selected)
	require.Equal(t, itemIcon, marks[1].Item.Icon)
	require.Greater(t, marks[1].CX, marks[0].CX, "the item icon follows the disclosure")
	require.Equal(t, [3]uint8{255, 255, 255}, [3]uint8{marks[1].Color[0], marks[1].Color[1], marks[1].Color[2]})

	treeOpen(tr, root, false, false)
	marks = nil
	kit.DrawTree(tr, testRD)
	require.Len(t, marks, 2)
	require.Equal(t, kit.IconsLookup("RIGHTARROW"), marks[0].Icon)

	NodeClearMarks(tr)
	marks = nil
	kit.DrawTree(tr, testRD)
	require.Empty(t, marks)
}

func TestTreeStripes(t *testing.T) {
	tr := NewTree().BaseWidget()
	TreeSetRoots(tr, []*TreeItem{NewTreeItem("Scene", 0), NewTreeItem("Cube", 0)})
	ctx := kit.NewContext(tr)
	t.Cleanup(ctx.Free)
	require.True(t, ctx.SetTheme("dark"))
	ctx.SetScale(1)
	r := gpu.NewRaster(200, 120)
	ctx.Render(r, 200, 120, true)

	for i, want := range []uint32{40, 43, 40, 43} {
		require.Equal(t, want, pixel(r, 150, rvRowY(tr, i)+10)&255)
	}
}

func TestTreeDrawTriangleAndGuides(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	kit.MeasureReset()
	drawRig(220, 160)
	tr := NewTree().BaseWidget()
	root := NewTreeItem("", 0)
	kid := NewTreeItem("", 0)
	root.Add(kid)
	TreeSetRoots(tr, []*TreeItem{root})
	ctx := kit.NewContext(tr)
	ctx.WinW, ctx.WinH = 220, 160
	ctx.Layout()
	kit.DrawTree(tr, testRD)

	ind := treeIndent(tr)
	bandX := tr.X + rvPad()
	countBright := func(y0, y1 int) int {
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
	parentY := rvRowY(tr, 0)
	childY := rvRowY(tr, 1)
	tri := countBright(parentY, parentY+rvRowH(tr))
	require.Greater(t, tri, 3, "the disclosure triangle paints in the parent row")
	require.Zero(t, countBright(childY+2, childY+rvRowH(tr)-2), "the leaf row has no triangle")
	// the hierarchy guide runs under the parent's indent in the child row
	guide := 0

	for y := childY + 2; y < childY+rvRowH(tr)-2; y++ {
		if pixel(testRD.R, bandX+ind/2, y)&0xFF > 30 {
			guide++
		}
	}
	require.Greater(t, guide, 0, "the guide line draws in the child row")
}

func TestTreeCollapseHidesGuides(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	kit.MeasureReset()
	drawRig(220, 120)
	tr := NewTree().BaseWidget()
	root := NewTreeItem("", 0)
	kid := NewTreeItem("", 0)
	root.Add(kid)
	TreeSetRoots(tr, []*TreeItem{root})
	root.Expanded = false
	ctx := kit.NewContext(tr)
	ctx.WinW, ctx.WinH = 220, 120
	ctx.Layout()
	kit.DrawTree(tr, testRD)
	require.Equal(t, 1, TreeRowCount(tr))
	// the collapsed row still draws its right-pointing triangle
	ind := treeIndent(tr)
	bright := 0

	y := rvRowY(tr, 0)
	for yy := y; yy < y+rvRowH(tr); yy++ {
		for x := tr.X + rvPad(); x < tr.X+rvPad()+ind; x++ {
			if pixel(testRD.R, x, yy)&0xFF > 120 {
				bright++
			}
		}
	}
	require.Greater(t, bright, 3)
}

func TestListViewHeaderClickAndRowIcons(t *testing.T) {
	ctx, l := listRig(t, "list", []string{"Alpha", "Beta"}, 220, 140)
	l.Widget.(*List).ItemIcons = []int{kit.IconsLookup("OBJECT_DATA"), 0}
	require.True(t, kit.SetPropStrs(l, "headers", []string{"Name", "Size"}))
	ctx.Layout()
	var clicks []float64
	ctx.Tap = func(e kit.Event) {
		if c, ok := e.(kit.ClickEvent); ok {
			clicks = append(clicks, c.Index)
		}
	}
	xs := rvColumns(2, l.X+rvPad(), l.W-2*rvPad()-rvBarW(l))
	y := l.Y + rvPad() + kit.Unit()/2
	ctx.Press(xs[1]+10, y, 0)
	require.Equal(t, []float64{1}, clicks)

	// header row clicks are not row selections
	require.InDelta(t, 0, l.Value, 0)
}

func TestGridMeasureColumnsAndTiles(t *testing.T) {
	kit.SetScale(1)
	kit.MeasureReset()
	g := NewGridview().BaseWidget()
	require.NotNil(t, g)
	require.Equal(t, float32(4), g.Widget.(*Gridview).Tile)
	require.Equal(t, float32(2), g.HeightUnits)
	_, h := kit.Natural(g, testRD)
	require.Equal(t, 2*(tilePx(g)+kit.Pad())+kit.Pad(), h)

	require.True(t, kit.SetPropNum(g, "tile", 2))
	_, h = kit.Natural(g, testRD)
	require.Equal(t, 2*(40+kit.Pad())+kit.Pad(), h)

	ctx := kit.NewContext(g)
	ctx.WinW, ctx.WinH = 200, 200
	ctx.Layout()
	require.Equal(t, 4, gridCols(g)) // (200-8)/(40+8)
	r0, r1 := gridTile(g, 0), gridTile(g, 1)
	require.Equal(t, r0.Ymin, r1.Ymin)
	require.Greater(t, r1.Xmin, r0.Xmax-1)
	require.Equal(t, 40, r0.W())
	require.Equal(t, 40, r0.H())
	r4 := gridTile(g, 4)
	require.Equal(t, r0.Xmin, r4.Xmin)
	require.Equal(t, r0.Ymin+40+kit.Pad(), r4.Ymin)
}

func TestGridSelectionHitKeysWheel(t *testing.T) {
	ctx, g := listRig(t, "gridview", []string{"a", "b", "c", "d", "e", "f"}, 220, 200)
	require.Equal(t, 0, int(g.Value))
	var activates []float64
	ctx.Tap = func(e kit.Event) {
		if a, ok := e.(kit.ActivateEvent); ok {
			activates = append(activates, float64(a.Index))
		}
	}
	// clicking a tile selects it
	t2 := gridTile(g, 2)
	ctx.Motion(t2.Xmin+5, t2.Ymin+5, 0)
	require.Equal(t, 2, g.Hot)
	ctx.Press(t2.Xmin+t2.W()/2, t2.Ymin+t2.H()/2, 0)
	ctx.Release(t2.Xmin+t2.W()/2, t2.Ymin+t2.H()/2, 0)
	require.InDelta(t, 2, g.Value, 0)

	// the keyboard walks the grid by columns
	require.Equal(t, 1, ctx.Key("", "Left", 0))
	require.InDelta(t, 1, g.Value, 0)
	require.Equal(t, 1, ctx.Key("", "Down", 0))
	require.InDelta(t, 1+gridCols(g), g.Value, 0)
	require.Equal(t, 1, ctx.Key("", "Up", 0))
	require.InDelta(t, 1, g.Value, 0)
	g.Widget.(*Gridview).Dbl(&kit.InputEvent{X: t2.Xmin + 5, Y: t2.Ymin + 5})
	require.InDelta(t, 2, g.Value, 0)
	require.Equal(t, []float64{2}, activates)

	// wheel scrolls rows (6 items, 2 columns, 3 rows), kit.Ctrl+wheel steps
	require.Equal(t, 3, gridRowCount(g))
	require.Equal(t, 2, gridVisibleRows(g))
	require.Equal(t, 1, ctx.Wheel(100, 100, -1, 0))
	require.Equal(t, 1, g.Scroll)
	require.Equal(t, 1, ctx.Wheel(100, 100, 1, 0))
	require.Equal(t, 0, g.Scroll)
	require.Equal(t, 1, ctx.Wheel(100, 100, 1, kit.Ctrl))
	require.InDelta(t, 1, g.Value, 0)
}

func TestGridScrollWheelAndStep(t *testing.T) {
	items := make([]string, 40)
	for i := range items {
		items[i] = "tile"
	}
	ctx, g := listRig(t, "gridview", items, 220, 200)
	cols := gridCols(g)
	require.Equal(t, 2, cols)
	require.Equal(t, 20, gridRowCount(g))
	require.Equal(t, 2, gridVisibleRows(g))
	require.Equal(t, 1, ctx.Wheel(100, 100, -1, 0))
	require.Equal(t, 1, g.Scroll)
	require.Equal(t, 1, ctx.Wheel(100, 100, 1, 0))
	require.Equal(t, 0, g.Scroll)

	// the value step keeps the index inside the items
	g.SetValue(float64(len(items) - 1))
	gridviewStep(g, -1)
	require.InDelta(t, len(items)-1, g.Value, 0)
	gridviewStep(g, 1)
	require.InDelta(t, len(items)-2, g.Value, 0)
	text, ok := g.Widget.(*Gridview).ToText()
	require.True(t, ok)
	require.Equal(t, "tile", text)
}

func TestListDrawSelectedAndHoverPixels(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	kit.MeasureReset()
	drawRig(240, 140)
	l := NewList().BaseWidget()
	l.Items.V = []string{"Alpha", "Beta", "Gamma"}
	ctx := kit.NewContext(l)
	ctx.WinW, ctx.WinH = 240, 140
	ctx.Layout()
	kit.DrawTree(l, testRD)

	row := kit.R(l.X+rvPad(), rvRowY(l, 0), l.W-2*rvPad(), rvRowH(l))
	sel := pixel(testRD.R, row.Xmax-12, row.Ymin+row.H()/2)
	require.Equal(t, uint32(0x4772B3), sel, "the selected row fills with inner_sel")

	row1 := kit.R(l.X+rvPad(), rvRowY(l, 1), l.W-2*rvPad(), rvRowH(l))
	plain := pixel(testRD.R, row1.Xmax-12, row1.Ymin+row1.H()/2)
	ctx.Hover = l
	l.Hot = 1
	kit.DrawTree(l, testRD)
	hot := pixel(testRD.R, row1.Xmax-12, row1.Ymin+row1.H()/2)
	require.NotEqual(t, plain, hot, "the hovered row tints")

	// a disabled list halves the text alpha only: the selected fill stays
	l.Flags &^= kit.NFEnabled
	kit.DrawTree(l, testRD)
	require.Equal(t, uint32(0x4772B3), pixel(testRD.R, row.Xmax-12, row.Ymin+row.H()/2))
}

func TestListDrawTextInk(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	kit.MeasureReset()
	drawRig(240, 120)
	l := NewList().BaseWidget()
	l.Items.V = []string{"MMMM"}
	ctx := kit.NewContext(l)
	ctx.WinW, ctx.WinH = 240, 120
	ctx.Layout()
	kit.DrawTree(l, testRD)
	y0 := rvRowY(l, 0)
	bright := 0

	for y := y0; y < y0+rvRowH(l); y++ {
		for x := l.X + rvPad(); x < l.X+rvPad()+int(testRD.TextWidth("MMMM", false)); x++ {
			if pixel(testRD.R, x, y)&0xFF > 170 {
				bright++
			}
		}
	}
	require.Greater(t, bright, 5, "the list draws its item labels")
}

func TestGridDrawSelectedAndColorPixels(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	kit.MeasureReset()
	drawRig(220, 200)
	g := NewGridview().BaseWidget()
	g.Items.V = []string{"one", "two", "three", "four"}
	ctx := kit.NewContext(g)
	ctx.WinW, ctx.WinH = 220, 200
	ctx.Layout()
	kit.DrawTree(g, testRD)

	t0 := gridTile(g, 0)
	sel := pixel(testRD.R, t0.Xmin+t0.W()/2, t0.Ymin+3)
	require.Equal(t, uint32(0x4772B3), sel, "the selected tile fills with inner_sel")
	t1 := gridTile(g, 1)
	plain := pixel(testRD.R, t1.Xmin+t1.W()/2, t1.Ymin+3)
	require.NotEqual(t, sel, plain, "unselected tiles keep the preview tint")

	// a preview color replaces the icon rectangle
	GridviewSetColors(g, [][4]float32{{1, 0, 0, 1}})
	kit.DrawTree(g, testRD)
	preview := pixel(testRD.R, t0.Xmin+t0.W()/2, t0.Ymin+30)
	require.Equal(t, uint32(0xFF0000), preview)
}

var testRD = kit.NewRenderer()

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func drawRig(w, h int) {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)
}

func TestIconsChangedHookRebuildsTreeColumns(t *testing.T) {
	kit.SetScale(1)
	kit.MeasureReset()
	tr := NewTree().BaseWidget()
	_, ok := tr.Widget.(*Tree)
	require.True(t, ok)

	require.True(t, kit.SetPropStrs(tr, "icons", []string{"A", "A", "B", "B"}))
	require.Equal(t, 2, treeOf(tr).ncolumns)
	require.Equal(t, kit.IconsLookup("A"), treeOf(tr).columns[0])
	require.Equal(t, kit.IconsLookup("B"), treeOf(tr).columns[2])

	// A list without a row-icon callback keeps its shared item icons.
	list := NewList().BaseWidget()
	require.True(t, kit.SetPropStrs(list, "icons", []string{"A", "A"}))
	require.Equal(t, 2, kit.PropStrsCount(list, "icons"))
	require.Equal(t, kit.IconsLookup("A"), list.ItemIcon(0))
	require.False(t, kit.SetPropStrs(kit.NewLabel(), "icons", []string{"A"}))
}

func TestOwnedListProperties(t *testing.T) {
	list := NewList()
	require.Equal(t, -1, int(kit.GetPropNum(list, "rename_row")))
	require.True(t, kit.SetPropNum(list, "selmode", 2))
	require.Equal(t, 2, int(kit.GetPropNum(list, "selmode")))
	require.False(t, kit.SetPropNum(list, "rename_row", 6))
	list.RenameRow = 4
	require.Equal(t, 4, int(kit.GetPropNum(list, "rename_row")))

	tree := NewTree()
	require.Equal(t, -1, int(kit.GetPropNum(tree, "rename_row")))
	require.True(t, kit.SetPropNum(tree, "selmode", 3))
	require.Equal(t, 3, int(kit.GetPropNum(tree, "selmode")))

	grid := NewGridview()
	require.Equal(t, float64(4), kit.GetPropNum(grid, "tile"))
	require.True(t, kit.SetPropNum(grid, "tile", 2))
	require.Equal(t, float64(2), kit.GetPropNum(grid, "tile"))
	require.False(t, kit.SetPropNum(list, "tile", 2))
}

func newByName(class string) *kit.Node {
	switch class {
	case "tree":
		return NewTree().BaseWidget()
	case "gridview":
		return NewGridview().BaseWidget()
	case "list":
		return NewList().BaseWidget()
	}
	panic("newByName: unknown " + class)
}

func TestTreeItemAddReparents(t *testing.T) {
	t.Run("nil is rejected", func(t *testing.T) {
		a := NewTreeItem("A", 0)
		require.NotPanics(t, func() { a.Add(nil) })
		require.Equal(t, 0, a.ChildCount())
	})
	t.Run("moves from the old parent", func(t *testing.T) {
		a, b, kid := NewTreeItem("A", 0), NewTreeItem("B", 0), NewTreeItem("Kid", 0)
		a.Add(kid)
		b.Add(kid)
		require.Equal(t, 0, a.ChildCount())
		require.Equal(t, 1, b.ChildCount())
		require.Same(t, b, kid.Parent())
	})
	t.Run("same parent twice keeps one entry", func(t *testing.T) {
		a, kid := NewTreeItem("A", 0), NewTreeItem("Kid", 0)
		a.Add(kid)
		a.Add(kid)
		require.Equal(t, 1, a.ChildCount())
	})
	t.Run("cycles are rejected", func(t *testing.T) {
		a, b := NewTreeItem("A", 0), NewTreeItem("B", 0)
		a.Add(b)
		b.Add(a)
		a.Add(a)
		require.Equal(t, 1, a.ChildCount())
		require.Equal(t, 0, b.ChildCount())
		require.Nil(t, a.Parent())
	})
	t.Run("a tree root becomes a child", func(t *testing.T) {
		ctx, tr := listRig(t, "tree", nil, 220, 180)
		a, b := NewTreeItem("A", 0), NewTreeItem("B", 0)
		TreeSetRoots(tr, []*TreeItem{a, b})
		a.Add(b)
		require.Equal(t, []*TreeItem{a}, TreeRoots(tr))
		require.Same(t, a, b.Parent())
		ctx.Layout()
		require.Equal(t, 2, TreeRowCount(tr))
	})
}
