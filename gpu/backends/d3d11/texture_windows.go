// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"github.com/emad-elsaid/rasm/gpu"
)

type texture struct{ view, sampler *object }

type page struct {
	resource, view *object
	slot           int
}

type imageKey struct {
	key    gpu.PixmapKey
	w, h   int
	format gpu.PixmapFormat
}
