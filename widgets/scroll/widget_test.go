// SPDX-License-Identifier: GPL-3.0-or-later

package scroll

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type wrapProbe struct {
	rasm.Base

	fullW, fitH, wrapH int
}

type layoutProbe struct {
	rasm.Base

	layout              func(rasm.Constraints) (float32, float32)
	width, narrowHeight float32
	calls, narrowCalls  int
	fitAfterRetry       bool
}

func TestScroll_Placed(t *testing.T) {
	for _, narrow := range []bool{false, true} {
		t.Run(fmt.Sprintf("reflow revalidates full width after content shrinks narrow=%t", narrow), func(t *testing.T) {
			content := &layoutProbe{}

			content.layout = shrinkingLayout(content, narrow)
			rasm.InitBase(content)
			content.SetEvents(true)

			view := rasm.Init(&Scroll{Content: content, Height: 100})
			ctx := rasm.NewContext(view)

			defer ctx.Free()

			ctx.Configure(105, 100)
			require.False(t, ctx.LayoutDirty)
			require.Equal(t, 105, content.W)
			require.Zero(t, view.laneWidth(ctx.RD))
			require.Same(t, &content.Base, ctx.HitAt(104, 5))
		})
	}

	t.Run("fitting content overflows after reflow", func(t *testing.T) {
		content := &layoutProbe{}

		content.layout = content.growAfterReflow
		rasm.InitBase(content)

		view := rasm.Init(&Scroll{Content: content, Height: 100})
		ctx := rasm.NewContext(view)

		defer ctx.Free()

		ctx.Configure(200, 100)
		require.False(t, ctx.LayoutDirty)
		require.Less(t, content.W, 200)
		require.Positive(t, view.maxScroll())
		require.Positive(t, view.laneWidth(ctx.RD))
	})

	for _, tc := range []struct {
		name          string
		narrowHeight  float32
		fitAfterRetry bool
		overlay       bool
		minNarrow     int
	}{
		{"width changes settle after reflow", 0, false, false, 0},
		{"overlay survives reflow", 80, false, true, 0},
		{"retry drops a lane that no longer scrolls", 80, true, true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := &layoutProbe{narrowHeight: tc.narrowHeight, fitAfterRetry: tc.fitAfterRetry}

			content.layout = content.reflow
			rasm.InitBase(content)

			view := rasm.Init(&Scroll{Content: content, Height: 100})
			ctx := rasm.NewContext(view)

			defer ctx.Free()

			ctx.Configure(200, 100)
			require.False(t, ctx.LayoutDirty, "child layout calls: %d", content.calls)

			require.Equal(t, tc.overlay, content.W == 200)
			require.LessOrEqual(t, content.W, 200)
			require.Positive(t, view.maxScroll())
			require.Positive(t, view.laneWidth(ctx.RD))
			require.GreaterOrEqual(t, content.narrowCalls, tc.minNarrow)
		})
	}

	for _, tc := range []struct {
		name         string
		loose, fixed float32
		scrolls      bool
	}{
		{"natural overflow but fixed fits", 150, 80, false},
		{"natural fits but fixed overflows", 80, 150, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rd := rasm.NewRenderer()
			content := rasm.InitBase(&layoutProbe{layout: func(limits rasm.Constraints) (float32, float32) {
				if limits.MinWidth == limits.MaxWidth {
					return limits.MaxWidth, tc.fixed
				}

				return 200, tc.loose
			}})
			content.SetEvents(true)

			view := rasm.Init(&Scroll{Content: content, Height: 100})

			settleScroll(rd, view, 200, 100)

			width := scrollTestWidth(rd, tc.scrolls)

			require.Equal(t, width, content.W)
			require.Equal(t, tc.scrolls, view.maxScroll() > 0)
			require.Equal(t, tc.scrolls, view.laneWidth(rd) > 0)
			require.Equal(t, tc.scrolls, !view.thumbBounds(rd).Empty())
			require.Equal(t, tc.scrolls, view.Hit(199, 10) == &view.Base)
			settleScroll(rd, view, 200, 100)
			require.Equal(t, width, content.W)
		})
	}

	for _, tc := range []struct {
		name   string
		lines  int
		nested bool
	}{
		{"shrinking a clip clears the outer scrollbar", 20, true},
		{"shrinking a clip at unchanged bounds clears the text", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title := rasm.Init(&text.Text{String: strings.Repeat("Line\n", tc.lines-1) + "End"})

			var content rasm.Widget = title

			if tc.nested {
				content = rasm.Init(&Scroll{Content: title, Height: 160})
			}

			view := rasm.Init(&Scroll{Content: content, Height: 60})
			view.SetGeometry(rasm.Geom{HasClip: true, Clip: image.Rect(0, 0, 200, 60)})

			ctx, draw := scrollFrames(t, rasm.Init(&column.Column{Content: []rasm.Widget{view}}))
			draw(true)

			damage := traceDamage(ctx)
			before := rasm.NodeRect(content)

			view.SetGeometry(rasm.Geom{HasClip: true, Clip: image.Rect(0, 0, 200, 25)})

			title.String = "End"
			title.Redraw()

			partial := slices.Clone(draw(false))

			require.Equal(t, before, rasm.NodeRect(content))
			require.True(t, damage.In(rasm.NodeRect(view)), "damage: %v", damage)
			require.True(t, slices.Equal(partial, draw(true)))
		})
	}

	t.Run("fractional content height moves only the thumb", func(t *testing.T) {
		title := rasm.Init(&text.Text{String: "Line"})
		title.SetGeometry(rasm.Geom{Reqh: 125})

		view := rasm.Init(&Scroll{Content: title, Height: 100})
		ctx, draw := scrollFrames(t, rasm.Init(&column.Column{Content: []rasm.Widget{view}}))
		draw(true)

		before := rasm.NodeRect(title)
		_, height := view.thumb(ctx.RD)
		require.Equal(t, 80, int(height))

		damage := traceDamage(ctx)

		title.SetGeometry(rasm.Geom{Reqh: 125.25})

		partial := slices.Clone(draw(false))

		_, height = view.thumb(ctx.RD)
		require.Equal(t, 79, int(height))
		require.Equal(t, before, rasm.NodeRect(title))
		require.False(t, damage.Empty())
		require.False(t, damage.Overlaps(before), "damage: %v", damage)
		require.True(t, slices.Equal(partial, draw(true)))
	})

	t.Run("shrinking a clip clears the previous child pixels", func(t *testing.T) {
		title := rasm.Init(&text.Text{String: strings.Repeat("Line\n", 9)})
		view := rasm.Init(&Scroll{Content: title, Height: 60})
		view.SetGeometry(rasm.Geom{HasClip: true, Clip: image.Rect(0, 0, 200, 60)})

		_, draw := scrollFrames(t, rasm.Init(&column.Column{Content: []rasm.Widget{view}}))
		draw(true)
		view.SetGeometry(rasm.Geom{HasClip: true, Clip: image.Rect(0, 0, 200, 25)})

		title.String = "End"
		title.Relayout()

		partial := slices.Clone(draw(false))
		require.True(t, slices.Equal(partial, draw(true)))
	})

	for _, tc := range []struct {
		name     string
		explicit bool
	}{
		{"copy requested height", false},
		{"explicit clip equal to previous bounds", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title := rasm.Init(&text.Text{String: strings.Repeat("Line\n", 9), Events: true})
			view := rasm.Init(&Scroll{Content: title})
			view.SetGeometry(rasm.Geom{Reqh: 60})

			ctx, draw := scrollFrames(t, rasm.Init(&column.Column{Content: []rasm.Widget{view}}))
			before := slices.Clone(draw(true)[80*200 : 110*200])

			if tc.explicit {
				view.SetGeometry(rasm.Geom{Reqh: 60, HasClip: true, Clip: rasm.NodeRect(view)})

				view.Geom.Reqh = 120
				view.Relayout()
			} else {
				g := *view.Geom

				g.Reqh = 120
				view.SetGeometry(g)
			}

			after := draw(false)[80*200 : 110*200]

			require.Equal(t, 120, view.H)
			require.Equal(t, !tc.explicit, ctx.HitAt(8, 90) == &title.Base)
			require.Equal(t, tc.explicit, slices.Equal(before, after))
		})
	}

	t.Run("nested lane probes do not repaint a sibling", func(t *testing.T) {
		title := rasm.Init(&text.Text{String: strings.Repeat("Line\n", 16)})
		inner := rasm.Init(&Scroll{Content: title, Height: 160})
		outer := rasm.Init(&Scroll{Content: inner, Height: 60})
		next := rasm.Init(&text.Text{String: "Unrelated"})
		ctx, draw := scrollFrames(t, rasm.Init(&column.Column{Spacing: 30, Content: []rasm.Widget{outer, next}}))
		draw(true)

		damage := traceDamage(ctx)

		inner.Relayout()
		draw(false)
		require.True(t, damage.Empty(), "damage: %v", damage)

		title.String += strings.Repeat("More\n", 24)
		title.Redraw()

		partial := slices.Clone(draw(false))

		require.False(t, damage.Empty())
		require.True(t, damage.In(rasm.NodeRect(outer)), "damage: %v", damage)
		require.True(t, slices.Equal(partial, draw(true)))
	})

	for _, tc := range []struct {
		name   string
		height int
		lines  int
	}{
		{"refresh the thumb when content grows", 100, 17},
		{"clip a tall child's repaint", 60, 9},
		{"clear the track when content fits a requested height", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title := rasm.Init(&text.Text{String: strings.Repeat("Line\n", 8) + "End"})
			view := rasm.Init(&Scroll{Content: title, Height: tc.height})

			if tc.height == 0 {
				view.SetGeometry(rasm.Geom{Reqh: 60})
			}

			next := rasm.Init(&text.Text{String: "Unrelated"})
			ctx, draw := scrollFrames(t, rasm.Init(&column.Column{Spacing: 30, Content: []rasm.Widget{view, next}}))
			draw(true)

			damage := traceDamage(ctx)

			title.String = strings.Repeat("Line\n", tc.lines-1) + "End"
			title.Color = &color.NRGBA{255, 0, 0, 255}

			title.Redraw()

			partial := slices.Clone(draw(false))

			require.False(t, damage.Empty())
			require.True(t, damage.In(rasm.NodeRect(view)), "damage: %v", damage)
			require.False(t, damage.Overlaps(rasm.NodeRect(next)), "damage: %v", damage)
			require.True(t, slices.Equal(partial, draw(true)))
		})
	}

	t.Run("narrower lines need less height", func(t *testing.T) {
		content := rasm.Init(&flex.Flex{Wrap: flex.Wrap, Spacing: flex.NoGap})
		for _, size := range [][2]float32{{56, 10}, {40, 40}, {30, 40}} {
			c := rasm.Init(&text.Text{String: "line"})
			c.SetGeometry(rasm.Geom{Reqw: size[0], Reqh: size[1]})
			content.Add(c)
		}

		view := rasm.Init(&Scroll{Content: content, Height: 60})
		ctx := rasm.NewContext(view)

		defer ctx.Free()

		ctx.Configure(100, 60)
		require.False(t, ctx.LayoutDirty)
		require.Equal(t, 100, content.W)
		require.Positive(t, view.maxScroll())
		require.Positive(t, view.laneWidth(ctx.RD))
		require.Same(t, &view.Base, view.Hit(99, 10))
		require.False(t, view.thumbBounds(ctx.RD).Empty())

		view.SetScroll(view.maxScroll())
		rasm.Arrange(view, 0, 0, 100, 60, ctx.RD)
		require.Equal(t, view.Y+view.H, content.Y+content.H)
		require.Equal(t, 100, content.W)
	})

	content := rasm.Init(&flex.Flex{Wrap: flex.Wrap, DefaultItem: flex.Item{Basis: 60}})
	for range 5 {
		content.Add(rasm.Init(&text.Text{String: "Line"}))
	}

	ctx := rasm.NewContext(rasm.Init(&Scroll{Content: content, Height: 40}))
	defer ctx.Free()

	ctx.Configure(100, 40)
	require.Less(t, content.W, 100)
	require.False(t, ctx.LayoutDirty)
}

