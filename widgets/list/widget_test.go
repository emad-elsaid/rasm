// SPDX-License-Identifier: GPL-3.0-or-later

package list

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestList_Init(t *testing.T) {
	t.Run("Icons", func(t *testing.T) {
		w := rasm.Init(&List{})
		items := []icons.Icon{icons.Add(), {}, icons.Remove()}
		w.SetIcons(items)

		items[0] = icons.Icon{}

		require.Equal(t, icons.Add(), w.ItemIconAt(0))
		require.Equal(t, icons.Remove(), w.ItemIconAt(2))

		for _, i := range []int{-1, 1, 3} {
			require.True(t, w.ItemIconAt(i).IsZero())
		}
	})

	t.Run("ListMeasureRowsAndHeaders", func(t *testing.T) {
		rd := rasm.NewRenderer()
		l := rasm.Init(&List{})
		require.NotNil(t, l)

		w, h := rasm.Natural(l, rd)
		require.InDelta(t, 8*rasm.Unit(), w, 0)
		require.InDelta(t, 5.3*rd.LayoutUnit(), h, 0.0001)

		l.SetRows(3)

		_, h = rasm.Natural(l, rd)
		require.InDelta(t, 3.3*rd.LayoutUnit(), h, 0.0001)

		l.SetHeaders([]string{"Name", "Kind"})

		_, h = rasm.Natural(l, rd)
		require.InDelta(t, 4.3*rd.LayoutUnit(), h, 0.0001)
		require.Equal(t, rasm.Unit(), l.HeaderHeight())
	})

	t.Run("large font rows and header", func(t *testing.T) {
		l := rasm.Init(&List{})
		l.SetHeaders([]string{"Name"})
		l.SetItems([]string{"one", "two", "three"})

		s := coretest.New(l, 300, 240)

		defer s.Close()

		s.Ctx.SetFontSize(40)
		s.Frame()

		rd := s.Ctx.RD
		require.Greater(t, l.RowHeight(), rd.Unit())
		require.GreaterOrEqual(t, float32(l.RowHeight()), rd.LineHeight())
		require.Equal(t, l.RowHeight(), l.HeaderHeight())
		require.Equal(t, 1, l.RowAt(l.RowY(1)+l.RowHeight()/2))

		width, height := rasm.Natural(l, rd)
		require.InDelta(t, 8*rd.LayoutUnit(), width, 0)
		require.InDelta(t, float32(l.Rows+1)*rd.RowHeight()+0.3*rd.LayoutUnit(), height, 0.001)
	})

	t.Run("natural height fits requested rows", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			scale  float32
			font   float32
			header bool
		}{
			{"fractional row", 1.25, 16, false},
			{"padding shortage", 1.375, 16, false},
			{"large font and header", 1.375, 40, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				l := rasm.Init(&List{Items: make([]string, 5)})
				if tc.header {
					l.SetHeaders([]string{"Name"})
				}

				s := coretest.New(l, 300, 300)
				defer s.Close()

				s.Ctx.SetScale(tc.scale)
				s.Ctx.SetFontSize(tc.font)
				s.Ctx.Layout()

				width, height := rasm.Natural(l, s.Ctx.RD)
				s.Ctx.Configure(int(math.Round(float64(width))), int(math.Round(float64(height))))
				require.Equal(t, 5, l.VisibleRows())
				require.Zero(t, l.BarWidth())

				l.SetItems(make([]string, 6))
				s.Ctx.Layout()
				require.Equal(t, 5, l.VisibleRows())
				require.Positive(t, l.BarWidth())
			})
		}
	})

	t.Run("ListSelectionKeyboardAndWheel", func(t *testing.T) {
		ctx, l := listRig(t, rasm.Init(&List{}), []string{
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
		require.InDelta(t, 1, l.ScalarValue(), 0)
		require.Equal(t, 1, ctx.Key("", "Down", 0))
		require.InDelta(t, 2, l.ScalarValue(), 0)
		require.Equal(t, 1, ctx.Key("", "Up", 0))
		require.InDelta(t, 1, l.ScalarValue(), 0)

		require.Equal(t, 1, ctx.Key("", "End", 0))
		require.InDelta(t, 9, l.ScalarValue(), 0)
		require.Equal(t, 1, ctx.Key("", "Home", 0))
		require.InDelta(t, 0, l.ScalarValue(), 0)
		require.Equal(t, []float64{1, 2, 1, 9, 0}, changes)

		// a click selects the row under the pointer
		row := rasm.Pixels(l.X+l.RowPad(), l.RowY(3), l.W-2*l.RowPad(), l.RowHeight())
		ctx.Press(row.Min.X+30, row.Min.Y+row.Dy()/2, 0)
		ctx.Release(row.Min.X+30, row.Min.Y+row.Dy()/2, 0)
		require.InDelta(t, 3, l.ScalarValue(), 0)

		// wheel scrolls without moving the selection; input.Ctrl+wheel steps it
		require.Equal(t, 1, ctx.Wheel(100, 60, -1, 0))
		require.Equal(t, 1, l.Scroll)
		require.InDelta(t, 3, l.ScalarValue(), 0)
		require.Equal(t, 1, ctx.Wheel(100, 60, 1, 0))
		require.Equal(t, 0, l.Scroll)
		ctx.ScrollPx(100, 60, -1, -5, 0)
		require.Equal(t, 1, l.Scroll)

		l.Scroll = 0

		require.Equal(t, 1, ctx.Wheel(100, 60, 1, input.Ctrl))
		require.InDelta(t, 2, l.ScalarValue(), 0)
	})

	t.Run("OwnedListProperties", func(t *testing.T) {
		list := rasm.Init(&List{})
		require.Equal(t, -1, list.HoveredIndex())
		require.Equal(t, -1, list.RenameRow)
		list.SetSelMode(2)
		require.Equal(t, 2, list.SelectionMode())

		list.RenameRow = 4
		require.Equal(t, 4, list.RenameRow)
	})

	t.Run("bounded selection", func(t *testing.T) {
		require.InDelta(t, -1, rasm.Init(&List{}).ScalarValue(), 0)
		require.InDelta(t, -1, rasm.Init(&List{Items: []string{"a", "b"}, Value: -1}).ScalarValue(), 0)
		require.InDelta(t, 0, rasm.Init(&List{Items: []string{"a"}, Value: 7}).ScalarValue(), 0)
	})

	t.Run("A11yScrolledListBounds", func(t *testing.T) {
		ctx, root := coretest.A11yRig(t, &column.Column{})
		defer ctx.Free()

		list := rasm.Init(&List{Items: []string{"R0", "R1", "R2", "R3"}, Value: 1})

		list.X, list.Y, list.W = 0, 0, 100
		list.H = 2*list.RowPad() + 2*list.RowHeight()
		list.Scroll = 1
		root.Add(list)

		nodes, _ := a11y.Tree(ctx, "")
		row1 := coretest.A11yByName(t, nodes, "R1")
		row2 := coretest.A11yByName(t, nodes, "R2")
		require.InDelta(t, float32(list.RowY(1)), row1.Y, 0)
		require.InDelta(t, float32(list.RowY(2)), row2.Y, 0)
		require.GreaterOrEqual(t, row1.Y, float32(list.Y))

		require.LessOrEqual(t, row2.Y+row2.H, float32(list.Y+list.H))
		require.InDelta(t, float32(list.W-list.BarWidth()), row1.W, 0)
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "R0"))
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "R3"))
	})
}

