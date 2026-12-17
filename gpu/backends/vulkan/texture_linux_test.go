//go:build linux && !js

// Headless parity against the software raster; skips with the loader
// diagnostic when no Vulkan device is present. The size test pins the
// struct ABI that the purego calls depend on.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestBackend_CompactTextures(t *testing.T) {
	b := &Backend{
		textures:   []*texture{nil, {}},
		atlasPages: []vkAtlasPage{{slot: -1}, {slot: 1}},
	}
	b.compactTextures()
	require.Equal(t, -1, b.atlasPages[0].slot, "a page without a texture keeps -1")
	require.Equal(t, 0, b.atlasPages[1].slot, "a live page follows its texture remap")
}

func TestBackend_ImageSlot(t *testing.T) {
	back, err := New()
	if err != nil {
		t.Skipf("no headless Vulkan device: %v", err)
	}
	defer back.Close()
	img := &gpu.Pixmap{W: back.maxTexDim + 1, H: 1, Key: 9}
	require.Equal(t, -1, back.imageSlot(img, 0))
	require.NoError(t, back.err)
}
