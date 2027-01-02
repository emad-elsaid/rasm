// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"crypto/sha256"
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestTaReflowWords(t *testing.T) {
	w := textareaRig(t, 160, 120)
	defer w.Ctx().Free()

	w.SetHTML(true)
	w.SetTextValue(strings.Repeat("A long paragraph of short and longer words ", 300))

	rd := rasm.RendererOf(w)
	taReindex(rd, w)

	for _, at := range []int{0, 50, 5040, 9080} {
		taInsertRaw(&w.textareaData, at, "a")
		require.True(t, taReflowWords(rd, w))

		lines := append([]int(nil), w.lines...)
		taReindex(rd, w)
		require.Equal(t, lines, w.lines)
	}
}

func TestTextarea_SetRows(t *testing.T) {
	for _, tc := range []struct {
		name  string
		font  float32
		scale float32
	}{
		{"default", 16, 1},
		{"large", 24, 1},
		{"inherited", 16, 1.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			field := rasm.Init(&Textarea{})
			parent := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
			parent.SetFontScale(tc.scale)

			s := coretest.New(parent, 400, 400)

			defer s.Close()

			s.Ctx.SetFontSize(tc.font)

			rd := s.Ctx.RD
			width, height := rasm.Natural(field, rd)
			rasm.Arrange(field, 0, 0, width, height, rd)

			rd = rasm.RendererOf(field)

			require.Equal(t, field.Rows, visibleLines(rd, field))
			require.Equal(t, 5, taIns(rd, field, 0))
			require.Equal(t, 4, taIns(rd, field, 2))
			require.Equal(t, rd.Pad(), taIns(rd, field, 3))
			require.Equal(t, rd.Pad(), taIns(rd, field, 1))
		})
	}

	rd := rasm.NewRenderer()

	ta := textareaRig(t, 240, 200)
	w, h := rasm.Natural(ta, rd)
	require.InDelta(t, 12*rd.LayoutUnit(), w, 0)

	pitch := taLineH(rd)
	require.InDelta(t, 8*pitch+9, h, 0, "eight default lines")

	ta.SetRows(4)

	_, h = rasm.Natural(ta, rd)
	require.InDelta(t, 4*pitch+9, h, 0)
	require.Equal(t, 4, ta.Rows)
}

func TestTextarea_TextValue(t *testing.T) {
	t.Run("Wrapped override survives paragraph edits", func(t *testing.T) {
		n := textareaRig(t, 80, 66)
		defer n.Ctx().Free()

		n.SetHTML(true)
		SetText(n, "first\nA\u202e"+strings.Repeat("abc def ", 10)+"\u202c\n"+strings.Repeat("last\n", 20))

		rd := rasm.RendererOf(n)
		taSync(rd, n)
		require.NotEmpty(t, n.contextual)

		var index int

		for i := range n.contextual {
			index = max(index, i)
		}

		line := n.contextual[index]
		Insert(n, 0, "new\n")
		require.Same(t, line, n.contextual[index+1])
		Delete(n, 0, 4)
		require.Same(t, line, n.contextual[index])

		data, err := text.DefaultFont()
		require.NoError(t, err)
		require.NoError(t, rd.TextResources().AddFont("extra", 0, data))
		taSync(rd, n)
		require.NotNil(t, n.contextual[index])
		require.NotSame(t, line, n.contextual[index])
	})

	t.Run("Reflow after edits", func(t *testing.T) {
		n := textareaRig(t, 70, 66)
		n.SetHTML(true)

		const paragraph = "سلامسلام abc ب\n"

		SetText(n, strings.Repeat(paragraph, 12))

		ctx := n.Ctx()
		ctx.FocusNode(n)

		for _, edit := range []struct {
			first, last int
			text        string
		}{
			{0, 0, "new\n"},
			{3, 4, ""},
			{3, 3 + len(paragraph), "abc\n\n"},
			{6, 6, "سلام"},
			{0, 0, strings.Repeat("alpha ", 10)},
			{2, -1, "z\n"},
			{0, 1, paragraph},
			{0, 0, strings.Repeat(paragraph, 5)},
		} {
			end := edit.last
			if end < 0 {
				end = len(n.Text)
			}

			SetSelection(n, edit.first, end)

			if edit.text == "" {
				ctx.Key("", "Delete", 0)
			} else {
				ctx.Key(edit.text, "Paste", 0)
			}

			fresh := textareaRig(t, 70, 66)
			fresh.SetHTML(true)
			SetText(fresh, n.TextValue())
			require.Equal(t, fresh.lines, n.lines)
			require.Equal(t, fresh.directions, n.directions)
			require.Equal(t, fresh.nlines, n.nlines)
			fresh.Ctx().Free()
		}
	})

	t.Run("ContinuousEditing", func(t *testing.T) {
		ta := textareaRig(t, 240, 120)
		ctx := ta.Ctx()

		defer ctx.Free()

		ctx.History.Limit = 64

		ctx.Focus = &ta.Base
		for range 5000 {
			ctx.Key("é", "e", 0)
			ctx.Key("", "BackSpace", 0)
		}

		ctx.Key("x", "x", 0)
		require.Equal(t, "x", ta.TextValue())

		undo, redo := ctx.History.Depth()
		require.Equal(t, ctx.History.Limit, undo)
		require.Zero(t, redo)
		require.True(t, ctx.History.Undo())
		require.True(t, ctx.History.Redo())
		require.Equal(t, "x", ta.TextValue())
	})

	ta := textareaRig(t, 200, 100)
	ta.SetTextValue("one\ntwo")
	require.Equal(t, "one\ntwo", ta.TextValue())

	Insert(ta, 3, "!")
	require.Equal(t, "one!\ntwo", ta.TextValue())
	Delete(ta, 3, 4)
	require.Equal(t, "one\ntwo", ta.TextValue())
}

func TestTextarea_SetTextValue(t *testing.T) {
	for _, tc := range []struct {
		value  string
		offset int
		want   string
	}{
		{"é", 1, "xé"},
		{"😊", 1, "x😊"},
		{"a\u0301", 1, "xa\u0301"},
		{"👩‍💻", 4, "x👩‍💻"},
		{"a\r\nb", 2, "ax\r\nb"},
		{"é\nb", 3, "é\nxb"},
		{"é", 4, "éx"},
	} {
		t.Run(tc.value, func(t *testing.T) {
			var changes []string

			w := rasm.Init(&Textarea{
				Text: strings.Repeat("a", tc.offset),
				OnChange: func(value string) {
					changes = append(changes, value)
				},
			})
			s := coretest.New(w, 200, 100)

			defer s.Close()

			require.True(t, s.Ctx.TakeFocus(w))
			SetCaret(w, tc.offset)
			w.SetTextValue(tc.value)
			s.Key("x", "x", 0)
			require.True(t, utf8.ValidString(w.TextValue()), "%q", w.TextValue())
			require.Equal(t, tc.want, w.TextValue())
			require.Equal(t, []string{tc.want}, changes)

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, tc.value, w.TextValue())
			s.Key("x", "x", 0)
			require.True(t, utf8.ValidString(w.TextValue()))
		})
	}
}

