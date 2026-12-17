// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"fmt"
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/fieldtest"
	"github.com/stretchr/testify/require"
)

func textareaRig(t *testing.T, w, h int) *Textarea {
	t.Helper()
	ta := New("", Opt{})
	require.NotNil(t, ta)
	ctx := kit.NewContext(ta)
	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ta
}

func TestTextareaMeasureRows(t *testing.T) {
	ta := textareaRig(t, 240, 200)
	w, h := kit.Natural(ta, fieldtest.Renderer)
	require.Equal(t, 12*fieldtest.Renderer.Unit(), w)
	require.Equal(t, 111, h, "eight default lines")

	ta.SetRows(4)
	_, h = kit.Natural(ta, fieldtest.Renderer)
	require.Equal(t, 59, h, "Blender 5.3.1 four-line textbox at 1×")
	require.Equal(t, 4, ta.Rows)
}

func TestTextareaPressFocusAndTyping(t *testing.T) {
	ta := textareaRig(t, 240, 160)
	ctx := ta.Ctx()
	require.False(t, ctx.Focus == ta.BaseWidget())

	TextareaSetText(ta, "abc\ndef")
	// a click on the second line starts editing there
	lineH := taLineH(ta)
	ctx.Press(fieldtest.Renderer.Pad(), fieldtest.Renderer.Pad()/2+lineH+lineH/2, 0)
	require.Same(t, ta.BaseWidget(), ctx.Focus)
	require.Equal(t, 4, TextareaCaret(ta), "the offset at the start of line 2")

	ctx.Key("X", "X", 0)
	require.Equal(t, "abc\nXdef", TextareaText(ta))
	ctx.Key("", "Return", 0)
	require.Equal(t, "abc\nX\ndef", TextareaText(ta), "Return inserts a newline")
	require.Same(t, ta.BaseWidget(), ctx.Focus, "Return keeps the text area focused")
	ctx.Key("\t", "Tab", 0)
	require.Equal(t, "abc\nX\n    def", TextareaText(ta), "Tab inserts four spaces")
	require.Equal(t, "abc\nX\n    def", TextareaText(ta))
}

func TestTextareaTextValue(t *testing.T) {
	ta := textareaRig(t, 200, 100)
	ta.SetTextValue("one\ntwo")
	require.Equal(t, "one\ntwo", TextareaText(ta))
	require.Equal(t, "one\ntwo", ta.TextValue())

	TextareaInsert(ta, 3, "!")
	require.Equal(t, "one!\ntwo", ta.TextValue())
	TextareaDelete(ta, 3, 4)
	require.Equal(t, "one\ntwo", TextareaText(ta))
}

func TestTextareaSetValueString(t *testing.T) {
	var changes []string
	ta := New("", Opt{OnChange: func(value string) {
		changes = append(changes, value)
	}})
	ctx := kit.NewContext(ta)
	ta.SetTextValue("first")
	ta.SetValueString("first")
	require.Empty(t, changes)

	ctx.InInput++
	ta.SetValueString("two\nlines")
	ctx.InInput--
	require.Equal(t, "two\nlines", TextareaText(ta))
	require.Equal(t, []string{"two\nlines"}, changes)
	undo, _ := ctx.UndoDepth()
	require.Equal(t, 1, undo)
	require.True(t, ctx.UndoOnce())
	require.Equal(t, "first", ta.TextValue())
}

func TestTextareaColumnMemory(t *testing.T) {
	ta := textareaRig(t, 240, 200)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abcdef\nxy\nabcdef")
	TextareaSetCaret(ta, 6)

	ctx.Key("", "End", 0)
	require.Equal(t, 6, TextareaCaret(ta))
	ctx.Key("", "Down", 0)
	require.Equal(t, 9, TextareaCaret(ta), "a short line clamps to its end")
	ctx.Key("", "Down", 0)
	require.Equal(t, 16, TextareaCaret(ta), "the remembered column returns")
	ctx.Key("", "Up", 0)
	require.Equal(t, 9, TextareaCaret(ta))
	ctx.Key("", "Up", 0)
	require.Equal(t, 6, TextareaCaret(ta))
}

