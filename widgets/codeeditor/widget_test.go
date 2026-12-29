// SPDX-License-Identifier: GPL-3.0-or-later

package codeeditor

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func TestCodeEditor_SetValueString(t *testing.T) {
	t.Run("caret inside replacement rune", func(t *testing.T) {
		w := rasm.Init(&CodeEditor{Text: "a"})
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(240, 100), 240, 100, true)
		require.NoError(t, drawErr)

		ctx.Focus = &w.Base
		textarea.SetCaret(&w.Textarea, 1)
		w.SetValueString("é")
		ctx.Key("x", "x", 0)
		require.Equal(t, "xé", w.TextValue())
	})
	t.Run("listener sees refreshed diagnostics", func(t *testing.T) {
		w := rasm.Init(&CodeEditor{
			Diagnose: func(s string) []Diagnostic {
				return []Diagnostic{{Start: 0, End: len(s), Message: s}}
			},
		})
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(240, 100), 240, 100, true)
		require.NoError(t, drawErr)

		ctx.Focus = &w.Base

		var messages []string

		rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
			messages = append(messages, w.Diagnostics()[0].Message)
		}})
		w.SetValueString("a")
		ctx.Key("b", "b", 0)
		require.Equal(t, []string{"a", "ba"}, messages)
	})
}

func TestCodeEditor_Key(t *testing.T) {
	t.Run("pasting the same keyword preserves highlighting", func(t *testing.T) {
		w := rasm.Init(&CodeEditor{Text: "func"})
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		ctx.FocusNode(w)

		r := gpu.NewRaster(240, 100)

		textarea.SetCaret(&w.Textarea, 4)

		_, drawErr := ctx.Render(r, 240, 100, true)
		require.NoError(t, drawErr)

		before := slices.Clone(r.Pixels())

		ctx.Key("", "a", input.Ctrl)
		ctx.Key("func", "Paste", 0)

		_, drawErr = ctx.Render(r, 240, 100, true)

		require.NoError(t, drawErr)
		require.Equal(t, "func", w.TextValue())
		require.True(t, slices.Equal(before, r.Pixels()))
	})

	var changes []string

	w := rasm.Init(&CodeEditor{
		OnChange: func(s string) { changes = append(changes, s) },
		Diagnose: func(s string) []Diagnostic {
			if s == "pr" {
				return []Diagnostic{{Start: 0, End: 2, Message: "unknown name"}}
			}

			return nil
		},
		Complete: func(s string, i int) []string { return []string{s[:i] + "int", "println"} },
	})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	r := gpu.NewRaster(300, 120)
	_, drawErr := ctx.Render(r, 300, 120, true)
	require.NoError(t, drawErr)

	ctx.Focus = &w.Base
	w.SetValueString("pr")
	textarea.SetCaret(&w.Textarea, 2)
	require.Len(t, w.Diagnostics(), 1)

	ctx.Key("", "space", input.Ctrl)
	ctx.Key("", "Down", 0)

	_, drawErr = ctx.Render(r, 300, 120, true)
	require.NoError(t, drawErr)
	ctx.Key("", "Return", 0)

	require.Equal(t, "println", w.TextValue())
	require.Equal(t, []string{"pr", "println"}, changes)
	require.Empty(t, w.Diagnostics())
	require.True(t, ctx.History.Undo())
	require.Equal(t, "pr", w.TextValue())
	require.Len(t, w.Diagnostics(), 1)
}

func TestCodeEditor_IndexAt(t *testing.T) {
	const source = "a\nlong line\nz"

	w := rasm.Init(&CodeEditor{Text: source})
	s := coretest.New(w, 240, 100)

	defer s.Close()

	s.Frame()

	hit := func(offset int) int {
		textarea.SetCaret(&w.Textarea, offset)

		r := w.CaretRect()

		return w.IndexAt(r.Min.X, r.Min.Y+r.Dy()/2)
	}
	require.Equal(t, len(source), hit(len(source)))
	require.True(t, w.Fold(0, 1))
	s.Frame()
	require.Equal(t, len(source), hit(len("a…\nz")))
	require.Equal(t, len("a"), hit(len("a")))
	require.Equal(t, len("a\nlong line"), hit(len("a…")))
	require.Equal(t, "a…\nz", w.Textarea.TextValue())

	t.Run("CRLF marker after a prepend character", func(t *testing.T) {
		w.SetTextValue("A\u0600\r\nhidden\r\nz")
		require.True(t, w.Fold(0, 1))
		s.Frame()

		marker := strings.Index(w.Textarea.TextValue(), "…")
		require.Equal(t, len("A\u0600"), hit(marker))
		require.Equal(t, len("A\u0600\r\nhidden"), hit(marker+len("…")))
	})

	t.Run("CRLF marker edges", func(t *testing.T) {
		w.SetTextValue("a\r\nlong line\r\nz")
		require.True(t, w.Fold(0, 1))
		s.Frame()

		marker := strings.Index(w.Textarea.TextValue(), "…")
		require.Equal(t, []int{1, len("a\r\nlong line")}, []int{hit(marker), hit(marker + len("…"))})
		require.Equal(t, "a…\r\nz", w.Textarea.TextValue())

		offset := hit(len("a…\r\n"))
		require.Equal(t, len("a\r\nlong line\r\n"), offset)
		textarea.SetCaret(&w.Textarea, 0)
		w.Unfold()
		textarea.SetCaret(&w.Textarea, offset)
		require.Equal(t, offset, textarea.Caret(&w.Textarea))
	})
}

