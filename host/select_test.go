//go:build linux && live

// SPDX-License-Identifier: GPL-3.0-or-later

// The host bundle's automatic choice and its Go overrides.

package host

import (
	"os"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/wayland"
	"github.com/emad-elsaid/rasm/host/x11"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestSupported(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Fatal("no Wayland display")
	}

	t.Setenv("RASM_HOST", "")
	require.True(t, Supported())

	open := Options{}.WindowFactory()
	win, err := open("bundle test", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32)
	require.NoError(t, err)
	require.NotNil(t, win)

	defer win.Free()

	_, ok := win.(*wayland.Window)
	require.True(t, ok, "a Wayland session uses the native host")

	if os.Getenv("DISPLAY") == "" || !x11.Supported() {
		t.Fatal("no X11 display for the override")
	}

	opts := Options{Host: "x11", Renderer: "software"}
	t.Setenv("RASM_GPU", "invalid")
	win2, err := opts.NewWindow("bundle x11", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32)
	require.NoError(t, err)

	defer win2.Free()

	xw, ok := win2.(*x11.Window)
	require.True(t, ok)
	require.NoError(t, xw.SetGPU(false))
	require.NoError(t, xw.SetGPU(true))
	require.Equal(t, "software", xw.RendererName())
	require.Equal(t, "wayland", Name())

	t.Setenv("RASM_HOST", "headless")
	t.Setenv("RASM_GPU", "software")
	child, err := open("child", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32)
	require.NoError(t, err)

	defer child.Free()

	require.IsType(t, win, child)
}
