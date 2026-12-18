//go:build live

// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/stretchr/testify/require"
)

func TestBuildScene(t *testing.T) {
	t.Setenv("BUI_GPU", "software") // the test samples raster pixels
	require.True(t, host.Supported(), "live desktop required")
	kit.SetAnimations(false)
	s := buildScene()
	ctx := kit.NewContext(s.root)
	win, err := host.NewWindow("bui-go regions test", ctx, 760, 520)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()
	win.Show()
	win.RenderNow()
	require.GreaterOrEqual(t, win.Frames(), 1)
	hh := int(26*kit.Scale() + 0.5)
	require.Equal(t, kit.R(0, 0, 760, hh), kit.R(s.header.X, s.header.Y, s.header.W, s.header.H))
	require.Greater(t, s.sidebar.W, 0)
	require.Greater(t, s.frame.W, 0)
	require.Greater(t, s.canvas.H, 0)

	theme := kit.ActiveTheme()
	require.True(t, demoutil.Near(demoutil.Px(win.Raster(), 5, 5), theme.AreaHeader, 2))
	require.True(t, demoutil.Near(demoutil.Px(win.Raster(), s.sidebar.X+s.sidebar.W-2, s.sidebar.Y+2),
		theme.TabsBg, 2))
	require.True(t, demoutil.Near(demoutil.Px(win.Raster(), s.frame.X+s.frame.W/2, s.frame.Y+4),
		theme.PanelHeader, 2))
}
