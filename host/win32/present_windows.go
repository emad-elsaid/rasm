// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"github.com/emad-elsaid/rasm/gpu/backends/d3d11"
	"github.com/emad-elsaid/rasm/host/selection"
)

type bitmapHeader struct {
	size                                            uint32
	width, height                                   int32
	planes, bits                                    uint16
	compression, bytes, xppm, yppm, used, important uint32
}

type paintStruct struct {
	dc                   uintptr
	erase                int32
	dirty                rect
	restore, incremental int32
	reserved             [32]byte
}

// RendererCandidates prefers Direct3D 11 when its system libraries are available.
func RendererCandidates() []selection.RendererOption {
	return []selection.RendererOption{
		{Name: selection.D3D11, Available: d3d11.Available()},
		{Name: selection.Software, Available: true},
	}
}
