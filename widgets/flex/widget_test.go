// SPDX-License-Identifier: GPL-3.0-or-later

package flex

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type heightLimitedRoot struct{ Flex }

func (r *heightLimitedRoot) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	width, height = rd.Place(
		rasm.Layout(r.Child(0), rd, rasm.Constraints{MaxWidth: rasm.Unbounded, MaxHeight: 10}),
		0,
		0,
	)

	return width, height
}

func TestFlex_Layout(t *testing.T) {
	t.Run("an unbounded width grows to fit both columns", func(t *testing.T) {
		col := &Flex{Direction: Column, Wrap: Wrap, Spacing: NoGap, Content: []rasm.Widget{child(), child()}}
		root := &heightLimitedRoot{Content: []rasm.Widget{col}}
		root.InitFor(root)

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		ctx.Configure(100, 100)
		require.Equal(t, 40, col.Box().W)
		require.False(t, ctx.LayoutDirty)
	})

	t.Run("fixed rows only probe cells that need their own height", func(t *testing.T) {
		probes := 0
		label := &text.Text{String: "wrapped text", Wrap: true}

		label.ParagraphStyle = func(*rasm.Renderer, int) (ink color.NRGBA, gap float32) {
			probes++

			return ink, gap
		}

		center := child()
		row := &Flex{Spacing: NoGap, Items: []Item{
			{Widget: label, Basis: 60, Margin: Insets{Top: 2, Bottom: 3}},
			{Widget: center, Basis: 20, AlignSelf: Center},
		}}
		root := rasm.Init(&Flex{Direction: Column, Items: []Item{{Widget: row, Basis: 40}}})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(80, 100)
		require.Equal(t, rasm.R(0, 2, 60, 35), label.Box().LayoutRect)
		require.Equal(t, rasm.R(60, 15, 20, 10), center.Box().LayoutRect)
		require.Zero(t, probes)

		_, height := rasm.Layout(row, ctx.RD, rasm.Loose(80)).Preferred()

		require.Positive(t, probes)
		require.InDelta(t, 2*ctx.RD.LineHeight()+5, height, 0.001)
	})

	t.Run("bounded column only retries when wrapping can change its width", func(t *testing.T) {
		a, b := child(), child()
		col := &Flex{Direction: Column, Wrap: Wrap, Spacing: NoGap, Content: []rasm.Widget{a, b}}
		root := rasm.Init(&Flex{Direction: Column, Items: []Item{{Widget: col, Basis: 40}}})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		passes := 0

		ctx.Trace = &rasm.Trace{Phase: func(phase rasm.Phase, start bool) {
			if start && phase == rasm.PhaseMeasure {
				passes++
			}
		}}

		for _, h := range []float32{40, 30, 10, 0, 40, 20} {
			passes = 0

			root.SetItem(col, Item{Basis: h})
			ctx.Configure(100, 100)
			ctx.Layout()

			limits := rasm.Loose(0)
			if h > 0 {
				limits.MaxHeight = h
			}

			width, _ := rasm.Layout(col, ctx.RD, limits).Preferred()
			if h == 10 {
				require.InDelta(t, 40, width, 0.001)
				require.Greater(t, b.Box().X, a.Box().X)
			} else {
				require.InDelta(t, 20, width, 0.001)
				require.Equal(t, a.Box().X, b.Box().X)
			}

			if h == 30 || h == 20 {
				require.Equal(t, 1, passes)
			}
		}
	})

	t.Run("a narrower probe can wrap a previously single column", func(t *testing.T) {
		rd := rasm.NewRenderer()
		row := func() rasm.Widget {
			return &Flex{Wrap: Wrap, Spacing: NoGap, Content: []rasm.Widget{child(), child()}}
		}
		col := rasm.Init(&Flex{Direction: Column, Wrap: Wrap, Spacing: NoGap, Content: []rasm.Widget{row(), row()}})
		rasm.Layout(col, rd, rasm.Tight(100, 20)).At(rd, 0, 0)

		width, _ := rasm.Layout(col, rd, rasm.Constraints{MaxWidth: 20, MaxHeight: 20}).Preferred()
		require.InDelta(t, 40, width, 0.001)
	})

	t.Run("font scale leaves fixed geometry subject to the viewport minimum", func(t *testing.T) {
		label := child()
		root := rasm.Init(&Flex{Content: []rasm.Widget{label}})
		root.SetFontScale(2)

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(100, 200)
		require.Equal(t, 200, root.Box().H)
		require.Equal(t, root.Box().H, label.Box().H)
		ctx.Configure(100, 12)
		require.Equal(t, 12, root.Box().H)
		require.Equal(t, root.Box().H, label.Box().H)
		ctx.Configure(100, 8)
		require.Equal(t, 10, root.Box().H)
	})

	for name, item := range map[string]Item{
		"stretch": {},
		"center":  {AlignSelf: Center, MaxWidth: 48},
	} {
		t.Run("wrapped column narrows with "+name, func(t *testing.T) {
			rd := rasm.NewRenderer()
			label := &text.Text{String: "one two three four five six seven eight", Wrap: true}

			item.Widget = label
			item.Margin = Insets{Left: 3, Right: 5}

			tail := child()
			col := &Flex{Direction: Column, Wrap: Wrap, Spacing: NoGap, Items: []Item{item, {Widget: tail}}}
			ctx := rasm.NewContext(rasm.Init(&Flex{Direction: Column, Align: true, Content: []rasm.Widget{col}}))

			defer ctx.Free()

			ctx.Configure(480, 200)

			_, height := rasm.Layout(col, rd, rasm.Loose(68)).Preferred()
			width := float32(60)

			if item.MaxWidth > 0 {
				width = item.MaxWidth
			}

			_, want := rasm.Layout(label, rd, rasm.Loose(width)).Preferred()

			ctx.Configure(68, 200)
			require.InDelta(t, want+10, height, 0.001)
			require.InDelta(t, want+10, col.Box().LayoutRect.H(), 0.001)
			require.InDelta(t, want, tail.Box().LayoutRect.Ymin, 0.001)
			require.Equal(t, rasm.R(3+(60-width)/2, 0, width, want), label.Box().LayoutRect)
			require.False(t, ctx.LayoutDirty)
		})
	}

	t.Run("fixed basis wraps before first placement", func(t *testing.T) {
		rd := rasm.NewRenderer()
		label := &text.Text{String: "one two three four five", Wrap: true}
		row := rasm.Init(&Flex{Items: []Item{{Widget: label, Basis: 48}}})
		width, height := rasm.Layout(row, rd, rasm.Loose(0)).Preferred()
		_, want := rasm.Layout(label, rd, rasm.Loose(48)).Preferred()

		require.InDelta(t, 48, width, 0.001)
		require.InDelta(t, want, height, 0.001)
	})

	t.Run("a column with no height limit stacks before wrapping", func(t *testing.T) {
		a, b := child(), child()
		w := &Flex{Direction: Column, Wrap: Wrap, Spacing: NoGap, Content: []rasm.Widget{a, b}}
		ctx := rasm.NewContext(rasm.Init(&Flex{Direction: Column, Content: []rasm.Widget{w}}))

		defer ctx.Free()

		ctx.Configure(100, 100)
		require.Equal(t, 20, w.Box().H)
		require.Equal(t, a.Box().X, b.Box().X)
		require.Equal(t, a.Box().Y+a.Box().H, b.Box().Y)
		require.False(t, ctx.LayoutDirty)
	})

	t.Run("nested rows inherit the aligned corners before layout", func(t *testing.T) {
		a, b := child(), child()
		first := &Flex{Content: []rasm.Widget{a}}
		last := &Flex{Content: []rasm.Widget{b}}
		root := rasm.Init(&Flex{Direction: Column, Align: true, Content: []rasm.Widget{first, last}})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(100, 100)
		require.Equal(t, rasm.CnrTL|rasm.CnrTR, a.Box().Corners)
		require.Equal(t, rasm.CnrBL|rasm.CnrBR, b.Box().Corners)
		root.SetAlign(false)
		ctx.Layout()
		require.Equal(t, rasm.CnrAll, a.Box().Corners)
		require.Equal(t, rasm.CnrAll, b.Box().Corners)
	})
}

