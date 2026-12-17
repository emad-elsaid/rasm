// Textures and textured meshes: the geometry immediate-mode UIs emit.
// Faithful port of the mesh half of upstream gpu/intern/gpu_raster.c
// (registry, sampling, and the 1/256 subpixel triangle fill).
// GPU seams (bui_texture_view/changes, render targets, effects) wait for
// the GPU backend phase.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "math"

// Mesh flags. The index width is the choice of Mesh vs Mesh32, so
// MeshIndex32 exists only for source compatibility and does nothing.
const (
	MeshIndex32 = 1 << 0
	MeshNearest = 1 << 1 // nearest-texel sampling (else bilinear)
)

// MeshVertex is one mesh vertex, the memory layout of Dear ImGui's
// ImDrawVert. Col is 0xAABBGGRR (bytes R, G, B, A in memory: IM_COL32),
// straight alpha.
type MeshVertex struct {
	X, Y float32 // position in pixels (before the mesh offset)
	U, V float32 // texture coordinates, 0..1 over the texture
	Col  uint32
}

// texture is one registered RGBA8 texture (bytes R, G, B, A, straight
// alpha), shared by every raster; gen and the update log track changes.
type texture struct {
	id   int
	w, h int
	rgba []byte // nil for a render target
	gen  uint32

	log  [texLog]texUpdate
	nlog uint32 // updates logged so far (ring index = nlog % texLog)
}

type texUpdate struct {
	gen  uint32
	rect [4]int
}

const texLog = 32

// texture registry: process-wide, confined to the render/present goroutine
var (
	texSlots  []*texture
	texSerial []uint16
)

func texGet(id int) *texture {
	slot := (id & 0xFFFF) - 1
	if id <= 0 || slot < 0 || slot >= len(texSlots) {
		return nil
	}
	t := texSlots[slot]
	if t == nil || t.id != id {
		return nil
	}

	return t
}

// texCopy copies a w x h block into the texture at x, y, clipped, moving
// the source along. It reports whether any pixels were copied.
func texCopy(t *texture, x, y, w, h int, src []byte, pitch int) bool {
	if t == nil || t.rgba == nil {
		return false
	}
	if pitch <= 0 || w <= 0 || h <= 0 {
		return false
	}
	sx, sy := 0, 0
	if x < 0 {
		sx, w, x = -x, w+x, 0
	}
	if y < 0 {
		sy, h, y = -y, h+y, 0
	}
	if sx < 0 || sy < 0 { // negating the minimum int wraps
		return false
	}
	if w > t.w-x {
		w = t.w - x
	}
	if h > t.h-y {
		h = t.h - y
	}
	if w <= 0 || h <= 0 {
		return false
	}
	// Bound each product by the remaining source before multiplying: the
	// factors come from caller geometry and can overflow int64.
	avail := len(src)
	if sx > avail/4 {
		return false
	}
	avail -= sx * 4
	if w > avail/4 {
		return false
	}
	avail -= w * 4
	if sy > 0 {
		if pitch > avail || sy > avail/pitch {
			return false
		}
		avail -= sy * pitch
	}
	if h > 1 {
		if pitch > avail || h-1 > avail/pitch {
			return false
		}
	}

	for row := range h {
		off := (sy+row)*pitch + sx*4
		dst := t.rgba[((y+row)*t.w+x)*4 : ((y+row)*t.w+x+w)*4]
		copy(dst, src[off:off+w*4])
	}

	return true
}

// texMaxSlots is the slot count an id's low 16 bits (slot+1) can name.
const texMaxSlots = 0xFFFF

const (
	maxInt = math.MaxInt
	minInt = math.MinInt
)

// addSat is a+b clamped to the int range, so clip math cannot wrap.
func addSat(a, b int) int {
	s := a + b
	if b > 0 && s < a {
		return maxInt
	}
	if b < 0 && s > a {
		return minInt
	}

	return s
}

// texReserve finds a free slot, growing the table up to texMaxSlots; -1
// when every representable slot is taken. It runs before any pixel
// allocation so a full registry costs nothing.
func texReserve() int {
	slot := 0
	for slot < len(texSlots) && texSlots[slot] != nil {
		slot++
	}
	if slot == len(texSlots) {
		if slot >= texMaxSlots {
			return -1
		}
		slots := max(len(texSlots)*2, 16)
		slots = min(slots, texMaxSlots)
		texSlots = append(texSlots, make([]*texture, slots-len(texSlots))...)
		texSerial = append(texSerial, make([]uint16, slots-len(texSerial))...)
	}

	return slot
}

// texRegisterAt gives t the reserved slot and an id.
func texRegisterAt(slot int, t *texture) int {
	texSerial[slot] = texSerial[slot]%0x7FFF + 1
	t.id = int(texSerial[slot])<<16 | (slot + 1)
	texSlots[slot] = t

	return t.id
}

