//go:build linux && live

// Cursor cache races with Free.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"os"
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func newCursorWindow(t *testing.T) *Window {
	t.Helper()
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Fatal("no X11 display")
	}
	win, err := NewWindow("cursor test", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.NoError(t, err)

	return win
}

func TestWindow_SetCursor(t *testing.T) {
	t.Run("SetCursorAfterFreeDoesNotPanic", func(t *testing.T) {
		win := newCursorWindow(t)
		win.Free()
		require.NotPanics(t, func() {
			win.mu.Lock()
			win.xid = 1 // a SetCursor that passed the open check before Free ran
			win.mu.Unlock()
			win.applyCursor(kit.CursorProgress)
		})
		require.Empty(t, win.cursors)
		require.Zero(t, win.cursorFont)
	})

	t.Run("SetCursorConcurrentWithFree", func(t *testing.T) {
		win := newCursorWindow(t)

		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				for i := range 50 {
					win.SetCursor(i % (kit.CursorProgress + 1))
				}
			})
		}
		win.Free()
		wg.Wait()
	})
}
