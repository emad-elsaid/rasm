// Tests for the frame loop, the region scrollbar and the animations.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func renderRig(t *testing.T) (*Context, *gpu.Raster, *Node) {
	t.Helper()
	r := gpu.NewRaster(200, 100)
	Active = Draw{R: r}
	ClipReset(200, 100)
	root := NewNode("column")
	ctx := NewContext(root)
	root.Add(labelNode("Hello render"))
	return ctx, r, root
}

func TestRenderFullAndClean(t *testing.T) {
	ctx, r, _ := renderRig(t)
	require.True(t, ctx.NeedsRender() || ctx.LayoutDirty)
	require.Equal(t, 1, ctx.Render(r, 200, 100, true))
	lit := 0
	for _, p := range r.Pixels() {
		if p != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 0)
	require.False(t, ctx.NeedsRender())
	require.Equal(t, 0, ctx.Render(r, 200, 100, false))
}

func TestRenderDamageRegions(t *testing.T) {
	ctx, r, root := renderRig(t)
	ctx.Render(r, 200, 100, true)
	SetStr(root.Kids[0], "text", "changed") // the label property change damages it
	regions := ctx.Render(r, 200, 100, false)
	require.Equal(t, 1, regions)
	require.False(t, ctx.NeedsRender())
}

func TestConfigure(t *testing.T) {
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

func TestRegionScrollbarFades(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	// content taller than the view: the scrollbar exists
	root.H = 400
	ctx.ContentH = 400
	ctx.ScrollAlpha = 255
	// far left: transparent
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(10, 50))
	require.Equal(t, 0, ctx.ScrollAlpha)
	// over the track: fully visible (it narrowed while faded, so use its
	// visible-position centre)
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(194, 50))
	require.Equal(t, 255, ctx.ScrollAlpha)
}

func TestAnimationTargetAndStep(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	n := NewNode("column")
	root.Add(n)
	defer SetAnimations(true)

	// animations off: the target applies at once
	SetAnimations(false)
	n.Flags |= NFCollapsed
	ctx.animStart(n)
	require.InDelta(t, 0.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())

	// an open animation from 0 to the target after its time
	SetAnimations(true)
	n.Flags &^= NFCollapsed
	n.Anim = 0
	ctx.animStart(n)
	require.True(t, ctx.Animating())
	ctx.AnimStart[0] = nowSeconds() - 1 // the ease is done
	ctx.animStep()
	require.InDelta(t, 1.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())
}
