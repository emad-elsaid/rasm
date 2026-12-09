// Tests for the leaf widgets.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func leafRig(t *testing.T) (*Context, *Node, *Node) {
	t.Helper()
	r := drawRig(240, 120)
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 240, 120
	root.X, root.Y, root.W, root.H = 0, 0, 240, 120
	_ = r
	return ctx, root, nil
}

func TestButtonClick(t *testing.T) {
	ctx, root, _ := leafRig(t)
	b := NewNode("button")
	b.Text = "Run"
	root.Add(b)
	ctx.Layout()
	clicks := 0
	b.OnClick = func(*Node) { clicks++ }
	var events int
	ctx.Tap = func(e Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvClick {
			events++
		}
	}
	require.Equal(t, 1, b.Class.Press(b, &InputEvent{}))
	// the release only clicks inside
	b.Class.Release(b, &InputEvent{Inside: false})
	require.Zero(t, clicks)
	b.Class.Release(b, &InputEvent{Inside: true})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, events)

	// Return clicks too
	b.Class.Key(b, &InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)
}

func TestButtonMeasure(t *testing.T) {
	b := NewNode("button")
	b.Text = "Hi"
	w, h := Natural(b, testRD)
	require.Equal(t, Unit(), h)
	require.GreaterOrEqual(t, w, 3*Unit())

	empty := NewNode("button")
	w, _ = Natural(empty, testRD)
	require.Equal(t, Unit(), w)
}

func TestCheckboxToggleAndValueText(t *testing.T) {
	SetAnimations(false)
	defer SetAnimations(true)
	ctx, root, _ := leafRig(t)
	cb := NewNode("checkbox")
	cb.Label = "Option"
	root.Add(cb)
	ctx.Layout()

	require.Equal(t, 1, cb.Class.Press(cb, &InputEvent{}))
	require.InDelta(t, 1.0, cb.Value, 0)
	require.True(t, ctx.DtActive != 0)
	require.Equal(t, DragGroupToggle, ctx.DtGroup)

	s, ok := cb.Class.ToText(cb)
	require.True(t, ok)
	require.Equal(t, "True", s)
	require.True(t, cb.Class.FromText(cb, "no"))
	require.InDelta(t, 0.0, cb.Value, 0)

	// checked and unchecked boxes draw different colors
	cb.SetValue(1)
	ctx.Layout()
	DrawTree(root, testRD)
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
	DrawTree(root, testRD)
	unchecked := whites()
	require.Greater(t, checked, unchecked)
}

func TestToggleDrawsSelection(t *testing.T) {
	ctx, root, _ := leafRig(t)
	tg := NewNode("toggle")
	tg.Label = "Bold"
	tg.Value = 1
	root.Add(tg)
	ctx.Layout()
	DrawTree(root, testRD)
	sel := pixel(testRD.R, tg.X+tg.W-4, tg.Y+tg.H/2)
	tg.SetValue(0)
	DrawTree(root, testRD)
	unsel := pixel(testRD.R, tg.X+tg.W-4, tg.Y+tg.H/2)
	// selected toggles use inner_sel (blue-ish in the dark theme)
	require.NotEqual(t, sel, unsel)
}

func TestDecoratorMeasure(t *testing.T) {
	d := NewNode("decorator")
	w, h := Natural(d, testRD)
	require.Equal(t, Unit(), w)
	require.Equal(t, Unit(), h)
}

func TestProgressDrawsBar(t *testing.T) {
	r := drawRig(120, 20)
	p := NewNode("progress")
	p.Factor = 0.5
	p.X, p.Y, p.W, p.H = 0, 0, 100, 20
	p.Class.Draw(testRD, p)
	fill := RGBA(ActiveTheme().Progress.Item)
	px := pixel(r, 10, 10)
	require.InDelta(t, fill[2], float64(px&0xFF)/255, 0.02, "the left half is the bar color")
	track := RGBA(ActiveTheme().Progress.Inner)
	px = pixel(r, 90, 10)
	require.InDelta(t, track[2], float64(px&0xFF)/255, 0.02, "the right half is the track")
}

func TestButtonImageRefDrawsNoLabel(t *testing.T) {
	// a source that never decodes: the ref exists, the size does not
	paint := func(text string) []uint32 {
		n := NewNode("button")
		n.Text = text
		n.X, n.Y, n.W, n.H = 0, 0, 80, 24
		SetNodeImageSource(n, "/nonexistent/button.png", FitContain)
		r := drawRig(80, 24)
		n.Class.Draw(testRD, n)
		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "upstream draws no label when an image ref is set")
}
