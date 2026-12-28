// SPDX-License-Identifier: GPL-3.0-or-later

// Each triangle or rounded instance occupies three vertex slots in the same upload.

package frame

import (
	"encoding/binary"
	"math"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/text"
)

// DrawKind is the operation of a Draw range.
type DrawKind uint8

// Builder accumulates the primitive stream of one frame.
type Builder struct {
	w, h     int
	data     []byte
	previous [2]int
	draws    []Draw
	rounded  [][RoundedVectors][4]float32
	scissor  [4]int
	clipped  bool
	family   string
	text     *text.Resources
	flags    int
	sink     *gpu.FuncSink
}

const (
	vertexFloats = 8
	// VertexBytes is the stride of packed vertices.
	VertexBytes = vertexFloats * 4

	// PosOffset locates the position in a packed vertex, in bytes.
	PosOffset = 0
	// ColOffset locates the premultiplied vertex color in bytes.
	ColOffset = 8
	// UVOffset locates the texture coordinates in bytes.
	UVOffset = 24

	// BlankTexture selects the 1x1 white texture for untextured draws.
	BlankTexture = -1

	// RoundedVectors counts vec4 attributes per instance or style uniforms on GLES2.
	RoundedVectors = 6
	// RoundedBytes is the stride of an instanced box.
	RoundedBytes = RoundedVectors * 16
)

const (
	// DrawTriangles draws Count vertices from the frame buffer.
	DrawTriangles DrawKind = iota + 1
	// DrawClear clears Scope with Color, ignoring blending.
	DrawClear
	// DrawLCD blends each color channel against its own coverage.
	DrawLCD
	// DrawRounded expands Count box instances into triangle strips.
	DrawRounded
)

// FontFlagMask is every semantic font flag gpu defines. The builder keeps
// all of them: a presenter that cannot draw one (WebGL has no underline
// glyphs) must document the gap, not lose it in shared state.
const FontFlagMask = gpu.FontBold | gpu.FontItalic | gpu.FontUnderline | gpu.FontShadow |
	gpu.FontHanJA | gpu.FontHanKO | int(gpu.TextModeMask)

// lineHalf is half a pixel: the quad is one pixel wide.
const lineHalf = 0.5

// SetTextResources binds the raster's fonts to this batch.
func (b *Builder) SetTextResources(resources *text.Resources) {
	b.text = resources
}

// TextResources returns the bound resources or private fonts for standalone batches.
func (b *Builder) TextResources() *text.Resources {
	if b.text == nil {
		b.text = text.NewResources()
	}

	return b.text
}

// Begin starts a frame of w x h pixels and resets the clip.
func (b *Builder) Begin(w, h int) {
	b.w, b.h = max(w, 0), max(h, 0)

	need := b.VertexDemand()

	b.previous = [2]int{len(b.data), b.previous[0]}

	if need < cap(b.data)/4 {
		b.data = make([]byte, 0, need+need/4)
	}

	b.data = b.data[:0]
	b.draws = b.draws[:0]
	b.rounded = b.rounded[:0]
	b.scissor, b.clipped = [4]int{}, false
}

// Width returns the frame width of the current (or last) frame.
func (b *Builder) Width() int {
	return b.w
}

// Height returns the frame height of the current (or last) frame.
func (b *Builder) Height() int {
	return b.h
}

// Data holds vertices and rounded instances in draw order until the next Begin.
func (b *Builder) Data() []byte {
	return b.data
}

// VertexDemand includes the previous two frames so brief clears do not discard reusable buffers.
func (b *Builder) VertexDemand() int {
	return max(b.previous[0], b.previous[1], len(b.data))
}

// Draws returns the draw ranges of the frame, in stream order.
func (b *Builder) Draws() []Draw {
	return b.draws
}

// FontFamily returns the last family set through the Font callback.
func (b *Builder) FontFamily() string {
	return b.family
}

// FontFlags returns the last flags set through the Font callback.
func (b *Builder) FontFlags() int {
	return b.flags
}

// TextKey captures the current font settings for a cached run.
func (b *Builder) TextKey(s string, size float32) TextKey {
	return TextKey{b.TextResources().TextGeneration(), b.family, b.flags, size, s}
}

