// The common host-window contract: *Window satisfies it and callbacks see
// windows through it.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/stretchr/testify/require"
)

func TestWindowSatisfiesHostWindow(t *testing.T) {
	var win HostWindow = &Window{}
	require.NotNil(t, win)
	require.False(t, win.IsOpen())
	w, h := win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}

func TestHostWindowCallbackReceivesContract(t *testing.T) {
	var got HostWindow
	w := &Window{
		xid:    1,
		events: make(chan xgb.Event),
		wake:   make(chan struct{}, 1),
		timers: map[int64]*windowTimer{
			1: {id: 1, due: time.Now().Add(-time.Second), user: true},
		},
		cb: WindowCallbacks{OnTimer: func(_ any, win HostWindow, id int) {
			require.Equal(t, 1, id)
			got = win
		}},
	}
	w.runDueTimers()
	require.Same(t, w, got)
}
