// SPDX-License-Identifier: GPL-3.0-or-later
package rasm_test

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/reorderable"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
	"github.com/stretchr/testify/require"
)

type scaleTree struct {
	rasm.Base
	rasm.Container
	before, after float32
}

func (w *scaleTree) DrawTree(rd *rasm.Renderer) {
	w.before = rd.TextScale
	rasm.DrawKids(w, rd)

	w.after = rd.TextScale
}

func TestDrawTreeIn(t *testing.T) {
	parent, child := &scaleTree{}, &scaleTree{}
	rasm.InitBase(parent, parent.Component())
	rasm.InitBase(child)
	parent.Add(child)

	parent.FontScale = 2

	rd := rasm.NewRenderer()
	rd.BeginFrame(gpu.NewRaster(80, 48), 80, 48)

	rd.TextScale = 3
	rasm.DrawTree(parent, rd)
	require.InDelta(t, 2, parent.before, 0)
	require.InDelta(t, 1, child.before, 0)
	require.InDelta(t, 2, parent.after, 0)
	require.InDelta(t, 3, rd.TextScale, 0)
}

func renderRig(t *testing.T) (*rasm.Context, *gpu.Raster, *rasm.Base) {
	t.Helper()

	r := gpu.NewRaster(200, 100)
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	root.Add(text.New("Hello render", text.Opt{}))

	return ctx, r, &root.Base
}

func TestContext_Configure(t *testing.T) {
	ctx, r, root := renderRig(t)
	require.True(t, ctx.Configure(200, 100))
	require.False(t, ctx.Configure(200, 100))
	require.Equal(t, 200, ctx.WinW)
	require.Equal(t, 100, ctx.WinH)
	require.True(t, ctx.Configure(240, 120))
	require.Equal(t, 240, ctx.WinW)
	require.True(t, root.W >= 240 || ctx.LayoutDirty)

	_ = r
}

type redrawProbe struct {
	rasm.Base
	measures, arrangements int
}

func (p *redrawProbe) Measure(*rasm.Renderer) (width, height float32) {
	p.measures++

	return 40, 20
}

func (p *redrawProbe) Arrange(*rasm.Renderer) {
	p.arrangements++
}

type clippedColumn struct {
	column.Column
}

func (c *clippedColumn) Arrange(rd *rasm.Renderer) {
	c.Column.Arrange(rd)
	c.SetGeometry(rasm.Geom{HasClip: true, Clip: rasm.NodeRect(c)})
}

