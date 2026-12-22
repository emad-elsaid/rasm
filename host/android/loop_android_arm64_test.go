// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestWindow_RunFor(t *testing.T) {
	t.Run("native event loop JNI table", func(t *testing.T) {
		data := jniTable()
		require.Len(t, data, 24*128)
		var methods [24][2]string
		for i := range methods {
			for j := range methods[i] {
				offset := 128*i + 64*j
				slot := data[offset : offset+64]
				end := strings.IndexByte(slot, 0)
				require.GreaterOrEqual(t, end, 0)
				if end > 0 {
					methods[i][j] = slot[:end+1]
				}
			}
		}

		require.Equal(t, [2]string{"android/widget/EditText\x00", "input_method\x00"}, methods[9])
		require.Equal(t, [2]string{"clipboard\x00", ""}, methods[19])

		for i, pair := range methods {
			require.NotEmpty(t, pair[0])

			if i != 19 {
				require.NotEmpty(t, pair[1])
			}

			for _, value := range pair {
				if value != "" {
					require.Zero(t, value[len(value)-1], "JNI slot %d needs a NUL terminator", i)
				}
			}
		}
	})

	descriptor := func(fd int) int32 {
		if fd < 0 || fd > math.MaxInt32 {
			t.Fatalf("bad descriptor: %d", fd)

			return -1
		}

		return int32(fd)
	}

	var pipe [2]int

	require.NoError(t, unix.Pipe2(pipe[:], unix.O_NONBLOCK))

	events := [2]int32{descriptor(pipe[0]), descriptor(pipe[1])}

	defer func() {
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

		defer func() { require.NoError(t, unix.Close(fd)) }()

		bridge := &Activity{events: events, wake: descriptor(fd)}
		defer func() {
			if bridge.pixels != nil {
				require.NoError(t, unix.Munmap(bridge.pixels))
			}
		}()

		w := &Window{Activity: bridge, ctx: ctx, active: true}

		const size = 8<<32 | 8

		w.setExtent(size)

		w.full = false

		require.NoError(t, signal(events[1], event[:]))
		require.NoError(t, w.RunFor(5*time.Millisecond))
		require.Zero(t, w.ready.Load(), "a dropped frame must not immediately resubmit")
		require.NoError(t, w.RunFor(100*time.Millisecond))
		require.False(t, w.Running())
		require.Len(t, reported, 1)
		require.ErrorContains(t, reported[0], "surface unavailable")
		require.Equal(t, uint64(size), w.ready.Load())
		require.Zero(t, w.Frames())
	})

	t.Run("defer until surface returns", func(t *testing.T) {
		reported = nil

		w := &Window{Activity: &Activity{events: events}, ctx: ctx, active: true}

		require.NoError(t, signal(events[1], event[:]))
		require.Equal(t, 1, w.Pump())
		require.Len(t, reported, 1)
		require.ErrorContains(t, reported[0], "surface unavailable")
		require.True(t, w.full)
		require.Nil(t, w.Raster())
	})

	t.Run("pipe failure", func(t *testing.T) {
		w := &Window{Activity: &Activity{events: [2]int32{-1, -1}}, ctx: ctx}
		require.ErrorIs(t, w.RunFor(time.Second), unix.EBADF)
		require.False(t, w.Running())
	})
}
