//go:build linux && !android

// SPDX-License-Identifier: GPL-3.0-or-later

// The host bundle's automatic choice and its Go overrides.

package host

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestHostCandidates(t *testing.T) {
	t.Setenv("RASM_HOST", "")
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
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")

	ctx := rasm.NewContext(rasm.Init(&column.Column{}))

	defer ctx.Free()

	for _, tc := range []struct {
		name string
		want error
	}{
		{"headless", rasm.ErrNoHost},
		{"invalid", selection.ErrUnknownHost},
		{"wayland", selection.ErrHostUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RASM_HOST", tc.name)

			window, err := NewWindow("test", ctx, 10, 10)
			require.Nil(t, window)
			require.ErrorIs(t, err, tc.want)

			window, err = Options{Host: "headless"}.NewWindow("test", ctx, 10, 10)
			require.Nil(t, window)
			require.ErrorIs(t, err, rasm.ErrNoHost)
		})
	}
}

func TestName(t *testing.T) {
	t.Setenv("RASM_HOST", "")
	t.Setenv(selection.RendererEnv, "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	require.Equal(t, selection.Headless, Name())

	sel, err := Selected()
	require.NoError(t, err)
	require.Equal(t, selection.Headless, sel.Host.Name)
	require.Equal(t, selection.Software, sel.Renderer.Name)
	require.Equal(t, selection.Software, RendererName())
}

func TestOptions_Selected(t *testing.T) {
	t.Setenv(selection.HostEnv, "qnx")
	t.Setenv(selection.RendererEnv, "vulkan")

	opts := Options{Host: "none", Renderer: "auto"}
	sel, err := opts.Selected()
	require.NoError(t, err)
	require.Equal(t, selection.Headless, sel.Host.Name)
	require.Equal(t, selection.Software, sel.Renderer.Name)
	require.Equal(t, selection.Auto, sel.Renderer.Mode)

	_, err = Options{Host: "headless"}.Selected()
	require.ErrorIs(t, err, selection.ErrRendererUnsupported)

	_, err = Selected()
	require.ErrorIs(t, err, selection.ErrUnknownHost)
}

func TestRendererCandidates(t *testing.T) {
	t.Setenv("RASM_HOST", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")

	cands := RendererCandidates()
	require.Len(t, cands, 1)
	require.Equal(t, selection.Software, cands[0].Name)
	require.True(t, cands[0].Available)
	require.Equal(t, selection.Software, RendererName())
}
