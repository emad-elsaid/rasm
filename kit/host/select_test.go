//go:build linux

// The host bundle's automatic choice and its Go overrides.
// SPDX-License-Identifier: GPL-3.0-or-later
package host

import (
	"os"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/host/wayland"
	"github.com/emad-elsaid/bui-go/kit/host/x11"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestHostName(t *testing.T) {
	clearOverrides(t)
	t.Setenv("BUI_HOST", "")
	t.Setenv(selection.RendererEnv, "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	require.Equal(t, selection.Headless, HostName())
	require.Equal(t, selection.Headless, HostName())

	sel, err := Selected()
	require.NoError(t, err)
	require.Equal(t, selection.Headless, sel.Host.Name)
	require.Equal(t, selection.Software, sel.Renderer.Name)
	require.Equal(t, selection.Software, RendererName())
}

func TestSetHost(t *testing.T) {
	t.Run("SetHostForcesHeadless", func(t *testing.T) {
		clearOverrides(t)
		require.NoError(t, SetHost("headless"))
		require.Equal(t, selection.Headless, HostName())
		require.Equal(t, selection.Headless, HostName())
	})

	t.Run("SetHostUnknownFails", func(t *testing.T) {
		clearOverrides(t)
		require.ErrorIs(t, SetHost("qnx"), selection.ErrUnknownHost)
	})
}

func TestRendererCandidates(t *testing.T) {
	clearOverrides(t)
	t.Setenv("BUI_HOST", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	cands := RendererCandidates()
	require.Len(t, cands, 1)
	require.Equal(t, selection.Software, cands[0].Name)
	require.True(t, cands[0].Available)
	require.Equal(t, selection.Software, RendererName())
}

func TestSetRenderer(t *testing.T) {
	clearOverrides(t)
	require.NoError(t, SetHost("headless"))
	require.NoError(t, SetRenderer("software"))
	require.Equal(t, selection.Software, RendererName())
	require.ErrorIs(t, SetRenderer("vulkan"), selection.ErrRendererUnsupported)
}

func TestSupported(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no Wayland display")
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
		t.Skip("no X11 display for the override")
	}
	require.True(t, Supported())
	win2, err := NewWindow("bundle x11", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.NoError(t, err)
	defer win2.Free()
	_, ok = win2.(*x11.Window)
	require.True(t, ok, "BUI_HOST=x11 overrides")
}
