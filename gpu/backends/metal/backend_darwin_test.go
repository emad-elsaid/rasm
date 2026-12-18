//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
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
	// The paravirtual Mac driver can retire the last submission on subsequent GPU work.
	next, err := New()
	require.NoError(t, err)
	defer next.Close()
	scene(next.Sink(), 160, 128, 0)
	require.NoError(t, next.Err())
	_, err = next.ReadFrame()
	require.NoError(t, err)

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	end := time.Now().Add(2 * time.Second)

	for now := range ticker.C {
		drain := pool()
		remaining := send(send(weak, "allObjects"), "count")
		drain()
		if remaining == 0 || now.After(end) {
			break
		}
	}
	live := send(weak, "allObjects")
	detail := objc.Send[string](send(live, "description"), objc.RegisterName("UTF8String"))
	require.Zero(t, send(live, "count"), "retained render targets or textures: %s", detail)
}