func TestLayouter_Layout(t *testing.T) {
	const zero = ZeroBasis

	t.Run("retained edits match full layout and repaint", func(t *testing.T) {
		build := func(resolve ResolveItem) *Flex {
			return rasm.Init(&Flex{DefaultItem: Portion(1), Resolve: resolve, Content: []rasm.Widget{
				&text.Text{String: "Order"}, &text.Text{String: "Pending", Wrap: true}, &text.Text{String: "Total"},
			}})
		}
		row := build(nil)
		ref := build(func(_ *rasm.Renderer, _, _, _ *rasm.Base, item Item) Item { return item })
		ctx, full := rasm.NewContext(row), rasm.NewContext(ref)

		defer ctx.Free()
		defer full.Free()

		width := 240
		got, want := gpu.NewRaster(width, 100), gpu.NewRaster(width, 100)

		steps := []string{
			"initial", "edit", "override", "resize", "hide", "move", "replace", "theme", "scale", "reset",
			"defaults", "align", "direction",
		}
		for _, step := range steps {
			if step == "resize" {
				width = 300
				got, want = gpu.NewRaster(width, 100), gpu.NewRaster(width, 100)
			}

			for _, f := range []*Flex{row, ref} {
				switch step {
				case "edit":
					rasm.As[*text.Text](f.Child(1)).SetText("Awaiting payment confirmation")
				case "override":
					f.SetItem(f.Child(0), Item{Basis: 48, Order: 1})
				case "hide":
					f.ChildBase(0).SetVisible(false)
				case "move":
					f.Move(f.Child(2), 1)
				case "replace":
					f.ChildBase(1).Free()
					f.AddAt(&text.Text{String: "Paid"}, 1)
				case "theme":
					f.Ctx().SetTheme("light")
				case "scale":
					f.Ctx().SetScale(1.25)
				case "defaults":
					f.DefaultItem = Item{Basis: 64}
					f.Relayout()
				case "align":
					f.AlignItems = Center
					f.Relayout()
				case "direction":
					f.Direction = Column
					f.Relayout()
				case "reset":
					rasm.As[*text.Text](f.Child(1)).String = "Returned"
					f.Ctx().MeasureReset()
				}
			}

			full.MeasureReset()

			_, err := ctx.Render(got, width, 100, false)
			require.NoError(t, err)

			_, err = full.Render(want, width, 100, true)
			require.NoError(t, err)
			require.Equal(t, want.Pixels(), got.Pixels(), step)

			w, h := rasm.Layout(row, ctx.RD, rasm.Loose(0)).Preferred()
			refW, refH := rasm.Layout(ref, full.RD, rasm.Loose(0)).Preferred()
			require.InDelta(t, refW, w, 0, step)
			require.InDelta(t, refH, h, 0, step)

			for i, c := range row.ChildBases() {
				require.Equal(t, ref.ChildBase(i).Box().LayoutRect, c.Box().LayoutRect, step)
				require.Equal(t, ref.ChildBase(i).Box().Reach, c.Box().Reach, step)
			}
		}
	})

	tests := []struct {
		name                string
		opt                 Layouter
		left, right         Item
		wantLeft, wantRight rasm.Rect
	}{
		{
			"fixed items share automatic space",
			Layouter{Justify: Center},
			Item{AutoStart: true},
			Item{AutoStart: true},
			rasm.R(30, 0, 20, 40),
			rasm.R(80, 0, 20, 40),
		},
		{
			"auto and zero basis",
			Layouter{},
			Item{Grow: 1},
			Item{Basis: zero, Grow: 1},
			rasm.R(0, 0, 60, 40),
			rasm.R(60, 0, 40, 40),
		},
		{
			"redistribute capped growth",
			Layouter{},
			Item{Grow: 1, MaxWidth: 30},
			Item{Grow: 1},
			rasm.R(0, 0, 30, 40),
			rasm.R(30, 0, 70, 40),
		},
		{
			"minimum is a constraint not a basis",
			Layouter{},
			Item{Grow: 1, Basis: zero, MinWidth: 30},
			Item{Grow: 1, Basis: zero},
			rasm.R(0, 0, 50, 40),
			rasm.R(50, 0, 50, 40),
		},
		{
			"scaled shrink",
			Layouter{},
			Item{Basis: 90, Shrink: 1},
			Item{Basis: 60, Shrink: 1},
			rasm.R(0, 0, 60, 40),
			rasm.R(60, 0, 40, 40),
		},
		{
			"minimum freezes shrink",
			Layouter{},
			Item{Basis: 90, Shrink: 1, MinWidth: 70},
			Item{Basis: 60, Shrink: 1},
			rasm.R(0, 0, 70, 40),
			rasm.R(70, 0, 30, 40),
		},
		{
			"reverse and align",
			Layouter{Direction: RowReverse, AlignItems: Center},
			Item{},
			Item{AlignSelf: End},
			rasm.R(80, 15, 20, 10),
			rasm.R(60, 30, 20, 10),
		},
		{
			"reverse overflow",
			Layouter{Direction: RowReverse},
			Item{Basis: 60},
			Item{Basis: 60},
			rasm.R(40, 0, 60, 40), rasm.R(-20, 0, 60, 40),
		},
		{
			"invalid growth",
			Layouter{},
			Item{Grow: float32(math.NaN())},
			Item{Grow: 1},
			rasm.R(0, 0, 20, 40),
			rasm.R(20, 0, 80, 40),
		},
		{
			"column reverse",
			Layouter{Direction: ColumnReverse, Justify: SpaceBetween},
			Item{},
			Item{},
			rasm.R(0, 30, 100, 10),
			rasm.R(0, 0, 100, 10),
		},
		{
			"visual order",
			Layouter{Justify: SpaceEvenly},
			Item{Order: 1},
			Item{},
			rasm.R(60, 0, 20, 40),
			rasm.R(20, 0, 20, 40),
		},
		{
			"insets",
			Layouter{Insets: Insets{Left: 5, Top: 3, Bottom: 2}},
			Item{Margin: Insets{Left: 1, Right: 4, Top: 5}},
			Item{MaxHeight: 14},
			rasm.R(6, 8, 20, 30),
			rasm.R(30, 3, 20, 14),
		},
		{
			"reverse wrap",
			Layouter{Wrap: WrapReverse, AlignContent: SpaceAround},
			Item{Basis: 85},
			Item{},
			rasm.R(0, 25, 85, 10),
			rasm.R(0, 5, 20, 10),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := child(), child()

			tc.opt.Spacing = NoGap

			f := rasm.Init(&Flex{Layouter: tc.opt, Content: []rasm.Widget{a, b}})
			f.SetItem(a, tc.left)
			f.SetItem(b, tc.right)

			layoutRD := rasm.NewRenderer()
			rasm.Layout(f, layoutRD, rasm.Tight(100, 40)).At(layoutRD, 0, 0)
			require.Equal(t, tc.wantLeft, a.Box().LayoutRect)
			require.Equal(t, tc.wantRight, b.Box().LayoutRect)
			require.Same(t, a, f.Child(0))
		})
	}

	t.Run("non-stretched column clamps before wrapping", func(t *testing.T) {
		rd := rasm.NewRenderer()
		label := &text.Text{String: "Word wrap", Wrap: true}
		f := rasm.Init(&Flex{
			Direction: Column, AlignItems: Start,
			Items: []Item{{Widget: label, MaxWidth: rd.TextWidth("Word ", false)}},
		})
		_, h := rasm.Layout(f, rd, rasm.Loose(200)).Preferred()
		require.InDelta(t, 2*rd.LineHeight(), h, 0)
	})

	t.Run("retry after interrupted child measurement", func(t *testing.T) {
		c := child()
		f := rasm.Init(&Flex{AlignItems: Start, Content: []rasm.Widget{c}})
		rd := rasm.NewRenderer()
		r := rasm.R(0, 0, 20, 10)

		for _, run := range []func(){func() { rasm.Layout(f, rd, rasm.Loose(20)) }, func() { rasm.Layout(f, rd, rasm.Tight(r.W(), r.H())).At(rd, r.Xmin, r.Ymin) }} {
			c.ResetMeasurement()

			c.ParagraphStyle = func(*rasm.Renderer, int) (color.NRGBA, float32) { panic("measure") }

			require.PanicsWithValue(t, "measure", run)

			c.ParagraphStyle = nil

			rasm.Layout(f, rd, rasm.Tight(r.W(), r.H())).At(rd, r.Xmin, r.Ymin)
			require.Equal(t, r, c.Box().LayoutRect)
		}
	})

	t.Run("nested wrapping changes the remaining width twice", func(t *testing.T) {
		left := rasm.Init(
			&Flex{Direction: Column, Wrap: Wrap, Spacing: NoGap, Content: []rasm.Widget{child(), child()}},
		)
		right := rasm.Init(&Flex{Wrap: Wrap, Spacing: NoGap, Content: []rasm.Widget{child(), child(), child()}})
		row := rasm.Init(&Flex{
			Spacing: NoGap,
			Items:   []Item{{MaxHeight: 10}, Portion(1)},
			Content: []rasm.Widget{left, right},
		})
		footer := child()
		root := rasm.Init(&Flex{Direction: Column, Spacing: NoGap, Content: []rasm.Widget{row, footer}})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(80, 100)
		require.Equal(t, 40, right.Box().W)
		require.Equal(t, 20, footer.Box().Y)
		require.False(t, ctx.LayoutDirty)
	})

	t.Run("wrapped proportional items use the assigned width", func(t *testing.T) {
		a, b := child(), child()
		f := rasm.Init(&Flex{Wrap: Wrap, Spacing: NoGap, DefaultItem: Portion(1), Content: []rasm.Widget{a, b}})
		rd := rasm.NewRenderer()
		rasm.Layout(f, rd, rasm.Tight(30, 10)).At(rd, 0, 0)

		w, h := rasm.Layout(f, rd, rasm.Loose(0)).Preferred()
		require.InDelta(t, 40, w, 0)
		require.InDelta(t, 10, h, 0)
		require.Equal(t, 15, b.Box().W)
	})

	a, b, c := child(), child(), child()
	f := rasm.Init(&Flex{Wrap: Wrap, Spacing: 2, Content: []rasm.Widget{a, b, c}})
	root := rasm.Init(&Flex{Direction: Column, Spacing: NoGap, Content: []rasm.Widget{f, child()}})
	ctx := rasm.NewContext(root)

	defer ctx.Free()

	for _, tc := range []struct {
		name          string
		width, height int
		hidden        bool
	}{
		{"two lines", 50, 22, false}, {"exclude hidden child and gap", 50, 10, true}, {"narrow", 30, 34, false}, {"wide", 100, 10, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b.SetVisible(!tc.hidden)
			ctx.Configure(tc.width, 100)
			ctx.Layout()
			require.Equal(t, tc.height, f.Box().H)
			require.Equal(t, tc.height, root.ChildBase(1).Box().Y)
		})
	}
}

