// SPDX-License-Identifier: GPL-3.0-or-later

package virtuallist

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type testRow struct {
	rasm.Base

	index, height int
	measures      *int
	reverse       bool
	loose         bool
	reflowWidth   float32
	reflow        bool
	shrinkNarrow  bool
	narrowCount   int
	onMeasure     func()
	measureWidth  float32
}

type trackedRow struct {
	testRow

	inits          int
	clear, destroy func()
}

func (r *testRow) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	if r.reflow && limits.MinWidth == limits.MaxWidth && r.reflowWidth != limits.MaxWidth {
		r.reflowWidth = limits.MaxWidth
		r.Reflow()
	}

	if limits.MinHeight == limits.MaxHeight {
		return limits.MaxWidth, limits.MaxHeight
	}

	available := limits.MaxWidth

	*r.measures++

	h := r.height
	if r.shrinkNarrow && h == 150 && available < 200 {
		r.narrowCount++
		if r.narrowCount > 1 {
			h = 80
		}
	}

	if r.loose && limits.MinWidth != limits.MaxWidth {
		h = 150
	}

	if h == 0 {
		h = int(rd.FontSize())
	}

	if available < 100 {
		h *= 2
		if r.reverse {
			h = 40
		}
	}

	if r.onMeasure != nil {
		r.measureWidth = available
		r.onMeasure()
	}

	return available, float32(h)
}

func TestVirtualList_Init(t *testing.T) {
	t.Run("empty viewport", func(t *testing.T) {
		var v VirtualList

		v.Init()

		rd := rasm.NewRenderer()
		_, h := rasm.Natural(&v, rd)
		require.InDelta(t, 8*rd.LayoutUnit(), h, 0)
		rasm.Arrange(&v, 0, 0, 200, h, rd)
		require.Zero(t, v.ChildCount())
		require.Same(t, &v.Base, v.OwnerBase())

		v.SetCount(1)
		require.PanicsWithValue(t, "virtuallist: non-empty list requires Build", func() {
			rasm.Arrange(&v, 0, 0, 200, h, rd)
		})
	})

	for _, tc := range []struct {
		name            string
		count, measured int
	}{
		{"ambiguous overflow probes both widths", 20, 8},
		{"guaranteed overflow measures once", 101, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			measured := 0
			built := 0
			v := VirtualList{Count: tc.count, FollowEnd: true, Build: func(i int) rasm.Widget {
				built++

				row := &trackedRow{index: i, measures: &measured}

				if i%2 == 0 {
					row.Init()
				}

				return row
			}}

			s := coretest.New(&v, 200, 100)

			defer s.Close()

			require.Equal(t, tc.measured, measured)
			require.Equal(t, 4, built)
			require.Equal(t, []int{tc.count - 4, tc.count - 3, tc.count - 2, tc.count - 1}, indices(&v))

			for _, first := range []int{5, tc.count - 4} {
				v.ScrollToItem(first)
				v.Init()
				s.Frame()
				require.Equal(t, first, rasm.As[*trackedRow](v.Child(0)).index)

				for child := range v.Children() {
					require.Equal(t, 1, rasm.As[*trackedRow](child).inits)
					require.Equal(t, 25, child.BaseWidget().H)
				}
			}
		})
	}
}