func TestScroll_Layout(t *testing.T) {
	t.Run("width follows constrained viewport height", func(t *testing.T) {
		rd := rasm.NewRenderer()
		sc, _ := newWrapProbe(t, 100, 200, 150, 150)

		width, height := sc.Layout(rd, rasm.Constraints{MaxWidth: 200, MinHeight: 200, MaxHeight: 200})
		require.InDelta(t, 200, width, 0)
		require.InDelta(t, 100, height, 0)

		sc.HeightUnits = 200 / float32(rasm.Unit())
		width, height = sc.Layout(rd, rasm.Constraints{MaxWidth: 200, MaxHeight: 100})
		require.InDelta(t, 200+BarWidth(rd), width, 0)
		require.InDelta(t, 200, height, 0)
	})

	t.Run("fractional overflow without an extra pixel", func(t *testing.T) {
		rd := rasm.NewRenderer()
		sc, kid := newWrapProbe(t, 100, 200, 100, 100)
		sc.SetExtent(100.2)

		width, _ := rasm.Natural(sc, rd)
		require.InDelta(t, 200, width, 0)
		settleScroll(rd, sc, 200, 100)
		require.Equal(t, 200, kid.W)
		require.Zero(t, sc.maxScroll())
		require.Zero(t, sc.laneWidth(rd))
	})

	t.Run("reserve the lane at the proposed width", func(t *testing.T) {
		rd := rasm.NewRenderer()
		sc, kid := newWrapProbe(t, 100, 200, 80, 120)
		rasm.Arrange(sc, 0, 0, 200, 100, rd)

		width, _ := rasm.NaturalAtWidth(sc, rd, 150)
		require.InDelta(t, 200+BarWidth(rd), width, 0)
		require.Equal(t, 200, kid.W)

		width, _ = rasm.Natural(sc, rd)
		require.InDelta(t, 200, width, 0)
	})

	rd := rasm.NewRenderer()
	pixels := rasm.Init(&Scroll{Height: 100})
	rows := rasm.Init(&Scroll{HeightUnits: 2.5})

	for _, scale := range []float32{1, 1.25, 1.75} {
		rd.ViewScale = scale

		_, h := rasm.Natural(pixels, rd)
		require.InDelta(t, 100, h, 0.001)

		_, h = rasm.Natural(rows, rd)
		require.InDelta(t, 2.5*rd.LayoutUnit(), h, 0.001)
	}
}

