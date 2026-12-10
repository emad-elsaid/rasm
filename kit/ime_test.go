// Tests for the IME: composition start/update/end, commit, swallow and
// state, for text fields and text areas.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func imeRig(t *testing.T, typ, text string) (*Context, *Node, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	root := NewNode("column")
	ctx := NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n := NewNode(typ)
	if typ == "textarea" {
		TextareaSetText(n, text)
	} else {
		n.Text = text
	}
	root.Add(n)
	ctx.Configure(300, 200)
	t.Cleanup(n.Free)
	return ctx, n, r
}

func TestImeTextFieldComposition(t *testing.T) {
	ctx, n, r := imeRig(t, "text", "abc")
	ctx.FocusNode(n)
	require.Equal(t, n, ctx.Focus)
	te := n.Edit
	require.NotNil(t, te)
	te.Anchor = -1 // no selection: the composition inserts at the caret
	te.Caret = te.Len

	var st ImeState
	require.Equal(t, 1, ctx.ImeState(&st))
	require.Equal(t, 1, st.Enabled)
	require.Equal(t, 1, st.Restart)
	require.Equal(t, n.X, st.X)
	require.Equal(t, n.Y+n.H+1, st.Y)
	require.Equal(t, 0, ctx.ImeState(&st), "nothing changed")
	require.Equal(t, 0, st.Restart)

	require.Equal(t, 1, ctx.ImeEvent(ImeCompositionStart, nil))
	require.True(t, ctx.ImeComposing())
	require.Empty(t, te.Ime.Text)

	comp := &ImeEvent{Composite: "にほ", CursorPos: 6, SelStart: 0, SelEnd: 6}
	require.Equal(t, 1, ctx.ImeEvent(ImeComposition, comp))
	require.Equal(t, "にほ", te.Ime.Text)
	require.Equal(t, 6, te.Ime.Cursor)
	require.Equal(t, 0, te.Ime.SelStart)
	require.Equal(t, 6, te.Ime.SelEnd)

	// the draw records the composition width and the candidate window
	ctx.Render(r, 300, 200, true)
	require.True(t, te.Ime.CandValid)
	require.Equal(t, 1, ctx.ImeState(&st))
	require.Greater(t, st.X, n.X)

	// typed text and Escape belong to the IME
	require.Equal(t, 1, ctx.Key("x", "", 0))
	require.Equal(t, "abc", te.Text)
	require.Equal(t, 1, ctx.Key("", "Escape", 0))
	require.NotNil(t, ctx.Focus)

	// a committed result goes in through the node's key path
	require.Equal(t, 1, ctx.ImeEvent(ImeComposition, &ImeEvent{
		Result: "日本", CursorPos: -1, SelStart: -1, SelEnd: -1,
	}))
	require.Equal(t, "abc日本", te.Text)
	require.True(t, ctx.ImeComposing(), "the composition resumes for the rest")

	require.Equal(t, 1, ctx.ImeEvent(ImeCompositionEnd, nil))
	require.False(t, ctx.ImeComposing())
	require.Empty(t, te.Ime.Text)
}

func TestImeStartReplacesSelection(t *testing.T) {
	ctx, n, _ := imeRig(t, "text", "abc")
	ctx.FocusNode(n)
	n.Edit.Anchor, n.Edit.Caret = 0, 3
	require.Equal(t, 1, ctx.ImeEvent(ImeCompositionStart, nil))
	require.Equal(t, "", n.Edit.Text)
}

func TestImeCommitOnEndEdit(t *testing.T) {
	ctx, n, _ := imeRig(t, "text", "abc")
	ctx.FocusNode(n)
	n.Edit.Anchor = -1
	n.Edit.Caret = 3
	ctx.ImeEvent(ImeCompositionStart, nil)
	ctx.ImeEvent(ImeComposition, &ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
	ctx.FocusNode(nil) // end edit: the composite is inserted
	require.Nil(t, ctx.Focus)
	require.Nil(t, n.Edit)
	require.Equal(t, "abcあ", n.Text)
}

func TestImeRejectsNumberAndMasked(t *testing.T) {
	ctx, n, _ := imeRig(t, "number", "1")
	BeginEdit(n, "1", true)
	require.Equal(t, 0, ctx.ImeEvent(ImeCompositionStart, nil))
	var st ImeState
	require.Equal(t, 0, ctx.ImeState(&st))
	require.Equal(t, 0, st.Enabled)

	ctx, n, _ = imeRig(t, "text", "secret")
	SetPropStr(n, "mask", "*")
	ctx.FocusNode(n)
	require.NotNil(t, n.Edit)
	require.Equal(t, 0, ctx.ImeEvent(ImeCompositionStart, nil))
	require.False(t, ctx.ImeComposing())
}

func TestImeTextareaComposition(t *testing.T) {
	ctx, n, r := imeRig(t, "textarea", "hello")
	ctx.FocusNode(n)
	require.Equal(t, n, ctx.Focus)
	TextareaSetCaret(n, 5)
	tData := taData(n)
	require.NotNil(t, tData)

	require.Equal(t, 1, ctx.ImeEvent(ImeCompositionStart, nil))
	require.True(t, ctx.ImeComposing())
	require.Equal(t, 1, ctx.ImeEvent(ImeComposition, &ImeEvent{
		Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6,
	}))
	require.Equal(t, "かな", tData.ime.Text)

	ctx.Render(r, 300, 200, true)
	require.True(t, tData.ime.CandValid)

	require.Equal(t, 1, ctx.ImeEvent(ImeComposition, &ImeEvent{
		Result: "世界", CursorPos: -1, SelStart: -1, SelEnd: -1,
	}))
	require.Equal(t, "hello世界", TextareaText(n))

	require.Equal(t, 1, ctx.ImeEvent(ImeCompositionEnd, nil))
	require.False(t, ctx.ImeComposing())
	require.Empty(t, tData.ime.Text)
}

func TestImeTextareaCommitOnEndEdit(t *testing.T) {
	ctx, n, _ := imeRig(t, "textarea", "hi")
	ctx.FocusNode(n)
	TextareaSetCaret(n, 2)
	ctx.ImeEvent(ImeCompositionStart, nil)
	ctx.ImeEvent(ImeComposition, &ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
	ctx.FocusNode(nil)
	require.Nil(t, ctx.Focus)
	require.Equal(t, "hiあ", TextareaText(n))
}

func TestImeRestartOnAnotherField(t *testing.T) {
	ctx, a, _ := imeRig(t, "text", "a")
	b := NewNode("text")
	b.Text = "b"
	ctx.Root.Add(b)
	ctx.Configure(300, 200)

	ctx.FocusNode(a)
	var st ImeState
	require.Equal(t, 1, ctx.ImeState(&st))
	require.Equal(t, 1, st.Restart)
	ctx.FocusNode(b)
	require.Equal(t, 1, ctx.ImeState(&st))
	require.Equal(t, 1, st.Restart)
}
