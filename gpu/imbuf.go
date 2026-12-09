// Image buffers: Blender's ImBuf reduced to one premultiplied 8-bit
// buffer per frame, plus the decode/scale/orient/crop path the kit
// needs. Faithful port of kit/intern/image/imbuf.c and filetype.c; the
// vendored C decoders are replaced by stdlib image/* and x/image per
// AGENTS.md.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"sync/atomic"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

// Decode limits (BK_IMB_MAX_SIDE, BK_IMB_MAX_PIXELS).
const (
	ImBufMaxSide   = 16384
	ImBufMaxPixels = 1 << 28
)

// Image formats (BK_IMAGE_*). The values match BUI_kit.h.
const (
	ImageNone = iota
	ImagePNG
	ImageJPEG
	ImageWebP
	ImageGIF
	ImageBMP
	ImageTGA
	ImageQOI
	ImageHDR
	ImagePNM
	ImageSVG
	ImageVideo
	ImageTIFF
	ImageEXR
	ImageAVIF
	ImageJXL
	ImageHEIC
)

// ImageInfo flags (BK_IMAGE_INFO_*).
const (
	ImageInfoVector   = 1 << 0
	ImageInfoNoWidth  = 1 << 1
	ImageInfoNoHeight = 1 << 2
	ImageInfoNoRatio  = 1 << 3
)

// CSS object-fit modes (BK_FIT_*).
const (
	FitFill = iota
	FitContain
	FitCover
	FitNone
	FitScaleDown
)

// FitWhole marks a cache key whose size is read by the decode (BK_FIT_WHOLE).
const FitWhole = 0x100

// ImageInfo is BKImageInfo: a source's header without pixels.
type ImageInfo struct {
	Format int
	Width  int
	Height int
	Frames int
	Flags  int
}

// ImageFit is BKImageFit: CSS object-fit inside a box.
type ImageFit struct {
	Fit   int
	BoxW  int
	BoxH  int
	PosX  float32
	PosY  float32
	Frame int
}

// ImagePlan is BKImPlan: how a decode becomes what is drawn.
type ImagePlan struct {
	IW, IH int
	Orient int
	FW, FH int
	Src    [4]float32
}

// ImBuf is BKImBuf. Rect holds Frames * X * Y premultiplied 0xAARRGGBB
// words, top-down rows.
type ImBuf struct {
	X, Y   int
	Frames int
	FType  int
	// PixmapFormat is BUI_PIXMAP_* (only ARGB is produced here).
	PixmapFormat PixmapFormat
	Stream       uint64
	SrcX, SrcY   int
	SrcFlags     int
	Crop         [4]float32
	Loops        int
	Key          uint64
	Size         int
	Delays       []int
	Rect         []uint32
}

var imbKey atomic.Uint64

func newImBufKey() uint64 { return imbKey.Add(1) }

// NewImBuf is imb_alloc: one buffer with uninitialized pixels.
func NewImBuf(x, y, frames int) *ImBuf {
	if x <= 0 || y <= 0 || frames <= 0 || x > ImBufMaxSide || y > ImBufMaxSide {
		return nil
	}
	if int64(x)*int64(y)*int64(frames) > ImBufMaxPixels {
		return nil
	}
	ib := &ImBuf{
		X: x, Y: y, Frames: frames,
		SrcX: x, SrcY: y,
		Key:          newImBufKey(),
		PixmapFormat: PixmapARGB,
		Rect:         make([]uint32, x*y*frames),
	}
	ib.Size = imbAllocationSize(frames, x, y)
	ib.Crop[2] = float32(x)
	ib.Crop[3] = float32(y)
	if frames > 1 {
		ib.Delays = make([]int, frames)
	}
	return ib
}

// imbAllocationSize is imb_alloc's ib->size: the header (96 bytes on the
// 64-bit target), the delays, padded to 16, then the pixels.
func imbAllocationSize(frames, x, y int) int {
	head := 96
	if frames > 1 {
		head += 4 * frames
	}
	head = (head + 15) &^ 15
	return head + 4*x*y*frames
}

func allocLike(ib *ImBuf, w, h int) *ImBuf {
	out := NewImBuf(w, h, ib.Frames)
	if out == nil {
		return nil
	}
	out.FType = ib.FType
	out.SrcX, out.SrcY = ib.SrcX, ib.SrcY
	out.SrcFlags = ib.SrcFlags
	out.Loops = ib.Loops // imb_scale/orient/crop keep it
	if ib.Delays != nil && out.Delays != nil {
		copy(out.Delays, ib.Delays)
	}
	return out
}

// Rekey is imb_rekey: the pixels changed in place.
func (ib *ImBuf) Rekey() {
	if ib != nil {
		ib.Key = newImBufKey()
	}
}

// Frame is BK_imbuf_pixels' frame form: one frame's premultiplied words.
func (ib *ImBuf) Frame(frame int) []uint32 { return ib.Pixels(frame) }

// SizeOf is BK_imbuf_size: size and frame count.
func (ib *ImBuf) SizeOf() (w, h, frames int) {
	if ib == nil {
		return 0, 0, 0
	}
	return ib.X, ib.Y, ib.Frames
}

// Format is BK_imbuf_format.
func (ib *ImBuf) Format() int {
	if ib == nil {
		return ImageNone
	}
	return ib.FType
}

func (ib *ImBuf) frameSlice(frame int) []uint32 {
	if ib == nil || frame < 0 || frame >= ib.Frames {
		return nil
	}
	n := ib.X * ib.Y
	return ib.Rect[frame*n : (frame+1)*n]
}

// Pixels is BK_imbuf_pixels: the frame's premultiplied words.
func (ib *ImBuf) Pixels(frame int) []uint32 {
	if ib == nil || ib.PixmapFormat != PixmapARGB {
		return nil
	}
	return ib.frameSlice(frame)
}

// Delay is BK_imbuf_delay: milliseconds, 0 for stills.
func (ib *ImBuf) Delay(frame int) int {
	if ib == nil || ib.Delays == nil || frame < 0 || frame >= ib.Frames {
		return 0
	}
	return ib.Delays[frame]
}

// LoopsCount is BK_imbuf_loops: 0 = forever.
func (ib *ImBuf) LoopsCount() int {
	if ib == nil {
		return 0
	}
	return ib.Loops
}

// ImBufSize is BK_imbuf_size.

// ImBufFormat is BK_imbuf_format.

// ImBufPixels is BK_imbuf_pixels.

// ImBufDelay is BK_imbuf_delay.

// ImBufLoops is BK_imbuf_loops.

// ImBufRGBA is BK_imbuf_rgba.

// ImBufTexture is BK_imbuf_texture.

