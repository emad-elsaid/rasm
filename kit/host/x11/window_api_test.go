//go:build linux

// The common host-window contract: *Window satisfies it and callbacks see
// windows through it.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"math"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/shell"
	"github.com/jezek/xgb"
	"github.com/stretchr/testify/require"
)

func TestWindowSatisfiesHostWindow(t *testing.T) {
	var win kit.HostWindow = &Window{}
	require.NotNil(t, win)
	require.False(t, win.IsOpen())
	w, h := win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}

func TestHostWindowCallbackReceivesContract(t *testing.T) {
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

func TestWindowSetProgressUnsupported(t *testing.T) {
	win := &Window{}
	require.False(t, shell.WindowSetProgress(nil, shell.ProgressNormal, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressNone-1, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressError+1, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressNormal, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressIndeterminate, float32(math.NaN())))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressError, 2))
}
