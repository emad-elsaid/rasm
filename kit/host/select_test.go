//go:build linux && live

// The host bundle's automatic choice and its Go overrides.
// SPDX-License-Identifier: GPL-3.0-or-later
package host

import (
	"os"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/wayland"
	"github.com/emad-elsaid/bui-go/kit/host/x11"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestSupported(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Fatal("no Wayland display")
	}
	clearOverrides(t)
	t.Setenv("BUI_HOST", "")
	require.True(t, Supported())
	win, err := NewWindow("bundle test", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()
	_, ok := win.(*wayland.Window)
	require.True(t, ok, "a Wayland session uses the native host")

	t.Setenv("BUI_HOST", "x11")
	if os.Getenv("DISPLAY") == "" || !x11.Supported() {
		t.Fatal("no X11 display for the override")
	}
	require.True(t, Supported())
	win2, err := NewWindow("bundle x11", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.NoError(t, err)
	defer win2.Free()
	_, ok = win2.(*x11.Window)
	require.True(t, ok, "BUI_HOST=x11 overrides")
}
