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

func TestBackend_UploadError(t *testing.T) {
	b := headlessBackend(t, Config{Width: parityW, Height: parityH})
	defer b.Close()
	parityScene(b.Sink())
	getError := b.gl.getError
	b.gl.getError = func() uint32 { return 0x0502 }
	err := b.uploadError("test", func() { t.Fatal("upload should not run") })
	b.gl.getError = getError
	require.ErrorContains(t, err, "0x0502")
	px := make([]uint32, parityW*parityH)
	require.ErrorIs(t, b.ReadFrame(px), err)

	parityScene(b.Sink())
	require.NoError(t, b.ReadFrame(px))
}
