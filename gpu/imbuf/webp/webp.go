// SPDX-License-Identifier: GPL-3.0-or-later

// Package webp provides WebP decoding in imbuf.
package webp

import (
	"bytes"
	"encoding/binary"
	"math"
	"time"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/internal/codec"
	"golang.org/x/image/webp"
)

// Decoder returns the WebP codec.
func Decoder() imbuf.Decoder {
	return imbuf.Decoder{
		Format: imbuf.ImageWebP,
		Detect: isWebP,
		Probe: func(data []byte) (imbuf.ImageInfo, bool) {
			w, h, frames, _, animated, ok := webpInfo(data)
			if !animated {
				frames = 1
			}

			return imbuf.ImageInfo{Width: w, Height: h, Frames: frames}, ok
		},
		Animated: func(data []byte) bool {
			_, _, _, _, animated, _ := webpInfo(data)

			return animated
		},
		Decode: decodeWebP,
	}
}

func isWebP(d []byte) bool {
	return len(d) >= 16 && bytes.Equal(d[:4], []byte("RIFF")) && bytes.Equal(d[8:12], []byte("WEBP"))
}

type webpFrame struct {
	x, y, w, h int
	duration   time.Duration
	flags      byte
	data       []byte
}

func u24(d []byte) int {
	return int(d[0]) | int(d[1])<<8 | int(d[2])<<16
}

func put24(d []byte, v int) {
	d[0] = byte(v & 255)
	d[1] = byte(v >> 8 & 255)
	d[2] = byte(v >> 16 & 255)
}

// webpInfo parses the RIFF chunks: canvas size, frame count, loop count.
func webpInfo(d []byte) (w, h, frames, loops int, animated, ok bool) {
	if !isWebP(d) {
		return 0, 0, 0, 0, false, false
	}

	p := 12
	for p <= len(d)-8 {
		id := string(d[p : p+4])
		n := int(binary.LittleEndian.Uint32(d[p+4 : p+8]))

		p += 8

		if n < 0 || n > len(d)-p {
			n = len(d) - p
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
		if n&1 != 0 && p < len(d) {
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
	for p <= len(d)-8 {
		id := string(d[p : p+4])
		n := int(binary.LittleEndian.Uint32(d[p+4 : p+8]))

		p += 8

		if n < 0 || n > len(d)-p {
			return nil
		}

		if id == "ANMF" && n >= 16 {
			fr := webpFrame{
				x: 2 * u24(d[p:p+3]), y: 2 * u24(d[p+3:p+6]), // ANMF stores 2-pixel units
				w: 1 + u24(d[p+6:p+9]), h: 1 + u24(d[p+9:p+12]),
				duration: time.Duration(u24(d[p+12:p+15])) * time.Millisecond, flags: d[p+15],
			}

			fr.data = bytes.Clone(d[p+16 : p+n])
			out = append(out, fr)
		}

		p += n
		if n&1 != 0 && p < len(d) {
			p++
		}
	}

	return out
}

func webpHasAlphaChunk(d []byte) bool {
	p := 0
	for p <= len(d)-8 {
		id := string(d[p : p+4])
		n := int(binary.LittleEndian.Uint32(d[p+4 : p+8]))

		p += 8

		if n < 0 || n > len(d)-p {
			return false
		}

		if id == "ALPH" {
			return true
		}

		p += n
		if n&1 != 0 && p < len(d) {
			p++
		}
	}

	return false
}

func appendWebPChunk(body []byte, id string, payload []byte) []byte {
	n := uint64(len(payload))
	if n > math.MaxUint32 {
		return nil
	}

	body = append(body, id...)
	body = binary.LittleEndian.AppendUint32(body, uint32(n))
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

	n := uint64(len(body)) + uint64(len(fr.data))
	if n > math.MaxUint32 {
		return nil
	}

	out := make([]byte, 0, 8+len(body)+len(fr.data))

	out = append(out, "RIFF"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(n))
	out = append(out, body...)

	return append(out, fr.data...)
}

func decodeWebP(data []byte, _ imbuf.ImagePlan) (*imbuf.ImBuf, error) {
	w, h, _, loops, animated, ok := webpInfo(data)
	if !ok {
		return nil, imbuf.ErrDecode
	}

	if !animated {
		img, err := webp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, imbuf.ErrDecode
		}

		return imbuf.FromImage(img), nil
	}

	frames := webpFrames(data)
	if len(frames) == 0 {
		return nil, imbuf.ErrDecode
	}

	var pixels int64

	for _, fr := range frames {
		pixels += int64(fr.w) * int64(fr.h)
	}

	if !codec.BudgetOK(len(frames), pixels, w, h) {
		return nil, imbuf.ErrDecodeBudget
	}

	ib, canvas := codec.NewAnimation(w, h, len(frames), loops)
	if ib == nil {
		return nil, imbuf.ErrDecode
	}

	prevDispose := false

	var prev webpFrame

	for i, fr := range frames {
		if i > 0 && prevDispose {
			codec.ClearRect(canvas, w, prev.x, prev.y, prev.w, prev.h)
		}

		if !fr.draw(canvas, w, h) {
			return nil, imbuf.ErrDecode
		}

		copy(ib.Pixels(i), canvas)

		if ib.Delays != nil {
			ib.Delays[i] = codec.Delay(fr.duration)
		}

		prevDispose = fr.flags&0x01 != 0 // bit0: dispose to background
		prev = fr
	}

	return ib, nil
}

func (fr webpFrame) draw(canvas []uint32, w, h int) bool {
	img, err := webp.Decode(bytes.NewReader(webpFrameStill(fr)))
	if err != nil {
		return false
	}

	fimg := imbuf.FromImage(img)
	if fimg == nil {
		return false
	}

	if fr.w <= 0 || fr.h <= 0 || fr.x < 0 || fr.y < 0 {
		return false
	}

	if fr.x+fr.w > w || fr.y+fr.h > h || fimg.X < fr.w || fimg.Y < fr.h {
		return false // the frame must fit its canvas and its bitmap
	}

	blend := fr.flags&0x02 == 0 // bit1: no-blend
	for yy := range fr.h {
		cy := fr.y + yy
		if cy < 0 || cy >= h {
			continue
		}

		for xx := range fr.w {
			cx := fr.x + xx
			if cx < 0 || cx >= w {
				continue
			}

			src := fimg.Rect[yy*fimg.X+xx]
			if blend {
				canvas[cy*w+cx] = codec.Over(canvas[cy*w+cx], src)
			} else {
				canvas[cy*w+cx] = src
			}
		}
	}

	return true
}
