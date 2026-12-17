// Tests for the screen/area/region subsystem: layout shapes, the area
// operators, action zones and edge resizing, region properties and layout,
// maximize/focus, the saved layout, event payloads and drawn pixels.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestSplitArea(t *testing.T) {
	t.Run("AreaSplitShapes", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		left := SplitArea(a, AxisV, 0.5)
		require.NotNil(t, left)
		require.Len(t, r.scr.Kids, 2)
		// the original area keeps the right half; the new one is the left
		require.Same(t, a, r.scr.area(0))
		require.Same(t, left, r.scr.area(1))
		r.layout()

		rightA, leftA := r.scr.area(0), r.scr.area(1)
		require.Equal(t, 300, leftA.v4.x) // the divider vertex
		require.Equal(t, 300, rightA.v1.x)
		require.Equal(t, 0, leftA.v1.x)
		require.Equal(t, 599, rightA.v4.x)
		// inner rects: 2 px border at the window edges and 2 at the divider
		require.Equal(t, kit.NewRect(2, 2, 299, 398), kit.NodeRect(r.scr.area(1)))
		require.Equal(t, kit.NewRect(302, 2, 598, 398), kit.NodeRect(r.scr.area(0)))

		// splitting the right area horizontally puts the new area on top
		top := SplitArea(r.scr.area(0), AxisH, 0.7)
		require.NotNil(t, top)
		require.Len(t, r.scr.Kids, 3)
		r.layout()
		require.Less(t, top.Y, r.scr.area(0).Y)

		// join the top back into the area below it
		require.True(t, AreaJoin(r.scr.area(0), top))
		require.Len(t, r.scr.Kids, 2)
	})

	t.Run("AreaSplitTooSmall", func(t *testing.T) {
		r := newScreenRig(t, 40)
		require.Nil(t, SplitArea(r.scr.area(0), AxisV, 0.5))
		require.Len(t, r.scr.Kids, 1)
	})

	t.Run("AreaCornerSplitDrag", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		require.NotNil(t, SplitArea(a, AxisV, 0.5))
		r.layout()
		r.take()

		tot := a.totrct
		corner := spaceToWindow(kit.NodeRect(r.scr), &kit.Rect{
			Xmin: tot.Xmin, Xmax: tot.Xmin,
			Ymin: tot.Ymin, Ymax: tot.Ymin,
		})
		require.Same(t, &r.scr.Base, r.ctx.HitAt(corner.Xmin, corner.Ymin))
		r.ctx.Press(corner.Xmin, corner.Ymin, 0)
		require.Equal(t, opJoin, r.scr.op)
		// drag right into the area: past the threshold, the split follows
		innerX, innerY := 500, 300
		r.ctx.Motion(innerX, innerY, 0)
		require.Greater(t, r.scr.jd.splitFac, float32(0))
		r.ctx.Release(innerX, innerY, 0)
		r.layout()
		require.Len(t, r.scr.Kids, 3)
		ev := r.take()
		require.NotNil(t, findEvent(ev, r.scr, kit.EvArea))
		require.NotNil(t, findEvent(ev, r.scr, kit.EvChange))
	})
}

func TestAreaFull(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()

	// Ctrl+Space maximizes the area, hiding the other
	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl}))
	r.layout()
	require.Equal(t, ScreenMaximized, r.scr.state)
	require.Equal(t, ScreenMaximized, r.scr.area(0).full)
	require.True(t, r.scr.area(0).Visible())
	require.False(t, r.scr.area(1).Visible())
	require.Equal(t, kit.NewRect(0, 0, 600, 400), kit.NodeRect(r.scr.area(0)))
	require.Equal(t, "maximized", AreaFull(r.scr.area(0)))

	// again restores
	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl}))
	r.layout()
	require.Equal(t, ScreenNormal, r.scr.state)
	require.True(t, r.scr.area(1).Visible())

	// Ctrl+Alt+Space: focus mode hides the header
	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl | kit.Alt}))
	r.layout()
	require.Equal(t, ScreenFull, r.scr.state)
	require.Equal(t, RgnFlagHidden, rgnOf(hdr).Flag&RgnFlagHidden)
	require.Equal(t, 0, rgnOf(hdr).FlagFullscreen&RgnFlagHidden) // the state to come back to
	require.False(t, r.scr.area(1).Visible())

	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl}))
	r.layout()
	require.Equal(t, ScreenNormal, r.scr.state)
	require.Equal(t, 0, rgnOf(hdr).Flag&RgnFlagHidden)

	area := r.scr.area(0)
	require.True(t, area.SetFullMode(ScreenFull))
	r.layout()
	require.Equal(t, ScreenFull, r.scr.state)
	require.True(t, area.SetFullMode(ScreenNormal))
	r.layout()
	require.Equal(t, ScreenNormal, r.scr.state)
	require.Equal(t, 0, rgnOf(hdr).Flag&RgnFlagHidden)
}
