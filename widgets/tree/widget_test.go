// SPDX-License-Identifier: GPL-3.0-or-later

package tree

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestTreeIndent(t *testing.T) {
	rd := rasm.NewRenderer()
	tr := rasm.Init(&Tree{})
	require.NotNil(t, tr)
	require.Equal(t, 8, tr.Rows)
	require.True(t, tr.data.guides)
	require.Equal(t, rasm.Unit(), tr.RowHeight())
	require.Equal(t, scalar.IRound(0.7*float32(rasm.Unit())), treeIndent(tr))

	_, h := rasm.Layout(tr, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 8*tr.RowHeight()+2*tr.RowPad(), h, 0)

	tr.SetRowHeight(24)
	require.Equal(t, 24, tr.RowHeight())

	_, h = rasm.Layout(tr, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 8*24+2*tr.RowPad(), h, 0)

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
	require.Equal(t, scalar.IRound(0.7*float32(rasm.Unit())), treeIndent(tr))
}

func TestTreeFlatten(t *testing.T) {
	t.Run("Deep selection across collapse and promotion", func(t *testing.T) {
		const depth = 1024

		leaf := &Node{Label: "leaf"}
		top := leaf

		for range depth {
			top = &Node{Label: "branch", Children: []*Node{top}}
		}

		tr := rasm.Init(&Tree{Roots: []*Node{top, {Label: "last"}}})
		require.Equal(t, depth, tr.Select(leaf))
		require.Equal(t, depth, tr.data.depth[depth])

		top.SetExpanded(false)
		require.Equal(t, -1, model{tr}.Selected())
		require.Equal(t, 2, tr.RowCount())
		require.Equal(t, "last", tr.RowText(1))
		top.SetExpanded(true)
		require.Equal(t, depth, model{tr}.Selected())

		other := rasm.Init(&Tree{Roots: []*Node{leaf}})
		require.Same(t, leaf, other.Row(0))
		require.Equal(t, "last", tr.RowText(depth))
		require.Nil(t, tr.Selected())
		require.Same(t, other, treeOwner(leaf))
	})

	t.Run("Cross-tree move and removal", func(t *testing.T) {
		child := &Node{Label: "child"}
		left, right := &Node{Label: "left", Children: []*Node{child}}, &Node{Label: "right"}
		from, to := rasm.Init(&Tree{Roots: []*Node{left}}), rasm.Init(&Tree{Roots: []*Node{right}})
		require.Equal(t, 1, from.Select(child))
		require.Equal(t, 1, to.RowCount())

		right.Add(child)
		require.Nil(t, from.Row(1))
		require.Nil(t, from.Selected())
		require.Same(t, child, to.Row(1))

		right.Clear()
		require.Nil(t, to.Row(1))

		right.Add(child)
		require.Equal(t, 2, to.RowCount())
		DestroyNode(right)
		require.Equal(t, 1, to.RowCount())
		require.True(t, to.data.flat)
	})

	ctx, tr := listRig(t, rasm.Init(&Tree{}), 220, 180)
	root := &Node{Label: "Scene"}
	cam := &Node{Label: "Camera"}
	mesh := &Node{Label: "Mesh"}

	cube := &Node{Label: "Cube"}

	root.Add(cam)
	root.Add(mesh)
	mesh.Add(cube)
	tr.SetRoots([]*Node{root})
	ctx.Layout()

	ctx.Hover = &tr.Base

	require.Equal(t, 4, tr.RowCount())
	require.Equal(t, root, tr.Row(0))
	require.Equal(t, mesh, tr.Row(2))
	require.Equal(t, cube, tr.Row(3))
	require.Equal(t, 1, mesh.ChildCount())
	require.Equal(t, cube, mesh.Child(0))
	require.Equal(t, mesh, cube.Parent())
	require.Equal(t, "Mesh", tr.Row(2).Label)

	// clicking the disclosure of the mesh row collapses it
	ind := treeIndent(tr)
	y := tr.RowY(2) + tr.RowHeight()/2
	x := tr.Box().X + tr.RowPad() + ind + ind/2 // the mesh row sits at depth 1
	tr.Press(&input.Event{X: x, Y: y})
	require.False(t, mesh.IsExpanded())
	require.Equal(t, 3, tr.RowCount())
	require.Equal(t, mesh, tr.Row(2))

	// Click to select, Right to expand, Left to collapse and Left again to select the parent.
	require.Equal(t, -1, model{tr}.Selected())

	lx := tr.Box().X + tr.RowPad() + 2*ind
	tr.Press(&input.Event{X: lx, Y: y})
	require.Equal(t, 2, model{tr}.Selected())
	require.Equal(t, 1, ctx.Key("", "Right", 0))
	require.True(t, mesh.IsExpanded())

	require.Equal(t, 1, ctx.Key("", "Left", 0))
	require.False(t, mesh.IsExpanded())
	require.Equal(t, 1, ctx.Key("", "Left", 0))
	require.Equal(t, 0, model{tr}.Selected())
	require.Equal(t, root, tr.Selected())
}

