// Tests for the tooltip: raw-rect damage, wrap and rect, timer and draw.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func menuRig(t *testing.T) (*Context, *Node) {
	t.Helper()
	SetScale(1)
	MeasureReset()
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestOpenPopupTooltipDamagesRawRect(t *testing.T) {
	ctx, _ := menuRig(t)
	ctx.FullDirty = false
	ctx.TipShown = 1
	ctx.TipRect = R(100, 100, 50, 20)

	// hide_tooltip grows the rect by 12 on each side
	ctx.Dirty = nil
	ctx.hideTooltip()
	require.Equal(t, []Rect{R(88, 88, 74, 44)}, ctx.Dirty)

	// bk_open_popup damages only the raw rect
	ctx.TipShown = 1
	ctx.Dirty = nil
	ctx.openPopupTooltip()
	require.Equal(t, []Rect{R(100, 100, 50, 20)}, ctx.Dirty)
}

func TestTooltipWrapAndRect(t *testing.T) {
	ctx, root := menuRig(t)
	node := NewBox().BaseWidget()
	node.Text = "Hover"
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
}

func TestTooltipAvoidsPointerNearBottom(t *testing.T) {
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
}

func TestTooltipTimerAndDraw(t *testing.T) {
	ctx, root := menuRig(t)
	node := NewBox().BaseWidget()
	node.Text = "Hover"
	node.Desc = "Tip"
	node.Weight = 0
	root.Add(node)
	r := gpu.NewRaster(400, 300)
	ctx.Render(r, 400, 300, true)

	ctx.TipNode = node
	ctx.TipX, ctx.TipY = node.X+5, node.Y+3
	ctx.Hover = node
	ctx.TipShown = 0
	ctx.Grab = nil
	ctx.TooltipTimeout()
	require.Equal(t, 1, ctx.TipShown)
	require.NotEmpty(t, ctx.Dirty)
	rr := ctx.TipRect
	require.Greater(t, rr.W(), 0)
	require.Greater(t, rr.H(), 0)

	px, py := rr.Xmin+rr.W()/2, rr.Ymin+rr.H()/2
	before := pixel(r, px, py)
	ctx.FullDirty = true
	ctx.Render(r, 400, 300, true)
	after := pixel(r, px, py)
	require.NotEqual(t, before, after, "the tooltip is drawn")

	// hiding damages its rect again
	ctx.Dirty = ctx.Dirty[:0]
	require.Equal(t, 1, ctx.hideTooltip())
	require.NotEmpty(t, ctx.Dirty)
}
