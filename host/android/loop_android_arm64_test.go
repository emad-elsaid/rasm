// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestWindow_RunFor(t *testing.T) {
	var pipe [2]int
	require.NoError(t, unix.Pipe2(pipe[:], unix.O_NONBLOCK))
	old := events
	events = [2]int32{int32(pipe[0]), int32(pipe[1])}
	defer func() {
		events = old
		require.NoError(t, unix.Close(pipe[0]))
		require.NoError(t, unix.Close(pipe[1]))
	}()
	ctx := rasm.NewContext(nil)
	defer ctx.Free()
	var reported []error
	ctx.OnRenderError = func(err error) { reported = append(reported, err) }
	var event [32]byte
	binary.LittleEndian.PutUint64(event[:], 11)

	t.Run("retry dropped frame", func(t *testing.T) {
		fd, err := unix.Eventfd(0, unix.EFD_NONBLOCK)
		require.NoError(t, err)
		oldWake, oldPixels, oldReady := wake, pixels, ready.Swap(0)
		wake, pixels = int32(fd), nil
		defer func() {
			wake, pixels = oldWake, oldPixels
			ready.Store(oldReady)
			require.NoError(t, unix.Close(fd))
		}()
		w := &Window{ctx: ctx, active: true}
		const size = 8<<32 | 8
		w.setExtent(size)
		w.full = false
		require.NoError(t, signal(events[1], event[:]))
		require.NoError(t, w.RunFor(5*time.Millisecond))
		require.Zero(t, ready.Load(), "a dropped frame must not immediately resubmit")
		require.NoError(t, w.RunFor(100*time.Millisecond))
		require.False(t, w.Running())
		require.Len(t, reported, 1)
		require.ErrorContains(t, reported[0], "surface unavailable")
		require.Equal(t, uint64(size), ready.Load())
		require.Zero(t, w.Frames())
	})

	t.Run("defer until surface returns", func(t *testing.T) {
		reported = nil
		w := &Window{ctx: ctx, active: true}
		require.NoError(t, signal(events[1], event[:]))
		require.Equal(t, 1, w.Pump())
		require.Len(t, reported, 1)
		require.ErrorContains(t, reported[0], "surface unavailable")
		require.True(t, w.full)
		require.Nil(t, w.Raster())
	})

	t.Run("pipe failure", func(t *testing.T) {
		events[0] = -1
		w := &Window{ctx: ctx}
		require.ErrorIs(t, w.RunFor(time.Second), unix.EBADF)
		require.False(t, w.Running())
	})
}
