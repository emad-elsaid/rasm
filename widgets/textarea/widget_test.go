// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/fieldtest"
	"github.com/stretchr/testify/require"
)

func textareaRig(t *testing.T, w, h int) *Textarea {
	t.Helper()
	ta := New("", Opt{})
	require.NotNil(t, ta)
	ctx := rasm.NewContext(ta)
	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ta
}

func TestTextarea_SetRows(t *testing.T) {
	ta := textareaRig(t, 240, 200)
	w, h := rasm.Natural(ta, fieldtest.Renderer)
	require.Equal(t, 12*fieldtest.Renderer.Unit(), w)
	require.Equal(t, 111, h, "eight default lines")

	ta.SetRows(4)
	_, h = rasm.Natural(ta, fieldtest.Renderer)
	require.Equal(t, 59, h, "Blender 5.3.1 four-line textbox at 1×")
	require.Equal(t, 4, ta.Rows)
}

func TestTextarea_TextValue(t *testing.T) {
	t.Run("ContinuousEditing", func(t *testing.T) {
		ta := textareaRig(t, 240, 120)
		ctx := ta.Ctx()
		defer ctx.Free()
		ctx.UndoLimit = 64

		ctx.Focus = &ta.Base
		for range 5000 {
			ctx.Key("é", "e", 0)
			ctx.Key("", "BackSpace", 0)
		}
		ctx.Key("x", "x", 0)
		require.Equal(t, "x", ta.TextValue())
		undo, redo := ctx.UndoDepth()
		require.Equal(t, ctx.UndoLimit, undo)
		require.Zero(t, redo)
		require.True(t, ctx.UndoOnce())
		require.True(t, ctx.RedoOnce())
		require.Equal(t, "x", ta.TextValue())
	})

	ta := textareaRig(t, 200, 100)
	ta.SetTextValue("one\ntwo")
	require.Equal(t, "one\ntwo", TextareaText(ta))
	require.Equal(t, "one\ntwo", ta.TextValue())

	TextareaInsert(ta, 3, "!")
	require.Equal(t, "one!\ntwo", ta.TextValue())
	TextareaDelete(ta, 3, 4)
	require.Equal(t, "one\ntwo", TextareaText(ta))
}

func TestTextarea_SetValueString(t *testing.T) {
	var changes []string
	ta := New("", Opt{OnChange: func(value string) {
		changes = append(changes, value)
	}})
	ctx := rasm.NewContext(ta)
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

func TestTextarea_SetGrow(t *testing.T) {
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

func TestTextarea_Ime(t *testing.T) {
	t.Run("ImeTextareaComposition", func(t *testing.T) {
		ctx, n, r := imeRig(t, "hello")
		ctx.FocusNode(n)
		require.Same(t, &n.Base, ctx.Focus)
		TextareaSetCaret(n, 5)

		require.Equal(t, 1, ctx.ImeEvent(rasm.ImeCompositionStart, nil))
		require.True(t, ctx.ImeComposing())
		require.Equal(t, 1, ctx.ImeEvent(rasm.ImeComposition, &rasm.ImeEvent{
			Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6,
		}))
		require.Equal(t, "かな", n.ime.Text)

		_, drawErr := ctx.Render(r, 300, 200, true)
		require.NoError(t, drawErr)
		require.True(t, n.ime.CandValid)
		require.True(t, n.ime.CaretValid)
		require.GreaterOrEqual(t, n.ime.CaretX, n.X)
		require.Equal(t, taLineH(n), n.ime.CaretH)

		require.Equal(t, 1, ctx.ImeEvent(rasm.ImeComposition, &rasm.ImeEvent{
			Result: "世界", CursorPos: -1, SelStart: -1, SelEnd: -1,
		}))
		require.Equal(t, "hello世界", TextareaText(n))

		require.Equal(t, 1, ctx.ImeEvent(rasm.ImeCompositionEnd, nil))
		require.False(t, ctx.ImeComposing())
		require.Empty(t, n.ime.Text)
	})

	t.Run("ImeTextareaCommitOnEndEdit", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "hi")
		ctx.FocusNode(n)
		TextareaSetCaret(n, 2)
		ctx.ImeEvent(rasm.ImeCompositionStart, nil)
		ctx.ImeEvent(rasm.ImeComposition, &rasm.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
		ctx.FocusNode(nil)
		require.Nil(t, ctx.Focus)
		require.Equal(t, "hiあ", TextareaText(n))
	})
}
