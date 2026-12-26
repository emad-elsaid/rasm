// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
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

// RendererCandidates lists the Win32 renderers in priority order.
func RendererCandidates() []selection.RendererOption {
	return selection.Candidates(selection.Win32, "")
}
