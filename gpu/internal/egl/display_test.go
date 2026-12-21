// SPDX-License-Identifier: GPL-3.0-or-later

package egl

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAcquire(t *testing.T) {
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
		major, minor, ok := Acquire(d, open)
		require.True(t, ok)
		require.Equal(t, int32(1), major)
		require.Equal(t, int32(5), minor)
	}

	_, _, ok := Acquire(1, func(uintptr, *int32, *int32) uint32 { return 0 })
	require.False(t, ok)
	Release(1, closeDisplay)
	require.Empty(t, closed)
	Release(2, closeDisplay)
	Release(1, closeDisplay)
	require.Equal(t, []uintptr{2, 1}, closed)
}
