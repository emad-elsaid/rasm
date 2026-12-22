// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/gpu"
)

type shaderState struct {
	cache gpu.ShaderCache
	rgba  []byte
	image gpu.Pixmap
}
