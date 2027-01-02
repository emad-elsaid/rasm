// SPDX-License-Identifier: GPL-3.0-or-later
package rasm_test

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/eyedropper"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/reorderable"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
	"github.com/stretchr/testify/require"
)

type scaleTree struct {
	rasm.Base
	rasm.Container

	before, after float32
}

type redrawProbe struct {
	rasm.Base

	measures, arrangements int
}

type clippedColumn struct {
	column.Column
}

func (w *scaleTree) DrawTree(rd *rasm.Renderer) {
	w.before = rd.TextScale
	rasm.DrawKids(w, rd)

	w.after = rd.TextScale
}

func TestNaturalAtWidth(t *testing.T) {
	for _, control := range []rasm.Widget{
		&badge.Badge{}, &button.Button{}, &menubutton.Menubutton{}, &toggle.Toggle{}, &toggle.Toggle{Switch: true},
		&checkbox.Checkbox{}, &radio.Radio{Value: 1},
	} {
		n := rasm.InitWidget(control)
		t.Run(n.Type()+" caption scale overrides parent", func(t *testing.T) {
			rd := rasm.NewRenderer()
			caption := rasm.As[*text.Text](n.Child(0))
			caption.SetText("Open recent files")

			sample := func() (float32, float32, image.Rectangle, []uint32) {
				raster := coretest.Frame(rd, 500, 120)
				w, h := rasm.Natural(n, rd)
				rasm.Arrange(n, 3.4, 4.6, w, h, rd)
				rasm.DrawTree(n, rd)

				return w, h, rasm.NodeRect(caption), raster.Pixels()
			}

			w, h, label, pixels := sample()

			caption.SetFontScale(2)

			wide, tall, scaledLabel, scaledPixels := sample()
			require.Greater(t, wide, w)
			require.Greater(t, tall, h)
			require.False(t, slices.Equal(pixels, scaledPixels))

			n.SetFontScale(2)
			caption.SetFontScale(0)

			gotW, gotH, gotLabel, gotPixels := sample()
			require.InDelta(t, wide, gotW, 0)
			require.InDelta(t, tall, gotH, 0)
			require.Equal(t, scaledLabel, gotLabel)
			require.True(t, slices.Equal(scaledPixels, gotPixels))

			caption.SetFontScale(1)

			gotW, gotH, gotLabel, gotPixels = sample()
			require.InDelta(t, w, gotW, 0)
			require.InDelta(t, h, gotH, 0)
			require.Equal(t, label, gotLabel)
			require.True(t, slices.Equal(pixels, gotPixels))
		})
	}

	t.Run("labeled controls fit the inherited line height", func(t *testing.T) {
		controls := []rasm.Widget{
			&button.Button{String: "Open"},
			&checkbox.Checkbox{Label: text.Text{String: "Enabled"}},
			&radio.Radio{Label: text.Text{String: "Enabled"}},
			&dropdown.Dropdown{Items: []string{"Enabled"}},
			&number.Number{},
			&textfield.TextField{Text: "File"},
		}
		parent := rasm.Init(&column.Column{Content: controls})
		parent.SetFontScale(2)

		rd := rasm.NewRenderer()
		scaled := rasm.NewRenderer()

		scaled.TextScale = 2

		for _, control := range controls {
			_, h := rasm.Natural(control, rd)
			require.GreaterOrEqual(t, h, scaled.LineHeight(), "%T", control)
		}
	})

	t.Run("inherited scale changes control unit", func(t *testing.T) {
		control := &number.Number{}
		parent := rasm.Init(&column.Column{Content: []rasm.Widget{control}})
		ctx := rasm.NewContext(parent)
		t.Cleanup(ctx.Free)

		ctx.SetFontSize(11)
		ctx.SetScale(1.25)

		_, initial := rasm.NaturalAtWidth(control, ctx.RD, 500)
		require.InDelta(t, 24.34375, initial, 0.001)
		parent.SetFontScale(2)

		_, scaled := rasm.NaturalAtWidth(control, ctx.RD, 500)
		require.InDelta(t, 46.6875, scaled, 0.001)
		require.Greater(t, scaled, initial)

		control.SetFontScale(0.75)

		_, local := rasm.NaturalAtWidth(control, ctx.RD, 500)
		require.InDelta(t, 18.7578125, local, 0.001)
	})

	t.Run("fallback size inherits font scale", func(t *testing.T) {
		child := &eyedropper.Eyedropper{}
		parent := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		parent.SetFontScale(1.5)

		rd := rasm.NewRenderer()
		w, h := rasm.Natural(child, rd)
		require.InDelta(t, 164, w, 0)
		require.InDelta(t, 41, h, 0)
		require.InDelta(t, 1, rd.TextScale, 0)

		child.SetFontScale(1)

		_, h = rasm.Natural(child, rd)
		require.InDelta(t, 28, h, 0)
	})

	t.Run("inherited scale changes cached text metrics once", func(t *testing.T) {
		label := &text.Text{String: "Open"}
		parent := rasm.Init(&column.Column{Content: []rasm.Widget{label}})
		rd := rasm.NewRenderer()
		w, h := rasm.Natural(label, rd)
		rasm.Arrange(parent, 0, 0, 240, 100, rd)
		parent.SetFontScale(2)

		scaled := rasm.NewRenderer()

		scaled.TextScale = 2
		require.InDelta(t, scaled.TextWidth("Open", false), rasm.NaturalW(label, rd), 0)

		_, height := rasm.Natural(parent, rd)
		require.InDelta(t, scaled.LineHeight(), height, 0)
		rasm.Arrange(parent, 0, 0, 240, 100, rd)
		require.InDelta(t, height, label.LayoutRect.H(), 0)
		require.Zero(t, label.FontScale)

		label.SetFontScale(1)
		require.InDelta(t, w, rasm.NaturalW(label, rd), 0)

		_, height = rasm.Natural(parent, rd)
		require.InDelta(t, h, height, 0)
	})

	t.Run("measuring a virtual viewport builds no rows", func(t *testing.T) {
		built := 0
		list := rasm.Init(&virtuallist.VirtualList{Count: 100, Build: func(int) rasm.Widget {
			built++

			return &text.Text{String: "Row"}
		}})
		rd := rasm.NewRenderer()

		rasm.NaturalAtWidth(list, rd, 200)
		require.Zero(t, built)
		rasm.Layout(list, rd, rasm.Tight(200, 80))
		require.Zero(t, built)

		list.SetFontScale(2)
		rasm.Arrange(list, 0, 0, 200, 80, rd)

		before := built
		require.Positive(t, before)

		scaled := rasm.NewRenderer()

		scaled.TextScale = 2
		require.InDelta(t, scaled.LineHeight(), list.ChildBase(0).LayoutRect.H(), 0)

		rasm.NaturalAtWidth(list, rd, 90)
		require.Equal(t, before, built)
	})

	t.Run("discarded width cannot move the next row", func(t *testing.T) {
		for _, name := range []string{"column", "grid"} {
			t.Run(name, func(t *testing.T) {
				root := resizeTree(name)
				ctx := rasm.NewContext(root)

				defer ctx.Free()

				ctx.Configure(480, 240)

				next := ctx.Root().ChildBase(3)
				top := next.Y
				_, narrow := rasm.NaturalAtWidth(root, ctx.RD, 120)
				require.Greater(t, narrow, ctx.Root().LayoutRect.H())

				rasm.Arrange(root, 0, 10, 480, ctx.Root().LayoutRect.H(), ctx.RD)
				require.Equal(t, top+10, next.Y)
			})
		}
	})

	for _, tc := range []struct {
		name string
		item flex.Item
	}{
		{"nested portions", flex.Portion(1)},
		{"nested growth", flex.Item{Grow: 1, Shrink: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			label := &text.Text{String: "Open recent files", Wrap: true}

			label.ParagraphStyle = func(*rasm.Renderer, int) (color.NRGBA, float32) {
				calls++

				return color.NRGBA{}, 0
			}

			var root rasm.Widget = label

			for range 10 {
				root = &flex.Flex{DefaultItem: tc.item, Content: []rasm.Widget{root}}
			}

			ctx := rasm.NewContext(rasm.Init(root))
			defer ctx.Free()

			ctx.Configure(260, 100)

			calls = 0

			ctx.Configure(90, 100)
			require.Equal(t, 90, label.W)
			require.LessOrEqual(t, calls, 2)
		})
	}

	t.Run("wrapping changes height without moving the widget", func(t *testing.T) {
		w := rasm.Init(&text.Text{String: "Word wrap", Wrap: true})
		rd := rasm.NewRenderer()
		width, line := rasm.Natural(w, rd)
		rasm.Arrange(w, 10, 20, width, line, rd)

		before := w.LayoutRect
		preferred, wrapped := rasm.NaturalAtWidth(w, rd, rd.TextWidth("Word ", false))
		require.InDelta(t, width, preferred, 0)
		require.InDelta(t, 2*line, wrapped, 0)
		require.Equal(t, before, w.LayoutRect)

		_, expanded := rasm.Natural(w, rd)
		require.InDelta(t, line, expanded, 0)
	})

	for _, name := range []string{"column", "flex", "grid", "scroll", "list"} {
		t.Run(name, func(t *testing.T) {
			ctx := rasm.NewContext(resizeTree(name))
			defer ctx.Free()

			passes := 0

			ctx.Trace = &rasm.Trace{Phase: func(phase rasm.Phase, start bool) {
				if start && phase == rasm.PhaseMeasure {
					passes++
				}
			}}

			for _, width := range []int{480, 240, 241, 401, 147, 480} {
				passes = 0

				ctx.Configure(width, 240)

				require.False(t, ctx.LayoutDirty, "width %d", width)
				require.Equal(t, 1, passes, "width %d", width)
			}
		})
	}
}