func TestVirtualList_Placed(t *testing.T) {
	for _, narrow := range []bool{false, true} {
		t.Run(fmt.Sprintf("reflow revalidates full width after row shrinks narrow=%t", narrow), func(t *testing.T) {
			v := &VirtualList{Count: 1, Build: rows(func(int) int { return 80 }, new(int))}
			s := coretest.New(v, 105, 100)

			defer s.Close()

			row := rasm.As[*testRow](v.Child(0))
			row.SetEvents(true)

			row.height = 150
			row.onMeasure = func() {
				if (row.measureWidth < 100) != narrow {
					return
				}

				row.onMeasure = nil
				row.height = 80
				row.Reflow()
			}
			row.Relayout()
			s.Frame()
			require.False(t, s.Ctx.LayoutDirty)
			require.Same(t, &row.Base, v.ChildBase(0))
			require.Equal(t, 105, row.W)
			require.Same(t, &row.Base, s.Ctx.HitAt(104, 5))
		})
	}

	t.Run("reflow detects overflow after a fitting full width", func(t *testing.T) {
		v := &VirtualList{Count: 1, Build: rows(func(int) int { return 80 }, new(int))}
		s := coretest.New(v, 200, 100)

		defer s.Close()

		row := rasm.As[*testRow](v.Child(0))

		row.onMeasure = func() {
			row.onMeasure = nil
			row.height = 150
			row.Reflow()
		}
		row.Relayout()
		s.Frame()

		require.False(t, s.Ctx.LayoutDirty)
		require.Equal(t, 185, row.W)
		require.Equal(t, 150, row.H)
		require.Same(t, &v.Base, s.Ctx.HitAt(199, 5))
	})

	t.Run("reflow remeasures selected narrow width", func(t *testing.T) {
		v := &VirtualList{Count: 1, Build: func(int) rasm.Widget {
			row := &testRow{height: 80, measures: new(int), shrinkNarrow: true}
			rasm.InitBase(row)

			return row
		}}
		s := coretest.New(v, 200, 100)

		defer s.Close()

		row := rasm.As[*testRow](v.Child(0))

		row.reflow = true
		row.reflowWidth = 200
		row.height = 150
		row.Relayout()
		s.Frame()

		require.False(t, s.Ctx.LayoutDirty)
		require.Equal(t, 200, row.W)
		require.Equal(t, 150, row.H)
		require.Same(t, &v.Base, s.Ctx.HitAt(199, 5))
	})

	t.Run("overflow fast path invalidates unmounted row fits", func(t *testing.T) {
		model := [2]int{40, 40}
		v := &VirtualList{Count: 2, Build: rows(func(i int) int { return model[i] }, new(int))}
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Resize(200, 1)

		model[0] = 80
		rasm.As[*testRow](v.Child(0)).height = 80
		v.ChildBase(0).Relayout()
		s.Frame()
		v.ScrollToItem(1)
		s.Frame()
		s.Resize(200, 100)
		s.Frame()

		require.Equal(t, 80, v.ChildBase(0).H)
		require.Less(t, v.ChildBase(0).W, 200)
	})

	t.Run("width-sensitive reflow settles while scrolling", func(t *testing.T) {
		v := &VirtualList{Count: 20, Build: func(i int) rasm.Widget {
			row := &testRow{index: i, height: 25, measures: new(int), reflow: true}
			rasm.InitBase(row)

			return row
		}}
		s := coretest.New(v, 105, 100)

		defer s.Close()

		v.ScrollToItem(1)
		s.Frame()
		require.False(t, s.Ctx.LayoutDirty)
		require.Less(t, v.ChildBase(0).W, 105)

		v.SetCount(1)
		s.Frame()
		require.False(t, s.Ctx.LayoutDirty)
		require.Equal(t, 105, v.ChildBase(0).W)
	})

	t.Run("row omitted from full width probe keeps focus", func(t *testing.T) {
		cleared, destroyed := 0, 0
		v := &VirtualList{Count: 4, Build: func(i int) rasm.Widget {
			row := &trackedRow{}

			row.index, row.measures, row.reverse = i, new(int), true
			row.Init()

			row.height = 60
			row.SetEvents(true)

			row.clear = func() { cleared++ }
			row.destroy = func() {
				if i == 2 {
					destroyed++
				}
			}

			return row
		}}
		s := coretest.New(v, 105, 100)

		defer s.Close()

		focused := v.ChildBase(2)
		require.True(t, s.Ctx.TakeFocus(focused))

		for range 3 {
			v.Relayout()
			s.Frame()
			require.Same(t, focused, v.ChildBase(2))
			require.Same(t, focused, s.Focus())
		}

		v.ScrollToItem(1)
		s.Frame()
		require.Same(t, focused, v.ChildBase(1))
		require.Same(t, focused, s.Focus())
		require.Zero(t, cleared)
		require.Zero(t, destroyed)
	})

	t.Run("unchanged frames do not rebuild probe rows", func(t *testing.T) {
		built := 0
		build := rows(func(int) int { return 25 }, new(int))
		v := &VirtualList{Count: 5, Build: func(i int) rasm.Widget {
			built++

			return build(i)
		}}
		s := coretest.New(v, 105, 100)

		defer s.Close()

		before := built

		v.Relayout()
		s.Frame()
		require.Equal(t, before, built)
	})

	t.Run("overlay probes reuse omitted row heights", func(t *testing.T) {
		built := 0
		v := &VirtualList{Count: 3, Build: func(i int) rasm.Widget {
			built++

			row := &testRow{index: i, height: 60, measures: new(int), reverse: true}
			rasm.InitBase(row)

			return row
		}}
		s := coretest.New(v, 105, 120)

		defer s.Close()

		require.Equal(t, 2, v.ChildCount())
		require.Equal(t, 105, v.ChildBase(0).W)

		before := built

		v.Relayout()
		s.Frame()
		require.Equal(t, before, built)
	})

	t.Run("fixed-width measurement decides overflow", func(t *testing.T) {
		v := &VirtualList{Count: 1, Estimate: 1, Build: func(int) rasm.Widget {
			row := &testRow{height: 80, loose: true, measures: new(int)}
			rasm.InitBase(row)

			return row
		}}
		s := coretest.New(v, 200, 100)

		defer s.Close()

		require.Equal(t, 200, v.ChildBase(0).W)
		require.Equal(t, 80, v.ChildBase(0).H)
	})

	t.Run("focused row survives a changed final range", func(t *testing.T) {
		v := &VirtualList{Count: 4, Build: rows(func(int) int { return 25 }, new(int))}
		s := coretest.New(v, 105, 100)

		defer s.Close()

		focused := v.ChildBase(1)
		require.True(t, s.Ctx.TakeFocus(focused))

		first := rasm.As[*testRow](v.Child(0))

		first.height = 40
		first.Relayout()
		s.Frame()
		require.Same(t, focused, v.ChildBase(1))
		require.Same(t, focused, s.Focus())
		require.Equal(t, 2, v.ChildCount())
		require.Less(t, focused.W, 105)
	})

	t.Run("scrolling keeps measured narrow heights", func(t *testing.T) {
		v := &VirtualList{Count: 20, Estimate: 1, Build: rows(func(i int) int { return 20 + i }, new(int))}
		s := coretest.New(v, 200, 100)

		defer s.Close()

		require.InDelta(t, 20, v.heights.rows[v.heights.origin], 0)
		v.ScrollToItem(10)
		s.Frame()
		require.InDelta(t, 20, v.heights.rows[v.heights.origin], 0)
		require.InDelta(t, 30, v.heights.rows[v.heights.origin+10], 0)
		v.ScrollToItem(0)
		s.Frame()
		require.InDelta(t, 30, v.heights.rows[v.heights.origin+10], 0)
	})

	t.Run("non-monotonic row keeps full width with overlay", func(t *testing.T) {
		v := &VirtualList{Count: 1, Build: func(int) rasm.Widget {
			row := &testRow{height: 60, measures: new(int), reverse: true}
			rasm.InitBase(row)
			row.SetEvents(true)

			return row
		}}

		s := coretest.New(v, 105, 50)

		defer s.Close()

		require.Equal(t, 105, v.ChildBase(0).W)
		require.Equal(t, 60, v.ChildBase(0).H)
		require.Same(t, &v.Base, s.Ctx.HitAt(104, 5))
	})

	t.Run("scrollbar lane follows measured overflow", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			count    int
			estimate int
			width    int
		}{
			{"fits despite overestimate", 1, 500, 105},
			{"exact fit without self-induced wrapping", 2, 500, 105},
			{"overflow despite underestimate", 3, 1, 105},
		} {
			t.Run(tc.name, func(t *testing.T) {
				v := &VirtualList{
					Count:    tc.count,
					Estimate: tc.estimate,
					Build:    rows(func(int) int { return 25 }, new(int)),
				}
				s := coretest.New(v, tc.width, 50)

				defer s.Close()

				if tc.count <= 2 {
					require.Equal(t, tc.width, v.ChildBase(0).W)
					require.Same(t, v.ChildBase(0), s.Ctx.HitAt(tc.width-1, 5))
				} else {
					require.Less(t, v.ChildBase(0).W, tc.width)
					require.Same(t, &v.Base, s.Ctx.HitAt(tc.width-1, 5))
				}
			})
		}
	})

	t.Run("regain width after shrink and resize", func(t *testing.T) {
		v := &VirtualList{Count: 3, Build: rows(func(int) int { return 25 }, new(int))}
		s := coretest.New(v, 105, 50)

		defer s.Close()

		first := v.ChildBase(0)
		require.True(t, s.Ctx.TakeFocus(first))
		v.SetCount(2)
		s.Frame()
		require.Same(t, first, v.ChildBase(0))
		require.Same(t, first, s.Focus())
		require.Equal(t, 105, first.W)
		s.Resize(105, 25)
		s.Frame()

		require.Less(t, first.W, 105)

		s.Resize(105, 50)
		s.Frame()
		require.Same(t, first, v.ChildBase(0))
		require.Equal(t, 105, first.W)
	})
}

