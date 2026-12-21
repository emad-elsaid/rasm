//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later
package livelock

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAcquireIn(t *testing.T) {
	t.Run("AcquireWarnsWhenLockCannotBeOpened", func(t *testing.T) {
		var warn bytes.Buffer

		release := acquireIn(filepath.Join(t.TempDir(), "missing"), "x.lock", &warn)
		require.Contains(t, warn.String(), "not serialized")
		release()
	})

	t.Run("AcquireSerializesAndReleases", func(t *testing.T) {
		var warn bytes.Buffer

		dir := t.TempDir()
		acquireIn(dir, "x.lock", &warn)()
		acquireIn(dir, "x.lock", &warn)()
		require.Empty(t, warn.String())
	})

	t.Run("AcquireRefusesASymlinkedLockFile", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "victim")
		require.NoError(t, os.WriteFile(target, []byte("keep"), 0o600))
		require.NoError(t, os.Symlink(target, filepath.Join(dir, "x.lock")))

		var warn bytes.Buffer

		acquireIn(dir, "x.lock", &warn)()
		require.Contains(t, warn.String(), "not serialized")
	})
}

func TestAcquire(t *testing.T) {
	var warn bytes.Buffer

	dir := t.TempDir()
	releaseFirst := acquireIn(dir, "x.lock", &warn)
	got := make(chan func())

	go func() { got <- acquireIn(dir, "x.lock", &warn) }()

	select {
	case <-got:
		t.Fatal("second Acquire returned while the first lock was held")
	case <-time.After(200 * time.Millisecond):
	}

	releaseFirst()

	select {
	case releaseSecond := <-got:
		releaseSecond()
	case <-time.After(5 * time.Second):
		t.Fatal("second Acquire never returned after release")
	}

	require.Empty(t, warn.String())
}