// SetFont records the sink's Font state. Text drawing reads it.
func (b *Builder) SetFont(family string, flags int) {
	b.family = family
	b.flags = flags & FontFlagMask
}

// Scissor sets the clip; w/h <= 0 removes it.
func (b *Builder) Scissor(x, y, w, h int) {
	if w <= 0 || h <= 0 {
		b.scissor, b.clipped = [4]int{}, false

		return
	}

	b.scissor, b.clipped = [4]int{x, y, w, h}, true
}

// Clear records a replace-style rectangle clear, clipped to the scissor.
func (b *Builder) Clear(x, y, w, h int, rgba [4]float32) {
	if w <= 0 || h <= 0 {
		return
	}

	r := [4]int{x, y, w, h}
	if b.clipped {
		r = intersect(r, b.scissor)
		if r[2] <= 0 || r[3] <= 0 {
			return
		}
	}

	b.draws = append(b.draws, Draw{
		Kind: DrawClear, Texture: BlankTexture, Scissor: r, Color: premul(rgba),
	})
}

// Triangles appends one triangle list with per-vertex colors.
func (b *Builder) Triangles(co [][2]float32, colors [][4]float32) {
	n := min(len(co), len(colors))

	n -= n % 3

	if n < 3 {
		return
	}

	b.reserve(n)

	d := b.draw(DrawTriangles, BlankTexture, 0)
	for i, pos := range co[:n] {
		b.vertex(pos[0], pos[1], 0, 0, colors[i])
	}

	d.Count += n
}

// RoundedRect packs one box, including its style, into six vec4 attributes.
func (b *Builder) RoundedRect(p gpu.WidgetBase) {
	flags := p.Corners & gpu.CornerAll
	if p.ShadeHorizontal {
		flags |= 1 << 4
	}

	d := b.draw(DrawRounded, BlankTexture, 0)
	d.Count++

	box := [RoundedVectors][4]float32{
		p.Rect, {p.Rad, p.Radi, p.Pixelsize, float32(flags)}, p.Inner1, p.Inner2, p.Outline, p.Emboss,
	}

	var raw [RoundedBytes]byte

	for i, v := range box {
		for j, f := range v {
			binary.LittleEndian.PutUint32(raw[i*16+j*4:], math.Float32bits(f))
		}
	}

	b.data = append(b.data, raw[:]...)
}

// RoundedQuad emits the non-instanced GLES2 fallback with shared style uniforms.
func (b *Builder) RoundedQuad(p gpu.WidgetBase) {
	style := [RoundedVectors][4]float32{
		{p.Rad, p.Radi, p.Pixelsize, 0}, {}, p.Inner1, p.Inner2, p.Outline, p.Emboss,
	}
	if p.ShadeHorizontal {
		style[0][3] = 1
	}

	for i := range 4 {
		if p.Corners&(1<<i) != 0 {
			style[1][i] = 1
		}
	}

	if n := len(b.rounded); n == 0 || b.rounded[n-1] != style {
		b.rounded = append(b.rounded, style)
	}

	d := b.draw(DrawTriangles, BlankTexture, len(b.rounded))
	hw, hh := p.Rect[2]*0.5, p.Rect[3]*0.5
	cx, cy := p.Rect[0]+hw, p.Rect[1]+hh
	left, top := -hw-0.5, -hh-0.5
	right, bottom := hw+0.5, hh+0.5

	if p.Emboss[3] > 0 {
		bottom += p.Pixelsize
	}

	// Negative alpha distinguishes box extents from ordinary premultiplied colors.
	for _, q := range [6][2]float32{
		{left, top}, {right, top}, {right, bottom}, {left, top}, {right, bottom}, {left, bottom},
	} {
		b.packVertex([vertexFloats]float32{cx + q[0], cy + q[1], hw, hh, 0, -1, q[0], q[1]})
	}

	d.Count += 6
}

// RoundedStyle returns the fragment uniforms for a rounded draw until the next Begin.
func (b *Builder) RoundedStyle(index int) *[RoundedVectors][4]float32 {
	return &b.rounded[index-1]
}