func TestVirtualList_Layout(t *testing.T) {
	t.Run("fills the space assigned by a column", func(t *testing.T) {
		v := trackedList(false)
		parent := &column.Column{Items: []flex.Item{flex.Portion(1)}, Content: []rasm.Widget{v}}
		s := coretest.New(parent, 240, 250)

		defer s.Close()

		require.Equal(t, parent.LayoutRect, v.LayoutRect)
		require.Equal(t, 10, v.ChildCount())
		s.Resize(320, 300)
		s.Frame()
		require.Equal(t, parent.LayoutRect, v.LayoutRect)
		require.Equal(t, 12, v.ChildCount())
	})

	t.Run("a literal row binds before measurement", func(t *testing.T) {
		row := &text.Text{String: "first"}
		v := rasm.Init(&VirtualList{Count: 1, Build: func(int) rasm.Widget { return row }})
		rd := rasm.NewRenderer()
		rasm.Arrange(v, 0, 0, 200, 80, rd)
		require.Same(t, row, v.Child(0))
		require.Same(t, row, row.Widget())
		require.InDelta(t, rd.LineHeight(), row.LayoutRect.H(), 0)
	})

	for _, tc := range []struct {
		name  string
		bound bool
	}{
		{"wrapped column standalone", false},
		{"wrapped column in a context", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			built := 0
			content := strings.Repeat("wrapped text ", 30)
			v := rasm.Init(&VirtualList{
				Count: 100,
				Build: func(int) rasm.Widget {
					built++

					return rasm.Init(
						&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: content, Wrap: true})}},
					)
				},
			})

			rd := rasm.NewRenderer()
			layout := func() { rasm.Arrange(v, 0, 0, 200, 100, rd) }

			if tc.bound {
				s := coretest.New(v, 200, 100)

				defer s.Close()

				layout = func() { s.Frame() }
			}

			layout()
			require.Equal(t, 1, built)
			require.Equal(t, 1, v.ChildCount())
			require.Greater(t, v.ChildBase(0).H, v.H)

			v.ScrollToItem(50)
			layout()
			v.ScrollToItem(0)
			layout()

			require.Equal(t, 3, built)
			require.Greater(t, v.ChildBase(0).H, v.H)
			require.Equal(t, v.ChildBase(0).H, v.ChildBase(0).ChildBase(0).H)
		})
	}

	for _, tc := range []struct {
		name     string
		estimate int
		nested   bool
	}{
		{"configure on remount", 25, false},
		{"configure with an exact estimate", 100, false},
		{"configure within a row", 25, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var configured []int

			build := rows(func(int) int { return 100 }, new(int))
			v := rasm.Init(&VirtualList{
				Count: 20,
				Build: func(i int) rasm.Widget {
					row := build(i)
					rasm.On(row, rasm.Handlers{
						Configure: func(rasm.Widget, int, int) { configured = append(configured, i) },
					})

					if tc.nested {
						return rasm.Init(&column.Column{Content: []rasm.Widget{row}})
					}

					return row
				},
				Estimate: tc.estimate,
			})
			s := coretest.New(v, 200, 100)

			defer s.Close()

			s.Frame()
			v.ScrollToItem(10)
			s.Frame()
			v.ScrollToItem(0)
			s.Frame()
			require.Equal(t, []int{0, 10, 0}, configured)
		})
	}

	t.Run("shrinking the viewport during an upward scroll", func(t *testing.T) {
		v := rasm.Init(
			&VirtualList{Count: 100, Build: rows(func(int) int { return 20 }, new(int)), Estimate: 20},
		)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		v.ScrollToItem(10)
		s.Frame()
		require.Equal(t, 100, v.H)

		s.ScrollPx(v.X+5, v.Y+5, 0, 80, 0)
		v.SetCount(101)
		s.Resize(200, 40)
		s.Frame()
		require.Equal(t, 40, v.H)
		require.Equal(t, 6, rasm.As[*testRow](v.Child(0)).index)
		require.Equal(t, 2, v.ChildCount())
	})

	t.Run("only the list can replace or release rows", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		row := v.ChildBase(1)
		other := rasm.Init(&button.Button{String: "unrelated"})
		require.Nil(t, rasm.Replace(v, row, other))
		require.Nil(t, other.ParentWidget())
		require.Zero(t, rasm.Init(&column.Column{Content: []rasm.Widget{row}}).ChildCount())
		row.Free()
		require.Same(t, v, row.ParentWidget())
		require.Same(t, row, v.ChildBase(1))
		require.Equal(t, []int{0, 1, 2, 3}, indices(v))
	})

	t.Run("borrowed row keeps its slot and popup bounds until it scrolls out", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 320, 100)

		defer s.Close()

		row := v.ChildBase(0)
		next := v.ChildBase(1).LayoutRect
		panel := rasm.Init(&popoverpanel.PopoverPanel{Owner: &v.Base, Body: row})
		s.Ctx.Popups.Open(panel, v, nil)
		require.Same(t, panel, row.ParentWidget())

		bounds := row.LayoutRect

		s.Frame()
		require.Equal(t, bounds, row.LayoutRect)
		require.Equal(t, next, v.ChildBase(1).LayoutRect)
		require.Same(t, row, v.ChildBase(0))

		v.ScrollToItem(10)
		s.Frame()
		require.Zero(t, s.Ctx.Popups.Len())
		require.Nil(t, row.Parent())
		require.Equal(t, []int{10, 11, 12, 13}, indices(v))
	})

	t.Run("overlap preserves the active edit in both directions", func(t *testing.T) {
		v := rasm.Init(&VirtualList{
			Count: 100,
			Build: func(int) rasm.Widget {
				return rasm.Init(&textfield.TextField{Text: "old"})
			},
		})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		field := rasm.As[*textfield.TextField](v.Child(2))
		s.Ctx.FocusNode(field)
		s.Key("x", "x", 0)

		edit := field.ActiveEdit()
		require.Equal(t, "x", edit.Text)

		for _, first := range []int{2, 1, 0} {
			v.ScrollToItem(first)
			s.Frame()
			require.Same(t, field, v.Child(2-first))
			require.Same(t, &field.Base, s.Focus())
			require.Same(t, edit, field.ActiveEdit())
		}

		v.ScrollToEnd()
		s.Frame()
		require.Nil(t, field.ParentWidget())
		require.Nil(t, field.ActiveEdit())
		require.Nil(t, s.Focus())
	})

	t.Run("fractional rows share edges and keep the bottom anchored", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rd.ViewScale = 1.125

		v := rasm.Init(&VirtualList{
			Count: 10,
			Build: func(int) rasm.Widget {
				return rasm.Init(&button.Button{String: "row"})
			},
			FollowEnd: true,
		})
		rasm.Arrange(v, 0.25, 0.5, 200, 80, rd)
		require.Equal(t, 3, v.ChildCount())

		for i, row := range v.ChildBases() {
			require.InDelta(t, 80.5-float32(v.ChildCount()-i)*rd.LayoutUnit(), row.LayoutRect.Ymin, 0.001)

			if i > 0 {
				prev := v.ChildBase(i - 1)
				require.Equal(t, prev.Y+prev.H, row.Y)
			}
		}
	})

	t.Run("expanded disclosure moves following rows", func(t *testing.T) {
		v := rasm.Init(&VirtualList{
			Count: 10,
			Build: func(int) rasm.Widget {
				return rasm.Init(&disclosure.Disclosure{
					Title:     text.Text{String: "Heading"},
					Collapsed: true,
					Content:   []rasm.Widget{rasm.Init(&text.Text{String: "Details"})},
				})
			},
		})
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
		v := rasm.Init(&VirtualList{
			Count: 100,
			Build: rows(func(int) int {
				return 0
			}, new(int)),
		})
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
			var built, measured int

			v := rasm.Init(&VirtualList{
				Count: 1_000_000,
				Build: rows(func(i int) int {
					built++

					return 20 + i%2*10
				}, &measured),
				Estimate: tc.estimate,
			})
			rd := rasm.NewRenderer()
			_, h := rasm.Natural(v, rd)
			require.InDelta(t, 8*rd.LayoutUnit(), h, 0)
			require.Zero(t, built)
			require.Zero(t, v.ChildCount())

			s := coretest.New(v, 200, 100)

			defer s.Close()

			s.Frame()
			require.Equal(t, 4, v.ChildCount())
			require.Nil(t, v.Child(-1))
			require.Nil(t, v.Child(4))
			require.Equal(t, 4, built)
			require.Equal(t, 4, measured)

			first, second := v.ChildBase(0), v.ChildBase(1)
			require.Same(t, second, rasm.Hit(v, v.X+5, v.Y+21))
			require.Same(t, &v.Base, rasm.Hit(v, v.X+v.W-1, v.Y+5))
			require.Equal(t, 1, s.ScrollPx(v.X+5, v.Y+21, 0, -20, 0))
			s.Frame()
			require.Nil(t, first.Parent())
			require.Same(t, second, v.ChildBase(0))
			require.Equal(t, 5, built)
			require.Equal(t, 5, measured)

			v.ScrollToItem(900_000)
			s.Frame()
			require.Nil(t, second.Parent())
			require.Equal(t, 4, v.ChildCount())
			require.Same(t, v.ChildBase(0), s.Ctx.HitAt(v.X+5, v.Y+5))

			for i := range v.ChildCount() {
				require.Equal(t, 900_000+i, rasm.As[*testRow](v.Child(i)).index)
			}

			require.Equal(t, 9, built)
			require.Equal(t, 9, measured)
			v.ScrollToItem(0)
			s.Frame()
			require.Equal(t, 13, built)
			require.Equal(t, 9, measured)

			s.Resize(90, 100)
			s.Frame()
			require.Equal(t, 2, v.ChildCount())
			require.Equal(t, 13, built)
			require.Equal(t, 11, measured)
		})
	}
}

