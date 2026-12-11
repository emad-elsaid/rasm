// Tests for the leaf widgets.
// SPDX-License-Identifier: GPL-3.0-or-later
package leaf

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)
	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func leafRig(t *testing.T) (*kit.Context, *kit.Node, *gpu.Raster) {
	t.Helper()
	r := drawRig(240, 120)
	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 240, 120
	root.X, root.Y, root.W, root.H = 0, 0, 240, 120
	return ctx, root, r
}

func TestButtonClick(t *testing.T) {
	ctx, root, _ := leafRig(t)
	b := kit.NewNode("button")
	b.Text = "Run"
	root.Add(b)
	ctx.Layout()
	clicks := 0
	b.OnClick = func(*kit.Node) { clicks++ }
	var events int
	ctx.Tap = func(e kit.Event) {
		if e.EventKind() == kit.EventKind(kit.EvClick) {
			events++
		}
	}
	require.Equal(t, 1, b.Class.Press(b, &kit.InputEvent{}))
	// the release only clicks inside
	b.Class.Release(b, &kit.InputEvent{Inside: false})
	require.Zero(t, clicks)
	b.Class.Release(b, &kit.InputEvent{Inside: true})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, events)

	// Return clicks too
	b.Class.Key(b, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)
}

func TestButtonMeasure(t *testing.T) {
	b := kit.NewNode("button")
	b.Text = "Hi"
	w, h := kit.Natural(b, testRD)
	require.Equal(t, kit.Unit(), h)
	require.GreaterOrEqual(t, w, 3*kit.Unit())

	empty := kit.NewNode("button")
	w, _ = kit.Natural(empty, testRD)
	require.Equal(t, kit.Unit(), w)
}

func TestCheckboxToggleAndValueText(t *testing.T) {
	kit.SetAnimations(false)
	defer kit.SetAnimations(true)
	ctx, root, _ := leafRig(t)
	cb := kit.NewNode("checkbox")
	cb.Label = "Option"
	root.Add(cb)
	ctx.Layout()

	require.Equal(t, 1, cb.Class.Press(cb, &kit.InputEvent{}))
	require.InDelta(t, 1.0, cb.Value, 0)
	require.True(t, ctx.DtActive != 0)
	require.Equal(t, kit.DragGroupToggle, ctx.DtGroup)

	s, ok := cb.Class.ToText(cb)
	require.True(t, ok)
	require.Equal(t, "True", s)
	require.True(t, cb.Class.FromText(cb, "no"))
	require.InDelta(t, 0.0, cb.Value, 0)

	// checked and unchecked boxes draw different colors
	cb.SetValue(1)
	ctx.Layout()
	kit.DrawTree(root, testRD)
	whites := func() int {
		n := 0
		for y := cb.Y; y < cb.Y+cb.H; y++ {
			for x := cb.X; x < cb.X+cb.H; x++ {
				if pixel(testRD.R, x, y)&0xFF > 200 {
					n++
				}
			}
		}
		return n
	}
	checked := whites() // the white checkmark
	cb.SetValue(0)
	kit.DrawTree(root, testRD)
	unchecked := whites()
	require.Greater(t, checked, unchecked)
}

func TestToggleDrawsSelection(t *testing.T) {
	ctx, root, _ := leafRig(t)
	tg := kit.NewNode("toggle")
	tg.Label = "Bold"
	tg.Value = 1
	root.Add(tg)
	ctx.Layout()
	kit.DrawTree(root, testRD)
	sel := pixel(testRD.R, tg.X+tg.W-4, tg.Y+tg.H/2)
	tg.SetValue(0)
	kit.DrawTree(root, testRD)
	unsel := pixel(testRD.R, tg.X+tg.W-4, tg.Y+tg.H/2)
	// selected toggles use inner_sel (blue-ish in the dark theme)
	require.NotEqual(t, sel, unsel)
}

func TestDecoratorMeasure(t *testing.T) {
	d := kit.NewNode("decorator")
	w, h := kit.Natural(d, testRD)
	require.Equal(t, kit.Unit(), w)
	require.Equal(t, kit.Unit(), h)
}

func TestProgressDrawsBar(t *testing.T) {
	r := drawRig(120, 20)
	p := kit.NewNode("progress")
	p.Factor = 0.5
	p.X, p.Y, p.W, p.H = 0, 0, 100, 20
	p.Class.Draw(testRD, p)
	fill := kit.RGBA(kit.ActiveTheme().Progress.Item)
	px := pixel(r, 10, 10)
	require.InDelta(t, fill[2], float64(px&0xFF)/255, 0.02, "the left half is the bar color")
	track := kit.RGBA(kit.ActiveTheme().Progress.Inner)
	px = pixel(r, 90, 10)
	require.InDelta(t, track[2], float64(px&0xFF)/255, 0.02, "the right half is the track")
}

func TestButtonImageRefDrawsNoLabel(t *testing.T) {
	// a source that never decodes: the ref exists, the size does not
	paint := func(text string) []uint32 {
		n := kit.NewNode("button")
		n.Text = text
		n.X, n.Y, n.W, n.H = 0, 0, 80, 24
		kit.SetNodeImageSource(n, "/nonexistent/button.png", kit.FitContain)
		r := drawRig(80, 24)
		n.Class.Draw(testRD, n)
		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "upstream draws no label when an image ref is set")
}

func TestRadioSelection(t *testing.T) {
	kit.SetScale(1)
	r := kit.NewNode("radio")
	r.Label = "Pick"
	w, h := kit.Natural(r, testRD)
	require.Equal(t, kit.Unit()+int(testRD.TextWidth(r.Label, false))+kit.Pad(), w)
	require.Equal(t, kit.Unit(), h)
	require.Zero(t, r.Value)

	require.Equal(t, 1, radioPress(r, &kit.InputEvent{}))
	require.InDelta(t, 1.0, r.Value, 0)
	text, ok := radioToText(r)
	require.True(t, ok)
	require.Equal(t, "1", text)
	// a radio only ever turns itself on
	radioPress(r, &kit.InputEvent{})
	require.InDelta(t, 1.0, r.Value, 0)
}
