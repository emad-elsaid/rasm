//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.

package wayland

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestCursorShapeFor(t *testing.T) {
	t.Run("CursorShapeFor", func(t *testing.T) {
		cases := map[int]cursorShape{
			rasm.CursorDefault:    shapeDefault,
			rasm.CursorEW:         shapeEWResize,
			rasm.CursorNS:         shapeNSResize,
			rasm.CursorText:       shapeText,
			rasm.CursorCrosshair:  shapeCrosshair,
			rasm.CursorHand:       shapePointer,
			rasm.CursorMove:       shapeMove,
			rasm.CursorNESW:       shapeNESWResize,
			rasm.CursorNWSE:       shapeNWSEResize,
			rasm.CursorNotAllowed: shapeNotAllowed,
			rasm.CursorWait:       shapeWait,
			rasm.CursorProgress:   shapeProgress,
		}
		for c, want := range cases {
			require.Equal(t, uint32(want), cursorShapeFor(c), "cursor %d", c)
		}

		_, ok := lookupCursorShape(rasm.CursorNone)
		require.False(t, ok, "CursorNone must use wl_pointer.set_cursor(nil)")
	})

	t.Run("CursorShapesCoverKit", func(t *testing.T) {
		for i := rasm.CursorDefault; i <= rasm.CursorProgress; i++ {
			if i == rasm.CursorNone {
				continue
			}

			_, ok := lookupCursorShape(i)
			require.True(t, ok, "cursor %d", i)
		}
	})
}
