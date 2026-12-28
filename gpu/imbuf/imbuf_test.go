// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/all"
	"github.com/stretchr/testify/require"
)

func TestDecoders_Decode(t *testing.T) {
	set := imbuf.NewDecoders(all.Decoders()...)

	t.Run("Go registry validates dimensions before decoding", func(t *testing.T) {
		const magic = "rasm-test-raster"

		image.RegisterFormat("test-raster", magic, func(r io.Reader) (image.Image, error) {
			return image.NewRGBA(image.Rect(0, 0, 2, 1)), nil
		}, func(r io.Reader) (image.Config, error) {
			b, err := io.ReadAll(r)
			if err != nil || len(b) != len(magic)+1 {
				return image.Config{}, image.ErrFormat
			}

			width := 2
			if b[len(magic)] != 0 {
				width = imbuf.ImBufMaxSide + 1
			}

			return image.Config{Width: width, Height: 1}, nil
		})

		ib, err := set.Decode([]byte(magic+"\x00"), 0, 0)
		require.NoError(t, err)
		require.Equal(t, imbuf.ImageRaster, ib.Format())

		_, err = set.Decode([]byte(magic+"\x01"), 0, 0)
		require.ErrorIs(t, err, imbuf.ErrUnsupportedFormat)
	})

	t.Run("DecodePNGAndFit", func(t *testing.T) {
		data := testPNG(t, 8, 6)
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 8, ib.X)
		require.Equal(t, 6, ib.Y)
		require.Equal(t, 1, ib.Frames)
		require.Equal(t, imbuf.ImagePNG, ib.Format())
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])

		// contain inside 4x4: never upscaled, aspect kept
		small, err := set.Decode(data, 4, 4)
		require.NoError(t, err)
		require.NotNil(t, small)
		require.Equal(t, 4, small.X)
		require.Equal(t, 3, small.Y)

		// a larger box does not upscale
		big, err := set.Decode(data, 40, 40)
		require.NoError(t, err)
		require.Equal(t, 8, big.X)
	})

	t.Run("DecodeJPEG", func(t *testing.T) {
		ib, err := set.Decode(testJPEG(t), 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, imbuf.ImageJPEG, ib.Format())
		require.Equal(t, 8, ib.X)

		px := ib.Pixels(0)[8*4+4]
		require.Greater(t, px>>16&0xFF, uint32(150))
		require.Greater(t, px>>24, uint32(200))
	})

	t.Run("DecodeErrors", func(t *testing.T) {
		_, err := set.Decode([]byte("not an image"), 0, 0)
		require.ErrorIs(t, err, imbuf.ErrUnsupportedFormat)

		data := testGIF(t)

		_, err = set.DecodeFrame(data, 99, 0, 0)
		require.ErrorIs(t, err, imbuf.ErrNoFrame)

		_, err = set.OpenAnim([]byte("still"), 0, 0)
		require.ErrorIs(t, err, imbuf.ErrNotAnimation)

		_, err = set.LoadFile("no/such/file.png", 0, 0)
		require.Error(t, err)
		require.Contains(t, err.Error(), "no/such/file.png")
	})

	t.Run("GIFRejectsOverBudgetFrames", func(t *testing.T) {
		data := testGIF(t)
		binary.LittleEndian.PutUint16(data[6:8], 8192)
		binary.LittleEndian.PutUint16(data[8:10], 4097) // maxFrames is 1

		_, err := set.Decode(data, 0, 0)
		require.ErrorIs(t, err, imbuf.ErrDecodeBudget)
		require.ErrorIs(t, err, imbuf.ErrDecode)
		require.Equal(t, imbuf.ErrDecode, errors.Unwrap(imbuf.ErrDecodeBudget))
	})

	t.Run("GIFPixelBudgetPreflight", func(t *testing.T) {
		data := testGIF(t)
		p := gifFirstImage(data)
		require.Equal(t, byte(0x2C), data[p])
		binary.LittleEndian.PutUint16(data[p+5:p+7], 16384)
		binary.LittleEndian.PutUint16(data[p+7:p+9], 16384)

		_, err := set.Decode(data, 0, 0) // rejected before gif.DecodeAll
		require.ErrorIs(t, err, imbuf.ErrDecodeBudget)
	})

	t.Run("WebPRejectsOverBudgetFrames", func(t *testing.T) {
		d := testWebPAnimBytes(8192, 4097, 2, 2, 2)
		_, err := set.OpenAnim(d, 0, 0)
		require.ErrorIs(t, err, imbuf.ErrDecodeBudget)
	})

	t.Run("WebPRejectsOverBudgetPixels", func(t *testing.T) {
		d := testWebPAnimBytes(100, 100, 16000, 17000, 1)
		_, err := set.OpenAnim(d, 0, 0)
		require.ErrorIs(t, err, imbuf.ErrDecodeBudget)
	})

	t.Run("SingleFrameGIFNoPanic", func(t *testing.T) {
		pal := color.Palette{color.RGBA{}, color.RGBA{R: 255, A: 255}}

		p := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)
		for i := range p.Pix {
			p.Pix[i] = 1
		}

		var buf bytes.Buffer

		require.NoError(t, gif.EncodeAll(&buf, &gif.GIF{Image: []*image.Paletted{p}, Delay: []int{5}}))

		ib, err := set.Decode(buf.Bytes(), 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib, "a static GIF decodes")
	})
}

