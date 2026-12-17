//go:build linux && !js

// Headless parity against the software raster; skips with the EGL diagnostic.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestBackend_ImageSlot(t *testing.T) {
	back, err := NewWithConfig(Config{})
	if err != nil {
		t.Skipf("no native GL context: %v", err)
	}
	defer back.Close()
	img := &gpu.Pixmap{W: back.maxTexDim + 1, H: 1, Key: 9}
	require.Equal(t, -1, back.imageSlot(img, 0))
	require.NoError(t, back.err)
}
