// SPDX-License-Identifier: GPL-3.0-or-later

package markdown

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
	"github.com/stretchr/testify/require"
)

func TestMarkdown_SetSource(t *testing.T) {
	t.Run("Streamed multilingual document", func(t *testing.T) {
		w := rasm.Init(&Markdown{})
		s := coretest.New(w, 240, 360)

		defer s.Close()

		source := ""
		for _, piece := range []string{
			"ب**ب", "**ب cafe", "\u0301\n\n|لغة|value|\n|---|---|\n|العربية|123|",
			"\n\n```go\nvar s = \"س", "لام\"\n```",
		} {
			source += piece
			w.SetSource(source)

			ref := coretest.New(rasm.Init(&Markdown{Source: source}), 240, 360)
			t.Cleanup(ref.Close)
			require.Equal(t, ref.Frame().Pixels(), s.Frame().Pixels())
		}

		require.Equal(t, 6, w.ChildCount())
		require.Equal(t, "ببب cafe\u0301", rasm.As[*richtext.Richtext](w.Child(0)).DisplayText())
		rasm.As[*codeview.Codeview](w.Child(5)).Copy()
		require.Equal(t, "var s = \"سلام\"\n", s.Clipboard())
	})

	t.Run("HTML closure", func(t *testing.T) {
		w := rasm.Init(&Markdown{})
		s := coretest.New(w, 340, 180)

		defer s.Close()

		const source = "<script>\nlet x = 1;\n</script>\n"

		w.SetSource(source)
		s.Frame()
		require.Equal(t, 1, w.ChildCount())
		require.Equal(t, source, rasm.As[*richtext.Richtext](w.Child(0)).DisplayText())
	})

	var target string

	w := rasm.Init(&Markdown{Source: "[**go**](https://example.org)", OnLink: func(s string) { target = s }})
	s := coretest.New(w, 340, 420)

	defer s.Close()

	s.Frame()

	link := w.ChildBase(0)
	s.Click(link.X+4, link.Y+link.H/2, 0)
	require.Equal(t, "https://example.org", target)

	w.SetSource("# Title\n\n3. *one* &amp; `&amp;`\n4. two\n\n```go\nvar a = 1\n```")
	s.Frame()
	require.Nil(t, link.Parent())
	require.Equal(t, 4, w.ChildCount())
	require.Greater(t, w.ChildBase(0).H, w.ChildBase(1).H)

	for i, want := range []string{"Title", "3. one & &amp;", "4. two"} {
		require.Equal(t, want, rasm.As[*richtext.Richtext](w.Child(i)).DisplayText())
	}

	code := rasm.As[*codeview.Codeview](w.Child(3))
	code.Copy()
	require.Equal(t, "var a = 1\n", s.Clipboard())
	w.SetSource("")
	s.Frame()
	require.Zero(t, w.ChildCount())
}

func TestMarkdown_Arrange(t *testing.T) {
	t.Run("Virtual reflow", func(t *testing.T) {
		built := 0
		list := rasm.Init(&virtuallist.VirtualList{
			Count: 10000,
			Build: func(int) rasm.Widget {
				built++

				return rasm.Init(&Markdown{Source: "ب**ب**ب مرحبا بالعالم 123 hello مرحبا بالعالم"})
			},
			Height: 180,
		})
		session := coretest.New(list, 520, 180)

		defer session.Close()

		session.Frame()

		list.ScrollToItem(9000)
		session.Frame()
		require.Positive(t, list.ScrollPos())

		row := list.ChildBase(0)
		wide := row.H

		session.Resize(140, 180)
		session.Frame()
		require.Same(t, row, list.ChildBase(0))
		require.Greater(t, row.H, wide)
		require.Less(t, built, 50)
	})

	w := rasm.Init(&Markdown{
		Source: "|name|description|\n|---|---|\n|A|some words to wrap over more than one line|\n|B|short|",
	})
	s := coretest.New(w, 540, 420)

	defer s.Close()

	s.Frame()
	require.Equal(t, 6, w.ChildCount())

	before := w.ChildBase(3).H

	s.Resize(200, 420)
	s.Frame()
	require.Greater(t, w.ChildBase(3).H, before)
	require.Equal(t, w.ChildBase(2).H, w.ChildBase(3).H)
	require.Equal(t, w.ChildBase(1).X, w.ChildBase(5).X)
	require.GreaterOrEqual(t, w.ChildBase(4).Y, w.ChildBase(3).Y+w.ChildBase(3).H)
}
