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

func TestTextareaDeleteSurrounding(t *testing.T) {
	t.Run("ImeTextareaDeleteSurrounding", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "abcdef")
		ctx.FocusNode(n)
		TextareaSetCaret(n, 4)
		require.True(t, ctx.ImeDeleteSurrounding(2, 1))
		require.Equal(t, "abf", TextareaText(n))
		require.Equal(t, 2, TextareaCaret(n))
	})

	t.Run("ImeTextareaDeleteSurroundingIgnoresSelection", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "abcdef")
		ctx.FocusNode(n)
		TextareaSetCaret(n, 3)
		n.anchor = 1 // selects "bc"
		require.True(t, ctx.ImeDeleteSurrounding(2, 1))
		require.Equal(t, "aef", TextareaText(n))
		require.Equal(t, 1, TextareaCaret(n))
		require.Equal(t, -1, n.anchor)
	})
}

func TestTextareaSetCaret(t *testing.T) {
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

func TestTextareaSetSpans(t *testing.T) {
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

func TestTextareaCaret(t *testing.T) {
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
