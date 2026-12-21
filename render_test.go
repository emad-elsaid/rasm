// Tests for the frame loop, the region scrollbar and the animations.
// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestContext_RenderFrame(t *testing.T) {
	t.Run("ThemeStableWithinFrame", func(t *testing.T) {
		saveThemeState(t)
		require.NoError(t, SetTheme("dark"))

		ctx := NewContext(nil)

		defer ctx.Free()

		frame := newRenderFrame(ctx, gpu.NewRaster(8, 8), 8, 8)

		defer frame.renderer.EndFrame()

		ctx.RD.pushFrame(frame.renderer)

		before := frame.renderer.Theme

		require.NoError(t, SetTheme("light"))
		ctx.Layout()
		require.Same(t, before, frame.renderer.Theme)
		require.Same(t, before, ctx.ThemeSnapshot())
		ctx.RD.popFrame(frame.renderer)
		ctx.Layout()
		require.Same(t, ActiveTheme(), ctx.ThemeSnapshot())
	})

	ctx := NewContext(nil)
	outerRaster := gpu.NewRaster(32, 24)
	innerRaster := gpu.NewRaster(8, 8)
	contextRenderer := ctx.RD

	outer := newRenderFrame(ctx, outerRaster, 32, 24)
	defer outer.renderer.EndFrame()

	outer.renderer.ClipPush(2, 3, 10, 11)

	outerClip := outer.renderer.Clip

	inner := newRenderFrame(ctx, innerRaster, 8, 8)
	defer inner.renderer.EndFrame()

	inner.renderer.ClipPush(1, 1, 3, 3)

	require.Same(t, contextRenderer, ctx.RD)
	require.Same(t, outerRaster, outer.renderer.R)
	require.Same(t, innerRaster, inner.renderer.R)
	require.Equal(t, outerClip, outer.renderer.Clip)
	require.NotEqual(t, outer.renderer.Clip, inner.renderer.Clip)
}

func TestScrollerRects(t *testing.T) {
	area := R(0, 0, 200, 100)
	track, thumb := ScrollerRects(area, 0, 400, 255)
	require.Equal(t, R(187, 0, 11, 100), track)
	require.Equal(t, R(187, 0, 11, 30), thumb)

	// at the end the thumb is pinned inside the track
	_, thumb = ScrollerRects(area, 300, 400, 255)
	require.Equal(t, R(187, 70, 11, 30), thumb)

	// a faint scrollbar is narrower
	track, _ = ScrollerRects(area, 0, 400, 0)
	require.Equal(t, 7, track.W())
}

func TestContext_RegionScrollUpdateAlpha(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 200, 100
	// content taller than the view: the scrollbar exists
	root.H = 400
	ctx.viewport.contentH = 400
	ctx.viewport.alpha = 255
	// far left: transparent
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(10, 50))
	require.Equal(t, 0, ctx.viewport.alpha)
	// the bar narrowed while faded ([191,198)); a point inside the full
	// track but outside the faded one is partially transparent
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(189, 50))
	require.Equal(t, 235, ctx.viewport.alpha)
	// over the narrow track: fully visible
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(194, 50))
	require.Equal(t, 255, ctx.viewport.alpha)
}

func TestContext_AnimBegin(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	defer SetAnimations(true)

	// animations off: the target applies at once
	SetAnimations(false)

	n.Collapsed = true
	ctx.AnimBegin(n)
	require.InDelta(t, 0.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())

	// an open animation from 0 to the target after its time
	SetAnimations(true)

	n.Collapsed = false
	n.Anim = 0
	ctx.AnimBegin(n)

	if !anim.Available() {
		require.Equal(t, float32(1), n.Anim)
		require.False(t, ctx.Animating())

		return
	}

	require.True(t, ctx.Animating())

	ctx.AnimStart[0] = Now() - time.Second // the ease is done
	ctx.animStep()
	require.InDelta(t, 1.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())

	// reversing a running animation restarts from where it is
	n.Anim = 0.4
	n.Collapsed = true // target 0
	ctx.AnimBegin(n)
	require.Len(t, ctx.Anim, 1)
	require.InDelta(t, 0.4, float64(ctx.AnimFrom[0]), 1e-6)

	// a class time runs linearly: half the time is half the distance
	n.Anim = 0
	n.Collapsed = false

	oldAnimTime := n.Meta.AnimTime

	n.Meta.AnimTime = time.Second

	defer func() { n.Meta.AnimTime = oldAnimTime }()

	ctx.AnimBegin(n)

	ctx.AnimStart[0] = Now() - 500*time.Millisecond
	ctx.animStep()
	require.InDelta(t, 0.5, float64(n.Anim), 0.02)
}