func TestBase_Redraw(t *testing.T) {
	t.Run("stationary drag", func(t *testing.T) {
		first := text.New("First", text.Opt{})
		last := text.New("Last", text.Opt{})
		stack := reorderable.New(reorderable.Opt{}, first, text.New("Middle", text.Opt{}), last)
		s := coretest.New(stack, 200, 200)

		defer s.Close()

		s.Ctx.SetAnimations(false)
		s.Frame()
		s.Press(first.X/2, first.Y+first.H/2, 0)
		s.Motion(first.X/2, last.Y+last.H/2, 0)

		r := s.Frame()
		require.Same(t, &stack.Base, s.Ctx.Grab)

		first.ColorText, first.HasColorText = [4]uint8{255, 0, 0, 255}, true
		first.Redraw()

		_, err := s.Ctx.Render(r, 200, 200, false)
		require.NoError(t, err)
		require.True(t, slices.Equal(r.Pixels(), s.Frame().Pixels()))
		s.Cancel(0)
	})

	t.Run("reflow moves a clipped sibling", func(t *testing.T) {
		title := text.New("Title", text.Opt{})
		next := &clippedColumn{}
		next.InitFor(next)
		next.Add(text.New("Moved", text.Opt{}))

		ctx, draw := redrawFrames(t, column.New(column.Opt{Spacing: new(50)}, title, next))
		draw()

		before := next.Geom.Clip

		title.Text = "Title\nSubtitle\nMore"
		title.Redraw()

		partial := slices.Clone(draw())

		require.False(t, before.Overlaps(next.Geom.Clip))

		ctx.Redraw()
		require.True(t, slices.Equal(partial, draw()))
	})

	t.Run("clipped overflow stays inside sidebar", func(t *testing.T) {
		title := text.New(strings.Repeat("Line\n", 12), text.Opt{})
		short := column.New(column.Opt{}, title)
		short.SetGeometry(rasm.Geom{Reqh: 60, HasClip: true, Clip: image.Rect(0, 0, 200, 60)})

		sidebar := column.New(column.Opt{}, short)
		next := text.New("Unrelated", text.Opt{})
		ctx, draw := redrawFrames(t, column.New(column.Opt{Spacing: new(30)}, sidebar, next))
		draw()
		require.Greater(t, title.H, next.Y)

		var damage image.Rectangle

		ctx.Trace = &rasm.Trace{Region: func(region image.Rectangle) { damage = damage.Union(region) }}

		sidebar.Redraw()
		draw()
		require.False(t, damage.Empty())
		require.False(t, damage.Overlaps(rasm.NodeRect(next)), "damage: %v", damage)
	})

	for _, tc := range []struct {
		name    string
		padding int
		wrap    bool
	}{
		{"wrap", 4, true},
		{"wrap at a new width", 16, true},
		{"color", 4, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title := text.New("Search", text.Opt{Wrap: true})
			apply := button.New("Apply", button.Opt{})
			sidebar := column.New(column.Opt{Padding: 4}, title, apply)
			next := newDot()
			left := column.New(column.Opt{Spacing: new(120)}, sidebar, next)
			other := &redrawProbe{}
			rasm.InitBase(other)

			ctx := rasm.NewContext(row.New(row.Opt{Spacing: new(17)}, left, other))

			defer ctx.Free()

			ctx.SetAnimations(false)

			const width, height = 342, 330

			r := gpu.NewRaster(width, height)
			draw := func() {
				_, err := ctx.Render(r, width, height, false)
				require.NoError(t, err)
			}
			geometry := func() [3]rasm.Rect {
				return [3]rasm.Rect{title.LayoutRect, apply.LayoutRect, next.LayoutRect}
			}

			draw()

			before, pixels := geometry(), slices.Clone(r.Pixels())
			measures, arrangements := other.measures, other.arrangements

			var regions []image.Rectangle

			ctx.Trace = &rasm.Trace{Region: func(r image.Rectangle) { regions = append(regions, r) }}

			if tc.wrap {
				title.Text = "Search results for the current project and its dependencies"
				title.Bold = true
				sidebar.Padding = tc.padding
			} else {
				title.ColorText, title.HasColorText = [4]uint8{255, 0, 0, 255}, true
			}

			require.False(t, ctx.NeedsRender())
			sidebar.Redraw()
			draw()
			require.Equal(t, measures, other.measures)
			require.Equal(t, arrangements, other.arrangements)
			require.False(t, slices.Equal(pixels, r.Pixels()))

			after := geometry()

			if tc.wrap {
				require.Greater(t, title.H, before[0].Snap().Dy())
				require.Greater(t, apply.Y, before[1].Snap().Min.Y)
				require.Greater(t, next.Y, before[2].Snap().Min.Y)
				require.Greater(t, rasm.NaturalW(title, ctx.RD), title.LayoutRect.W())
			} else {
				require.Equal(t, before, after)
				require.Len(t, regions, 1)
				require.False(t, regions[0].Overlaps(rasm.NodeRect(next)))
			}

			for i, w := range []rasm.Widget{title, apply, next} {
				require.Equal(t, after[i].Snap(), rasm.NodeRect(w))

				if i < 2 || tc.wrap {
					require.True(t, slices.ContainsFunc(regions, before[i].Snap().In))
					require.True(t, slices.ContainsFunc(regions, after[i].Snap().In))
				}
			}

			for _, region := range regions {
				require.False(t, region.Overlaps(rasm.NodeRect(other)))
			}

			copy(pixels, r.Pixels())
			ctx.MeasureReset()
			draw()
			require.Equal(t, after, geometry())
			require.True(t, slices.Equal(pixels, r.Pixels()))
		})
	}

	t.Run("growing text respects a column clip", func(t *testing.T) {
		title := text.New("Line", text.Opt{})
		sidebar := column.New(column.Opt{}, title)
		clip := image.Rect(0, 0, 200, 60)
		sidebar.SetGeometry(rasm.Geom{Reqh: 60, HasClip: true, Clip: clip})

		next := text.New("Unrelated", text.Opt{})
		ctx, draw := redrawFrames(t, column.New(column.Opt{Spacing: new(30)}, sidebar, next))
		draw()

		require.Equal(t, 90, next.Y)

		check := func() {
			t.Helper()

			var (
				damage   image.Rectangle
				drewNext bool
			)

			ctx.Trace = &rasm.Trace{
				Region: func(region image.Rectangle) { damage = damage.Union(region) },
				Draw:   func(n *rasm.Base, _ image.Rectangle) { drewNext = drewNext || n == &next.Base },
			}

			partial := slices.Clone(draw())

			require.False(t, damage.Empty())
			require.True(t, damage.In(clip), "damage: %v", damage)
			require.False(t, drewNext)

			ctx.Trace = nil
			ctx.Redraw()
			require.True(t, slices.Equal(partial, draw()))
		}

		title.Text = "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11"
		title.Redraw()
		check()

		sidebar.Padding = 4
		sidebar.Redraw()
		check()

		sidebar.Geom.Clip.Max.Y = 25
		sidebar.Redraw()
		check()
	})

	t.Run("visible overflow from a zero-height column", func(t *testing.T) {
		title := text.New("Search", text.Opt{})
		sidebar := column.New(column.Opt{}, title)
		ctx := rasm.NewContext(column.New(column.Opt{Items: []flex.Item{{Basis: new(float32)}}}, sidebar))

		defer ctx.Free()

		r := gpu.NewRaster(200, 80)
		_, err := ctx.Render(r, 200, 80, true)
		require.NoError(t, err)
		require.Zero(t, sidebar.H)
		require.Positive(t, title.H)

		title.ColorText, title.HasColorText = [4]uint8{255, 0, 0, 255}, true

		sidebar.Redraw()

		_, err = ctx.Render(r, 200, 80, false)
		require.NoError(t, err)

		partial := slices.Clone(r.Pixels())

		_, err = ctx.Render(r, 200, 80, true)
		require.NoError(t, err)
		require.True(t, slices.Equal(partial, r.Pixels()))
	})

	for _, tc := range []struct {
		name string
		clip int
	}{
		{"viewport", 0},
		{"explicit clip", 40},
	} {
		t.Run("replacing overflow with "+tc.name, func(t *testing.T) {
			label := "A"
			list := virtuallist.New(1, func(int) rasm.Widget {
				return text.New(strings.Repeat(label+"\n", 14)+label, text.Opt{})
			}, virtuallist.Opt{})

			clip := image.Rect(0, 0, 200, 60)
			if tc.clip != 0 {
				clip.Max.Y = tc.clip
				list.SetGeometry(rasm.Geom{HasClip: true, Clip: clip})
			}

			next := text.New("Unrelated", text.Opt{})
			layout := column.Opt{Spacing: new(30), Items: []flex.Item{{Basis: new(float32(60))}}}
			ctx, draw := redrawFrames(t, column.New(layout, list, next))
			draw()
			require.Equal(t, 90, next.Y)
			require.Greater(t, list.ChildBase(0).H, next.Y)

			var damage image.Rectangle

			ctx.Trace = &rasm.Trace{Region: func(region image.Rectangle) { damage = damage.Union(region) }}
			label = "B\nB"

			list.Refresh(0)

			partial := slices.Clone(draw())

			require.False(t, damage.Empty())
			require.True(t, damage.In(clip), "damage: %v", damage)

			ctx.Trace = nil
			ctx.Redraw()
			require.True(t, slices.Equal(partial, draw()))
		})
	}

	t.Run("mounted rows at unchanged bounds", func(t *testing.T) {
		var built int

		list := virtuallist.New(1_000_000, func(int) rasm.Widget {
			built++

			return rasm.InitBase(&redrawProbe{}).Widget()
		}, virtuallist.Opt{})
		s := coretest.New(list, 160, 80)

		defer s.Close()

		s.Frame()
		require.Equal(t, 4, list.ChildCount())

		first := rasm.As[*redrawProbe](list.Child(0))
		measures, arrangements := first.measures, first.arrangements

		list.Invalidate()
		require.False(t, s.Ctx.LayoutDirty)
		s.Frame()
		require.Equal(t, measures, first.measures)
		require.Equal(t, arrangements, first.arrangements)

		list.Redraw()
		s.Frame()
		require.Equal(t, 4, built)
		require.Greater(t, first.measures, measures)
		require.Greater(t, first.arrangements, arrangements)
	})
}

