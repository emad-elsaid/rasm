// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

func (r *Raster) streamImage(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	if img == nil || img.W <= 0 || img.H <= 0 || !(alpha > 0) {
		return
	}

	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}

	if !r.emitClip() {
		return
	}

	if f := sinkFunc(r.sink); f == nil || f.ImageFunc != nil {
		r.sink.Image(x, y, w, h, img, src, alpha, flags)

		return
	}

	if !pixmapStorageOK(img) {
		return // the CPU draws nothing from short storage
	}

	c, ok := fallbackColor(img, src)
	if !ok {
		return
	}

	c[3] = clampf(c[3]*alpha, 0, 1)
	if c[3] <= 0 {
		return
	}

	b := r.takeBatch()
	b.quad(vec2{x, y}, vec2{x + w, y}, vec2{x + w, y + h}, vec2{x, y + h}, c)
	r.emitBatch(&b)
}

func fallbackColor(img *Pixmap, src *[4]float32) ([4]float32, bool) {
	sx, sy, sw, sh := 0, 0, img.W, img.H
	if src != nil {
		sx = min(max(int(src[0]), 0), img.W)
		sy = min(max(int(src[1]), 0), img.H)
		sw = min(max(int(src[2]), 0), img.W-sx)
		sh = min(max(int(src[3]), 0), img.H-sy)
	}

	var c [4]float32

	if img.Format == PixmapARGB {
		if img.PX == nil || sw <= 0 || sh <= 0 {
			return [4]float32{}, false // the CPU draws nothing without pixels
		}

		var sr, sg, sb, sa uint64

		n := 0
		stepX := max(1, sw/16)

		stepY := max(1, sh/16)
		for py := sy; py < sy+sh; py += stepY {
			for px := sx; px < sx+sw; px += stepX {
				v := img.PX[py*img.W+px]
				a := uint64(v >> 24)

				sr += uint64((v>>16)&0xFF) << 8
				sg += uint64((v>>8)&0xFF) << 8
				sb += uint64(v&0xFF) << 8
				sa += a
				n++
			}
		}

		if n == 0 || sa == 0 { // fully transparent: nothing to emit
			return [4]float32{}, false
		}

		c[0] = clampf(float32((sr+sa/2)/sa)/255, 0, 1)
		c[1] = clampf(float32((sg+sa/2)/sa)/255, 0, 1)
		c[2] = clampf(float32((sb+sa/2)/sa)/255, 0, 1)
		c[3] = float32(sa/uint64(n)) / 255
	} else {
		c = [4]float32{0.5, 0.5, 0.5, 1} // NV12 placeholder without an Image sink
	}

	return c, true
}

func (r *Raster) streamMesh(vtx []MeshVertex, idx []uint16, tex *Texture, flags int, clip *[4]float32, ox, oy float32) {
	r.streamMeshIdx(vtx, len(idx), func(i int) int { return int(idx[i]) }, tex, flags, clip, ox, oy)
}

func (r *Raster) streamMesh32(
	vtx []MeshVertex,
	idx []uint32,
	tex *Texture,
	flags int,
	clip *[4]float32,
	ox, oy float32,
) {
	r.streamMeshIdx(vtx, len(idx), func(i int) int { return clampIndex(uint64(idx[i])) }, tex, flags, clip, ox, oy)
}

// streamMeshIdx emits a mesh through the sink: the textured path uses the
// Mesh extension (texture, UVs, flags), untextured meshes keep the plain
// triangle list.
func (r *Raster) streamMeshIdx(vtx []MeshVertex, n int, at func(int) int,
	tex *Texture, flags int, clip *[4]float32, ox, oy float32,
) {
	if len(vtx) == 0 || n < 3 || r.sink == nil {
		return
	}

	t := meshTex(tex)
	f := sinkFunc(r.sink)
	textured := t != nil && (f == nil || f.MeshFunc != nil)
	cx0, cy0, cx1, cy1 := r.meshClip(clip, ox, oy)

	if cx0 >= cx1 || cy0 >= cy1 {
		return
	}

	state := r.stream
	if clip != nil {
		if !r.setSinkScissor([4]int{cx0, cy0, cx1 - cx0, cy1 - cy0}) {
			return
		}
	} else if !r.emitClip() {
		return
	}

	if textured {
		ids := meshIndices(len(vtx), n, at)
		if len(ids) >= 3 {
			r.sink.Mesh(vtx, ids, tex, flags, ox, oy)
		}
	} else {
		b := r.takeBatch()

		for i := 0; i+2 < n; i += 3 {
			a, c, d := at(i), at(i+1), at(i+2)
			if a >= len(vtx) || c >= len(vtx) || d >= len(vtx) {
				continue
			}

			va, vc, vd := vtx[a], vtx[c], vtx[d]
			b.tri(vec2{va.X + ox, va.Y + oy}, vec2{vc.X + ox, vc.Y + oy},
				vec2{vd.X + ox, vd.Y + oy}, colUnpack(va.Col), colUnpack(vc.Col), colUnpack(vd.Col))
		}

		// raw: the per-mesh box scissor set above must survive emitClip
		r.emitRawBatch(&b)
	}

	if clip != nil && r.stream == state {
		r.stream.valid = false
		r.emitClip()
	}
}

func (r *Raster) streamText(x, y float32, text string, size float32, rgba [4]float32) {
	if r.sink == nil || !(rgba[3] > 0) || r.clipEmpty() {
		return
	}

	if r.emitClip() {
		r.sink.Text(x, y, text, size, rgba)
	}
}

func meshIndices(count, n int, at func(int) int) []uint32 {
	ids := make([]uint32, 0, n)
	for i := 0; i+2 < n; i += 3 {
		a, c, d := at(i), at(i+1), at(i+2)
		if a >= count || c >= count || d >= count {
			continue
		}

		ids = append(ids, uint32(a), uint32(c), uint32(d))
	}

	return ids
}
