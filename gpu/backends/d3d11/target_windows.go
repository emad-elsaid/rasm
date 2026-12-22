// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

const (
	rgba8 = 28
	bgra8 = 87
)

type textureDesc struct {
	width, height, mips, layers, format, samples, quality uint32
	usage, bind, cpu, misc                                uint32
}

type mapping struct {
	data         unsafe.Pointer
	pitch, depth uint32
}

func surfaceDesc(w, h int, format uint32) textureDesc {
	return textureDesc{width: frame.Uint32(w), height: frame.Uint32(h), mips: 1, layers: 1, format: format, samples: 1}
}
