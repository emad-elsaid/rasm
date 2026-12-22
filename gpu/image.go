// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// PixmapFormat selects the storage of a Pixmap.
type PixmapFormat int

// Pixmap storage formats and video color spaces.
const (
	PixmapARGB      PixmapFormat = iota // premultiplied 0xAARRGGBB, stride W
	PixmapNV12BT601                     // YCbCr 4:2:0, BT.601 (SD video)
	PixmapNV12BT709                     // YCbCr 4:2:0, BT.709 (HD video)
)

// Image flags.
const (
	ImageNearest = 1 << 0 // nearest texel (CSS image-rendering: pixelated); else bilinear
)

// PixmapKey identifies one frame of immutable pixels; its zero value forces an upload on every draw.
type PixmapKey struct {
	buffer *byte
	frame  int
}

// NewPixmapKey returns a unique key for a new or updated pixel buffer.
func NewPixmapKey() PixmapKey {
	return PixmapKey{buffer: new(byte)}
}

// WithFrame selects a frame in the same buffer, preserving the zero key for volatile pixels.
func (k PixmapKey) WithFrame(frame int) PixmapKey {
	if k.buffer != nil {
		k.frame = frame
	}

	return k
}

// Pixmap is an image to draw: premultiplied ARGB words, or a video frame
// in NV12 (W*H luma then W*H/2 interleaved chroma, limited range,
// opaque). Key names the pixels for the GPU atlas: nonzero and unique
// per content; Stream nonzero marks frames of one video stream.
type Pixmap struct {
	PX     []uint32 // PixmapARGB: the words
	NV12   []byte   // NV12: luma then interleaved chroma
	W, H   int
	Key    PixmapKey
	Format PixmapFormat
	Stream uint64 // 0: a still image
}

func yuvCoefficients(format PixmapFormat) [5]int {
	if format == PixmapNV12BT709 {
		return [5]int{76309, 117489, 13975, 34925, 138438}
	}

	return [5]int{76309, 104597, 25675, 53279, 132201}
}

