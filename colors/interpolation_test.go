// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLerpNRGBA(t *testing.T) {
	a := color.NRGBA{255, 0, 127, 0}
	b := color.NRGBA{0, 127, 127, 255}
	require.Equal(t, a, LerpNRGBA(a, b, 0))
	require.Equal(t, b, LerpNRGBA(a, b, 1))
	require.Equal(t, color.NRGBA{128, 64, 127, 128}, LerpNRGBA(a, b, 0.5))
}

func TestLerp(t *testing.T) {
	a := Color{0, 0.5, 1, 1}
	b := Color{1, 0.5, 0, 0}
	require.Equal(t, [4]float32{0.25, 0.5, 0.75, 0.75}, Lerp(a, b, 0.25))
}