func TestCodeEditor_Fold(t *testing.T) {
	const source = "func f() {\n  work()\n}\nend"

	t.Run("type after a prepend character before CRLF", func(t *testing.T) {
		w := rasm.Init(&CodeEditor{Text: "A\u0600\r\nhidden\r\nz"})
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		require.True(t, ctx.TakeFocus(w))
		require.True(t, w.Fold(0, 1))
		ctx.Key("x", "x", 0)
		require.Equal(t, "A\u0600x\r\nhidden\r\nz", w.TextValue())
	})

	t.Run("edit inside visible grapheme", func(t *testing.T) {
		w := rasm.Init(&CodeEditor{Text: "a\nhidden\ne\u0301"})
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		require.True(t, ctx.TakeFocus(w))
		require.True(t, w.Fold(0, 1))
		textarea.SetCaret(&w.Textarea, len("a…\ne"))
		ctx.Key("x", "x", 0)
		require.Equal(t, "a\nhidden\nxe\u0301", w.TextValue())
	})

	t.Run("Mutate full source", func(t *testing.T) {
		w := rasm.Init(&CodeEditor{Text: source})
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		ctx.Focus = &w.Base
		require.True(t, w.Fold(0, 2))
		textarea.SetCaret(&w.Textarea, len(w.Textarea.TextValue()))
		require.True(t, w.DeleteSurrounding(1, 0))
		require.Equal(t, source[:len(source)-1], w.TextValue())
		require.True(t, ctx.History.Undo())
		require.Equal(t, source, w.TextValue())

		require.True(t, w.Fold(0, 2))
		textarea.SetSelection(&w.Textarea, len("func f() {"), len("func f() {…"))
		require.True(t, w.DeleteSelection())
		require.Equal(t, "func f() {\nend", w.TextValue())

		require.True(t, w.Fold(0, 1))
		w.SetTextValue(source)
		require.True(t, w.Fold(0, 2))
		w.SetValueString("replacement")
		w.Unfold()
		require.Equal(t, "replacement", w.TextValue())
	})

	w := rasm.Init(&CodeEditor{Text: source})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	ctx.Focus = &w.Base
	require.False(t, w.Fold(0, 99))
	require.True(t, w.Fold(0, 2))

	_, drawErr := ctx.Render(gpu.NewRaster(300, 120), 300, 120, true)
	require.NoError(t, drawErr)
	require.Equal(t, source, w.TextValue())

	visible := w.Textarea.TextValue()
	require.Equal(t, "func f() {…\nend", visible)

	textarea.SetCaret(&w.Textarea, len(visible))
	ctx.Key("!", "exclam", 0)
	require.Equal(t, source+"!", w.TextValue())
	ctx.Key("", "a", input.Ctrl)
	ctx.Key("", "f", input.Ctrl|input.Shift)
	require.Equal(t, "func f() {…", w.Textarea.TextValue())
	ctx.Key("", "f", input.Ctrl|input.Shift)
	require.Equal(t, source+"!", w.Textarea.TextValue())
}

func TestCodeEditor_Style(t *testing.T) {
	const source = "a\r\nlong line\r\nz"

	w := rasm.Init(&CodeEditor{
		Text: source,
		Highlight: func(string) []textarea.TextSpan {
			return []textarea.TextSpan{{End: 2, HasColor: true, Color: color.NRGBA{0, 255, 0, 255}}}
		},
		Diagnose: func(string) []Diagnostic {
			return []Diagnostic{{End: len(source)}, {Start: len(source) - 1, End: len(source)}}
		},
	})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	require.True(t, w.Fold(0, 1))

	render := func() []uint32 {
		r := gpu.NewRaster(240, 100)
		_, err := ctx.Render(r, 240, 100, true)
		require.NoError(t, err)

		return r.Pixels()
	}
	got := render()
	bg := color.NRGBA{255, 26, 26, 102}
	textarea.SetSpans(&w.Textarea, []textarea.TextSpan{
		{End: 1, HasColor: true, Color: color.NRGBA{0, 255, 0, 255}},
		{End: 1, HasBackgroundColor: true, BackgroundColor: bg},
		{Start: len("a…"), End: len("a…\r\nz"), HasBackgroundColor: true, BackgroundColor: bg},
		{Start: len("a…\r\n"), End: len("a…\r\nz"), HasBackgroundColor: true, BackgroundColor: bg},
	})
	require.True(t, slices.Equal(render(), got))
}

func TestCodeEditor_DrawTree(t *testing.T) {
	render := func(w *CodeEditor) []uint32 {
		w.Text = "func f() {}"
		w.Init()

		ctx := rasm.NewContext(w)

		defer ctx.Free()

		r := gpu.NewRaster(240, 100)
		_, drawErr := ctx.Render(r, 240, 100, true)
		require.NoError(t, drawErr)

		return r.Pixels()
	}
	syntax := render(&CodeEditor{})
	plain := render(&CodeEditor{Highlight: func(string) []textarea.TextSpan { return nil }})
	marked := render(&CodeEditor{Diagnose: func(string) []Diagnostic {
		return []Diagnostic{{Start: 5, End: 6, Message: "unused"}}
	}})

	require.NotEqual(t, plain, syntax)
	require.NotEqual(t, syntax, marked)
}
