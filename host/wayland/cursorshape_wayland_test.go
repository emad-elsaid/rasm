//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.

package wayland

import (
	"testing"

	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestCursorShapeFor(t *testing.T) {
	t.Run("CursorShapeFor", func(t *testing.T) {
		cases := map[int]cursorShape{
			input.CursorDefault:    shapeDefault,
			input.CursorEW:         shapeEWResize,
			input.CursorNS:         shapeNSResize,
			input.CursorText:       shapeText,
			input.CursorCrosshair:  shapeCrosshair,
			input.CursorHand:       shapePointer,
			input.CursorMove:       shapeMove,
			input.CursorNESW:       shapeNESWResize,
			input.CursorNWSE:       shapeNWSEResize,
			input.CursorNotAllowed: shapeNotAllowed,
			input.CursorWait:       shapeWait,
			input.CursorProgress:   shapeProgress,
		}
		for c, want := range cases {
			require.Equal(t, uint32(want), cursorShapeFor(c), "cursor %d", c)
		}

		_, ok := lookupCursorShape(input.CursorNone)
		require.False(t, ok, "CursorNone must use wl_pointer.set_cursor(nil)")
	})

	t.Run("CursorShapesCoverKit", func(t *testing.T) {
		for i := input.CursorDefault; i <= input.CursorProgress; i++ {
			if i == input.CursorNone {
				continue
			}

			_, ok := lookupCursorShape(i)
			require.True(t, ok, "cursor %d", i)
		}
	})
}