// TextureCreate registers an RGBA8 texture (bytes R, G, B, A, straight
// alpha): rgba nil is transparent, pitch 0 means w*4. The id is > 0.
func TextureCreate(w, h int, rgba []byte, pitch int) int {
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 {
		return 0
	}
	slot := texReserve()
	if slot < 0 {
		return 0
	}
	t := &texture{w: w, h: h, gen: 1, rgba: make([]byte, w*h*4)}
	if rgba != nil {
		if pitch <= 0 {
			pitch = w * 4
		}
		texCopy(t, 0, 0, w, h, rgba, pitch)
	}

	return texRegisterAt(slot, t)
}

// TextureUpdate copies a w x h block into texture tex at x, y (clipped).
// Returns false for a bad id.
func TextureUpdate(tex, x, y, w, h int, rgba []byte, pitch int) bool {
	t := texGet(tex)
	if t == nil || t.rgba == nil || rgba == nil {
		return false // a render target has no CPU copy
	}
	x1, y1 := addSat(x, w), addSat(y, h)
	outside := x >= t.w || y >= t.h || x1 <= 0 || y1 <= 0
	if w <= 0 || h <= 0 || outside {
		return true
	}
	if pitch <= 0 {
		if w > maxInt/4 {
			return true // no buffer can hold that row
		}
		pitch = w * 4
	}
	if !texCopy(t, x, y, w, h, rgba, pitch) {
		return true // nothing was copied: no new generation
	}
	x0, y0 := max(x, 0), max(y, 0)
	x1, y1 = min(x1, t.w), min(y1, t.h)
	t.gen++
	k := t.nlog % texLog
	t.nlog++
	t.log[k].gen = t.gen
	t.log[k].rect = [4]int{x0, y0, x1 - x0, y1 - y0}

	return true
}

// TextureFree frees a texture id for good.
func TextureFree(tex int) {
	t := texGet(tex)
	if t == nil {
		return
	}
	texSlots[(tex&0xFFFF)-1] = nil
}

// TextureSize reports a live texture's size; ok is false for a bad id.
func TextureSize(tex int) (w, h int, ok bool) {
	t := texGet(tex)
	if t == nil {
		return 0, 0, false
	}

	return t.w, t.h, true
}

// TextureData exposes a CPU texture's straight-alpha RGBA8 bytes and its
// generation, for sinks that upload textures. The slice is live and
// read-only; gen changes on every TextureUpdate. ok is false for a bad id
// or a render target.
func TextureData(tex int) (w, h int, rgba []byte, gen uint32, ok bool) {
	t := texGet(tex)
	if t == nil || t.rgba == nil {
		return 0, 0, nil, 0, false
	}

	return t.w, t.h, t.rgba, t.gen, true
}

// texSample samples the texture at (u, v), clamped to the edge, texel
// centers at +0.5 like the GPU samplers; out is 0..1 RGBA.
func texSample(t *texture, u, v float32, nearest bool) (out [4]float32) {
	if nearest {
		x := clampi(int(floorf(u*float32(t.w))), 0, t.w-1)
		y := clampi(int(floorf(v*float32(t.h))), 0, t.h-1)

		p := t.rgba[(y*t.w+x)*4 : (y*t.w+x)*4+4]
		for k := range 4 {
			out[k] = float32(p[k]) * (1.0 / 255.0) // C multiplies by the float32 reciprocal
		}

		return out
	}
	fx, fy := u*float32(t.w)-0.5, v*float32(t.h)-0.5
	flx, fly := floorf(fx), floorf(fy)
	ax, ay := fx-flx, fy-fly
	x0, x1 := clampi(int(flx), 0, t.w-1), clampi(int(flx)+1, 0, t.w-1)
	y0, y1 := clampi(int(fly), 0, t.h-1), clampi(int(fly)+1, 0, t.h-1)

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
	v = clampf(v, -1e6, 1e6)

	return int64(floorf(v*256 + 0.5))
}

