// SPDX-License-Identifier: GPL-3.0-or-later

// Package gif provides GIF decoding in imbuf.
package gif

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"time"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/internal/codec"
)

// Decoder returns the GIF codec.
func Decoder() imbuf.Decoder {
	return imbuf.Decoder{
		Format: imbuf.ImageGIF,
		Detect: isGIF,
		Probe: func(data []byte) (imbuf.ImageInfo, bool) {
			w, h, frames, _, ok := gifInfo(data)

			return imbuf.ImageInfo{Width: w, Height: h, Frames: frames}, ok
		},
		Animated: func([]byte) bool { return true },
		Decode:   decodeGIF,
	}
}

func isGIF(d []byte) bool {
	return len(d) >= 6 && (bytes.Equal(d[:6], []byte("GIF87a")) || bytes.Equal(d[:6], []byte("GIF89a")))
}

// gifInfo scans the header and frame descriptors without decoding pixels.
// pixels is the sum of every frame's declared area.
func gifInfo(d []byte) (w, h, frames int, pixels int64, ok bool) {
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
			return w, h, frames, pixels, frames > 0
		case 0x21:
			if p+1 >= len(d) {
				return 0, 0, 0, 0, false
			}

			p += 2
		case 0x2C:
			next, area := gifDescriptor(d, p)
			if next < 0 {
				return 0, 0, 0, 0, false
			}

			p = next
			frames++

			pixels += area

		default:
			return 0, 0, 0, 0, false
		}

		p = gifSkipBlocks(d, p)
		if p < 0 {
			return 0, 0, 0, 0, false
		}
	}

	return w, h, frames, pixels, frames > 0
}

func gifDescriptor(d []byte, p int) (int, int64) {
	if p+10 > len(d) {
		return -1, 0
	}

	fw := int(binary.LittleEndian.Uint16(d[p+5 : p+7]))
	fh := int(binary.LittleEndian.Uint16(d[p+7 : p+9]))

	if fw <= 0 || fh <= 0 {
		return -1, 0
	}

	packed := d[p+9]

	p += 10

	if packed&0x80 != 0 {
		p += 3 * (1 << ((packed & 7) + 1))
	}

	if p >= len(d) {
		return -1, 0
	}

	p++ // LZW minimum code size

	return p, int64(fw) * int64(fh)
}

func gifSkipBlocks(d []byte, p int) int {
	for p < len(d) {
		n := int(d[p])
		p++

		if n == 0 {
			break
		}

		p += n
		if p > len(d) {
			return -1
		}
	}

	return p
}

func decodeGIF(data []byte, _ imbuf.ImagePlan) (*imbuf.ImBuf, error) {
	w, h, frames, pixels, ok := gifInfo(data)
	if !ok || !codec.BudgetOK(frames, pixels, w, h) {
		return nil, imbuf.ErrDecodeBudget
	}

	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil || len(g.Image) == 0 || len(g.Image) > codec.MaxFrames(w, h) {
		return nil, imbuf.ErrDecode
	}

	ib, canvas := codec.NewAnimation(w, h, len(g.Image), gifLoops(g))
	if ib == nil {
		return nil, imbuf.ErrDecode
	}

	var saved []uint32

	prevDisposal := byte(0)

	var prev image.Rectangle

	for i, frame := range g.Image {
		if i > 0 {
			switch prevDisposal {
			case gif.DisposalBackground:
				codec.ClearRect(canvas, w, prev.Min.X, prev.Min.Y, prev.Dx(), prev.Dy())
			case gif.DisposalPrevious:
				copy(canvas, saved)
			}
		}

		if i < len(g.Disposal) && g.Disposal[i] == gif.DisposalPrevious {
			saved = append(saved[:0], canvas...)
		}

		b := frame.Bounds()
		drawGIFFrame(canvas, w, frame, b)
		copy(ib.Pixels(i), canvas)

		if ib.Delays != nil && i < len(g.Delay) {
			ib.Delays[i] = codec.Delay(time.Duration(g.Delay[i]) * 10 * time.Millisecond)
		}

		prevDisposal = gif.DisposalNone
		if i < len(g.Disposal) {
			prevDisposal = g.Disposal[i]
		}

		prev = b
	}

	return ib, nil
}

func gifLoops(g *gif.GIF) int {
	switch {
	case g.LoopCount > 0: // Netscape repeats exclude the initial play.
		return g.LoopCount + 1
	case g.LoopCount < 0 && len(g.Image) > 1:
		return 1
	default:
		return 0
	}
}

func drawGIFFrame(canvas []uint32, w int, frame *image.Paletted, b image.Rectangle) {
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c, ok := color.NRGBAModel.Convert(frame.At(x, y)).(color.NRGBA)
			if !ok || c.A == 0 {
				continue
			}

			src := premulPixel(c.R, c.G, c.B, c.A)
			dst := &canvas[y*w+x]

			*dst = codec.Over(*dst, src)
		}
	}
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