func TestImBuf_RGBA(t *testing.T) {
	rgba := []byte{
		255, 0, 0, 255,
		0, 255, 0, 255,
		0, 0, 255, 255,
		255, 128, 0, 128,
	}
	ib := imbuf.FromRGBA(rgba, 2, 2, 0)
	require.NotNil(t, ib)

	px := ib.Pixels(0)
	require.Equal(t, uint32(0xFFFF0000), px[0])
	require.Equal(t, uint32(0xFF00FF00), px[1])
	require.Equal(t, uint32(0xFF0000FF), px[2])
	// 255 * 128 / 255 rounded is 128; 128 * 128 / 255 rounded is 64
	require.Equal(t, uint32(0x80804000), px[3])

	back := make([]byte, 16)
	require.True(t, ib.RGBA(0, back))
	require.Equal(t, []byte{255, 0, 0, 255}, back[:4])
	require.Equal(t, []byte{255, 128, 0, 128}, back[12:16])

	argb := []uint32{0xFFFF0000, 0x80000000}
	ib2 := imbuf.FromARGB(argb, 2, 1)
	require.Equal(t, argb, ib2.Pixels(0))
	require.False(t, ib2.RGBA(1, make([]byte, 8)))
	require.False(t, ib2.RGBA(0, make([]byte, 4)))
}

func TestNewImBuf(t *testing.T) {
	t.Run("ImBufStrideAndLimits", func(t *testing.T) {
		raw := []byte{
			255, 0, 0, 255, 9, 9, 9, 9,
			0, 255, 0, 255, 9, 9, 9, 9,
		}
		ib := imbuf.FromRGBA(raw, 1, 2, 8)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[1])
		require.Nil(t, imbuf.NewImBuf(0, 1, 1))
		require.NotNil(t, imbuf.NewImBuf(32768, 1, 1))
		require.Nil(t, imbuf.NewImBuf(32768, 32768, 1))
		require.Nil(t, imbuf.NewImBuf(imbuf.ImBufMaxSide+1, 1, 1))
	})

	t.Run("ImBufSizeMatchesAllocation", func(t *testing.T) {
		ib := imbuf.NewImBuf(2, 2, 1)
		require.NotNil(t, ib)
		require.Equal(t, 96+2*2*4, ib.Size, "header + 16-byte-aligned pixels")

		frames := imbuf.NewImBuf(2, 2, 2)
		require.Equal(t, ((96+2*4+15)&^15)+2*2*2*4, frames.Size, "delays join the header")
	})

	t.Run("NewImBufRejectsOverflowingFrames", func(t *testing.T) {
		require.Nil(t, imbuf.NewImBuf(2, 1, math.MaxInt))
		require.Nil(t, imbuf.NewImBuf(imbuf.ImBufMaxSide, imbuf.ImBufMaxSide, 2))
		require.NotNil(t, imbuf.NewImBuf(2, 2, 3))
	})
}