func TestViewport_LaneWidth(t *testing.T) {
	t.Run("ScrollViewLane", func(t *testing.T) {
		const w, h = 300, 200

		rd := rasm.NewRenderer()
		bar := int(math.RoundToEven(float64(BarWidth(rd))))

		tests := []struct {
			name           string
			fitH, wrapH    int
			wantLane       int
			wantW          int
			wantH, wantMax int
		}{
			{"fits at full width", h - 20, h + 60, 0, w, h, 0},
			{"overflows at full width", h + 50, h + 80, bar, w - bar, h + 80, h + 80 - h},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				sc, kid := newWrapProbe(t, h, w, tt.fitH, tt.wrapH)
				settleScroll(rd, sc, w, h)
				require.Equal(t, tt.wantW, kid.W, "the child gets the lane-free width when no bar is due")
				require.Equal(t, tt.wantLane, sc.laneWidth(rd))
				require.Equal(t, tt.wantH, kid.H, "the child height is the post-squeeze measurement")
				require.Equal(t, tt.wantMax, sc.maxScroll())

				// the right edge belongs to the bar only in scrolling mode
				if tt.wantLane == 0 {
					require.Same(t, kid, sc.Hit(w-1, 10))
				} else {
					require.Same(t, &sc.Base, sc.Hit(w-1, 10))
					require.Same(t, kid, sc.Hit(w-bar-1, 10))
				}

				// only the scrolling mode draws the bar
				r := gpu.NewRaster(w, h)
				rd.BeginFrame(r, w, h)
				sc.DrawTree(rd)
				rd.EndFrame()

				if tt.wantLane == 0 {
					require.Zero(t, drawnPixels(r), "a fitting scroll view draws no bar")
				} else {
					require.Positive(t, drawnPixels(r), "an overflowing scroll view draws the bar")
				}

				// a second pass keeps the same mode and geometry
				settleScroll(rd, sc, w, h)
				require.Equal(t, tt.wantW, kid.W)
				require.Equal(t, tt.wantLane, sc.laneWidth(rd))
			})
		}
	})

	t.Run("ScrollViewLaneStableWhenSqueezed", func(t *testing.T) {
		const w, h = 300, 200

		rd := rasm.NewRenderer()
		bar := int(math.RoundToEven(float64(BarWidth(rd))))
		sc, kid := newWrapProbe(t, h, w, h-20, h+80)

		// previously squeezed under the lane: text wrapped and overflowed
		rasm.Arrange(kid, 0, 0, float32(w-bar), h+80, rd)

		_, squeezedH := rasm.Natural(kid, rd)
		require.InDelta(t, h+80, squeezedH, 0, "the squeezed child only overflows because of the lane")

		// widening measures at the full width first, so the lane is dropped
		settleScroll(rd, sc, w, h)
		require.Equal(t, w, kid.W)
		require.Zero(t, sc.laneWidth(rd))
		require.Zero(t, sc.maxScroll())

		// and the decision is a fixed point
		settleScroll(rd, sc, w, h)
		require.Equal(t, w, kid.W)
		require.Zero(t, sc.laneWidth(rd))
		require.Zero(t, sc.maxScroll())
	})

	t.Run("ScrollViewLaneShrinksIntoScroll", func(t *testing.T) {
		const w, h = 400, 200

		rd := rasm.NewRenderer()
		bar := int(math.RoundToEven(float64(BarWidth(rd))))
		sc, kid := newWrapProbe(t, h, 300, h-20, h+80)

		settleScroll(rd, sc, w, h)
		require.Equal(t, w, kid.W)
		require.Zero(t, sc.laneWidth(rd))

		// narrowing past the comfortable width wraps the text and takes the lane
		const narrow = 280

		settleScroll(rd, sc, narrow, h)
		require.Equal(t, narrow-bar, kid.W)
		require.Equal(t, bar, sc.laneWidth(rd))
		require.Equal(t, h+80, kid.H, "the squeezed child wraps to its taller height")
		require.Equal(t, h+80-h, sc.maxScroll())

		settleScroll(rd, sc, narrow, h)
		require.Equal(t, narrow-bar, kid.W)
		require.Equal(t, bar, sc.laneWidth(rd))
		require.Equal(t, h+80, kid.H)
		require.Equal(t, h+80-h, sc.maxScroll())
	})
}

