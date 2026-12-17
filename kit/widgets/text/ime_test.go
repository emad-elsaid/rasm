// Tests for the text area's IME: composition, candidate placement and
// the commit when the edit ends.
// SPDX-License-Identifier: GPL-3.0-or-later
package text

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func imeRig(t *testing.T, text string) (*kit.Context, *kit.Node, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	testRD.BeginFrame(r, 300, 200)
	testRD.ClipReset(300, 200)
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n := NewTextarea().BaseWidget()
	TextareaSetText(n, text)
	root.Add(n)
	ctx.Configure(300, 200)
	t.Cleanup(n.Free)

	return ctx, n, r
}

func TestImeTextareaComposition(t *testing.T) {
	ctx, n, r := imeRig(t, "hello")
	ctx.FocusNode(n)
	require.Equal(t, n, ctx.Focus)
	TextareaSetCaret(n, 5)
	tData := taData(n)
	require.NotNil(t, tData)

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeCompositionStart, nil))
	require.True(t, ctx.ImeComposing())
	require.Equal(t, 1, ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{
		Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6,
	}))
	require.Equal(t, "かな", tData.ime.Text)

	ctx.Render(r, 300, 200, true)
	require.True(t, tData.ime.CandValid)
	require.True(t, tData.ime.CaretValid)
	require.GreaterOrEqual(t, tData.ime.CaretX, n.X)
	require.Equal(t, taLineH(n), tData.ime.CaretH)

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{
		Result: "世界", CursorPos: -1, SelStart: -1, SelEnd: -1,
	}))
	require.Equal(t, "hello世界", TextareaText(n))

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeCompositionEnd, nil))
	require.False(t, ctx.ImeComposing())
	require.Empty(t, tData.ime.Text)
}

func TestImeTextareaDeleteSurrounding(t *testing.T) {
	ctx, n, _ := imeRig(t, "abcdef")
	ctx.FocusNode(n)
	TextareaSetCaret(n, 4)
	require.True(t, ctx.ImeDeleteSurrounding(2, 1))
	require.Equal(t, "abf", TextareaText(n))
	require.Equal(t, 2, TextareaCaret(n))
}

func TestImeTextareaDeleteSurroundingIgnoresSelection(t *testing.T) {
	ctx, n, _ := imeRig(t, "abcdef")
	ctx.FocusNode(n)
	TextareaSetCaret(n, 3)
	tData := taData(n)
	tData.anchor = 1 // selects "bc"
	require.True(t, ctx.ImeDeleteSurrounding(2, 1))
	require.Equal(t, "aef", TextareaText(n))
	require.Equal(t, 1, TextareaCaret(n))
	require.Equal(t, -1, tData.anchor)
}

func TestImeTextareaCommitOnEndEdit(t *testing.T) {
	ctx, n, _ := imeRig(t, "hi")
	ctx.FocusNode(n)
	TextareaSetCaret(n, 2)
	ctx.ImeEvent(kit.ImeCompositionStart, nil)
	ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
	ctx.FocusNode(nil)
	require.Nil(t, ctx.Focus)
	require.Equal(t, "hiあ", TextareaText(n))
}
