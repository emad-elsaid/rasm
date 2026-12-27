// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"math"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Mesh and Mesh32 determine index width independently of the MeshIndex32 flag.
const (
	MeshIndex32 = 1 << 0
	MeshNearest = 1 << 1 // nearest-texel sampling (else bilinear)
)

// texSample samples the texture at (u, v), clamped to the edge, texel
// centers at +0.5 like the GPU samplers; out is 0..1 RGBA.
func texSample(t *Texture, u, v float32, nearest bool) (out [4]float32) {
	if nearest {
		x := scalar.Clamp(int(floorf(u*float32(t.w))), 0, t.w-1)
		y := scalar.Clamp(int(floorf(v*float32(t.h))), 0, t.h-1)

		p := t.rgba[(y*t.w+x)*4 : (y*t.w+x)*4+4]
		for k := range 4 {
			out[k] = float32(p[k]) * (1.0 / 255.0) // Multiply by a float32 reciprocal to preserve rounding.
		}

		return out
	}

	fx, fy := u*float32(t.w)-0.5, v*float32(t.h)-0.5
	flx, fly := floorf(fx), floorf(fy)
	ax, ay := fx-flx, fy-fly
	x0, x1 := scalar.Clamp(int(flx), 0, t.w-1), scalar.Clamp(int(flx)+1, 0, t.w-1)
	y0, y1 := scalar.Clamp(int(fly), 0, t.h-1), scalar.Clamp(int(fly)+1, 0, t.h-1)

	r0 := t.rgba[y0*t.w*4:]
	r1 := t.rgba[y1*t.w*4:]
	p00, p10 := r0[x0*4:], r0[x1*4:]
	p01, p11 := r1[x0*4:], r1[x1*4:]

	w00, w10 := (1-ax)*(1-ay), ax*(1-ay)

	w01, w11 := (1-ax)*ay, ax*ay
	for k := range 4 {
		out[k] = (float32(p00[k])*w00 + float32(p10[k])*w10 +
			float32(p01[k])*w01 + float32(p11[k])*w11) * (1.0 / 255.0)
	}

	return out
}

// putStraight writes a straight-alpha color (0..1) into a frame pixel.
func putStraight(keep bool, px *uint32, c *[4]float32) {
	a := c[3]
	if !(a > 0) {
		return
	}

	p := paintFrom(keepAlpha(keep), *c)
	if p.a >= 256 {
		*px = p.rgb
	} else if p.a > 0 {
		*px = blend(*px, p.rgb, uint32(p.a), keep)
	}
}

// colUnpack unpacks a 0xAABBGGRR vertex color into 0..1 RGBA.
func colUnpack(c uint32) [4]float32 {
	return [4]float32{
		float32(c&0xFF) * (1.0 / 255.0),
		float32((c>>8)&0xFF) * (1.0 / 255.0),
		float32((c>>16)&0xFF) * (1.0 / 255.0),
		float32(c>>24) * (1.0 / 255.0),
	}
}

// meshFx quantizes a vertex coordinate to 1/256 px (D3D subpixel precision).
func meshFx(v float32) int64 {
	v = scalar.Clamp(v, -1e6, 1e6)

	return int64(floorf(v*256 + 0.5))
}

func meshFlatColor(vertex *MeshVertex, t *Texture, flatUV, nearest bool, color [4]float32) (texel, shaded [4]float32) {
	tflat := [4]float32{1, 1, 1, 1} // the texel when uv is constant
	if flatUV && t != nil {
		tflat = texSample(t, vertex.U, vertex.V, nearest)
	}

	var flat [4]float32

	for k := range 4 {
		flat[k] = color[k] * tflat[k]
	}

	return tflat, flat
}

func meshBounds(axis [3]int64, lo, hi int) (start, end int) {
	mn, mx := min(axis[0], axis[1], axis[2]), max(axis[0], axis[1], axis[2])

	return max(int((mn-128+255)>>8), lo), min(int((mx-128)>>8)+1, hi)
}

func meshEdges(xs, ys [3]int64, x0, y0 int) (stepX, stepY, initial, edgeBias [3]int64) {
	// edge k runs from vertex k+1 to k+2 (opposite vertex k): E > 0 inside.
	// Top-left rule: an edge owns its pixels when it is a top edge
	// (horizontal, running right) or a left edge (running up).
	var (
		A, B, E0 [3]int64
		bias     [3]int64
	)

	px0, py0 := int64(x0)*256+128, int64(y0)*256+128

	for k := range 3 {
		a, b := (k+1)%3, (k+2)%3
		dx, dy := xs[b]-xs[a], ys[b]-ys[a]

		A[k] = -dy * 256 // per pixel step in x
		B[k] = dx * 256  // per pixel step in y
		E0[k] = dx*(py0-ys[a]) - dy*(px0-xs[a])

		topLeft := (dy == 0 && dx > 0) || dy < 0

		if topLeft {
			bias[k] = 0
		} else {
			bias[k] = -1
		}
	}

	return A, B, E0, bias
}

func meshColor(
	v [3]*MeshVertex,
	col [3][4]float32,
	t *Texture,
	tflat [4]float32,
	nearest, flatCol, flatUV bool,
	e0, e1 int64,
	inv float64,
) [4]float32 {
	l0 := float32(float64(e0) * inv)
	l1 := float32(float64(e1) * inv)
	l2 := 1 - l0 - l1

	var c [4]float32

	if flatCol {
		c = col[0]
	} else {
		for k := range 4 {
			c[k] = col[0][k]*l0 + col[1][k]*l1 + col[2][k]*l2
		}
	}

	if flatUV {
		for k := range 4 {
			c[k] *= tflat[k]
		}
	} else {
		tx := texSample(t, v[0].U*l0+v[1].U*l1+v[2].U*l2,
			v[0].V*l0+v[1].V*l1+v[2].V*l2, nearest)
		for k := range 4 {
			c[k] *= tx[k]
		}
	}

	return c
}

func meshIndexed[I uint16 | uint32](
	r *Raster,
	vtx []MeshVertex,
	idx []I,
	tex *Texture,
	flags int,
	clip *[4]float32,
	ox, oy float32,
) {
	if len(vtx) == 0 || len(idx) < 3 {
		return
	}

	cx0, cy0, cx1, cy1 := r.meshClip(clip, ox, oy)
	if cx0 >= cx1 || cy0 >= cy1 {
		return
	}

	t := meshTex(tex)
	nearest := flags&MeshNearest != 0

	for i := 0; i+2 < len(idx); i += 3 {
		a, b, c := clampIndex(uint64(idx[i])), clampIndex(uint64(idx[i+1])), clampIndex(uint64(idx[i+2]))
		if a >= len(vtx) || b >= len(vtx) || c >= len(vtx) {
			continue
		}

		r.meshTriangle(&vtx[a], &vtx[b], &vtx[c], ox, oy, t, nearest, cx0, cy0, cx1, cy1, r.alpha != 0)
	}
}

// clampIndex converts a vertex index without wrapping negative on 32-bit
// targets: an index past MaxInt stays out of range of every slice.
func clampIndex(v uint64) int {
	return int(min(v, uint64(math.MaxInt)))
}

func meshTex(t *Texture) *Texture {
	if t != nil && t.rgba == nil {
		return nil
	}

	return t
}
