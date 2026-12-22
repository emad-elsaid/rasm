// SPDX-License-Identifier: GPL-3.0-or-later

package markdown

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/stretchr/testify/require"
)

func TestMarkdown_SetSource(t *testing.T) {
	t.Run("HTML closure", func(t *testing.T) {
		w := New("", Opt{})
		s := coretest.New(w, 340, 180)

		defer s.Close()

		const source = "<script>\nlet x = 1;\n</script>\n"

		w.SetSource(source)
		s.Frame()
		require.Len(t, w.Kids, 1)
		require.Equal(t, source, rasm.As[*richtext.Richtext](w.Kids[0]).DisplayText())
	})

	var target string

	w := New("[**go**](https://example.org)", Opt{OnLink: func(s string) { target = s }})
	s := coretest.New(w, 340, 420)

	defer s.Close()

	s.Frame()

	link := w.Kids[0]
	s.Click(link.X+4, link.Y+link.H/2, 0)
	require.Equal(t, "https://example.org", target)

	w.SetSource("# Title\n\n3. *one* &amp; `&amp;`\n4. two\n\n```go\nvar a = 1\n```")
	s.Frame()
	require.Nil(t, link.Parent)
	require.Len(t, w.Kids, 4)
	require.Greater(t, w.Kids[0].H, w.Kids[1].H)

	for i, want := range []string{"Title", "3. one & &amp;", "4. two"} {
		require.Equal(t, want, rasm.As[*richtext.Richtext](w.Kids[i]).DisplayText())
	}

	code := rasm.As[*codeview.Codeview](w.Kids[3])
	code.Copy()
	require.Equal(t, "var a = 1\n", s.Clipboard())
	w.SetSource("")
	s.Frame()
	require.Empty(t, w.Kids)
}

func TestMarkdown_Arrange(t *testing.T) {
	w := New("|name|description|\n|---|---|\n|A|some words to wrap over more than one line|\n|B|short|", Opt{})
	s := coretest.New(w, 540, 420)

	defer s.Close()

	s.Frame()
	require.Len(t, w.Kids, 6)

	before := w.Kids[3].H

	s.Resize(200, 420)
	s.Frame()
	require.Greater(t, w.Kids[3].H, before)
	require.Equal(t, w.Kids[2].H, w.Kids[3].H)
	require.Equal(t, w.Kids[1].X, w.Kids[5].X)
	require.GreaterOrEqual(t, w.Kids[4].Y, w.Kids[3].Y+w.Kids[3].H)
}
