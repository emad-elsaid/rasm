//go:build linux || windows || (darwin && !ios) || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	_ "embed"
	"math"

	"github.com/emad-elsaid/bui-go/gpu"
)

type renderer interface {
	draw(gpu.Context, camera) error
	close()
}

type camera struct {
	rotation [4]float32
	scale    [2]float32
	_        [2]float32
}

//go:embed suzanne.bin
var mesh string // shared: immutable Suzanne triangles from Blender 4.3 (© 2023 Blender Authors, GPL-2.0-or-later).

const stride = 12

func (v *viewport) camera(w, h int) camera {
	size := v.zoom * min(2.8*float32(w), 3.45*float32(h))
	sy, cy := math.Sincos(float64(v.yaw))
	sp, cp := math.Sincos(float64(v.pitch))

	return camera{
		rotation: [4]float32{float32(cy), float32(cp), float32(sy), float32(sp)},
		scale:    [2]float32{size / float32(w), size / float32(h)},
	}
}