func TestScroll(t *testing.T) {
	t.Run("ScrollIntoView after replacement", func(t *testing.T) {
		_, l := listRig(t, rasm.Init(&List{Rows: 2}), []string{"a", "b", "c", "d"}, 200, 60)
		y := l.RowY(0) + l.RowHeight()/2
		l.SetValue(9)
		l.ScrollIntoView()
		require.Equal(t, 2, l.Scroll)
		require.Equal(t, 2, l.RowAt(y))
		require.InDelta(t, 3, l.ScalarValue(), 0)

		l.SetItems([]string{"a", "b"})
		l.ScrollIntoView()
		require.Zero(t, l.Scroll)
		require.Equal(t, 0, l.RowAt(y))
		require.InDelta(t, 1, l.ScalarValue(), 0)
	})

	t.Run("ScrollRowIntoView when replacement fits viewport", func(t *testing.T) {
		_, l := listRig(t, rasm.Init(&List{Rows: 2}), []string{"a", "b", "c", "d"}, 200, 60)
		y := l.RowY(0) + l.RowHeight()/2
		l.ScrollRowIntoView(3)
		require.Equal(t, 2, l.Scroll)

		l.SetItems([]string{"a", "b"})
		l.ScrollRowIntoView(1)
		require.Zero(t, l.Scroll)
		require.Equal(t, 0, l.RowAt(y))
	})

	t.Run("ScrollRowIntoView preserves selection and ignores invalid rows", func(t *testing.T) {
		_, l := listRig(t, rasm.Init(&List{Rows: 2}), []string{"a", "b", "c", "d"}, 200, 60)
		l.SetValueSilent(0)

		y := l.RowY(0) + l.RowHeight()/2
		l.ScrollRowIntoView(9)
		require.Equal(t, 0, l.RowAt(y))
		require.Zero(t, l.Scroll)

		l.ScrollRowIntoView(3)
		require.Equal(t, 2, l.Scroll)
		l.ScrollRowIntoView(-1)
		require.Equal(t, 2, l.Scroll)
		l.ScrollIntoView()
		require.Zero(t, l.Scroll)
	})

	t.Run("ListScrollViewFractions", func(t *testing.T) {
		_, l := listRig(
			t,
			rasm.Init(&List{}),
			[]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"},
			200,
			2*rasm.Pad()+6*rasm.Unit(),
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
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		changed, renamed := -1, -1
		name := ""
		lv := rasm.Init(&List{
			Items:     []string{"One", "Two"},
			Value:     1,
			Rows:      3,
			ItemIcons: []icons.Icon{icons.File(), icons.FileFolder()},
			OnChange:  func(i int) { changed = i },
			OnRename:  func(i int, text string) { renamed, name = i, text },
		})
		root.Add(lv)

		require.Equal(t, "list", lv.Type())
		require.Equal(t, []string{"One", "Two"}, lv.Items)
		require.Equal(t, 3, lv.Rows)
		require.Equal(t, []icons.Icon{icons.File(), icons.FileFolder()}, lv.ItemIcons)
		require.Equal(t, 1, int(lv.ScalarValue()))
		require.Zero(t, Scroll(lv))
		require.False(t, Editing(lv))

		lv.SetValue(0)
		require.Equal(t, 0, changed)
		ctx.Deliver(lv, rasm.NewEvent(lv, rasm.EvRename, nil, 1, 0))
		require.Equal(t, 1, renamed)
		require.Equal(t, "Two", name)

		def := rasm.Init(&List{})
		require.Equal(t, 5, def.Rows)
	})
}

func TestList_SetValue(t *testing.T) {
	var changes []int

	w := rasm.Init(&List{Items: []string{"A", "B"}, OnChange: func(i int) { changes = append(changes, i) }})
	s := coretest.New(w, 320, 160)

	defer s.Close()

	s.Frame()

	w.SetValueSilent(500)
	require.InDelta(t, 1, w.ScalarValue(), 0)
	w.SetValueSilent(-1)
	require.InDelta(t, -1, w.ScalarValue(), 0)
	require.Empty(t, changes)

	w.SetValue(500)
	w.SetValue(2)
	w.SetValue(-20)
	w.SetValue(0.5)
	w.SetValue(math.NaN())
	require.InDelta(t, -1, w.ScalarValue(), 0)

	w.SetItems(nil)
	w.SetValue(0)
	require.Zero(t, w.A11yDo(0, a11y.Click))
	require.Equal(t, []int{1, -1, 1, -1}, changes)
}

func TestList_ClearSelection(t *testing.T) {
	var changes []int

	w := rasm.Init(&List{Items: []string{"A", "B", "C"}, OnChange: func(i int) { changes = append(changes, i) }})
	s := coretest.New(w, 320, 160)

	defer s.Close()

	s.Frame()

	w.SetMark(1, true)
	w.ClearSelection()
	require.True(t, w.Marked(1))
	require.Empty(t, changes)
	require.InDelta(t, -1, w.ScalarValue(), 0)

	s.Click(w.X+20, w.RowY(2)+w.RowHeight()/2, 0)
	require.InDelta(t, 2, w.ScalarValue(), 0)
	require.True(t, s.Ctx.History.Undo())
	require.InDelta(t, -1, w.ScalarValue(), 0)

	for i := range w.Items {
		var row a11y.Node

		require.True(t, w.A11yItem(i, &row))
		require.Zero(t, row.Flags&a11y.Selected)
	}

	require.True(t, s.Ctx.History.Redo())
	require.InDelta(t, 2, w.ScalarValue(), 0)
	require.True(t, w.Marked(1))
	require.Equal(t, []int{2, -1, 2}, changes)
}

func TestModel_ResetMarks(t *testing.T) {
	ctx, l := listRig(t, rasm.Init(&List{}), []string{"a", "b", "c", "d", "e"}, 200, 140)
	l.SetSelMode(1)

	ctx.Motion(100, 20, 0)

	row1 := rasm.Pixels(l.X+l.RowPad(), l.RowY(1), l.W-2*l.RowPad(), l.RowHeight())
	row3 := rasm.Pixels(l.X+l.RowPad(), l.RowY(3), l.W-2*l.RowPad(), l.RowHeight())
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
	t.Run("rename placement without paint", func(t *testing.T) {
		w := rasm.Init(&List{Items: append([]string{strings.Repeat("abcdefghij", 6)}, make([]string, 20)...)})
		s := coretest.New(w, 100, 100)

		defer s.Close()

		s.Frame()
		w.BeginRename(0)
		s.Ctx.Layout()
		require.Positive(t, w.Edit.Scroll)
		require.True(t, w.Ime().CandValid)

		scroll := w.Edit.Scroll

		s.Frame()
		require.InDelta(t, scroll, w.Edit.Scroll, 1e-6)
		w.SetScroll(10)
		s.Ctx.Layout()
		require.False(t, w.Ime().CandValid)
		w.SetScroll(0)
		s.Ctx.Layout()
		require.True(t, w.Ime().CandValid)

		w.RenameRow = len(w.Items)
		w.PlaceIME(rasm.RendererOf(w))
		require.False(t, w.Ime().CandValid)
	})

	t.Run("inline rename keeps a long caret visible", func(t *testing.T) {
		w := rasm.Init(&List{Items: []string{"Alpha"}})
		s := coretest.New(w, 120, 100)

		defer s.Close()

		s.Ctx.Motion(60, 20, 0)
		s.Key("", "F2", 0)
		s.Key("A name much wider than this list", "", 0)
		s.Frame()
		require.NotNil(t, w.Edit)
		require.True(t, w.Edit.Ime.CaretValid)
		require.Positive(t, w.Edit.Scroll)
		require.Less(t, w.Edit.Ime.CaretX, w.X+w.W)
		require.Equal(t, w.RowY(0), w.Edit.Ime.CaretY)
	})

	ctx, l := listRig(t, rasm.Init(&List{}), []string{"Alpha", "Beta"}, 200, 100)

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

	require.Zero(t, l.ScalarValue())

	text, ok := l.ToText()
	require.True(t, ok)
	require.Equal(t, "Renamed", text)
}

func TestModel_Mark(t *testing.T) {
	_, l := listRig(t, rasm.Init(&List{}), []string{"one"}, 220, 180)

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

func TestList_SetItems(t *testing.T) {
	t.Run("replacement retires accessibility IDs", func(t *testing.T) {
		w := rasm.Init(&List{Items: []string{"Alpha", "Beta"}, Value: 1})
		s := coretest.New(w, 320, 100)

		defer s.Close()

		a11y.Install(s.Ctx)
		s.Frame()

		nodes, _ := a11y.Tree(s.Ctx, "")
		require.Equal(t, "Alpha", nodes[2].Name)

		click := a11y.Request{ID: nodes[2].ID, Action: a11y.Click}

		w.SetItems([]string{"Other", "New"})
		s.Frame()

		require.False(t, a11y.Action(s.Ctx, &click))
		require.Equal(t, 1, int(w.ScalarValue()))

		nodes, _ = a11y.Tree(s.Ctx, "")
		require.Equal(t, "Other", nodes[2].Name)
		require.True(t, a11y.Action(s.Ctx, &a11y.Request{ID: nodes[2].ID, Action: a11y.Click}))
		require.Zero(t, w.ScalarValue())
	})

	t.Run("keeps focus after a completed rename", func(t *testing.T) {
		var names []string

		w := rasm.Init(&List{
			Items: []string{"Alpha", "Beta"},
			Value: 1,
			OnRename: func(row int, name string) {
				require.Equal(t, 1, row)

				names = append(names, name)
			},
		})
		s := coretest.New(w, 200, 100)

		defer s.Close()

		w.BeginRename(1)
		s.Key("Renamed", "", 0)
		s.Key("", "Return", 0)
		require.False(t, Editing(w))
		require.True(t, s.Ctx.TakeFocus(w))
		w.SetItems([]string{"Other"})
		require.Same(t, &w.Base, s.Ctx.Focus)
		require.Equal(t, []string{"Renamed"}, names)
	})

	for _, tc := range []struct {
		name  string
		items []string
		blur  bool
		ime   bool
	}{
		{"same length", []string{"Other", "New"}, false, false},
		{"shorter on blur", []string{"Other"}, true, false},
		{"empty during composition", nil, false, true},
		{"duplicate labels on blur", []string{"Alpha", "Alpha"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&List{
				Items:    []string{"Alpha", "Beta"},
				OnRename: func(int, string) { t.Error("replacement reported a rename") },
			})
			s := coretest.New(w, 200, 100)

			defer s.Close()

			s.Ctx.Motion(100, 20, 0)
			s.Key("", "F2", 0)
			s.Key("Renamed", "", 0)
			require.True(t, Editing(w))

			if tc.ime {
				s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
				s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "界"})
				require.True(t, s.Ctx.IME.Composing())
			}

			w.SetItems(tc.items)
			require.Nil(t, s.Ctx.Focus)
			require.False(t, Editing(w))
			require.False(t, s.Ctx.IME.Composing())

			if tc.blur {
				s.Ctx.FocusNode(nil)
			} else {
				s.Key("", "Return", 0)
			}

			require.Equal(t, tc.items, ViewItems(w))
			require.Equal(t, -1, w.RenameRow)
		})
	}

	t.Run("replacement during focus transfer", func(t *testing.T) {
		w := rasm.Init(&List{
			Items:    []string{"Alpha", "Beta"},
			OnRename: func(int, string) { t.Error("replacement reported a rename") },
		})
		items := []string{"Other", "New"}
		field := rasm.Init(&textfield.TextField{OnChange: func(string) { w.SetItems(items) }})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, w}}), 240, 240)

		defer s.Close()

		s.Ctx.FocusNode(field)
		s.Key("x", "x", 0)
		w.BeginRename(0)
		require.Nil(t, s.Ctx.Focus)
		require.False(t, Editing(w))
		s.Key("Renamed", "", 0)
		s.Key("", "Return", 0)
		require.Equal(t, items, ViewItems(w))
	})

	t.Run("silently clamps selection", func(t *testing.T) {
		w := rasm.Init(&List{
			Items:    []string{"A", "B", "C"},
			Value:    2,
			OnChange: func(int) { t.Error("SetItems notified a value change") },
		})
		w.SetItems([]string{"A", "B"})
		require.InDelta(t, 1, w.ScalarValue(), 0)
		w.SetItems(nil)
		require.Empty(t, w.Items)
		require.InDelta(t, -1, w.ScalarValue(), 0)
		require.Equal(t, -1, model{w}.Selected())
		w.SetItems([]string{"A"})
		require.InDelta(t, -1, w.ScalarValue(), 0)
	})

	t.Run("reuse rename index", func(t *testing.T) {
		var rows []int

		w := rasm.Init(&List{
			Items: []string{"A", "B"},
			Value: 1,
			OnRename: func(row int, name string) {
				require.Equal(t, "saved", name)

				rows = append(rows, row)
			},
		})
		s := coretest.New(w, 120, 72)

		defer s.Close()

		for i, want := range [][]string{{"C"}, {"D", "E"}, {"F", "G", "H"}} {
			w.BeginRename(0)
			s.Key("discard", "", 0)
			w.SetItems(want)
			w.ClearSelection()
			require.InDelta(t, -1, w.ScalarValue(), 0)
			require.Equal(t, want, ViewItems(w))

			w.BeginRename(i)
			s.Key("saved", "", 0)
			s.Key("", "Return", 0)

			want[i] = "saved"
			require.Equal(t, want, ViewItems(w))
			require.Len(t, rows, i+1)
			require.Equal(t, i, rows[i])
		}

		s.Frame()
	})

	t.Run("copies labels and invalidates ancestor layout", func(t *testing.T) {
		w := rasm.Init(&List{})
		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{w}}))

		defer ctx.Free()

		ctx.Configure(240, 100)
		require.False(t, ctx.LayoutDirty)

		items := []string{"Open", "Save"}
		w.SetItems(items)

		items[0] = ""

		require.Equal(t, []string{"Open", "Save"}, w.Items)
		require.True(t, ctx.LayoutDirty)
	})
}