// Mesh appends an indexed triangle list with per-vertex UVs and colors.
// tex is a texture slot (BlankTexture for vertex colors only); positions
// are translated by ox, oy. The caller applies nearest sampling when it
// creates the texture. Triangles with an out-of-range index are skipped.
func (b *Builder) Mesh(vtx []gpu.MeshVertex, idx []uint32, tex int, ox, oy float32) {
	n := len(idx) - len(idx)%3
	if len(vtx) == 0 || n < 3 {
		return
	}

	d := b.draw(DrawTriangles, tex, 0)
	added := 0

	for i := 0; i+2 < n; i += 3 {
		a, aok := meshIndex(idx[i], len(vtx))
		c, cok := meshIndex(idx[i+1], len(vtx))
		e, eok := meshIndex(idx[i+2], len(vtx))

		if !aok || !cok || !eok {
			continue
		}

		for _, k := range [3]int{a, c, e} {
			v := vtx[k]
			b.vertex(v.X+ox, v.Y+oy, v.U, v.V, colUnpack(v.Col))

			added++
		}
	}

	if added == 0 && d.Count == 0 {
		// the range only exists for this call: drop it again
		b.draws = b.draws[:len(b.draws)-1]

		return
	}

	d.Count += added
}

// PremultiplyRGBA returns a copy of straight-alpha RGBA8 pixels in
// premultiplied form, what the presenters' blend equation expects. Mesh
// textures are authored straight like the software raster samples them.
func PremultiplyRGBA(src []byte) []byte {
	out := make([]byte, len(src)/4*4)
	for i := 0; i+3 < len(src); i += 4 {
		a := src[i+3]

		out[i+0] = premulChannel(src[i+0], a)
		out[i+1] = premulChannel(src[i+1], a)
		out[i+2] = premulChannel(src[i+2], a)
		out[i+3] = a
	}

	return out
}

// TextureFits checks the backend dimensions and RGBA8 allocation budget.
func TextureFits(w, h, limit int) bool {
	return w <= limit && h <= limit && gpu.TextureBytes(w, h) != 0
}

// ImageQuad returns clipped UVs and a straight tint for the builder to premultiply once.
func ImageQuad(img *gpu.Pixmap, src *[4]float32, w, h, alpha float32) (uv, tint [4]float32, ok bool) {
	if img == nil || img.W <= 0 || img.H <= 0 {
		return uv, tint, false
	}

	if alpha <= 0 || w == 0 || h == 0 {
		return uv, tint, false
	}

	for _, v := range [...]float32{w, h, alpha} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return uv, tint, false
		}
	}

	uv, ok = ImageSourceUV(img.W, img.H, src)

	return uv, [4]float32{1, 1, 1, alpha}, ok
}

// ImageSourceUV maps a source pixel rect of a w x h pixmap to normalized
// texture coordinates. A nil src is the whole image and reports ok. ok is
// false when src is empty, has a non-positive extent, or lies entirely
// outside the pixmap: the CPU image path draws nothing then, so presenters
// must skip the quad instead of showing the whole image.
func ImageSourceUV(w, h int, src *[4]float32) (uv [4]float32, ok bool) {
	whole := [4]float32{0, 0, 1, 1}
	if src == nil || w <= 0 || h <= 0 {
		return whole, true
	}

	sx := min(max(src[0], 0), float32(w))
	sy := min(max(src[1], 0), float32(h))
	sw := min(max(src[2], 0), float32(w)-sx)
	sh := min(max(src[3], 0), float32(h)-sy)

	if !(sw > 0) || !(sh > 0) {
		return [4]float32{}, false
	}

	return [4]float32{
		sx / float32(w), sy / float32(h),
		(sx + sw) / float32(w), (sy + sh) / float32(h),
	}, true
}

// ImageUV maps a source pixel rect to normalized texture coordinates and
// falls back to the whole image when the rect draws nothing. It remains for
// callers that cannot skip a quad; presenters use ImageQuad.
func ImageUV(w, h int, src *[4]float32) [4]float32 {
	if uv, ok := ImageSourceUV(w, h, src); ok {
		return uv
	}

	return [4]float32{0, 0, 1, 1}
}