func TestImBuf_Pixmap(t *testing.T) {
	data := testGIF(t)
	seen := map[gpu.PixmapKey]bool{}

	for stream := range 2 {
		set := imbuf.NewDecoders(all.Decoders()...)
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)

		ib.Stream = uint64(stream + 1)

		for range 2 {
			for frame := range ib.Frames {
				p := ib.Pixmap(frame)
				require.Equal(t, ib.Stream, p.Stream)
				require.NotZero(t, p.Key)
				require.False(t, seen[p.Key])

				sameFrame := p.Key == ib.Pixmap(frame).Key
				require.True(t, sameFrame)

				seen[p.Key] = true
			}

			ib.Rekey()
		}

		ib.Key = gpu.PixmapKey{}
		require.Zero(t, ib.Pixmap(1).Key)
	}
}

func TestImBuf_Delay(t *testing.T) {
	set := imbuf.NewDecoders(all.Decoders()...)

	ib, err := set.Decode(testGIF(t), 0, 0)
	require.NoError(t, err)
	require.NotNil(t, ib)
	require.Equal(t, 2, ib.Frames)
	require.Equal(t, 2, ib.X)
	require.Equal(t, 2, ib.Y)

	require.Equal(t, 0, ib.LoopsCount())
	require.Equal(t, 50*time.Millisecond, ib.Delay(0))
	require.Equal(t, 70*time.Millisecond, ib.Delay(1))

	require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
	require.Equal(t, uint32(0xFF0000FF), ib.Pixels(1)[0])
}

func TestImBuf_LoopsCount(t *testing.T) {
	set := imbuf.NewDecoders(all.Decoders()...)

	t.Run("GIFLoopCounts", func(t *testing.T) {
		mk := func(loop int) []byte {
			pal := color.Palette{color.RGBA{}, color.RGBA{R: 255, A: 255}}
			frame := func() *image.Paletted {
				p := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)
				for i := range p.Pix {
					p.Pix[i] = 1
				}

				return p
			}

			var buf bytes.Buffer

			require.NoError(t, gif.EncodeAll(&buf, &gif.GIF{
				Image: []*image.Paletted{frame(), frame()}, Delay: []int{5, 5},
				LoopCount: loop,
			}))

			return buf.Bytes()
		}
		require.Equal(t, 0, decodeOK(t, mk(0)).LoopsCount(), "forever")
		require.Equal(t, 1, decodeOK(t, mk(-1)).LoopsCount(), "one play, no Netscape")
		require.Equal(t, 4, decodeOK(t, mk(3)).LoopsCount(), "Netscape N becomes N+1")
		require.Equal(t, 65536, decodeOK(t, mk(65535)).LoopsCount(), "the maximum N still adds one")
	})

	t.Run("ScaledGIFKeepsLoops", func(t *testing.T) {
		mk := func(loop int) []byte {
			pal := color.Palette{color.RGBA{}, color.RGBA{R: 255, A: 255}}
			frame := func() *image.Paletted {
				p := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
				for i := range p.Pix {
					p.Pix[i] = 1
				}

				return p
			}

			var buf bytes.Buffer

			require.NoError(t, gif.EncodeAll(&buf, &gif.GIF{
				Image: []*image.Paletted{frame(), frame()}, Delay: []int{5, 5}, LoopCount: loop,
			}))

			return buf.Bytes()
		}
		ib, err := set.Decode(mk(3), 2, 2) // a scaled decode
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 4, ib.LoopsCount(), "imb_scale keeps the loop count")
	})
}