func TestTextareaHomeEndAndPage(t *testing.T) {
	ta := textareaRig(t, 240, 200)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abc\ndefgh\nij")

	TextareaSetCaret(ta, 6)
	ctx.Key("", "Home", 0)
	require.Equal(t, 4, TextareaCaret(ta))
	ctx.Key("", "End", 0)
	require.Equal(t, 9, TextareaCaret(ta))
	ctx.Key("", "Home", kit.Ctrl)
	require.Equal(t, 0, TextareaCaret(ta))
	ctx.Key("", "End", kit.Ctrl)
	require.Equal(t, 12, TextareaCaret(ta))
}

func TestTextareaSelectionClipboard(t *testing.T) {
	ta := textareaRig(t, 240, 100)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.ClipboardSet("")
	TextareaSetText(ta, "hello world")

	TextareaSetSelection(ta, 0, 5)
	a, b, ok := TextareaSelection(ta)
	require.True(t, ok)
	require.Equal(t, 0, a)
	require.Equal(t, 5, b)

	ctx.Key("", "c", kit.Ctrl)
	require.Equal(t, "hello", ctx.ClipboardGet())

	TextareaSetCaret(ta, 11)
	ctx.Key("", "v", kit.Ctrl)
	require.Equal(t, "hello worldhello", TextareaText(ta))

	TextareaSetSelection(ta, 0, 5)
	ctx.Key("", "x", kit.Ctrl)
	require.Equal(t, " worldhello", TextareaText(ta))
	require.Equal(t, "hello", ctx.ClipboardGet())

	require.False(t, TextareaDeleteSelection(ta), "the cut cleared the selection")
}

func TestTextareaEmptyPasteClearsSelection(t *testing.T) {
	ta := textareaRig(t, 240, 100)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abc")
	ctx.ClipboardSet("")
	TextareaSetSelection(ta, 0, 3)
	require.Equal(t, 1, ctx.Key("", "v", kit.Ctrl))
	require.Equal(t, "", TextareaText(ta), "an empty clipboard still deletes the selection")
	u, _ := ctx.UndoDepth()
	require.Equal(t, 1, u, "the paste recorded undo")
	require.True(t, ctx.UndoOnce())
	require.Equal(t, "abc", TextareaText(ta))
}

func TestTextareaUndoRedo(t *testing.T) {
	ta := textareaRig(t, 240, 100)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	TextareaSetText(ta, "abc")
	TextareaSetCaret(ta, 3)

	ctx.Key("d", "d", 0)
	require.Equal(t, "abcd", TextareaText(ta))
	ctx.Key("", "z", kit.Ctrl)
	require.Equal(t, "abc", TextareaText(ta))
	ctx.Key("", "y", kit.Ctrl)
	require.Equal(t, "abcd", TextareaText(ta))

	undo, redo := ctx.UndoDepth()
	require.Equal(t, 1, undo)
	require.Equal(t, 0, redo)
}