func TestTextarea_SetValueString(t *testing.T) {
	var changes []string

	ta := rasm.Init(&Textarea{
		OnChange: func(value string) {
			changes = append(changes, value)
		},
	})
	ctx := rasm.NewContext(ta)
	ta.SetTextValue("first")
	ta.SetValueString("first")
	require.Empty(t, changes)

	ctx.Bind("ctrl+k", "replace")

	ctx.On = func(e rasm.Event) {
		if _, ok := e.(rasm.CallEvent); ok {
			ta.SetValueString("two\nlines")
		}
	}
	ctx.Key("", "k", input.Ctrl)

	require.Equal(t, "two\nlines", ta.TextValue())
	require.Equal(t, []string{"two\nlines"}, changes)

	undo, _ := ctx.History.Depth()
	require.Equal(t, 1, undo)
	require.True(t, ctx.History.Undo())
	require.Equal(t, "first", ta.TextValue())
}

func TestTextarea_SetGrow(t *testing.T) {
	t.Run("Column resize", func(t *testing.T) {
		ta := rasm.Init(&Textarea{Text: strings.Repeat("word ", 30)})
		ta.SetGrow(true)

		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{ta}}))
		defer ctx.Free()

		ctx.Configure(240, 600)

		wide := ta.H

		ctx.Configure(100, 600)
		require.Greater(t, ta.H, wide)
		ctx.Configure(240, 600)
		require.Equal(t, wide, ta.H)
	})

	t.Run("EditAfterLayout", func(t *testing.T) {
		ta := textareaRig(t, 200, 100)
		ta.SetGrow(true)
		ta.Ctx().Layout()

		rd := rasm.RendererOf(ta)
		_, initial := rasm.Natural(ta, rd)
		Insert(ta, 0, "one\ntwo")

		_, taller := rasm.Natural(ta, rd)
		require.Greater(t, taller, initial)
		require.True(t, ta.Ctx().LayoutDirty)
		SetText(ta, "one")

		_, restored := rasm.Natural(ta, rd)
		require.InDelta(t, initial, restored, 0.001)
	})

	ta := textareaRig(t, 100, 100)
	ta.SetGrow(true)
	SetText(ta, strings.Repeat("word ", 30))

	ctx := ta.Ctx()
	ctx.Layout()

	require.Greater(t, ta.nlines, 1)
	require.False(t, taLineHardEnd(&ta.textareaData, 0), "a wrapped line continues the one before")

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

func TestTextarea_Layout(t *testing.T) {
	t.Run("a growing field measures the proposed scale before placement", func(t *testing.T) {
		field := rasm.Init(&Textarea{Text: "first\nsecond"})
		field.SetGrow(true)
		field.SetCSSPadding(2, 0, 3, 0)

		rd := rasm.NewRenderer()
		rasm.Arrange(field, 0, 0, 300, 100, rd)

		rd.TextScale = 2
		rd.ViewScale = 1.5

		_, h := rasm.NaturalAtWidth(field, rd, 300)
		require.InDelta(t, 2*taLineH(rd)+14+3+5, h, 0)
	})

	ta := textareaRig(t, 200, 100)
	ta.SetGrow(true)
	SetText(ta, strings.Repeat("word ", 12))

	rd := rasm.RendererOf(ta)
	for px := 45; px < 120; px++ {
		rasm.Arrange(ta, 0.375, 0, float32(px)+0.25, 500, rd)
		require.Equal(t, px+1, ta.W)

		_, h := rasm.Natural(ta, rd)
		require.InDelta(t, ta.nlines*taLineH(rd)+taIns(rd, ta, 0)+taIns(rd, ta, 2), h, 0, "width %d", px)
	}
}

func TestTextarea_SetMaxHeight(t *testing.T) {
	ta := textareaRig(t, 200, 100)
	ta.SetGrow(true)
	SetText(ta, strings.Repeat("word ", 30))

	rd := rasm.RendererOf(ta)
	_, wide := rasm.Natural(ta, rd)

	rasm.Arrange(ta, 0, 0, 70, 100, rd)

	_, resized := rasm.Natural(ta, rd)
	require.Greater(t, resized, wide)
	rasm.Arrange(ta, 0, 0, 200, 100, rd)
	ta.SetMeasureWidth(70)

	_, narrow := rasm.Natural(ta, rd)
	require.Greater(t, narrow, wide)

	ta.SetMaxHeight(48.5)

	_, limited := rasm.Natural(ta, rd)
	require.InDelta(t, 48.5*rd.Scale(), limited, 0.001)

	ta.SetMaxHeight(0)

	_, restored := rasm.Natural(ta, rd)
	require.InDelta(t, narrow, restored, 0.001)
}

func TestTextarea_Ime(t *testing.T) {
	t.Run("commit after replacement", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "a")
		ctx.FocusNode(n)
		SetCaret(n, 1)
		ctx.IME.Event(rasm.ImeCompositionStart, nil)
		n.SetTextValue("é")
		ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "字"})
		require.Equal(t, "字é", n.TextValue())
	})

	t.Run("ImeTextareaComposition", func(t *testing.T) {
		ctx, n, r := imeRig(t, "hello")
		ctx.FocusNode(n)
		require.Same(t, &n.Base, ctx.Focus)
		SetCaret(n, 5)

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeCompositionStart, nil))
		require.True(t, ctx.IME.Composing())
		require.Equal(t, 1, ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{
			Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6,
		}))
		require.Equal(t, "かな", n.ime.Text)

		_, drawErr := ctx.Render(r, 300, 200, true)
		require.NoError(t, drawErr)
		require.True(t, n.ime.CandValid)
		require.True(t, n.ime.CaretValid)
		require.GreaterOrEqual(t, n.ime.CaretX, n.X)
		require.Equal(t, taLineH(ctx.RD), n.ime.CaretH)

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{
			Result: "世界", CursorPos: -1, SelStart: -1, SelEnd: -1,
		}))
		require.Equal(t, "hello世界", n.TextValue())

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeCompositionEnd, nil))
		require.False(t, ctx.IME.Composing())
		require.Empty(t, n.ime.Text)
	})

	t.Run("ImeTextareaCommitOnEndEdit", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "hi")
		ctx.FocusNode(n)
		SetCaret(n, 2)
		ctx.IME.Event(rasm.ImeCompositionStart, nil)
		ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
		ctx.FocusNode(nil)
		require.Nil(t, ctx.Focus)
		require.Equal(t, "hiあ", n.TextValue())
	})
}

