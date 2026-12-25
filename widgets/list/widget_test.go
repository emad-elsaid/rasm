// SPDX-License-Identifier: GPL-3.0-or-later

package list

import (
	"image"
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/stretchr/testify/require"
)

func listRig(t *testing.T, n *List, items []string, w, h int) (*rasm.Context, *List) {
	t.Helper()
	require.NotNil(t, n)
	n.SetItems(items)

	ctx := rasm.NewContext(n)

	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ctx, n
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestNew(t *testing.T) {
	t.Run("ListMeasureRowsAndHeaders", func(t *testing.T) {
		rd := rasm.NewRenderer()
		l := New(nil, 0, Opt{})
		require.NotNil(t, l)

		w, h := rasm.Natural(l, rd)
		require.InDelta(t, 8*rasm.Unit(), w, 0)
		require.InDelta(t, 5*l.RowHeight()+2*Pad(), h, 0)

		l.SetRows(3)

		_, h = rasm.Natural(l, rd)
		require.InDelta(t, 3*l.RowHeight()+2*Pad(), h, 0)

		l.SetHeaders([]string{"Name", "Kind"})

		_, h = rasm.Natural(l, rd)
		require.InDelta(t, 3*l.RowHeight()+2*Pad()+rasm.Unit(), h, 0)
		require.Equal(t, rasm.Unit(), l.HeaderHeight())
	})

	t.Run("ListSelectionKeyboardAndWheel", func(t *testing.T) {
		ctx, l := listRig(t, New(nil, 0, Opt{}), []string{
			"Alpha", "Beta", "Gamma", "Delta", "Epsilon",
			"Zeta", "Eta", "Theta", "Iota", "Kappa",
		}, 200, 140)
		require.Len(t, l.Items, 10)

		var changes []float64

		l.On = func(e rasm.Event) {
			if c, ok := e.(rasm.ChangeEvent); ok {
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
		row := rasm.Pixels(l.X+Pad(), l.RowY(3), l.W-2*Pad(), l.RowHeight())
		ctx.Press(row.Min.X+30, row.Min.Y+row.Dy()/2, 0)
		ctx.Release(row.Min.X+30, row.Min.Y+row.Dy()/2, 0)
		require.InDelta(t, 3, l.Value, 0)

		// wheel scrolls without moving the selection; input.Ctrl+wheel steps it
		require.Equal(t, 1, ctx.Wheel(100, 60, -1, 0))
		require.Equal(t, 1, l.Scroll)
		require.InDelta(t, 3, l.Value, 0)
		require.Equal(t, 1, ctx.Wheel(100, 60, 1, 0))
		require.Equal(t, 0, l.Scroll)
		ctx.ScrollPx(100, 60, -1, -5, 0)
		require.Equal(t, 1, l.Scroll)

		l.Scroll = 0

		require.Equal(t, 1, ctx.Wheel(100, 60, 1, input.Ctrl))
		require.InDelta(t, 2, l.Value, 0)
	})

	t.Run("ListItemIcons", func(t *testing.T) {
		// A list without a row-icon callback keeps its shared item icons.
		list := New(nil, 0, Opt{})
		list.SetIcons([]icons.Icon{icons.Add(), icons.Add()})
		require.Len(t, list.ItemIcons, 2)
		require.Equal(t, icons.Add(), list.ItemIcon(0))
	})

	t.Run("OwnedListProperties", func(t *testing.T) {
		list := New(nil, 0, Opt{})
		require.Equal(t, -1, list.RenameRow)
		list.SetSelMode(2)
		require.Equal(t, 2, list.SelectionMode())

		list.RenameRow = 4
		require.Equal(t, 4, list.RenameRow)
	})

	t.Run("ListKeepsValue", func(t *testing.T) {
		// List and grid indices clamp at zero.
		require.Equal(t, 0, int(New([]string{"a", "b"}, -1, Opt{}).Value))
		require.Equal(t, 7, int(New([]string{"a"}, 7, Opt{}).Value),
			"the toolkit clamps on interaction, not in the constructor")
	})

	t.Run("A11yScrolledListBounds", func(t *testing.T) {
		ctx, root := a11yRig()
		list := New(nil, 0, Opt{})

		list.X, list.Y, list.W = 0, 0, 100
		list.H = 2*Pad() + 2*list.RowHeight()
		list.Scroll = 1
		list.Items = []string{"R0", "R1", "R2", "R3"}
		list.Value = 1
		root.Add(list)

		nodes, _ := a11y.Tree(ctx, "")
		row1 := a11yByName(t, nodes, "R1")
		row2 := a11yByName(t, nodes, "R2")
		require.InDelta(t, float32(list.RowY(1)), row1.Y, 0)
		require.InDelta(t, float32(list.RowY(2)), row2.Y, 0)
		require.GreaterOrEqual(t, row1.Y, float32(list.Y))

		require.LessOrEqual(t, row2.Y+row2.H, float32(list.Y+list.H))
		require.InDelta(t, float32(list.W-list.BarWidth()), row1.W, 0)
		require.Equal(t, -1, a11yIndexOfName(nodes, "R0"))
		require.Equal(t, -1, a11yIndexOfName(nodes, "R3"))
	})
}

func TestScroll(t *testing.T) {
	t.Run("ListScrollViewFractions", func(t *testing.T) {
		_, l := listRig(
			t,
			New(nil, 0, Opt{}),
			[]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"},
			200,
			140,
		)
		vis := l.VisibleRows()
		require.Equal(t, 6, vis)

		rasm.ViewMoveTo(l, 0, 0.5)
		require.Equal(t, 6, l.Scroll)

		first, last := rasm.ViewFractions(l, 0)
		require.InDelta(t, 0.5, first, 0.01)
		require.InDelta(t, 1.0, last, 0.01)

		_, visible, total := rasm.ViewUnits(l, 0)
		require.Equal(t, 12, total)
		require.Equal(t, vis, visible)

		rasm.ViewScroll(l, 0, -3)
		require.Equal(t, 3, l.Scroll)
		rasm.ViewMoveTo(l, 0, 1) // clamps to total-visible
		require.Equal(t, 6, l.Scroll)
	})

	t.Run("ListViewMappingAndCallbacks", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		changed, renamed := -1, -1
		name := ""
		lv := New([]string{"One", "Two"}, 1, Opt{
			Rows:     3,
			Icons:    []icons.Icon{icons.File(), icons.FileFolder()},
			OnChange: func(i int) { changed = i },
			OnRename: func(i int, text string) { renamed, name = i, text },
		})
		root.Add(lv)

		require.Equal(t, "list", lv.Type())
		require.Equal(t, []string{"One", "Two"}, lv.Items)
		require.Equal(t, 3, lv.Rows)
		require.Equal(t, []icons.Icon{icons.File(), icons.FileFolder()}, lv.ItemIcons)
		require.Equal(t, 1, int(lv.Value))
		require.Zero(t, Scroll(lv))
		require.False(t, Editing(lv))

		lv.SetValue(0)
		require.Equal(t, 0, changed)
		ctx.Deliver(lv, rasm.NewEvent(lv, rasm.EvRename, nil, 1, 0))
		require.Equal(t, 1, renamed)
		require.Equal(t, "Two", name)

		def := New(nil, 0, Opt{})
		require.Equal(t, 5, def.Rows)
	})
}

func TestList_ClearMarks(t *testing.T) {
	ctx, l := listRig(t, New(nil, 0, Opt{}), []string{"a", "b", "c", "d", "e"}, 200, 140)
	l.SetSelMode(1)

	ctx.Motion(100, 20, 0)

	row1 := rasm.Pixels(l.X+Pad(), l.RowY(1), l.W-2*Pad(), l.RowHeight())
	row3 := rasm.Pixels(l.X+Pad(), l.RowY(3), l.W-2*Pad(), l.RowHeight())
	click := func(r image.Rectangle) {
		l.Press(&input.Event{X: r.Min.X + 30, Y: r.Min.Y + r.Dy()/2})
	}
	click(row1)
	require.True(t, l.Marked(1))
	click(row3)
	require.True(t, l.Marked(3))
	require.True(t, l.Marked(1)) // multiple: the first stays
	// a second click toggles the mark off
	click(row3)
	require.False(t, l.Marked(3))

	// the mark properties
	l.SetMark(4, true)
	require.True(t, l.Marked(4))
	l.ClearMarks()
	require.False(t, l.Marked(1))
	require.False(t, l.Marked(4))
}

func TestModel_Text(t *testing.T) {
	ctx, l := listRig(t, New(nil, 0, Opt{}), []string{"Alpha", "Beta"}, 200, 100)

	var renamed []float64

	l.On = func(e rasm.Event) {
		if r, ok := e.(rasm.RenameEvent); ok {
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
	require.Equal(t, "Renamed", l.Items[0])
	require.Equal(t, []float64{0}, renamed)

	require.Zero(t, l.Value)

	text, ok := l.ToText()
	require.True(t, ok)
	require.Equal(t, "Renamed", text)
}

func TestList_SetMark(t *testing.T) {
	_, l := listRig(t, New(nil, 0, Opt{}), []string{"one"}, 220, 180)

	const last = math.MaxInt

	l.SetMark(0, true)
	l.SetMark(last, true)
	l.SetMark(1<<20, true)
	require.True(t, l.Marked(last))
	require.True(t, l.Marked(1<<20))
	require.Len(t, l.Marks, 1)

	l.SetMark(2, true)
	l.SetItems([]string{"one", "two", "three"})
	l.SetMark(1, true)
	require.True(t, l.Marked(2))
	l.SetMark(2, false)
	require.False(t, l.Marked(2))
	l.SetMark(last, false)
	require.False(t, l.Marked(last))
	l.ClearMarks()

	require.False(t, l.Marked(0))
	require.False(t, l.Marked(1<<20))
}

func TestViewItems(t *testing.T) {
	t.Run("ListViewHeaderClickAndRowIcons", func(t *testing.T) {
		ctx, l := listRig(t, New(nil, 0, Opt{}), []string{"Alpha", "Beta"}, 220, 140)

		l.ItemIcons = []icons.Icon{icons.ObjectData(), {}}
		l.SetHeaders([]string{"Name", "Size"})
		ctx.Layout()

		var clicks []float64

		ctx.Tap = func(e rasm.Event) {
			if c, ok := e.(rasm.ClickEvent); ok {
				clicks = append(clicks, c.Index)
			}
		}

		xs := Columns(2, l.X+Pad(), l.W-2*Pad()-l.BarWidth())
		y := l.Y + Pad() + rasm.Unit()/2
		ctx.Press(xs[1]+10, y, 0)

		require.Equal(t, []float64{1}, clicks)

		// header row clicks are not row selections
		require.InDelta(t, 0, l.Value, 0)
	})

	t.Run("A11yListAndTreeItems", func(t *testing.T) {
		ctx, root := a11yRig()

		list := New(nil, 0, Opt{})

		list.X, list.Y, list.W = 20, 30, 120
		list.H = 2*Pad() + 2*list.RowHeight() // exactly two rows in view
		list.Items = []string{"Alpha", "Beta", "Gamma"}
		list.Value = 1
		root.Add(list)

		nodes, _ := a11y.Tree(ctx, "")
		require.Equal(t, uint16(rasm.RoleListBox), a11yByRole(t, nodes, uint16(rasm.RoleListBox)).Role)

		// only the rows in view, with their row geometry
		var rows []rasm.A11yNode

		for _, n := range nodes {
			if n.Role == rasm.RoleListBoxOption {
				rows = append(rows, n)
			}
		}

		require.Len(t, rows, 2)

		for i, name := range []string{"Alpha", "Beta"} {
			item := a11yByName(t, nodes, name)
			require.Equal(t, uint16(rasm.RoleListBoxOption), item.Role)
			require.InDelta(t, float32(list.X), item.X, 0)
			require.InDelta(t, float32(list.RowY(i)), item.Y, 0)
			require.InDelta(t, float32(list.W-list.BarWidth()), item.W, 0)
			require.InDelta(t, float32(list.RowHeight()), item.H, 0)
			require.NotZero(t, item.Flags&rasm.A11ySelectable)

			if i == 1 {
				require.NotZero(t, item.Flags&rasm.A11ySelected)
			}
		}

		require.Equal(t, -1, a11yIndexOfName(nodes, "Gamma")) // out of view

		alpha := a11yByName(t, nodes, "Alpha")
		require.True(t, a11y.Action(ctx, &rasm.A11yRequest{ID: alpha.ID, Action: rasm.A11yClick}))
		require.InDelta(t, 0.0, list.Value, 0)
	})
}

func TestModel_DrawRow(t *testing.T) {
	t.Run("ListDrawSelectedAndHoverPixels", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 240, 140)

		l := New(nil, 0, Opt{})

		l.Items = []string{"Alpha", "Beta", "Gamma"}

		ctx := rasm.NewContext(l)

		ctx.WinW, ctx.WinH = 240, 140
		ctx.Layout()
		rasm.DrawTree(l, rd)

		row := rasm.Pixels(l.X+Pad(), l.RowY(0), l.W-2*Pad(), l.RowHeight())
		sel := pixel(r, row.Max.X-12, row.Min.Y+row.Dy()/2)
		require.Equal(t, uint32(0x4772B3), sel, "the selected row fills with inner_sel")

		row1 := rasm.Pixels(l.X+Pad(), l.RowY(1), l.W-2*Pad(), l.RowHeight())
		plain := pixel(r, row1.Max.X-12, row1.Min.Y+row1.Dy()/2)

		ctx.Hover = &l.Base
		l.Hot = 1
		rasm.DrawTree(l, rd)

		hot := pixel(r, row1.Max.X-12, row1.Min.Y+row1.Dy()/2)
		require.NotEqual(t, plain, hot, "the hovered row tints")

		// a disabled list halves the text alpha only: the selected fill stays
		l.SetEnabled(false)
		rasm.DrawTree(l, rd)
		require.Equal(t, uint32(0x4772B3), pixel(r, row.Max.X-12, row.Min.Y+row.Dy()/2))
	})

	t.Run("ListDrawTextInk", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 240, 120)

		l := New(nil, 0, Opt{})

		l.Items = []string{"MMMM"}

		ctx := rasm.NewContext(l)

		ctx.WinW, ctx.WinH = 240, 120
		ctx.Layout()
		rasm.DrawTree(l, rd)

		y0 := l.RowY(0)
		bright := 0

		for y := y0; y < y0+l.RowHeight(); y++ {
			for x := l.X + Pad(); x < l.X+Pad()+int(rd.TextWidth("MMMM", false)); x++ {
				if pixel(r, x, y)&0xFF > 170 {
					bright++
				}
			}
		}

		require.Greater(t, bright, 5, "the list draws its item labels")
	})
}