func TestTree_SetRoots(t *testing.T) {
	t.Run("Batch moves update both rename positions before returning", func(t *testing.T) {
		a, b := &Node{Label: "a"}, &Node{Label: "b"}
		last := &Node{Label: "last"}
		from := rasm.Init(
			&Tree{Roots: []*Node{{Label: "one", Children: []*Node{a}}, {Label: "two", Children: []*Node{b}}, last}},
		)
		dest, target := &Node{Label: "dest"}, &Node{Label: "target"}
		to := rasm.Init(&Tree{Roots: []*Node{dest, target}})
		s, d := coretest.New(from, 220, 180), coretest.New(to, 220, 180)

		defer s.Close()
		defer d.Close()

		from.BeginRename(4)
		to.BeginRename(1)
		to.SetRoots([]*Node{dest, a, b, target})
		require.Equal(t, 2, from.RenameRow)
		require.Equal(t, 3, to.RenameRow)

		fromRoot := from.Row(0)
		fromRoot.Add(a, b)
		require.Equal(t, 4, from.RenameRow)
		require.Equal(t, 1, to.RenameRow)

		s.Key("source", "", 0)
		s.Key("", "Return", 0)
		d.Key("destination", "", 0)
		d.Key("", "Return", 0)
		require.Equal(t, "source", last.Label)
		require.Equal(t, "destination", target.Label)
	})

	t.Run("Reading a row cannot change who owns it", func(t *testing.T) {
		item := &Node{Label: "root"}
		first := rasm.Init(&Tree{Roots: []*Node{item}})
		second := rasm.Init(&Tree{Roots: []*Node{item, item}})

		require.Empty(t, first.RootNodes())
		require.Equal(t, []*Node{item}, second.RootNodes())
		require.Nil(t, first.Row(0))
		(&Node{Label: "parent"}).Add(item)
		require.Empty(t, second.RootNodes())
	})

	t.Run("Mounted edits request paint", func(t *testing.T) {
		root := &Node{Label: "root", Children: []*Node{{Label: "child"}}}
		root.SetExpanded(false)

		view := rasm.Init(&Tree{Roots: []*Node{root}, Columns: []string{"hide"}})
		s := coretest.New(view, 300, 100)

		defer s.Close()

		for _, change := range []func(){
			func() { root.SetExpanded(true) },
			func() { root.SetLabel("updated") },
			func() { root.SetValues([]string{"one"}) },
			func() { root.SetToggle(0, true) },
			func() { root.Add(&Node{Label: "second"}) },
			root.Clear,
		} {
			s.Frame()
			s.Frame()
			require.False(t, s.Ctx.NeedsRender())
			change()
			require.True(t, s.Ctx.NeedsRender())
		}
	})

	t.Run("TreeSetRootsReplacedItemsStayReusable", func(t *testing.T) {
		ctx, tr := listRig(t, rasm.Init(&Tree{}), 220, 180)
		a := &Node{Label: "A"}
		kid := &Node{Label: "Kid"}
		a.Add(kid)

		b := &Node{Label: "B"}

		tr.SetRoots([]*Node{a})
		tr.SetRoots([]*Node{b})
		tr.SetRoots([]*Node{a}) // the caller's item survives the swap
		require.Equal(t, "A", a.Label)
		require.Equal(t, 1, a.ChildCount())
		require.Equal(t, a, kid.Parent())
		ctx.Layout()
		require.Equal(t, 2, tr.RowCount())
		require.Equal(t, a, tr.Row(0))
	})

	t.Run("TreeStripes", func(t *testing.T) {
		tr := rasm.Init(&Tree{})
		tr.SetRoots([]*Node{{Label: "Scene"}, {Label: "Cube"}})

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
	ctx, tr := listRig(t, rasm.Init(&Tree{}), 220, 180)
	root := &Node{Label: "Root"}
	kid := &Node{Label: "Kid"}
	root.Add(kid)
	tr.SetRoots([]*Node{root})
	ctx.Layout()

	var toggles []struct{ a, b float64 }

	tr.On = func(e rasm.Event) {
		if t, ok := e.(rasm.ToggleEvent); ok {
			toggles = append(toggles, struct{ a, b float64 }{float64(t.Column), boolToFloat(t.On)})
		}
	}

	ind := treeIndent(tr)
	openX, openY := tr.Box().X+tr.RowPad()+ind/2, tr.RowY(0)+tr.RowHeight()/2
	tr.Press(&input.Event{X: openX, Y: openY})
	require.False(t, root.IsExpanded())
	require.Len(t, toggles, 1)
	require.InDelta(t, -1, toggles[0].a, 0)
	require.InDelta(t, 0, toggles[0].b, 0)

	tr.Press(&input.Event{X: openX, Y: openY})
	require.True(t, root.IsExpanded())
	require.Len(t, toggles, 2)
	require.InDelta(t, 1, toggles[1].b, 0)

	// the tree's context menu appears only with a selection
	require.Nil(t, tr.ContextItems())
	tr.Select(root)

	items := tr.ContextItems()
	require.Len(t, items, 4)
	require.Equal(t, "Expand All", items[0].Text)
	require.Equal(t, "Collapse All", items[1].Text)
	require.Equal(t, "-", items[2].Text)
	require.Equal(t, "Rename", items[3].Text)
	require.Equal(t, "F2", items[3].Shortcut)

	// Collapse All of the selected root folds its subtree
	items[1].Fn(items[1].Data)
	require.False(t, root.IsExpanded())
	items[0].Fn(items[0].Data)
	require.True(t, root.IsExpanded())
}

func TestTree_Key(t *testing.T) {
	t.Run("Rename follows expansion", func(t *testing.T) {
		child := &Node{Label: "child"}
		root := &Node{Label: "root", Children: []*Node{child}}
		tr := rasm.Init(&Tree{Roots: []*Node{root, {Label: "last"}}})
		s := coretest.New(tr, 220, 180)

		defer s.Close()

		tr.BeginRename(1)
		root.SetExpanded(false)
		require.Equal(t, -1, tr.RenameRow)
		root.SetExpanded(true)
		require.Equal(t, 1, tr.RenameRow)
		s.Key("new", "", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "new", child.Label)
	})

	t.Run("RenameKeepsTargetDuringFocusChange", func(t *testing.T) {
		one, two := &Node{Label: "one"}, &Node{Label: "two"}
		tr := rasm.Init(&Tree{Roots: []*Node{one, two}})
		field := rasm.Init(&textfield.TextField{
			OnChange: func(string) {
				tr.SetRoots([]*Node{two, one})
			},
		})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, tr}}), 240, 240)

		defer s.Close()

		s.Ctx.FocusNode(field)
		s.Key("x", "x", 0)
		tr.BeginRename(0)
		require.Equal(t, 1, tr.RenameRow)
		s.Key("new", "", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "new", one.Label)
		require.Equal(t, "two", two.Label)
	})

	t.Run("Transfer during rename", func(t *testing.T) {
		item := &Node{Label: "before"}
		ctx, tr := listRig(t, rasm.Init(&Tree{Roots: []*Node{item}}), 220, 180)

		defer ctx.Free()

		tr.Select(item)
		ctx.Motion(100, 10, 0)
		require.Equal(t, 1, ctx.Key("", "F2", 0))
		ctx.Key("after", "", 0)

		other := rasm.Init(&Tree{Roots: []*Node{item}})
		require.Equal(t, -1, tr.Select(item))
		require.Nil(t, tr.Selected())
		require.Equal(t, 0, other.Select(item))

		ctx.Key("", "Return", 0)
		require.Equal(t, "before", item.Label)
		require.Same(t, item, other.Selected())
	})

	ctx, tr := listRig(t, rasm.Init(&Tree{}), 220, 180)
	root := &Node{Label: "Root"}
	a := &Node{Label: "A"}
	b := &Node{Label: "B"}

	root.Add(a)
	root.Add(b)

	tr.SetRoots([]*Node{root})
	tr.Select(root)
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
	require.Equal(t, "Renamed", a.Label)
	require.InDelta(t, 1, row, 0)
	require.Equal(t, "Renamed", model{tr}.Text(1))
}

