// Tests for the text, search and hotkey fields: measure, focus and
// edit lifecycle, keys and clipboard, the field walk, the search icon,
// key capture, and drawn pixels.
// SPDX-License-Identifier: GPL-3.0-or-later
package text

import (
	"strings"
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

// fieldRig is a laid-out column holding one field of the given type.
func fieldRig(t *testing.T, typ string) (*kit.Context, *kit.Node, *kit.Node) {
	t.Helper()
	drawRig(240, 120)
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 240, 120
	n := newByName(typ)
	root.Add(n)
	ctx.Layout()

	return ctx, root, n
}

func countAbove(r *gpu.Raster, x0, y0, x1, y1, threshold int) int {
	n := 0

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := r.Pixels()[y*r.Width()+x]
			if int((p>>16)&0xFF) > threshold && int((p>>8)&0xFF) > threshold && int(p&0xFF) > threshold {
				n++
			}
		}
	}

	return n
}

func drawFresh(root *kit.Node) *gpu.Raster {
	r := drawRig(240, 120)
	kit.DrawTree(root, testRD)

	return r
}

func TestTextWidgetInfo(t *testing.T) {
	text, search, hotkey := NewText().BaseWidget(), NewSearch().BaseWidget(), NewHotkey().BaseWidget()
	require.Equal(t, kit.ClsInteractive|kit.ClsValue|kit.ClsDrags, text.Meta.Flags)
	require.Equal(t, kit.CursorText, text.Meta.Cursor)
	require.True(t, func() bool {
		_, ok := text.Widget.(kit.Editor)

		return ok
	}())
	require.True(t, func() bool {
		_, ok := text.Widget.(kit.TextParser)

		return ok
	}())
	require.Equal(t, kit.ClsInteractive|kit.ClsValue|kit.ClsDrags, search.Meta.Flags)
	require.Equal(t, kit.ClsInteractive|kit.ClsValue, hotkey.Meta.Flags)
}

func TestTextMeasure(t *testing.T) {
	n := NewText().BaseWidget()
	w, h := n.Widget.(kit.Measurer).Measure(testRD)
	require.Equal(t, 7*testRD.Unit(), w)
	require.Equal(t, testRD.Unit(), h)

	hk := NewHotkey().BaseWidget()
	w, h = hk.Widget.(kit.Measurer).Measure(testRD)
	require.Equal(t, 6*testRD.Unit(), w)
	require.Equal(t, testRD.Unit(), h)
}

func TestTextToFromText(t *testing.T) {
	n := NewText().BaseWidget()
	n.Text = "old"
	s, ok := n.Widget.(kit.TextProvider).ToText()
	require.True(t, ok)
	require.Equal(t, "old", s)
	require.True(t, n.Widget.(kit.TextParser).FromText("new"))
	require.Equal(t, "new", n.Text)
	n.Widget.(kit.Resetter).Reset()
	require.Empty(t, n.Text)
}

func TestTextClickFocusTypeConfirm(t *testing.T) {
	ctx, _, n := fieldRig(t, "text")
	n.Text = "abc"
	ctx.LayoutDirty = true
	ctx.Layout()

	submits := 0
	n.Flags |= kit.NFEvents
	ctx.Tap = func(e kit.Event) {
		if e.EventKind() == kit.EventKind(kit.EvSubmit) {
			submits++
		}
	}

	require.Equal(t, 1, ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0))
	require.Equal(t, n, ctx.Focus)
	require.NotNil(t, n.Edit)
	require.Equal(t, "abc", n.Edit.Text)

	require.Equal(t, 1, ctx.Key("d", "d", 0))
	require.Equal(t, "abcd", n.Edit.Text)
	require.Equal(t, "abc", n.Text, "a plain field applies text on confirm")

	require.Equal(t, 1, ctx.Key("", "Return", 0))
	require.Nil(t, ctx.Focus)
	require.Nil(t, n.Edit)
	require.Equal(t, "abcd", n.Text)
	require.Equal(t, 1, submits)

	// activate selects the whole value
	n.Widget.(kit.Activator).Activate()
	require.Equal(t, n, ctx.Focus)
	require.Equal(t, 0, n.Edit.Anchor)
	require.Equal(t, 4, n.Edit.Caret)
}

