// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

// Decode limits bound each side and the combined pixel count.
const (
	ImBufMaxSide   = 1 << 24 // Largest consecutive integer coordinate in a float32 crop.
	ImBufMaxPixels = 1 << 28
)

// Image format identifiers distinguish recognized encodings from ImageNone.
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

// ImageInfo flags describe source image properties.
const (
	ImageInfoVector   = 1 << 0
	ImageInfoNoWidth  = 1 << 1
	ImageInfoNoHeight = 1 << 2
	ImageInfoNoRatio  = 1 << 3
)

// Object-fit modes control scaling and cropping inside the destination box.
const (
	FitFill = iota
	FitContain
	FitCover
	FitNone
	FitScaleDown
)

// FitWhole marks cache keys whose dimensions come from decoding the whole image.
const FitWhole = 0x100

// ImageInfo describes an image header without storing decoded pixels.
type ImageInfo struct {
	Format int
	Width  int
	Height int
	Frames int
	Flags  int
}

// ImageFit specifies how to scale and position an image inside a box.
type ImageFit struct {
	Fit   int
	BoxW  int
	BoxH  int
	PosX  float32
	PosY  float32
	Frame int
}

// ImagePlan describes the decode and transformations needed to satisfy an ImageFit.
type ImagePlan struct {
	IW, IH int
	Orient int
	FW, FH int
	Src    [4]float32
}

// ImBuf stores frames consecutively as top-down rows of premultiplied 0xAARRGGBB pixels.
type ImBuf struct {
	X, Y   int
	Frames int
	FType  int
	// PixmapFormat identifies the pixel layout, currently always ARGB.
	PixmapFormat gpu.PixmapFormat
	Stream       uint64
	SrcX, SrcY   int
	SrcFlags     int
	Crop         [4]float32
	Loops        int
	Key          uint64
	Size         int
	Delays       []time.Duration
	Rect         []uint32
}

var imbKey atomic.Uint64

// newImBufKeys reserves frames consecutive identities and returns the first,
// so Key+frame names one frame without overlap between buffers.
func newImBufKeys(frames int) uint64 {
	return imbKey.Add(uint64(frames)) - uint64(frames) + 1
}

func validDimensions(w, h int) bool {
	return w > 0 && h > 0 && max(w, h) <= ImBufMaxSide && w <= ImBufMaxPixels/h
}

// NewImBuf allocates a frame buffer or returns nil if the dimensions or total pixel count exceed the limits.
func NewImBuf(x, y, frames int) *ImBuf {
	if frames <= 0 || !validDimensions(x, y) {
		return nil
	}
	if frames > ImBufMaxPixels/(x*y) {
		return nil
	}
	pixels := x * y * frames
	ib := &ImBuf{
		X: x, Y: y, Frames: frames,
		SrcX: x, SrcY: y,
		Key:          newImBufKeys(frames),
		PixmapFormat: gpu.PixmapARGB,
		Rect:         make([]uint32, pixels),
	}
	ib.Size = imbAllocationSize(frames, x, y)
	ib.Crop[2] = float32(x)
	ib.Crop[3] = float32(y)
	if frames > 1 {
		ib.Delays = make([]time.Duration, frames)
	}

	return ib
}

// Count the 96-byte header, delay table padded to 16 bytes and pixel storage.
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
	out.Loops = ib.Loops // Scaling, orientation and cropping preserve this value.
	if ib.Delays != nil && out.Delays != nil {
		copy(out.Delays, ib.Delays)
	}

	return out
}

// Rekey assigns fresh frame identities after an in-place pixel change.
func (ib *ImBuf) Rekey() {
	if ib != nil {
		ib.Key = newImBufKeys(ib.Frames)
	}
}

// Frame returns the pixels of the requested frame.
//
// Deprecated: use Pixels to access the frame's premultiplied ARGB words.
func (ib *ImBuf) Frame(frame int) []uint32 {
	return ib.Pixels(frame)
}

// SizeOf returns the width and height in pixels and the frame count.
func (ib *ImBuf) SizeOf() (w, h, frames int) {
	if ib == nil {
		return 0, 0, 0
	}

	return ib.X, ib.Y, ib.Frames
}

// Format returns the source format or ImageNone for a nil buffer.
func (ib *ImBuf) Format() int {
	if ib == nil {
		return ImageNone
	}

	return ib.FType
}

// Pixels returns the frame's premultiplied ARGB words or nil if unavailable.
func (ib *ImBuf) Pixels(frame int) []uint32 {
	if ib == nil || ib.PixmapFormat != gpu.PixmapARGB {
		return nil
	}

	return ib.frameSlice(frame)
}

// Delay returns the frame duration or zero for still images.
func (ib *ImBuf) Delay(frame int) time.Duration {
	if ib == nil || ib.Delays == nil || frame < 0 || frame >= ib.Frames {
		return 0
	}

	return ib.Delays[frame]
}

