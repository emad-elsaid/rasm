//go:build linux && !android

// The host bundle's automatic choice and its Go overrides.
// SPDX-License-Identifier: GPL-3.0-or-later
package host

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func clearOverrides(t testing.TB) {
	t.Helper()
	require.NoError(t, SetHost(selection.Auto))
	require.NoError(t, SetRenderer(selection.Auto))
	t.Cleanup(func() {
		_ = SetHost(selection.Auto)
		_ = SetRenderer(selection.Auto)
	})
}

func TestHostCandidates(t *testing.T) {
	clearOverrides(t)
	t.Setenv("BUI_HOST", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")

	cands := hostCandidates()
	require.Len(t, cands, 3)
	require.Equal(t, selection.Wayland, cands[0].Name)
	require.False(t, cands[0].Available)
	require.Equal(t, selection.X11, cands[1].Name)
	require.False(t, cands[1].Available)
	require.Equal(t, selection.Headless, cands[2].Name)
	require.True(t, cands[2].Available)
}

func TestNewWindow(t *testing.T) {
	clearOverrides(t)
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()

	for _, tc := range []struct {
		name string
		want error
	}{
		{"headless", kit.ErrNoHost},
		{"invalid", selection.ErrUnknownHost},
		{"wayland", selection.ErrHostUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("BUI_HOST", tc.name)
			window, err := NewWindow("test", ctx, 10, 10)
			require.Nil(t, window)
			require.ErrorIs(t, err, tc.want)
		})
	}
}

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