func TestTextDoubleAndDragSelect(t *testing.T) {
	_, _, n := fieldRig(t, "text")
	n.Edit = kit.NewTextEdit("one two", false)

	// a double-click selects the word under the pointer
	require.Equal(t, 1, textDbl(n, &kit.InputEvent{Lx: testRD.Pad() + 2}))
	require.Equal(t, 0, n.Edit.Anchor)
	require.Equal(t, 3, n.Edit.Caret)

	// the drag extends the selection
	px := int(testRD.TextWidth("one t", false))
	require.Equal(t, 1, textDrag(n, &kit.InputEvent{Lx: testRD.Pad() + px}))
	require.Greater(t, n.Edit.Caret, 3)
}

func TestTextEscapeCancels(t *testing.T) {
	ctx, _, n := fieldRig(t, "text")
	n.Text = "keep"
	ctx.LayoutDirty = true
	ctx.Layout()

	ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
	ctx.Key("x", "x", 0)
	require.Equal(t, "keepx", n.Edit.Text)
	require.Equal(t, 1, ctx.Key("", "Escape", 0))
	require.Nil(t, ctx.Focus)
	require.Nil(t, n.Edit)
	require.Equal(t, "keep", n.Text, "cancel discards the edit")
}

func TestTextCtrlACV(t *testing.T) {
	ctx, _, n := fieldRig(t, "text")
	n.Text = "abc"
	ctx.LayoutDirty = true
	ctx.Layout()

	ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
	ctx.Key("", "a", kit.Ctrl)
	require.Equal(t, 0, n.Edit.Anchor)
	require.Equal(t, 3, n.Edit.Caret)
	ctx.Key("", "c", kit.Ctrl)
	require.Equal(t, "abc", ctx.ClipboardGet())

	ctx.Key("", "End", 0)
	ctx.Key("", "v", kit.Ctrl)
	require.Equal(t, "abcabc", n.Edit.Text)
	ctx.Key("", "Return", 0)
	require.Equal(t, "abcabc", n.Text)
}

func TestTextTabWalksFields(t *testing.T) {
	ctx, root, a := fieldRig(t, "text")
	a.Text = "one"
	b := NewText().BaseWidget()
	b.Text = "two"
	root.Add(b)
	ctx.LayoutDirty = true
	ctx.Layout()

	ctx.Press(a.X+a.W/2, a.Y+a.H/2, 0)
	require.Equal(t, a, ctx.Focus)
	ctx.Key("", "Tab", 0)
	require.Nil(t, a.Edit)
	require.Equal(t, "one", a.Text)
	require.Equal(t, b, ctx.Focus)
	require.NotNil(t, b.Edit)
	require.Equal(t, "two", b.Edit.Text)
}

func TestSearchInitAndLiveEdit(t *testing.T) {
	s := NewSearch().BaseWidget()
	require.Equal(t, "Search", s.Placeholder)
	require.NotZero(t, s.Flags&kit.NFLive)
	require.Equal(t, "SEARCH", kit.IconName(s.Icon))

	ctx, _, s := fieldRig(t, "search")
	// a press on the magnifier still edits: the C has no clear button
	require.Equal(t, 1, ctx.Press(s.X+2, s.Y+s.H/2, 0))
	require.Equal(t, s, ctx.Focus)
	require.NotNil(t, s.Edit)
	require.Equal(t, 1, ctx.Key("q", "q", 0))
	require.Equal(t, "q", s.Text, "the search field is live")
}

func TestSearchDrawsMagnifier(t *testing.T) {
	ctx, root, s := fieldRig(t, "search")
	ctx.LayoutDirty = true
	ctx.Layout()

	drawFresh(root)
	icon := countAbove(testRD.R, s.X, s.Y, s.X+testRD.IconSize()+4, s.Y+s.H, 90)
	require.Greater(t, icon, 0, "the magnifier paints over the field")

	_, root2, tf := fieldRig(t, "text")
	drawFresh(root2)
	plain := countAbove(testRD.R, tf.X, tf.Y, tf.X+testRD.IconSize()+4, tf.Y+tf.H, 90)
	require.Zero(t, plain)
}