func TestBase_SetGeometry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		nested bool
		child  bool
	}{
		{"clip overflowing disclosure", false, false},
		{"clip column around overflowing disclosure", true, false},
		{"clip overflowing disclosure and redraw text", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title := text.New(strings.Repeat("Line\n", 9)+"Line", text.Opt{})
			details := disclosure.New("Details", disclosure.Opt{}, title)
			details.SetGeometry(rasm.Geom{Reqh: 60})

			owner := &details.Base
			if tc.nested {
				owner = column.New(column.Opt{}, details).BaseWidget()
			}

			ctx, draw := redrawFrames(t, column.New(column.Opt{}, owner))
			draw()
			require.Equal(t, 60, owner.H)
			require.Greater(t, title.Y+title.H, owner.H)

			owner.SetGeometry(rasm.Geom{Reqh: 60, HasClip: true, Clip: rasm.NodeRect(owner)})

			title.Text = "End"
			if tc.child {
				title.Redraw()
			} else {
				details.Redraw()
			}

			partial := slices.Clone(draw())

			ctx.Redraw()
			require.True(t, slices.Equal(partial, draw()))
		})
	}
}

func redrawFrames(t *testing.T, root rasm.Widget) (*rasm.Context, func() []uint32) {
	t.Helper()

	ctx := rasm.NewContext(root)
	t.Cleanup(ctx.Free)
	ctx.SetAnimations(false)

	r := gpu.NewRaster(200, 200)

	return ctx, func() []uint32 {
		t.Helper()

		_, err := ctx.Render(r, 200, 200, false)
		require.NoError(t, err)

		return r.Pixels()
	}
}