func TestVirtualList_Destroy(t *testing.T) {
	for _, tc := range []struct {
		name          string
		clear, scroll bool
	}{
		{"Destroy on refresh", false, false},
		{"Destroy on scroll", false, true},
		{"ClearEdit on refresh", true, false},
		{"ClearEdit on scroll", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var freed []int

			built := 0
			v := &VirtualList{Count: 2, Estimate: 100}

			v.Build = func(int) rasm.Widget {
				built++

				id := built
				row := &trackedRow{measures: new(int)}
				row.Init()

				row.height = 100
				row.destroy = func() {
					freed = append(freed, id)
					if id == 1 && !tc.clear {
						v.Free()
					}
				}

				return row
			}

			s := coretest.New(v, 200, 100)

			defer s.Close()

			require.Equal(t, 1, v.ChildCount())

			if tc.clear {
				row := rasm.As[*trackedRow](v.Child(0))

				row.clear = v.Free
				require.True(t, s.Ctx.TakeFocus(row))
			}

			if tc.scroll {
				require.Equal(t, 1, s.ScrollPx(5, 5, 0, -100, 0))
			} else {
				v.Refresh(0)
			}

			require.NotPanics(t, func() { s.Frame() })
			require.Nil(t, s.Ctx.Root())
			require.Nil(t, s.Focus())
			require.Zero(t, v.ChildCount())
			require.Equal(t, 2, built)
			require.Equal(t, []int{1, 2}, freed)
		})
	}
}

