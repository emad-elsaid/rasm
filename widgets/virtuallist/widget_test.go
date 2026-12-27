// SPDX-License-Identifier: GPL-3.0-or-later

package virtuallist

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type testRow struct {
	rasm.Base
	index, height int
	measures      *int
}

func (r *testRow) Measure(rd *rasm.Renderer) (width, height float32) {
	*r.measures++

	h := r.height

	if h == 0 {
		h = int(rd.FontSize())
	}

	if r.W < 100 {
		h *= 2
	}

	return r.LayoutRect.W(), float32(h)
}

func rows(height func(int) int, measures *int) func(int) rasm.Widget {
	return func(i int) rasm.Widget {
		r := &testRow{index: i, height: height(i), measures: measures}
		rasm.InitBase(r)
		r.SetEvents(true)

		return r
	}
}

func TestVirtualList_Arrange(t *testing.T) {
	t.Run("a literal row binds before measurement", func(t *testing.T) {
		row := &text.Text{Text: "first"}
		v := New(1, func(int) rasm.Widget { return row }, Opt{})
		rd := rasm.NewRenderer()
		rasm.Arrange(v, 0, 0, 200, 80, rd)
		require.Same(t, row, v.Child(0))
		require.Same(t, &row.Base, row.OwnerBase())
		require.InDelta(t, rd.LineHeight(), row.LayoutRect.H(), 0)
	})

	t.Run("a borrowed row keeps its slot and popup bounds", func(t *testing.T) {
		v := New(4, rows(func(int) int { return 20 }, new(int)), Opt{})
		s := coretest.New(v, 300, 100)

		defer s.Close()

		s.Frame()

		row := v.ChildBase(0)
		popup := rasm.Init(&popoverpanel.PopoverPanel{Owner: &v.Base, Body: row})
		s.Ctx.Popups.Open(popup, v, nil)
		require.Same(t, popup, row.ParentWidget())

		bounds := row.LayoutRect

		v.Relayout()
		s.Frame()
		require.Same(t, row, v.ChildBase(0))
		require.Equal(t, bounds, row.LayoutRect)
		require.Equal(t, 20, v.ChildBase(1).Y)
	})

	t.Run("fractional rows share edges and keep the bottom anchored", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rd.ViewScale = 1.125

		v := New(10, func(int) rasm.Widget {
			return rasm.Init(&button.Button{Caption: text.Text{Text: "row"}})
		}, Opt{FollowEnd: true})
		rasm.Arrange(v, 0.25, 0.5, 200, 80, rd)
		require.Equal(t, 4, v.ChildCount())

		for i, row := range v.ChildBases() {
			require.InDelta(t, 80.5-float32(4-i)*rd.LayoutUnit(), row.LayoutRect.Ymin, 0.001)

			if i > 0 {
				prev := v.ChildBase(i - 1)
				require.Equal(t, prev.Y+prev.H, row.Y)
			}
		}
	})

	t.Run("expanded disclosure moves following rows", func(t *testing.T) {
		v := New(10, func(int) rasm.Widget {
			return rasm.Init(&disclosure.Disclosure{
				Title:     "Heading",
				Collapsed: true,
				Content:   []rasm.Widget{rasm.Init(&text.Text{Text: "Details"})},
			})
		}, Opt{Height: 100})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()

		first := rasm.As[*disclosure.Disclosure](v.Child(0))
		closed := first.H
		s.Click(first.X+5, first.Y+5, 0)
		s.Frame()
		require.False(t, first.IsCollapsed())
		require.Greater(t, first.H, closed)
		require.Positive(t, first.Body.H)
		require.Equal(t, first.Y+first.H, v.ChildBase(1).Y)
	})

	t.Run("font size invalidates mounted and offscreen heights", func(t *testing.T) {
		v := New(100, rows(func(int) int {
			return 0
		}, new(int)), Opt{Height: 100})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Ctx.SetFontSize(10)
		s.Frame()
		require.Equal(t, 10, v.ChildCount())
		v.ScrollToItem(50)
		s.Frame()
		s.Ctx.SetFontSize(25)
		s.Frame()
		require.Equal(t, 4, v.ChildCount())
		require.Equal(t, 25, v.ChildBase(0).H)

		v.ScrollToItem(0)
		s.Frame()
		require.Equal(t, 4, v.ChildCount())
	})

	for _, tc := range []struct {
		name     string
		estimate int
	}{
		{"overestimate", 500},
		{"underestimate", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var measured int

			v := New(1_000_000, rows(func(i int) int {
				return 20 + i%2*10
			}, &measured), Opt{Height: 100, Estimate: tc.estimate})
			s := coretest.New(v, 200, 100)

			defer s.Close()

			s.Frame()
			require.Equal(t, 4, v.ChildCount())
			require.Equal(t, 4, measured)

			second := v.ChildBase(1)
			require.Same(t, second, rasm.Hit(v, v.X+5, v.Y+21))
			require.Same(t, &v.Base, rasm.Hit(v, v.X+v.W-1, v.Y+5))
			require.Equal(t, 1, s.ScrollPx(v.X+5, v.Y+21, 0, -20, 0))
			s.Frame()
			require.Same(t, second, v.ChildBase(0))

			v.ScrollToItem(900_000)
			s.Frame()
			require.Nil(t, second.Parent())
			require.Equal(t, 900_000, rasm.As[*testRow](v.Child(0)).index)
			require.Equal(t, 9, measured)
			v.ScrollToItem(0)
			s.Frame()
			require.Equal(t, 9, measured)

			s.Resize(90, 100)
			s.Frame()
			require.Equal(t, 2, v.ChildCount())
			require.Equal(t, 11, measured)
		})
	}
}