func TestDecoders_OpenAnim(t *testing.T) {
	set := imbuf.NewDecoders(all.Decoders()...)

	data := testGIF(t)
	a, err := set.OpenAnim(data, 0, 0)
	require.NoError(t, err)
	require.NotNil(t, a)

	w, h, loops, frames := a.Info()
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)
	require.Equal(t, 0, loops)
	require.Equal(t, 2, frames)

	f, delay := a.Next()
	require.NotNil(t, f)
	require.Equal(t, 50*time.Millisecond, delay)
	require.Equal(t, uint32(0xFFFF0000), f.Pixels(0)[0])

	f, delay = a.Next()
	require.Equal(t, 70*time.Millisecond, delay)
	require.Equal(t, uint32(0xFF0000FF), f.Pixels(0)[0])

	// wraps to the first frame
	f, delay = a.Next()
	require.Equal(t, 50*time.Millisecond, delay)
	require.Equal(t, uint32(0xFFFF0000), f.Pixels(0)[0])
	a.Free()

	f, _ = a.Next()
	require.Nil(t, f)
}

func TestDecoders_DecodeFrame(t *testing.T) {
	set := imbuf.NewDecoders(all.Decoders()...)

	data := testGIF(t)
	f0, err := set.DecodeFrame(data, 0, 0, 0)
	require.NoError(t, err)

	f1, err := set.DecodeFrame(data, 1, 0, 0)
	require.NoError(t, err)

	require.NotNil(t, f0)
	require.NotNil(t, f1)
	require.Equal(t, 1, f0.Frames)
	require.Equal(t, uint32(0xFFFF0000), f0.Pixels(0)[0])
	require.Equal(t, uint32(0xFF0000FF), f1.Pixels(0)[0])

	frame, err := set.DecodeFrame(data, 2, 0, 0)
	require.ErrorIs(t, err, imbuf.ErrNoFrame)
	require.Nil(t, frame)

	frame, err = set.DecodeFrame(data, -1, 0, 0)
	require.ErrorIs(t, err, imbuf.ErrNoFrame)
	require.Nil(t, frame)
}

func TestImBuf_Texture(t *testing.T) {
	ib := imbuf.FromRGBA([]byte{255, 128, 0, 128}, 1, 1, 0)
	tex := ib.Texture(0)
	require.NotNil(t, tex)

	defer tex.Free()

	w, h, ok := tex.Size()
	require.True(t, ok)
	require.Equal(t, 1, w)
	require.Equal(t, 1, h)

	_, _, rgba, _, _ := tex.Data()
	require.Equal(t, []byte{255, 128, 0, 128}, rgba)
	require.False(t, ib.TextureUpdate(1, tex))
	require.True(t, ib.TextureUpdate(0, tex))

	other := imbuf.FromRGBA([]byte{0, 255, 0, 255, 0, 255, 0, 255}, 2, 1, 0)
	otherTex := other.Texture(0)
	require.NotNil(t, otherTex)

	defer otherTex.Free()

	require.False(t, ib.TextureUpdate(0, otherTex)) // size mismatch
}

func FuzzDecode(f *testing.F) {
	const fit = 64

	set := imbuf.NewDecoders(all.Decoders()...)
	still := testPNG(f, 80, 40)

	f.Add(still)
	f.Add(still[:33]) // PNG signature and IHDR without pixel data.
	f.Add(testGIF(f))
	f.Add([]byte(`<svg width="12" height="8" xmlns="http://www.w3.org/2000/svg"><rect width="12" height="8"/></svg>`))

	f.Add([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	f.Add([]byte("qoif\x00\x00\x00\x01\x00\x00\x00\x01\x04\x00\x00\x00\x00\x00\x00\x00\x00\x01"))
	f.Add([]byte("P6\n1 1\n255\n\x00\x00\x00"))
	f.Add([]byte{'T', 'G', 'A', ' '})
	f.Add([]byte("#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n\n-Y 1 +X 1\n"))
	f.Add([]byte("GIF89a"))
	f.Add(make([]byte, 0))
	f.Fuzz(func(t *testing.T, data []byte) {
		info, ok := set.Probe(data)
		if ok {
			require.True(t, imbuf.ValidDimensions(info.Width, info.Height))
			require.Positive(t, info.Frames)

			if info.Frames > (1<<20)/(info.Width*info.Height) { // Bound source pixels before fitting.
				return
			}
		}

		ib, err := set.Decode(data, fit, fit)
		first, frameErr := set.DecodeFrame(data, 0, fit, fit)

		if err != nil {
			require.Error(t, frameErr)

			return
		}

		require.True(t, ok)
		require.NoError(t, frameErr)

		for _, buf := range []*imbuf.ImBuf{ib, first} {
			require.NotNil(t, buf)
			require.True(t, imbuf.ValidDimensions(buf.X, buf.Y))
			require.LessOrEqual(t, max(buf.X, buf.Y), fit)
			require.Positive(t, buf.Frames)
			require.LessOrEqual(t, buf.Frames, len(buf.Rect)/(buf.X*buf.Y))

			require.Equal(t, info.Format, buf.Format())
			require.Equal(t, info.Width, buf.SrcX)
			require.Equal(t, info.Height, buf.SrcY)
		}

		require.Equal(t, 1, first.Frames)
		require.Equal(t, ib.X, first.X)
		require.Equal(t, ib.Y, first.Y)
		require.Len(t, ib.Pixels(0), ib.X*ib.Y)
		require.Equal(t, ib.Pixels(0), first.Pixels(0))
	})
}

func testPNG(tb testing.TB, w, h int) []byte {
	tb.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(20 * x), G: uint8(20 * y), B: 40, A: 255})
		}
	}

	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})

	var buf bytes.Buffer

	require.NoError(tb, png.Encode(&buf, img))

	return buf.Bytes()
}

