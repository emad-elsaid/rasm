//go:build live

// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/stretchr/testify/require"
)

func TestBuildScene(t *testing.T) {
	t.Setenv("RASM_GPU", "software") // the test samples raster pixels
	require.True(t, host.Supported(), "live desktop required")

	s := buildScene()
	ctx := rasm.NewContext(s.root)
	ctx.SetAnimations(false)

	win, err := host.NewWindow("Rasm regions test", ctx, 760, 520)
	require.NoError(t, err)
	require.NotNil(t, win)

	defer win.Free()

	win.Show()
	require.NoError(t, win.RenderNow())
	require.GreaterOrEqual(t, win.Frames(), 1)

	hh := int(26*ctx.Scale() + 0.5)
	side, frame := s.sidebar.Box(), s.frame.Box()
	require.Equal(t, rasm.Pixels(0, 0, 760, hh), s.header.Box().Pixels())
	require.Positive(t, side.W)
	require.Positive(t, frame.W)
	require.Positive(t, s.canvas.Box().H)

	theme := ctx.ThemeSnapshot()
	require.True(t, demoutil.Near(demoutil.Px(win.Raster(), 5, 5), theme.AreaHeader, 2))
	require.True(t, demoutil.Near(demoutil.Px(win.Raster(), side.X+side.W-2, side.Y+2),
		theme.TabsBg, 2))
	require.True(t, demoutil.Near(demoutil.Px(win.Raster(), frame.X+frame.W/2, frame.Y+4),
		theme.PanelHeader, 2))
}