func TestTextarea_DeleteSurrounding(t *testing.T) {
	t.Run("caret inside a grapheme", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "ae\u0301b")
		ctx.FocusNode(n)
		SetCaret(n, 2)
		require.Equal(t, 1, Caret(n))
		require.False(t, ctx.IME.DeleteSurrounding(0, 2))
		require.Equal(t, "ae\u0301b", n.TextValue())
		require.True(t, ctx.IME.DeleteSurrounding(0, 3))
		require.Equal(t, "ab", n.TextValue())
	})

	for _, cluster := range []string{"e\u0301", "🇯🇵", "👩‍💻"} {
		t.Run(cluster, func(t *testing.T) {
			value := "a" + cluster + "b"
			ctx, n, _ := imeRig(t, value)
			ctx.FocusNode(n)
			SetCaret(n, 1+len(cluster))
			require.False(t, ctx.IME.DeleteSurrounding(len(cluster)-1, 0))
			require.Equal(t, value, n.TextValue())
			require.True(t, ctx.IME.DeleteSurrounding(len(cluster), 0))
			require.Equal(t, "ab", n.TextValue())

			require.True(t, ctx.History.Undo())
			require.Equal(t, value, n.TextValue())

			SetCaret(n, 1)
			require.True(t, ctx.IME.DeleteSurrounding(0, len(cluster)))
			require.Equal(t, "ab", n.TextValue())
		})
	}

	t.Run("unfocused selection", func(t *testing.T) {
		_, n, _ := imeRig(t, "abc")
		SetCaret(n, 2)

		n.anchor = 0

		require.False(t, n.DeleteSurrounding(1, 0))
		require.Equal(t, 0, n.anchor)
		require.Equal(t, "abc", n.TextValue())
	})

	t.Run("ImeTextareaDeleteSurrounding", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "abcdef")
		ctx.FocusNode(n)
		SetCaret(n, 4)
		require.True(t, ctx.IME.DeleteSurrounding(2, 1))
		require.Equal(t, "abf", n.TextValue())
		require.Equal(t, 2, Caret(n))
		require.True(t, ctx.History.Undo())
		require.Equal(t, "abcdef", n.TextValue())
	})

	t.Run("ImeTextareaDeleteSurroundingIgnoresSelection", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "abcdef")
		ctx.FocusNode(n)
		SetCaret(n, 3)

		n.anchor = 1 // selects "bc"

		require.True(t, ctx.IME.DeleteSurrounding(2, 1))
		require.Equal(t, "aef", n.TextValue())
		require.Equal(t, 1, Caret(n))
		require.Equal(t, -1, n.anchor)
	})
}

func TestSetCaret(t *testing.T) {
	ta := textareaRig(t, 200, 100)
	ctx := ta.Ctx()

	var b strings.Builder

	for i := range 40 {
		fmt.Fprintf(&b, "line %d\n", i)
	}

	b.WriteString("last")
	SetText(ta, b.String())
	ta.SetRows(4)

	ctx.Layout()

	vis := visibleLines(ctx.RD, ta)
	require.Less(t, vis, 8)
	SetCaret(ta, 0)
	See(ta, 0)
	require.Equal(t, 0, ta.scroll)

	SetCaret(ta, len(ta.TextValue()))
	See(ta, Caret(ta))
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

func TestSetSpans(t *testing.T) {
	t.Run("replacement preserves caller spans and clears old styling", func(t *testing.T) {
		ta := textareaRig(t, 200, 100)
		ta.SetTextValue("abc")

		spans := []TextSpan{{Start: 1, End: 3, HasColor: true}}
		SetSpans(ta, spans)
		Insert(ta, 0, "x")
		require.Equal(t, 1, spans[0].Start)

		ta.SetTextValue("def")
		require.Empty(t, ta.spans)
		SetSpans(ta, spans)

		spans[0].Start = 0
		require.Equal(t, 1, ta.spans[0].Start)
	})

	t.Run("Arabic background follows composition", func(t *testing.T) {
		ta := textareaRig(t, 200, 100)
		SetText(ta, "سلام")
		SetSpans(ta, []TextSpan{{
			Start: 0, End: len("س"), BackgroundColor: color.NRGBA{255, 0, 0, 255}, HasBackgroundColor: true,
		}})

		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetCaret(ta, len("سلام"))

		rd := rasm.RendererOf(ta)

		for _, extra := range []string{"", "ا"} {
			if extra != "" {
				ctx.IME.Event(rasm.ImeCompositionStart, nil)
				ctx.IME.Event(
					rasm.ImeComposition,
					&rasm.ImeEvent{Composite: extra, CursorPos: len(extra), SelStart: -1, SelEnd: -1},
				)
			}

			coretest.Frame(rd, 200, 100)
			ctx.Layout()
			rasm.DrawTree(ta, rd)

			x := ta.X + taIns(rd, ta, 3) + int(rd.TextLayout("سلام"+extra, false).Width()) - 2
			y := ta.Y + taIns(rd, ta, 0) + 1
			require.Equal(t, uint32(0xff0000), coretest.Pixel(rd.R, x, y)&0xffffff, extra)
		}
	})

	rd := rasm.NewRenderer()

	coretest.Frame(rd, 200, 100)

	ta := textareaRig(t, 200, 100)
	SetText(ta, "abc")
	SetSpans(ta, []TextSpan{{Start: 1, End: 2}})
	Insert(ta, 0, "X")

	sp := ta.spans
	require.Equal(t, 2, sp[0].Start, "a span follows text inserted before it")
	require.Equal(t, 3, sp[0].End)
	Delete(ta, 0, 1)

	require.Equal(t, 1, sp[0].Start, "and text deleted before it")
	require.Equal(t, 2, sp[0].End)

	// a background span paints an opaque block behind the text
	SetText(ta, "   ")
	SetSpans(ta, []TextSpan{{
		Start: 0, End: 3, BackgroundColor: color.NRGBA{255, 0, 0, 255}, HasBackgroundColor: true,
	}})

	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()
	rasm.DrawTree(ta, rd)

	sx := ta.X + taIns(rd, ta, 3) + int(rd.TextWidth("  ", false))
	sy := ta.Y + taIns(rd, ta, 0) + taLineH(rd)/2
	require.Equal(t, uint32(0xFF0000), coretest.Pixel(rd.R, sx, sy)&0xFFFFFF)
}

func TestCaret(t *testing.T) {
	t.Run("interior byte offsets", func(t *testing.T) {
		n := rasm.Init(&Textarea{Text: "é👩‍💻z"})
		SetSelection(n, len("é👩"), 1)

		a, b, ok := Selection(n)
		require.True(t, ok)
		require.Equal(t, 0, a)
		require.Equal(t, len("é"), b)
		require.True(t, n.DeleteSelection())
		require.Equal(t, "👩‍💻z", n.TextValue())

		Insert(n, 2, "é")
		require.Equal(t, "é👩‍💻z", n.TextValue())
		Delete(n, 1, len("é👩"))
		require.Equal(t, "👩‍💻z", n.TextValue())
	})

	t.Run("edit joins graphemes", func(t *testing.T) {
		n := rasm.Init(&Textarea{Text: "a\n\u0301"})
		SetCaret(n, 1)
		Delete(n, 1, 2)
		require.Zero(t, Caret(n))
		n.SetTextValue("\u0301")
		Insert(n, 0, "a")
		require.Zero(t, Caret(n))
	})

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
			SetText(ta, "abcdef")
			SetCaret(ta, c.caret)
			Delete(ta, c.a, c.b)
			require.Equal(t, c.text, ta.TextValue())
			require.Equal(t, c.wantCaret, Caret(ta))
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
			SetText(ta, "abcdef")
			SetCaret(ta, c.caret)
			Insert(ta, c.off, "XY")
			require.Equal(t, c.text, ta.TextValue())
			require.Equal(t, c.wantCaret, Caret(ta))
		})
	}
}

