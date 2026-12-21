// SPDX-License-Identifier: GPL-3.0-or-later

package virtuallist

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

type testRow struct {
	rasm.Base
	index, height int
	measures      *int
}

func (r *testRow) Measure(*rasm.Renderer) (int, int) {
	*r.measures++

	h := r.height

	if h == 0 {
		h = int(rasm.FontSizePoints())
	}

	if r.W < 100 {
		h *= 2
	}

	return r.W, h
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
	t.Run("expanded disclosure moves following rows", func(t *testing.T) {
		v := New(10, func(int) rasm.Widget {
			return disclosure.New("Heading", disclosure.Opt{Collapsed: true}, label.New("Details", label.Opt{}))
		}, Opt{Height: 100})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()

		first := v.Child(0).(*disclosure.Disclosure)
		closed := first.H
		s.Click(first.X+5, first.Y+5, 0)
		s.Frame()
		require.False(t, first.IsCollapsed())
		require.Greater(t, first.H, closed)
		require.Positive(t, first.Body.H)
		require.Equal(t, first.Y+first.H, v.Kids[1].Y)
	})

	t.Run("font size invalidates mounted and offscreen heights", func(t *testing.T) {
		defer rasm.SetFontSize(rasm.FontSizePoints())

		rasm.SetFontSize(10)

		v := New(100, rows(func(int) int {
			return 0
		}, new(int)), Opt{Height: 100})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		require.Len(t, v.Kids, 10)
		v.ScrollToItem(50)
		s.Frame()
		rasm.SetFontSize(25)
		v.Relayout()
		s.Frame()
		require.Len(t, v.Kids, 4)
		require.Equal(t, 25, v.Kids[0].H)

		v.ScrollToItem(0)
		s.Frame()
		require.Len(t, v.Kids, 4)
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
			require.Len(t, v.Kids, 4)
			require.Equal(t, 4, measured)

			second := v.Kids[1]
			require.Same(t, second, rasm.Hit(v, v.X+5, v.Y+21))
			require.Same(t, &v.Base, rasm.Hit(v, v.X+v.W-1, v.Y+5))
			require.Equal(t, 1, s.ScrollPx(v.X+5, v.Y+21, 0, -20, 0))
			s.Frame()
			require.Same(t, second, v.Kids[0])

			v.ScrollToItem(900_000)
			s.Frame()
			require.Nil(t, second.Parent)
			require.Equal(t, 900_000, v.Child(0).(*testRow).index)
			require.Equal(t, 9, measured)
			v.ScrollToItem(0)
			s.Frame()
			require.Equal(t, 9, measured)

			s.Resize(90, 100)
			s.Frame()
			require.Len(t, v.Kids, 2)
			require.Equal(t, 11, measured)
		})
	}
}

func TestVirtualList_Prepend(t *testing.T) {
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
	require.Equal(t, 19, v.Child(0).(*testRow).index)
	require.Equal(t, v.Y-13, v.Kids[0].Y)

	s.ScrollPx(v.X+5, v.Y+5, 0, 23, 0)
	s.Frame()
	require.Equal(t, 18, v.Child(0).(*testRow).index)
	require.Equal(t, v.Y+10, v.Kids[1].Y)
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
		require.Equal(t, v.Y-40, v.Kids[0].Y)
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
	require.Equal(t, 16, v.Child(0).(*testRow).index)

	last = 150

	v.Refresh(19)
	s.Frame()
	require.Len(t, v.Kids, 1)
	require.Equal(t, v.Y-50, v.Kids[0].Y)

	s.ScrollPx(v.X+5, v.Y+5, 0, 32, 0)
	s.Frame()

	last = 190

	v.Refresh(19)
	v.SetCount(21)
	s.Frame()
	require.Equal(t, v.Y-18, v.Kids[0].Y)
	v.ScrollToEnd()
	s.Frame()

	require.Equal(t, 20, v.Child(1).(*testRow).index)
	v.SetCount(22)
	s.Frame()
	require.Equal(t, 21, v.Child(2).(*testRow).index)
	v.SetCount(0)
	s.Frame()
	require.Empty(t, v.Kids)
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
		require.Len(t, v.Kids, 2)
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
		require.Equal(t, v.Y-40, v.Kids[0].Y)
	})
}
