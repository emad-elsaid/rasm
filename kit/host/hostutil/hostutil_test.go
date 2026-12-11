// SPDX-License-Identifier: GPL-3.0-or-later
package hostutil

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestCursorsCoverKit(t *testing.T) {
	for c := kit.CursorDefault; c <= kit.CursorProgress; c++ {
		s := CursorFor(c)
		require.NotEmpty(t, s.Wayland, "cursor %d", c)
		require.NotEmpty(t, s.CSS, "cursor %d", c)
		require.NotZero(t, s.X11Glyph, "cursor %d", c)
	}
	require.Equal(t, Cursors[kit.CursorDefault], CursorFor(-1))
	require.Equal(t, Cursors[kit.CursorDefault], CursorFor(kit.CursorProgress+1))
}

func TestClipSanitize(t *testing.T) {
	require.Equal(t, "ab", ClipSanitize("a\xffb"))
	require.Equal(t, "é", ClipSanitize("é"))
}
