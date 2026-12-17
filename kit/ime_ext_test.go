// Tests for the IME: composition start/update/end, commit, swallow and
// state, for text fields and text areas.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func imeRig(t *testing.T, mk func() *kit.Node, text string) (*kit.Context, *kit.Node, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	kit.SharedFrame(r)
	kit.SharedRD().ClipReset(300, 200)
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n := mk()
	n.Text = text
	root.Add(n)
	ctx.Configure(300, 200)
	t.Cleanup(n.Free)

	return ctx, n, r
}

func requireInitialImeState(t *testing.T, ctx *kit.Context, n *kit.Node) {
	t.Helper()
	st, changed := ctx.ImeState()
	require.True(t, changed)
	require.Equal(t, 1, st.Enabled)
	require.Equal(t, 1, st.Restart)
	require.Equal(t, n.X, st.X)
	require.Equal(t, n.Y+n.H+1, st.Y)
	st, changed = ctx.ImeState()
	require.False(t, changed, "nothing changed")
	require.Equal(t, 0, st.Restart)
}

func TestImeTextFieldComposition(t *testing.T) {
	ctx, n, r := imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "abc")
	ctx.FocusNode(n)
	require.Equal(t, n, ctx.Focus)
	te := n.Edit
	require.NotNil(t, te)
	te.Anchor = -1 // no selection: the composition inserts at the caret
	te.Caret = te.Len

	requireInitialImeState(t, ctx, n)

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeCompositionStart, nil))
	require.True(t, ctx.ImeComposing())
	require.Empty(t, te.Ime.Text)

	comp := &kit.ImeEvent{Composite: "にほ", CursorPos: 6, SelStart: 0, SelEnd: 6}
	require.Equal(t, 1, ctx.ImeEvent(kit.ImeComposition, comp))
	require.Equal(t, "にほ", te.Ime.Text)
	require.Equal(t, 6, te.Ime.Cursor)
	require.Equal(t, 0, te.Ime.SelStart)
	require.Equal(t, 6, te.Ime.SelEnd)

	// the draw records the composition width and the candidate window
	ctx.Render(r, 300, 200, true)
	require.True(t, te.Ime.CandValid)
	require.True(t, te.Ime.CaretValid)
	st, changed := ctx.ImeState()
	require.True(t, changed)
	require.Greater(t, st.X, n.X)
	require.Greater(t, st.CaretX, n.X)
	require.Positive(t, st.CaretW)
	require.Positive(t, st.CaretH)

	// typed text and Escape belong to the IME
	require.Equal(t, 1, ctx.Key("x", "", 0))
	require.Equal(t, "abc", te.Text)
	require.Equal(t, 1, ctx.Key("", "Escape", 0))
	require.NotNil(t, ctx.Focus)

	// a committed result goes in through the node's key path
	require.Equal(t, 1, ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{
		Result: "日本", CursorPos: -1, SelStart: -1, SelEnd: -1,
	}))
	require.Equal(t, "abc日本", te.Text)
	require.True(t, ctx.ImeComposing(), "the composition resumes for the rest")

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeCompositionEnd, nil))
	require.False(t, ctx.ImeComposing())
	require.Empty(t, te.Ime.Text)
}

func TestImeStateReportsCaretRectChanges(t *testing.T) {
	ctx, n, _ := imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "abc")
	ctx.FocusNode(n)
	te := n.Edit
	st, changed := ctx.ImeState()
	require.True(t, changed)

	te.Ime.CaretValid = true
	te.Ime.CaretX = st.CaretX + 7
	te.Ime.CaretY = st.CaretY
	te.Ime.CaretW = st.CaretW
	te.Ime.CaretH = st.CaretH
	_, changed = ctx.ImeState()
	require.True(t, changed, "a caret rectangle move is a change")
	_, changed = ctx.ImeState()
	require.False(t, changed, "the new rectangle is now current")
}