// ImBufTextureUpdate is BK_imbuf_texture_update.

// RGBA is BK_imbuf_rgba: straight RGBA into dst (w*h*4 bytes).
func (ib *ImBuf) RGBA(frame int, dst []byte) bool {
	px := ib.Pixels(frame)
	if px == nil || len(dst) < len(px)*4 {
		return false
	}
	unpremultiply(dst, px, len(px))
	return true
}

// Pixmap is imb_pixmap: a frame handed to the raster.
func (ib *ImBuf) Pixmap(frame int) *Pixmap {
	px := ib.Pixels(frame)
	if px == nil {
		return nil
	}
	return &Pixmap{PX: px, W: ib.X, H: ib.Y, Key: ib.Key, Format: ib.PixmapFormat, Stream: ib.Stream}
}

// Premultiply is imb_premultiply_rgba.
func Premultiply(dst []uint32, rgba []byte, n int) {
	for i := 0; i < n; i++ {
		p := rgba[i*4:]
		a := uint32(p[3])
		if a == 255 {
			dst[i] = 0xFF000000 | uint32(p[0])<<16 | uint32(p[1])<<8 | uint32(p[2])
		} else {
			r := uint32(p[0])*a + 128
			g := uint32(p[1])*a + 128
			b := uint32(p[2])*a + 128
			r = (r + (r >> 8)) >> 8
			g = (g + (g >> 8)) >> 8
			b = (b + (b >> 8)) >> 8
			dst[i] = a<<24 | r<<16 | g<<8 | b
		}
	}
}

// Unpremultiply is imb_unpremultiply.

func unpremultiply(rgba []byte, src []uint32, n int) {
	for i := 0; i < n; i++ {
		c := src[i]
		a := c >> 24
		r := (c >> 16) & 0xFF
		g := (c >> 8) & 0xFF
		b := c & 0xFF
		if a != 0 && a < 255 {
			r = uint32(math.Min(255, float64((r*255+a/2)/a)))
			g = uint32(math.Min(255, float64((g*255+a/2)/a)))
			b = uint32(math.Min(255, float64((b*255+a/2)/a)))
		}
		p := rgba[i*4:]
		p[0] = uint8(r)
		p[1] = uint8(g)
		p[2] = uint8(b)
		p[3] = uint8(a)
	}
}

// FromRGBA is BK_imbuf_from_rgba: straight RGBA, any stride.
func FromRGBA(rgba []byte, w, h, stride int) *ImBuf {
	if rgba == nil || w <= 0 || h <= 0 {
		return nil
	}
	if stride <= 0 {
		stride = w * 4
	}
	if int64(stride) < int64(w)*4 ||
		int64(len(rgba)) < int64(h-1)*int64(stride)+int64(w)*4 {
		return nil
	}
	ib := NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}
	for y := 0; y < h; y++ {
		Premultiply(ib.Rect[y*w:(y+1)*w], rgba[y*stride:], w)
	}
	return ib
}

// FromARGB is BK_imbuf_from_argb: premultiplied 0xAARRGGBB words.
func FromARGB(argb []uint32, w, h int) *ImBuf {
	if argb == nil || w <= 0 || h <= 0 || len(argb) < w*h {
		return nil
	}
	ib := NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}
	copy(ib.Rect, argb[:w*h])
	return ib
}

// -- box-filter downscale (imb_scale) ---------------------------------

type boxTaps struct {
	first []int
	count []int
	w     []uint32
}

func newBoxTaps(src, dst int) *boxTaps {
	scale := float64(src) / float64(dst)
	maxTaps := int(math.Ceil(scale)) + 1
	t := &boxTaps{first: make([]int, dst), count: make([]int, dst), w: make([]uint32, dst*maxTaps)}
	w := t.w
	for i := 0; i < dst; i++ {
		a := float64(i) * scale
		b := float64(i+1) * scale
		i0 := int(a)
		i1 := int(math.Ceil(b))
		if i1 > src {
			i1 = src
		}
		sum := uint32(0)
		n := 0
		for k := i0; k < i1; k, n = k+1, n+1 {
			cover := math.Min(b, float64(k)+1) - math.Max(a, float64(k))
			w[n] = uint32(cover/scale*65536 + 0.5)
			sum += w[n]
		}
		if n > 0 {
			w[n-1] += 65536 - sum
		}
		t.first[i] = i0
		t.count[i] = n
		w = w[n:]
	}
	return t
}

func boxSum(p []uint32, step int, w []uint32, n int) uint32 {
	a, r, g, b := uint32(32768), uint32(32768), uint32(32768), uint32(32768)
	for k := 0; k < n; k++ {
		c := p[k*step]
		wk := w[k]
		a += (c >> 24) * wk
		r += ((c >> 16) & 0xFF) * wk
		g += ((c >> 8) & 0xFF) * wk
		b += (c & 0xFF) * wk
	}
	return ((a >> 16) << 24) | ((r >> 16) << 16) | ((g >> 16) << 8) | (b >> 16)
}

func boxFrame(src []uint32, sw, sh int, dst []uint32, dw, dh int, tmp []uint32, tx, ty *boxTaps) {
	rows := src
	if tx != nil {
		for y := 0; y < sh; y++ {
			s := src[y*sw:]
			d := tmp[y*dw:]
			wi := 0
			for x := 0; x < dw; x++ {
				n := tx.count[x]
				d[x] = boxSum(s[tx.first[x]:], 1, tx.w[wi:wi+n], n)
				wi += n
			}
		}
		rows = tmp
	}
	if ty != nil {
		wi := 0
		for y := 0; y < dh; y++ {
			s := rows[ty.first[y]*dw:]
			d := dst[y*dw:]
			n := ty.count[y]
			w := ty.w[wi : wi+n]
			for x := 0; x < dw; x++ {
				d[x] = boxSum(s[x:], dw, w, n)
			}
			wi += n
		}
	} else {
		copy(dst, rows[:dw*dh])
	}
}

func imbScale(ib *ImBuf, w, h int) *ImBuf {
	if ib == nil || w <= 0 || h <= 0 || (w >= ib.X && h >= ib.Y) {
		return ib
	}
	w = min(w, ib.X)
	h = min(h, ib.Y)
	out := allocLike(ib, w, h)
	if out == nil {
		return ib
	}
	sx, sy := w != ib.X, h != ib.Y
	var tx, ty *boxTaps
	if sx {
		tx = newBoxTaps(ib.X, w)
	}
	if sy {
		ty = newBoxTaps(ib.Y, h)
	}
	var tmp []uint32
	if sx && sy {
		tmp = make([]uint32, w*ib.Y)
	}
	for f := 0; f < ib.Frames; f++ {
		pass := out.frameSlice(f)
		if sx && sy {
			pass = tmp
		}
		boxFrame(ib.frameSlice(f), ib.X, ib.Y, out.frameSlice(f), w, h, pass, tx, ty)
	}
	return out
}

