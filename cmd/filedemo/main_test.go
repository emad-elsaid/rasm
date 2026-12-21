// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMakeSample(t *testing.T) {
	t.Run("MakeSampleUsesPrivateDirectories", func(t *testing.T) {
		a, cleanA, err := makeSample()
		require.NoError(t, err)

		b, cleanB, err := makeSample()
		require.NoError(t, err)
		require.NotEqual(t, a, b)
		require.FileExists(t, filepath.Join(a, "alpha.txt"))
		cleanA()
		require.NoDirExists(t, a)
		require.DirExists(t, b, "cleanup removes only its own directory")

		cleanB()
		require.NoDirExists(t, b)
	})

	t.Run("MakeSampleNeverTouchesHistoricFixedPath", func(t *testing.T) {
		fixed := "/tmp/opencode/files-demo"
		if err := os.MkdirAll(fixed, 0o755); err != nil {
			t.Skipf("cannot create %s: %v", fixed, err)
		}

		f, err := os.CreateTemp(fixed, "sentinel-*.txt")
		require.NoError(t, err)
		require.NoError(t, f.Close())
		t.Cleanup(func() { _ = os.Remove(f.Name()) })

		dir, cleanup, err := makeSample()
		require.NoError(t, err)
		require.FileExists(t, f.Name())
		cleanup()
		require.NoDirExists(t, dir)
		require.FileExists(t, f.Name())
	})
}
