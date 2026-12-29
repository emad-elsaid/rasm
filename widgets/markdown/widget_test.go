// SPDX-License-Identifier: GPL-3.0-or-later

package markdown

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
	"github.com/stretchr/testify/require"
)

type loosePage struct{ column.Column }

func (p *loosePage) Init() {
	p.InitFor(p)
}

func (p *loosePage) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	c.MinWidth = 0

	width, height = rd.Place(rasm.Layout(p.Child(0), rd, c), 0, 0)

	return width, height
}

func TestMarkdown_SetSource(t *testing.T) {
	t.Run("links use the handler at release", func(t *testing.T) {
		var calls []string

		w := rasm.Init(&Markdown{Source: "[one](a)\n\n|link|\n|---|\n|[two](b)|"})
		s := coretest.New(w, 240, 180)

		defer s.Close()

		s.Frame()

		link, cell := w.ChildBase(0), w.ChildBase(2)

		w.OnLink = func(url string) { calls = append(calls, url) }

		s.Click(link.Box().X+4, link.Box().Y+link.Box().H/2, 0)
		s.Press(cell.Box().X+4, cell.Box().Y+cell.Box().H/2, 0)

		w.OnLink = func(url string) { calls = append(calls, "new:"+url) }

		s.Release(cell.Box().X+4, cell.Box().Y+cell.Box().H/2, 0)

		w.OnLink = nil

		s.Click(link.Box().X+4, link.Box().Y+link.Box().H/2, 0)
		require.Equal(t, []string{"a", "new:b"}, calls)
	})

	t.Run("redraw replaces a pressed link", func(t *testing.T) {
		w := rasm.Init(&Markdown{Source: "[link](a)", OnLink: func(string) { t.Fatal("stale link") }})
		s := coretest.New(w, 240, 180)

		defer s.Close()

		s.Frame()

		old := w.ChildBase(0)
		s.Press(old.Box().X+4, old.Box().Y+old.Box().H/2, 0)
		require.Same(t, old, s.Focus())

		w.Source = "updated"
		w.Redraw()
		s.Frame()
		require.Nil(t, old.Parent())
		require.Nil(t, s.Focus())
		require.Nil(t, s.Ctx.Grab)
		s.Release(old.Box().X+4, old.Box().Y+old.Box().H/2, 0)
		require.Equal(t, "updated", rasm.As[*richtext.Richtext](w.Child(0)).TextValue())

		w.Source = ""

		s.Ctx.Redraw()
		s.Frame()
		require.Zero(t, w.ChildCount())
	})

	t.Run("only the document can remove a cell", func(t *testing.T) {
		w := rasm.Init(&Markdown{Source: "|name|value|\n|---|---|\n|x|1|"})
		s := coretest.New(w, 240, 180)

		defer s.Close()

		s.Frame()

		cell := w.ChildBase(0)
		other := rasm.Init(&column.Column{})
		require.False(t, other.Add(cell))
		cell.Free()
		require.Same(t, cell, w.ChildBase(0))

		w.Source = "replacement"
		w.SetSource(w.Source)
		require.Nil(t, cell.Parent())
		require.Equal(t, 1, w.ChildCount())
		s.Frame()
	})

	t.Run("replacement during cleanup", func(t *testing.T) {
		w := rasm.Init(&Markdown{Source: "a\n\nb"})
		s := coretest.New(w, 240, 180)

		defer s.Close()

		s.Frame()

		last := w.ChildBase(1)
		opts := anim.DefaultMotionVars()

		opts.Cleanup = func() {
			w.SetSource("latest")
			s.Ctx.Layout()
		}
		anim.Setter(last.SetHeight).To(3).Options(opts).Play(last.AnimationPlayer()).Release()
		w.SetSource("first")
		s.Frame()
		require.Equal(t, 1, w.ChildCount())
		require.Equal(t, "latest", rasm.As[*richtext.Richtext](w.Child(0)).TextValue())
	})

	t.Run("borrowed and adopted links", func(t *testing.T) {
		var calls []string

		w := rasm.Init(&Markdown{Source: "[link](a)", OnLink: func(url string) { calls = append(calls, url) }})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{w}})
		s := coretest.New(root, 320, 240)

		defer s.Close()

		s.Frame()

		link := w.ChildBase(0)
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: link}, w, nil)
		s.Frame()
		require.Same(t, s.Ctx.Popups.At(0), link.Parent())
		s.Click(link.Box().X+4, link.Box().Y+link.Box().H/2, 0)
		require.Equal(t, []string{"a"}, calls)
		s.Ctx.Popups.CloseAll()

		opts := anim.DefaultMotionVars()

		opts.Cleanup = func() { require.True(t, root.Add(link)) }
		anim.Setter(link.SetHeight).To(3).Options(opts).Play(link.AnimationPlayer()).Release()
		w.SetSource("replacement")
		s.Frame()
		require.Same(t, root, link.ParentWidget())

		w.OnLink = func(url string) { calls = append(calls, "new:"+url) }

		s.Click(link.Box().X+4, link.Box().Y+link.Box().H/2, 0)
		require.Same(t, link, s.Focus())
		require.Equal(t, []string{"a"}, calls)
	})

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
		require.Equal(t, "ببب cafe\u0301", rasm.As[*richtext.Richtext](w.Child(0)).TextValue())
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
		require.Equal(t, source, rasm.As[*richtext.Richtext](w.Child(0)).TextValue())
	})

	var target string

	w := rasm.Init(&Markdown{Source: "[**go**](https://example.org)", OnLink: func(s string) { target = s }})
	s := coretest.New(w, 340, 420)

	defer s.Close()

	s.Frame()

	link := w.ChildBase(0)
	s.Click(link.Box().X+4, link.Box().Y+link.Box().H/2, 0)
	require.Equal(t, "https://example.org", target)

	w.SetSource("# Title\n\n3. *one* &amp; `&amp;`\n4. two\n\n```go\nvar a = 1\n```")
	s.Frame()
	require.Nil(t, link.Parent())
	require.Equal(t, 4, w.ChildCount())
	require.Greater(t, w.ChildBase(0).Box().H, w.ChildBase(1).Box().H)

	for i, want := range []string{"Title", "3. one & &amp;", "4. two"} {
		require.Equal(t, want, rasm.As[*richtext.Richtext](w.Child(i)).TextValue())
	}

	code := rasm.As[*codeview.Codeview](w.Child(3))
	code.Copy()
	require.Equal(t, "var a = 1\n", s.Clipboard())
	w.SetSource("")
	s.Frame()
	require.Zero(t, w.ChildCount())
}

