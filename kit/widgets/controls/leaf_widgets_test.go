// Tests for the controls.
// SPDX-License-Identifier: GPL-3.0-or-later
package controls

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

func leafRig(t *testing.T) (*kit.Context, *kit.Column) {
	t.Helper()
	drawRig(240, 120)
	root := kit.NewColumn()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 240, 120
	root.X, root.Y, root.W, root.H = 0, 0, 240, 120

	return ctx, root
}

func TestButtonClick(t *testing.T) {
	ctx, root := leafRig(t)
	b := NewButton("")
	b.Text = "Run"
	root.Add(b)
	ctx.Layout()
	clicks := 0
	b.OnClick = func() { clicks++ }
	var events int
	ctx.Tap = func(e kit.Event) {
		if e.EventKind() == kit.EventKind(kit.EvClick) {
			events++
		}
	}
	require.Equal(t, 1, b.Press(&kit.InputEvent{}))
	// the release only clicks inside
	b.Release(&kit.InputEvent{Inside: false})
	require.Zero(t, clicks)
	b.Release(&kit.InputEvent{Inside: true})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, events)

	// Return clicks too
	b.Key(&kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)
}

func TestButtonThemeState(t *testing.T) {
	b := NewButton("Save")
	require.Zero(t, kit.StateOf(b)&(kit.STNoEmboss|kit.STActiveDefault))
	b.SetActiveDefault(true)
	require.NotZero(t, kit.StateOf(&b.Base)&kit.STActiveDefault)
	b.SetActiveDefault(false)
	require.Zero(t, kit.StateOf(b)&kit.STActiveDefault)
	require.NotZero(t, kit.StateOf(NewIconButton("FILE"))&kit.STNoEmboss)
}

func TestButtonMeasure(t *testing.T) {
	b := NewButton("")
	b.Text = "Hi"
	w, h := kit.Natural(b, testRD)
	require.Equal(t, testRD.Unit(), h)
	require.GreaterOrEqual(t, w, 3*testRD.Unit())

	empty := NewButton("")
	w, _ = kit.Natural(empty, testRD)
	require.Equal(t, testRD.Unit(), w)
}

func TestCheckboxToggleAndValueText(t *testing.T) {
	kit.SetAnimations(false)
	defer kit.SetAnimations(true)
	ctx, root := leafRig(t)
	cb := NewCheckbox("", false)
	cb.Label = "Option"
	root.Add(cb)
	ctx.Layout()

	require.Equal(t, 1, cb.Press(&kit.InputEvent{}))
	require.InDelta(t, 1.0, cb.Value, 0)
	require.True(t, ctx.DtActive != 0)
	require.Equal(t, kit.DragGroupToggle, ctx.DtGroup)

	s, ok := cb.ToText()
	require.True(t, ok)
	require.Equal(t, "True", s)
	require.True(t, cb.FromText("no"))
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

func TestHTMLCheckboxTogglesOnlyOnReleaseInside(t *testing.T) {
	ctx, root := leafRig(t)
	cb := NewCheckbox("Option", false)
	cb.SetHTML(true)
	root.Add(cb)
	ctx.Layout()
	cb.Press(&kit.InputEvent{})
	require.Zero(t, ctx.DtActive)
	cb.Release(&kit.InputEvent{})
	require.Zero(t, cb.Value)
	cb.Press(&kit.InputEvent{})
	require.Zero(t, cb.Value)
	cb.Release(&kit.InputEvent{Inside: true})
	require.Equal(t, 1.0, cb.Value)
}

func TestToggleDrawsSelection(t *testing.T) {
	ctx, root := leafRig(t)
	tg := NewToggle("", false)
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
	d := NewDecorator(false)
	w, h := kit.Natural(d, testRD)
	require.Equal(t, testRD.Unit(), w)
	require.Equal(t, testRD.Unit(), h)
}

func TestButtonImageRefDrawsNoLabel(t *testing.T) {
	// a source that never decodes: the ref exists, the size does not
	paint := func(text string) []uint32 {
		n := NewButton("")
		n.Text = text
		n.X, n.Y, n.W, n.H = 0, 0, 80, 24
		n.SetImageSource("/nonexistent/button.png", kit.FitContain)
		r := drawRig(80, 24)
		n.Draw(testRD)

		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "upstream draws no label when an image ref is set")
}

func TestRadioSelection(t *testing.T) {
	kit.SetScale(1)
	r := NewRadio()
	r.Label = "Pick"
	w, h := kit.Natural(r, testRD)
	require.Equal(t, testRD.Unit()+int(testRD.TextWidth(r.Label, false))+testRD.Pad(), w)
	require.Equal(t, testRD.Unit(), h)
	require.Zero(t, r.Value)

	require.Equal(t, 1, r.Press(&kit.InputEvent{}))
	require.InDelta(t, 1.0, r.Value, 0)
	text, ok := r.ToText()
	require.True(t, ok)
	require.Equal(t, "1", text)
	// a radio only ever turns itself on
	r.Press(&kit.InputEvent{})
	require.InDelta(t, 1.0, r.Value, 0)
}

func TestSetIconOnAssigns(t *testing.T) {
	n := NewToggle("", false)
	n.SetIcon(3)
	n.SetIconOn(7)
	require.Equal(t, 7, n.IconOn)
	n.SetIconOn(0)
	require.Equal(t, 0, n.IconOn)
	require.Equal(t, 3, n.Icon)
}
