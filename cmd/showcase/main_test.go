// The footer's renderer line: attached backend, host, and fallbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/theme"
	"github.com/stretchr/testify/require"
)

func TestDemo_SetupTabs(t *testing.T) {
	d := &demo{app: app.NewAppWith("Themes", [2]int{1180, 840}, app.AppOpts{})}
	t.Cleanup(d.app.Close)
	d.setupTabs(5)
	d.app.RenderRaster(0, 0, true)

	first, next := d.app.Ctx.ThemeSnapshot(), &theme.LightTheme
	if first.PanelBack == next.PanelBack {
		next = &theme.DarkTheme
	}

	for _, want := range []*theme.Theme{next, first} {
		require.Equal(t, 1, d.app.Key("", "F12", 0, 0))
		d.app.KeyRelease("F12", 0)
		r := d.app.RenderRaster(0, 0, false)
		require.Equal(t, want.PanelBack, d.app.Ctx.ThemeSnapshot().PanelBack)
		require.Equal(t, uint32(want.RegionBg[0]), r.Pixels()[0]&255)
		if want.PanelBack == theme.LightTheme.PanelBack {
			require.Equal(t, "theme light", d.themeName.Text)
			ink := 0

			for y := d.status.Y; y < d.status.Y+d.status.H; y++ {
				for x := d.status.X; x < d.status.X+d.status.W; x++ {
					if r.Pixels()[y*r.Width()+x]&255 < 75 {
						ink++
					}
				}
			}
			require.Greater(t, ink, 20, "supporting text needs dark ink on the light footer")
		} else {
			require.Equal(t, "theme dark", d.themeName.Text)
		}
	}
}

func TestRendererText(t *testing.T) {
	tests := []struct {
		name         string
		plan, actual string
		host         string
		want         string
	}{
		{"vulkan attached", "vulkan", "vulkan", "wayland", "renderer: Vulkan · wayland"},
		{"gl attached", "gl", "gl", "x11", "renderer: GL · x11"},
		{"webgl attached", "webgl", "webgl", "wasm", "renderer: WebGL · wasm"},
		{"cpu only", "software", "software", "headless", "renderer: CPU · headless"},
		{"vulkan fell back to cpu", "vulkan", "software", "wayland", "renderer: CPU (fallback from Vulkan) · wayland"},
		{"vulkan fell back to gl", "vulkan", "gl", "x11", "renderer: GL (fallback from Vulkan) · x11"},
		{"gl fell back to cpu", "gl", "software", "x11", "renderer: CPU (fallback from GL) · x11"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, rendererText(tt.plan, tt.actual, tt.host))
		})
	}
}

func TestPlanRenderer(t *testing.T) {
	t.Run("forced wins over the host pick", func(t *testing.T) {
		t.Setenv("BUI_GPU", "gl")
		require.Equal(t, selection.GL, planRenderer())
	})
	t.Run("auto follows the host pick", func(t *testing.T) {
		t.Setenv("BUI_GPU", "")
		require.Equal(t, host.RendererName(), planRenderer())
	})
	t.Run("unknown falls back to the host pick", func(t *testing.T) {
		t.Setenv("BUI_GPU", "bogus")
		require.Equal(t, host.RendererName(), planRenderer())
	})
}
