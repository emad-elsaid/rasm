//go:build linux && !js

// Window-surface setup and teardown without a live window; skips when no
// EGL context exists.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestWindowSurfaceLifecycle checks the surface contract on a headless
// backend: nothing attached, readback and present refuse, detach is a no-op
// and an attach without a window fails.
func TestWindowSurfaceLifecycle(t *testing.T) {
	back, err := NewWithConfig(Config{Width: 16, Height: 16})
	if err != nil {
		t.Skipf("no native GL context: %v", err)
	}
	defer back.Close()
	require.False(t, back.SurfaceAttached())

	got := make([]uint32, 16*16)
	require.ErrorIs(t, back.Present(), ErrNoWindowSurface)
	require.ErrorIs(t, back.ReadSurfacePixels(got), ErrNoWindowSurface)
	require.Error(t, back.AttachWindow(0, 0, 16, 16), "no window on a headless display")

	back.Detach()
	require.False(t, back.SurfaceAttached())
	require.ErrorIs(t, back.Present(), ErrNoWindowSurface)
}

// TestWindowSurfaceRequiresX11Display rejects an attach when the backend was
// created on a headless EGL display.
func TestWindowSurfaceRequiresX11Display(t *testing.T) {
	back, err := NewWithConfig(Config{Width: 16, Height: 16})
	if err != nil {
		t.Skipf("no native GL context: %v", err)
	}
	defer back.Close()
	require.ErrorIs(t, back.AttachWindow(0, 1, 16, 16), ErrNoWindowSurface)
	require.False(t, back.SurfaceAttached())
}
