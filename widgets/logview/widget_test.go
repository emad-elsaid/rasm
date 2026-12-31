// SPDX-License-Identifier: GPL-3.0-or-later

package logview

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestLogView_Append(t *testing.T) {
	t.Run("limit applies before filtering", func(t *testing.T) {
		w := rasm.Init(&LogView{Limit: 3, Filter: "error"})
		s := coretest.New(w, 240, 80)

		defer s.Close()

		w.Append("error one\ninfo\nerror two", "done")
		require.Equal(t, 1, w.Len())

		text, ok := w.Line(0)
		require.True(t, ok)
		require.Equal(t, "error two", text)
		w.SetFilter("")
		require.Equal(t, 3, w.Len())
		s.Frame()
	})
	t.Run("filter spans ANSI boundaries", func(t *testing.T) {
		w := rasm.Init(&LogView{Filter: "ERROR"})
		s := coretest.New(w, 240, 80)

		defer s.Close()

		w.Append("info\r\nEr\x1b[31mror\x1b[0m: failed\n", "done")
		require.Equal(t, 1, w.Len())

		text, ok := w.Line(0)
		require.True(t, ok)
		require.Equal(t, "Error: failed", text)

		colored := s.Frame().Pixels()

		w.SetFilter("")
		require.Equal(t, 3, w.Len())

		w.Clear()
		w.Append(text)
		require.NotEqual(t, colored, s.Frame().Pixels())
		w.SetFilter("missing")
		require.Zero(t, w.Len())
		w.Append("missing")
		require.Equal(t, 1, w.Len())
	})
	t.Run("scroll pauses and resumes tail", func(t *testing.T) {
		w := rasm.Init(&LogView{Rows: 2})
		s := coretest.New(w, 200, 40)

		defer s.Close()

		w.Append("one", "two", "three", "four", "five")

		bottom := s.Frame().Pixels()
		s.Wheel(5, 5, 1, 0)

		paused := s.Frame().Pixels()
		require.NotEqual(t, bottom, paused)
		w.Append("six")
		require.Equal(t, paused, s.Frame().Pixels())
		s.Wheel(5, 5, -10, 0)

		newest := s.Frame().Pixels()

		require.NotEqual(t, paused, newest)
		w.Append("seven")
		require.NotEqual(t, newest, s.Frame().Pixels())
	})
}

func TestLogView_DrawTree(t *testing.T) {
	for _, mode := range []string{"skipped", "full"} {
		t.Run(mode, func(t *testing.T) {
			w := rasm.Init(&LogView{Rows: 2})
			u := rasm.RendererOf(w).Unit()
			s := coretest.New(w, 200, 2*u)

			defer s.Close()

			w.Append("one", "two", "three", "four", "\x1b[1mfive")
			s.Frame()
			s.Wheel(5, 5, 1, 0)
			s.Resize(200, 3*u)

			w.caption.Bold, w.caption.String, w.caption.Align = false, "original", rasm.AlignLeft

			if mode == "full" {
				s.Frame()
			}

			require.False(t, w.caption.Bold)
			require.Equal(t, "original", w.caption.String)
			require.Equal(t, rasm.AlignLeft, w.caption.Align)
			w.Append("six")
			require.Equal(t, 3, w.first)
			require.True(t, w.follow)
			require.Zero(t, s.Wheel(5, 5, -1, 0))
		})
	}
}

func TestLogView_Wheel(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rows  int
		wheel bool
	}{
		{"resize reaches bottom", 3, false},
		{"resize clamps then wheel down", 4, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&LogView{Rows: 2})

			u := rasm.RendererOf(w).Unit()
			s := coretest.New(w, 200, 2*u)

			defer s.Close()

			w.Append("one", "two", "three", "four", "five")
			s.Frame()
			s.Wheel(5, 5, 1, 0)
			require.Equal(t, 2, w.first)
			s.Resize(200, tc.rows*u)
			require.Equal(t, 5-tc.rows, w.first)

			if tc.wheel {
				s.Wheel(5, 5, -1, 0)
			}

			w.Append("six")
			s.Frame()
			require.Equal(t, 6-tc.rows, w.first)
		})
	}
}