func TestNode_Toggle(t *testing.T) {
	t.Run("FifthColumn", func(t *testing.T) {
		row := &Node{Label: "Object"}
		ctx, tr := listRig(
			t,
			rasm.Init(&Tree{Roots: []*Node{row}, Columns: []string{"hide", "select", "render", "lock", "custom"}}),
			260,
			200,
		)
		ctx.Layout()
		tr.Press(&input.Event{X: treeColX(tr, 4) + rasm.Unit()/2, Y: tr.RowY(0) + tr.RowHeight()/2})
		require.True(t, row.Toggles["custom"])
		require.False(t, row.Toggle(0))
	})

	t.Run("TreeHeadersColumnsAndToggles", func(t *testing.T) {
		ctx, tr := listRig(t, rasm.Init(&Tree{}), 240, 200)
		root := &Node{Label: "Object", Icon: icons.ObjectData()}
		kid := &Node{Label: "Child"}
		root.Add(kid)
		root.SetValues([]string{"Mesh", "Cube"})
		tr.SetRoots([]*Node{root})
		tr.Select(root)
		tr.SetHeaders([]string{"Name", "Type", "Data"})
		tr.SetIcons([]icons.Icon{icons.HideOff(), icons.HideOn()})

		require.Equal(t, 1, tr.toggleColumns())
		ctx.Layout()

		// the row label starts past the indent; a values column follows
		rect := tr.RowBounds(0)
		require.Equal(t, tr.Box().X+tr.RowPad(), rect.Min.X)
		require.Equal(t, tr.RowY(0), rect.Min.Y)
		require.Equal(t, tr.RowHeight(), rect.Dy())
		require.Equal(t, rasm.Unit(), tr.HeaderHeight())
		require.Equal(t, tr.RowY(0), tr.Box().Y+tr.Top())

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
		tr.Press(&input.Event{X: cx + rasm.Unit()/2, Y: y})

		require.True(t, root.Toggle(0))
		require.Len(t, toggles, 1)
		require.InDelta(t, 0, toggles[0].a, 0)
		require.InDelta(t, 1, toggles[0].b, 0)

		// dragging down the column applies the same value to the row below
		require.Equal(t, 1, tr.data.toggleCol)

		lower := tr.RowY(1) + tr.RowHeight()/2
		tr.Drag(&input.Event{X: cx + rasm.Unit()/2, Y: lower})
		require.True(t, kid.Toggle(0))
		tr.Release(&input.Event{})
		require.Equal(t, 0, tr.data.toggleCol)
	})

	t.Run("TreeToggleSurvivesColumnBinding", func(t *testing.T) {
		child := &Node{Label: "child", Toggles: map[string]bool{"lock": true}}
		child.SetToggle(0, true)
		child.SetToggle(1, false)

		root := &Node{Label: "root", Collapsed: true, Children: []*Node{child}}
		tree := rasm.Init(&Tree{Roots: []*Node{root}, Columns: []string{"hide", "lock"}})

		require.True(t, child.Toggle(0))
		require.False(t, child.Toggle(1))
		require.True(t, child.Toggles["hide"])
		require.False(t, child.Toggles["lock"])

		child.SetToggle(0, false)

		child.Toggles["lock"] = true
		require.False(t, child.Toggles["hide"])
		require.True(t, child.Toggle(1))
		tree.SetRoots([]*Node{root})
		require.False(t, child.Toggle(0))
		require.True(t, child.Toggle(1))

		tree.SetRoots(nil)

		other := rasm.Init(&Tree{Columns: []string{"lock", "hide"}})
		other.SetRoots([]*Node{root})
		require.True(t, child.Toggle(0))
		require.False(t, child.Toggle(1))
	})

	t.Run("TreeToggleMirrorsWithoutCallbacks", func(t *testing.T) {
		row := &Node{Label: "x"}
		col := "unset"
		tree := rasm.Init(&Tree{
			Roots:   []*Node{row},
			Columns: []string{"hide", "lock"},
			OnToggle: func(_ *Node, c string, _ bool) {
				col = c
			},
		})
		ctx := coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{tree}}))
		ctx.Configure(300, 200)

		_, drawErr := ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)
		require.NoError(t, drawErr)

		ctx.Deliver(tree, rasm.NewEvent(tree, rasm.EvToggle, row, 0, 1))
		require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
		tree.SetRoots([]*Node{row})
		require.True(t, row.Toggle(0), "the live toggle survives the setter")

		// expand/collapse (a = -1) is not a toggle column
		ctx.Deliver(tree, rasm.NewEvent(tree, rasm.EvToggle, row, -1, 1))
		require.Empty(t, col, "expand reports an empty column")
		require.False(t, row.Toggles["lock"], "expand does not flip a toggle column")
	})

	t.Run("TreeToggleOwnsColumns", func(t *testing.T) {
		row := &Node{Label: "x"}
		columns := []string{"hide", "lock"}

		var col string

		tree := rasm.Init(&Tree{
			Roots:    []*Node{row},
			Columns:  columns,
			OnToggle: func(_ *Node, c string, _ bool) { col = c },
		})
		ctx := coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{tree}}))
		ctx.Configure(300, 200)

		_, drawErr := ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)
		require.NoError(t, drawErr)

		columns[0] = "lock"

		ctx.Deliver(tree, rasm.NewEvent(tree, rasm.EvToggle, row, 0, 1))
		require.Equal(t, "hide", col)
		require.Equal(t, map[string]bool{"hide": true}, row.Toggles)
	})
}