// PixmapRGBA converts a pixmap to premultiplied RGBA8 rows for upload,
// converting NV12 on the CPU exactly as drawing does. Nil means the pixmap
// has no usable pixels.
func PixmapRGBA(img *gpu.Pixmap) []byte {
	if img == nil || gpu.TextureBytes(img.W, img.H) == 0 {
		return nil
	}

	n := img.W * img.H
	words := img.PX

	if img.Format != gpu.PixmapARGB {
		if (img.W|img.H)&1 != 0 || len(img.NV12) < n*3/2 {
			return nil
		}

		words = make([]uint32, n)
		gpu.PixmapRead(img, 0, img.H, words)
	} else if len(words) < n {
		return nil
	}

	out := make([]byte, n*4)
	for i, v := range words[:n] {
		out[4*i+0] = byte(v >> 16 & 0xff)
		out[4*i+1] = byte(v >> 8 & 0xff)
		out[4*i+2] = byte(v & 0xff)
		out[4*i+3] = byte(v >> 24)
	}

	return out
}

// meshIndex range-checks an unsigned index before narrowing it, so a high
// bit (0x80000000 and up) can never become a negative int on 32-bit.
func meshIndex(v uint32, n int) (int, bool) {
	if int64(v) >= int64(n) {
		return 0, false
	}

	return int(v), true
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

// Lines expands each endpoint pair into a 1px quad: the sink carries no
// line width, and the stream already made thicker lines triangles.
func (b *Builder) Lines(co [][2]float32, colors [][4]float32) {
	n := min(len(co), len(colors))
	for i := 0; i+1 < n; i += 2 {
		b.line(co[i], co[i+1], colors[i])
	}
}

// pointSegs targets 1/32 px chord error within a MiB of vertices per disc.
func pointSegs(rad float32) int {
	if !(rad > 0) {
		return 12
	}

	const budget = (1 << 20) / (3 * VertexBytes)

	r := float64(rad)
	n := min(r*6, 4*math.Pi*math.Sqrt(r), budget)

	return max(12, int(math.Ceil(n)))
}

// Points expands each coordinate into a disc of radius max(size/2, 0.5),
// matching Raster.Points.
func (b *Builder) Points(co [][2]float32, colors [][4]float32, size float32) {
	n := min(len(co), len(colors))
	if n == 0 {
		return
	}

	rad := max(size*0.5, 0.5)
	segs := pointSegs(rad)
	d := b.draw(DrawTriangles, BlankTexture, 0)

	for i, pos := range co[:n] {
		cx, cy := pos[0], pos[1]
		color := colors[i]

		for s := range segs {
			a := 2 * math.Pi * float64(s) / float64(segs)
			e := 2 * math.Pi * float64(s+1) / float64(segs)

			b.vertex(cx, cy, 0, 0, color)
			b.vertex(cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a)), 0, 0, color)
			b.vertex(cx+rad*float32(math.Cos(e)), cy+rad*float32(math.Sin(e)), 0, 0, color)
		}
	}

	d.Count += segs * 3 * n
}

// TexturedQuad appends a textured quad: box is x, y, w, h in pixels, uv is
// u0, v0, u1, v1, color is straight RGBA, tex a texture slot.
func (b *Builder) TexturedQuad(box [4]float32, uv [4]float32, color [4]float32, tex int) {
	b.quad(box, uv, color, tex, false)
}

// TextQuad draws a run texture using the current font's blending mode.
func (b *Builder) TextQuad(box [4]float32, color [4]float32, tex int) {
	b.quad(box, [4]float32{0, 0, 1, 1}, color, tex, b.flags&int(gpu.TextLCD) != 0)
}

// Sink returns the frame callbacks; each presenter supplies its own image and text drawing.
func (b *Builder) Sink() *gpu.FuncSink {
	if b.sink == nil || b.sink.BeginFrameFunc == nil {
		b.sink = &gpu.FuncSink{
			BeginFrameFunc:       b.Begin,
			ScissorFunc:          b.Scissor,
			ClearRectFunc:        b.Clear,
			TrianglesFunc:        b.Triangles,
			BorrowTriangles:      true,
			LinesFunc:            b.Lines,
			PointsFunc:           b.Points,
			FontFunc:             b.SetFont,
			SetTextResourcesFunc: b.SetTextResources,
		}
	}

	return b.sink
}

