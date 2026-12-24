//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.

package wayland

import (
	"testing"
	"time"

	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

func TestHostState_NextWait(t *testing.T) {
	for _, dma := range []bool{false, true} {
		name := "shm"
		if dma {
			name = "dmabuf"
		}

		t.Run(name, func(t *testing.T) {
			h := &hostState{syncMode: true}
			win := &Window{host: h, open: true, configured: true, renderPending: true, w: 16, h: 16}

			h.windows = []*Window{win}

			b := &client.Buffer{}

			if dma {
				win.gpu = true
				win.dma = &dmabufSet{ready: true, w: 16, h: 16, busy: []bool{true}, bufs: []*client.Buffer{b}}
			} else {
				for i := range win.bufs {
					win.bufs[i] = Buf{buffer: &client.Buffer{}, busy: true, w: 16, h: 16}
				}

				win.bufs[0].buffer = b
			}

			require.Negative(t, h.nextWait())
			win.SetVSync(false)
			require.Negative(t, h.nextWait())

			win.w++

			require.Zero(t, h.nextWait())

			win.w--
			h.bufferRelease(win, b)
			require.Zero(t, h.nextWait())
		})
	}
}

func TestWindow_After(t *testing.T) {
	win := &Window{open: true, host: &hostState{wake: make(chan struct{}, 1)}, nextTimer: 1}

	win.host.windows = []*Window{win}

	var (
		ids   = make([]int, 0, 128)
		fired int
	)

	for range 128 {
		id := win.Timer(0)
		require.Positive(t, id)

		ids = append(ids, id)

		require.NotNil(t, win.After(0, func() { fired++ }))
	}

	win.CancelTimer(ids[0])
	win.After(0, func() { t.Fatal("stopped timer fired") }).Stop()
	win.host.runDueTimers()
	require.Equal(t, 128, fired)
	require.Negative(t, win.host.nextWait())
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