func TestDrawTreeIn(t *testing.T) {
	t.Run("button palette applies only to its contents", func(t *testing.T) {
		b := &button.Button{String: "Open"}
		label := &text.Text{String: "Next"}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{b, label}})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.SetAnimations(false)
		ctx.SetTheme("light")
		b.SetActiveDefault(true)

		var seen []color.NRGBA

		ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
			if n == &b.Text.Base || n == &label.Base {
				rd := rasm.RendererOf(n)

				seen = append(seen, rd.Foreground, rd.Background)
			}
		}}

		_, err := ctx.Render(gpu.NewRaster(200, 80), 200, 80, true)
		require.NoError(t, err)

		p := ctx.ThemeSnapshot()
		require.Equal(t, []color.NRGBA{p.Regular.TextSel, p.Regular.InnerSel, p.Text, p.RegionBg}, seen)
	})

	t.Run("partial repaint skips distant controls", func(t *testing.T) {
		first := &button.Button{String: "Open"}
		last := &textfield.TextField{Label: "Name", Text: "Cube"}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{first, &text.Text{String: "Gap"}, last}})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		frame := gpu.NewRaster(200, 100)
		_, err := ctx.Render(frame, 200, 100, true)
		require.NoError(t, err)

		var drawn []*rasm.Base

		ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
			drawn = append(drawn, n)
		}}

		first.Invalidate()

		_, err = ctx.Render(frame, 200, 100, false)
		require.NoError(t, err)
		require.True(t, slices.Contains(drawn, &first.Base))
		require.False(t, slices.Contains(drawn, &last.Base))
	})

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
	require.InDelta(t, 2, child.before, 0)
	rasm.DrawTree(child, rd)
	require.InDelta(t, 2, child.before, 0)

	child.FontScale = 1

	rasm.DrawTree(parent, rd)
	require.InDelta(t, 1, child.before, 0)
	require.InDelta(t, 2, parent.after, 0)
	require.InDelta(t, 3, rd.TextScale, 0)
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

