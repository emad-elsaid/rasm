// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestNewHeadlessSurface(t *testing.T) {
	s := NewHeadlessSurface(10, 20)
	w, h := s.Size()
	require.Equal(t, 10, w)
	require.Equal(t, 20, h)

	s.Resize(30, 40)
	require.Equal(t, 30, func() int {
		w, _ := s.Size()

		return w
	}())

	r := gpu.NewRaster(30, 40)
	require.NoError(t, s.Present(nil, r))
	require.Same(t, r, s.Raster())
	require.Equal(t, 1, s.Frames())

	s.Close()
	require.Nil(t, s.Raster())
}
