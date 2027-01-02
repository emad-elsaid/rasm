// SPDX-License-Identifier: GPL-3.0-or-later

package diffview

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestDiffView_Init(t *testing.T) {
	const patch = "@@ -1,3 +1,2 @@\r\n-old\n-gone\n+new\n same\n@@ -8 +7 @@\n-x\n+y\n"

	for _, tc := range []struct {
		name  string
		mode  Mode
		count int
	}{{"unified", Unified, 8}, {"paired", SideBySide, 6}} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&DiffView{Patch: patch, Mode: tc.mode})
			s := coretest.New(w, 360, 210)

			defer s.Close()

			before := s.Frame().Pixels()

			require.Equal(t, 2, w.HunkCount())

			first, ok := w.Hunk(0)
			require.True(t, ok)
			require.Equal(t, "@@ -1,3 +1,2 @@", first.Header)
			require.Len(t, w.lines, tc.count)

			if tc.mode == SideBySide {
				require.Equal(t, "+new", w.lines[1].right)
				require.Empty(t, w.lines[2].right)
				require.Equal(t, " same", w.lines[3].right)

				u := rasm.RendererOf(w).Unit()
				require.NotEqual(t, before[(u+2)*360+1], before[(u+2)*360+181])
			}

			s.Click(8, 8, 0)
			require.NotEqual(t, before, s.Frame().Pixels())

			h, ok := w.Hunk(0)
			require.True(t, ok)
			require.Equal(t, Hunk{Header: "@@ -1,3 +1,2 @@", Collapsed: true}, h)
			w.SetMode(SideBySide)
			require.Len(t, w.lines, 3)
			require.Equal(t, "+y", w.lines[2].right)
			w.SetPatch("")

			require.Zero(t, w.HunkCount())
			require.Empty(t, w.lines)
			s.Frame()
		})
	}
}

func TestDiffView_Wheel(t *testing.T) {
	w := rasm.Init(&DiffView{Patch: "@@ first\n-old\n@@ second\n+new", Rows: 2})
	s := coretest.New(w, 240, 2*rasm.RendererOf(w).Unit())

	defer s.Close()

	s.Frame()
	s.Wheel(5, 5, -10, 0)
	s.Frame()
	s.Click(5, 5, 0)
	s.Frame()

	h, ok := w.Hunk(1)
	require.True(t, ok)
	require.True(t, h.Collapsed)
	require.Equal(t, 1, w.first)
}

func TestDiffView_Press(t *testing.T) {
	w := rasm.Init(&DiffView{Patch: "@@ first\n-old\n@@ second\n+new", Rows: 4})
	s := coretest.New(w, 300, 240)

	defer s.Close()

	s.Ctx.SetFontSize(40)
	s.Frame()

	rd := s.Ctx.RD
	require.Greater(t, rd.RowHeight(), rd.LayoutUnit())

	_, height := rasm.Natural(w, rd)
	require.InDelta(t, 4*rd.RowHeight(), height, 0)

	h := int(rd.RowHeight() + 0.999)
	s.Click(5, 2*h+h/2, 0)

	second, ok := w.Hunk(1)
	require.True(t, ok)
	require.True(t, second.Collapsed)
}

func TestDiffView_SetMode(t *testing.T) {
	const mark = `\ No newline at end of file`

	for _, tc := range []struct {
		name, patch, left, right string
	}{
		{"old", "-old\n" + mark + "\n+new", mark, ""},
		{"new", "-old\n+new\n" + mark, "", mark},
		{"both", "-old\n" + mark + "\n+new\n" + mark, mark, mark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&DiffView{Patch: "@@ -1 +1 @@\n" + tc.patch})
			s := coretest.New(w, 480, 160)

			defer s.Close()

			s.Frame()
			w.SetMode(SideBySide)
			s.Frame()
			require.Len(t, w.lines, 3)
			require.Equal(t, "-old", w.lines[1].left)
			require.Equal(t, "+new", w.lines[1].right)
			require.Equal(t, tc.left, w.lines[2].left)
			require.Equal(t, tc.right, w.lines[2].right)
		})
	}
}