func TestTree_SetRowIcon(t *testing.T) {
	t.Run("custom marks preserve scaled caption layout", func(t *testing.T) {
		tr := rasm.Init(&Tree{})
		tr.SetRoots([]*Node{{Label: "Root", Icon: icons.ObjectData()}})

		ctx := rasm.NewContext(tr)

		defer ctx.Free()

		ctx.SetScale(2)
		ctx.Configure(320, 160)

		standard, custom := gpu.NewRaster(320, 160), gpu.NewRaster(320, 160)
		_, err := ctx.Render(standard, 320, 160, true)
		require.NoError(t, err)

		rd := rasm.NewRenderer()

		rd.ViewScale = ctx.Scale()

		tr.SetRowIcon(func(mark *RowIcon) {
			rd.R = mark.Raster
			rd.Icon(mark.Icon, mark.CX, mark.CY, nil, 1, 0)
		})

		_, err = ctx.Render(custom, 320, 160, true)
		require.NoError(t, err)
		require.Same(t, custom, rd.R)
		require.True(t, slices.Equal(standard.Pixels(), custom.Pixels()))
	})

	rd := rasm.NewRenderer()
	coretest.Frame(rd, 240, 160)

	tr := rasm.Init(&Tree{})
	itemIcon := icons.ObjectData()
	root := &Node{Label: "Root", Icon: icons.ObjectData()}

	kid := &Node{Label: "Kid"}
	root.Add(kid)
	tr.SetRoots([]*Node{root})
	tr.Select(root)

	ctx := rasm.NewContext(tr)

	ctx.WinW, ctx.WinH = 240, 160
	ctx.Layout()

	var marks []RowIcon

	tr.SetRowIcon(func(m *RowIcon) {
		marks = append(marks, *m)
	})
	rasm.DrawTree(tr, rd)
	require.Len(t, marks, 2)
	require.Equal(t, RowIconDisclosure, marks[0].Part)
	require.Equal(t, icons.DownArrowHlt(), marks[0].Icon)

	require.Equal(t, 1, marks[0].Selected)
	require.Equal(t, root, marks[0].Item)
	require.Equal(t, RowIconItem, marks[1].Part)
	require.Equal(t, 1, marks[1].Selected)
	require.Equal(t, itemIcon, marks[1].Item.Icon)
	require.Greater(t, marks[1].CX, marks[0].CX, "the item icon follows the disclosure")
	require.Equal(t, rd.Theme.ListItem.TextSel, marks[1].Color)

	treeOpen(tr, root, false, false)

	marks = nil

	rasm.DrawTree(tr, rd)
	require.Len(t, marks, 2)
	require.Equal(t, icons.RightArrow(), marks[0].Icon)

	ClearRowIcons(tr)

	marks = nil

	rasm.DrawTree(tr, rd)
	require.Empty(t, marks)
}

func TestClearRowIcons(t *testing.T) {
	parent := &Node{Label: "Parent"}
	parent.Add(&Node{Label: "Child"})

	tr := rasm.Init(&Tree{Roots: []*Node{parent}, Rows: 2})
	other := rasm.Init(&Tree{Roots: []*Node{{Label: "Other"}}, Rows: 2})
	root := rasm.Init(&column.Column{Content: []rasm.Widget{tr, other}})
	tr.SetRowIcon(func(*RowIcon) {})

	s := coretest.New(root, 200, 120)
	defer s.Close()

	r := gpu.NewRaster(200, 120)
	render := func(full bool) int {
		regions, err := s.Ctx.Render(r, 200, 120, full)
		require.NoError(t, err)

		return regions
	}

	require.Positive(t, render(true))
	require.Zero(t, render(false))

	before := slices.Clone(r.Pixels())

	ClearRowIcons(root)
	require.Len(t, s.Ctx.Dirty, 1)
	require.False(t, s.Ctx.Dirty[0].Overlaps(other.RowBounds(1)))
	require.Positive(t, render(false))

	partial := slices.Clone(r.Pixels())
	require.False(t, slices.Equal(before, partial))

	require.Positive(t, render(true))
	require.True(t, slices.Equal(partial, r.Pixels()))

	ClearRowIcons(root)
	require.Zero(t, render(false))
}

func TestTree_Guides(t *testing.T) {
	t.Run("TreeDrawTriangleAndGuides", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 220, 160)

		tr := rasm.Init(&Tree{})
		root := &Node{}
		kid := &Node{}
		root.Add(kid)
		tr.SetRoots([]*Node{root})

		ctx := rasm.NewContext(tr)

		ctx.WinW, ctx.WinH = 220, 160
		ctx.Layout()
		rasm.DrawTree(tr, rd)

		ind := treeIndent(tr)
		bandX := tr.Box().X + tr.RowPad()
		parentY := tr.RowY(0)
		childY := tr.RowY(1)
		tri := brightPixels(r, bandX, ind, parentY, parentY+tr.RowHeight())
		require.Greater(t, tri, 3, "the disclosure triangle paints in the parent row")
		require.Zero(t, brightPixels(r, bandX, ind, childY+2, childY+tr.RowHeight()-2), "the leaf row has no triangle")

		// the hierarchy guide runs under the parent's indent in the child row
		guide := 0

		for y := childY + 2; y < childY+tr.RowHeight()-2; y++ {
			if pixel(r, bandX+ind/2, y)&0xFF > 30 {
				guide++
			}
		}

		require.Positive(t, guide, "the guide line draws in the child row")
	})

	t.Run("TreeCollapseHidesGuides", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 220, 120)

		tr := rasm.Init(&Tree{})
		root := &Node{}

		kid := &Node{}
		root.Add(kid)
		tr.SetRoots([]*Node{root})

		root.SetExpanded(false)

		ctx := rasm.NewContext(tr)

		ctx.WinW, ctx.WinH = 220, 120
		ctx.Layout()
		rasm.DrawTree(tr, rd)
		require.Equal(t, 1, tr.RowCount())

		// the collapsed row still draws its right-pointing triangle
		ind := treeIndent(tr)
		y := tr.RowY(0)
		bright := brightPixels(r, tr.Box().X+tr.RowPad(), ind, y, y+tr.RowHeight())
		require.Greater(t, bright, 3)
	})
}

func TestTree_ToggleColumns(t *testing.T) {
	tr := rasm.Init(&Tree{})
	require.Same(t, tr, tr.Widget())

	tr.SetIcons([]icons.Icon{icons.Add(), icons.Add(), icons.Remove(), icons.Remove(), icons.Dot()})
	require.Equal(t, 2, tr.toggleColumns())
	require.Equal(t, icons.Add(), tr.ItemIconAt(0))
	require.Equal(t, icons.Remove(), tr.ItemIconAt(2))
}