func testJPEG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 8, 8))

	for y := range 8 {
		for x := range 8 {
			img.Set(x, y, color.RGBA{R: 240, G: 20, B: 20, A: 255})
		}
	}

	var buf bytes.Buffer

	require.NoError(t, jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}))

	return buf.Bytes()
}

func testGIF(tb testing.TB) []byte {
	tb.Helper()

	pal := color.Palette{color.RGBA{}, color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}}
	p0 := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)
	p1 := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)

	for i := range p0.Pix {
		p0.Pix[i] = 1
		p1.Pix[i] = 2
	}

	g := &gif.GIF{
		Image: []*image.Paletted{p0, p1}, Delay: []int{5, 7},
		Disposal: []byte{gif.DisposalNone, gif.DisposalNone}, LoopCount: 0,
	}

	var buf bytes.Buffer

	require.NoError(tb, gif.EncodeAll(&buf, g))

	return buf.Bytes()
}

func gifFirstImage(d []byte) int {
	p := 13
	if d[10]&0x80 != 0 {
		p += 3 * (1 << ((d[10] & 7) + 1))
	}

	for p < len(d) {
		switch d[p] {
		case 0x2C:
			return p
		case 0x21: // skip an extension's sub-blocks
			p += 2
			for p < len(d) {
				n := int(d[p])
				p++

				if n == 0 {
					break
				}

				p += n
			}
		default:
			return -1
		}
	}

	return -1
}

func webpTestChunk(id string, payload []byte) []byte {
	n := uint64(len(payload))
	if n > math.MaxUint32 {
		return nil
	}

	out := binary.LittleEndian.AppendUint32([]byte(id), uint32(n))

	return append(out, payload...)
}

func testWebPAnimBytes(canvasW, canvasH, frameW, frameH, frames int) []byte {
	put24 := func(b []byte, v int) { b[0], b[1], b[2] = byte(v&255), byte(v>>8&255), byte(v>>16&255) }
	vp8x := make([]byte, 10)

	vp8x[0] = 0x02 // animated
	put24(vp8x[4:7], canvasW-1)
	put24(vp8x[7:10], canvasH-1)

	body := append([]byte(nil), "WEBP"...)

	body = append(body, webpTestChunk("VP8X", vp8x)...)

	body = append(body, webpTestChunk("ANIM", make([]byte, 6))...)
	for range frames {
		anmf := make([]byte, 16)
		put24(anmf[6:9], frameW-1)
		put24(anmf[9:12], frameH-1)

		body = append(body, webpTestChunk("ANMF", anmf)...)
	}

	return webpTestChunk("RIFF", body)
}

func decodeOK(t *testing.T, data []byte) *imbuf.ImBuf {
	t.Helper()

	set := imbuf.NewDecoders(all.Decoders()...)

	ib, err := set.Decode(data, 0, 0)
	require.NoError(t, err)

	return ib
}
