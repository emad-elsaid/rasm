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
	testFrame(r)
	testRD.ClipReset(200, 100)
	root := NewColumn().BaseWidget()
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

func TestRenderFrameStateIsIndependent(t *testing.T) {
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

func TestRenderCommandsReplayMatchesCPU(t *testing.T) {
	const width, height = 160, 64
	directRaster := gpu.NewRaster(width, height)
	recordingRaster := gpu.NewRaster(width, height)
	replayRaster := gpu.NewRaster(width, height)
	testFrame(directRaster)
	testFrame(recordingRaster)
	testFrame(replayRaster)

	directRoot := NewColumn().BaseWidget()
	directRoot.Add(labelNode("Command replay"))
	directContext := NewContext(directRoot)
	directContext.Render(directRaster, width, height, true)

	recordingRoot := NewColumn().BaseWidget()
	recordingRoot.Add(labelNode("Command replay"))
	recordingContext := NewContext(recordingRoot)
	commands := gpu.NewCommandBuffer()
	recordingRaster.AttachSink(commands)
	recordingContext.Render(recordingRaster, width, height, true)
	recordingRaster.DetachSink()

	backend := gpu.NewSoftwareBackend(replayRaster)
	require.NoError(t, commands.Replay(backend))
	require.Equal(t, directRaster.Pixels(), replayRaster.Pixels())
}

func TestRenderDamageRegions(t *testing.T) {
	ctx, r, root := renderRig(t)
	ctx.Render(r, 200, 100, true)
	before := append([]uint32(nil), r.Pixels()...)
	SetPropStr(root.Kids[0], "text", "changed") // the label property change damages it
	regions := ctx.Render(r, 200, 100, false)
	require.Equal(t, 1, regions)
	require.False(t, ctx.NeedsRender())
	changed := 0
	for i := range before {
		if before[i] != r.Pixels()[i] {
			changed++
		}
	}
	require.Greater(t, changed, 0, "the label's pixels were repainted")
}

func TestDirtyRectsMergeAndCoalesce(t *testing.T) {
	ctx := NewContext(nil)
	ctx.FullDirty = false
	ctx.Dirty = nil
	ctx.DirtyRect(R(0, 0, 10, 10))
	ctx.DirtyRect(R(8, 8, 20, 10)) // overlaps the first: merged
	require.Len(t, ctx.Dirty, 1)
	require.Equal(t, R(0, 0, 28, 18), ctx.Dirty[0])

	ctx.Dirty = nil
	for i := 0; i < maxDirty; i++ {
		ctx.DirtyRect(R(i*20, 0, 5, 5)) // disjoint, fills the bound
	}
	require.Len(t, ctx.Dirty, maxDirty)
	ctx.DirtyRect(R(1000, 1000, 10, 10)) // coalesces into one
	require.Len(t, ctx.Dirty, 1)
	require.Equal(t, R(0, 0, 1010, 1010), ctx.Dirty[0])
}

func TestSetHeaderOwnsTheNode(t *testing.T) {
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	header := NewColumn().BaseWidget()
	ctx.SetHeader(header)
	require.Equal(t, ctx, header.CtxRoot)
	require.True(t, ctx.LayoutDirty)

	other := NewColumn().BaseWidget()
	ctx.SetHeader(other)
	require.Nil(t, header.CtxRoot)
	require.Equal(t, ctx, other.CtxRoot)
	require.Equal(t, other, ctx.Header)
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
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	// content taller than the view: the scrollbar exists
	root.H = 400
	ctx.ContentH = 400
	ctx.ScrollAlpha = 255
	// far left: transparent
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(10, 50))
	require.Equal(t, 0, ctx.ScrollAlpha)
	// the bar narrowed while faded ([191,198)); a point inside the full
	// track but outside the faded one is partially transparent
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(189, 50))
	require.Equal(t, 235, ctx.ScrollAlpha)
	// over the narrow track: fully visible
	require.Equal(t, 1, ctx.RegionScrollUpdateAlpha(194, 50))
	require.Equal(t, 255, ctx.ScrollAlpha)
}

func TestAnimationTargetAndStep(t *testing.T) {
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	n := NewColumn().BaseWidget()
	root.Add(n)
	defer SetAnimations(true)

	// animations off: the target applies at once
	SetAnimations(false)
	n.Flags |= NFCollapsed
	ctx.AnimBegin(n)
	require.InDelta(t, 0.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())

	// an open animation from 0 to the target after its time
	SetAnimations(true)
	n.Flags &^= NFCollapsed
	n.Anim = 0
	ctx.AnimBegin(n)
	require.True(t, ctx.Animating())
	ctx.AnimStart[0] = NowSeconds() - 1 // the ease is done
	ctx.animStep()
	require.InDelta(t, 1.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())

	// reversing a running animation restarts from where it is
	n.Anim = 0.4
	n.Flags |= NFCollapsed // target 0
	ctx.AnimBegin(n)
	require.Len(t, ctx.Anim, 1)
	require.InDelta(t, 0.4, float64(ctx.AnimFrom[0]), 1e-6)

	// a class time runs linearly: half the time is half the distance
	n.Anim = 0
	n.Flags &^= NFCollapsed
	oldAnimTime := n.Meta.AnimTime
	n.Meta.AnimTime = 1.0
	defer func() { n.Meta.AnimTime = oldAnimTime }()
	ctx.AnimBegin(n)
	ctx.AnimStart[0] = NowSeconds() - 0.5
	ctx.animStep()
	require.InDelta(t, 0.5, float64(n.Anim), 0.02)
}

func TestPopupDamageMarginIncludesShadow(t *testing.T) {
	type popupWidget struct{ Base }
	n := InitBase(&popupWidget{Base: Base{Meta: Metadata{Name: "popup-test", Flags: ClsPopup}}})
	require.GreaterOrEqual(t, damageMargin(n, true),
		int(float32(ActiveTheme().MenuShadowWidth)*settingsNow().scale)+6)
}
