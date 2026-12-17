// Tests for the text edit core.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTextEdit_Selection(t *testing.T) {
	te := NewTextEdit("hello", false)
	require.Equal(t, 5, te.Caret)
	require.Equal(t, TEChanged, TeKey(te, nil, "!", "exclam", 0))
	require.Equal(t, "hello!", te.Text)

	// Ctrl+A then typing replaces the selection
	require.Equal(t, TEChanged, TeKey(te, nil, "", "a", Ctrl))
	require.True(t, te.DeleteSelection())
	require.Equal(t, "", te.Text)
	te.insert("new")
	require.Equal(t, "new", te.Text)
}

func TestTeKey(t *testing.T) {
	t.Run("TextEditKeys", func(t *testing.T) {
		te := NewTextEdit("abc", false)
		// Left moves, Shift+Left extends
		TeKey(te, nil, "", "Left", 0)
		require.Equal(t, 2, te.Caret)
		TeKey(te, nil, "", "Left", Shift)
		require.Equal(t, 1, te.Caret)
		require.Equal(t, 2, te.Anchor)
		// a selection + Left collapses to its start
		TeKey(te, nil, "", "Left", 0)
		require.Equal(t, 1, te.Caret)
		require.Equal(t, -1, te.Anchor)

		// BackSpace deletes before the caret
		TeKey(te, nil, "", "BackSpace", 0)
		require.Equal(t, "bc", te.Text)
		// Delete deletes at it
		TeKey(te, nil, "", "Delete", 0)
		require.Equal(t, "c", te.Text)

		require.Equal(t, TEConfirm, TeKey(te, nil, "", "Return", 0))
		require.Equal(t, TECancel, TeKey(te, nil, "", "Escape", 0))
		require.Equal(t, TEPrev, TeKey(te, nil, "", "Tab", Shift))
		require.Equal(t, TENext, TeKey(te, nil, "", "Tab", 0))
	})

	t.Run("TextEditClipboardAndUndo", func(t *testing.T) {
		ctx := NewContext(nil)
		te := NewTextEdit("copy me", false)
		TeKey(te, ctx, "", "a", Ctrl)
		TeKey(te, ctx, "", "c", Ctrl)
		require.Equal(t, "copy me", ctx.ClipboardGet())

		// paste at the end
		te.moveTo(te.Len, false)
		TeKey(te, ctx, "", "v", Ctrl)
		require.Equal(t, "copy mecopy me", te.Text)

		// cut
		TeKey(te, ctx, "", "a", Ctrl)
		TeKey(te, ctx, "", "x", Ctrl)
		require.Equal(t, "", te.Text)
		require.Equal(t, "copy mecopy me", ctx.ClipboardGet())

		// the edit's own undo stack: Ctrl+Z restores the cut text
		te2 := NewTextEdit("abc", false)
		TeKey(te2, ctx, "d", "d", 0)
		require.Equal(t, "abcd", te2.Text)
		TeKey(te2, ctx, "", "z", Ctrl)
		require.Equal(t, "abc", te2.Text)
		TeKey(te2, ctx, "", "y", Ctrl)
		require.Equal(t, "abcd", te2.Text)
	})

	t.Run("TextEditWordStepAndHomeEnd", func(t *testing.T) {
		te := NewTextEdit("one two three", false)
		TeKey(te, nil, "", "Home", 0)
		require.Equal(t, 0, te.Caret)
		TeKey(te, nil, "", "Right", Ctrl) // next word boundary
		require.Greater(t, te.Caret, 0)
		require.Less(t, te.Caret, te.Len)
		TeKey(te, nil, "", "End", 0)
		require.Equal(t, te.Len, te.Caret)
	})
}

func TestMaskText(t *testing.T) {
	require.Equal(t, "•••", MaskText("abc", 3, "•"))
	require.Equal(t, "••", MaskText("aé", 3, "•")) // one mask per rune, not byte
}

func TestContext_ClipboardGet(t *testing.T) {
	globalClipboardMu.Lock()
	prev := globalClipboard
	globalClipboardMu.Unlock()
	defer func() {
		globalClipboardMu.Lock()
		globalClipboard = prev
		globalClipboardMu.Unlock()
	}()

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			ctx := NewContext(newTestStack())
			defer ctx.Free()

			for range 100 {
				ctx.ClipboardSet("shared")
				_ = ctx.ClipboardGet()
			}
		})
	}
	wg.Wait()
}

func TestRenderer_TeDraw(t *testing.T) {
	r := drawRig(80, 24)
	te := NewTextEdit("", false)
	rect := R(0, 0, 80, 24)
	testRD.TeDraw(te, &rect, ActiveTheme().Text)
	cur := RGBA(ActiveTheme().Cursor)
	x := rect.Xmin + Pad()
	px := pixel(r, x, rect.Ymin+rect.H()/2)
	require.InDelta(t, cur[2], float64(px&0xFF)/255, 0.02, "the caret paints the cursor color")
}

func TestContext_ClipboardSet(t *testing.T) {
	ctx := NewContext(nil)
	ctx.ClipboardSet("")
	te := NewTextEdit("abc", true) // all selected
	TeKey(te, ctx, "", "v", Ctrl)
	require.Equal(t, "", te.Text)
}