func TestTree_InvalidateContent(t *testing.T) {
	t.Run("Roots alias a child slice", func(t *testing.T) {
		child := &Node{}
		parent := &Node{Children: []*Node{child}}
		tr := rasm.Init(&Tree{Roots: []*Node{parent}})

		tr.Roots = parent.Children
		require.NotPanics(t, tr.Redraw)
		require.Same(t, child, tr.Row(0))
		require.Nil(t, child.Parent())
		require.Empty(t, parent.Children)
	})

	t.Run("Promotion retains selection", func(t *testing.T) {
		child := &Node{}
		parent := &Node{Children: []*Node{child}}
		tr := rasm.Init(&Tree{Roots: []*Node{parent}})
		require.Equal(t, 1, tr.Select(child))

		tr.Roots = []*Node{parent, child}
		tr.Redraw()
		require.Same(t, child, tr.Selected())
		require.Same(t, child, tr.Row(1))
		require.Nil(t, child.Parent())
	})

	child := &Node{Label: "child"}
	branch := &Node{Children: []*Node{child}}
	tr := rasm.Init(&Tree{Roots: []*Node{branch}, Columns: []string{"hide"}})
	s := coretest.New(tr, 220, 180)

	defer s.Close()

	require.Equal(t, 1, tr.Select(child))
	tr.BeginRename(1)

	branch.Collapsed = true

	tr.Redraw()
	require.Equal(t, 1, tr.RowCount())
	require.Same(t, child, tr.Selected())
	require.Equal(t, -1, tr.RenameRow)

	branch.Collapsed = false
	branch.Label = "new"
	branch.Children = []*Node{{Label: "first"}, child}

	s.Ctx.Redraw()
	require.Equal(t, "new", tr.RowText(0))
	require.Equal(t, 2, tr.RenameRow)
	require.Same(t, child, tr.Row(2))
	require.Same(t, branch, tr.Row(1).Parent())

	s.Key("edited", "", 0)
	s.Key("", "Return", 0)
	require.Equal(t, "edited", child.Label)

	branch.Children = nil

	tr.Redraw()
	require.Nil(t, tr.Selected())
	require.Nil(t, child.Parent())
	require.Equal(t, -1, tr.Select(child))
	require.Equal(t, 1, tr.RowCount())
	require.True(t, tr.data.flat)

	tr.Roots = []*Node{child}
	tr.Redraw()
	require.Same(t, child, tr.Row(0))
	require.Equal(t, -1, tr.Select(branch))
}

func TestTree_Init(t *testing.T) {
	t.Run("Parents share a child slice", func(t *testing.T) {
		child := &Node{}
		shared := []*Node{child}
		first, second := &Node{Children: shared}, &Node{Children: shared}
		tr := &Tree{Roots: []*Node{first, second}}
		require.NotPanics(t, tr.Init)
		require.Same(t, child, tr.Row(1))
		require.Same(t, first, child.Parent())
		require.Empty(t, second.Children)
	})

	t.Run("Nested literals claim each node once including hidden descendants", func(t *testing.T) {
		leaf := &Node{Label: "leaf"}
		leaf.SetToggle(0, true)

		branch := &Node{Collapsed: true, Children: []*Node{leaf, nil, leaf}}
		root := &Node{Children: []*Node{branch, leaf}}

		leaf.Children = []*Node{root, leaf}

		tr := rasm.Init(&Tree{Roots: []*Node{nil, root, root}, Columns: []string{"hide"}})

		require.Equal(t, 2, tr.RowCount())
		require.Len(t, tr.Roots, 1)
		require.Len(t, root.Children, 1)
		require.Len(t, branch.Children, 1)
		require.Empty(t, leaf.Children)

		require.Same(t, branch, leaf.Parent())
		require.Same(t, leaf, leaf.Ref())
		require.True(t, leaf.Toggles["hide"])
		require.Equal(t, -1, tr.Select(leaf))
		require.Same(t, leaf, tr.Selected())

		other := rasm.Init(&Tree{Roots: []*Node{{Children: []*Node{leaf}}}})

		require.Nil(t, tr.Selected())
		require.Empty(t, branch.Children)
		require.Same(t, leaf, other.Row(1))
	})

	t.Run("OwnedTreeProperties", func(t *testing.T) {
		tree := rasm.Init(&Tree{})
		require.Equal(t, -1, tree.RenameRow)
		tree.SetSelMode(3)
		require.Equal(t, 3, tree.SelectionMode())
	})

	t.Run("ViewSetters", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		tree := rasm.Init(&Tree{Roots: []*Node{{Label: "a"}}, Columns: []string{"hide"}})
		root.Add(tree)

		row := &Node{Label: "b", Toggles: map[string]bool{"hide": true}}
		tree.SetRoots([]*Node{nil, row, row})
		require.Equal(t, 1, tree.RowCount())
		require.Equal(t, "b", tree.Row(0).Label)
		require.True(t, row.Toggle(0), "columns survive without callbacks")

		_ = ctx
	})

	t.Run("OnKeepsTreeState", func(t *testing.T) {
		row := &Node{Label: "x", Toggles: map[string]bool{"hide": true}}
		tree := rasm.Init(&Tree{Roots: []*Node{row}, Columns: []string{"hide"}})
		rasm.On(tree, rasm.Handlers{Click: func() {}})
		tree.SetRoots([]*Node{row})
		require.True(t, row.Toggle(0), "columns survive On")
	})
}