func TestViewport_Press(t *testing.T) {
	rd := rasm.NewRenderer()
	sc, _ := newWrapProbe(t, 100, 200, 300, 300)
	settleScroll(rd, sc, 200, 100)
	sc.Press(&input.Event{Y: 40})
	require.Equal(t, 70, sc.Scroll)
	sc.Drag(&input.Event{Dy: 67})
	require.Equal(t, 200, sc.Scroll)
}

func TestViewport_SetExtent(t *testing.T) {
	rd := rasm.NewRenderer()
	sc, kid := newWrapProbe(t, 100, 100, 80, 80)
	sc.SetExtent(125)

	width, _ := rasm.Natural(sc, rd)
	require.InDelta(t, 100+BarWidth(rd), width, 0)

	sc.Scroll = 25
	settleScroll(rd, sc, 200, 100)
	require.Negative(t, kid.Y)

	sc.SetExtent(0)
	settleScroll(rd, sc, 200, 100)
	require.Zero(t, kid.Y)
	require.Equal(t, sc.W, kid.W)
}

func TestViewport_MaxScroll(t *testing.T) {
	t.Run("Fractional origin changes the last visible pixel", func(t *testing.T) {
		rd := rasm.NewRenderer()
		sc, kid := newWrapProbe(t, 100, 100, 100, 100)
		sc.SetExtent(100.2)
		rasm.Arrange(sc, 0, 0.4, 200, 100, rd)
		require.Equal(t, 1, sc.maxScroll())
		require.Positive(t, sc.laneWidth(rd))

		sc.Scroll = 1
		sc.Relayout()
		rasm.Arrange(sc, 0, 0.4, 200, 100, rd)
		require.Equal(t, sc.Y+sc.H, kid.Y+kid.H)

		rasm.Arrange(sc, 0, 0, 200, 100, rd)
		require.Zero(t, sc.maxScroll())
		require.Zero(t, sc.laneWidth(rd))
	})

	// The scroll range must include the extra height caused by wrapping beside the scrollbar.
	t.Run("ScrollViewSqueezedBottomReachable", func(t *testing.T) {
		const row = 10

		rd := rasm.NewRenderer()
		bar := int(math.RoundToEven(float64(BarWidth(rd))))

		tests := []struct {
			name        string
			w, h        int
			fullW       int
			fitH, wrapH int
		}{
			{"child fits the parent width", 400, 100, 200, 130, 200},
			{"lane squeeze wraps past the view", 300, 100, 300, 110, 121},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				sc, kid := newWrapProbe(t, tt.h, tt.fullW, tt.fitH, tt.wrapH)
				settleScroll(rd, sc, tt.w, tt.h)
				require.Equal(t, bar, sc.laneWidth(rd))

				squeezedH := tt.fitH
				if tt.w-bar < tt.fullW {
					squeezedH = tt.wrapH
				}

				require.Equal(t, squeezedH, kid.H, "the child height follows the squeezed measurement")
				require.Equal(t, squeezedH-tt.h, sc.maxScroll())

				sc.Scroll = sc.maxScroll()
				sc.Relayout()
				settleScroll(rd, sc, tt.w, tt.h)
				require.Equal(t, sc.Y+sc.H, kid.Y+kid.H)

				last := sc.Y - sc.Scroll + squeezedH - row
				require.GreaterOrEqual(t, last, sc.Y, "the last row starts inside the view")
				require.LessOrEqual(t, last+row, sc.Y+sc.H, "the last row ends inside the view")
			})
		}
	})

	t.Run("ScrollView", func(t *testing.T) {
		rd := rasm.NewRenderer()
		sc := rasm.Init(&Scroll{})
		require.NotNil(t, sc)

		content := rasm.Init(&Scroll{}) // a tall page: a nested scroll measures 15 units

		content.SetHeight(15)
		sc.Add(content)

		sc.SetHeight(5)

		_, h := rasm.Natural(sc, rd)
		require.InDelta(t, 5*rd.LayoutUnit(), h, 0)

		rasm.Arrange(sc, 0, 0, 100, 100, rd)

		sc.Scroll = 50
		sc.Relayout()
		settleScroll(rd, sc, 100, 100)
		require.Equal(t, 50, sc.Scroll)
		require.Equal(t, -50, content.Y)
		require.Equal(t, 15*rd.Unit(), content.H)

		// wheel scrolls down by 2 units per notch; clamps at the end
		sc.Wheel(&input.Event{Delta: -1})
		require.Equal(t, 50+2*rasm.Unit(), sc.Scroll)

		sc.Scroll = sc.maxScroll()
		sc.wheelRem = -5 // a carried sub-pixel remainder is dropped at the end
		sc.Wheel(&input.Event{Delta: -1, WheelY: -1})
		require.Equal(t, sc.maxScroll(), sc.Scroll)
		require.Zero(t, sc.wheelRem)
	})
}

