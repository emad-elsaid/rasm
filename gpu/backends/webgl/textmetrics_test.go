// Tests for the CSS font string and metric fallbacks.
// SPDX-License-Identifier: GPL-3.0-or-later
package webgl

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestCSSFont(t *testing.T) {
	require.Equal(t, "16px sans-serif", cssFont("", 0, 16))
	require.Equal(t, "bold 16px Inter", cssFont("Inter", gpu.FontBold, 16))
	require.Equal(t, "italic bold 12.5px Inter, sans-serif",
		cssFont("Inter, sans-serif", gpu.FontBold|gpu.FontItalic, 12.5))
	require.Equal(t, "16px Inter", cssFont("Inter", 8, 16), "unknown flags are ignored")
}

func TestFontBoxFallbacks(t *testing.T) {
	up, down := fontBox(10, 3, 20)
	require.Equal(t, float32(10), up)
	require.Equal(t, float32(3), down)
	up, down = fontBox(0, 0, 20)
	require.Equal(t, float32(16), up)
	require.Equal(t, float32(4), down)
}