func TestVirtualList_Mount(t *testing.T) {
	for _, tc := range []struct {
		name   string
		follow bool
		act    func(*VirtualList)
	}{
		{"truncate", false, func(v *VirtualList) { v.SetCount(2) }},
		{"prepend", false, func(v *VirtualList) { v.Prepend(1) }},
		{"jump back", true, func(v *VirtualList) { v.ScrollToItem(0) }},
	} {
		t.Run("clear during "+tc.name, func(t *testing.T) {
			v := trackedList(tc.follow)
			s := coretest.New(v, 200, 100)

			defer s.Close()

			rasm.As[*trackedRow](v.Child(3)).destroy = func() { v.SetCount(0) }

			require.NotPanics(t, func() {
				tc.act(v)
				s.Frame()
			})
			require.Zero(t, v.Count)
			require.Zero(t, v.ChildCount())
			require.Zero(t, v.ScrollPos())
		})
	}

	t.Run("scroll from cleanup", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		rasm.As[*trackedRow](v.Child(3)).destroy = func() { v.ScrollToItem(10) }
		v.Refresh(3)
		s.Frame()
		require.Equal(t, []int{10, 11, 12, 13}, indices(v))
		require.Equal(t, 250, v.ScrollPos())
	})

	t.Run("layout from cleanup cannot reenter the mounted range", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		rasm.As[*trackedRow](v.Child(1)).destroy = func() {
			v.ScrollToItem(10)
			s.Ctx.Layout()
		}
		v.Refresh(1)
		s.Frame()
		require.Equal(t, []int{10, 11, 12, 13}, indices(v))
		require.Equal(t, 250, v.ScrollPos())
		require.False(t, s.Ctx.LayoutDirty)
	})

	t.Run("layout during prepend cannot mount rows before cleanup finishes", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		rasm.As[*trackedRow](v.Child(3)).destroy = func() {
			s.Ctx.Layout()
			require.Equal(t, []int{0, 1, 2}, indices(v))
		}
		v.Prepend(1)
		require.Zero(t, v.ChildCount())
		s.Frame()
		require.Equal(t, []int{1, 2, 3, 4}, indices(v))
	})

	t.Run("shrink during refresh preserves the gap until reflow", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		third := v.Child(2)

		rasm.As[*trackedRow](v.Child(1)).destroy = func() { v.SetCount(19) }
		v.Refresh(1)
		s.Frame()
		require.Equal(t, []int{0, 1, 2, 3}, indices(v))
		require.Same(t, third, v.Child(2))
	})

	for _, phase := range []string{"focus cleanup", "popup cleanup", "nested popup cleanup", "motion cleanup", "mount interrupt"} {
		t.Run("truncate and refill from "+phase, func(t *testing.T) {
			v := trackedList(false)
			s := coretest.New(v, 200, 100)

			defer s.Close()

			row := rasm.As[*trackedRow](v.Child(1))
			third, fourth := v.Child(2), v.Child(3)
			refill := func() {
				v.SetCount(3)
				v.SetCount(20)
			}

			switch phase {
			case "popup cleanup", "nested popup cleanup":
				popup := &popoverpanel.PopoverPanel{Owner: &v.Base, Body: &row.Base}
				s.Ctx.Popups.Open(popup, v, nil)
				require.Same(t, &popup.Base, row.Parent())

				if phase == "nested popup cleanup" {
					row = rasm.As[*trackedRow](fourth)
					s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &v.Base, Body: &row.Base}, v, popup)
					require.Same(t, s.Ctx.Popups.At(1), row.Parent())
				}

				fallthrough
			case "focus cleanup":
				row.clear = refill
				require.True(t, s.Ctx.TakeFocus(row))
			case "motion cleanup":
				opts := anim.DefaultMotionVars()

				opts.Cleanup = refill
				anim.Setter(row.SetHeight).To(3).Options(opts).Play(row.AnimationPlayer()).Release()
			case "mount interrupt":
				var x int

				opts := anim.DefaultMotionVars()

				opts.Events = anim.EvMotionInterrupt
				opts.On = func(*anim.Motion, int) { refill() }
				anim.Value(&x).To(1).Options(opts).Play(s.Ctx.Playback).Release()

				build := v.Build

				v.Build = func(i int) rasm.Widget {
					next := build(i)
					if i == 0 {
						anim.Value(&x).To(2).Play(next.BaseWidget().AnimationPlayer()).Release()
					}

					return next
				}
				v.Refresh(0)
			}

			v.Refresh(1)
			s.Frame()
			require.Equal(t, []int{0, 1, 2, 3}, indices(v))
			require.Same(t, third, v.Child(2))
			require.NotSame(t, fourth, v.Child(3))
		})
	}

	t.Run("follow append from cleanup", func(t *testing.T) {
		v := trackedList(true)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		var built []int

		build := v.Build

		v.Build = func(i int) rasm.Widget {
			built = append(built, i)

			return build(i)
		}
		rasm.As[*trackedRow](v.Child(3)).destroy = func() { v.SetCount(21) }
		v.Refresh(19)
		s.Frame()
		require.Equal(t, []int{17, 18, 19, 20}, indices(v))
		require.Equal(t, 425, v.ScrollPos())
		require.Equal(t, []int{19, 20}, built)
	})

	t.Run("replacements stay detached until cleanup finishes", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		var building, destroying []int

		build := v.Build

		v.Build = func(i int) rasm.Widget {
			if i == 3 {
				building = indices(v)
			}

			return build(i)
		}
		rasm.As[*trackedRow](v.Child(3)).destroy = func() { destroying = indices(v) }
		v.Refresh(1)
		v.Refresh(3)
		s.Frame()
		require.Equal(t, []int{0, 1, 2, 3}, building)
		require.Equal(t, []int{0, 1, 2}, destroying)
		require.Equal(t, []int{0, 1, 2, 3}, indices(v))
	})

	t.Run("cached rows stay detached during cleanup", func(t *testing.T) {
		v := trackedList(false)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		v.ScrollToEnd()
		s.Frame()

		var heights []int

		rasm.As[*trackedRow](v.Child(3)).destroy = func() {
			for child := range v.Children() {
				heights = append(heights, child.BaseWidget().H)
			}
		}
		v.ScrollToItem(0)
		s.Frame()
		require.Equal(t, []int{25, 25, 25}, heights)
		require.Equal(t, []int{0, 1, 2, 3}, indices(v))
	})

	t.Run("two new rows cannot share a widget", func(t *testing.T) {
		row := &trackedRow{measures: new(int)}
		v := rasm.Init(&VirtualList{Count: 2, Build: func(int) rasm.Widget { return row }})

		require.PanicsWithValue(t, "virtuallist: Build must return a fresh detached widget", func() {
			rasm.Arrange(v, 0, 0, 200, 100, rasm.NewRenderer())
		})
	})
}