func scrollTestWidth(rd *rasm.Renderer, scrolls bool) int {
	if scrolls {
		return 200 - int(math.RoundToEven(float64(BarWidth(rd))))
	}

	return 200
}

func shrinkingLayout(content *layoutProbe, narrow bool) func(rasm.Constraints) (float32, float32) {
	height := float32(150)

	return func(limits rasm.Constraints) (float32, float32) {
		h := height
		if height == 150 && (limits.MaxWidth < 100) == narrow {
			height = 80

			content.Reflow()
		}

		if limits.MaxWidth < 100 {
			h *= 2
		}

		return limits.MaxWidth, h
	}
}

func traceDamage(ctx *rasm.Context) *image.Rectangle {
	var damage image.Rectangle

	ctx.Trace = &rasm.Trace{Region: func(region image.Rectangle) { damage = damage.Union(region) }}

	return &damage
}

func scrollFrames(t *testing.T, root rasm.Widget) (*rasm.Context, func(bool) []uint32) {
	t.Helper()

	ctx := rasm.NewContext(root)
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(200, 200)

	return ctx, func(full bool) []uint32 {
		t.Helper()

		_, err := ctx.Render(r, 200, 200, full)
		require.NoError(t, err)

		return r.Pixels()
	}
}

func (w *wrapProbe) Layout(_ *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	available := limits.MaxWidth
	if available == rasm.Unbounded {
		return float32(w.fullW), float32(w.fitH)
	}

	h := w.fitH
	if available < float32(w.fullW) {
		h = w.wrapH
	}

	return max(available, float32(w.fullW)), float32(h)
}