func TestTextarea_CaretRect(t *testing.T) {
	w := rasm.Init(&Textarea{Text: "one\ntwo\n三", Rows: 2})
	s := coretest.New(w, 160, 40)

	defer s.Close()

	s.Ctx.FocusNode(w)
	s.Frame()

	first := w.CaretRect()

	s.Key("", "End", input.Ctrl)

	last := w.CaretRect()
	require.Positive(t, w.scroll)
	require.Equal(t, len("one\ntwo\n三"), w.IndexAt(last.Min.X, last.Min.Y+last.Dy()/2))
	require.Greater(t, last.Min.X, first.Min.X)
	require.Less(t, last.Min.Y, first.Min.Y+2*first.Dy())

	w.ime.Text, w.ime.Cursor = "ab", 1

	composing := w.CaretRect()
	require.Greater(t, composing.Min.X, last.Min.X)
	s.Frame()
	require.Equal(t, composing, rasm.Pixels(w.ime.CaretX, w.ime.CaretY, w.ime.CaretW, w.ime.CaretH))
}

func TestTaDrawLineSpans(t *testing.T) {
	red := color.NRGBA{255, 26, 51, 191}
	blue := color.NRGBA{26, 77, 255, 255}

	for _, tc := range []struct {
		name   string
		mode   text.Mode
		shadow int
		hash   string
	}{
		{"snapped", text.TextSnap, 0, "e65815cea737bddbde3b442552ca89d8242dddbc42e9e64da72bf5cbcadce6c9"},
		{"fractional shadow", 0, 3, "0cb41fdd695f56716ec3fb09d1662c857b3995e57df577b174d979e522a06600"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := textareaRig(t, 123, 32)
			ctx := w.Ctx()

			defer ctx.Free()

			ctx.SetFontSize(15)
			ctx.SetTextMode(tc.mode)
			ctx.SetTextShadow(tc.shadow != 0)
			ctx.SetTextShadowStyle(tc.shadow)
			w.SetTextValue("    pub fn\tAVATAR(value)")
			SetSpans(w, []TextSpan{
				{Start: 4, End: 7, HasColor: true, Color: red},
				{Start: 8, End: 10, HasColor: true, Color: red},
				{Start: 10, End: 11, HasBackgroundColor: true, BackgroundColor: blue},
				{Start: 11, End: 24, HasColor: true, Color: blue},
			})
			ctx.FocusNode(w)
			SetSelection(w, 6, 12)

			r := gpu.NewRaster(123, 32)
			_, err := ctx.Render(r, 123, 32, true)
			require.NoError(t, err)
			require.Equal(t, tc.hash, fmt.Sprintf("%x", sha256.Sum256(r.Image().Pix)))
		})
	}

	for _, tc := range []struct {
		name, s     string
		split, next int
		want        []string
	}{
		{"blank gaps", "  pub fn", 5, 6, []string{"pub", "fn"}},
		{"joined clips", "  élan", 4, 4, []string{"  élan", "  élan"}},
		{"overlapping cluster", "  e\u0301lan", 3, 3, []string{"  e\u0301lan", "  e\u0301lan", "  e\u0301lan"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := textareaRig(t, 160, 32)
			ctx := w.Ctx()

			defer ctx.Free()

			ctx.SetTextShadow(false)
			w.SetTextValue(tc.s)
			SetSpans(w, []TextSpan{
				{Start: 2, End: tc.split, HasColor: true, Color: red},
				{Start: tc.next, End: len(tc.s), HasColor: true, Color: red},
			})

			r := gpu.NewRaster(160, 32)
			buf := gpu.NewCommandBuffer()
			r.AttachSink(buf)

			_, err := ctx.Render(r, 160, 32, true)
			require.NoError(t, err)

			require.Equal(t, tc.want, textCommands(buf))
		})
	}

	t.Run("adjacent visual slices", func(t *testing.T) {
		const s = "x سلام e\u0301 office אבג y"

		w := textareaRig(t, 186, 36)
		ctx := w.Ctx()

		defer ctx.Free()

		ctx.SetTextShadow(false)
		w.SetTextValue(s)
		ctx.FocusNode(w)
		SetSelection(w, 2, len("x سلام e\u0301"))

		spans := [...]TextSpan{
			{Start: 0, End: len(s), HasColor: true, Color: blue},
			{Start: 2, End: len(s) - 2, HasColor: true, Color: red},
			{Start: 2, End: len("x س"), HasColor: true, Color: red},
			{Start: len("x س"), End: len("x سلام e\u0301"), HasColor: true, Color: red},
			{Start: len("x سلام e\u0301"), End: len("x سلام e\u0301 of"), HasColor: true, Color: red},
			{Start: len("x سلام e\u0301 of"), End: len(s) - len("ג y"), HasColor: true, Color: red},
		}
		SetSpans(w, spans[:2])

		want := coretest.Frame(ctx.RD, 186, 36)
		w.Draw(ctx.RD)

		caret := w.CaretRect()

		SetSpans(w, spans[:])

		got := coretest.Frame(ctx.RD, 186, 36)
		w.Draw(ctx.RD)
		require.Equal(t, caret, w.CaretRect())
		require.Equal(t, want.Pixels(), got.Pixels())
	})
}