func TestVirtualList_Prepend(t *testing.T) {
	for _, phase := range []string{"build", "layout"} {
		t.Run("discarded "+phase+" probe does not cache old index", func(t *testing.T) {
			model := []int{70}
			v := &VirtualList{Count: 1, Estimate: 20}
			prepend := func() {
				if len(model) == 1 {
					model = append([]int{20}, model...)

					v.Prepend(1)
				}
			}

			v.Build = func(i int) rasm.Widget {
				height := model[i]

				if phase == "build" {
					prepend()
				}

				row := &testRow{index: i, height: height, measures: new(int)}
				if phase == "layout" {
					row.onMeasure = prepend
				}

				rasm.InitBase(row)
				row.SetEvents(true)

				return row
			}

			s := coretest.New(v, 200, 100)
			defer s.Close()

			require.False(t, s.Ctx.LayoutDirty)
			require.Equal(t, 2, v.ChildCount())
			require.Equal(t, 20, v.ChildBase(0).H)
			require.Equal(t, 70, v.ChildBase(1).H)
			require.Equal(t, 200, v.ChildBase(0).W)
			require.Same(t, v.ChildBase(0), s.Ctx.HitAt(199, 5))
		})
	}

	t.Run("cached heights follow model rows", func(t *testing.T) {
		for _, origin := range []int{0, math.MinInt + 2} {
			v := rasm.Init(&VirtualList{Count: 6})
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
				require.Equal(t, i, v.heights.at(top, v.Count))

				top += height
				require.Equal(t, i, v.heights.at(top-1, v.Count))
			}

			require.InDelta(t, top, v.heights.top(v.Count), 0.001)
		}
	})

	t.Run("focused row releases its old index", func(t *testing.T) {
		clicked := -1
		v := rasm.Init(&VirtualList{
			Count: 100,
			Build: func(i int) rasm.Widget {
				return rasm.Init(&button.Button{String: "row", OnClick: func() { clicked = i }})
			},
		})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()

		old := v.ChildBase(0)
		require.True(t, s.Ctx.TakeFocus(old))
		v.Prepend(3)
		require.Nil(t, old.Parent())
		require.Nil(t, s.Focus())
		s.Frame()
		s.Click(v.X+5, v.Y+5, 0)
		require.Equal(t, 3, clicked)
	})

	t.Run("refresh shrink and layout resets keep the inset", func(t *testing.T) {
		height := 30
		v := rasm.Init(&VirtualList{
			Count:    100,
			Build:    rows(func(int) int { return height }, new(int)),
			Estimate: 20,
		})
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
		v := rasm.Init(&VirtualList{
			Count:     20,
			Build:     rows(func(int) int { return 30 }, new(int)),
			FollowEnd: true,
		})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		v.Prepend(9)
		s.Frame()
		require.Equal(t, 25, rasm.As[*testRow](v.Child(0)).index)
		require.Equal(t, v.Y-20, v.ChildBase(0).Y)
	})

	v := rasm.Init(&VirtualList{
		Count: 100,
		Build: rows(func(int) int {
			return 50
		}, new(int)),
		Estimate: 20,
	})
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
	t.Run("prepend during refresh restores full width", func(t *testing.T) {
		model := []int{150}
		v := &VirtualList{Count: 1}

		v.Build = func(i int) rasm.Widget {
			row := rows(func(int) int { return model[i] }, new(int))(i)

			if model[0] == 40 {
				model = append([]int{20}, model...)

				v.Prepend(1)
			}

			return row
		}

		s := coretest.New(v, 110, 100)
		defer s.Close()

		model[0] = 40

		v.Refresh(0)
		s.Frame()
		require.Equal(t, 2, v.ChildCount())
		require.Equal(t, 110, v.ChildBase(0).W)
		require.Equal(t, 20, v.ChildBase(0).H)
		require.Equal(t, 40, v.ChildBase(1).H)
	})

	for _, phase := range []string{"build", "layout"} {
		t.Run("refresh during probe "+phase, func(t *testing.T) {
			height := 150
			v := &VirtualList{Count: 1}
			refresh := func() {
				if height == 150 {
					height = 40

					v.Refresh(0)
				}
			}

			v.Build = func(i int) rasm.Widget {
				row := rows(func(int) int { return height }, new(int))(i)

				if phase == "build" {
					refresh()
				} else {
					rasm.As[*testRow](row).onMeasure = refresh
				}

				return row
			}

			s := coretest.New(v, 200, 100)

			defer s.Close()

			require.False(t, s.Ctx.LayoutDirty)
			require.Equal(t, 40, v.ChildBase(0).H)
			require.Equal(t, 200, v.ChildBase(0).W)
			require.Same(t, v.ChildBase(0), s.Ctx.HitAt(199, 5))
		})
	}

	t.Run("a cleanup callback can request another refresh", func(t *testing.T) {
		var freed []int

		v := &VirtualList{Count: 20}

		v.Build = func(i int) rasm.Widget {
			return &trackedRow{measures: new(int), destroy: func() {
				freed = append(freed, i)
				if i == 3 {
					v.Refresh(1)
				}
			}}
		}
		v.Init()

		s := coretest.New(v, 200, 100)

		defer s.Close()

		first := v.Child(0)
		v.Refresh(3)
		s.Frame()
		require.Equal(t, []int{3, 1}, freed)
		require.Same(t, first, v.Child(0))
		require.Equal(t, 4, v.ChildCount())
	})

	t.Run("only refreshed slots change", func(t *testing.T) {
		var freed []int

		v := rasm.Init(&VirtualList{
			Count: 20,
			Build: func(i int) rasm.Widget {
				row := &trackedRow{measures: new(int)}

				row.destroy = func() {
					require.Nil(t, row.ParentWidget())

					freed = append(freed, i)
				}

				return row
			},
		})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		first, third := v.Child(0), v.Child(2)
		v.Refresh(1)
		v.Refresh(3)
		v.Refresh(1)
		v.Refresh(10)
		require.Empty(t, freed)

		s.Frame()
		require.Equal(t, []int{3, 1}, freed)
		require.Same(t, first, v.Child(0))
		require.Same(t, third, v.Child(2))
		require.Equal(t, 4, v.ChildCount())

		v.SetCount(2)
		require.Equal(t, []int{3, 1, 3, 2}, freed)
		v.SetCount(0)
		require.Equal(t, []int{3, 1, 3, 2, 1, 0}, freed)
	})

	t.Run("wheel after refresh before layout", func(t *testing.T) {
		v := rasm.Init(&VirtualList{
			Count: 20,
			Build: rows(func(int) int {
				return 150
			}, new(int)),
			Estimate:  25,
			FollowEnd: true,
		})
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
	v := rasm.Init(&VirtualList{
		Count: 20,
		Build: rows(func(i int) int {
			if i == 19 {
				return last
			}

			return 25
		}, new(int)),
		Estimate:  25,
		FollowEnd: true,
	})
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
	t.Run("disable following before append", func(t *testing.T) {
		v := trackedList(true)
		s := coretest.New(v, 200, 100)

		defer s.Close()

		require.Equal(t, 400, v.ScrollPos())

		v.FollowEnd = false
		v.SetCount(21)
		s.Frame()
		require.Equal(t, 400, v.ScrollPos())

		v.ScrollToEnd()
		v.SetCount(22)
		s.Frame()
		require.Equal(t, 450, v.ScrollPos())
		v.SetCount(23)
		s.Frame()
		require.Equal(t, 450, v.ScrollPos())
	})

	t.Run("replace history before next layout", func(t *testing.T) {
		height := 25
		v := rasm.Init(&VirtualList{
			Count: 10,
			Build: rows(func(int) int {
				return height
			}, new(int)),
		})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()

		old := v.ChildBase(0)
		require.True(t, s.Ctx.TakeFocus(old))
		v.Refresh(2)
		v.SetCount(0)
		require.Zero(t, v.ChildCount())
		require.Nil(t, old.Parent())
		require.Nil(t, s.Focus())

		height = 50

		v.SetCount(10)
		require.Zero(t, v.ChildCount())
		s.Frame()
		require.Equal(t, 2, v.ChildCount())
		require.NotSame(t, old, v.ChildBase(0))
		require.Equal(t, 50, v.ChildBase(0).H)
	})

	t.Run("scroll away during streamed edit", func(t *testing.T) {
		v := rasm.Init(&VirtualList{
			Count: 20,
			Build: rows(func(int) int {
				return 150
			}, new(int)),
			Estimate:  25,
			FollowEnd: true,
		})
		s := coretest.New(v, 200, 100)

		defer s.Close()

		s.Frame()
		s.ScrollPx(v.X+5, v.Y+5, 0, 10, 0)
		v.Refresh(19)
		s.Frame()
		require.Equal(t, v.Y-40, v.ChildBase(0).Y)
	})
}

func rows(height func(int) int, measures *int) func(int) rasm.Widget {
	return func(i int) rasm.Widget {
		r := &testRow{index: i, height: height(i), measures: measures}
		rasm.InitBase(r)
		r.SetEvents(true)

		return r
	}
}

func (r *trackedRow) Init() {
	r.inits++

	r.height = 25
	rasm.InitBase(r)
}

func (r *trackedRow) ClearEdit() {
	if r.clear != nil {
		r.clear()
	}
}

func (r *trackedRow) Destroy() {
	if r.destroy != nil {
		r.destroy()
	}
}

func trackedList(follow bool) *VirtualList {
	return rasm.Init(&VirtualList{
		Count: 20,
		Build: func(i int) rasm.Widget {
			return &trackedRow{index: i, measures: new(int)}
		},
		Estimate:  25,
		FollowEnd: follow,
	})
}

func indices(v *VirtualList) []int {
	result := make([]int, v.ChildCount())
	for i := range result {
		result[i] = rasm.As[*trackedRow](v.Child(i)).index
	}

	return result
}
