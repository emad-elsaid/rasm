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

func (m imageMapping) aligned() bool {
	return m.w == m.sw && m.h == m.sh && pixelAligned(m.x, m.y) && pixelAligned(m.sx, m.sy)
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
