// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"weak"

	"github.com/emad-elsaid/rasm/gpu"
)

// MeshKey distinguishes sampling modes without keeping mesh textures alive.
type MeshKey struct {
	ID      weak.Pointer[gpu.Texture]
	Nearest bool
}