func a11yRig() (*rasm.Context, *column.Column) {
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	a11y.Install(ctx)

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

func a11yIndexOfName(nodes []rasm.A11yNode, name string) int {
	for i := range nodes {
		if nodes[i].Name == name {
			return i
		}
	}

	return -1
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

func TestChoiceItems_SetItems(t *testing.T) {
	t.Run("SilentlyClampsNumericRange", func(t *testing.T) {
		w := &struct {
			rasm.Base
			ChoiceItems
			number.NumericRange
		}{}
		rasm.InitBase(w, &w.ChoiceItems, &w.NumericRange)
		w.SetValue(4)
		require.InDelta(t, 4, w.Value, 0)

		w.OnChange = func() { t.Error("SetItems notified a value change") }
		w.SetItems([]string{"A", "B"})
		require.InDelta(t, 1, w.Value, 0)
	})

	t.Run("SetItemsStalesAncestors", func(t *testing.T) {
		n := New(nil, 0, Opt{})
		root := column.New(column.Opt{}, n)
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(240, 100)
		require.False(t, ctx.LayoutDirty)
		n.SetItems([]string{"x"})
		require.True(t, ctx.LayoutDirty)
	})

	t.Run("ChoiceListsCopyInputs", func(t *testing.T) {
		w := New(nil, 0, Opt{})
		items := []string{"Open", "Save"}
		w.SetItems(items)

		items[0] = ""

		require.Equal(t, []string{"Open", "Save"}, w.Items)

		w.SetValueSilent(1)
		w.SetItems(nil)
		require.Empty(t, w.Items)
		require.Zero(t, w.Value)
	})
}

func TestIconItems_SetIcons(t *testing.T) {
	w := New(nil, 0, Opt{})
	input := []icons.Icon{icons.Add(), {}, icons.Remove()}
	w.SetIcons(input)

	input[0] = icons.Icon{}

	require.Equal(t, icons.Add(), w.ItemIconAt(0))
	require.Equal(t, icons.Remove(), w.ItemIconAt(2))

	for _, i := range []int{-1, 1, 3} {
		require.True(t, w.ItemIconAt(i).IsZero())
	}
}
