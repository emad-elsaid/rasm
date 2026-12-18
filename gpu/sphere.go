// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

type sphereLighting struct {
	light, half [3]float32
	rgba        [4]float32
}

func newSphereLighting(light [3]float32, rgba [4]float32) sphereLighting {
	length := sqrtf(light[0]*light[0] + light[1]*light[1] + light[2]*light[2])
	if length > 0 {
		light[0] /= length
		light[1] /= length
		light[2] /= length
	} else {
		light[2] = 1
	}

	half := [3]float32{light[0], light[1], light[2] + 1}
	length = sqrtf(half[0]*half[0] + half[1]*half[1] + half[2]*half[2])
	if length > 0 {
		half[0] /= length
		half[1] /= length
		half[2] /= length
	}

	return sphereLighting{light: light, half: half, rgba: rgba}
}

func (s *sphereLighting) shade(nx, ny, d2 float32) [4]float32 {
	nz := sqrtf(fmaxf(0, 1-d2))
	diff := fmaxf(0, nx*s.light[0]+ny*s.light[1]+nz*s.light[2])
	spec := fmaxf(0, nx*s.half[0]+ny*s.half[1]+nz*s.half[2])
	spec *= spec
	spec *= spec
	spec = spec * spec * spec * spec // ^16

	c := s.rgba
	for k := range 3 {
		c[k] = c[k]*(0.12+0.88*diff) + 0.6*spec
	}

	return c
}