func TestMarkdown_Layout(t *testing.T) {
	t.Run("loose width keeps the cell inside the document", func(t *testing.T) {
		w := &Markdown{Source: "short"}
		page := rasm.Init(&loosePage{Content: []rasm.Widget{w}})
		layoutRD := rasm.NewRenderer()
		rasm.Layout(page, layoutRD, rasm.Tight(200, 100)).At(layoutRD, 0, 0)
		require.Less(t, w.Box().W, page.Box().W)
		require.Equal(t, w.Box().W, w.ChildBase(0).Box().W)
	})

	t.Run("borrowed code follows the document line limit", func(t *testing.T) {
		w := rasm.Init(&Markdown{Source: "```\n1\n2\n3\n4\n5\n```"})
		s := coretest.New(w, 480, 320)

		defer s.Close()

		s.Frame()

		code := w.ChildBase(0)
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: code}, w, nil)
		s.Frame()

		rd := rasm.RendererOf(w)
		require.Equal(t, rd.Unit()+5*int(rd.LineHeight()), code.Box().H)

		w.MaxCodeLines = 1
		w.Redraw()
		s.Frame()
		require.Same(t, s.Ctx.Popups.At(0), code.Parent())
		require.Equal(t, rd.Unit()+int(rd.LineHeight()), code.Box().H)
	})

	t.Run("code options preserve other child edits", func(t *testing.T) {
		source := "text\n\n```go\n" + strings.Repeat("var x = 1\n", 20) + "```"
		w := rasm.Init(&Markdown{Source: source, MaxCodeLines: 1})
		s := coretest.New(w, 240, 420)

		defer s.Close()

		s.Frame()

		p := rasm.As[*richtext.Richtext](w.Child(0))
		code := rasm.As[*codeview.Codeview](w.Child(1))

		p.SetRuns([]richtext.Run{{Text: "edited"}})

		code.Language, code.MaxLines, code.Scroll = "plain", 2, 5
		w.LineNumbers = true
		w.Redraw()
		s.Frame()
		require.True(t, code.LineNumbers)
		require.Equal(t, 2, code.MaxLines)

		before := code.Box().H

		code.LineNumbers = false
		w.MaxCodeLines = 0

		s.Ctx.Redraw()
		s.Frame()
		require.Same(t, p, w.Child(0))
		require.Same(t, code, w.Child(1))
		require.Equal(t, "edited", p.TextValue())
		require.Equal(t, "plain", code.Language)
		require.False(t, code.LineNumbers)
		require.Equal(t, 5, code.Scroll)
		require.Greater(t, code.Box().H, before)
	})

	t.Run("Virtual reflow", func(t *testing.T) {
		built := 0
		list := rasm.Init(&virtuallist.VirtualList{
			Count: 10000,
			Build: func(int) rasm.Widget {
				built++

				return rasm.Init(&Markdown{Source: "ب**ب**ب مرحبا بالعالم 123 hello مرحبا بالعالم"})
			},
		})
		session := coretest.New(list, 520, 180)

		defer session.Close()

		session.Frame()

		list.ScrollToItem(9000)
		session.Frame()
		require.Positive(t, list.ScrollPos())

		row := list.ChildBase(0)
		wide := row.Box().H

		session.Resize(140, 180)
		session.Frame()
		require.Same(t, row, list.ChildBase(0))
		require.Greater(t, row.Box().H, wide)
		require.Less(t, built, 50)
	})

	w := rasm.Init(&Markdown{
		Source: "|name|description|\n|---|---|\n|A|some words to wrap over more than one line|\n|B|short|",
	})
	s := coretest.New(w, 540, 420)

	defer s.Close()

	s.Frame()
	require.Equal(t, 6, w.ChildCount())

	before := w.ChildBase(3).Box().H

	s.Resize(200, 420)
	s.Frame()
	require.Greater(t, w.ChildBase(3).Box().H, before)
	require.Equal(t, w.ChildBase(2).Box().H, w.ChildBase(3).Box().H)
	require.Equal(t, w.ChildBase(1).Box().X, w.ChildBase(5).Box().X)
	require.GreaterOrEqual(t, w.ChildBase(4).Box().Y, w.ChildBase(3).Box().Y+w.ChildBase(3).Box().H)
}