func imbCrop(ib *ImBuf, x, y, w, h int) *ImBuf {
	x = clampi(x, 0, ib.X-1)
	y = clampi(y, 0, ib.Y-1)
	w = clampi(w, 1, ib.X-x)
	h = clampi(h, 1, ib.Y-y)
	if w == ib.X && h == ib.Y {
		return ib
	}
	out := allocLike(ib, w, h)
	if out == nil {
		return ib
	}
	for f := 0; f < ib.Frames; f++ {
		src := ib.frameSlice(f)
		dst := out.frameSlice(f)
		for r := 0; r < h; r++ {
			copy(dst[r*w:(r+1)*w], src[(y+r)*ib.X+x:(y+r)*ib.X+x+w])
		}
	}
	return out
}

func imbOrient(ib *ImBuf, o int) *ImBuf {
	if o < 2 || o > 8 {
		return ib
	}
	w, h := ib.X, ib.Y
	swap := o >= 5
	out := allocLike(ib, w, h)
	if swap {
		out.X, out.Y = h, w
		out.Rect = make([]uint32, out.X*out.Y*out.Frames)
		out.Size = imbAllocationSize(out.Frames, out.X, out.Y)
		out.Crop[2], out.Crop[3] = float32(out.X), float32(out.Y)
		out.SrcX, out.SrcY = ib.SrcY, ib.SrcX
	}
	ow, oh := out.X, out.Y
	for f := 0; f < ib.Frames; f++ {
		s := ib.frameSlice(f)
		d := out.frameSlice(f)
		for dy := 0; dy < oh; dy++ {
			for dx := 0; dx < ow; dx++ {
				var sx, sy int
				switch o {
				case 2:
					sx, sy = w-1-dx, dy
				case 3:
					sx, sy = w-1-dx, h-1-dy
				case 4:
					sx, sy = dx, h-1-dy
				case 5:
					sx, sy = dy, dx
				case 6:
					sx, sy = dy, h-1-dx
				case 7:
					sx, sy = w-1-dy, h-1-dx
				default:
					sx, sy = w-1-dy, dx
				}
				d[dy*ow+dx] = s[sy*w+sx]
			}
		}
	}
	return out
}

// -- CSS object fit / decode plan (imbuf.c, filetype.c) ----------------

// ImageFitApply is bk_image_fit: the visible rect in the box and in the image.
func ImageFitApply(f ImageFit, iw, ih int, dst, src *[4]float32) {
	bw := float32(iw)
	if f.BoxW > 0 {
		bw = float32(f.BoxW)
	}
	bh := float32(ih)
	if f.BoxH > 0 {
		bh = float32(f.BoxH)
	}
	kx := bw / float32(iw)
	ky := bh / float32(ih)
	var sx, sy float32
	switch f.Fit {
	case FitFill:
		sx, sy = kx, ky
	case FitCover:
		sx = fmaxf(kx, ky)
		sy = sx
	case FitNone:
		sx, sy = 1, 1
	case FitScaleDown:
		sx = fminf(1, fminf(kx, ky))
		sy = sx
	default:
		sx = fminf(kx, ky)
		sy = sx
	}
	w, h := float32(iw)*sx, float32(ih)*sy
	x := (bw - w) * f.PosX
	y := (bh - h) * f.PosY
	x0, y0 := fmaxf(0, x), fmaxf(0, y)
	x1, y1 := fminf(bw, x+w), fminf(bh, y+h)
	dst[0], dst[1] = x0, y0
	dst[2] = fmaxf(0, x1-x0)
	dst[3] = fmaxf(0, y1-y0)
	src[0] = (x0 - x) / sx
	src[1] = (y0 - y) / sy
	src[2] = dst[2] / sx
	src[3] = dst[3] / sy
}

// FitWithin is imb_fit_within: contain in max_w x max_h (0: free).
func FitWithin(maxW, maxH int) ImageFit {
	f := ImageFit{Fit: FitContain, BoxW: maxW, BoxH: maxH, PosX: 0.5, PosY: 0.5}
	if maxW > 0 || maxH > 0 {
		if maxW <= 0 {
			f.BoxW = ImBufMaxSide
		}
		if maxH <= 0 {
			f.BoxH = ImBufMaxSide
		}
	}
	return f
}

// ImagePlanFor is imb_plan.
func ImagePlanFor(t ImageFit, iw, ih, orient int, vector bool) (ImagePlan, bool) {
	var p ImagePlan
	var dst [4]float32
	ImageFitApply(t, iw, ih, &dst, &p.Src)
	if dst[2] < 0.5 || dst[3] < 0.5 {
		return p, false
	}
	capW := ImBufMaxSide
	if !vector {
		capW = max(1, int(math.Ceil(float64(p.Src[2]))))
	}
	capH := ImBufMaxSide
	if !vector {
		capH = max(1, int(math.Ceil(float64(p.Src[3]))))
	}
	ow := clampi(int(math.Round(float64(dst[2]))), 1, capW)
	oh := clampi(int(math.Round(float64(dst[3]))), 1, capH)
	fx := float64(ow) / float64(p.Src[2])
	fy := float64(oh) / float64(p.Src[3])
	kx, ky := fx, fy
	if !vector {
		kx = math.Min(1, fx)
		ky = math.Min(1, fy)
	}
	p.IW, p.IH, p.Orient = iw, ih, orient
	p.FW = clampi(int(math.Round(float64(iw)*kx)), 1, ImBufMaxSide)
	p.FH = clampi(int(math.Round(float64(ih)*ky)), 1, ImBufMaxSide)
	return p, true
}

// WholeFit is imb_whole_fit: the whole-image decode for a box.
func WholeFit(info ImageInfo, want ImageFit) (ImageFit, bool) {
	var dst, src [4]float32
	ImageFitApply(want, info.Width, info.Height, &dst, &src)
	if dst[2] < 0.5 || dst[3] < 0.5 {
		return ImageFit{}, false
	}
	step := func(s float64) float64 {
		return math.Exp2(math.Ceil(math.Log2(s)*4-1e-6) / 4)
	}
	if info.Flags&ImageInfoVector != 0 {
		sx := float64(dst[2]) / float64(src[2])
		sy := float64(dst[3]) / float64(src[3])
		return ImageFit{
			Fit: FitFill, BoxW: clampi(int(math.Round(float64(info.Width)*sx)), 1, ImBufMaxSide),
			BoxH: clampi(int(math.Round(float64(info.Height)*sy)), 1, ImBufMaxSide),
			PosX: 0.5, PosY: 0.5, Frame: want.Frame,
		}, true
	}
	scale := math.Max(float64(dst[2])/float64(src[2]), float64(dst[3])/float64(src[3]))
	cap := math.Min(1, step(scale))
	return ImageFit{
		Fit: FitFill, BoxW: max(1, int(math.Round(float64(info.Width)*cap))),
		BoxH: max(1, int(math.Round(float64(info.Height)*cap))),
		PosX: 0.5, PosY: 0.5, Frame: want.Frame,
	}, true
}

