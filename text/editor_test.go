// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the text edit core.

package text_test

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
	"github.com/stretchr/testify/require"
)

type widthOnly struct {
	text.Metrics
}

func (widthOnly) TextLayout(string, bool) *text.Run {
	return nil
}

func TestEditor_IndexAt(t *testing.T) {
	ed := text.NewEditor("e\u0301👩🏽‍💻a", false)
	rd := rasm.NewContext(nil).RD

	ed.Mask = '•'

	for i, pos := range []int{0, len("e\u0301"), len("e\u0301👩🏽‍💻"), len(ed.Text)} {
		x := rd.TextWidth("•••"[:i*len("•")], false)
		require.Equal(t, pos, ed.IndexAt(widthOnly{rd}, x))
		require.Equal(t, pos, ed.IndexAt(rd, x))
	}
}

func TestEditor_Reset(t *testing.T) {
	for _, value := range []string{"é", "e\u0301"} {
		t.Run(value, func(t *testing.T) {
			te := text.NewEditor("a", false)
			te.Reset(value)
			te.Key(nil, nil, "x", "", 0)
			require.Equal(t, "x"+value, te.Text)
			te.Key(nil, nil, "", "z", input.Ctrl)
			require.Equal(t, value, te.Text)
			require.Zero(t, te.Caret)
		})
	}
}

func TestEditor_Selection(t *testing.T) {
	te := text.NewEditor("hello", false)
	require.Equal(t, 5, te.Caret)
	require.Equal(t, text.Changed, te.Key(nil, nil, "!", "exclam", 0))
	require.Equal(t, "hello!", te.Text)

	// Ctrl+A then typing replaces the selection
	require.Equal(t, text.Changed, te.Key(nil, nil, "", "a", input.Ctrl))
	require.True(t, te.DeleteSelection())
	require.Empty(t, te.Text)
	te.Key(nil, nil, "new", "", 0)
	require.Equal(t, "new", te.Text)
}

func TestEditor_Key(t *testing.T) {
	t.Run("VisualArabic", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		te := text.NewEditor("سلام", false)
		te.Key(&ctx.Clipboard, ctx.RD, "", "Right", 0)
		require.Equal(t, len("سلا"), te.Caret)
		te.Key(&ctx.Clipboard, ctx.RD, "", "Left", input.Shift)
		te.Key(&ctx.Clipboard, ctx.RD, "", "c", input.Ctrl)
		require.Equal(t, "م", ctx.Clipboard.Get())
	})

	t.Run("DeleteGrapheme", func(t *testing.T) {
		for _, s := range []string{"👍🏽", "🇪🇬", "👩🏽‍💻", "1️⃣", "سَ"} {
			te := text.NewEditor("a"+s, false)
			te.Key(nil, nil, "", "BackSpace", 0)
			require.Equal(t, "a", te.Text)

			te = text.NewEditor(s+"b", false)
			te.Key(nil, nil, "", "Home", 0)
			te.Key(nil, nil, "", "Delete", 0)
			require.Equal(t, "b", te.Text)
		}
	})

	t.Run("TextEditKeys", func(t *testing.T) {
		te := text.NewEditor("abc", false)
		// Left moves, Shift+Left extends
		te.Key(nil, nil, "", "Left", 0)
		require.Equal(t, 2, te.Caret)
		te.Key(nil, nil, "", "Left", input.Shift)
		require.Equal(t, 1, te.Caret)
		require.Equal(t, 2, te.Anchor)
		// a selection + Left collapses to its start
		te.Key(nil, nil, "", "Left", 0)
		require.Equal(t, 1, te.Caret)
		require.Equal(t, -1, te.Anchor)

		// BackSpace deletes before the caret
		te.Key(nil, nil, "", "BackSpace", 0)
		require.Equal(t, "bc", te.Text)
		// Delete deletes at it
		te.Key(nil, nil, "", "Delete", 0)
		require.Equal(t, "c", te.Text)

		require.Equal(t, text.Confirm, te.Key(nil, nil, "", "Return", 0))
		require.Equal(t, text.Cancel, te.Key(nil, nil, "", "Escape", 0))
		require.Equal(t, text.Prev, te.Key(nil, nil, "", "Tab", input.Shift))
		require.Equal(t, text.Next, te.Key(nil, nil, "", "Tab", 0))
	})

	t.Run("TextEditClipboardAndUndo", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		te := text.NewEditor("copy me", false)
		te.Key(&ctx.Clipboard, ctx.RD, "", "a", input.Ctrl)
		te.Key(&ctx.Clipboard, ctx.RD, "", "c", input.Ctrl)
		require.Equal(t, "copy me", ctx.Clipboard.Get())

		// paste at the end
		te.Key(nil, nil, "", "End", 0)
		te.Key(&ctx.Clipboard, ctx.RD, "", "v", input.Ctrl)
		require.Equal(t, "copy mecopy me", te.Text)

		// cut
		te.Key(&ctx.Clipboard, ctx.RD, "", "a", input.Ctrl)
		te.Key(&ctx.Clipboard, ctx.RD, "", "x", input.Ctrl)
		require.Empty(t, te.Text)
		require.Equal(t, "copy mecopy me", ctx.Clipboard.Get())

		// the edit's own undo stack: Ctrl+Z restores the cut text
		te2 := text.NewEditor("abc", false)
		te2.Key(&ctx.Clipboard, ctx.RD, "d", "d", 0)
		require.Equal(t, "abcd", te2.Text)
		te2.Key(&ctx.Clipboard, ctx.RD, "", "z", input.Ctrl)
		require.Equal(t, "abc", te2.Text)
		te2.Key(&ctx.Clipboard, ctx.RD, "", "y", input.Ctrl)
		require.Equal(t, "abcd", te2.Text)
	})

	t.Run("TextEditWordStepAndHomeEnd", func(t *testing.T) {
		te := text.NewEditor("one two three", false)
		te.Key(nil, nil, "", "Home", 0)
		require.Equal(t, 0, te.Caret)
		te.Key(nil, nil, "", "Right", input.Ctrl) // next word boundary
		require.Positive(t, te.Caret)
		require.Less(t, te.Caret, len(te.Text))
		te.Key(nil, nil, "", "End", 0)
		require.Equal(t, len(te.Text), te.Caret)
	})
}

func ExampleEditor_SelectWord() {
	edit := text.NewEditor("one two", false)
	edit.SelectWord(5)
	fmt.Println(edit.Text[edit.Anchor:edit.Caret])

	// Output: two
}