func TestTextFieldDrawsInnerAndCaret(t *testing.T) {
	ctx, root, n := fieldRig(t, "text")
	n.Text = "Hi"
	ctx.LayoutDirty = true
	ctx.Layout()
	kit.DrawTree(root, testRD)
	require.Equal(t, uint32(0x001D1D1D), pixel(testRD.R, n.X+n.W-5, n.Y+n.H/2))

	// an empty focused field puts the solid caret at the left text edge
	n.Text = ""
	ctx.LayoutDirty = true
	ctx.Layout()
	ctx.Press(n.X+n.W/2, n.Y+n.H/2, 0)
	drawFresh(root)
	require.Equal(t, uint32(0x0071A8FF), pixel(testRD.R, n.X+testRD.Pad(), n.Y+n.H/2))
}

func TestTeDrawSelectionAndMask(t *testing.T) {
	color := [4]uint8{230, 230, 230, 255}
	rect := kit.R(10, 10, 100, 20)
	r := drawRig(120, 40)
	te := kit.NewTextEdit("abc", false)
	kit.TeKey(te, nil, "", "a", kit.Ctrl)
	testRD.TeDraw(te, &rect, color)
	p := pixel(r, 20, 14)
	require.Greater(t, int(p&0xFF), int((p>>16)&0xFF)+20, "the selection is blue")

	r = drawRig(120, 40)
	te = kit.NewTextEdit("abc", false)
	te.Mask = '*'
	testRD.TeDraw(te, &rect, color)
	masked := append([]uint32(nil), r.Pixels()...)
	r = drawRig(120, 40)
	te = kit.NewTextEdit("abc", false)
	testRD.TeDraw(te, &rect, color)
	require.NotEqual(t, masked, r.Pixels(), "masked glyphs differ from plain text")
}

func TestTeDrawScrollsLongText(t *testing.T) {
	drawRig(120, 40)
	rect := kit.R(10, 10, 60, 20)
	te := kit.NewTextEdit(strings.Repeat("x", 100), false)
	testRD.TeDraw(te, &rect, [4]uint8{230, 230, 230, 255})
	require.Greater(t, te.Scroll, float32(0))
}

func TestKeyLabel(t *testing.T) {
	require.Equal(
		t,
		"Ctrl Alt Shift A",
		keyLabel(&kit.InputEvent{Keysym: "a", Mods: kit.Ctrl | kit.Alt | kit.Shift}),
	)
	require.Equal(t, "Spacebar", keyLabel(&kit.InputEvent{Keysym: "space"}))
	require.Equal(t, "Page Up", keyLabel(&kit.InputEvent{Keysym: "Prior"}))
	require.Equal(t, "Esc", keyLabel(&kit.InputEvent{Keysym: "Escape"}))
	require.Equal(t, "F1", keyLabel(&kit.InputEvent{Keysym: "F1"}))
	require.True(t, isModifier("Shift_L"))
	require.True(t, isModifier("Control_R"))
	require.False(t, isModifier("a"))
}

func TestHotkeyCapture(t *testing.T) {
	ctx, _, hk := fieldRig(t, "hotkey")
	ctx.Press(hk.X+hk.W/2, hk.Y+hk.H/2, 0)
	require.Equal(t, 99, hk.DragMode)
	require.Equal(t, hk, ctx.Focus)

	// a modifier alone stays in capture
	ctx.Key("", "Shift_L", 0)
	require.Equal(t, 99, hk.DragMode)
	require.Empty(t, hk.Text)

	// a real key labels the combination and leaves capture
	ctx.Key("a", "a", kit.Ctrl)
	require.Zero(t, hk.DragMode)
	require.Nil(t, ctx.Focus)
	require.Equal(t, "Ctrl A", hk.Text)

	// Escape leaves without changing the shortcut
	ctx.Press(hk.X+hk.W/2, hk.Y+hk.H/2, 0)
	require.Equal(t, 99, hk.DragMode)
	ctx.Key("", "Escape", 0)
	require.Zero(t, hk.DragMode)
	require.Nil(t, ctx.Focus)
	require.Equal(t, "Ctrl A", hk.Text)
}

