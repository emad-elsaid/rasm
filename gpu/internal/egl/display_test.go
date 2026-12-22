// SPDX-License-Identifier: GPL-3.0-or-later

package egl

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDisplays_Acquire(t *testing.T) {
	var displays Displays

	var closed []uintptr

	open := func(_ uintptr, major, minor *int32) uint32 {
		*major, *minor = 1, 5

		return 1
	}
	closeDisplay := func(d uintptr) uint32 {
		closed = append(closed, d)

		return 1
	}

	for _, d := range []uintptr{1, 2, 1} {
		major, minor, ok := displays.Acquire(d, open)
		require.True(t, ok)
		require.Equal(t, int32(1), major)
		require.Equal(t, int32(5), minor)
	}

	_, _, ok := displays.Acquire(1, func(uintptr, *int32, *int32) uint32 { return 0 })
	require.False(t, ok)
	displays.Close()

	_, _, ok = displays.Acquire(1, open)
	require.False(t, ok)
	displays.Release(1, closeDisplay)
	require.Empty(t, closed)
	displays.Release(2, closeDisplay)
	displays.Release(1, closeDisplay)
	require.Equal(t, []uintptr{2, 1}, closed)
}
