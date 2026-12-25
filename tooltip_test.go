// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the tooltip: raw-rect damage, wrap and rect, timer and draw.

package rasm

import (
	"image"
	"testing"

	"github.com/stretchr/testify/require"
)

func menuRig(t *testing.T) (*Context, *Base) {
	t.Helper()

	root := newTestStack().BaseWidget()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestContext_OpenPopupTooltip(t *testing.T) {
	ctx, _ := menuRig(t)

	ctx.FullDirty = false
	ctx.tip.shown = true
	ctx.tip.rect = Pixels(100, 100, 50, 20)

	// Hiding the tooltip includes a 12-pixel shadow margin on each side.
	ctx.Dirty = nil
	ctx.HideTooltip()
	require.Equal(t, []image.Rectangle{Pixels(88, 88, 74, 44)}, ctx.Dirty)

	// Opening a popup invalidates only the tooltip rectangle.
	ctx.tip.shown = true
	ctx.Dirty = nil
	ctx.openPopupTooltip()
	require.Equal(t, []image.Rectangle{Pixels(100, 100, 50, 20)}, ctx.Dirty)
}

func TestTooltip_SetTooltip(t *testing.T) {
	ctx, root := menuRig(t)
	defer ctx.Free()

	caption := newTestCaption("Hover")
	root.Add(caption)
	ctx.Layout()

	ctx.Hover = &caption.Base

	require.Empty(t, TooltipOf(root))
	ctx.TooltipTimeout()
	require.False(t, ctx.TooltipVisible())

	caption.SetTooltip("Short")
	ctx.TooltipTimeout()
	require.True(t, ctx.TooltipVisible())

	before := ctx.tip.rect

	caption.SetTooltip("A much longer description")
	require.Greater(t, ctx.tip.rect.Dx(), before.Dx())
	require.Equal(t, "A much longer description", TooltipOf(caption))

	caption.SetTooltip("")
	require.False(t, ctx.TooltipVisible())
	require.Empty(t, TooltipOf(ctx.Hover))
}

func TestTooltipRect(t *testing.T) {
	t.Run("TooltipWrapAndRect", func(t *testing.T) {
		ctx, root := menuRig(t)
		caption := newTestCaption("Hover")
		node := &caption.Base

		caption.SetTooltip("A tooltip long enough that it wraps over several lines when the window is narrow," +
			" because the wrap width follows the window with a sensible maximum.")

		root.Add(node)
		ctx.Layout()

		ctx.tip.node = node
		ctx.tip.x, ctx.tip.y = node.X+5, node.Y+5

		rd := CtxRenderer(ctx)
		w, h := tooltipText(rd, ctx, nil)
		require.Greater(t, h, rd.LineHeight())
		require.Greater(t, len(ctx.tip.content.root.Kids), 1)

		first := ctx.tip.content.root.Kids[0]

		wrap := max(
			rd.LineHeight(),
			min(tipMaxWidth*ctx.Scale(), float32(ctx.WinW)-rd.LineHeight()*tipPaddingX),
		)
		require.LessOrEqual(t, w, wrap+1)

		// a short tooltip fits the window's clamps exactly
		caption.SetTooltip("Short tip")

		r := TooltipRect(ctx)
		require.Len(t, ctx.tip.content.root.Kids, 1)
		require.Same(t, first, ctx.tip.content.root.Kids[0])
		require.Positive(t, r.Dx())
		require.Positive(t, r.Dy())

		mx, my := int(5*ctx.Scale()), int(7*ctx.Scale())
		require.GreaterOrEqual(t, r.Min.X, mx)
		require.GreaterOrEqual(t, r.Min.Y, my)
		require.LessOrEqual(t, r.Max.X, ctx.WinW-mx)
		require.LessOrEqual(t, r.Max.Y, ctx.WinH-my)

		// a newline adds the 0.3 line spacer after the first paragraph
		caption.SetTooltip("one\ntwo")

		_, h = tooltipText(rd, ctx, nil)
		require.InDelta(t, 2*rd.LineHeight()+rd.LineHeight()*tipSpacer, h, 0.01)
	})

	t.Run("TooltipAvoidsPointerNearBottom", func(t *testing.T) {
		ctx, _ := menuRig(t)
		require.Empty(t, TooltipRect(ctx))

		caption := newTestCaption("Hover")

		ctx.tip.node = &caption.Base
		caption.SetTooltip("Short tip")

		caption.H = ctx.WinH
		ctx.tip.x = ctx.WinW / 2

		r := TooltipRect(ctx)
		require.Equal(t, ctx.WinH-7, r.Max.Y)

		ctx.tip.y = r.Max.Y
		require.Equal(t, r, TooltipRect(ctx))

		ctx.tip.y--

		r = r.Sub(image.Pt(0, int(3*CtxRenderer(ctx).LineHeight())))
		require.Equal(t, r, TooltipRect(ctx))
	})
}
