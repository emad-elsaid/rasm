//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// X11 host mapping tests; live ones need DISPLAY.

package x11

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/jezek/xgb"
	"github.com/stretchr/testify/require"
)

func TestWindow_Timer(t *testing.T) {
	w := &Window{timers: make(map[int64]*windowTimer), nextTimer: 1}
	for i := range 128 {
		require.Equal(t, i+1, w.Timer(0))
	}

	w.CancelTimer(128)
	require.Len(t, w.timers, 127)
}

func TestWindow_After(t *testing.T) {
	w := &Window{xid: 1, timers: make(map[int64]*windowTimer), nextHostTimer: -1}
	calls := 0

	for range 128 {
		require.NotNil(t, w.After(0, func() { calls++ }))
	}

	w.CancelTimer(-1)
	w.After(0, func() { t.Fatal("stopped timer fired") }).Stop()
	w.runDueTimers()
	require.Equal(t, 128, calls)
}

func TestWindow_RunDueTimers(t *testing.T) {
	var got rasm.HostWindow

	w := &Window{
		xid:    1,
		events: make(chan xgb.Event),
		wake:   make(chan struct{}, 1),
		timers: map[int64]*windowTimer{
			1: {id: 1, due: time.Now().Add(-time.Second), user: true},
		},
		cb: rasm.WindowCallbacks{OnTimer: func(_ any, win rasm.HostWindow, id int) {
			require.Equal(t, 1, id)

			got = win
		}},
	}
	w.runDueTimers()
	require.Same(t, w, got)
}
