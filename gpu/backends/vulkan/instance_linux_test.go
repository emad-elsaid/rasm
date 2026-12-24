//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Surface format selection and present-queue choice, with no live driver.

package vulkan

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInstanceApplicationInfo(t *testing.T) {
	for _, tc := range []struct {
		name          string
		version, want uint32
		result        int32
	}{
		{"1.3", vk13, vk13, 0},
		{"1.4 with patch", vk14 | 17, vk14, 0},
		{"future loader", 1<<22 | 5<<12, vk14, 0},
		{"query failure", vk14, vk13, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &api{enumVersion: func(p *uint32) int32 {
				*p = tc.version

				return tc.result
			}}
			require.Equal(t, tc.want, instanceApplicationInfo(a).APIVersion)
		})
	}
}

func TestBackend_PresentQueue(t *testing.T) {
	b := &Backend{queue: 7}
	require.Equal(t, uint64(7), b.presentQueue(), "one family: the graphics queue presents")

	b.pqueue = 9
	require.Equal(t, uint64(9), b.presentQueue(), "a separate family presents on its own queue")
}

func TestBackend_FetchQueues(t *testing.T) {
	var calls []uint32

	handles := map[uint32]uint64{2: 21, 5: 55}
	a := &api{getDeviceQueue: func(_ uint64, fam, idx uint32, out *uint64) {
		require.Zero(t, idx)

		calls = append(calls, fam)
		*out = handles[fam]
	}}

	b := &Backend{api: a, qfam: 2, pfam: 5}
	b.fetchQueues()
	require.Equal(t, []uint32{2, 5}, calls)
	require.Equal(t, uint64(21), b.queue)
	require.Equal(t, uint64(55), b.pqueue)

	calls = nil
	b = &Backend{api: a, qfam: 2, pfam: 2}
	b.fetchQueues()
	require.Equal(t, []uint32{2}, calls)
	require.Equal(t, b.queue, b.pqueue)
}
