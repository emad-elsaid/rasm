// SPDX-License-Identifier: GPL-3.0-or-later

package table

import (
	"cmp"
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestTable_SortBy(t *testing.T) {
	data := []int{2, 0, 10, 13}
	calls := map[int]int{}

	text := func(i int) string {
		calls[i]++

		return strconv.Itoa(i % 11)
	}
	w := rasm.Init(
		&Table[int]{Columns: []Column[int]{{Text: text}, {Text: text, Compare: cmp.Compare[int]}}, Data: data},
	)
	w.SetFilter(func(i int) bool { return i > 0 })
	w.Select(3)

	for _, tc := range []struct {
		name       string
		column     int
		descending bool
		order      []int
	}{
		{"lexical", 0, false, []int{2, 0, 3}},
		{"descending", 0, true, []int{0, 3, 2}},
		{"numeric", 1, false, []int{0, 2, 3}},
		{"source", -1, false, []int{0, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clear(calls)
			w.SortBy(tc.column, tc.descending)
			require.Equal(t, tc.order, w.order)
			require.Equal(t, 3, w.Selected())
			require.Equal(t, []int{2, 0, 10, 13}, data)

			want := map[int]int{}
			if tc.column == 0 {
				want = map[int]int{2: 1, 10: 1, 13: 1}
			}

			require.Equal(t, want, calls)
		})
	}

	clear(calls)
	w.SortBy(-1, false)
	w.SetFilter(func(i int) bool { return i == 2 })
	w.SortBy(0, false)
	require.Empty(t, calls)
}

func TestTable_Init(t *testing.T) {
	type entry struct {
		name  string
		count int
	}

	cols := []Column[entry]{
		{Title: "Name", Text: func(e entry) string { return e.name }},
		{
			Title: "Count", Align: rasm.AlignRight, Text: func(e entry) string { return strconv.Itoa(e.count) },
			Compare: func(a, b entry) int { return cmp.Compare(a.count, b.count) },
		},
	}
	data := []entry{{"z", 10}, {"b", 2}, {"a", 2}}

	t.Run("SelectionIndependentOfRole", func(t *testing.T) {
		table := rasm.Init(&Table[entry]{Columns: cols, Data: data})

		table.Meta.A11yRole = a11y.RoleGeneric
		table.SetSelMode(2)
		require.Zero(t, table.SelectionMode())
		table.BeginRename(0)
		require.Nil(t, table.Edit)
	})

	var changes []int

	w := rasm.Init(
		&Table[entry]{Columns: cols, Data: data, OnChange: func(index int) { changes = append(changes, index) }},
	)
	ctx := coretest.Bind(w)

	defer ctx.Free()

	dst := gpu.NewRaster(400, 160)
	_, drawErr := ctx.Render(dst, 400, 160, true)
	require.NoError(t, drawErr)
	t.Run("shared rows retain table identity", func(t *testing.T) {
		require.Same(t, w, w.Widget())
		w.SetIcons([]icons.Icon{icons.Dot()})
		require.Equal(t, icons.Dot(), w.ItemIconAt(0))
		ctx.Clipboard.Set("retained")
		w.Key(&input.Event{Keysym: "c", Mods: input.Ctrl})
		require.Equal(t, "retained", ctx.Clipboard.Get())
	})

	click := func(x, y int) {
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
	}

	t.Run("stable numeric sorting and source selection", func(t *testing.T) {
		click(320, 12)
		require.Equal(t, "b", w.Row(0).name)
		require.Equal(t, "a", w.Row(1).name)
		click(60, w.RowY(0)+5)
		require.Equal(t, []int{1}, changes)
		click(320, 12)
		require.Equal(t, "z", w.Row(0).name)
		require.Equal(t, 1, w.Selected())

		require.InDelta(t, 1, w.ScalarValue(), 0)
		require.Equal(t, "z", data[0].name)

		var node a11y.Node

		require.True(t, w.A11yItem(1, &node))
		require.EqualValues(t, a11y.RoleRow, node.Role)
		require.NotZero(t, node.Flags&a11y.Selected)
		require.Equal(t, "Name: b, Count: 2", node.Name)
	})
	t.Run("filter and data replacement retain sorting", func(t *testing.T) {
		w.SortBy(0, false)
		w.Select(1)
		w.SetFilter(func(e entry) bool { return e.name != "b" })
		require.Equal(t, -1, w.Selected())
		require.Equal(t, 2, w.Len())
		require.Equal(t, "a", w.Row(0).name)
		w.SetData(nil)

		_, drawErr := ctx.Render(dst, 400, 160, false)

		require.NoError(t, drawErr)
		require.Zero(t, w.Len())
		w.SetData(data)
		require.Equal(t, 2, w.Len())
		w.SetFilter(nil)
		require.Equal(t, "a", w.Row(0).name)
		require.Equal(t, 3, w.Len())
	})
	t.Run("dragged boundaries also move the header hit target", func(t *testing.T) {
		w.SortBy(-1, false)
		require.Equal(t, input.CursorEW, w.CursorAt(200, 12))
		ctx.Press(200, 12, 0)
		ctx.Motion(260, 12, 0)
		ctx.Release(260, 12, 0)

		_, drawErr := ctx.Render(dst, 400, 160, false)
		require.NoError(t, drawErr)
		require.Equal(t, input.CursorEW, w.CursorAt(260, 12))
		require.Equal(t, "z", w.Row(0).name)

		click(230, 12)
		require.Equal(t, "a", w.Row(0).name)
		ctx.Press(260, 12, 0)
		ctx.Motion(120, 12, 0)
		ctx.Key("", "Escape", 0)
		ctx.Release(120, 12, 0)
		require.Equal(t, input.CursorEW, w.CursorAt(260, 12))
	})
	t.Run("first keyboard selection uses the first displayed row", func(t *testing.T) {
		w.SortBy(0, false)
		w.Select(-1)
		w.Key(&input.Event{Keysym: "Down"})
		require.Equal(t, 2, w.Selected())
	})
	t.Run("single selection only reports source indices", func(t *testing.T) {
		w.SortBy(0, false)
		w.Select(-1)

		changes = nil

		w.SetSelMode(2)
		click(80, w.RowY(0)+5)
		require.Equal(t, []int{2}, changes)
	})
	t.Run("accessibility ignores rows outside viewport", func(t *testing.T) {
		w.SetView(0, -1)
		require.False(t, w.A11yItem(0, &a11y.Node{}))
		w.SetView(0, 0)
		require.Zero(t, w.A11yDo(20, a11y.Click))
	})
	t.Run("renamed and hidden headers preserve cells", func(t *testing.T) {
		w.SetHeaders([]string{"File", "Size"})

		var node a11y.Node

		require.True(t, w.A11yItem(0, &node))
		require.Contains(t, node.Name, "File: ")
		w.SetHeaders(nil)

		_, drawErr := ctx.Render(gpu.NewRaster(600, 160), 600, 160, true)
		require.NoError(t, drawErr)
		require.Greater(t, w.edges[len(cols)], 590)
	})
}
