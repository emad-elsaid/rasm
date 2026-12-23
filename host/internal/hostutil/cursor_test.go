// SPDX-License-Identifier: GPL-3.0-or-later
package hostutil

import (
	"testing"

	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestCursorFor(t *testing.T) {
	for c := input.CursorDefault; c <= input.CursorProgress; c++ {
		s := CursorFor(c)
		require.NotEmpty(t, s.Wayland, "cursor %d", c)
		require.NotEmpty(t, s.CSS, "cursor %d", c)
		require.NotZero(t, s.X11Glyph, "cursor %d", c)
	}

	require.Equal(t, CursorFor(input.CursorDefault), CursorFor(-1))
	require.Equal(t, CursorFor(input.CursorDefault), CursorFor(input.CursorProgress+1))
}
