//go:build linux

// X11 host mapping tests; live ones need DISPLAY.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/jezek/xgb"
	"github.com/stretchr/testify/require"
)

func TestWindow_Timer(t *testing.T) {
	w := &Window{timers: make(map[int64]*windowTimer), nextTimer: 1}
	for range maxTimers {
		require.NotEqual(t, -1, w.Timer(0))
	}
	require.Equal(t, -1, w.Timer(0))
}

func TestWindow_RunDueTimers(t *testing.T) {
	var got kit.HostWindow
	w := &Window{
		xid:    1,
		events: make(chan xgb.Event),
		wake:   make(chan struct{}, 1),
		timers: map[int64]*windowTimer{
			1: {id: 1, due: time.Now().Add(-time.Second), user: true},
		},
		cb: kit.WindowCallbacks{OnTimer: func(_ any, win kit.HostWindow, id int) {
			require.Equal(t, 1, id)
			got = win
		}},
	}
	w.runDueTimers()
	require.Same(t, w, got)
}
