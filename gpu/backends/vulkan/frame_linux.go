//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Frame recording, the offscreen target, vertex buffer and readback.

package vulkan

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

type mappedBuffer struct {
	handle uint64
	memory uint64
	ptr    unsafe.Pointer
	size   int
}

func (m *mappedBuffer) pixels() []uint32 {
	return unsafe.Slice((*uint32)(m.ptr), m.size/4)
}

func (m *mappedBuffer) bytes() []byte {
	return unsafe.Slice((*byte)(m.ptr), m.size)
}

func containsRect(bounds, r [4]int) bool {
	if r[2] <= 0 || r[3] <= 0 || r[0] < bounds[0] || r[1] < bounds[1] {
		return false
	}

	return r[0] <= bounds[0]+bounds[2]-r[2] && r[1] <= bounds[1]+bounds[3]-r[3]
}

// A scissor bounds writes but never guarantees full coverage.
func drawBounds(draws []frame.Draw, full [4]int) [4]int {
	if len(draws) == 0 {
		return full
	}

	x, y, right, bottom := full[2], full[3], 0, 0

	for _, d := range draws {
		s := d.Scissor
		if s == full || !containsRect(full, s) {
			return full
		}

		x, y = min(x, s[0]), min(y, s[1])
		right, bottom = max(right, s[0]+s[2]), max(bottom, s[1]+s[3])
	}

	return [4]int{x, y, right - x, bottom - y}
}

func colorImageInfo(w, h int, format, usage uint32) imageCreateInfo {
	return imageCreateInfo{
		SType:         stImageCreateInfo,
		ImageType:     vkImageType2D,
		Format:        format,
		Extent:        extent3D{frame.Uint32(w), frame.Uint32(h), 1},
		MipLevels:     1,
		ArrayLayers:   1,
		Samples:       vkSampleCount1,
		Tiling:        vkImageTilingOptimal,
		Usage:         usage,
		SharingMode:   vkSharingModeExclusive,
		InitialLayout: vkImageLayoutUndefined,
	}
}

func colorViewInfo(image uint64, format uint32) imageViewCreateInfo {
	return imageViewCreateInfo{
		SType:    stImageViewCreateInfo,
		Image:    image,
		ViewType: vkImageViewType2D,
		Format:   format,
		SubresourceRange: imageSubresourceRange{
			AspectMask: vkImageAspectColor, LevelCount: 1, LayerCount: 1,
		},
	}
}

func deviceSize(n int) uint64 {
	if n < 0 {
		panic("vulkan: negative buffer size or offset")
	}

	return uint64(n)
}
