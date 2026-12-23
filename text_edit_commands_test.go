// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the text edit core.

package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/textedit"
	"github.com/stretchr/testify/require"
)

func TestTextEdit_Selection(t *testing.T) {
	te := NewTextEdit("hello", false)
	require.Equal(t, 5, te.Caret)
	require.Equal(t, textedit.Changed, te.Key(nil, "!", "exclam", 0))
	require.Equal(t, "hello!", te.Text)

	// Ctrl+A then typing replaces the selection
	require.Equal(t, textedit.Changed, te.Key(nil, "", "a", input.Ctrl))
	require.True(t, te.DeleteSelection())
	require.Empty(t, te.Text)
	te.insert("new")
	require.Equal(t, "new", te.Text)
}

func TestTextEdit_Key(t *testing.T) {
	t.Run("TextEditKeys", func(t *testing.T) {
		te := NewTextEdit("abc", false)
		// Left moves, Shift+Left extends
		te.Key(nil, "", "Left", 0)
		require.Equal(t, 2, te.Caret)
		te.Key(nil, "", "Left", input.Shift)
		require.Equal(t, 1, te.Caret)
		require.Equal(t, 2, te.Anchor)
		// a selection + Left collapses to its start
		te.Key(nil, "", "Left", 0)
		require.Equal(t, 1, te.Caret)
		require.Equal(t, -1, te.Anchor)

		// BackSpace deletes before the caret
		te.Key(nil, "", "BackSpace", 0)
		require.Equal(t, "bc", te.Text)
		// Delete deletes at it
		te.Key(nil, "", "Delete", 0)
		require.Equal(t, "c", te.Text)

		require.Equal(t, textedit.Confirm, te.Key(nil, "", "Return", 0))
		require.Equal(t, textedit.Cancel, te.Key(nil, "", "Escape", 0))
		require.Equal(t, textedit.Prev, te.Key(nil, "", "Tab", input.Shift))
		require.Equal(t, textedit.Next, te.Key(nil, "", "Tab", 0))
	})

	t.Run("TextEditClipboardAndUndo", func(t *testing.T) {
		ctx := NewContext(nil)
		te := NewTextEdit("copy me", false)
		te.Key(ctx, "", "a", input.Ctrl)
		te.Key(ctx, "", "c", input.Ctrl)
		require.Equal(t, "copy me", ctx.Clipboard.Get())

		// paste at the end
		te.moveTo(te.Len, false)
		te.Key(ctx, "", "v", input.Ctrl)
		require.Equal(t, "copy mecopy me", te.Text)

		// cut
		te.Key(ctx, "", "a", input.Ctrl)
		te.Key(ctx, "", "x", input.Ctrl)
		require.Empty(t, te.Text)
		require.Equal(t, "copy mecopy me", ctx.Clipboard.Get())

		// the edit's own undo stack: Ctrl+Z restores the cut text
		te2 := NewTextEdit("abc", false)
		te2.Key(ctx, "d", "d", 0)
		require.Equal(t, "abcd", te2.Text)
		te2.Key(ctx, "", "z", input.Ctrl)
		require.Equal(t, "abc", te2.Text)
		te2.Key(ctx, "", "y", input.Ctrl)
		require.Equal(t, "abcd", te2.Text)
	})

	t.Run("TextEditWordStepAndHomeEnd", func(t *testing.T) {
		te := NewTextEdit("one two three", false)
		te.Key(nil, "", "Home", 0)
		require.Equal(t, 0, te.Caret)
		te.Key(nil, "", "Right", input.Ctrl) // next word boundary
		require.Positive(t, te.Caret)
		require.Less(t, te.Caret, te.Len)
		te.Key(nil, "", "End", 0)
		require.Equal(t, te.Len, te.Caret)
	})
}

func TestRenderer_TeDraw(t *testing.T) {
	r := gpu.NewRaster(80, 24)
	te := NewTextEdit("", false)
	rect := Pixels(0, 0, 80, 24)
	testFrame(r).TeDraw(te, &rect, DefaultTheme().Text)

	cur := colors.RGBA(DefaultTheme().Cursor)
	x := rect.Min.X + Pad()
	px := pixel(r, x, rect.Min.Y+rect.Dy()/2)
	require.InDelta(t, cur[2], float64(px&0xFF)/255, 0.02, "the caret paints the cursor color")
}