func TestNode_Add(t *testing.T) {
	t.Run("Batch moves existing siblings and ignores cycles", func(t *testing.T) {
		parent, sibling, leaf := &Node{}, &Node{}, &Node{}
		parent.Add(sibling)

		branch := &Node{Children: []*Node{sibling}}
		parent.Add(leaf, branch, parent, nil, leaf)
		require.Len(t, parent.Children, 2)
		require.Same(t, branch, parent.Child(0))
		require.Same(t, leaf, parent.Child(1))
		require.Same(t, branch, sibling.Parent())
		require.Nil(t, parent.Parent())
	})

	for _, order := range []string{"leaf first", "branch first"} {
		t.Run("Batch claims direct children "+order, func(t *testing.T) {
			parent, leaf := &Node{}, &Node{}
			branch := &Node{Children: []*Node{leaf}}
			first, second := leaf, branch

			if order == "branch first" {
				first, second = branch, leaf
			}

			parent.Add(first, second)
			require.Len(t, parent.Children, 2)
			require.Same(t, first, parent.Child(0))
			require.Same(t, second, parent.Child(1))
			require.Same(t, parent, leaf.Parent())
			require.Empty(t, branch.Children)
		})
	}

	t.Run("Appending beside an aliased slice", func(t *testing.T) {
		original, added := &Node{}, &Node{}
		shared := []*Node{original}
		left, right := &Node{Children: shared}, &Node{Children: shared[:0]}
		tr := rasm.Init(&Tree{Roots: []*Node{left, right}})

		right.Add(added)
		require.Same(t, original, left.Child(0))
		require.Same(t, added, right.Child(0))
		require.Same(t, original, tr.Row(1))
		require.Same(t, added, tr.Row(3))
	})

	t.Run("Move the source child slice", func(t *testing.T) {
		a, b, c := &Node{}, &Node{}, &Node{}
		src, dest := &Node{Children: []*Node{a, b, c}}, &Node{}
		tr := rasm.Init(&Tree{Roots: []*Node{src, dest}})
		dest.Add(src.Children...)
		require.Empty(t, src.Children)
		require.Equal(t, 5, tr.RowCount())

		for i, child := range []*Node{a, b, c} {
			require.Same(t, child, dest.Child(i))
			require.Same(t, dest, child.Parent())
		}
	})

	t.Run("Reject an unmounted literal ancestor", func(t *testing.T) {
		child := &Node{}
		parent := &Node{Children: []*Node{child}}
		child.Add(parent)
		require.Empty(t, child.Children)

		tr := rasm.Init(&Tree{Roots: []*Node{parent}})
		require.Same(t, child, tr.Row(1))
		require.Same(t, parent, child.Parent())
	})

	t.Run("Existing literal children before mounting", func(t *testing.T) {
		child := &Node{}
		root := &Node{Children: []*Node{child}}
		root.Add(child)
		require.Len(t, root.Children, 1)
		require.Same(t, root, child.Parent())
	})

	t.Run("Adopt nested literals without linking back to the receiver", func(t *testing.T) {
		root := &Node{}
		tr := rasm.Init(&Tree{Roots: []*Node{root}})
		leaf := &Node{Children: []*Node{root}}
		branch := &Node{Children: []*Node{leaf}}
		require.Same(t, branch, root.Add(branch))
		require.Same(t, branch, leaf.Parent())
		require.Same(t, leaf, leaf.Ref())
		require.Empty(t, leaf.Children)
		require.Equal(t, 3, tr.RowCount())
	})

	t.Run("moving a painted root releases its descendants from the old tree", func(t *testing.T) {
		kid := &Node{Label: "Kid"}
		root := &Node{Label: "Root", Children: []*Node{kid}}
		root.SetExpanded(true)

		old := rasm.Init(&Tree{Roots: []*Node{root}})
		s := coretest.New(old, 220, 180)

		defer s.Close()

		s.Frame()
		require.Same(t, old, treeOwner(kid))
		(&Node{Label: "New"}).Add(root)
		require.Nil(t, treeOwner(kid))
	})
	t.Run("nil is rejected", func(t *testing.T) {
		a := &Node{Label: "A"}

		require.NotPanics(t, func() { a.Add(nil) })
		require.Equal(t, 0, a.ChildCount())
	})
	t.Run("moves from the old parent", func(t *testing.T) {
		a, b, kid := &Node{Label: "A"}, &Node{Label: "B"}, &Node{Label: "Kid"}
		a.Add(kid)
		b.Add(kid)
		require.Equal(t, 0, a.ChildCount())
		require.Equal(t, 1, b.ChildCount())
		require.Same(t, b, kid.Parent())
	})
	t.Run("same parent twice keeps one entry", func(t *testing.T) {
		a, kid := &Node{Label: "A"}, &Node{Label: "Kid"}
		a.Add(kid)
		a.Add(kid)
		require.Equal(t, 1, a.ChildCount())
	})
	t.Run("cycles are rejected", func(t *testing.T) {
		a, b := &Node{Label: "A"}, &Node{Label: "B"}
		a.Add(b)
		b.Add(a)
		a.Add(a)
		require.Equal(t, 1, a.ChildCount())
		require.Equal(t, 0, b.ChildCount())
		require.Nil(t, a.Parent())
	})
	t.Run("a tree root becomes a child", func(t *testing.T) {
		ctx, tr := listRig(t, rasm.Init(&Tree{}), 220, 180)
		a, b := &Node{Label: "A"}, &Node{Label: "B"}
		tr.SetRoots([]*Node{a, b})
		a.Add(b)
		require.Equal(t, []*Node{a}, tr.RootNodes())
		require.Same(t, a, b.Parent())
		ctx.Layout()
		require.Equal(t, 2, tr.RowCount())
	})
}

func TestTree_Selected(t *testing.T) {
	ctx, root, top, child := treeFixture(t)

	var changed *Node

	toggledName := ""
	toggledValue := false
	renamedName := ""
	tv := rasm.Init(&Tree{
		Roots:    []*Node{top},
		Rows:     6,
		Columns:  []string{"hide", "render"},
		OnChange: func(it *Node) { changed = it },
		OnToggle: func(it *Node, column string, value bool) {
			require.Same(t, top, it)

			toggledName, toggledValue = column, value
		},
		OnRename: func(it *Node, name string) {
			require.NotNil(t, it)

			renamedName = name
		},
	})
	root.Add(tv)

	require.Equal(t, "tree", tv.Type())
	require.Equal(t, 6, tv.Rows)
	require.Equal(t, 3, tv.RowCount())
	require.Nil(t, tv.Selected())
	require.Equal(t,
		[]icons.Icon{icons.HideOff(), icons.HideOn(), icons.RestrictRenderOff(), icons.RestrictRenderOn()},
		tv.ItemIcons)
	require.Equal(t, "payload", top.Data)

	require.Equal(t, 2, top.ChildCount())
	require.Equal(t, icons.MeshData(), top.Child(0).Icon)
	require.Equal(t, "Child", top.Child(0).Label)
	require.False(t, top.Child(1).IsExpanded())

	ctx.Deliver(tv, rasm.NewEvent(tv, rasm.EvToggle, top, 0, 1))
	require.Equal(t, "hide", toggledName)
	require.True(t, toggledValue)
	require.True(t, top.Toggles["hide"])

	ctx.Deliver(tv, rasm.NewEvent(tv, rasm.EvRename, nil, 1, 0))
	require.Equal(t, "Child", renamedName)
	require.Same(t, child, tv.Row(1))

	tv.Select(child)
	ctx.Deliver(tv, rasm.NewEvent(tv, rasm.EvChange, child, 1, 0))
	require.Same(t, child, changed)

	require.Equal(t, 0, tv.Select(top))
	require.Same(t, top, tv.Selected())
	require.Equal(t, -1, (*Tree)(nil).Select(top))

	t.Run("Custom columns", func(t *testing.T) {
		ok := false
		small := rasm.Init(&Tree{Columns: []string{"custom"}, OnChange: func(*Node) { ok = true }})
		require.Equal(t, []icons.Icon{icons.Checkmark(), icons.X()}, small.ItemIcons)
		ctx.Deliver(small, rasm.NewEvent(small, rasm.EvChange, nil, 0, 0))
		require.True(t, ok)
	})
}