func TestTextarea_Draw(t *testing.T) {
	t.Run("draw preserves editor state", func(t *testing.T) {
		w := textareaRig(t, 160, 40)
		defer w.Ctx().Free()

		w.SetTextValue("one\ntwo\nthree\nfour")
		w.Ctx().FocusNode(w)
		SetSelection(w, 0, 3)
		coretest.Frame(w.Ctx().RD, 160, 40)

		before := w.textareaData
		w.Draw(w.Ctx().RD)
		require.Equal(t, before, w.textareaData)
	})

	rd := rasm.NewRenderer()

	coretest.Frame(rd, 240, 140)

	ta := textareaRig(t, 240, 140)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()

	ta.scroll = 0

	rasm.DrawTree(ta, rd)

	bg := coretest.Pixel(rd.R, 200, 100)
	require.Equal(t, uint32(0x181818), bg, "focused text field background (inner_sel)")

	cx := ta.X + rd.Pad()
	cy := ta.Y + rd.Pad()/2 + 1
	caret := coretest.Pixel(rd.R, cx, cy)
	require.Equal(t, uint32(0x71A8FF), caret, "the caret paints the cursor color")

	// a selection behind spaces: no glyph ink over it
	SetText(ta, "    \nzz")
	SetSelection(ta, 0, 4)
	ctx.Layout()
	rasm.DrawTree(ta, rd)

	sx := ta.X + rd.Pad() + int(rd.TextWidth("  ", false))
	sy := ta.Y + rd.Pad()/2 + taLineH(rd)/2
	sel := coretest.Pixel(rd.R, sx, sy)
	want := blendBytes(color.NRGBA{24, 24, 24, 255}, rd.ThemeSnapshot().Selection)

	require.InDelta(t, int(want.R), sel>>16&0xff, 1)
	require.InDelta(t, int(want.G), sel>>8&0xff, 1)
	require.InDelta(t, int(want.B), sel&0xff, 1)

	// text ink is brighter than the field it sits on
	SetSelection(ta, 0, 0)
	SetText(ta, "MMMM")
	ctx.Layout()
	rasm.DrawTree(ta, rd)

	bright := 0

	for y := ta.Y + rd.Pad()/2; y < ta.Y+rd.Pad()/2+taLineH(rd); y++ {
		for x := ta.X + rd.Pad(); x < ta.X+rd.Pad()+int(rd.TextWidth("MMMM", false)); x++ {
			if coretest.Pixel(rd.R, x, y)&0xFF > 200 {
				bright++
			}
		}
	}

	require.Positive(t, bright, "the text draws bright pixels")
}

func TestTextarea_Wheel(t *testing.T) {
	w := rasm.Init(&Textarea{Text: "1\n2\n3\n4\n5\n6", Rows: 2})
	s := coretest.New(w, 200, 40)

	defer s.Close()

	s.Frame()
	s.ScrollPx(10, 10, -1, -5, 0)
	require.Positive(t, w.scroll)
}

func TestTextarea_SetView(t *testing.T) {
	t.Run("wrapping changes", func(t *testing.T) {
		w := textareaRig(t, 100, 40)
		defer w.Ctx().Free()

		rd := w.Ctx().RD
		rasm.Arrange(w, 0, 0, 100, 40, rd)
		w.SetHTML(true)
		w.SetTextValue(strings.Repeat("word ", 80))
		w.SetView(0, 1000)
		require.Positive(t, w.scroll)
		w.SetWrap(false)
		require.Zero(t, w.scroll)

		w.SetWrap(true)
		w.SetView(0, 1000)
		rasm.Arrange(w, 0, 0, 400, 200, rd)
		require.LessOrEqual(t, w.scroll, max(0, w.nlines-visibleLines(rd, w)))
	})

	for _, paint := range []bool{false, true} {
		t.Run(fmt.Sprint("paint=", paint), func(t *testing.T) {
			w := textareaRig(t, 160, 40)
			defer w.Ctx().Free()

			rd := w.Ctx().RD
			rasm.Arrange(w, 0, 0, 160, 40, rd)
			w.SetTextValue("0\n1\n2\n3\n4\n5\n6\n7")
			w.SetView(0, 100)
			require.Equal(t, max(0, w.nlines-visibleLines(rd, w)), w.scroll)
			rasm.Arrange(w, 0, 0, 160, 80, rd)
			require.Equal(t, max(0, w.nlines-visibleLines(rd, w)), w.scroll)
			w.SetTextValue("a\nb\nc")

			if paint {
				coretest.Frame(rd, 160, 80)
				w.Draw(rd)
			}

			require.Zero(t, w.scroll)
			w.Ctx().FocusNode(w)
			w.Press(&input.Event{X: w.X + taIns(rd, w, 3), Y: w.Y + taIns(rd, w, 0)})
			require.Zero(t, Caret(w))
		})
	}
}

func TestTextarea_Placed(t *testing.T) {
	w := textareaRig(t, 160, 60)
	defer w.Ctx().Free()

	w.SetTextValue("one\ntwo")
	w.Ctx().FocusNode(w)
	SetSelection(w, 0, 5)

	rd := w.Ctx().RD
	rasm.Arrange(w, 10, 20, 160, 60, rd)
	require.True(t, w.ime.CaretValid)
	require.True(t, w.ime.CandValid)
	require.Equal(t, w.CaretRect().Min.X, w.ime.CaretX)
	require.Equal(t, w.X, w.ime.CandX)
	require.Equal(t, w.CaretRect().Max.Y+1, w.ime.CandY)
	require.Equal(t, w.Y+taIns(rd, w, 0), w.ime.Anchor.Min.Y)

	t.Run("offscreen caret", func(t *testing.T) {
		w := textareaRig(t, 160, 40)
		defer w.Ctx().Free()

		rd := w.Ctx().RD
		w.SetTextValue("0\n1\n2\n3\n4\n5\n6\n7")
		w.Ctx().FocusNode(w)
		rasm.Arrange(w, 0, 0, 160, 40, rd)

		SetSelection(w, 0, 0)
		w.SetView(0, 100)
		w.PlaceIME(rd)
		require.False(t, w.ime.CaretValid)
		require.False(t, w.ime.CandValid)

		SetSelection(w, len(w.Text), len(w.Text))
		w.SetView(0, 0)
		w.PlaceIME(rd)
		require.False(t, w.ime.CaretValid)

		w.SetView(0, 100)
		w.PlaceIME(rd)
		require.True(t, w.ime.CaretValid)
	})
}

