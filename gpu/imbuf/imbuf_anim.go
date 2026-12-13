// Animated GIF/WebP decoding.
// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"

	"golang.org/x/image/webp"
)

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

// gifInfo scans the header and frame descriptors without decoding pixels.
// pixels is the sum of every frame's declared area.
func gifInfo(d []byte) (w, h, frames, loops int, pixels int64, ok bool) {
	if len(d) < 13 || !isGIF(d) {
		return 0, 0, 0, 0, 0, false
	}
	w = int(binary.LittleEndian.Uint16(d[6:8]))
	h = int(binary.LittleEndian.Uint16(d[8:10]))
	if w <= 0 || h <= 0 {
		return 0, 0, 0, 0, 0, false
	}
	p := 13
	if d[10]&0x80 != 0 {
		p += 3 * (1 << ((d[10] & 7) + 1))
	}
	for p < len(d) {
		switch d[p] {
		case 0x3B:
			return w, h, frames, loops, pixels, frames > 0
		case 0x21:
			p++
			if p >= len(d) {
				return 0, 0, 0, 0, 0, false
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
					return 0, 0, 0, 0, 0, false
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
				return 0, 0, 0, 0, 0, false
			}
			fw := int(binary.LittleEndian.Uint16(d[p+5 : p+7]))
			fh := int(binary.LittleEndian.Uint16(d[p+7 : p+9]))
			if fw <= 0 || fh <= 0 {
				return 0, 0, 0, 0, 0, false
			}
			frames++
			pixels += int64(fw) * int64(fh)
			packed := d[p+9]
			p += 10
			if packed&0x80 != 0 {
				p += 3 * (1 << ((packed & 7) + 1))
			}
			if p >= len(d) {
				return 0, 0, 0, 0, 0, false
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
					return 0, 0, 0, 0, 0, false
				}
			}
		default:
			return 0, 0, 0, 0, 0, false
		}
	}
	return w, h, frames, loops, pixels, frames > 0
}

func animDelay(ms int) int {
	if float64(ms) <= 10.5 {
		return 100
	}
	return ms
}

func decodeGIF(data []byte) *ImBuf {
	w, h, frames, _, pixels, ok := gifInfo(data)
	if !ok || !animBudgetOK(frames, pixels, w, h) {
		return nil
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil || len(g.Image) == 0 || len(g.Image) > animMaxFrames(w, h) {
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
	ib, canvas := newAnimBuf(w, h, len(g.Image), loops)
	if ib == nil {
		return nil
	}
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

func animMaxFrames(w, h int) int { return max(1, (1<<25)/(w*h)) }

// animMaxFrameCount bounds per-frame bookkeeping when the canvas is tiny.
const animMaxFrameCount = 1 << 14

// animMaxDecodedBytes bounds everything one animation decode may hold: the
// composited canvas of every frame plus the decoder's own frame images, at
// 4 bytes per pixel each.
const animMaxDecodedBytes = 256 << 20

// animBudgetOK bounds a decoder before it allocates frame pixels. pixels is
// the sum of the frames' declared areas; the canvas and the frames together
// must stay inside animMaxDecodedBytes. Dimensions arrive from untrusted
// headers, so every product is computed in int64.
func animBudgetOK(frames int, pixels int64, w, h int) bool {
	if frames <= 0 || w <= 0 || h <= 0 || w > ImBufMaxSide || h > ImBufMaxSide {
		return false
	}
	canvas := int64(w) * int64(h)
	if canvas <= 0 || pixels <= 0 || pixels > ImBufMaxPixels {
		return false
	}
	if frames > animMaxFrames(w, h) {
		return false
	}
	return canvas*int64(frames)+pixels <= animMaxDecodedBytes/4
}

// animPreflight applies animBudgetOK to an animation's declared frames
// before a decoder allocates them.
func animPreflight(data []byte, format int) bool {
	switch format {
	case ImageGIF:
		w, h, frames, _, pixels, ok := gifInfo(data)
		return ok && animBudgetOK(frames, pixels, w, h)
	case ImageWebP:
		w, h, frames, _, _, ok := webpInfo(data)
		if !ok {
			return false
		}
		var pixels int64
		for _, fr := range webpFrames(data) {
			pixels += int64(fr.w) * int64(fr.h)
		}
		return animBudgetOK(frames, pixels, w, h)
	}
	return true
}

func newAnimBuf(w, h, frames, loops int) (*ImBuf, []uint32) {
	ib := NewImBuf(w, h, frames)
	if ib == nil {
		return nil, nil
	}
	ib.Loops = loops
	return ib, make([]uint32, w*h)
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
	var pixels int64
	for _, fr := range frames {
		pixels += int64(fr.w) * int64(fr.h)
	}
	if !animBudgetOK(len(frames), pixels, w, h) {
		return nil
	}
	ib, canvas := newAnimBuf(w, h, len(frames), loops)
	if ib == nil {
		return nil
	}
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
