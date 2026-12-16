// Tests for the multi-line text area: measure, editing, selection,
// clipboard, undo, scrolling, wrapping and the drawn colors.
// SPDX-License-Identifier: GPL-3.0-or-later
package text

import (
	"fmt"
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func textareaRig(t *testing.T, w, h int) (*kit.Context, *kit.Node) {
	t.Helper()
	ta := NewTextarea().BaseWidget()
	require.NotNil(t, ta)
	ctx := kit.NewContext(ta)
	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()
	return ctx, ta
}

func keyTA(ctx *kit.Context, ta *kit.Node, text, keysym string, mods int) int {
	return ctx.Key(text, keysym, mods)
}

func TestTextareaMeasureRows(t *testing.T) {
	_, ta := textareaRig(t, 240, 200)
	w, h := kit.Natural(ta, testRD)
	require.Equal(t, 12*testRD.Unit(), w)
	require.Equal(t, 8*taLineH(ta)+testRD.Pad(), h, "the default rows are 8")

	require.True(t, kit.SetPropNum(ta, "rows", 3))
	_, h = kit.Natural(ta, testRD)
	require.Equal(t, 3*taLineH(ta)+testRD.Pad(), h)
	require.Equal(t, 3, ta.Rows)
}

func TestTextareaPressFocusAndTyping(t *testing.T) {
	_, ta := textareaRig(t, 240, 160)
	ctx := ta.Ctx()
	require.False(t, ctx.Focus == ta)

	TextareaSetText(ta, "abc\ndef")
	// a click on the second line starts editing there
	ctx.Press(testRD.Pad(), testRD.Pad()/2+taLineH(ta)+taLineH(ta)/2, 0)
	require.Same(t, ta, ctx.Focus)
	require.Equal(t, 4, TextareaCaret(ta), "the offset at the start of line 2")

	keyTA(ctx, ta, "X", "X", 0)
	require.Equal(t, "abc\nXdef", TextareaText(ta))
	keyTA(ctx, ta, "", "Return", 0)
	require.Equal(t, "abc\nX\ndef", TextareaText(ta), "Return inserts a newline")
	require.Same(t, ta, ctx.Focus, "Return keeps the text area focused")
	keyTA(ctx, ta, "\t", "Tab", 0)
	require.Equal(t, "abc\nX\n    def", TextareaText(ta), "Tab inserts four spaces")
	require.Equal(t, "abc\nX\n    def", TextareaText(ta))
}

func TestTextareaValueProperty(t *testing.T) {
	_, ta := textareaRig(t, 200, 100)
	require.True(t, kit.SetPropStr(ta, "value", "one\ntwo"))
	require.Equal(t, "one\ntwo", TextareaText(ta))
	s, ok := kit.GetPropStr(ta, "value")
	require.True(t, ok)
	require.Equal(t, "one\ntwo", s)

	TextareaInsert(ta, 3, "!")
	require.Equal(t, "one!\ntwo", TextareaText(ta))
	TextareaDelete(ta, 3, 4)
	require.Equal(t, "one\ntwo", TextareaText(ta))
}

func TestTextareaColumnMemory(t *testing.T) {
	_, ta := textareaRig(t, 240, 200)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abcdef\nxy\nabcdef")
	TextareaSetCaret(ta, 6)

	keyTA(ctx, ta, "", "End", 0)
	require.Equal(t, 6, TextareaCaret(ta))
	keyTA(ctx, ta, "", "Down", 0)
	require.Equal(t, 9, TextareaCaret(ta), "a short line clamps to its end")
	keyTA(ctx, ta, "", "Down", 0)
	require.Equal(t, 16, TextareaCaret(ta), "the remembered column returns")
	keyTA(ctx, ta, "", "Up", 0)
	require.Equal(t, 9, TextareaCaret(ta))
	keyTA(ctx, ta, "", "Up", 0)
	require.Equal(t, 6, TextareaCaret(ta))
}

func TestTextareaHomeEndAndPage(t *testing.T) {
	_, ta := textareaRig(t, 240, 200)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abc\ndefgh\nij")

	TextareaSetCaret(ta, 6)
	keyTA(ctx, ta, "", "Home", 0)
	require.Equal(t, 4, TextareaCaret(ta))
	keyTA(ctx, ta, "", "End", 0)
	require.Equal(t, 9, TextareaCaret(ta))
	keyTA(ctx, ta, "", "Home", kit.Ctrl)
	require.Equal(t, 0, TextareaCaret(ta))
	keyTA(ctx, ta, "", "End", kit.Ctrl)
	require.Equal(t, 12, TextareaCaret(ta))
}

func TestTextareaSelectionClipboard(t *testing.T) {
	_, ta := textareaRig(t, 240, 100)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.ClipboardSet("")
	TextareaSetText(ta, "hello world")

	TextareaSetSelection(ta, 0, 5)
	a, b, ok := TextareaSelection(ta)
	require.True(t, ok)
	require.Equal(t, 0, a)
	require.Equal(t, 5, b)

	keyTA(ctx, ta, "", "c", kit.Ctrl)
	require.Equal(t, "hello", ctx.ClipboardGet())

	TextareaSetCaret(ta, 11)
	keyTA(ctx, ta, "", "v", kit.Ctrl)
	require.Equal(t, "hello worldhello", TextareaText(ta))

	TextareaSetSelection(ta, 0, 5)
	keyTA(ctx, ta, "", "x", kit.Ctrl)
	require.Equal(t, " worldhello", TextareaText(ta))
	require.Equal(t, "hello", ctx.ClipboardGet())

	require.False(t, TextareaDeleteSelection(ta), "the cut cleared the selection")
}

func TestTextareaEmptyPasteClearsSelection(t *testing.T) {
	_, ta := textareaRig(t, 240, 100)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abc")
	ctx.ClipboardSet("")
	TextareaSetSelection(ta, 0, 3)
	require.Equal(t, 1, keyTA(ctx, ta, "", "v", kit.Ctrl))
	require.Equal(t, "", TextareaText(ta), "an empty clipboard still deletes the selection")
	u, _ := ctx.UndoDepth()
	require.Equal(t, 1, u, "the paste recorded undo")
	require.True(t, ctx.UndoOnce())
	require.Equal(t, "abc", TextareaText(ta))
}

func TestTextareaUndoRedo(t *testing.T) {
	_, ta := textareaRig(t, 240, 100)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abc")
	TextareaSetCaret(ta, 3)

	keyTA(ctx, ta, "d", "d", 0)
	require.Equal(t, "abcd", TextareaText(ta))
	keyTA(ctx, ta, "", "z", kit.Ctrl)
	require.Equal(t, "abc", TextareaText(ta))
	keyTA(ctx, ta, "", "y", kit.Ctrl)
	require.Equal(t, "abcd", TextareaText(ta))

	undo, redo := ctx.UndoDepth()
	require.Equal(t, 1, undo)
	require.Equal(t, 0, redo)
}

func TestTextareaScrollFollowsCaret(t *testing.T) {
	_, ta := textareaRig(t, 200, 100)
	ctx := ta.Ctx()
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	b.WriteString("last")
	TextareaSetText(ta, b.String())
	require.True(t, kit.SetPropNum(ta, "rows", 4))

	ctx.Layout()
	vis := visibleLines(ta)
	require.Less(t, vis, 8)
	TextareaSetCaret(ta, 0)
	TextareaSee(ta, 0)
	require.Equal(t, 0, taData(ta).scroll)

	TextareaSetCaret(ta, len(TextareaText(ta)))
	TextareaSee(ta, TextareaCaret(ta))
	require.Equal(t, taData(ta).nlines-vis, taData(ta).scroll)

	first, visible, total := textareaView(ta, 0)
	require.Equal(t, taData(ta).nlines-vis, first)
	require.Equal(t, vis, visible)
	require.Equal(t, taData(ta).nlines, total)

	// typing at the end keeps the last line in view
	ctx.FocusNode(ta)
	keyTA(ctx, ta, "!", "!", 0)
	require.Equal(t, taData(ta).nlines-vis, taData(ta).scroll)
}

func TestTextareaWrapping(t *testing.T) {
	_, ta := textareaRig(t, 100, 100)
	require.True(t, kit.SetPropNum(ta, "grow", 1))
	TextareaSetText(ta, strings.Repeat("word ", 30))
	ctx := ta.Ctx()
	ctx.Layout()

	tf := taData(ta)
	require.Greater(t, tf.nlines, 1)
	require.True(t, tf.soft[1], "a wrapped line continues the one before")
	for i := 1; i < len(tf.lines); i++ {
		require.Greater(t, tf.lines[i], tf.lines[i-1])
	}
	_, _, total := textareaView(ta, 0)
	require.Equal(t, tf.nlines, total)
}

func TestTextareaCaretDrawPixels(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	drawRig(240, 140)
	_, ta := textareaRig(t, 240, 140)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()
	taData(ta).scroll = 0

	kit.DrawTree(ta, testRD)
	bg := pixel(testRD.R, 200, 100)
	require.Equal(t, uint32(0x181818), bg, "focused text field background (inner_sel)")

	cx := ta.X + testRD.Pad()
	cy := ta.Y + testRD.Pad()/2 + 1
	caret := pixel(testRD.R, cx, cy)
	require.Equal(t, uint32(0x71A8FF), caret, "the caret paints the cursor color")

	// a selection behind spaces: no glyph ink over it
	TextareaSetText(ta, "    \nzz")
	TextareaSetSelection(ta, 0, 4)
	ctx.Layout()
	kit.DrawTree(ta, testRD)
	sx := ta.X + testRD.Pad() + int(testRD.TextWidth("  ", false))
	sy := ta.Y + testRD.Pad()/2 + taLineH(ta)/2
	sel := pixel(testRD.R, sx, sy)
	want := blendBytes([4]uint8{24, 24, 24}, testRD.ThemeSnapshot().Selection)
	require.InDelta(t, int(want[0]), int(byte(sel>>16)), 1)
	require.InDelta(t, int(want[1]), int(byte(sel>>8)), 1)
	require.InDelta(t, int(want[2]), int(byte(sel)), 1)

	// text ink is brighter than the field it sits on
	TextareaSetSelection(ta, 0, 0)
	TextareaSetText(ta, "MMMM")
	ctx.Layout()
	kit.DrawTree(ta, testRD)
	bright := 0
	for y := ta.Y + testRD.Pad()/2; y < ta.Y+testRD.Pad()/2+taLineH(ta); y++ {
		for x := ta.X + testRD.Pad(); x < ta.X+testRD.Pad()+int(testRD.TextWidth("MMMM", false)); x++ {
			if pixel(testRD.R, x, y)&0xFF > 200 {
				bright++
			}
		}
	}
	require.Greater(t, bright, 0, "the text draws bright pixels")
}

func TestTextareaSpans(t *testing.T) {
	drawRig(200, 100)
	_, ta := textareaRig(t, 200, 100)
	TextareaSetText(ta, "abc")
	TextareaSetSpans(ta, []TextSpan{{Start: 1, End: 2}})
	TextareaInsert(ta, 0, "X")
	sp := taData(ta).spans
	require.Equal(t, 2, sp[0].Start, "a span follows text inserted before it")
	require.Equal(t, 3, sp[0].End)
	TextareaDelete(ta, 0, 1)
	require.Equal(t, 1, sp[0].Start, "and text deleted before it")
	require.Equal(t, 2, sp[0].End)

	// a background span paints an opaque block behind the text
	TextareaSetText(ta, "   ")
	TextareaSetSpans(ta, []TextSpan{{
		Start: 0, End: 3, Bg: [4]float32{1, 0, 0, 1}, HasBg: true,
	}})
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()
	kit.DrawTree(ta, testRD)
	sx := ta.X + testRD.Pad() + 2
	sy := ta.Y + testRD.Pad()/2 + taLineH(ta)/2
	require.Equal(t, uint32(0xFF0000), pixel(testRD.R, sx, sy)&0xFFFFFF)
}

// blendBytes is the raster's blend(s, d, 256 * alpha).
func blendBytes(d, s [4]uint8) [4]uint8 {
	f := int(float32(s[3])/255*256 + 0.5)
	nf := 256 - f
	var o [4]uint8
	for i := 0; i < 3; i++ {
		o[i] = uint8((int(s[i])*f + int(d[i])*nf + 128) >> 8)
	}
	o[3] = 255
	return o
}

func TestTextareaEditCaretNormalized(t *testing.T) {
	del := []struct {
		name        string
		caret, a, b int
		text        string
		wantCaret   int
	}{
		{"negative start", 6, -5, 2, "cdef", 4},
		{"reversed range", 5, 4, 1, "abcdef", 5},
		{"oversized end", 5, 3, 100, "abc", 3},
		{"both outside", 3, 50, 100, "abcdef", 3},
		{"caret before range", 1, 2, 4, "abef", 1},
	}
	for _, c := range del {
		t.Run("delete "+c.name, func(t *testing.T) {
			_, ta := textareaRig(t, 200, 100)
			TextareaSetText(ta, "abcdef")
			TextareaSetCaret(ta, c.caret)
			TextareaDelete(ta, c.a, c.b)
			require.Equal(t, c.text, TextareaText(ta))
			require.Equal(t, c.wantCaret, TextareaCaret(ta))
		})
	}
	ins := []struct {
		name       string
		caret, off int
		text       string
		wantCaret  int
	}{
		{"past the end", 6, 100, "abcdefXY", 8},
		{"negative offset", 2, -3, "XYabcdef", 4},
		{"after the caret", 2, 4, "abcdXYef", 2},
	}
	for _, c := range ins {
		t.Run("insert "+c.name, func(t *testing.T) {
			_, ta := textareaRig(t, 200, 100)
			TextareaSetText(ta, "abcdef")
			TextareaSetCaret(ta, c.caret)
			TextareaInsert(ta, c.off, "XY")
			require.Equal(t, c.text, TextareaText(ta))
			require.Equal(t, c.wantCaret, TextareaCaret(ta))
		})
	}
}