func TestLayouter_Detached(t *testing.T) {
	t.Run("PopupCleanupCannotStartGrowth", func(t *testing.T) {
		c, dst, popup := child(), rasm.Init(&Flex{}), child()
		src := rasm.Init(&Flex{Content: []rasm.Widget{c}})
		ctx := rasm.NewContext(rasm.Init(&Flex{Content: []rasm.Widget{src, dst}}))

		defer ctx.Free()

		ctx.Popups.Open(popup, c, nil)

		v := anim.DefaultMotionVars()

		v.Cleanup = func() {
			src.AnimateGrow(c, anim.New[float32]().From(2).To(4).Duration(time.Second).Ease(anim.Linear))
		}
		anim.Setter(popup.SetHeight).To(3).Options(v).Play(popup.AnimationPlayer()).Release()
		ctx.Playback.Tick(time.Time{})
		require.True(t, dst.Add(c))
		require.Zero(t, ctx.Popups.Len())

		require.True(t, src.Add(c))
		src.SetItem(c, Portion(1))
		ctx.Playback.Tick(time.Time{})
		ctx.Playback.Tick(time.Time{}.Add(time.Second / 2))
		require.InDelta(t, 1, src.Item(c).Grow, 0)
		src.AnimateGrow(c, anim.New[float32]().To(5).Duration(0))
		require.InDelta(t, 5, src.Item(c).Grow, 0)
	})

	t.Run("CompletedGrowthCannotRestartAfterReparent", func(t *testing.T) {
		c := child()
		src, dst := rasm.Init(&Flex{Content: []rasm.Widget{c}}), rasm.Init(&Flex{})
		ctx := rasm.NewContext(rasm.Init(&Flex{Content: []rasm.Widget{src, dst}}))

		defer ctx.Free()

		var saved *anim.Motion

		v := anim.DefaultMotionVars()

		v.Events = anim.EvMotionComplete

		v.On = func(m *anim.Motion, _ int) {
			m.Retain()

			saved = m
		}
		src.AnimateGrow(c, anim.New[float32]().Options(v).From(2).To(4).Ease(anim.Linear))
		ctx.Playback.Tick(time.Time{})
		ctx.Playback.Tick(time.Time{}.Add(time.Second / 2))
		require.NotNil(t, saved)

		defer saved.Release()

		dst.Add(c)
		src.Add(c)
		src.SetItem(c, Portion(1))
		saved.Restart()
		saved.SetProgress(0.5)
		require.InDelta(t, 1, src.Item(c).Grow, 0)
	})

	t.Run("RetainedChildOutlivesDetachedFlex", func(t *testing.T) {
		c := child()

		c.Retained = true

		defer c.Free()

		f := rasm.Init(&Flex{Content: []rasm.Widget{c}})
		f.AnimateGrow(c, anim.New[float32]().To(4).Repeat(-1))

		player := c.AnimationPlayer().Player()
		require.True(t, player.Active())
		f.Free()
		require.False(t, player.Active())
	})

	t.Run("CleanupCanStartDestinationGrowth", func(t *testing.T) {
		c := child()
		src, dst := rasm.Init(&Flex{Content: []rasm.Widget{c}}), rasm.Init(&Flex{})
		ctx := rasm.NewContext(rasm.Init(&Flex{Content: []rasm.Widget{src, dst}}))

		defer ctx.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() {
			require.True(t, dst.Add(c))
			dst.AnimateGrow(c, anim.New[float32]().From(2).To(10).Duration(time.Second).Ease(anim.Linear))
		}
		src.AnimateGrow(c, anim.New[float32]().Options(v).To(4))
		ctx.Playback.Tick(time.Time{})
		src.Remove(c)
		ctx.Playback.Tick(time.Time{})
		ctx.Playback.Tick(time.Time{}.Add(time.Second / 4))
		require.InDelta(t, 4, dst.Item(c).Grow, 0)
	})

	for _, action := range []string{"Direct", "RoundTrip"} {
		t.Run("CleanupCannotRestartGrowth/"+action, func(t *testing.T) {
			c := child()
			src, dst := rasm.Init(&Flex{Content: []rasm.Widget{c}}), rasm.Init(&Flex{})
			ctx := rasm.NewContext(rasm.Init(&Flex{Content: []rasm.Widget{src, dst}}))

			defer ctx.Free()

			v := anim.DefaultMotionVars()
			cleaned := false

			v.Cleanup = func() {
				cleaned = true

				if action == "RoundTrip" {
					require.True(t, dst.Add(c))
					require.True(t, src.Add(c))
				}

				src.AnimateGrow(c, anim.New[float32]().From(2).To(10).Duration(time.Second))
			}

			src.AnimateGrow(c, anim.New[float32]().Options(v).To(4))
			ctx.Playback.Tick(time.Time{})
			dst.Add(c)
			require.True(t, cleaned)
			require.False(t, ctx.Playback.Active())

			src.Add(c)
			src.SetItem(c, Portion(1))
			ctx.Playback.Tick(time.Time{}.Add(time.Second / 4))
			require.InDelta(t, 1, src.Item(c).Grow, 0)
		})
	}

	c := child()
	src, dst := rasm.Init(&Flex{Content: []rasm.Widget{c}}), rasm.Init(&Flex{})
	ctx := rasm.NewContext(rasm.Init(&Flex{Content: []rasm.Widget{src, dst}}))

	defer ctx.Free()

	src.SetItem(c, Portion(2))
	src.AnimateGrow(c, anim.New[float32]().Options(anim.MotionVars{Duration: time.Second}).To(4))
	ctx.Playback.Tick(time.Time{})
	ctx.Playback.Tick(time.Time{}.Add(250 * time.Millisecond))
	require.InDelta(t, 2.5, src.Item(c).Grow, 0.001)

	dst.Add(c)
	dst.SetItem(c, Item{Grow: 1})
	ctx.Playback.Tick(time.Time{}.Add(500 * time.Millisecond))
	require.InDelta(t, 1, dst.Item(c).Grow, 0)

	src.Add(c)
	src.SetItem(c, Portion(1))
	ctx.Playback.Tick(time.Time{}.Add(750 * time.Millisecond))
	require.InDelta(t, 1, src.Item(c).Grow, 0)
}

