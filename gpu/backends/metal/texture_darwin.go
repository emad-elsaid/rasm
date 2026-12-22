//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu"
)

type region struct{ X, Y, Z, Width, Height, Depth int }

type texture struct {
	id, sampler objc.ID
}

type imageKey struct {
	key    gpu.PixmapKey
	w, h   int
	format gpu.PixmapFormat
}
