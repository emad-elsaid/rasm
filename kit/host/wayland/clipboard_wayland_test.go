//go:build linux && !js

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"io"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestSendAsync(t *testing.T) {
	var p [2]int
	require.NoError(t, unix.Pipe(p[:]))
	f := os.NewFile(uintptr(p[0]), "r")
	defer func() { _ = f.Close() }()

	data := string(make([]byte, 1<<20))
	start := time.Now()
	sendAsync(p[1], data)
	require.Less(t, time.Since(start), time.Second)

	got, err := io.ReadAll(f)
	require.NoError(t, err)
	require.Len(t, got, len(data))
}
