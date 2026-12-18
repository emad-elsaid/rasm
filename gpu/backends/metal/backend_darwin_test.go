//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackend_Close(t *testing.T) {
	back, err := New()
	require.NoError(t, err)
	defer back.Close()
	defer pool()()
	weak := send(class("NSHashTable"), "weakObjectsHashTable")

	for _, width := range []int{128, 256, 512, 1024} {
		scene(back.Sink(), width, 128, 0)
		require.NoError(t, back.Err())
		send(weak, "addObject:", back.target)
	}
	require.NotEmpty(t, back.pages)
	send(weak, "addObject:", back.pages[0])
	send(weak, "addObject:", back.white)
	back.Close()
	back.Close()
	require.Zero(t, send(send(weak, "allObjects"), "count"), "retained render targets or textures")
}