func TestImeStartReplacesSelection(t *testing.T) {
	ctx, n, _ := imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "abc")
	ctx.FocusNode(n)
	n.Edit.Anchor, n.Edit.Caret = 0, 3
	require.Equal(t, 1, ctx.ImeEvent(kit.ImeCompositionStart, nil))
	require.Equal(t, "", n.Edit.Text)
}

func TestImeCommitOnEndEdit(t *testing.T) {
	ctx, n, _ := imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "abc")
	ctx.FocusNode(n)
	n.Edit.Anchor = -1
	n.Edit.Caret = 3
	ctx.ImeEvent(kit.ImeCompositionStart, nil)
	ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
	ctx.FocusNode(nil) // end edit: the composite is inserted
	require.Nil(t, ctx.Focus)
	require.Nil(t, n.Edit)
	require.Equal(t, "abcあ", n.Text)
}

func TestImeRejectsNumberAndMasked(t *testing.T) {
	ctx, n, _ := imeRig(t, func() *kit.Node { return number.NewNumber().BaseWidget() }, "1")
	kit.BeginEdit(n, "1", true)
	require.Equal(t, 0, ctx.ImeEvent(kit.ImeCompositionStart, nil))
	st, changed := ctx.ImeState()
	require.False(t, changed)
	require.Equal(t, 0, st.Enabled)

	ctx, n, _ = imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "secret")
	kit.SetPropStr(n, "mask", "*")
	ctx.FocusNode(n)
	require.NotNil(t, n.Edit)
	require.Equal(t, 0, ctx.ImeEvent(kit.ImeCompositionStart, nil))
	require.False(t, ctx.ImeComposing())
}

func TestImeDeleteSurroundingTextField(t *testing.T) {
	ctx, n, _ := imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "abcdef")
	ctx.FocusNode(n)
	n.Edit.Anchor = -1
	n.Edit.Caret = 4
	require.True(t, ctx.ImeTextFocus())
	require.True(t, ctx.ImeDeleteSurrounding(2, 1))
	require.Equal(t, "abf", n.Edit.Text, "two bytes before, one after")
	require.Equal(t, 2, n.Edit.Caret)

	// the window is clamped to rune starts: no half rune is deleted
	ctx, n, _ = imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "aあい")
	ctx.FocusNode(n)
	n.Edit.Anchor = -1
	n.Edit.Caret = len(n.Edit.Text)
	require.True(t, ctx.ImeDeleteSurrounding(4, 0))
	require.Equal(t, "aあ", n.Edit.Text, "4 bytes cut one rune, not one and a half")

	require.False(t, ctx.ImeDeleteSurrounding(0, 0))
}

func TestImeDeleteSurroundingIgnoresSelection(t *testing.T) {
	ctx, n, _ := imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "abcdef")
	ctx.FocusNode(n)
	n.Edit.Caret = 3
	n.Edit.Anchor = 1 // selects "bc"; the range must still be the two before/one after
	require.True(t, ctx.ImeDeleteSurrounding(2, 1))
	require.Equal(t, "aef", n.Edit.Text)
	require.Equal(t, 1, n.Edit.Caret)
	require.Equal(t, -1, n.Edit.Anchor)
}

func TestImeTextFocusExcludesNumbersAndMasks(t *testing.T) {
	ctx, n, _ := imeRig(t, func() *kit.Node { return number.NewNumber().BaseWidget() }, "1")
	kit.BeginEdit(n, "1", true)
	require.False(t, ctx.ImeTextFocus())
}

func TestImeRestartOnAnotherField(t *testing.T) {
	ctx, a, _ := imeRig(t, func() *kit.Node { return text.NewText().BaseWidget() }, "a")
	b := text.NewText().BaseWidget()
	b.Text = "b"
	ctx.Root.Add(b)
	ctx.Configure(300, 200)

	ctx.FocusNode(a)
	st, changed := ctx.ImeState()
	require.True(t, changed)
	require.Equal(t, 1, st.Restart)
	ctx.FocusNode(b)
	st, changed = ctx.ImeState()
	require.True(t, changed)
	require.Equal(t, 1, st.Restart)
}