// Finish is imb_finish: scale, orient and crop a decode to the plan.
func Finish(ib *ImBuf, p *ImagePlan) *ImBuf {
	swap := p.Orient >= 5
	if swap {
		ib = imbScale(ib, p.FH, p.FW)
	} else {
		ib = imbScale(ib, p.FW, p.FH)
	}
	ib = imbOrient(ib, p.Orient)
	kx := float64(ib.X) / float64(p.IW)
	ky := float64(ib.Y) / float64(p.IH)
	cx, cy := float64(p.Src[0])*kx, float64(p.Src[1])*ky
	cw, ch := float64(p.Src[2])*kx, float64(p.Src[3])*ky
	px := int(math.Floor(cx + 1e-6))
	py := int(math.Floor(cy + 1e-6))
	pw := max(1, min(ib.X, int(math.Ceil(cx+cw-1e-6)))-px)
	ph := max(1, min(ib.Y, int(math.Ceil(cy+ch-1e-6)))-py)
	ib = imbCrop(ib, px, py, pw, ph)
	ib.SrcX, ib.SrcY = p.IW, p.IH
	ib.Crop[0] = float32(cx - float64(px))
	ib.Crop[1] = float32(cy - float64(py))
	ib.Crop[2] = float32(math.Min(cw, float64(ib.X)-float64(ib.Crop[0])))
	ib.Crop[3] = float32(math.Min(ch, float64(ib.Y)-float64(ib.Crop[1])))
	return ib
}

// -- format probing ----------------------------------------------------

func isPNG(d []byte) bool {
	return len(d) >= 8 && bytes.Equal(d[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A})
}

func isJPEG(d []byte) bool { return len(d) >= 3 && d[0] == 0xFF && d[1] == 0xD8 && d[2] == 0xFF }

func isGIF(d []byte) bool {
	return len(d) >= 6 && (bytes.Equal(d[:6], []byte("GIF87a")) || bytes.Equal(d[:6], []byte("GIF89a")))
}

func isWebP(d []byte) bool {
	return len(d) >= 16 && bytes.Equal(d[:4], []byte("RIFF")) && bytes.Equal(d[8:12], []byte("WEBP"))
}

func isBMP(d []byte) bool { return len(d) >= 14 && d[0] == 'B' && d[1] == 'M' }

func isTIFF(d []byte) bool {
	return len(d) >= 8 &&
		((d[0] == 'I' && d[1] == 'I' && (d[2] == 42 || d[2] == 43) && d[3] == 0) ||
			(d[0] == 'M' && d[1] == 'M' && d[2] == 0 && (d[3] == 42 || d[3] == 43)))
}

// DetectFormat returns the BK_IMAGE_* of a buffer's magic, or ImageNone.
// The order is BK_IMB_FILE_TYPES' (filetype.c): magic formats first, TGA
// (no signature) last.
func DetectFormat(d []byte) int {
	if len(d) < 4 { // imb_file_type's minimum
		return ImageNone
	}
	switch {
	case isPNG(d):
		return ImagePNG
	case isJPEG(d):
		return ImageJPEG
	case isWebP(d):
		return ImageWebP
	case isGIF(d):
		return ImageGIF
	case isBMP(d):
		return ImageBMP
	case isQOI(d):
		return ImageQOI
	case isHDR(d):
		return ImageHDR
	case isPNM(d):
		return ImagePNM
	case isTIFF(d):
		return ImageTIFF
	case svgDetect(d):
		return ImageSVG
	case isTGA(d):
		return ImageTGA
	}
	return ImageNone
}

// ImageFormatName is BK_image_format_name.
func ImageFormatName(format int) string {
	switch format {
	case ImagePNG:
		return "png"
	case ImageJPEG:
		return "jpeg"
	case ImageWebP:
		return "webp"
	case ImageGIF:
		return "gif"
	case ImageBMP:
		return "bmp"
	case ImageTGA:
		return "tga"
	case ImageQOI:
		return "qoi"
	case ImageHDR:
		return "hdr"
	case ImagePNM:
		return "pnm"
	case ImageSVG:
		return "svg"
	case ImageTIFF:
		return "tiff"
	case ImageEXR:
		return "exr"
	case ImageAVIF:
		return "avif"
	case ImageJXL:
		return "jxl"
	case ImageHEIC:
		return "heic"
	}
	return ""
}