func TestColName(t *testing.T) {
	require.Empty(t, colName([]string{"hide"}, -1), "expand is not a toggle column")
	require.Equal(t, "hide", colName([]string{"hide"}, 0))
	require.Equal(t, "3", colName([]string{"hide"}, 3))
}

func TestNode_Ref(t *testing.T) {
	item := &Node{Label: "child"}
	payload := []string{"external"}
	item.SetRef(payload)

	root := &Node{Label: "parent", Children: []*Node{item}}

	var toggled *Node

	tree := rasm.Init(&Tree{
		Roots:    []*Node{root},
		Columns:  []string{"hide"},
		OnToggle: func(it *Node, _ string, _ bool) { toggled = it },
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

func TestTree_Select(t *testing.T) {
	t.Run("Reject nonmembers", func(t *testing.T) {
		current := &Node{Label: "current"}
		tr := rasm.Init(&Tree{Roots: []*Node{current}, OnChange: func(*Node) { t.Fatal("unexpected change") }})
		s := coretest.New(tr, 220, 180)

		defer s.Close()

		foreign := &Node{Label: "outsider"}
		rasm.Init(&Tree{Roots: []*Node{foreign}})
		tr.Select(current)

		for _, invalid := range []*Node{foreign, {Label: "detached"}} {
			require.Equal(t, -1, tr.Select(invalid))
			require.Same(t, current, tr.Selected())
			require.InDelta(t, 0, tr.ScalarValue(), 0)

			text, ok := tr.ToText()
			require.True(t, ok)
			require.Equal(t, "current", text)
		}
	})

	child := &Node{Label: "child"}
	row := &Node{Label: "parent", Collapsed: true, Children: []*Node{child}}
	tree := rasm.Init(&Tree{Roots: []*Node{row}, OnChange: func(*Node) { t.Error("Select notified listeners") }})
	coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{tree}}))

	require.Equal(t, 0, tree.Select(row))
	require.Same(t, row, tree.Selected())
	require.Equal(t, -1, tree.Select(child))
	require.Same(t, child, tree.Selected())

	row.SetExpanded(true)
	require.InDelta(t, 1, tree.ScalarValue(), 0)
	require.Equal(t, -1, tree.Select(nil))
	require.Nil(t, tree.Selected())
}

func TestNode_SetExpanded(t *testing.T) {
	root := &Node{Label: "root", Children: []*Node{{Label: "a"}, {Label: "b"}, {Label: "c"}}}
	w := rasm.Init(&Tree{Roots: []*Node{root}, Rows: 2})
	s := coretest.New(w, 200, 60)

	defer s.Close()

	w.SetScroll(2)
	s.Frame()
	require.Positive(t, w.Scroll)

	root.SetExpanded(false)
	s.Frame()
	require.Zero(t, w.Scroll)
}

func TestTree_Reveal(t *testing.T) {
	t.Run("opening ancestors updates the active rename row", func(t *testing.T) {
		leaf := &Node{Label: "leaf"}
		branch := &Node{Label: "branch", Collapsed: true, Children: []*Node{leaf}}
		root := &Node{Label: "root", Collapsed: true, Children: []*Node{branch}}
		tr := rasm.Init(&Tree{Roots: []*Node{root, {Label: "last"}}})
		s := coretest.New(tr, 220, 180)

		defer s.Close()

		tr.BeginRename(1)
		tr.Reveal(leaf)
		require.Equal(t, 3, tr.RenameRow)
		require.Same(t, leaf, tr.Row(2))
	})

	t.Run("replacement fits viewport", func(t *testing.T) {
		roots := []*Node{{Label: "a"}, {Label: "b"}, {Label: "c"}, {Label: "d"}}
		tr := rasm.Init(&Tree{Roots: roots, Rows: 2})
		s := coretest.New(tr, 200, 60)

		defer s.Close()

		s.Frame()

		y := tr.RowY(0) + tr.RowHeight()/2
		tr.Reveal(roots[3])
		require.Equal(t, 2, tr.Scroll)

		tr.SetRoots(roots[:2])
		tr.Reveal(roots[1])
		require.Same(t, roots[1], tr.Selected())
		require.Zero(t, tr.Scroll)
		require.Equal(t, 0, tr.RowAt(y))
	})

	t.Run("nil receiver", func(t *testing.T) {
		require.NotPanics(t, func() { (*Tree)(nil).Reveal(nil) })
	})
	t.Run("nil receiver with detached child", func(t *testing.T) {
		child := &Node{Label: "child"}
		root := &Node{Label: "parent", Collapsed: true, Children: []*Node{child}}

		require.NotPanics(t, func() { (*Tree)(nil).Reveal(child) })
		require.False(t, root.IsExpanded())
	})

	child := &Node{Label: "child"}
	root := &Node{Label: "parent", Collapsed: true, Children: []*Node{child}}
	tree := rasm.Init(
		&Tree{Roots: []*Node{root}, Rows: 1, OnChange: func(*Node) { t.Error("Reveal notified listeners") }},
	)
	s := coretest.New(tree, 200, 30)

	defer s.Close()

	s.Frame()
	tree.Reveal(child)
	require.True(t, root.IsExpanded())
	require.Same(t, child, tree.Selected())
	require.Equal(t, 1, tree.Scroll)

	tree.Reveal(&Node{Label: "detached"})
	require.Same(t, child, tree.Selected())
	tree.Reveal(nil)
	require.Nil(t, tree.Selected())
	require.Equal(t, 1, tree.Scroll)
}

func TestTree_ClearSelection(t *testing.T) {
	ctx, root := coretest.A11yRig(t, &column.Column{})
	defer ctx.Free()

	tree := rasm.Init(&Tree{})

	rd := rasm.RendererOf(tree)
	rasm.Layout(tree, rd, rasm.Tight(150, float32(4*tree.RowPad()+4*tree.RowHeight()))).At(rd, 20, 140)

	r := &Node{Label: "Scene"}
	cam := &Node{Label: "Camera"}

	mesh := &Node{Label: "Mesh"}

	r.Add(cam)
	r.Add(mesh)
	tree.SetRoots([]*Node{r})
	root.Add(tree)

	nodes, _ := a11y.Tree(ctx, "")
	treeNode := coretest.A11yByRole(t, nodes, uint16(a11y.RoleTree))
	require.False(t, a11y.Action(ctx, &a11y.Request{ID: treeNode.ID, Action: a11y.SetValue, Num: 1}))
	require.Nil(t, tree.Selected())

	camItem := coretest.A11yByName(t, nodes, "Camera")
	require.Equal(t, uint16(a11y.RoleTreeItem), camItem.Role)
	require.True(t, a11y.Action(ctx, &a11y.Request{ID: camItem.ID, Action: a11y.Click}))
	require.Equal(t, cam, tree.Selected())
	require.InDelta(t, 1, tree.ScalarValue(), 0)
	tree.ClearSelection()
	require.Nil(t, tree.Selected())
}

