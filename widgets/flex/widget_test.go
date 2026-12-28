// SPDX-License-Identifier: GPL-3.0-or-later

package flex

import (
	"math"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func child() *text.Text {
	c := text.New("A", text.Opt{})
	c.SetGeometry(rasm.Geom{Reqw: 20, Reqh: 10})

	return c
}

func TestLayout_Arrange(t *testing.T) {
	t.Run("retained edits match full layout and repaint", func(t *testing.T) {
		build := func(resolve ResolveItem) *Flex {
			return New(Opt{DefaultItem: Portion(1), Resolve: resolve},
				text.New("Order", text.Opt{}), text.New("Pending", text.Opt{Wrap: true}), text.New("Total", text.Opt{}))
		}
		row := build(nil)
		ref := build(func(_ *rasm.Renderer, _, _, _ *rasm.Base, item Item) Item { return item })
		ctx, full := rasm.NewContext(row), rasm.NewContext(ref)

		defer ctx.Free()
		defer full.Free()

		width := 240
		got, want := gpu.NewRaster(width, 100), gpu.NewRaster(width, 100)

		steps := []string{"initial", "edit", "override", "resize", "hide", "move", "replace", "theme", "scale", "reset"}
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
					f.SetItem(f.Child(0), Item{Basis: new(float32(48)), Order: 1})
				case "hide":
					f.ChildBase(0).SetVisible(false)
				case "move":
					f.Move(f.Child(2), 1)
				case "replace":
					f.ChildBase(1).Free()
					f.AddAt(text.New("Paid", text.Opt{}), 1)
				case "theme":
					f.Ctx().SetTheme("light")
				case "scale":
					f.Ctx().SetScale(1.25)
				case "reset":
					rasm.As[*text.Text](f.Child(1)).Text = "Returned"
					f.Ctx().MeasureReset()
				}
			}

			full.MeasureReset()

			_, err := ctx.Render(got, width, 100, false)
			require.NoError(t, err)

			_, err = full.Render(want, width, 100, true)
			require.NoError(t, err)
			require.Equal(t, want.Pixels(), got.Pixels(), step)

			w, h := rasm.Natural(row, ctx.RD)
			refW, refH := rasm.Natural(ref, full.RD)
			require.InDelta(t, refW, w, 0, step)
			require.InDelta(t, refH, h, 0, step)

			for i, c := range row.ChildBases() {
				require.Equal(t, ref.ChildBase(i).LayoutRect, c.LayoutRect, step)
				require.Equal(t, ref.ChildBase(i).Reach, c.Reach, step)
			}
		}
	})

	zero := new(float32)
	tests := []struct {
		name                string
		opt                 Opt
		left, right         Item
		wantLeft, wantRight rasm.Rect
	}{
		{
			"fixed items share automatic space",
			Opt{Justify: Center},
			Item{AutoStart: true},
			Item{AutoStart: true},
			rasm.R(30, 0, 20, 40),
			rasm.R(80, 0, 20, 40),
		},
		{
			"auto and zero basis",
			Opt{},
			Item{Grow: 1},
			Item{Basis: zero, Grow: 1},
			rasm.R(0, 0, 60, 40),
			rasm.R(60, 0, 40, 40),
		},
		{
			"redistribute capped growth",
			Opt{},
			Item{Grow: 1, MaxWidth: 30},
			Item{Grow: 1},
			rasm.R(0, 0, 30, 40),
			rasm.R(30, 0, 70, 40),
		},
		{
			"minimum is a constraint not a basis",
			Opt{},
			Item{Grow: 1, Basis: zero, MinWidth: 30},
			Item{Grow: 1, Basis: zero},
			rasm.R(0, 0, 50, 40),
			rasm.R(50, 0, 50, 40),
		},
		{
			"scaled shrink",
			Opt{},
			Item{Basis: new(float32(90)), Shrink: 1},
			Item{Basis: new(float32(60)), Shrink: 1},
			rasm.R(0, 0, 60, 40),
			rasm.R(60, 0, 40, 40),
		},
		{
			"minimum freezes shrink",
			Opt{},
			Item{Basis: new(float32(90)), Shrink: 1, MinWidth: 70},
			Item{Basis: new(float32(60)), Shrink: 1},
			rasm.R(0, 0, 70, 40),
			rasm.R(70, 0, 30, 40),
		},
		{
			"reverse and align",
			Opt{Direction: RowReverse, AlignItems: Center},
			Item{},
			Item{AlignSelf: End},
			rasm.R(80, 15, 20, 10),
			rasm.R(60, 30, 20, 10),
		},
		{
			"reverse overflow",
			Opt{Direction: RowReverse},
			Item{Basis: new(float32(60))},
			Item{Basis: new(float32(60))},
			rasm.R(40, 0, 60, 40), rasm.R(-20, 0, 60, 40),
		},
		{
			"invalid growth",
			Opt{},
			Item{Grow: float32(math.NaN())},
			Item{Grow: 1},
			rasm.R(0, 0, 20, 40),
			rasm.R(20, 0, 80, 40),
		},
		{
			"column reverse",
			Opt{Direction: ColumnReverse, Justify: SpaceBetween},
			Item{},
			Item{},
			rasm.R(0, 30, 100, 10),
			rasm.R(0, 0, 100, 10),
		},
		{
			"visual order",
			Opt{Justify: SpaceEvenly},
			Item{Order: 1},
			Item{},
			rasm.R(60, 0, 20, 40),
			rasm.R(20, 0, 20, 40),
		},
		{
			"insets",
			Opt{Padding: Insets{Left: 5, Top: 3, Bottom: 2}},
			Item{Margin: Insets{Left: 1, Right: 4, Top: 5}},
			Item{MaxHeight: 14},
			rasm.R(6, 8, 20, 30),
			rasm.R(30, 3, 20, 14),
		},
		{
			"reverse wrap",
			Opt{Wrap: WrapReverse, AlignContent: SpaceAround},
			Item{Basis: new(float32(85))},
			Item{},
			rasm.R(0, 25, 85, 10),
			rasm.R(0, 5, 20, 10),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := child(), child()

			tc.opt.Gap = new(0)

			f := New(tc.opt, a, b)
			f.SetItem(a, tc.left)
			f.SetItem(b, tc.right)
			rasm.Arrange(f, 0, 0, 100, 40, rasm.NewRenderer())
			require.Equal(t, tc.wantLeft, a.LayoutRect)
			require.Equal(t, tc.wantRight, b.LayoutRect)
			require.Same(t, a, f.Child(0))
		})
	}
}

