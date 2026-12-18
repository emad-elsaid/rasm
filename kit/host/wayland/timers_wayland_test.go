//go:build linux && !js

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWindow_After(t *testing.T) {
	win := &Window{host: &hostState{wake: make(chan struct{}, 1)}, nextTimer: 1}
	var ids []int

	for range maxTimers {
		id := win.Timer(time.Millisecond)
		require.Greater(t, id, 0)
		ids = append(ids, id)
	}
	require.Equal(t, -1, win.Timer(time.Millisecond), "the C's MAX_TIMERS cap")
	require.Nil(t, win.After(time.Millisecond, func() {}), "host timers share the cap")
	win.CancelTimer(ids[0])
	require.NotNil(t, win.After(time.Millisecond, func() {}), "a cancelled slot is reusable")
}

func TestHostState_RunDueTimers(t *testing.T) {
	win := &Window{open: true, host: &hostState{wake: make(chan struct{}, 1)}}
	h := win.host
	h.windows = []*Window{win}
	var ran []int
	win.After(0, func() {
		ran = append(ran, 1)
		win.mu.Lock()
		win.open = false
		win.mu.Unlock()
	})
	win.After(0, func() { ran = append(ran, 2) })
	time.Sleep(time.Millisecond)
	h.runDueTimers()
	require.Equal(t, []int{1}, ran)
}
