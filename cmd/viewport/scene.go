//go:build linux || windows || (darwin && !ios) || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	_ "embed"

	"github.com/emad-elsaid/rasm/gpu"
)

type renderer interface {
	draw(ctx gpu.Context, cam camera) error
	close()
}

type camera struct {
	rotation [4]float32
	scale    [2]float32
	_        [2]float32
}

const stride = 12

//go:embed suzanne.bin
var mesh string // shared: immutable Suzanne triangles from Blender 4.3 (© 2023 Blender Authors, GPL-2.0-or-later).