func TestTextarea_IndexAt(t *testing.T) {
	w := rasm.Init(&Textarea{Text: "a\r\nb\r\n\r\né\nz"})
	s := coretest.New(w, 200, 120)

	defer s.Close()

	s.Frame()

	rd := s.Ctx.RD
	x := w.X + w.W/2

	for line, end := range []int{1, 4, 6, 10, 12} {
		y := w.Y + taIns(rd, w, 0) + line*taLineH(rd) + taLineH(rd)/2
		s.Click(x, y, 0)
		require.Equal(t, end, Caret(w))
		require.Equal(t, end, w.IndexAt(x, y))
	}
}

func TestTextarea_Press(t *testing.T) {
	t.Run("Wrapped paragraph direction", func(t *testing.T) {
		const (
			prefix = "سلامسلام "
			tail   = "abc ب"
		)

		rd := rasm.NewRenderer()
		n := textareaRig(t, int(rd.TextWidth(prefix, false))+2*rd.Pad()+2, 160)

		n.HTML = true
		SetText(n, prefix+tail+"\n"+tail)

		ctx := n.Ctx()
		ctx.Layout()
		require.Equal(t, []int{0, len(prefix), len(prefix+tail) + 1}, n.lines)

		x := taIns(ctx.RD, n, 3)
		y := taIns(ctx.RD, n, 0) + taLineH(ctx.RD)*3/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		require.Equal(t, len(prefix+tail), Caret(n))
		ctx.Press(x, y+taLineH(ctx.RD), 0)
		require.Equal(t, len(prefix+tail)+1, Caret(n))
	})

	t.Run("extend across lines and cut from the touch menu", func(t *testing.T) {
		w := rasm.Init(&Textarea{Text: "first\nsecond", Rows: 4})
		s := coretest.New(rasm.Init(&column.Column{Padding: 60, Content: []rasm.Widget{w}}), 400, 260)

		defer s.Close()

		s.Frame()

		x := float32(w.X + taIns(s.Ctx.RD, w, 3))
		y := float32(w.Y + taIns(s.Ctx.RD, w, 0))
		h := float32(taLineH(s.Ctx.RD))
		s.Touch(1, input.TouchDown, x+10, y+h/2, 0)
		s.Advance(600 * time.Millisecond)
		s.Frame()
		s.Touch(1, input.TouchUp, x+10, y+h/2, 0)
		s.Frame()

		require.Equal(t, 5, w.caret)

		right := x + s.Ctx.RD.TextWidth("first", false) + 9
		s.Touch(1, input.TouchDown, right, y+h+9, 0)
		s.Touch(1, input.TouchMove, right+80, y+2*h+9, 0)
		s.Touch(1, input.TouchUp, right+80, y+2*h+9, 0)
		s.Frame()
		require.Equal(t, len("first\nsecond"), w.caret)

		s.Touch(1, input.TouchDown, 20, y-30, 0)
		w.Invalidate()
		s.Frame()
		s.Touch(1, input.TouchUp, 20, y-30, 0)
		s.Frame()
		require.Empty(t, w.TextValue())
		require.Equal(t, "first\nsecond", s.Ctx.Clipboard.Get())
	})

	ta := textareaRig(t, 240, 160)
	ctx := ta.Ctx()
	require.NotSame(t, ctx.Focus, ta.BaseWidget())

	SetText(ta, "abc\ndef")

	// a click on the second line starts editing there
	lineH := taLineH(ctx.RD)
	ctx.Press(ctx.Pad(), ctx.Pad()/2+lineH+lineH/2, 0)
	require.Same(t, ta.BaseWidget(), ctx.Focus)
	require.Equal(t, 4, Caret(ta), "the offset at the start of line 2")

	ctx.Key("X", "X", 0)
	require.Equal(t, "abc\nXdef", ta.TextValue())
	ctx.Key("", "Return", 0)
	require.Equal(t, "abc\nX\ndef", ta.TextValue(), "Return inserts a newline")
	require.Same(t, ta.BaseWidget(), ctx.Focus, "Return keeps the text area focused")
	ctx.Key("\t", "Tab", 0)
	require.Equal(t, "abc\nX\n    def", ta.TextValue(), "Tab inserts four spaces")
}