func (w *layoutProbe) Layout(_ *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	return w.layout(limits)
}

func (*layoutProbe) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "scroll-layout-probe"}
}

func (w *layoutProbe) growAfterReflow(limits rasm.Constraints) (width, height float32) {
	if limits.MinWidth == limits.MaxWidth && w.calls == 0 {
		w.calls++
		w.Reflow()

		return 200, 80
	}

	return 200, 150
}

func (w *layoutProbe) reflow(limits rasm.Constraints) (width, height float32) {
	if limits.MinWidth == limits.MaxWidth && w.width != limits.MaxWidth {
		w.width = limits.MaxWidth
		w.calls++
		w.Reflow()
	}

	if limits.MinWidth == limits.MaxWidth && limits.MaxWidth < 200 && w.narrowHeight > 0 {
		w.narrowCalls++
		if !w.fitAfterRetry || w.narrowCalls > 1 {
			return 200, w.narrowHeight
		}
	}

	return 200, 150
}

func (w *wrapProbe) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "scroll-wrap-probe"}
}

// newWrapProbe builds content taller than it looks once squeezed under fullW.
func newWrapProbe(t *testing.T, h, fullW, fitH, wrapH int) (*Scroll, *rasm.Base) {
	t.Helper()

	sc := rasm.Init(&Scroll{})

	sc.HeightUnits = float32(h) / float32(rasm.Unit())

	kid := rasm.InitBase(&wrapProbe{
		fullW: fullW,
		fitH:  fitH,
		wrapH: wrapH,
	})
	kid.SetEvents(true) // makes Hit return the child itself
	sc.Add(kid)

	return sc, kid
}

func settleScroll(rd *rasm.Renderer, sc *Scroll, w, h int) {
	rasm.Arrange(sc, 0, 0, float32(w), float32(h), rd)
}

func drawnPixels(r *gpu.Raster) int {
	n := 0

	for _, px := range r.Pixels() {
		if px != 0 {
			n++
		}
	}

	return n
}
