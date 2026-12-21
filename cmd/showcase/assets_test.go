// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMakeAssets(t *testing.T) {
	t.Run("MakeAssetsFailureKeepsUnrelatedFiles", func(t *testing.T) {
		dir := t.TempDir()
		other := filepath.Join(dir, "unrelated.txt")
		require.NoError(t, os.WriteFile(other, []byte("mine"), 0o644))

		old := gifWriter

		gifWriter = func(string) error { return errors.New("boom") }

		t.Cleanup(func() { gifWriter = old })

		a, err := makeAssets(dir)
		require.Error(t, err)
		require.Equal(t, mediaAssets{}, a)
		require.FileExists(t, other)

		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		require.Len(t, entries, 1, "the private subdirectory is removed")
	})

	t.Run("MakeAssetsUsesPrivateSubdirectory", func(t *testing.T) {
		dir := t.TempDir()
		a, err := makeAssets(dir)
		require.NoError(t, err)

		b, err := makeAssets(dir)
		require.NoError(t, err)
		require.NotEqual(t, filepath.Dir(a.gradient), filepath.Dir(b.gradient))
		require.FileExists(t, a.anim)
		require.FileExists(t, b.anim)
	})
}
