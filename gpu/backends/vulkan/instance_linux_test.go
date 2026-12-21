//go:build linux && !js

// Surface format selection and present-queue choice, with no live driver.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackend_PresentQueue(t *testing.T) {
	b := &Backend{queue: 7}
	require.Equal(t, uint64(7), b.presentQueue(), "one family: the graphics queue presents")

	b.pqueue = 9
	require.Equal(t, uint64(9), b.presentQueue(), "a separate family presents on its own queue")
}

func TestBackend_FetchQueues(t *testing.T) {
	type call struct{ fam uint32 }

	var calls []call

	handles := map[uint32]uint64{2: 21, 5: 55}
	a := &api{getDeviceQueue: func(_ uint64, fam, idx uint32, out *uint64) {
		require.Zero(t, idx)

		calls = append(calls, call{fam})
		*out = handles[fam]
	}}

	b := &Backend{api: a, qfam: 2, pfam: 5}
	b.fetchQueues()
	require.Equal(t, []call{{2}, {5}}, calls)
	require.Equal(t, uint64(21), b.queue)
	require.Equal(t, uint64(55), b.pqueue)

	calls = nil
	b = &Backend{api: a, qfam: 2, pfam: 2}
	b.fetchQueues()
	require.Equal(t, []call{{2}}, calls)
	require.Equal(t, b.queue, b.pqueue)
}