func TestViewItems(t *testing.T) {
	t.Run("ListViewHeaderClickAndRowIcons", func(t *testing.T) {
		ctx, l := listRig(t, rasm.Init(&List{}), []string{"Alpha", "Beta"}, 220, 140)

		l.ItemIcons = []icons.Icon{icons.ObjectData(), {}}
		l.SetHeaders([]string{"Name", "Size"})
		ctx.Layout()

		var clicks []float64

		ctx.Tap = func(e rasm.Event) {
			if c, ok := e.(rasm.ClickEvent); ok {
				clicks = append(clicks, c.Index)
			}
		}

		xs := Columns(2, l.X+l.RowPad(), l.W-2*l.RowPad()-l.BarWidth())
		y := l.Y + l.RowPad() + rasm.Unit()/2
		ctx.Press(xs[1]+10, y, 0)

		require.Equal(t, []float64{1}, clicks)

		// header row clicks are not row selections
		require.InDelta(t, 0, l.ScalarValue(), 0)
	})

	t.Run("A11yListAndTreeItems", func(t *testing.T) {
		ctx, root := coretest.A11yRig(t, &column.Column{})
		defer ctx.Free()

		list := rasm.Init(&List{Items: []string{"Alpha", "Beta", "Gamma"}, Value: 1})

		list.X, list.Y, list.W = 20, 30, 120
		list.H = 2*list.RowPad() + 2*list.RowHeight() // exactly two rows in view
		root.Add(list)

		nodes, _ := a11y.Tree(ctx, "")
		coretest.A11yByRole(t, nodes, a11y.RoleListBox)

		// only the rows in view, with their row geometry
		var rows []a11y.Node

		for _, n := range nodes {
			if n.Role == a11y.RoleListBoxOption {
				rows = append(rows, n)
			}
		}

		require.Len(t, rows, 2)

		for i, name := range []string{"Alpha", "Beta"} {
			item := coretest.A11yByName(t, nodes, name)
			require.Equal(t, uint16(a11y.RoleListBoxOption), item.Role)
			require.InDelta(t, float32(list.X), item.X, 0)
			require.InDelta(t, float32(list.RowY(i)), item.Y, 0)
			require.InDelta(t, float32(list.W-list.BarWidth()), item.W, 0)
			require.InDelta(t, float32(list.RowHeight()), item.H, 0)
			require.NotZero(t, item.Flags&a11y.Selectable)

			if i == 1 {
				require.NotZero(t, item.Flags&a11y.Selected)
			}
		}

		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Gamma")) // out of view

		alpha := coretest.A11yByName(t, nodes, "Alpha")
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: alpha.ID, Action: a11y.Click}))
		require.InDelta(t, 0.0, list.ScalarValue(), 0)
	})
}

