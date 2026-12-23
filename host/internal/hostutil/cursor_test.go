// SPDX-License-Identifier: GPL-3.0-or-later
package hostutil

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestCursorFor(t *testing.T) {
	for c := rasm.CursorDefault; c <= rasm.CursorProgress; c++ {
		s := CursorFor(c)
		require.NotEmpty(t, s.Wayland, "cursor %d", c)
		require.NotEmpty(t, s.CSS, "cursor %d", c)
		require.NotZero(t, s.X11Glyph, "cursor %d", c)
	}

	require.Equal(t, CursorFor(rasm.CursorDefault), CursorFor(-1))
	require.Equal(t, CursorFor(rasm.CursorDefault), CursorFor(rasm.CursorProgress+1))
}
