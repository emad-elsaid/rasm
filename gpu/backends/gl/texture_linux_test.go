//go:build linux && !js

// Headless parity against the software raster; skips with the EGL diagnostic.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestBackend_DrawMesh(t *testing.T) {
	v := []gpu.MeshVertex{{Col: 0xffffffff}, {X: 8, Col: 0xffffffff}, {Y: 8, Col: 0xffffffff}}
	idx := []uint32{0, 1, 2}

	t.Run("DrawTimeGeneration", func(t *testing.T) {
		b := headlessBackend(t, Config{MaxTextures: 1})
		defer b.Close()

		id := gpu.TextureCreate(1, 1, []byte{255, 0, 0, 255}, 0)

		defer gpu.TextureFree(id)

		s := b.Sink()
		s.BeginFrame(16, 8)
		s.Mesh(v, idx, id, 0, 0, 0)
		require.True(t, gpu.TextureUpdate(id, 0, 0, 1, 1, []byte{0, 0, 255, 255}, 0))
		s.Mesh(v, idx, id, 0, 8, 0)
		require.NoError(t, s.EndFrame())

		px := make([]uint32, 16*8)

		require.NoError(t, b.ReadFrame(px))
		require.Equal(t, uint32(0xff0000), px[17]&0xffffff)
		require.Equal(t, uint32(0x0000ff), px[25]&0xffffff)
	})
	t.Run("BeyondDevice", func(t *testing.T) {
		b := headlessBackend(t, Config{})
		defer b.Close()

		id := gpu.TextureCreate(b.maxTexDim+1, 1, nil, 0)
		require.Positive(t, id)

		defer gpu.TextureFree(id)

		b.Sink().BeginFrame(8, 8)
		b.Sink().Mesh(v, idx, id, 0, 0, 0)
		require.Error(t, b.Sink().EndFrame())
		require.ErrorContains(t, b.Err(), "mesh texture")
		require.Empty(t, b.batch.Draws())
	})
}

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