func (b *Builder) quad(box [4]float32, uv [4]float32, color [4]float32, tex int, lcd bool) {
	if box[2] == 0 || box[3] == 0 {
		return
	}

	x, y, w, h := box[0], box[1], box[2], box[3]
	u0, v0, u1, v1 := uv[0], uv[1], uv[2], uv[3]

	var d *Draw

	if lcd {
		b.draws = append(
			b.draws,
			Draw{Kind: DrawLCD, First: len(b.data) / VertexBytes, Texture: tex, Scissor: b.scissor, Color: color},
		)
		d = &b.draws[len(b.draws)-1]
		color = [4]float32{1, 1, 1, color[3]}
	} else {
		d = b.draw(DrawTriangles, tex, 0)
	}

	b.vertex(x, y, u0, v0, color)
	b.vertex(x+w, y, u1, v0, color)
	b.vertex(x+w, y+h, u1, v1, color)

	b.vertex(x, y, u0, v0, color)
	b.vertex(x+w, y+h, u1, v1, color)
	b.vertex(x, y+h, u0, v1, color)

	d.Count += 6
}

func (b *Builder) line(p, q [2]float32, c [4]float32) {
	dx, dy := float64(q[0]-p[0]), float64(q[1]-p[1])
	l := math.Hypot(dx, dy)

	if !(l > 0) {
		return
	}

	nx := float32(-dy / l * lineHalf)
	ny := float32(dx / l * lineHalf)
	d := b.draw(DrawTriangles, BlankTexture, 0)
	a := [2]float32{p[0] - nx, p[1] - ny}
	bv := [2]float32{q[0] - nx, q[1] - ny}
	cv := [2]float32{q[0] + nx, q[1] + ny}

	dv := [2]float32{p[0] + nx, p[1] + ny}
	for _, v := range [6][2]float32{a, bv, cv, a, cv, dv} {
		b.vertex(v[0], v[1], 0, 0, c)
	}

	d.Count += 6
}

// draw returns the range new geometry extends: the last one when the state
// matches, so consecutive sink calls share a draw.
func (b *Builder) draw(kind DrawKind, tex, rounded int) *Draw {
	if n := len(b.draws); n > 0 {
		d := &b.draws[n-1]
		if d.Kind == kind && d.Texture == tex && d.Rounded == rounded &&
			d.Scissor == b.scissor {
			return d
		}
	}

	stride := VertexBytes
	if kind == DrawRounded {
		stride = RoundedBytes
	}

	b.draws = append(b.draws, Draw{
		Kind: kind, First: len(b.data) / stride,
		Texture: tex, Scissor: b.scissor, Rounded: rounded,
	})

	return &b.draws[len(b.draws)-1]
}

func (b *Builder) reserve(vertices int) {
	if vertices <= (cap(b.data)-len(b.data))/VertexBytes || vertices > (math.MaxInt-len(b.data))/VertexBytes {
		return
	}

	need := len(b.data) + vertices*VertexBytes
	// Double small batches, then taper toward 25% headroom on large frames.
	const growthBytes = 1 << 20

	current := cap(b.data)
	size := max(need, current+min(current, max(growthBytes, current/4)))
	data := make([]byte, len(b.data), size)
	copy(data, b.data)

	b.data = data
}

func (b *Builder) vertex(x, y, u, v float32, c [4]float32) {
	p := premul(c)
	b.packVertex([vertexFloats]float32{x, y, p[0], p[1], p[2], p[3], u, v})
}

func (b *Builder) packVertex(vals [vertexFloats]float32) {
	var raw [VertexBytes]byte

	for i := range vals {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(vals[i]))
	}

	b.data = append(b.data, raw[:]...)
}

// premul converts straight RGBA to premultiplied and clamps to 0..1.
func premul(c [4]float32) [4]float32 {
	for i := range c {
		c[i] = min(max(c[i], 0), 1)
	}

	return [4]float32{c[0] * c[3], c[1] * c[3], c[2] * c[3], c[3]}
}

// premulChannel rounds c*a/255 to the nearest byte.
func premulChannel(c, a byte) byte {
	v := uint16(c)*uint16(a) + 128

	return byte((v + v>>8) >> 8)
}

// intersect returns the overlap of two rects; a zero w/h means no overlap.
func intersect(a, c [4]int) [4]int {
	x0, y0 := max(a[0], c[0]), max(a[1], c[1])
	x1 := min(a[0]+a[2], c[0]+c[2])
	y1 := min(a[1]+a[3], c[1]+c[3])

	return [4]int{x0, y0, max(0, x1-x0), max(0, y1-y0)}
}