func TestVirtualList_Prepend(t *testing.T) {
	t.Run("cached heights follow model rows", func(t *testing.T) {
		for _, origin := range []int{0, math.MinInt + 2} {
			v := New(6, nil, Opt{})
			v.heights.reset(10)

			v.heights.origin = origin
			v.heights.set(0, 15)
			v.heights.set(5, 23)

			v.Prepend(4)
			v.heights.set(3, 7)
			v.heights.set(0, 18)
			v.Refresh(3)

			v.Prepend(2)
			v.heights.set(0, 11)
			v.heights.set(1, 8)
			v.SetCount(9)
			v.SetCount(12)

			top := 0
			for i, height := range []int{11, 8, 18, 10, 10, 10, 15, 10, 10, 10, 10, 10} {
				require.InDelta(t, top, v.heights.top(i), 0.001)
				require.Equal(t, i, v.heights.at(top, v.count))

				top += height
				require.Equal(t, i, v.heights.at(top-1, v.count))
			}

			require.InDelta(t, top, v.heights.top(v.count), 0.001)
		}
	})

	t.Run("focused row releases its old index", func(t *testing.T) {
		clicked := -1
		v := New(100, func(i int) rasm.Widget {
			return rasm.Init(&button.Button{Caption: text.Text{Text: "row"}, OnClick: func() { clicked = i }})
		}, Opt{Height: 100})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()

		old := v.ChildBase(0)
		require.True(t, s.Ctx.TakeFocus(old))
		v.Prepend(3)
		s.Frame()
		require.Nil(t, old.Parent())
		require.Nil(t, s.Focus())
		s.Click(v.X+5, v.Y+5, 0)
		require.Equal(t, 3, clicked)
	})

	t.Run("refresh shrink and layout resets keep the inset", func(t *testing.T) {
		height := 30
		v := New(100, rows(func(int) int { return height }, new(int)), Opt{Height: 100, Estimate: 20})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		s.ScrollPx(v.X+5, v.Y+5, 0, -13, 0)

		height = 40

		v.Refresh(0)
		v.Prepend(7)
		v.SetCount(12)
		s.Frame()
		require.Equal(t, 40, v.ChildBase(0).H)
		require.Equal(t, 153, v.ScrollPos())

		s.Resize(90, 100)
		s.Frame()
		require.Equal(t, 80, v.ChildBase(0).H)
		require.Equal(t, v.Y-13, v.ChildBase(0).Y)

		v.Prepend(5)
		s.Ctx.SetScale(1.25)
		s.Frame()
		require.Equal(t, 12, rasm.As[*testRow](v.Child(0)).index)
		require.Equal(t, v.Y-13, v.ChildBase(0).Y)
	})

	t.Run("follow end", func(t *testing.T) {
		v := New(20, rows(func(int) int { return 30 }, new(int)), Opt{Height: 100, FollowEnd: true})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		v.Prepend(9)
		s.Frame()
		require.Equal(t, 25, rasm.As[*testRow](v.Child(0)).index)
		require.Equal(t, v.Y-20, v.ChildBase(0).Y)
	})

	v := New(100, rows(func(int) int {
		return 50
	}, new(int)), Opt{Height: 100, Estimate: 20})
	s := coretest.New(v, 200, 100)

	defer s.Close()

	v.ScrollToItem(12)
	s.Frame()
	s.ScrollPx(v.X+5, v.Y+5, 0, -13, 0)
	s.Frame()
	v.Prepend(7)
	s.Frame()
	require.Equal(t, 19, rasm.As[*testRow](v.Child(0)).index)
	require.Equal(t, v.Y-13, v.ChildBase(0).Y)

	s.ScrollPx(v.X+5, v.Y+5, 0, 23, 0)
	s.Frame()
	require.Equal(t, 18, rasm.As[*testRow](v.Child(0)).index)
	require.Equal(t, v.Y+10, v.ChildBase(1).Y)
}