func TestTextarea_Key(t *testing.T) {
	for _, tc := range []struct {
		key      string
		from, to int
	}{
		{"Right", 1, 3},
		{"Left", 3, 1},
	} {
		t.Run("CRLF "+tc.key, func(t *testing.T) {
			w := rasm.Init(&Textarea{Text: "a\r\nb"})
			s := coretest.New(w, 200, 100)

			defer s.Close()

			require.True(t, s.Ctx.TakeFocus(w))
			SetCaret(w, tc.from)
			s.Key("", tc.key, 0)
			require.Equal(t, tc.to, Caret(w))
			require.False(t, w.HasSelection())

			SetCaret(w, tc.from)
			s.Key("", tc.key, input.Shift)
			require.Equal(t, tc.to, Caret(w))

			a, b, ok := Selection(w)
			require.True(t, ok)
			require.Equal(t, "\r\n", w.TextValue()[a:b])
		})
	}

	for _, data := range []string{"text", "image", "unavailable"} {
		t.Run("aborted paste/"+data, func(t *testing.T) {
			area := rasm.Init(
				&Textarea{Text: "draft", OnPasteImage: func(rasm.ClipboardImage) { t.Fatal("lost focus") }},
			)
			s := coretest.New(area, 320, 180)

			defer s.Close()

			host := rasm.HostFuncs{ClipGetFunc: func() (string, bool) {
				if data == "unavailable" {
					return "", false
				}

				s.Ctx.FocusNode(nil)

				return "PASTE", true
			}}
			if data == "image" {
				host.ClipImageFunc = func() (rasm.ClipboardImage, bool) {
					s.Ctx.FocusNode(nil)

					return rasm.ClipboardImage{MIME: "image/png", Data: []byte{1}}, true
				}
			}

			s.Ctx.SetHost(host)
			s.Ctx.FocusNode(area)
			s.Key("", "a", input.Ctrl)
			s.Key("", "v", input.Ctrl)
			require.Equal(t, "draft", area.TextValue())
		})
	}

	t.Run("Escape clears touch selection and keeps edits", func(t *testing.T) {
		area := rasm.Init(&Textarea{})
		s := coretest.New(area, 320, 180)

		defer s.Close()

		s.Ctx.FocusNode(area)
		s.Key("a", "a", 0)
		s.Key("", "a", input.Ctrl)
		require.True(t, area.HasSelection())
		require.True(t, s.Ctx.ShowTouchOverlay())
		s.Key("", "Escape", 0)
		require.Nil(t, s.Ctx.Focus)
		require.False(t, area.HasSelection())
		require.Equal(t, "a", area.TextValue())
	})

	t.Run("Arrow crosses opposite direction newline", func(t *testing.T) {
		n := textareaRig(t, 120, 160)
		SetText(n, "abc\nسلام")

		ctx := n.Ctx()
		ctx.FocusNode(n)
		SetCaret(n, 3)
		ctx.Key("", "Right", 0)
		ctx.Key("", "Right", 0)
		require.Equal(t, len("abc\nسلا"), Caret(n))
	})

	for _, cluster := range []string{"é", "界", "e\u0301", "👩‍💻"} {
		t.Run("edit after replacement/"+cluster, func(t *testing.T) {
			w := rasm.Init(&Textarea{})
			s := coretest.New(w, 120, 60)

			defer s.Close()

			s.Ctx.FocusNode(w)

			check := func(left, right string) {
				t.Helper()
				require.True(t, utf8.ValidString(w.TextValue()))
				require.Equal(t, left+right, w.TextValue())
				require.Equal(t, len(left), Caret(w))
			}

			for _, prefix := range []string{"", "漢\n", "a🙂"} {
				s.Key("", "a", input.Ctrl)
				s.Key(prefix+"x", "", 0)
				check(prefix+"x", "")
				s.Key("", "Left", 0)
				check(prefix, "x")

				w.SetTextValue(prefix + cluster)
				check(prefix, cluster)
				s.Key(cluster, "", 0)
				check(prefix+cluster, cluster)
				s.Key("", "BackSpace", 0)
				check(prefix, cluster)
				s.Key("", "Delete", 0)
				check(prefix, "")
			}

			s.Frame()
		})
	}

	t.Run("Arrow crosses opposite direction wrap", func(t *testing.T) {
		const prefix = "سلامسلام "

		rd := rasm.NewRenderer()
		n := textareaRig(t, int(rd.TextWidth(prefix, false))+2*rd.Pad()+2, 160)
		n.SetHTML(true)
		SetText(n, prefix+"abc")

		ctx := n.Ctx()
		ctx.FocusNode(n)
		SetCaret(n, 0)
		ctx.Key("", "End", 0)
		require.Equal(t, len(prefix), Caret(n))

		for _, want := range []int{3, 2, 1, 0} {
			ctx.Key("", "Left", 0)
			require.Equal(t, len(prefix)+want, Caret(n))
		}
	})

	t.Run("Preserve soft boundary", func(t *testing.T) {
		n := textareaRig(t, 68, 160)
		n.SetHTML(true)
		SetText(n, "alpha beta gamma delta\nnext")

		ctx := n.Ctx()
		ctx.FocusNode(n)
		SetCaret(n, 0)
		ctx.Key("", "End", 0)

		before := n.CaretRect()

		n.SetTextValue("alpha beta gamma delta\nchanged")
		require.Equal(t, before, n.CaretRect())
		ctx.Configure(68, 180)
		require.Equal(t, before, n.CaretRect())
		Insert(n, len(n.Text), "!")
		require.Equal(t, before, n.CaretRect())
	})

	t.Run("Soft wrap affinity", func(t *testing.T) {
		n := textareaRig(t, 68, 160)

		n.HTML = true
		SetText(n, "alpha beta gamma delta")

		ctx := n.Ctx()
		ctx.FocusNode(n)
		SetCaret(n, 0)

		first := n.CaretRect()
		end := n.lines[1]

		ctx.Key("", "End", 0)
		require.Equal(t, end, Caret(n))

		last := n.CaretRect()
		require.Equal(t, first.Min.Y, last.Min.Y)
		require.Greater(t, last.Min.X, first.Min.X)
		ctx.Key("", "Right", 0)
		require.Equal(t, end, Caret(n))
		require.Equal(t, first.Min.Y+taLineH(ctx.RD), n.CaretRect().Min.Y)
		ctx.Key("", "Left", 0)
		require.Equal(t, last, n.CaretRect())

		ctx.Press(last.Min.X, last.Min.Y+2, 0)
		ctx.Release(last.Min.X, last.Min.Y+2, 0)
		require.Equal(t, last, n.CaretRect())
		ctx.Key("", "Home", input.Shift)

		a, b, selected := Selection(n)
		require.True(t, selected)
		require.Zero(t, a)
		require.Equal(t, end, b)
	})

	t.Run("Arabic arrows", func(t *testing.T) {
		n := rasm.Init(&Textarea{Text: "سلام"})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		SetCaret(n, len("سلام"))
		s.Key("", "Right", 0)
		require.Equal(t, len("سلا"), Caret(n))
		SetSelection(n, 0, len("سلام"))
		s.Key("", "Right", 0)
		require.Zero(t, Caret(n))
	})

	t.Run("submit modifiers", func(t *testing.T) {
		var submitted []string

		n := rasm.Init(&Textarea{SubmitMods: input.Ctrl, OnSubmit: func(s string) { submitted = append(submitted, s) }})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Key("hello", "", 0)
		s.Key("", "Return", 0)
		s.Key("", "Return", input.Shift)
		s.Key("", "KP_Enter", input.Ctrl)
		require.Equal(t, []string{"hello\n\n"}, submitted)
		require.Equal(t, submitted[0], n.TextValue())
		require.Same(t, n.BaseWidget(), s.Ctx.Focus)
	})
	t.Run("image paste preserves selection and falls back to text", func(t *testing.T) {
		var image rasm.ClipboardImage

		n := rasm.Init(&Textarea{Text: "hello", OnPasteImage: func(img rasm.ClipboardImage) { image = img }})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Key("", "a", input.Ctrl)

		want := rasm.ClipboardImage{MIME: "image/png", Data: []byte{0, 255}}
		prev := s.Ctx.Host
		s.Ctx.SetHost(rasm.HostFuncs{ClipImageFunc: func() (rasm.ClipboardImage, bool) { return want, true }})
		s.Key("", "v", input.Ctrl)
		require.Equal(t, want, image)
		require.True(t, n.HasSelection())

		s.Ctx.SetHost(prev)
		s.SetClipboard("text")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "text", n.TextValue())
	})
	t.Run("image paste uses only current native data", func(t *testing.T) {
		var changes int

		n := rasm.Init(&Textarea{
			Text:         "keep",
			OnPasteImage: func(rasm.ClipboardImage) { t.Fatal("unexpected image") },
			OnChange:     func(string) { changes++ },
		})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Key("", "a", input.Ctrl)

		host := rasm.HostFuncs{ClipImageFunc: func() (rasm.ClipboardImage, bool) {
			return rasm.ClipboardImage{}, false
		}}
		s.Ctx.SetHost(host)

		defer s.Ctx.Clipboard.Set(s.Ctx.Clipboard.Get())

		for _, cached := range []string{"stale", ""} {
			s.Ctx.Clipboard.Set(cached)
			require.Equal(t, 1, s.Key("", "v", input.Ctrl))
			require.Equal(t, "keep", n.TextValue())
			require.True(t, n.HasSelection())
			require.Zero(t, changes)

			undo, _ := s.Ctx.History.Depth()
			require.Zero(t, undo)
		}

		host.ClipGetFunc = func() (string, bool) { return "current", true }
		s.Ctx.SetHost(host)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "current", n.TextValue())
		require.Equal(t, 1, changes)
	})
	t.Run("text-only hosts retain local paste with image callback", func(t *testing.T) {
		n := rasm.Init(&Textarea{OnPasteImage: func(rasm.ClipboardImage) { t.Fatal("unexpected image") }})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Ctx.SetHost(rasm.NoHost{})

		defer s.Ctx.Clipboard.Set(s.Ctx.Clipboard.Get())

		s.Ctx.Clipboard.Set("local")

		for _, host := range []rasm.Host{rasm.NoHost{}, rasm.HostFuncs{}, &rasm.HostFuncs{}} {
			s.Ctx.SetHost(host)
			n.SetTextValue("replace")
			s.Key("", "a", input.Ctrl)
			s.Key("", "v", input.Ctrl)
			require.Equal(t, "local", n.TextValue())
			require.False(t, n.HasSelection())
		}
	})
	t.Run("TextareaColumnMemory", func(t *testing.T) {
		ta := textareaRig(t, 240, 200)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abcdef\nxy\nabcdef")
		SetCaret(ta, 6)

		ctx.Key("", "End", 0)
		require.Equal(t, 6, Caret(ta))
		ctx.Key("", "Down", 0)
		require.Equal(t, 9, Caret(ta), "a short line clamps to its end")
		ctx.Key("", "Down", 0)
		require.Equal(t, 16, Caret(ta), "the remembered column returns")
		ctx.Key("", "Up", 0)
		require.Equal(t, 9, Caret(ta))
		ctx.Key("", "Up", 0)

		require.Equal(t, 6, Caret(ta))
	})

	t.Run("TextareaHomeEndAndPage", func(t *testing.T) {
		ta := textareaRig(t, 240, 200)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abc\ndefgh\nij")

		SetCaret(ta, 6)
		ctx.Key("", "Home", 0)
		require.Equal(t, 4, Caret(ta))
		ctx.Key("", "End", 0)
		require.Equal(t, 9, Caret(ta))
		ctx.Key("", "Home", input.Ctrl)
		require.Equal(t, 0, Caret(ta))
		ctx.Key("", "End", input.Ctrl)
		require.Equal(t, 12, Caret(ta))
	})

	t.Run("TextareaSelectionClipboard", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		ctx.Clipboard.Set("")
		SetText(ta, "hello world")

		SetSelection(ta, 0, 5)

		a, b, ok := Selection(ta)
		require.True(t, ok)
		require.Equal(t, 0, a)
		require.Equal(t, 5, b)

		ctx.Key("", "c", input.Ctrl)
		require.Equal(t, "hello", ctx.Clipboard.Get())

		SetCaret(ta, 11)
		ctx.Key("", "v", input.Ctrl)
		require.Equal(t, "hello worldhello", ta.TextValue())

		SetSelection(ta, 0, 5)
		ctx.Key("", "x", input.Ctrl)
		require.Equal(t, " worldhello", ta.TextValue())
		require.Equal(t, "hello", ctx.Clipboard.Get())

		require.False(t, ta.DeleteSelection(), "the cut cleared the selection")
	})

	t.Run("TextareaEmptyPasteClearsSelection", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abc")
		ctx.Clipboard.Set("")
		SetSelection(ta, 0, 3)
		require.Equal(t, 1, ctx.Key("", "v", input.Ctrl))
		require.Empty(t, ta.TextValue(), "an empty clipboard still deletes the selection")

		u, _ := ctx.History.Depth()

		require.Equal(t, 1, u, "the paste recorded undo")
		require.True(t, ctx.History.Undo())
		require.Equal(t, "abc", ta.TextValue())
	})

	t.Run("TextareaUndoRedo", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abc")
		SetCaret(ta, 3)

		ctx.Key("d", "d", 0)
		require.Equal(t, "abcd", ta.TextValue())
		ctx.Key("", "z", input.Ctrl)
		require.Equal(t, "abc", ta.TextValue())
		ctx.Key("", "y", input.Ctrl)
		require.Equal(t, "abcd", ta.TextValue())

		undo, redo := ctx.History.Depth()
		require.Equal(t, 1, undo)
		require.Equal(t, 0, redo)
	})
}