func TestHotkeyValueActivate(t *testing.T) {
	ctx, _, hk := fieldRig(t, "hotkey")
	hk.Text = "Ctrl B"
	require.Equal(t, 1, hk.Widget.(kit.KeyHandler).Key(&kit.InputEvent{Keysym: "Return"}))
	require.Equal(t, 99, hk.DragMode)
	require.Equal(t, hk, ctx.Focus)
}

func TestHotkeyDrawStates(t *testing.T) {
	ctx, root, hk := fieldRig(t, "hotkey")
	ctx.LayoutDirty = true
	ctx.Layout()

	none := drawFresh(root)
	require.Greater(t, countAbove(testRD.R, hk.X, hk.Y, hk.X+hk.W, hk.Y+hk.H, 150), 0)

	hk.Text = "Ctrl A"
	ctrl := drawFresh(root)
	require.NotEqual(t, none.Pixels(), ctrl.Pixels())

	hk.DragMode = 99
	capture := drawFresh(root)
	require.NotEqual(t, ctrl.Pixels(), capture.Pixels())
}

func TestTextFieldWalkWraps(t *testing.T) {
	a := NewText().BaseWidget()
	b := NewText().BaseWidget()
	root := kit.NewColumn().BaseWidget()
	root.Add(a)
	root.Add(b)
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	root.X, root.Y, root.W, root.H = 0, 0, 200, 100
	ctx.Layout()
	kit.BeginEdit(a, "a", false)
	kit.EditNext(a, 1)
	require.Equal(t, b, ctx.Focus)
	// Tab from the last field wraps to the first
	kit.EditNext(b, 1)
	require.Equal(t, a, ctx.Focus)
	// Shift+Tab from the first wraps to the last
	kit.EditNext(a, -1)
	require.Equal(t, b, ctx.Focus)
}

func TestTextFieldPlaceholderAndMaskDraw(t *testing.T) {
	r := drawRig(120, 24)
	n := NewText().BaseWidget()
	n.Placeholder = "Search"
	n.X, n.Y, n.W, n.H = 0, 0, 100, 20
	n.Widget.(kit.Drawer).Draw(testRD)
	ph := 0

	for y := range 20 {
		for x := range 100 {
			if pixel(r, x, y)&0xFF > 40 {
				ph++
			}
		}
	}
	require.Greater(t, ph, 0, "the placeholder draws")

	m := NewText().BaseWidget()
	m.Edit = kit.NewTextEdit("secret", false)
	m.Mask = '*'
	m.X, m.Y, m.W, m.H = 0, 0, 100, 20
	rm := drawRig(120, 24)
	m.Widget.(kit.Drawer).Draw(testRD)
	stars := 0

	for x := range 100 {
		if pixel(rm, x, 10)&0xFF > 40 {
			stars++
		}
	}
	require.Greater(t, stars, 0, "the mask draws")
}

func TestHotkeyDrawStatesDiffer(t *testing.T) {
	r := drawRig(120, 40)
	h := NewHotkey().BaseWidget()
	h.X, h.Y, h.W, h.H = 0, 0, 100, 20
	h.Widget.(kit.Drawer).Draw(testRD)
	off := 0

	for x := range 100 {
		if pixel(r, x, 10)&0xFF > 60 {
			off++
		}
	}
	r2 := drawRig(120, 40)
	h.Value = 1
	h.Text = "Ctrl S"
	h.Widget.(kit.Drawer).Draw(testRD)
	on := 0

	for x := range 100 {
		if pixel(r2, x, 10)&0xFF > 60 {
			on++
		}
	}
	require.NotEqual(t, off, on, "the bound state draws differently")
}

func newByName(typ string) *kit.Node {
	switch typ {
	case "search":
		return NewSearch().BaseWidget()
	case "hotkey":
		return NewHotkey().BaseWidget()
	case "text":
		return NewText().BaseWidget()
	}
	panic("newByName: unknown " + typ)
}