func TestTree_A11yItem(t *testing.T) {
	ctx, root := coretest.A11yRig(t, &column.Column{})
	defer ctx.Free()

	parent := &Node{Label: "parent", Children: []*Node{{Label: "child"}}}
	tr := rasm.Init(&Tree{Roots: []*Node{parent}})

	rd := rasm.RendererOf(tr)
	rasm.Layout(tr, rd, rasm.Tight(150, 100)).At(rd, 0, 0)
	root.Add(tr)

	nodes, _ := a11y.Tree(ctx, "")
	branch := coretest.A11yByName(t, nodes, "parent")
	leaf := coretest.A11yByName(t, nodes, "child")
	require.Equal(t, uint16(1), branch.Level)
	require.Equal(t, uint16(2), leaf.Level)
	require.Equal(t, uint32(a11y.Expandable|a11y.Expanded), branch.Flags&(a11y.Expandable|a11y.Expanded))
	require.Zero(t, leaf.Flags&(a11y.Expandable|a11y.Expanded))
	require.False(t, a11y.Action(ctx, &a11y.Request{ID: leaf.ID, Action: a11y.Collapse}))
}

func TestTree_A11yDo(t *testing.T) {
	t.Run("reject expand after scrolling past the branch", func(t *testing.T) {
		ctx, root := coretest.A11yRig(t, &column.Column{})
		defer ctx.Free()

		alpha := &Node{Label: "Alpha", Collapsed: true, Children: []*Node{{Label: "a"}}}
		beta := &Node{Label: "Beta", Collapsed: true, Children: []*Node{{Label: "b"}}}
		tr := rasm.Init(&Tree{
			Roots: []*Node{alpha, beta},
			OnToggle: func(node *Node, _ string, _ bool) {
				t.Errorf("unexpected toggle of %q", node.Label)
			},
		})

		rd := rasm.RendererOf(tr)
		rasm.Layout(tr, rd, rasm.Tight(150, float32(tr.Top()+tr.RowPad()+tr.RowHeight()))).At(rd, 0, 0)
		root.Add(tr)

		nodes, _ := a11y.Tree(ctx, "")
		id := coretest.A11yByName(t, nodes, "Alpha").ID

		tr.SetScroll(1)
		require.Equal(t, 1, tr.Scroll)
		require.False(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.Expand}))
		require.False(t, beta.IsExpanded())
	})

	t.Run("collapse follows a reordered branch", func(t *testing.T) {
		ctx, root := coretest.A11yRig(t, &column.Column{})
		defer ctx.Free()

		alpha := &Node{Label: "Alpha", Children: []*Node{{Label: "a"}}}
		beta := &Node{Label: "Beta", Children: []*Node{{Label: "b"}}}
		tr := rasm.Init(&Tree{Roots: []*Node{alpha, beta}})

		layoutRD := rasm.RendererOf(tr)
		rasm.Layout(tr, layoutRD, rasm.Tight(150, float32(tr.Top()+tr.RowPad()+4*tr.RowHeight()))).At(layoutRD, 0, 0)
		root.Add(tr)

		nodes, _ := a11y.Tree(ctx, "")
		id := coretest.A11yByName(t, nodes, "Alpha").ID

		tr.SetRoots([]*Node{beta, alpha})
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.Collapse}))
		require.False(t, alpha.IsExpanded())
		require.True(t, beta.IsExpanded())
	})

	ctx, root := coretest.A11yRig(t, &column.Column{})
	defer ctx.Free()

	child := &Node{Label: "child", Collapsed: true, Children: []*Node{{Label: "leaf"}}}
	parent := &Node{Label: "parent", Children: []*Node{child}}

	var toggles []bool

	tr := rasm.Init(&Tree{
		Roots: []*Node{parent, {Label: "last"}},
		OnToggle: func(node *Node, column string, expanded bool) {
			require.Same(t, child, node)
			require.Empty(t, column)

			toggles = append(toggles, expanded)
		},
	})

	rd := rasm.RendererOf(tr)
	rasm.Layout(tr, rd, rasm.Tight(150, float32(tr.Top()+tr.RowPad()+2*tr.RowHeight()))).At(rd, 0, 0)
	root.Add(tr)
	tr.SetScroll(1)

	nodes, _ := a11y.Tree(ctx, "")
	branch := coretest.A11yByName(t, nodes, "child")
	require.Equal(t, uint16(2), branch.Level)
	require.Equal(t, uint32(a11y.Expandable), branch.Flags&(a11y.Expandable|a11y.Expanded))
	require.True(t, a11y.Action(ctx, &a11y.Request{ID: branch.ID, Action: a11y.Expand}))

	nodes, _ = a11y.Tree(ctx, "")
	require.Equal(t, uint16(3), coretest.A11yByName(t, nodes, "leaf").Level)

	branch = coretest.A11yByName(t, nodes, "child")
	require.True(t, a11y.Action(ctx, &a11y.Request{ID: branch.ID, Action: a11y.Collapse}))
	require.False(t, child.IsExpanded())
	require.Nil(t, tr.Selected())
	require.Equal(t, []bool{true, false}, toggles)
}

func listRig(t *testing.T, n *Tree, w, h int) (*rasm.Context, *Tree) {
	t.Helper()
	require.NotNil(t, n)

	ctx := rasm.NewContext(n)

	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ctx, n
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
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

func treeFixture(t *testing.T) (context *rasm.Context, parent *column.Column, branch, leaf *Node) {
	t.Helper()

	root := rasm.Init(&column.Column{})
	ctx := coretest.Bind(root)
	child := &Node{Label: "Child", Icon: icons.MeshData()}
	top := &Node{Label: "Top", Data: "payload", Children: []*Node{child, {Label: "Leaf", Collapsed: true}}}

	return ctx, root, top, child
}

func brightPixels(r *gpu.Raster, bandX, ind, y0, y1 int) int {
	n := 0

	for y := y0; y < y1; y++ {
		for x := bandX; x < bandX+ind; x++ {
			px := pixel(r, x, y)
			if px&0xFF > 120 {
				n++
			}
		}
	}

	return n
}