func TestLayout_Measure(t *testing.T) {
	t.Run("retry after interrupted child measurement", func(t *testing.T) {
		c := child()
		f := New(Opt{}, c)
		rd := rasm.NewRenderer()
		r := rasm.R(0, 0, 20, 10)

		for _, run := range []func(){func() { f.Measure(rd) }, func() { f.ArrangeIn(rd, r) }} {
			c.ResetMeasurement()

			c.ParagraphStyle = func(*rasm.Renderer, int) ([4]uint8, float32) { panic("measure") }

			require.PanicsWithValue(t, "measure", run)

			c.ParagraphStyle = nil

			f.ArrangeIn(rd, r)
			require.Equal(t, r, c.LayoutRect)
		}
	})

	t.Run("nested wrapping changes the remaining width twice", func(t *testing.T) {
		left := New(Opt{Direction: Column, Wrap: Wrap, Gap: new(0)}, child(), child())
		right := New(Opt{Wrap: Wrap, Gap: new(0)}, child(), child(), child())
		row := New(Opt{Gap: new(0), Items: []Item{{MaxHeight: 10}, Portion(1)}}, left, right)
		footer := child()
		root := New(Opt{Direction: Column, Gap: new(0)}, row, footer)
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(80, 100)
		require.Equal(t, 40, right.W)
		require.Equal(t, 20, footer.Y)
		require.False(t, ctx.LayoutDirty)
	})

	t.Run("wrapped proportional items use the assigned width", func(t *testing.T) {
		a, b := child(), child()
		f := New(Opt{Wrap: Wrap, Gap: new(0), DefaultItem: Portion(1)}, a, b)
		rd := rasm.NewRenderer()
		rasm.Arrange(f, 0, 0, 30, 10, rd)

		w, h := rasm.Natural(f, rd)
		require.InDelta(t, 40, w, 0)
		require.InDelta(t, 10, h, 0)
		require.Equal(t, 15, b.W)
	})

	a, b, c := child(), child(), child()
	f := New(Opt{Wrap: Wrap, Gap: new(2)}, a, b, c)
	root := New(Opt{Direction: Column, Gap: new(0)}, f, child())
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
			require.Equal(t, tc.height, f.H)
			require.Equal(t, tc.height, root.ChildBase(1).Y)
		})
	}
}

func TestLayout_Detached(t *testing.T) {
	t.Run("PopupCleanupCannotStartGrowth", func(t *testing.T) {
		c, dst, popup := child(), New(Opt{}), child()
		src := New(Opt{}, c)
		ctx := rasm.NewContext(New(Opt{}, src, dst))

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
		src, dst := New(Opt{}, c), New(Opt{})
		ctx := rasm.NewContext(New(Opt{}, src, dst))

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

		f := New(Opt{}, c)
		f.AnimateGrow(c, anim.New[float32]().To(4).Repeat(-1))

		player := c.AnimationPlayer().Player()
		require.True(t, player.Active())
		f.Free()
		require.False(t, player.Active())
	})

	t.Run("CleanupCanStartDestinationGrowth", func(t *testing.T) {
		c := child()
		src, dst := New(Opt{}, c), New(Opt{})
		ctx := rasm.NewContext(New(Opt{}, src, dst))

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
			src, dst := New(Opt{}, c), New(Opt{})
			ctx := rasm.NewContext(New(Opt{}, src, dst))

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
	src, dst := New(Opt{}, c), New(Opt{})
	ctx := rasm.NewContext(New(Opt{}, src, dst))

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

func TestLayout_SetItem(t *testing.T) {
	c := child()
	f := New(Opt{}, c)
	basis := float32(12)
	f.SetItem(c, Item{Basis: &basis})

	basis = 50
	*f.Item(c).Basis = 30

	rd := rasm.NewRenderer()
	rasm.Arrange(f, 0, 0, 100, 20, rd)
	require.Equal(t, 12, c.W)
	f.SetItem(c, Item{Grow: 1})
	rasm.Arrange(f, 0, 0, 100, 20, rd)
	require.Equal(t, 100, c.W)

	other := New(Opt{}, c)
	require.Equal(t, Item{}, f.Item(c))
	require.Equal(t, Item{}, other.Item(c))
}