// meshTriangle fills one triangle: pixel centers inside (top-left rule),
// clipped to [cx0, cx1) x [cy0, cy1).
func (r *Raster) meshTriangle(va, vb, vc *MeshVertex, ox, oy float32,
	t *texture, nearest bool, cx0, cy0, cx1, cy1 int, keep bool,
) {
	X := [3]int64{meshFx(va.X + ox), meshFx(vb.X + ox), meshFx(vc.X + ox)}
	Y := [3]int64{meshFx(va.Y + oy), meshFx(vb.Y + oy), meshFx(vc.Y + oy)}
	v := [3]*MeshVertex{va, vb, vc}
	area := (X[1]-X[0])*(Y[2]-Y[0]) - (Y[1]-Y[0])*(X[2]-X[0])
	if area == 0 {
		return
	}
	if area < 0 { // make it clockwise on screen (positive area, y down)
		X[1], X[2] = X[2], X[1]
		Y[1], Y[2] = Y[2], Y[1]
		v[1], v[2] = v[2], v[1]
		area = -area
	}

	x0, x1 := meshBounds(X, cx0, cx1)
	y0, y1 := meshBounds(Y, cy0, cy1)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	A, B, E0, bias := meshEdges(X, Y, x0, y0)

	var col [3][4]float32
	for i := range 3 {
		col[i] = colUnpack(v[i].Col)
	}
	flatCol := v[0].Col == v[1].Col && v[1].Col == v[2].Col
	flatUV := t == nil || (v[0].U == v[1].U && v[1].U == v[2].U &&
		v[0].V == v[1].V && v[1].V == v[2].V)
	inv := 1 / float64(area)
	tflat, flat := meshFlatColor(v[0], t, flatUV, nearest, col[0])
	flatAll := flatCol && flatUV
	if flatAll && !(flat[3] > 0) {
		return
	}

	for py := y0; py < y1; py++ {
		e0 := E0[0] + B[0]*int64(py-y0)
		e1 := E0[1] + B[1]*int64(py-y0)
		e2 := E0[2] + B[2]*int64(py-y0)
		row := r.pix[py*r.w : py*r.w+r.w]

		for px := x0; px < x1; px, e0, e1, e2 = px+1, e0+A[0], e1+A[1], e2+A[2] {
			if e0+bias[0] < 0 || e1+bias[1] < 0 || e2+bias[2] < 0 {
				continue
			}
			if flatAll {
				putStraight(keep, &row[px], &flat)
				continue
			}
			// barycentric weights of vertices 0, 1, 2
			c := meshColor(v, col, t, tflat, nearest, flatCol, flatUV, e0, e1, inv)
			putStraight(keep, &row[px], &c)
		}
	}
}

func meshFlatColor(vertex *MeshVertex, t *texture, flatUV, nearest bool, color [4]float32) ([4]float32, [4]float32) {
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

func meshBounds(axis [3]int64, lo, hi int) (int, int) {
	mn, mx := min(axis[0], axis[1], axis[2]), max(axis[0], axis[1], axis[2])

	return max(int((mn-128+255)>>8), lo), min(int((mx-128)>>8)+1, hi)
}

func meshEdges(xs, ys [3]int64, x0, y0 int) ([3]int64, [3]int64, [3]int64, [3]int64) {
	// edge k runs from vertex k+1 to k+2 (opposite vertex k): E > 0 inside.
	// Top-left rule: an edge owns its pixels when it is a top edge
	// (horizontal, running right) or a left edge (running up).
	var A, B, E0 [3]int64
	var bias [3]int64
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
	t *texture,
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

// Mesh draws n/3 triangles: vertex vtx[idx[i]] translated by (ox, oy),
// colored col * texel(u, v) and blended source-over with straight alpha.
// Pixels whose centers fall inside a triangle are drawn (top-left rule,
// 1/256 px vertex precision, like D3D); anti-aliasing comes from the mesh
// itself. Clip (x0, y0, x1, y1 in vertex space, also translated) narrows
// the raster's clip to whole pixels like a scissor rectangle.
func (r *Raster) Mesh(vtx []MeshVertex, idx []uint16, tex int, flags int, clip *[4]float32, ox, oy float32) {
	if r.sink != nil {
		r.streamMesh(vtx, idx, tex, flags, clip, ox, oy)

		return
	}
	meshIndexed(r, vtx, idx, tex, flags, clip, ox, oy)
}

// Mesh32 is Mesh with uint32 indices.
func (r *Raster) Mesh32(vtx []MeshVertex, idx []uint32, tex int, flags int, clip *[4]float32, ox, oy float32) {
	if r.sink != nil {
		r.streamMesh32(vtx, idx, tex, flags, clip, ox, oy)

		return
	}
	meshIndexed(r, vtx, idx, tex, flags, clip, ox, oy)
}

func meshIndexed[I uint16 | uint32](
	r *Raster,
	vtx []MeshVertex,
	idx []I,
	tex int,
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

func (r *Raster) meshClip(clip *[4]float32, ox, oy float32) (cx0, cy0, cx1, cy1 int) {
	cx0, cy0, cx1, cy1 = r.cx0, r.cy0, r.cx1, r.cy1
	if clip != nil { // a scissor: whole pixels, truncated like ImGui's backends do
		fx0 := clampf(clip[0]+ox, -1e6, 1e6)
		fy0 := clampf(clip[1]+oy, -1e6, 1e6)
		fx1 := clampf(clip[2]+ox, -1e6, 1e6)
		fy1 := clampf(clip[3]+oy, -1e6, 1e6)
		cx0 = max(int(fx0), cx0)
		cy0 = max(int(fy0), cy0)
		cx1 = min(int(fx1), cx1)
		cy1 = min(int(fy1), cy1)
	}

	return cx0, cy0, cx1, cy1
}

func meshTex(tex int) *texture {
	if tex == 0 {
		return nil
	}
	t := texGet(tex)
	if t != nil && t.rgba == nil {
		return nil // a render target: nothing to sample on the CPU
	}

	return t
}
