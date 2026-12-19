// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/fieldtest"
	"github.com/stretchr/testify/require"
)

func imeRig(t *testing.T, text string) (*kit.Context, *Textarea, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	fieldtest.Renderer.BeginFrame(r, 300, 200)
	fieldtest.Renderer.ClipReset(300, 200)
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n := New("", Opt{})
	TextareaSetText(n, text)
	root.Add(n)
	ctx.Configure(300, 200)
	t.Cleanup(n.Free)

	return ctx, n, r
}

func TestTextarea_Press(t *testing.T) {
	t.Run("extend across lines and cut from the touch menu", func(t *testing.T) {
		w := New("first\nsecond", Opt{Rows: 4})
		s := coretest.New(column.New(column.Opt{Padding: 60}, w), 400, 260)
		defer s.Close()
		s.Frame()
		x := float32(w.X + taIns(w, 3))
		y := float32(w.Y + taIns(w, 0))
		h := float32(taLineH(w))
		s.Touch(1, kit.TouchDown, x+10, y+h/2, 0)
		s.Advance(600 * time.Millisecond)
		s.Frame()
		s.Touch(1, kit.TouchUp, x+10, y+h/2, 0)
		s.Frame()
		require.Equal(t, 5, w.caret)

		right := x + s.Ctx.RD.TextWidth("first", false) + 9
		s.Touch(1, kit.TouchDown, right, y+h+9, 0)
		s.Touch(1, kit.TouchMove, right+80, y+2*h+9, 0)
		s.Touch(1, kit.TouchUp, right+80, y+2*h+9, 0)
		s.Frame()
		require.Equal(t, len("first\nsecond"), w.caret)
		s.Touch(1, kit.TouchDown, 20, y-30, 0)
		w.Invalidate()
		s.Frame()
		s.Touch(1, kit.TouchUp, 20, y-30, 0)
		s.Frame()
		require.Empty(t, w.TextValue())
		require.Equal(t, "first\nsecond", s.Ctx.ClipboardGet())
	})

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

func TestTextarea_Key(t *testing.T) {
	t.Run("TextareaColumnMemory", func(t *testing.T) {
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
	})

	t.Run("TextareaHomeEndAndPage", func(t *testing.T) {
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
	})

	t.Run("TextareaSelectionClipboard", func(t *testing.T) {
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
	})

	t.Run("TextareaEmptyPasteClearsSelection", func(t *testing.T) {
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
	})

	t.Run("TextareaUndoRedo", func(t *testing.T) {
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
	})
}
