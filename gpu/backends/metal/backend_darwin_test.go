//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBackend_Close(t *testing.T) {
	back, err := New()
	require.NoError(t, err)

	defer back.Close()
	defer pool()()

	weak := send(class("NSPointerArray"), "weakObjectsPointerArray")
	drain := pool()

	for _, width := range []int{128, 256, 512, 1024} {
		scene(back.Sink(), width, 128, nil)

		if back.Err() != nil {
			drain()
			t.Fatal(back.Err())
		}

		send(weak, "addPointer:", back.target)
	}

	if len(back.pages) > 0 {
		send(weak, "addPointer:", back.pages[0])
	}

	send(weak, "addPointer:", back.white)
	back.Close()
	back.Close()
	drain()
	require.Equal(t, 6, int(send(weak, "count")))

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	end := time.Now().Add(2 * time.Second)

	for now := range ticker.C {
		release := pool()
		remaining := 0

		for i := range 6 {
			if send(weak, "pointerAtIndex:", i) != 0 {
				remaining++
			}
		}

		release()

		if remaining == 0 || now.After(end) {
			break
		}
	}

	for i, name := range []string{"128", "256", "512", "1024", "atlas", "white"} {
		require.Zero(t, send(weak, "pointerAtIndex:", i), "retained texture: %s", name)
	}
}