// LoopsCount returns the playback loop count, with zero indicating indefinite playback.
func (ib *ImBuf) LoopsCount() int {
	if ib == nil {
		return 0
	}

	return ib.Loops
}

// RGBA writes straight RGBA bytes into dst and returns false for a missing frame or short buffer.
func (ib *ImBuf) RGBA(frame int, dst []byte) bool {
	px := ib.Pixels(frame)
	if px == nil || len(dst) < len(px)*4 {
		return false
	}
	unpremultiply(dst, px, len(px))

	return true
}

// Pixmap returns a drawable view of the frame or nil if unavailable.
func (ib *ImBuf) Pixmap(frame int) *gpu.Pixmap {
	px := ib.Pixels(frame)
	if px == nil {
		return nil
	}
	key := uint64(0) // keep the volatile contract for a zero key
	if ib.Key != 0 {
		key = ib.Key + uint64(frame)
	}

	return &gpu.Pixmap{PX: px, W: ib.X, H: ib.Y, Key: key, Format: ib.PixmapFormat, Stream: ib.Stream}
}

// Premultiply converts n straight RGBA pixels to premultiplied 0xAARRGGBB words in dst.
func Premultiply(dst []uint32, rgba []byte, n int) {
	for i := range n {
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

// unpremultiply converts packed ARGB pixels to straight RGBA bytes.
func unpremultiply(rgba []byte, src []uint32, n int) {
	for i := range n {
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

// FromRGBA creates a single-frame image from straight RGBA rows with a byte stride.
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

	for y := range h {
		Premultiply(ib.Rect[y*w:(y+1)*w], rgba[y*stride:], w)
	}

	return ib
}

// FromARGB creates a single-frame image from premultiplied 0xAARRGGBB words.
func FromARGB(argb []uint32, w, h int) *ImBuf {
	if argb == nil || w <= 0 || h <= 0 || int64(len(argb)) < int64(w)*int64(h) {
		return nil
	}
	ib := NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}
	copy(ib.Rect, argb[:w*h])

	return ib
}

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

	for y := range h {
		Premultiply(ib.Rect[y*w:(y+1)*w], nrgba.Pix[y*nrgba.Stride:], w)
	}

	return ib
}

// Use 16-bit intermediates for PNG, BMP, GIF, TGA and QOI pixels.
func wuffsPremulPixel(r, g, b, a uint8) uint32 {
	if a == 0 {
		return 0
	}
	a16 := uint32(a) * 0x10201 // 0x101 * 0x101
	m := func(c uint8) uint32 { return ((uint32(c) * a16) / 0xFFFF) >> 8 }

	return uint32(a)<<24 | m(r)<<16 | m(g)<<8 | m(b)
}

// Convert straight color channels with 16-bit precision.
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

	for y := range h {
		row := nrgba.Pix[y*nrgba.Stride:]
		for x := range w {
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

	for y := range h {
		for x := range w {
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

// DecodeFit decodes, scales, crops and orients an image to fit the target.
func DecodeFit(data []byte, target ImageFit) (*ImBuf, error) {
	info, ok := Probe(data)
	if !ok {
		return nil, ErrUnsupportedFormat
	}
	_, _, _, _, webpAnim, _ := webpInfo(data)
	animated := info.Format == ImageGIF || (info.Format == ImageWebP && webpAnim)
	if animated {
		return decodeAnimFit(data, target, info)
	}
	orient := 1

	switch info.Format {
	case ImageJPEG:
		orient = JPEGOrientation(data)
	case ImageTIFF:
		orient = TIFFOrientation(data)
	}
	vector := info.Flags&ImageInfoVector != 0 && target.Fit == FitFill
	plan, ok := ImagePlanFor(target, info.Width, info.Height, orient, vector)
	if !ok {
		return nil, ErrBadDimensions
	}

	ib := decodePlanned(data, info.Format, plan)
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

func decodePlanned(data []byte, format int, plan ImagePlan) *ImBuf {
	switch format {
	case ImageTGA:
		return decodeTGA(data)
	case ImageQOI:
		return decodeQOI(data)
	case ImagePNM:
		return decodePNM(data)
	case ImageHDR:
		return decodeHDR(data)
	case ImageSVG:
		w, h := plan.FW, plan.FH
		if plan.Orient >= 5 {
			w, h = h, w
		}

		return decodeSVG(data, w, h)
	default:
		img := decodeStill(data, format)
		if img == nil {
			return nil
		}

		switch format {
		case ImagePNG, ImageBMP: // Use 16-bit precision when premultiplying these formats.
			return imageToImBufWuffs(img)
		default:
			return imageToImBuf(img)
		}
	}
}

func decodeAnimFit(data []byte, target ImageFit, info ImageInfo) (*ImBuf, error) {
	if !animPreflight(data, info.Format) {
		return nil, fmt.Errorf("%w: %s", ErrDecodeBudget, ImageFormatName(info.Format))
	}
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

// Decode fits an image within the maximum dimensions without upscaling.
func Decode(data []byte, maxW, maxH int) (*ImBuf, error) {
	return DecodeFit(data, FitWithin(maxW, maxH))
}

// DecodeFrame decodes a zero-based animation frame or the still image.
func DecodeFrame(data []byte, frame, maxW, maxH int) (*ImBuf, error) {
	if frame < 0 {
		return nil, ErrNoFrame
	}
	f := FitWithin(maxW, maxH)
	f.Frame = frame + 1

	return DecodeFit(data, f)
}

// Texture creates an RGBA texture for a frame or returns zero if unavailable.
func (ib *ImBuf) Texture(frame int) int {
	px := ib.Pixels(frame)
	if px == nil {
		return 0
	}
	rgba := make([]byte, len(px)*4)
	unpremultiply(rgba, px, len(px))

	return gpu.TextureCreate(ib.X, ib.Y, rgba, ib.X*4)
}

// TextureUpdate replaces the pixels of a matching-size texture in place.
func (ib *ImBuf) TextureUpdate(frame, tex int) bool {
	if tex <= 0 {
		return false
	}
	tw, th, ok := gpu.TextureSize(tex)
	if !ok || tw != ib.X || th != ib.Y {
		return false
	}
	px := ib.Pixels(frame)
	if px == nil {
		return false
	}
	rgba := make([]byte, len(px)*4)
	unpremultiply(rgba, px, len(px))

	return gpu.TextureUpdate(tex, 0, 0, ib.X, ib.Y, rgba, ib.X*4)
}

func (ib *ImBuf) frameSlice(frame int) []uint32 {
	if ib == nil || frame < 0 || frame >= ib.Frames {
		return nil
	}
	n := ib.X * ib.Y

	return ib.Rect[frame*n : (frame+1)*n]
}

// Anim steps through the cached frames of a GIF or animated WebP decoded once in memory.
type Anim struct {
	ib     *ImBuf
	index  int
	iw, ih int // intrinsic (header) size, before the fit
	frames int
}

// OpenAnim copies the encoded data and decodes the animation within the requested size limits.
func OpenAnim(data []byte, maxW, maxH int) (*Anim, error) {
	if len(data) == 0 {
		return nil, ErrDecode
	}
	cp := bytes.Clone(data)
	info, ok := Probe(cp)
	_, _, _, _, webpAnim, _ := webpInfo(cp)
	if !ok || (info.Format != ImageGIF && (info.Format != ImageWebP || !webpAnim)) {
		return nil, ErrNotAnimation
	}
	f := FitWithin(maxW, maxH)
	ib, err := DecodeFit(cp, f)
	if err != nil {
		return nil, err
	}

	return &Anim{ib: ib, iw: info.Width, ih: info.Height, frames: info.Frames}, nil
}

// Next returns a caller-owned frame and its delay, wrapping after the last frame.
func (a *Anim) Next() (*ImBuf, time.Duration) {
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

// Info returns the animation dimensions in pixels, loop count and frame count.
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

// Free releases the player's reference to the decoded frames.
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
	// ErrDecodeBudget is an animation whose declared frames exceed the
	// cumulative decoder budget (see animBudgetOK).
	ErrDecodeBudget = fmt.Errorf("%w: image decode budget exceeded", ErrDecode)
)

// ImBufMaxFileBytes is the default ceiling for LoadFile and ProbeFile
// (256 MiB). Larger files are rejected with ErrFileTooLarge without
// reading them; use LoadFileLimit for another ceiling.
const ImBufMaxFileBytes = 256 << 20

// ImBufMaxProbeBytes bounds ProbeFile's fallback read when the first
// 64 KiB is not enough for the header (a JPEG's EXIF can sit farther in).
const ImBufMaxProbeBytes = 8 << 20

// ErrFileTooLarge is a file past the loader's byte ceiling.
var ErrFileTooLarge = errors.New("image file too large")

// LoadFile reads and decodes an image, rejecting files larger than ImBufMaxFileBytes.
func LoadFile(path string, maxW, maxH int) (*ImBuf, error) {
	return LoadFileLimit(path, maxW, maxH, ImBufMaxFileBytes)
}

// LoadFileLimit is LoadFile with an explicit byte ceiling: maxBytes <= 0
// means ImBufMaxFileBytes.
func LoadFileLimit(path string, maxW, maxH, maxBytes int) (*ImBuf, error) {
	data, err := readFileBounded(path, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("load %q: %w", path, err)
	}

	return Decode(data, maxW, maxH)
}

// readFileBounded reads at most maxBytes, probing one byte past the limit
// so an oversized file is reported instead of silently truncated.
func readFileBounded(path string, maxBytes int) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = ImBufMaxFileBytes
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, int64(maxBytes)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBytes {
		return nil, ErrFileTooLarge
	}

	return data, nil
}