// Probe is BK_image_probe: header size and frame count.
func Probe(data []byte) (ImageInfo, bool) {
	format := DetectFormat(data)
	if format == ImageNone {
		return ImageInfo{}, false
	}
	info := ImageInfo{Format: format, Frames: 1}
	switch format {
	case ImagePNG:
		c, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height
	case ImageJPEG:
		c, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height
		if jpegOrientation(data) >= 5 {
			info.Width, info.Height = info.Height, info.Width
		}
	case ImageGIF:
		w, h, frames, loops, ok := gifInfo(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height, info.Frames = w, h, max(1, frames)
		_ = loops
	case ImageWebP:
		w, h, frames, _, animated, ok := webpInfo(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height, info.Frames = w, h, max(1, frames)
		if !animated {
			info.Frames = 1
		}
	case ImageBMP:
		c, err := bmp.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height
	case ImageTIFF:
		c, err := tiff.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height
		if tiffOrientation(data) >= 5 {
			info.Width, info.Height = info.Height, info.Width
		}
	case ImageQOI:
		h, ok := qoiHeaderOf(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = h.w, h.h
	case ImageHDR:
		w, h, _, ok := hdrHeader(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = w, h
	case ImagePNM:
		_, w, h, _, _, ok := pnmHeader(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = w, h
	case ImageSVG:
		svg, ok := probeSVG(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height, info.Flags = svg.Width, svg.Height, svg.Flags
	case ImageTGA:
		t, _, ok := tgaConfig(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = t.w, t.h
	}
	if info.Width <= 0 || info.Height <= 0 || info.Width > ImBufMaxSide || info.Height > ImBufMaxSide {
		return ImageInfo{}, false
	}
	return info, true
}

// ProbeFile is BK_image_probe_file: the header is at the start; a
// JPEG's EXIF may sit past 64 KiB, so a failed short read retries whole.
func ProbeFile(path string) (ImageInfo, bool) {
	if path == "" {
		return ImageInfo{}, false
	}
	data, err := readFileMax(path, 64*1024)
	if err == nil {
		if info, ok := Probe(data); ok {
			return info, true
		}
		if len(data) < 64*1024 {
			return ImageInfo{}, false
		}
	}
	data, err = os.ReadFile(path)
	if err != nil {
		return ImageInfo{}, false
	}
	return Probe(data)
}

func readFileMax(path string, max int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if max <= 0 {
		return io.ReadAll(f)
	}
	return io.ReadAll(io.LimitReader(f, int64(max)))
}

// -- orientation (imb_tiff_orientation, imb_jpeg_orientation) ----------

func rd16(d []byte, le bool) int {
	if le {
		return int(d[0]) | int(d[1])<<8
	}
	return int(d[0])<<8 | int(d[1])
}

func rd32(d []byte, le bool) uint32 {
	if le {
		return uint32(d[0]) | uint32(d[1])<<8 | uint32(d[2])<<16 | uint32(d[3])<<24
	}
	return uint32(d[0])<<24 | uint32(d[1])<<16 | uint32(d[2])<<8 | uint32(d[3])
}

// TIFFOrientation is imb_tiff_orientation: the IFD0 Orientation tag (1..8).
func TIFFOrientation(tiff []byte) int {
	if len(tiff) < 8 || !((tiff[0] == 'I' && tiff[1] == 'I') || (tiff[0] == 'M' && tiff[1] == 'M')) {
		return 1
	}
	le := tiff[0] == 'I'
	ifd := int(rd32(tiff[4:], le))
	if ifd > len(tiff)-2 {
		return 1
	}
	count := rd16(tiff[ifd:], le)
	for i := 0; i < count; i++ {
		e := ifd + 2 + i*12
		if e+12 > len(tiff) {
			break
		}
		if rd16(tiff[e:], le) == 0x0112 {
			v := rd16(tiff[e+8:], le)
			if v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

func tiffOrientation(d []byte) int { return TIFFOrientation(d) }

// JPEGOrientation is imb_jpeg_orientation.
func JPEGOrientation(mem []byte) int {
	p := 2
	for p+4 <= len(mem) && mem[p] == 0xFF {
		marker := mem[p+1]
		if marker == 0xD8 || (marker >= 0xD0 && marker <= 0xD7) || marker == 0x01 {
			p += 2
			continue
		}
		if marker == 0xDA || marker == 0xD9 {
			break
		}
		ln := int(mem[p+2])<<8 | int(mem[p+3])
		if ln < 2 || p+2+ln > len(mem) {
			break
		}
		if marker == 0xE1 && ln >= 8 && bytes.Equal(mem[p+4:p+10], []byte("Exif\x00\x00")) {
			return TIFFOrientation(mem[p+10 : p+2+ln])
		}
		p += 2 + ln
	}
	return 1
}

func jpegOrientation(d []byte) int { return JPEGOrientation(d) }

// -- decoder dispatch (imb_load) ---------------------------------------

func decodeStill(data []byte, format int) image.Image {
	r := bytes.NewReader(data)
	var (
		img image.Image
		err error
	)
	switch format {
	case ImagePNG:
		img, err = png.Decode(r)
	case ImageJPEG:
		img, err = jpeg.Decode(r)
	case ImageWebP:
		img, err = webp.Decode(r)
	case ImageBMP:
		img, err = bmp.Decode(r)
	case ImageTIFF:
		img, err = tiff.Decode(r)
	}
	if err != nil {
		return nil
	}
	return img
}

// imageToImBuf converts any image.Image to premultiplied 0xAARRGGBB.
func imageToImBuf(img image.Image) *ImBuf {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	ib := NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), img, b.Min, draw.Src)
	for y := 0; y < h; y++ {
		Premultiply(ib.Rect[y*w:(y+1)*w], nrgba.Pix[y*nrgba.Stride:], w)
	}
	return ib
}

// wuffsPremulPixel is Wuffs' 16-bit premultiply (PNG/BMP/GIF/TGA/QOI).
func wuffsPremulPixel(r, g, b, a uint8) uint32 {
	if a == 0 {
		return 0
	}
	a16 := uint32(a) * 0x10201 // 0x101 * 0x101
	m := func(c uint8) uint32 { return ((uint32(c) * a16) / 0xFFFF) >> 8 }
	return uint32(a)<<24 | m(r)<<16 | m(g)<<8 | m(b)
}

// imageToImBufWuffs is imageToImBuf for Wuffs-backed formats.
func imageToImBufWuffs(img image.Image) *ImBuf {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	ib := NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), img, b.Min, draw.Src)
	for y := 0; y < h; y++ {
		row := nrgba.Pix[y*nrgba.Stride:]
		for x := 0; x < w; x++ {
			ib.Rect[y*w+x] = wuffsPremulPixel(row[x*4], row[x*4+1], row[x*4+2], row[x*4+3])
		}
	}
	return ib
}

// imageToImBufPremul is for a source that is already premultiplied
// (rasterx's *image.RGBA): copy the words without a straight/premul trip.
func imageToImBufPremul(img image.Image) *ImBuf {
	rgba, ok := img.(*image.RGBA)
	if !ok {
		return imageToImBuf(img)
	}
	b := rgba.Bounds()
	w, h := b.Dx(), b.Dy()
	ib := NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := rgba.PixOffset(b.Min.X+x, b.Min.Y+y)
			r, g, bl, a := rgba.Pix[i], rgba.Pix[i+1], rgba.Pix[i+2], rgba.Pix[i+3]
			ib.Rect[y*w+x] = uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(bl)
		}
	}
	return ib
}

func premulPixel(r, g, b, a uint8) uint32 {
	if a == 255 {
		return 0xFF000000 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
	}
	if a == 0 {
		return 0
	}
	pr := uint32(r)*uint32(a) + 128
	pg := uint32(g)*uint32(a) + 128
	pb := uint32(b)*uint32(a) + 128
	pr = (pr + (pr >> 8)) >> 8
	pg = (pg + (pg >> 8)) >> 8
	pb = (pb + (pb >> 8)) >> 8
	return uint32(a)<<24 | pr<<16 | pg<<8 | pb
}

func overPremul(dst, src uint32) uint32 {
	sa := src >> 24
	if sa == 255 {
		return src
	}
	if src == 0 {
		return dst
	}
	ia := 255 - sa
	r := (src>>16)&0xFF + (((dst>>16)&0xFF)*ia+127)/255
	g := (src>>8)&0xFF + (((dst>>8)&0xFF)*ia+127)/255
	b := src&0xFF + ((dst&0xFF)*ia+127)/255
	a := sa + (dst>>24)*ia/255
	if r > 255 {
		r = 255
	}
	if g > 255 {
		g = 255
	}
	if b > 255 {
		b = 255
	}
	if a > 255 {
		a = 255
	}
	return a<<24 | r<<16 | g<<8 | b
}

func clearRect(canvas []uint32, w int, x, y, rw, rh int) {
	for yy := y; yy < y+rh; yy++ {
		if yy < 0 {
			continue
		}
		row := yy * w
		for xx := x; xx < x+rw; xx++ {
			if xx >= 0 && xx < w && row+xx >= 0 && row+xx < len(canvas) {
				canvas[row+xx] = 0
			}
		}
	}
}

// -- GIF -----------------------------------------------------------------

func gifInfo(d []byte) (w, h, frames, loops int, ok bool) {
	if len(d) < 13 || !isGIF(d) {
		return 0, 0, 0, 0, false
	}
	w = int(binary.LittleEndian.Uint16(d[6:8]))
	h = int(binary.LittleEndian.Uint16(d[8:10]))
	if w <= 0 || h <= 0 {
		return 0, 0, 0, 0, false
	}
	p := 13
	if d[10]&0x80 != 0 {
		p += 3 * (1 << ((d[10] & 7) + 1))
	}
	for p < len(d) {
		switch d[p] {
		case 0x3B:
			return w, h, frames, loops, frames > 0
		case 0x21:
			p++
			if p >= len(d) {
				return 0, 0, 0, 0, false
			}
			label := d[p]
			p++
			var first []byte
			for p < len(d) {
				n := int(d[p])
				p++
				if n == 0 {
					break
				}
				if p+n > len(d) {
					return 0, 0, 0, 0, false
				}
				block := d[p : p+n]
				if first == nil && label == 0xFF {
					first = block
				} else if len(first) == 11 && string(first) == "NETSCAPE2.0" && n >= 3 && block[0] == 1 {
					loops = int(block[1]) | int(block[2])<<8
				}
				p += n
			}
		case 0x2C:
			if p+10 > len(d) {
				return 0, 0, 0, 0, false
			}
			frames++
			packed := d[p+9]
			p += 10
			if packed&0x80 != 0 {
				p += 3 * (1 << ((packed & 7) + 1))
			}
			if p >= len(d) {
				return 0, 0, 0, 0, false
			}
			p++ // LZW minimum code size
			for p < len(d) {
				n := int(d[p])
				p++
				if n == 0 {
					break
				}
				p += n
				if p > len(d) {
					return 0, 0, 0, 0, false
				}
			}
		default:
			return 0, 0, 0, 0, false
		}
	}
	return w, h, frames, loops, frames > 0
}

func animDelay(ms int) int {
	if float64(ms) <= 10.5 {
		return 100
	}
	return ms
}

func decodeGIF(data []byte) *ImBuf {
	w, h, _, _, ok := gifInfo(data)
	if !ok {
		return nil
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil || len(g.Image) == 0 {
		return nil
	}
	loops := g.LoopCount
	switch {
	case loops == 0: // the Netscape count 0: forever
	case loops < 0: // no Netscape extension
		if len(g.Image) > 1 {
			loops = 1
		} else {
			loops = 0
		}
	default: // Wuffs reports the Netscape count N (0 < N <= 65535) as N+1
		loops++
	}
	maxFrames := max(1, (1<<25)/(w*h))
	if len(g.Image) > maxFrames {
		g.Image = g.Image[:maxFrames]
		if len(g.Delay) > maxFrames {
			g.Delay = g.Delay[:maxFrames]
		}
		if len(g.Disposal) > maxFrames {
			g.Disposal = g.Disposal[:maxFrames]
		}
	}
	ib := NewImBuf(w, h, len(g.Image))
	if ib == nil {
		return nil
	}
	ib.Loops = loops
	canvas := make([]uint32, w*h)
	var saved []uint32
	prevDisposal := byte(0)
	var prev image.Rectangle
	for i, frame := range g.Image {
		if i > 0 {
			switch prevDisposal {
			case gif.DisposalBackground:
				clearRect(canvas, w, prev.Min.X, prev.Min.Y, prev.Dx(), prev.Dy())
			case gif.DisposalPrevious:
				copy(canvas, saved)
			}
		}
		if i < len(g.Disposal) && g.Disposal[i] == gif.DisposalPrevious {
			saved = append(saved[:0], canvas...)
		}
		b := frame.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c := color.NRGBAModel.Convert(frame.At(x, y)).(color.NRGBA)
				if c.A == 0 {
					continue
				}
				src := premulPixel(c.R, c.G, c.B, c.A)
				dst := &canvas[y*w+x]
				*dst = overPremul(*dst, src)
			}
		}
		copy(ib.frameSlice(i), canvas)
		if ib.Delays != nil && i < len(g.Delay) {
			ib.Delays[i] = animDelay(g.Delay[i] * 10)
		}
		prevDisposal = gif.DisposalNone
		if i < len(g.Disposal) {
			prevDisposal = g.Disposal[i]
		}
		prev = b
	}
	return ib
}

// -- animated WebP -------------------------------------------------------

type webpFrame struct {
	x, y, w, h int
	duration   int
	flags      byte
	data       []byte
}

func u24(d []byte) int { return int(d[0]) | int(d[1])<<8 | int(d[2])<<16 }

func put24(d []byte, v int) {
	d[0] = byte(v)
	d[1] = byte(v >> 8)
	d[2] = byte(v >> 16)
}

// webpInfo parses the RIFF chunks: canvas size, frame count, loop count.
func webpInfo(d []byte) (w, h, frames, loops int, animated, ok bool) {
	if !isWebP(d) {
		return 0, 0, 0, 0, false, false
	}
	p := 12
	for p+8 <= len(d) {
		id := string(d[p : p+4])
		n := int(binary.LittleEndian.Uint32(d[p+4 : p+8]))
		p += 8
		if n < 0 || p+n > len(d) {
			n = len(d) - p
		}
		if n < 0 {
			break
		}
		switch id {
		case "VP8X":
			if n < 10 {
				return 0, 0, 0, 0, false, false
			}
			flags := d[p]
			animated = flags&0x02 != 0
			w = 1 + u24(d[p+4:p+7])
			h = 1 + u24(d[p+7:p+10])
		case "ANIM":
			if n >= 6 {
				loops = int(binary.LittleEndian.Uint16(d[p+4 : p+6]))
			}
		case "ANMF":
			if n >= 16 {
				frames++
			}
		}
		p += n
		if n&1 != 0 {
			p++
		}
	}
	if frames == 0 {
		c, err := webp.DecodeConfig(bytes.NewReader(d))
		if err != nil {
			return 0, 0, 0, 0, false, false
		}
		return c.Width, c.Height, 1, 0, false, true
	}
	if w <= 0 || h <= 0 {
		return 0, 0, 0, 0, false, false
	}
	return w, h, frames, loops, animated, true
}

func webpFrames(d []byte) []webpFrame {
	if !isWebP(d) {
		return nil
	}
	var out []webpFrame
	p := 12
	for p+8 <= len(d) {
		id := string(d[p : p+4])
		n := int(binary.LittleEndian.Uint32(d[p+4 : p+8]))
		p += 8
		if p+n > len(d) {
			n = len(d) - p
		}
		if n < 0 {
			break
		}
		if id == "ANMF" && n >= 16 {
			fr := webpFrame{
				x: 2 * u24(d[p:p+3]), y: 2 * u24(d[p+3:p+6]), // ANMF stores 2-pixel units
				w: 1 + u24(d[p+6:p+9]), h: 1 + u24(d[p+9:p+12]),
				duration: u24(d[p+12 : p+15]), flags: d[p+15],
			}
			fr.data = append([]byte(nil), d[p+16:p+n]...)
			out = append(out, fr)
		}
		p += n
		if n&1 != 0 {
			p++
		}
	}
	return out
}

func webpHasAlphaChunk(d []byte) bool {
	p := 0
	for p+8 <= len(d) {
		id := string(d[p : p+4])
		n := int(binary.LittleEndian.Uint32(d[p+4 : p+8]))
		p += 8
		if p+n > len(d) {
			n = len(d) - p
		}
		if n < 0 {
			return false
		}
		if id == "ALPH" {
			return true
		}
		p += n
		if n&1 != 0 {
			p++
		}
	}
	return false
}

func appendWebPChunk(body []byte, id string, payload []byte) []byte {
	body = append(body, id...)
	var sz [4]byte
	binary.LittleEndian.PutUint32(sz[:], uint32(len(payload)))
	body = append(body, sz[:]...)
	body = append(body, payload...)
	if len(payload)&1 != 0 {
		body = append(body, 0)
	}
	return body
}

// webpFrameStill wraps an ANMF frame's subchunks in RIFF/WEBP so the
// x/image decoder can read it as a still (the only pure-Go VP8 path).
func webpFrameStill(fr webpFrame) []byte {
	body := []byte("WEBP")
	if webpHasAlphaChunk(fr.data) {
		vp8x := make([]byte, 10)
		vp8x[0] = 0x10 // alpha
		put24(vp8x[4:7], fr.w-1)
		put24(vp8x[7:10], fr.h-1)
		body = appendWebPChunk(body, "VP8X", vp8x)
	}
	body = append(body, fr.data...)
	out := make([]byte, 0, 8+len(body))
	out = append(out, "RIFF"...)
	var sz [4]byte
	binary.LittleEndian.PutUint32(sz[:], uint32(len(body)))
	out = append(out, sz[:]...)
	out = append(out, body...)
	return out
}

func decodeWebPAnim(data []byte) *ImBuf {
	w, h, _, loops, animated, ok := webpInfo(data)
	if !ok || !animated {
		return nil
	}
	frames := webpFrames(data)
	if len(frames) == 0 {
		return nil
	}
	maxFrames := max(1, (1<<25)/(w*h))
	if len(frames) > maxFrames {
		frames = frames[:maxFrames]
	}
	ib := NewImBuf(w, h, len(frames))
	if ib == nil {
		return nil
	}
	ib.Loops = loops
	canvas := make([]uint32, w*h)
	prevDispose := false
	var prev webpFrame
	for i, fr := range frames {
		if i > 0 && prevDispose {
			clearRect(canvas, w, prev.x, prev.y, prev.w, prev.h)
		}
		img := decodeStill(webpFrameStill(fr), ImageWebP)
		if img == nil {
			return nil
		}
		fimg := imageToImBuf(img)
		if fimg == nil {
			return nil
		}
		if fr.w <= 0 || fr.h <= 0 || fr.x < 0 || fr.y < 0 ||
			fr.x+fr.w > w || fr.y+fr.h > h || fimg.X < fr.w || fimg.Y < fr.h {
			return nil // the frame must fit its canvas and its bitmap
		}
		blend := fr.flags&0x02 == 0 // bit1: no-blend
		for yy := 0; yy < fr.h; yy++ {
			cy := fr.y + yy
			if cy < 0 || cy >= h {
				continue
			}
			for xx := 0; xx < fr.w; xx++ {
				cx := fr.x + xx
				if cx < 0 || cx >= w {
					continue
				}
				src := fimg.Rect[yy*fimg.X+xx]
				if blend {
					canvas[cy*w+cx] = overPremul(canvas[cy*w+cx], src)
				} else {
					canvas[cy*w+cx] = src
				}
			}
		}
		copy(ib.frameSlice(i), canvas)
		if ib.Delays != nil {
			ib.Delays[i] = animDelay(fr.duration)
		}
		prevDispose = fr.flags&0x01 != 0 // bit0: dispose to background
		prev = fr
	}
	return ib
}

// -- the load path (filetype.c) ----------------------------------------

func extractFrame(ib *ImBuf, frame int) *ImBuf {
	src := ib.frameSlice(frame)
	if src == nil {
		return nil
	}
	out := NewImBuf(ib.X, ib.Y, 1)
	if out == nil {
		return nil
	}
	copy(out.Rect, src)
	out.FType = ib.FType
	out.SrcFlags = ib.SrcFlags
	out.Crop = ib.Crop
	out.SrcX, out.SrcY = ib.SrcX, ib.SrcY
	return out
}

// DecodeFit is imb_load: probe, decode, scale, crop, orient.
func DecodeFit(data []byte, target ImageFit) (*ImBuf, error) {
	info, ok := Probe(data)
	if !ok {
		return nil, ErrUnsupportedFormat
	}
	_, _, _, _, webpAnim, _ := webpInfo(data)
	animated := info.Format == ImageGIF || (info.Format == ImageWebP && webpAnim)
	if animated {
		var ib *ImBuf
		if info.Format == ImageGIF {
			ib = decodeGIF(data)
		} else {
			ib = decodeWebPAnim(data)
		}
		if ib == nil {
			return nil, fmt.Errorf("%w: %s", ErrDecode, ImageFormatName(info.Format))
		}
		ib.FType = info.Format
		if target.Frame > 0 {
			ib = extractFrame(ib, target.Frame-1)
			if ib == nil {
				return nil, ErrNoFrame
			}
		}
		plan, ok := ImagePlanFor(target, info.Width, info.Height, 1, false)
		if !ok {
			return nil, ErrBadDimensions
		}
		ib = Finish(ib, &plan)
		if ib == nil {
			return nil, ErrDecode
		}
		ib.FType = info.Format
		ib.SrcFlags = info.Flags
		return ib, nil
	}
	orient := 1
	if info.Format == ImageJPEG {
		orient = JPEGOrientation(data)
	} else if info.Format == ImageTIFF {
		orient = TIFFOrientation(data)
	}
	vector := info.Flags&ImageInfoVector != 0 && target.Fit == FitFill
	plan, ok := ImagePlanFor(target, info.Width, info.Height, orient, vector)
	if !ok {
		return nil, ErrBadDimensions
	}
	// The pure-Go decoders write straight to an ImBuf; image.Image
	// decoders (and SVG, which rasterizes at the plan's size) go through
	// imageToImBuf.
	var ib *ImBuf
	switch info.Format {
	case ImageTGA:
		ib = decodeTGA(data)
	case ImageQOI:
		ib = decodeQOI(data)
	case ImagePNM:
		ib = decodePNM(data)
	case ImageHDR:
		ib = decodeHDR(data)
	case ImageSVG:
		w, h := plan.FW, plan.FH
		if plan.Orient >= 5 {
			w, h = h, w
		}
		ib = decodeSVG(data, w, h)
	default:
		img := decodeStill(data, info.Format)
		if img == nil {
			return nil, fmt.Errorf("%w: %s", ErrDecode, ImageFormatName(info.Format))
		}
		switch info.Format {
		case ImagePNG, ImageBMP: // Wuffs-backed in C: its 16-bit premultiply
			ib = imageToImBufWuffs(img)
		default:
			ib = imageToImBuf(img)
		}
	}
	if ib == nil {
		return nil, fmt.Errorf("%w: %s", ErrDecode, ImageFormatName(info.Format))
	}
	ib.FType = info.Format
	ib = Finish(ib, &plan)
	if ib == nil {
		return nil, ErrDecode
	}
	ib.SrcFlags = info.Flags
	return ib, nil
}

// Decode is BK_imbuf_decode: fit within max_w x max_h, never upscaled.
func Decode(data []byte, maxW, maxH int) (*ImBuf, error) {
	return DecodeFit(data, FitWithin(maxW, maxH))
}

// DecodeFrame is BK_imbuf_decode_frame: frame n (0-based), or the still.
func DecodeFrame(data []byte, frame, maxW, maxH int) (*ImBuf, error) {
	if frame < 0 {
		return nil, ErrNoFrame
	}
	f := FitWithin(maxW, maxH)
	f.Frame = frame + 1
	return DecodeFit(data, f)
}

// -- textures (draw.c) -------------------------------------------------

// Texture is BK_imbuf_texture: a new RGBA texture holding a frame.
func (ib *ImBuf) Texture(frame int) int {
	px := ib.Pixels(frame)
	if px == nil {
		return 0
	}
	rgba := make([]byte, len(px)*4)
	unpremultiply(rgba, px, len(px))
	return TextureCreate(ib.X, ib.Y, rgba, ib.X*4)
}

// TextureUpdate is BK_imbuf_texture_update: same-size frames update in place.
func (ib *ImBuf) TextureUpdate(frame, tex int) bool {
	if tex <= 0 {
		return false
	}
	tw, th, ok := TextureSize(tex)
	if !ok || tw != ib.X || th != ib.Y {
		return false
	}
	px := ib.Pixels(frame)
	if px == nil {
		return false
	}
	rgba := make([]byte, len(px)*4)
	unpremultiply(rgba, px, len(px))
	return TextureUpdate(tex, 0, 0, ib.X, ib.Y, rgba, ib.X*4)
}

// -- animated player (anim.c's public BK_anim_*) -----------------------

// Anim steps an in-memory GIF or animated WebP one frame at a time. The
// C keeps a codec open and composites lazily; both pure-Go GIF and WebP
// decoders are in-memory, so this decodes once and keeps the canvas
// (documented substitution, no worker threads).
type Anim struct {
	ib     *ImBuf
	index  int
	iw, ih int // intrinsic (header) size, before the fit
	frames int
}

// OpenAnim is BK_anim_open. The data is copied.
func OpenAnim(data []byte, maxW, maxH int) (*Anim, error) {
	if len(data) == 0 {
		return nil, ErrDecode
	}
	cp := append([]byte(nil), data...)
	info, ok := Probe(cp)
	_, _, _, _, webpAnim, _ := webpInfo(cp)
	if !ok || (info.Format != ImageGIF && !(info.Format == ImageWebP && webpAnim)) {
		return nil, ErrNotAnimation
	}
	f := FitWithin(maxW, maxH)
	ib, err := DecodeFit(cp, f)
	if err != nil {
		return nil, err
	}
	return &Anim{ib: ib, iw: info.Width, ih: info.Height, frames: info.Frames}, nil
}

// Next is BK_anim_next: the next frame (owned by the caller) and delay ms.
func (a *Anim) Next() (*ImBuf, int) {
	if a == nil || a.ib == nil || a.ib.Frames == 0 {
		return nil, 0
	}
	if a.index >= a.ib.Frames {
		a.index = 0
	}
	frame := extractFrame(a.ib, a.index)
	delay := a.ib.Delay(a.index)
	a.index++
	return frame, delay
}

// Info is BK_anim_info: intrinsic size, loop count, frame count.
func (a *Anim) Info() (w, h, loops, frames int) {
	if a == nil || a.ib == nil {
		return 0, 0, 0, 0
	}
	frames = a.frames
	if frames < 1 {
		frames = a.ib.Frames
	}
	return a.iw, a.ih, a.ib.Loops, frames
}

// Free is BK_anim_free. Go's GC owns the buffer; this only drops it.
func (a *Anim) Free() {
	if a != nil {
		a.ib = nil
		a.index = 0
	}
}

var (
	// ErrDecode is a corrupt or unsupported image payload.
	ErrDecode = errors.New("decode failed")
	// ErrUnsupportedFormat is data whose format could not be recognized.
	ErrUnsupportedFormat = errors.New("unsupported image format")
	// ErrBadDimensions is an unusable fit/size request.
	ErrBadDimensions = errors.New("bad image dimensions")
	// ErrNoFrame is a frame index outside an animation.
	ErrNoFrame = errors.New("frame out of range")
	// ErrNotAnimation is a still image passed to OpenAnim.
	ErrNotAnimation = errors.New("not an animation")
)

// LoadFile is BK_imbuf_load: read and decode a file.
func LoadFile(path string, maxW, maxH int) (*ImBuf, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load %q: %w", path, err)
	}
	return Decode(data, maxW, maxH)
}
