// SPDX-License-Identifier: GPL-3.0-or-later

package codeview

import (
	"slices"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/stretchr/testify/require"
)

func TestCodeview_SetSource(t *testing.T) {
	t.Run("scroll offsets in literals and batches", func(t *testing.T) {
		long := strings.Repeat(strings.Repeat("x", 80)+"\n", 30)
		w := rasm.Init(&Codeview{Source: long, Scroll: 15, ScrollX: 24})
		s := coretest.New(w, 200, 120)

		defer s.Close()

		s.Frame()
		require.Equal(t, 15, w.Scroll)
		require.Equal(t, 24, w.ScrollX)

		w.Source, w.Scroll, w.ScrollX = "new\n"+long, 31, 47
		w.Redraw()
		s.Frame()
		require.Equal(t, 31, w.Scroll)
		require.Equal(t, 47, w.ScrollX)

		w.SetSource(w.Source)
		require.Equal(t, 31, w.Scroll)
		require.Equal(t, 47, w.ScrollX)

		w.Source = long
		w.SetSource(w.Source)
		require.Zero(t, w.Scroll)
		require.Zero(t, w.ScrollX)
	})

	const source = "=begin pod\nunfinished\n"

	w := rasm.Init(&Codeview{Source: "say 1;", Language: "raku"})
	s := coretest.New(w, 260, 120)

	defer s.Close()

	s.Frame()
	w.SetSource(source)

	frame := s.Frame()
	plain := coretest.New(rasm.Init(&Codeview{Source: source}), 260, 120)

	defer plain.Close()

	start := 260 * (w.Box().Y + rasm.RendererOf(w).Unit())
	require.Equal(t, plain.Frame().Pixels()[start:], frame.Pixels()[start:])
	w.Copy()
	require.Equal(t, source, s.Clipboard())
}

func TestCodeview_Layout(t *testing.T) {
	w := rasm.Init(&Codeview{Source: strings.Repeat("var x = 1\n", 20), Language: "go", MaxLines: 2})
	s := coretest.New(w, 260, 120)

	defer s.Close()

	s.Frame()

	first := &w.lines[0][0]

	w.MaxLines, w.LineNumbers = 0, true

	s.Ctx.Redraw()
	s.Frame()

	rd := rasm.RendererOf(w)
	_, height := rasm.Layout(w, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, rd.LayoutUnit()+12*rd.LineHeight(), height, 0.001)
	require.Same(t, first, &w.lines[0][0])
}

func TestCodeview_DrawTree(t *testing.T) {
	const source = "package main\nvar msg = \"hello\""

	for _, tc := range []struct {
		name string
		view *Codeview
	}{
		{"source", &Codeview{Source: "other\ttext\r\n", Language: "unknown"}},
		{"highlight", &Codeview{Source: source, Language: "go"}},
		{"line numbers", &Codeview{Source: source, Language: "unknown", LineNumbers: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&Codeview{Source: source, Language: "unknown"})
			s := coretest.New(w, 260, 120)

			defer s.Close()

			ref := coretest.New(rasm.Init(tc.view), 260, 120)

			defer ref.Close()

			want := ref.Frame().Pixels()
			start := 260 * (w.Box().Y + rasm.RendererOf(w).Unit())
			require.NotEqual(t, s.Frame().Pixels()[start:], want[start:])

			w.Source, w.Language, w.LineNumbers = tc.view.Source, tc.view.Language, tc.view.LineNumbers
			w.Redraw()
			require.True(t, slices.Equal(want, s.Frame().Pixels()))
		})
	}
}

func TestCodeview_Wheel(t *testing.T) {
	source := strings.Repeat(strings.Repeat("long", 30)+"\n", 30)

	t.Run("shrinking before layout passes the wheel to the parent", func(t *testing.T) {
		w := rasm.Init(&Codeview{Source: source})
		w.SetGeometry(rasm.Geom{Reqh: 240})

		parent := rasm.Init(&scroll.Scroll{Content: w, Height: 120})
		s := coretest.New(parent, 220, 120)

		defer s.Close()

		s.Frame()
		s.Wheel(20, 40, -1, 0)
		require.Positive(t, w.Scroll)
		require.Zero(t, parent.ScrollPos())

		w.Source = "short"
		w.Redraw()
		s.Wheel(20, 40, -1, 0)
		require.Zero(t, w.Scroll)
		require.Positive(t, parent.ScrollPos())
	})

	w := rasm.Init(&Codeview{Source: source, MaxLines: 3, LineNumbers: true})
	s := coretest.New(w, 220, 120)

	defer s.Close()

	s.Frame()

	x, y := w.Box().X+20, w.Box().Y+40
	require.Equal(t, 1, s.Wheel(x, y, -1, 0))
	require.Positive(t, w.Scroll)
	require.Zero(t, w.ScrollX)
	require.Equal(t, 1, s.Wheel(x, y, -1, input.Shift))
	require.Positive(t, w.ScrollX)

	s.Frame()
	w.SetSource("\tnew\r\n")
	s.Frame()
	require.Zero(t, w.Scroll)
	require.Zero(t, w.ScrollX)

	copyButton := w.ChildBase(0)
	s.Click(copyButton.Box().X+copyButton.Box().W/2, copyButton.Box().Y+copyButton.Box().H/2, 0)
	require.Equal(t, "\tnew\r\n", s.Clipboard())

	w.Source = source

	s.Ctx.Redraw()
	require.Equal(t, 1, s.Wheel(x, y, -1, input.Shift))
	require.Equal(t, 1, s.Wheel(x, y, -1, 0))
	s.Frame()
	require.Positive(t, w.ScrollX)
	require.Positive(t, w.Scroll)
}