func TestBase_Redraw(t *testing.T) {
	t.Run("stationary drag", func(t *testing.T) {
		first := &text.Text{String: "First"}
		last := &text.Text{String: "Last"}
		stack := &reorderable.Reorderable{Content: []rasm.Widget{first, &text.Text{String: "Middle"}, last}}
		s := coretest.New(stack, 200, 200)

		defer s.Close()

		s.Ctx.SetAnimations(false)
		s.Frame()
		s.Press(first.X/2, first.Y+first.H/2, 0)
		s.Motion(first.X/2, last.Y+last.H/2, 0)

		r := s.Frame()
		require.Same(t, &stack.Base, s.Ctx.Grab)

		first.Color = &color.NRGBA{255, 0, 0, 255}
		first.Redraw()

		_, err := s.Ctx.Render(r, 200, 200, false)
		require.NoError(t, err)
		require.True(t, slices.Equal(r.Pixels(), s.Frame().Pixels()))
		s.Cancel(0)
	})

	t.Run("reflow moves a clipped sibling", func(t *testing.T) {
		title := &text.Text{String: "Title"}
		next := &clippedColumn{}
		next.InitFor(next)
		next.Add(&text.Text{String: "Moved"})

		ctx, draw := redrawFrames(t, &column.Column{Spacing: 50, Content: []rasm.Widget{title, next}})
		draw()

		before := next.Geom.Clip

		title.String = "Title\nSubtitle\nMore"
		title.Redraw()

		partial := slices.Clone(draw())

		require.False(t, before.Overlaps(next.Geom.Clip))

		ctx.Redraw()
		require.True(t, slices.Equal(partial, draw()))
	})

	t.Run("clipped overflow stays inside sidebar", func(t *testing.T) {
		title := &text.Text{String: strings.Repeat("Line\n", 12)}
		short := rasm.Init(&column.Column{Content: []rasm.Widget{title}})
		short.SetGeometry(rasm.Geom{Reqh: 60, HasClip: true, Clip: image.Rect(0, 0, 200, 60)})

		sidebar := &column.Column{Content: []rasm.Widget{short}}
		next := &text.Text{String: "Unrelated"}
		ctx, draw := redrawFrames(t, &column.Column{Spacing: 30, Content: []rasm.Widget{sidebar, next}})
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
			title := rasm.Init(&text.Text{String: "Search", Wrap: true})
			apply := rasm.Init(&button.Button{String: "Apply"})
			sidebar := rasm.Init(&column.Column{Padding: 4, Content: []rasm.Widget{title, apply}})
			next := newDot()
			left := rasm.Init(&column.Column{Spacing: 120, Content: []rasm.Widget{sidebar, next}})
			other := &redrawProbe{}
			rasm.InitBase(other)

			ctx := rasm.NewContext(rasm.Init(&row.Row{Spacing: 17, Content: []rasm.Widget{left, other}}))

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
				title.String = "Search results for the current project and its dependencies"
				title.Bold = true
				sidebar.Padding = tc.padding
			} else {
				title.Color = &color.NRGBA{255, 0, 0, 255}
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
		title := rasm.Init(&text.Text{String: "Line"})
		sidebar := rasm.Init(&column.Column{Content: []rasm.Widget{title}})
		clip := image.Rect(0, 0, 200, 60)
		sidebar.SetGeometry(rasm.Geom{Reqh: 60, HasClip: true, Clip: clip})

		next := rasm.Init(&text.Text{String: "Unrelated"})
		ctx, draw := redrawFrames(t, &column.Column{Spacing: 30, Content: []rasm.Widget{sidebar, next}})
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

		title.String = "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11"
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
		title := rasm.Init(&text.Text{String: "Search"})
		sidebar := rasm.Init(&column.Column{Content: []rasm.Widget{title}})
		ctx := rasm.NewContext(
			rasm.Init(&column.Column{Items: []flex.Item{{Basis: flex.ZeroBasis}}, Content: []rasm.Widget{sidebar}}),
		)

		defer ctx.Free()

		r := gpu.NewRaster(200, 80)
		_, err := ctx.Render(r, 200, 80, true)
		require.NoError(t, err)
		require.Zero(t, sidebar.H)
		require.Positive(t, title.H)

		title.Color = &color.NRGBA{255, 0, 0, 255}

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
			list := rasm.Init(&virtuallist.VirtualList{
				Count: 1,
				Build: func(int) rasm.Widget {
					return &text.Text{String: strings.Repeat(label+"\n", 14) + label}
				},
			})

			clip := image.Rect(0, 0, 200, 60)
			if tc.clip != 0 {
				clip.Max.Y = tc.clip
				list.SetGeometry(rasm.Geom{HasClip: true, Clip: clip})
			}

			next := &text.Text{String: "Unrelated"}
			ctx, draw := redrawFrames(t, &column.Column{
				Spacing: 30, Items: []flex.Item{{Basis: 60}}, Content: []rasm.Widget{list, next},
			})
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

		list := rasm.Init(&virtuallist.VirtualList{
			Count: 1_000_000,
			Build: func(int) rasm.Widget {
				built++

				return rasm.InitBase(&redrawProbe{}).Widget()
			},
		})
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
			title := rasm.Init(&text.Text{String: strings.Repeat("Line\n", 9) + "Line"})
			details := rasm.Init(
				&disclosure.Disclosure{Title: text.Text{String: "Details"}, Content: []rasm.Widget{title}},
			)
			details.SetGeometry(rasm.Geom{Reqh: 60})

			owner := &details.Base
			if tc.nested {
				owner = rasm.Init(&column.Column{Content: []rasm.Widget{details}}).BaseWidget()
			}

			ctx, draw := redrawFrames(t, rasm.Init(&column.Column{Content: []rasm.Widget{owner}}))
			draw()
			require.Equal(t, 60, owner.H)
			require.Greater(t, title.Y+title.H, owner.H)

			owner.SetGeometry(rasm.Geom{Reqh: 60, HasClip: true, Clip: rasm.NodeRect(owner)})

			title.String = "End"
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

func TestContext_Redraw(t *testing.T) {
	t.Run("changes in independent branches", func(t *testing.T) {
		left := rasm.Init(&text.Text{String: "A"})
		right := rasm.Init(&text.Text{String: "B"})
		ctx := rasm.NewContext(rasm.Init(&row.Row{Content: []rasm.Widget{left, right}}))

		defer ctx.Free()

		r := gpu.NewRaster(320, 100)
		_, err := ctx.Render(r, 320, 100, false)
		require.NoError(t, err)

		left.String, right.String = "Search results", "Preferences"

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
			require.InDelta(t, label.Width(ctx.RD, label.String), width, 0)
		}
	})

	for _, scope := range []string{"widget", "window"} {
		t.Run(scope+" preserves edit notifications and undo", func(t *testing.T) {
			var calls, events int

			check := rasm.Init(
				&checkbox.Checkbox{Label: text.Text{String: "Enabled"}, OnChange: func(bool) { calls++ }},
			)
			sidebar := rasm.Init(&column.Column{Content: []rasm.Widget{check}})
			redraw := sidebar.Redraw
			apply := rasm.Init(&button.Button{
				String: "Apply",
				OnClick: func() {
					check.Value, sidebar.Padding = 1, 8

					redraw()
				},
			})
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sidebar, apply}}), 160, 100)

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

func renderRig(t *testing.T) (*rasm.Context, *gpu.Raster, *rasm.Base) {
	t.Helper()

	r := gpu.NewRaster(200, 100)
	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)
	root.Add(rasm.Init(&text.Text{String: "Hello render"}))

	return ctx, r, &root.Base
}

func (p *redrawProbe) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	p.measures++

	return 40, 20
}

func (p *redrawProbe) Placed(_ *rasm.Renderer) {
	p.arrangements++
}

func (c *clippedColumn) Placed(_ *rasm.Renderer) {
	c.SetGeometry(rasm.Geom{HasClip: true, Clip: rasm.NodeRect(c)})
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