func textareaRig(t *testing.T, w, h int) *Textarea {
	t.Helper()

	ta := rasm.Init(&Textarea{})
	require.NotNil(t, ta)

	ctx := rasm.NewContext(ta)

	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ta
}

// blendBytes is the raster's blend(s, d, 256 * alpha).
func blendBytes(d, s color.NRGBA) color.NRGBA {
	f := int(float32(s.A)/255*256 + 0.5)
	nf := 256 - f

	mix := func(x, y uint8) uint8 {
		return uint8((int(x)*f + int(y)*nf + 128) >> 8 & 0xff)
	}

	return color.NRGBA{mix(s.R, d.R), mix(s.G, d.G), mix(s.B, d.B), 255}
}

func textCommands(buf *gpu.CommandBuffer) []string {
	var drawn []string

	for _, cmd := range buf.Commands() {
		if cmd.Kind == gpu.CommandText {
			drawn = append(drawn, cmd.Text)
		}
	}

	return drawn
}

func imeRig(t *testing.T, initial string) (*rasm.Context, *Textarea, *gpu.Raster) {
	t.Helper()

	r := gpu.NewRaster(300, 200)

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	root.X, root.Y, root.W, root.H = 0, 0, 300, 200

	n := rasm.Init(&Textarea{})
	SetText(n, initial)
	root.Add(n)
	ctx.Configure(300, 200)
	t.Cleanup(n.Free)

	return ctx, n, r
}
