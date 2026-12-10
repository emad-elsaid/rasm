//go:build linux

// The host bundle's Wayland/X11 choice.
// SPDX-License-Identifier: GPL-3.0-or-later
package host

import (
	"os"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/wayland"
	"github.com/emad-elsaid/bui-go/kit/host/x11"
	"github.com/stretchr/testify/require"
)

func TestUseWaylandOverride(t *testing.T) {
	t.Setenv("BUI_HOST", "wayland")
	require.True(t, useWayland(), "BUI_HOST=wayland")
	t.Setenv("BUI_HOST", "x11")
	require.False(t, useWayland())
	t.Setenv("BUI_HOST", "xlib")
	require.False(t, useWayland())
	t.Setenv("BUI_HOST", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	require.False(t, useWayland(), "no Wayland display")
}

func TestBundlePrefersWaylandLive(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no Wayland display")
	}
	t.Setenv("BUI_HOST", "")
	require.True(t, kit.Supported())
	win, err := kit.NewWindow("bundle test", kit.NewContext(kit.NewNode("column")), 32, 32)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()
	_, ok := win.(*wayland.Window)
	require.True(t, ok, "a Wayland session uses the native host")

	t.Setenv("BUI_HOST", "x11")
	if os.Getenv("DISPLAY") == "" || !x11.Supported() {
		t.Skip("no X11 display for the override")
	}
	require.True(t, kit.Supported())
	win2, err := kit.NewWindow("bundle x11", kit.NewContext(kit.NewNode("column")), 32, 32)
	require.NoError(t, err)
	defer win2.Free()
	_, ok = win2.(*x11.Window)
	require.True(t, ok, "BUI_HOST=x11 overrides")
}
