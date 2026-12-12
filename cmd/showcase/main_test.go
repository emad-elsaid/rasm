// The footer's renderer line: attached backend, host, and fallbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/stretchr/testify/require"
)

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
