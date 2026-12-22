// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the CSS font string and metric fallbacks.

package webgl

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestCssFont(t *testing.T) {
	require.Equal(t, "16px sans-serif", cssFont("", 0, 16))
	require.Equal(t, "bold 16px Inter", cssFont("Inter", gpu.FontBold, 16))
	require.Equal(t, "italic bold 12.5px Inter, sans-serif",
		cssFont("Inter, sans-serif", gpu.FontBold|gpu.FontItalic, 12.5))
	require.Equal(t, "16px Inter", cssFont("Inter", 8, 16), "unknown flags are ignored")
}

func TestFontBox(t *testing.T) {
	up, down := fontBox(10, 3, 20)
	require.InDelta(t, 10, up, 0)
	require.InDelta(t, 3, down, 0)

	up, down = fontBox(0, 0, 20)
	require.InDelta(t, 16, up, 0)
	require.InDelta(t, 4, down, 0)
}