func TestModel_DrawRow(t *testing.T) {
	t.Run("ListDrawSelectedAndHoverPixels", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 240, 140)

		l := rasm.Init(&List{Items: []string{"Alpha", "Beta", "Gamma"}})

		ctx := rasm.NewContext(l)

		ctx.WinW, ctx.WinH = 240, 140
		ctx.Layout()
		rasm.DrawTree(l, rd)

		row := rasm.Pixels(l.X+l.RowPad(), l.RowY(0), l.W-2*l.RowPad(), l.RowHeight())
		sel := pixel(r, row.Max.X-12, row.Min.Y+row.Dy()/2)
		require.Equal(t, uint32(0x4772B3), sel, "the selected row fills with inner_sel")

		row1 := rasm.Pixels(l.X+l.RowPad(), l.RowY(1), l.W-2*l.RowPad(), l.RowHeight())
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

		l := rasm.Init(&List{Items: []string{"MMMM"}})

		ctx := rasm.NewContext(l)

		ctx.WinW, ctx.WinH = 240, 120
		ctx.Layout()
		rasm.DrawTree(l, rd)

		y0 := l.RowY(0)
		bright := 0

		for y := y0; y < y0+l.RowHeight(); y++ {
			for x := l.X + l.RowPad(); x < l.X+l.RowPad()+int(rd.TextWidth("MMMM", false)); x++ {
				if pixel(r, x, y)&0xFF > 170 {
					bright++
				}
			}
		}

		require.Greater(t, bright, 5, "the list draws its item labels")
	})
}

func listRig(t *testing.T, n *List, items []string, w, h int) (*rasm.Context, *List) {
	t.Helper()
	require.NotNil(t, n)
	n.SetItems(items)
	n.SetValueSilent(0)

	ctx := rasm.NewContext(n)

	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ctx, n
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