func TestContext_Redraw(t *testing.T) {
	t.Run("changes in independent branches", func(t *testing.T) {
		left := text.New("A", text.Opt{})
		right := text.New("B", text.Opt{})
		ctx := rasm.NewContext(row.New(row.Opt{}, left, right))

		defer ctx.Free()

		r := gpu.NewRaster(320, 100)
		_, err := ctx.Render(r, 320, 100, false)
		require.NoError(t, err)

		left.Text, right.Text = "Search results", "Preferences"

		ctx.Redraw()
		require.True(t, ctx.LayoutDirty)
		require.True(t, ctx.FullDirty)

		var regions []image.Rectangle

		ctx.Trace = &rasm.Trace{Region: func(r image.Rectangle) { regions = append(regions, r) }}
		_, err = ctx.Render(r, 320, 100, false)
		require.NoError(t, err)
		require.Equal(t, []image.Rectangle{image.Rect(0, 0, 320, 100)}, regions)

		for _, label := range []*text.Text{left, right} {
			width, _ := label.CachedSize()
			require.InDelta(t, label.Width(ctx.RD, label.Text), width, 0)
		}
	})

	for _, scope := range []string{"widget", "window"} {
		t.Run(scope+" preserves edit notifications and undo", func(t *testing.T) {
			var calls, events int

			check := checkbox.New("Enabled", false, checkbox.Opt{OnChange: func(bool) { calls++ }})
			sidebar := column.New(column.Opt{}, check)
			redraw := sidebar.Redraw
			apply := button.New("Apply", button.Opt{OnClick: func() {
				check.Value, sidebar.Padding = 1, 8

				redraw()
			}})
			s := coretest.New(column.New(column.Opt{}, sidebar, apply), 160, 100)

			defer s.Close()

			if scope == "window" {
				redraw = s.Ctx.Redraw
			}

			s.Ctx.Tap = func(e rasm.Event) {
				if _, ok := e.(rasm.ChangeEvent); ok {
					events++
				}
			}
			s.Frame()

			s.Click(apply.X+5, apply.Y+5, 0)
			s.Frame()
			require.InDelta(t, 1, check.Value, 0)
			require.Zero(t, calls)
			require.Zero(t, events)

			undo, redo := s.Ctx.History.Depth()
			require.Zero(t, undo)
			require.Zero(t, redo)

			s.Click(check.X+5, check.Y+5, 0)
			require.Equal(t, 1, calls)
			require.Equal(t, 1, events)
			redraw()
			s.Frame()
			require.Equal(t, 1, calls)
			require.Equal(t, 1, events)

			undo, redo = s.Ctx.History.Depth()
			require.Equal(t, 1, undo)
			require.Zero(t, redo)
			require.True(t, s.Ctx.History.Undo())
			require.InDelta(t, 1, check.Value, 0)
		})
	}
}
