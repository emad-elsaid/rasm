// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// MeshVertex stores position, texture coordinates and straight-alpha color packed as 0xAABBGGRR.
type MeshVertex struct {
	X, Y float32 // position in pixels (before the mesh offset)
	U, V float32 // texture coordinates, 0..1 over the texture
	Col  uint32
}
