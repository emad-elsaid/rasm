//go:build linux && !js

// Surface format selection and present-queue choice, with no live driver.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPickSurfaceFormatAcceptsOnlyUnpackableLayouts(t *testing.T) {
	bgra := surfaceFormat{Format: vkFormatBGRA8UNorm, ColorSpace: vkColorSpaceSRGBNonlinear}
	rgba := surfaceFormat{Format: vkFormatRGBA8UNorm, ColorSpace: vkColorSpaceSRGBNonlinear}
	other := surfaceFormat{Format: 50, ColorSpace: vkColorSpaceSRGBNonlinear}

	f, err := pickSurfaceFormat([]surfaceFormat{other, rgba, bgra})
	require.NoError(t, err)
	require.Equal(t, bgra, f, "BGRA8 wins so the present copy stays a byte copy")

	f, err = pickSurfaceFormat([]surfaceFormat{other, rgba})
	require.NoError(t, err)
	require.Equal(t, rgba, f)

	_, err = pickSurfaceFormat([]surfaceFormat{other})
	require.ErrorIs(t, err, ErrNoPresent)
	_, err = pickSurfaceFormat(nil)
	require.ErrorIs(t, err, ErrNoPresent)
}

func TestPresentQueueFollowsPresentFamily(t *testing.T) {
	b := &Backend{queue: 7}
	require.Equal(t, uint64(7), b.presentQueue(), "one family: the graphics queue presents")
	b.pqueue = 9
	require.Equal(t, uint64(9), b.presentQueue(), "a separate family presents on its own queue")
}

func TestDmabufImageUsageIncludesTransferSource(t *testing.T) {
	ci := dmabufImageInfo(4, 4, nil)
	require.NotZero(t, ci.Usage&vkImageUsageTransferSrc, "ReadDmabufImage copies the image out")
	require.NotZero(t, ci.Usage&vkImageUsageColorAttachment)
}

func TestFetchQueuesAsksForThePresentFamily(t *testing.T) {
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

func TestPresentImageUsesThePresentQueue(t *testing.T) {
	var got uint64
	b := &Backend{
		api: &api{queuePresent: func(q uint64, _ *presentInfo) int32 {
			got = q

			return 3
		}},
		queue:      7,
		pqueue:     9,
		swap:       1,
		renderSems: []uint64{11},
	}
	require.Equal(t, int32(3), b.presentImage(0))
	require.Equal(t, b.presentQueue(), got)
	require.Equal(t, uint64(9), got)
}