func TestVirtualList_Refresh(t *testing.T) {
	t.Run("wheel after refresh before layout", func(t *testing.T) {
		v := New(20, rows(func(int) int {
			return 150
		}, new(int)), Opt{Height: 100, Estimate: 25, FollowEnd: true})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		require.Equal(t, 525, v.ScrollPos())
		v.Refresh(19)
		s.ScrollPx(v.X+5, v.Y+5, 0, 10, 0)
		require.Equal(t, 515, v.ScrollPos())
		s.Frame()
		require.Equal(t, 515, v.ScrollPos())
		require.Equal(t, v.Y-40, v.ChildBase(0).Y)
	})

	last := 25
	v := New(20, rows(func(i int) int {
		if i == 19 {
			return last
		}

		return 25
	}, new(int)), Opt{Height: 100, Estimate: 25, FollowEnd: true})
	s := coretest.New(v, 200, 100)

	defer s.Close()

	s.Frame()
	require.Equal(t, 16, rasm.As[*testRow](v.Child(0)).index)

	last = 150

	v.Refresh(19)
	s.Frame()
	require.Equal(t, 1, v.ChildCount())
	require.Equal(t, v.Y-50, v.ChildBase(0).Y)

	s.ScrollPx(v.X+5, v.Y+5, 0, 32, 0)
	s.Frame()

	last = 190

	v.Refresh(19)
	v.SetCount(21)
	s.Frame()
	require.Equal(t, v.Y-18, v.ChildBase(0).Y)
	v.ScrollToEnd()
	s.Frame()

	require.Equal(t, 20, rasm.As[*testRow](v.Child(1)).index)
	v.SetCount(22)
	s.Frame()
	require.Equal(t, 21, rasm.As[*testRow](v.Child(2)).index)
	v.SetCount(0)
	s.Frame()
	require.Zero(t, v.ChildCount())
	require.Zero(t, v.ScrollPos())
}

func TestVirtualList_SetCount(t *testing.T) {
	t.Run("replace history before next layout", func(t *testing.T) {
		height := 25
		v := New(10, rows(func(int) int {
			return height
		}, new(int)), Opt{Height: 100})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		v.SetCount(0)

		height = 50

		v.SetCount(10)
		s.Frame()
		require.Equal(t, 2, v.ChildCount())
	})

	t.Run("scroll away during streamed edit", func(t *testing.T) {
		v := New(20, rows(func(int) int {
			return 150
		}, new(int)), Opt{Height: 100, Estimate: 25, FollowEnd: true})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		s.ScrollPx(v.X+5, v.Y+5, 0, 10, 0)
		v.Refresh(19)
		s.Frame()
		require.Equal(t, v.Y-40, v.ChildBase(0).Y)
	})
}
