// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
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

func TestImeTextareaComposition(t *testing.T) {
	ctx, n, r := imeRig(t, "hello")
	ctx.FocusNode(n)
	require.Same(t, &n.Base, ctx.Focus)
	TextareaSetCaret(n, 5)

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeCompositionStart, nil))
	require.True(t, ctx.ImeComposing())
	require.Equal(t, 1, ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{
		Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6,
	}))
	require.Equal(t, "かな", n.ime.Text)

	ctx.Render(r, 300, 200, true)
	require.True(t, n.ime.CandValid)
	require.True(t, n.ime.CaretValid)
	require.GreaterOrEqual(t, n.ime.CaretX, n.X)
	require.Equal(t, taLineH(n), n.ime.CaretH)

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{
		Result: "世界", CursorPos: -1, SelStart: -1, SelEnd: -1,
	}))
	require.Equal(t, "hello世界", TextareaText(n))

	require.Equal(t, 1, ctx.ImeEvent(kit.ImeCompositionEnd, nil))
	require.False(t, ctx.ImeComposing())
	require.Empty(t, n.ime.Text)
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
	n.anchor = 1 // selects "bc"
	require.True(t, ctx.ImeDeleteSurrounding(2, 1))
	require.Equal(t, "aef", TextareaText(n))
	require.Equal(t, 1, TextareaCaret(n))
	require.Equal(t, -1, n.anchor)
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
