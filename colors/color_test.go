// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestColor_Hex(t *testing.T) {
	require.Equal(t, "#FF800A", Color{1, 0.5, 10.0 / 255, 0}.Hex())
}

func TestColor3(t *testing.T) {
	require.Equal(t, Color{0.1, 0.2, 0.3, 1}, Color3(0.1, 0.2, 0.3))
}

func TestColorOf(t *testing.T) {
	require.Equal(t, Color{}, ColorOf(nil))

	c := color.NRGBA{R: 240, G: 120, B: 60, A: 128}
	require.Equal(t, c, ColorOf(c).NRGBA())
}