func TestLayouter_Bind(t *testing.T) {
	t.Run("initialized base handle", func(t *testing.T) {
		c := rasm.Init(child())
		f := rasm.Init(&Flex{Items: []Item{{Widget: &c.Base, Grow: 2}}})
		require.Same(t, c, f.Child(0))
		require.Equal(t, Item{Grow: 2}, f.Item(c))
	})

	t.Run("ambiguous children", func(t *testing.T) {
		c := child()

		require.Panics(t, func() {
			rasm.Init(&Flex{Content: []rasm.Widget{c}, Items: []Item{{Widget: child()}}})
		})
		require.Panics(t, func() { rasm.Init(&Flex{Items: []Item{{}, {Widget: c}}}) })
		require.Panics(t, func() { rasm.Init(&Flex{Items: []Item{{Widget: c}, {Widget: c}}}) })
	})
}

func TestLayouter_SetItem(t *testing.T) {
	t.Run("same natural size with changing rules", func(t *testing.T) {
		a, b := child(), child()
		f := rasm.Init(&Flex{Spacing: NoGap, Items: []Item{{Widget: a, Basis: 14}, {Widget: b, Basis: 22}}})
		rd := rasm.NewRenderer()

		rasm.Layout(f, rd, rasm.Loose(0))
		a.SetVisible(false)
		rasm.Layout(f, rd, rasm.Tight(100, 24)).At(rd, 0, 0)
		require.Equal(t, 22, b.Box().W)

		f.SetItem(b, Item{Basis: 35})
		rasm.Layout(f, rd, rasm.Tight(100, 24)).At(rd, 0, 0)
		require.Equal(t, 35, b.Box().W)

		a.SetVisible(true)
		f.Move(b, 0)
		rasm.Layout(f, rd, rasm.Tight(100, 24)).At(rd, 0, 0)
		require.Equal(t, 35, b.Box().W)
		require.Equal(t, 14, a.Box().W)
	})

	t.Run("bulk updates follow reordered children", func(t *testing.T) {
		f := rasm.Init(&Flex{Spacing: NoGap})
		rd := rasm.NewRenderer()

		for i := range 24 {
			c := child()
			f.AddAt(c, 0)
			f.SetItem(c, Item{Basis: float32(i + 1)})
		}

		rasm.Layout(f, rd, rasm.Tight(400, 20)).At(rd, 0, 0)
		f.Remove(f.Child(2))
		f.Move(f.Child(0), 5)
		f.SetItem(f.Child(5), Item{Basis: 50})
		rasm.Layout(f, rd, rasm.Tight(400, 20)).At(rd, 0, 0)
		require.Equal(t, 50, f.ChildBase(5).Box().W)
		require.Equal(t, 23, f.ChildBase(0).Box().W)
		require.Equal(t, 21, f.ChildBase(1).Box().W)

		for _, c := range f.ChildBases() {
			require.InDelta(t, c.Box().W, f.Item(c).Basis, 0)
		}
	})

	t.Run("rules follow widgets through sparse edits", func(t *testing.T) {
		a, b, extra := child(), child(), child()
		f := rasm.Init(&Flex{
			Spacing: NoGap, DefaultItem: Item{Basis: 40},
			Items: []Item{{Widget: a, Basis: 12}, {Widget: b}},
		})
		rd := rasm.NewRenderer()

		rasm.Layout(f, rd, rasm.Tight(100, 20)).At(rd, 0, 0)
		require.Equal(t, 12, a.Box().W)
		require.Equal(t, 20, b.Box().W)
		require.True(t, f.AddAt(extra, 1))
		require.True(t, f.Move(b, 0))
		b.SetVisible(false)
		rasm.Layout(f, rd, rasm.Tight(100, 20)).At(rd, 0, 0)
		require.Equal(t, 12, a.Box().W)
		require.Equal(t, 40, extra.Box().W)

		b.SetVisible(true)
		f.SetItem(extra, Item{Basis: 18})
		f.Remove(a)
		require.True(t, f.Add(a))
		rasm.Layout(f, rd, rasm.Tight(100, 20)).At(rd, 0, 0)
		require.Equal(t, 20, b.Box().W)
		require.Equal(t, 18, extra.Box().W)
		require.Equal(t, 40, a.Box().W)
	})

	c := child()
	f := rasm.Init(&Flex{Content: []rasm.Widget{c}})
	basis := float32(12)
	f.SetItem(c, Item{Basis: basis})

	copyItem := f.Item(c)

	copyItem.Basis = 30
	require.NotEqual(t, copyItem, f.Item(c))

	rd := rasm.NewRenderer()
	rasm.Layout(f, rd, rasm.Tight(100, 20)).At(rd, 0, 0)
	require.Equal(t, 12, c.Box().W)
	f.SetItem(c, Item{Grow: 1})
	rasm.Layout(f, rd, rasm.Tight(100, 20)).At(rd, 0, 0)
	require.Equal(t, 100, c.Box().W)

	other := rasm.Init(&Flex{Content: []rasm.Widget{c}})
	require.Equal(t, Item{}, f.Item(c))
	require.Equal(t, Item{}, other.Item(c))
}

func child() *text.Text {
	c := rasm.Init(&text.Text{String: "A"})
	c.SetGeometry(rasm.Geom{Reqw: 20, Reqh: 10})

	return c
}
