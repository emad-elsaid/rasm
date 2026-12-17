//go:build linux && !js

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestCursorShapeFor(t *testing.T) {
	t.Run("CursorShapeFor", func(t *testing.T) {
		cases := map[int]cursorShape{
			kit.CursorDefault:    shapeDefault,
			kit.CursorEW:         shapeEWResize,
			kit.CursorNS:         shapeNSResize,
			kit.CursorText:       shapeText,
			kit.CursorCrosshair:  shapeCrosshair,
			kit.CursorHand:       shapePointer,
			kit.CursorMove:       shapeMove,
			kit.CursorNESW:       shapeNESWResize,
			kit.CursorNWSE:       shapeNWSEResize,
			kit.CursorNotAllowed: shapeNotAllowed,
			kit.CursorWait:       shapeWait,
			kit.CursorProgress:   shapeProgress,
		}
		for c, want := range cases {
			require.Equal(t, uint32(want), cursorShapeFor(c), "cursor %d", c)
		}
		_, ok := cursorShapes[kit.CursorNone]
		require.False(t, ok, "CursorNone must use wl_pointer.set_cursor(nil)")
	})

	t.Run("CursorShapesCoverKit", func(t *testing.T) {
		for i := kit.CursorDefault; i <= kit.CursorProgress; i++ {
			if i == kit.CursorNone {
				continue
			}
			_, ok := cursorShapes[i]
			require.True(t, ok, "cursor %d", i)
		}
	})
}

func TestHostState_EnsureCursorShape(t *testing.T) {
	liveHost(t)
	if g.cursorShapeManager == nil {
		t.Skip("no wp_cursor_shape_manager_v1")
	}
	if g.pointer == nil {
		t.Skip("no pointer")
	}
	ctx := kit.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("cursor shape", ctx, 32, 32)
	require.NoError(t, err)
	defer win.Free()
	require.True(t, g.ensureCursorShape(), "the cursor shape device is bound to the pointer")
}
