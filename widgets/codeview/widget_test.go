// SPDX-License-Identifier: GPL-3.0-or-later

package codeview

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestCodeview_SetSource(t *testing.T) {
	const source = "=begin pod\nunfinished\n"

	w := rasm.Init(&Codeview{Source: "say 1;", Language: "raku"})
	s := coretest.New(w, 260, 120)

	defer s.Close()

	s.Frame()
	w.SetSource(source)

	frame := s.Frame()
	plain := coretest.New(rasm.Init(&Codeview{Source: source}), 260, 120)

	defer plain.Close()

	start := 260 * (w.Y + rasm.RendererOf(w).Unit())
	require.Equal(t, plain.Frame().Pixels()[start:], frame.Pixels()[start:])
	w.Copy()
	require.Equal(t, source, s.Clipboard())
}

func TestCodeview_DrawTree(t *testing.T) {
	const source = "package main\nvar msg = \"hello\""

	plain := rasm.Init(&Codeview{Source: source, Language: "unknown"})
	s := coretest.New(plain, 260, 120)

	defer s.Close()

	frame := s.Frame()
	start := 260 * (plain.Y + rasm.RendererOf(plain).Unit())

	for _, tc := range []struct {
		name string
		view *Codeview
	}{
		{"highlight", &Codeview{Language: "go"}},
		{"line numbers", &Codeview{LineNumbers: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := tc.view

			w.Source = source
			w.Init()

			view := coretest.New(w, 260, 120)

			defer view.Close()

			require.NotEqual(t, frame.Pixels()[start:], view.Frame().Pixels()[start:])
		})
	}
}

func TestCodeview_Wheel(t *testing.T) {
	source := strings.Repeat(strings.Repeat("long", 30)+"\n", 30)
	w := rasm.Init(&Codeview{Source: source, MaxLines: 3, LineNumbers: true})
	s := coretest.New(w, 220, 120)

	defer s.Close()

	s.Frame()

	x, y := w.X+20, w.Y+40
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
	s.Click(copyButton.X+copyButton.W/2, copyButton.Y+copyButton.H/2, 0)
	require.Equal(t, "\tnew\r\n", s.Clipboard())
}