func TestTextareaScrollFollowsCaret(t *testing.T) {
	ta := textareaRig(t, 200, 100)
	ctx := ta.Ctx()

	var b strings.Builder
	for i := range 40 {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	b.WriteString("last")
	TextareaSetText(ta, b.String())
	ta.SetRows(4)

	ctx.Layout()
	vis := visibleLines(ta)
	require.Less(t, vis, 8)
	TextareaSetCaret(ta, 0)
	TextareaSee(ta, 0)
	require.Equal(t, 0, ta.scroll)

	TextareaSetCaret(ta, len(TextareaText(ta)))
	TextareaSee(ta, TextareaCaret(ta))
	require.Equal(t, ta.nlines-vis, ta.scroll)

	first, visible, total := ta.View(0)
	require.Equal(t, ta.nlines-vis, first)
	require.Equal(t, vis, visible)
	require.Equal(t, ta.nlines, total)

	// typing at the end keeps the last line in view
	ctx.FocusNode(ta)
	ctx.Key("!", "!", 0)
	require.Equal(t, ta.nlines-vis, ta.scroll)
}

func TestTextareaWrapping(t *testing.T) {
	ta := textareaRig(t, 100, 100)
	ta.SetGrow(true)
	TextareaSetText(ta, strings.Repeat("word ", 30))
	ctx := ta.Ctx()
	ctx.Layout()

	require.Greater(t, ta.nlines, 1)
	require.True(t, ta.soft[1], "a wrapped line continues the one before")

	for i := 1; i < len(ta.lines); i++ {
		require.Greater(t, ta.lines[i], ta.lines[i-1])
	}
	_, _, total := ta.View(0)
	require.Equal(t, ta.nlines, total)

	ta.SetGrow(false)
	ta.SetHTML(true)
	require.True(t, ta.HTMLMode())
	_, _, wrapped := ta.View(0)
	require.Equal(t, total, wrapped)
	ta.SetHTML(false)
	_, _, unwrapped := ta.View(0)
	require.Equal(t, 1, unwrapped)
}

func TestTextareaCaretDrawPixels(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	fieldtest.Frame(240, 140)
	ta := textareaRig(t, 240, 140)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()
	ta.scroll = 0

	kit.DrawTree(ta, fieldtest.Renderer)
	bg := fieldtest.Pixel(fieldtest.Renderer.R, 200, 100)
	require.Equal(t, uint32(0x181818), bg, "focused text field background (inner_sel)")

	cx := ta.X + fieldtest.Renderer.Pad()
	cy := ta.Y + fieldtest.Renderer.Pad()/2 + 1
	caret := fieldtest.Pixel(fieldtest.Renderer.R, cx, cy)
	require.Equal(t, uint32(0x71A8FF), caret, "the caret paints the cursor color")

	// a selection behind spaces: no glyph ink over it
	TextareaSetText(ta, "    \nzz")
	TextareaSetSelection(ta, 0, 4)
	ctx.Layout()
	kit.DrawTree(ta, fieldtest.Renderer)
	sx := ta.X + fieldtest.Renderer.Pad() + int(fieldtest.Renderer.TextWidth("  ", false))
	sy := ta.Y + fieldtest.Renderer.Pad()/2 + taLineH(ta)/2
	sel := fieldtest.Pixel(fieldtest.Renderer.R, sx, sy)
	want := blendBytes([4]uint8{24, 24, 24}, fieldtest.Renderer.ThemeSnapshot().Selection)
	require.InDelta(t, int(want[0]), int(byte(sel>>16)), 1)
	require.InDelta(t, int(want[1]), int(byte(sel>>8)), 1)
	require.InDelta(t, int(want[2]), int(byte(sel)), 1)

	// text ink is brighter than the field it sits on
	TextareaSetSelection(ta, 0, 0)
	TextareaSetText(ta, "MMMM")
	ctx.Layout()
	kit.DrawTree(ta, fieldtest.Renderer)
	bright := 0

	for y := ta.Y + fieldtest.Renderer.Pad()/2; y < ta.Y+fieldtest.Renderer.Pad()/2+taLineH(ta); y++ {
		for x := ta.X + fieldtest.Renderer.Pad(); x < ta.X+fieldtest.Renderer.Pad()+int(fieldtest.Renderer.TextWidth("MMMM", false)); x++ {
			if fieldtest.Pixel(fieldtest.Renderer.R, x, y)&0xFF > 200 {
				bright++
			}
		}
	}
	require.Greater(t, bright, 0, "the text draws bright pixels")
}

func TestTextareaSpans(t *testing.T) {
	fieldtest.Frame(200, 100)
	ta := textareaRig(t, 200, 100)
	TextareaSetText(ta, "abc")
	TextareaSetSpans(ta, []TextSpan{{Start: 1, End: 2}})
	TextareaInsert(ta, 0, "X")
	sp := ta.spans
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
	kit.DrawTree(ta, fieldtest.Renderer)
	sx := ta.X + fieldtest.Renderer.Pad() + 2
	sy := ta.Y + fieldtest.Renderer.Pad()/2 + taLineH(ta)/2
	require.Equal(t, uint32(0xFF0000), fieldtest.Pixel(fieldtest.Renderer.R, sx, sy)&0xFFFFFF)
}

// blendBytes is the raster's blend(s, d, 256 * alpha).
func blendBytes(d, s [4]uint8) [4]uint8 {
	f := int(float32(s[3])/255*256 + 0.5)
	nf := 256 - f

	var o [4]uint8
	for i := range 3 {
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
			ta := textareaRig(t, 200, 100)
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
			ta := textareaRig(t, 200, 100)
			TextareaSetText(ta, "abcdef")
			TextareaSetCaret(ta, c.caret)
			TextareaInsert(ta, c.off, "XY")
			require.Equal(t, c.text, TextareaText(ta))
			require.Equal(t, c.wantCaret, TextareaCaret(ta))
		})
	}
}
