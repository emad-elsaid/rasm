// Tests for the tooltip: raw-rect damage, wrap and rect, timer and draw.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func menuRig(t *testing.T) (*Context, *Base) {
	t.Helper()
	SetScale(1)
	MeasureReset()
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestContext_OpenPopupTooltip(t *testing.T) {
	ctx, _ := menuRig(t)
	ctx.FullDirty = false
	ctx.TipShown = 1
	ctx.TipRect = R(100, 100, 50, 20)

	// Hiding the tooltip includes a 12-pixel shadow margin on each side.
	ctx.Dirty = nil
	ctx.hideTooltip()
	require.Equal(t, []Rect{R(88, 88, 74, 44)}, ctx.Dirty)

	// Opening a popup invalidates only the tooltip rectangle.
	ctx.TipShown = 1
	ctx.Dirty = nil
	ctx.openPopupTooltip()
	require.Equal(t, []Rect{R(100, 100, 50, 20)}, ctx.Dirty)
}

func TestTooltipRect(t *testing.T) {
	t.Run("TooltipWrapAndRect", func(t *testing.T) {
		ctx, root := menuRig(t)
		node := newTestCaption("Hover").BaseWidget()
		node.Desc = "A tooltip long enough that it wraps over several lines when the window is narrow," +
			" because the wrap width follows the window with a sensible maximum."
		node.Weight = 0
		root.Add(node)
		ctx.Layout()

		ctx.TipNode = node
		ctx.TipX, ctx.TipY = node.X+5, node.Y+5
		w, h := testRD.tooltipText(ctx, nil)
		require.Greater(t, h, testRD.LineHeight())
		wrap := max(
			testRD.LineHeight(),
			min(tipMaxWidth*settingsNow().scale, float32(ctx.WinW)-testRD.LineHeight()*tipPaddingX),
		)
		require.LessOrEqual(t, w, wrap+1)

		// a short tooltip fits the window's clamps exactly
		node.Desc = "Short tip"
		r := TooltipRect(ctx)
		require.Greater(t, r.W(), 0)
		require.Greater(t, r.H(), 0)
		mx, my := int(5*settingsNow().scale), int(7*settingsNow().scale)
		require.GreaterOrEqual(t, r.Xmin, mx)
		require.GreaterOrEqual(t, r.Ymin, my)
		require.LessOrEqual(t, r.Xmax, ctx.WinW-mx)
		require.LessOrEqual(t, r.Ymax, ctx.WinH-my)

		// a newline adds the 0.3 line spacer after the first paragraph
		node.Desc = "one\ntwo"
		_, h = testRD.tooltipText(ctx, nil)
		require.InDelta(t, 2*testRD.LineHeight()+testRD.LineHeight()*tipSpacer, h, 0.01)
	})

	t.Run("TooltipAvoidsPointerNearBottom", func(t *testing.T) {
		ctx, root := menuRig(t)
		require.Empty(t, TooltipRect(ctx))

		ctx.TipNode = root
		root.Desc = "Short tip"
		root.H = ctx.WinH
		ctx.TipX = ctx.WinW / 2
		r := TooltipRect(ctx)
		require.Equal(t, ctx.WinH-7, r.Ymax)

		ctx.TipY = r.Ymax
		require.Equal(t, r, TooltipRect(ctx))

		ctx.TipY--
		r.Translate(0, -int(3*CtxRenderer(ctx).LineHeight()))
		require.Equal(t, r, TooltipRect(ctx))
	})
}