// yuvArgb converts one NV12 sample to premultiplied opaque ARGB.
func yuvArgb(k *[5]int, y, u, v int) uint32 {
	c := (y-16)*k[0] + 32768

	u -= 128
	v -= 128

	r := clampByte((c + k[1]*v) >> 16)
	g := clampByte((c - k[2]*u - k[3]*v) >> 16)
	b := clampByte((c + k[4]*u) >> 16)

	return 0xFF000000 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

// PixmapRead copies rows y0 .. y0+rows of img as premultiplied
// 0xAARRGGBB into dst (img.W entries per row): a copy, or NV12 converted
// the way drawing converts it.
func PixmapRead(img *Pixmap, y0, rows int, dst []uint32) {
	if !pixmapStorageOK(img) {
		return
	}

	if y0 < 0 || rows < 0 || y0 > img.H-rows || rows > len(dst)/img.W {
		return
	}

	if img.Format == PixmapARGB {
		copy(dst[:img.W*rows], img.PX[y0*img.W:y0*img.W+img.W*rows])

		return
	}

	k := yuvCoefficients(img.Format)

	yp := img.NV12[:img.W*img.H]
	uv := img.W * img.H
	di := 0

	for y := y0; y < y0+rows; y++ {
		yr := yp[y*img.W : y*img.W+img.W]

		cr := img.NV12[uv+(y>>1)*img.W : uv+(y>>1)*img.W+img.W]
		for x := range img.W {
			dst[di] = yuvArgb(&k, int(yr[x]), int(cr[x&^1]), int(cr[x&^1+1]))
			di++
		}
	}
}

// premulOver composites a premultiplied pixel over the frame, /255 rounded.
func premulOver(d, s uint32, keep bool) uint32 {
	ia := 255 - (s >> 24)
	rb := (d&0xFF00FF)*ia + 0x800080

	rb = ((rb + ((rb >> 8) & 0xFF00FF)) >> 8) & 0xFF00FF // /255, rounded

	if !keep {
		g := (d&0x00FF00)*ia + 0x008000

		g = ((g + ((g >> 8) & 0x00FF00)) >> 8) & 0x00FF00

		return (s & 0xFFFFFF) + rb + g
	}

	ag := ((d>>8)&0xFF00FF)*ia + 0x800080

	ag = (ag + ((ag >> 8) & 0xFF00FF)) & 0xFF00FF00

	return s + rb + ag
}

// premulScale scales all four channels by f/256.
func premulScale(c, f uint32) uint32 {
	ag := (((c >> 8) & 0xFF00FF) * f) & 0xFF00FF00
	rb := (((c & 0xFF00FF) * f) >> 8) & 0xFF00FF

	return ag | rb
}

// putImagePx writes an image pixel (premultiplied) times ga/256 over the frame.
func putImagePx(d *uint32, c, ga uint32, keep bool) {
	if ga < 256 {
		c = premulScale(c, ga)
	}

	if c >= 0xFF000000 {
		*d = c & (0xFFFFFF | keepAlpha(keep))
	} else if c != 0 {
		*d = premulOver(*d, c, keep)
	}
}

// bilerp is a bilinear tap of premultiplied pixels; fx, fy are 8-bit fractions.
func bilerp(c00, c10, c01, c11, fx, fy uint32) uint32 {
	w11 := fx * fy >> 8
	w10 := fx - w11
	w01 := fy - w11
	w00 := 256 - fx - fy + w11
	rb := ((c00&0xFF00FF)*w00 + (c10&0xFF00FF)*w10 +
		(c01&0xFF00FF)*w01 + (c11&0xFF00FF)*w11) >> 8 & 0xFF00FF
	ag := (((c00>>8)&0xFF00FF)*w00 + ((c10>>8)&0xFF00FF)*w10 +
		((c01>>8)&0xFF00FF)*w01 + ((c11>>8)&0xFF00FF)*w11) & 0xFF00FF00

	return ag | rb
}

// lerp2 is an 8-bit bilinear of four samples (fx, fy: 0..256).
func lerp2(a, b, c, d, fx, fy int) int {
	top := a*256 + (b-a)*fx
	bot := c*256 + (d-c)*fx

	return (top*256 + (bot-top)*fy + 32768) >> 16
}

// DrawImage composites a filtered source rectangle in image pixels (nil for all) with alpha, copying aligned 1:1 samples exactly.
func (r *Raster) DrawImage(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	if r.sink != nil {
		r.streamImage(x, y, w, h, img, src, alpha, flags)

		return
	}

	r.imageKeep(x, y, w, h, img, src, alpha, flags, r.alpha != 0)
}

func pixelAligned(x, y float32) bool {
	return x == floorf(x) && y == floorf(y)
}

// pixmapStorageOK checks for W*H ARGB words or an even size and W*H*3/2 NV12 bytes.
func pixmapStorageOK(img *Pixmap) bool {
	if img == nil || img.W <= 0 || img.H <= 0 {
		return false
	}

	if img.Format == PixmapARGB {
		return img.H <= len(img.PX)/img.W
	}

	rows := len(img.NV12) / img.W

	return (img.W|img.H)&1 == 0 && rows-img.H >= img.H/2
}

// imageMapping maps clipped destination pixels to source texels.
type imageMapping struct {
	x, y, w, h     float32
	sx, sy, sw, sh float32
	x0, y0, x1, y1 int
}

type scaledImage struct {
	key     PixmapKey
	mapping imageMapping
	pixels  []uint32
}

// Cache one filtered rectangle before compositing, only for immutable image frames.
func (r *Raster) scaledPixels(img *Pixmap, m imageMapping, ga uint32, keep bool) ([]uint32, bool) {
	width, height := m.x1-m.x0, m.y1-m.y0
	if img.Key == (PixmapKey{}) || img.Stream != 0 || width > maxScratchBytes/4/height {
		return nil, false
	}

	if r.scaled == nil {
		r.scaled = &scaledImage{}
	}

	s := r.scaled
	if s.key == img.Key && s.mapping == m {
		for y := m.y0; y < m.y1; y++ {
			row := r.row(y)[m.x0:m.x1]
			start := (y - m.y0) * width

			for i, c := range s.pixels[start : start+width] {
				putImagePx(&row[i], c, ga, keep)
			}
		}

		return nil, true
	}

	n := width * height
	if cap(s.pixels) < n {
		s.pixels = make([]uint32, n)
	}

	s.key, s.mapping = img.Key, m
	s.pixels = s.pixels[:n]

	return s.pixels, false
}

func (m imageMapping) aligned() bool {
	return m.w == m.sw && m.h == m.sh && pixelAligned(m.x, m.y) && pixelAligned(m.sx, m.sy)
}

func (r *Raster) imageKeep(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int, keep bool) {
	if !pixmapStorageOK(img) || !(alpha > 0) {
		return
	}

	x0, y0, x1, y1, ok := r.clipBox(x, y, x+w, y+h)
	if !ok {
		return
	}

	// the source rectangle, inside the image
	sx, sy := float32(0), float32(0)
	sw, sh := float32(img.W), float32(img.H)

	if src != nil {
		sx = clampf(src[0], 0, float32(img.W))
		sy = clampf(src[1], 0, float32(img.H))
		sw = clampf(src[2], 0, float32(img.W)-sx)
		sh = clampf(src[3], 0, float32(img.H)-sy)

		if !(sw > 0) || !(sh > 0) {
			return
		}
	}

	alpha = clampf(alpha, 0, 1)

	ga := uint32(alpha*256 + 0.5)
	nearest := flags&ImageNearest != 0
	m := imageMapping{x, y, w, h, sx, sy, sw, sh, x0, y0, x1, y1}

	if img.Format != PixmapARGB {
		if (img.W|img.H)&1 != 0 {
			return // NV12 is even-sized
		}

		r.rasterNV12(img, m, ga, nearest, keep)

		return
	}

	// 1:1 on whole pixels: a copy with blending
	if m.aligned() {
		for py := y0; py < y1; py++ {
			row := r.row(py)

			off := (py-int(y)+int(sy))*img.W + int(sx) - int(x)
			for px := x0; px < x1; px++ {
				putImagePx(&row[px], img.PX[off+px], ga, keep)
			}
		}

		return
	}

	r.scaleARGB(img, m, ga, nearest, keep)
}

func (m imageMapping) texelBounds(img *Pixmap) (int, int, int, int) {
	ix0, iy0 := int(m.sx), int(m.sy)
	ix1 := int(max(float32(ix0), ceilf(m.sx+m.sw)-1))
	iy1 := int(max(float32(iy0), ceilf(m.sy+m.sh)-1))
	// Fractional source coordinates can round beyond the last pixel.
	ix1 = min(ix1, img.W-1)
	iy1 = min(iy1, img.H-1)

	return ix0, iy0, ix1, iy1
}

func (r *Raster) scaleARGB(img *Pixmap, m imageMapping, ga uint32, nearest, keep bool) {
	var pixels []uint32

	if !nearest {
		var drawn bool

		pixels, drawn = r.scaledPixels(img, m, ga, keep)

		if drawn {
			return
		}
	}

	ix0, iy0, ix1, iy1 := m.texelBounds(img)
	kx, ky := m.sw/m.w, m.sh/m.h

	for py := m.y0; py < m.y1; py++ {
		row := r.row(py)
		// texel space, centers at .5
		v := m.sy + (float32(py)+0.5-m.y)*ky
		if !nearest {
			v -= 0.5
		}

		ty := int(floorf(v))
		fy := uint32(0)

		if !nearest {
			fy = uint32((v - float32(ty)) * 256)
		}

		ta, tb := clampi(ty, iy0, iy1), clampi(ty+1, iy0, iy1)
		ra := img.PX[ta*img.W : ta*img.W+img.W]
		rb := img.PX[tb*img.W : tb*img.W+img.W]

		for px := m.x0; px < m.x1; px++ {
			u := m.sx + (float32(px)+0.5-m.x)*kx
			if !nearest {
				u -= 0.5
			}

			tx := int(floorf(u))

			var c uint32

			if nearest {
				c = ra[clampi(tx, ix0, ix1)]
			} else {
				fx := uint32((u - float32(tx)) * 256)
				xa, xb := clampi(tx, ix0, ix1), clampi(tx+1, ix0, ix1)

				c = bilerp(ra[xa], ra[xb], rb[xa], rb[xb], fx, fy)
				if pixels != nil {
					pixels[(py-m.y0)*(m.x1-m.x0)+px-m.x0] = c
				}
			}

			putImagePx(&row[px], c, ga, keep)
		}
	}
}

// rasterNV12 draws a video frame: 1:1 per-pixel, or scaled with bilinear
// luma and bilinear chroma at half resolution (texel centers at .5).
func (r *Raster) rasterNV12(img *Pixmap, m imageMapping, ga uint32, nearest, keep bool) {
	coefficients := yuvCoefficients(img.Format)
	k := &coefficients

	iw := img.W
	uv := iw * img.H

	if m.aligned() {
		// 1:1: one luma sample and its chroma pair per pixel
		ox, oy := int(m.sx)-int(m.x), int(m.sy)-int(m.y)

		for py := m.y0; py < m.y1; py++ {
			row := r.row(py)
			ty := py + oy
			yOff := ty * iw
			uvOff := uv + (ty>>1)*iw

			if ga >= 256 {
				opaqueNV12(row, img, k, m.x0, m.x1, ox, yOff, uvOff, keep)

				continue
			}

			for px := m.x0; px < m.x1; px++ {
				tx := px + ox
				ci := uvOff + (tx & ^1)
				putImagePx(&row[px], yuvArgb(k, int(img.NV12[yOff+px+ox]),
					int(img.NV12[ci]), int(img.NV12[ci+1])), ga, keep)
			}
		}

		return
	}

	r.scaleNV12(img, k, m, ga, nearest, keep)
}

func opaqueNV12(row []uint32, img *Pixmap, k *[5]int, x0, x1, ox, yOff, uvOff int, keep bool) {
	// opaque (every video frame): the chroma terms once per pair, stored
	px := x0
	for px < x1 {
		tx := px + ox
		ci := uvOff + (tx & ^1)
		u := int(img.NV12[ci]) - 128
		v := int(img.NV12[ci+1]) - 128
		rv := k[1]*v + 32768
		gu := 32768 - k[2]*u - k[3]*v
		bu := k[4]*u + 32768
		n := 1

		if tx&1 == 0 {
			n = min(2, x1-px)
		}

		for ; n > 0; n-- {
			l := (int(img.NV12[yOff+px+ox]) - 16) * k[0]

			row[px] = uint32(clampByte((l+rv)>>16))<<16 |
				uint32(clampByte((l+gu)>>16))<<8 |
				uint32(clampByte((l+bu)>>16)) | keepAlpha(keep)
			px++
		}
	}
}

// nv12Scanline interpolates between adjacent luma and chroma rows.
type nv12Scanline struct {
	ya, yb, ca, cb []byte
	fy, fcy        int
	ix0, ix1       int
}

func (s *nv12Scanline) blend(row []uint32, k *[5]int, u, du, ub int64, ga uint32, keep bool) {
	for px := range row {
		uy, uc := u-ub, (u>>1)-32768

		u += du

		tx, tcx := int(uy>>16), int(uc>>16)
		fx := 0

		if ub != 0 {
			fx = int((uy >> 8) & 255)
		}

		fcx := int((uc >> 8) & 255)
		xa, xb := clampi(tx, s.ix0, s.ix1), clampi(tx+1, s.ix0, s.ix1)
		ca0 := clampi(tcx, s.ix0>>1, s.ix1>>1) * 2
		cb0 := clampi(tcx+1, s.ix0>>1, s.ix1>>1) * 2

		Y := lerp2(int(s.ya[xa]), int(s.ya[xb]), int(s.yb[xa]), int(s.yb[xb]), fx, s.fy)
		U := lerp2(int(s.ca[ca0]), int(s.ca[cb0]), int(s.cb[ca0]), int(s.cb[cb0]), fcx, s.fcy)
		V := lerp2(int(s.ca[ca0+1]), int(s.ca[cb0+1]), int(s.cb[ca0+1]), int(s.cb[cb0+1]), fcx, s.fcy)
		putImagePx(&row[px], yuvArgb(k, Y, U, V), ga, keep)
	}
}

func (r *Raster) scaleNV12(img *Pixmap, k *[5]int, m imageMapping, ga uint32, nearest, keep bool) {
	iw := img.W
	uv := iw * img.H
	// scaled: texel coordinates in 16.16 fixed point, stepped per pixel
	ix0, iy0, ix1, iy1 := m.texelBounds(img)
	kx, ky := m.sw/m.w, m.sh/m.h

	bias := float32(0)
	if !nearest {
		bias = 0.5
	}

	du := int64(kx * 65536)
	ub := int64(bias * 65536)

	for py := m.y0; py < m.y1; py++ {
		row := r.row(py)
		v := m.sy + (float32(py)+0.5-m.y)*ky
		vy, vc := v-bias, v*0.5-0.5
		ty, tc := int(floorf(vy)), int(floorf(vc))
		fy := 0

		if !nearest {
			fy = int((vy - float32(ty)) * 256)
		}

		fcy := int((vc - float32(tc)) * 256)
		ya := img.NV12[clampi(ty, iy0, iy1)*iw : clampi(ty, iy0, iy1)*iw+iw]
		yb := img.NV12[clampi(ty+1, iy0, iy1)*iw : clampi(ty+1, iy0, iy1)*iw+iw]
		caRow := clampi(tc, iy0>>1, iy1>>1) * iw
		cbRow := clampi(tc+1, iy0>>1, iy1>>1) * iw
		ca := img.NV12[uv+caRow : uv+caRow+iw]
		cb := img.NV12[uv+cbRow : uv+cbRow+iw]

		u := int64((m.sx + (float32(m.x0)+0.5-m.x)*kx) * 65536)
		line := nv12Scanline{ya, yb, ca, cb, fy, fcy, ix0, ix1}
		line.blend(row[m.x0:m.x1], k, u, du, ub, ga, keep)
	}
}
