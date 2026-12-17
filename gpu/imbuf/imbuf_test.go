// Tests for the ImBuf decode, fit, texture and animation paths.
// SPDX-License-Identifier: GPL-3.0-or-later
package imbuf

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(20 * x), G: uint8(20 * y), B: 40, A: 255})
		}
	}
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))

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

func testGIF(t *testing.T) []byte {
	t.Helper()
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
	require.NoError(t, gif.EncodeAll(&buf, g))

	return buf.Bytes()
}

func TestProbeFormats(t *testing.T) {
	cases := []struct {
		name   string
		data   []byte
		format int
		w, h   int
		frames int
	}{
		{"png", testPNG(t, 3, 2), ImagePNG, 3, 2, 1},
		{"jpeg", testJPEG(t), ImageJPEG, 8, 8, 1},
		{"gif", testGIF(t), ImageGIF, 2, 2, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info, ok := Probe(tc.data)
			require.True(t, ok)
			require.Equal(t, tc.format, info.Format)
			require.Equal(t, tc.w, info.Width)
			require.Equal(t, tc.h, info.Height)
			require.Equal(t, tc.frames, info.Frames)
			require.Equal(t, tc.name, ImageFormatName(tc.format))
			require.Equal(t, tc.format, DetectFormat(tc.data))
		})
	}
	_, ok := Probe([]byte("not an image"))
	require.False(t, ok)
}

func TestProbeFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.png")
	require.NoError(t, os.WriteFile(path, testPNG(t, 5, 3), 0o644))
	info, ok := ProbeFile(path)
	require.True(t, ok)
	require.Equal(t, ImagePNG, info.Format)
	require.Equal(t, 5, info.Width)
	require.Equal(t, 3, info.Height)
	_, ok = ProbeFile(filepath.Join(t.TempDir(), "missing.png"))
	require.False(t, ok)
}

func TestImageFitApply(t *testing.T) {
	fit := ImageFit{Fit: FitContain, BoxW: 40, BoxH: 40, PosX: 0.25, PosY: 0.5}
	dst, src := ImageFitApply(fit, 100, 50)
	require.Equal(t, [4]float32{0, 10, 40, 20}, dst)
	require.Equal(t, [4]float32{0, 0, 100, 50}, src)

	fit.Fit = FitCover
	dst, src = ImageFitApply(fit, 100, 50)
	require.Equal(t, [4]float32{0, 0, 40, 40}, dst)
	require.Equal(t, [4]float32{12.5, 0, 50, 50}, src)

	plan, ok := ImagePlanFor(fit, 100, 50, 1, false)
	require.True(t, ok)
	require.Equal(t, src, plan.Src)
}

func TestDecodePNGAndFit(t *testing.T) {
	data := testPNG(t, 8, 6)
	ib, err := Decode(data, 0, 0)
	require.NoError(t, err)
	require.NotNil(t, ib)
	require.Equal(t, 8, ib.X)
	require.Equal(t, 6, ib.Y)
	require.Equal(t, 1, ib.Frames)
	require.Equal(t, ImagePNG, ib.Format())
	require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])

	// contain inside 4x4: never upscaled, aspect kept
	small, err := Decode(data, 4, 4)
	require.NoError(t, err)
	require.NotNil(t, small)
	require.Equal(t, 4, small.X)
	require.Equal(t, 3, small.Y)
	// a larger box does not upscale
	big, err := Decode(data, 40, 40)
	require.NoError(t, err)
	require.Equal(t, 8, big.X)
}

func TestDecodeJPEG(t *testing.T) {
	ib, err := Decode(testJPEG(t), 0, 0)
	require.NoError(t, err)
	require.NotNil(t, ib)
	require.Equal(t, ImageJPEG, ib.Format())
	require.Equal(t, 8, ib.X)
	px := ib.Pixels(0)[8*4+4]
	require.Greater(t, px>>16&0xFF, uint32(150))
	require.Greater(t, px>>24, uint32(200))
}

func TestImBufRGBARoundTrip(t *testing.T) {
	rgba := []byte{
		255, 0, 0, 255,
		0, 255, 0, 255,
		0, 0, 255, 255,
		255, 128, 0, 128,
	}
	ib := FromRGBA(rgba, 2, 2, 0)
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
	ib2 := FromARGB(argb, 2, 1)
	require.Equal(t, argb, ib2.Pixels(0))
	require.False(t, ib2.RGBA(1, make([]byte, 8)))
	require.False(t, ib2.RGBA(0, make([]byte, 4)))
}

func TestImBufStrideAndLimits(t *testing.T) {
	raw := []byte{
		255, 0, 0, 255, 9, 9, 9, 9,
		0, 255, 0, 255, 9, 9, 9, 9,
	}
	ib := FromRGBA(raw, 1, 2, 8)
	require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
	require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[1])
	require.Nil(t, NewImBuf(0, 1, 1))
	require.Nil(t, NewImBuf(ImBufMaxSide+1, 1, 1))
}

func TestGIFAnimationBuffer(t *testing.T) {
	ib, err := Decode(testGIF(t), 0, 0)
	require.NoError(t, err)
	require.NotNil(t, ib)
	require.Equal(t, 2, ib.Frames)
	require.Equal(t, 2, ib.X)
	require.Equal(t, 2, ib.Y)

	require.Equal(t, 0, ib.LoopsCount())
	require.Equal(t, 50, ib.Delay(0))
	require.Equal(t, 70, ib.Delay(1))

	require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
	require.Equal(t, uint32(0xFF0000FF), ib.Pixels(1)[0])
}

func TestGIFLoopCounts(t *testing.T) {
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
}

func TestGIFAnimPlayer(t *testing.T) {
	data := testGIF(t)
	a, err := OpenAnim(data, 0, 0)
	require.NoError(t, err)
	require.NotNil(t, a)
	w, h, loops, frames := a.Info()
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)
	require.Equal(t, 0, loops)
	require.Equal(t, 2, frames)

	f, delay := a.Next()
	require.NotNil(t, f)
	require.Equal(t, 50, delay)
	require.Equal(t, uint32(0xFFFF0000), f.Pixels(0)[0])
	f, delay = a.Next()
	require.Equal(t, 70, delay)
	require.Equal(t, uint32(0xFF0000FF), f.Pixels(0)[0])
	// wraps to the first frame
	f, delay = a.Next()
	require.Equal(t, 50, delay)
	require.Equal(t, uint32(0xFFFF0000), f.Pixels(0)[0])
	a.Free()
	f, _ = a.Next()
	require.Nil(t, f)
}

func TestDecodeFrame(t *testing.T) {
	data := testGIF(t)
	f0, err := DecodeFrame(data, 0, 0, 0)
	require.NoError(t, err)
	f1, err := DecodeFrame(data, 1, 0, 0)
	require.NoError(t, err)

	require.NotNil(t, f0)
	require.NotNil(t, f1)
	require.Equal(t, 1, f0.Frames)
	require.Equal(t, uint32(0xFFFF0000), f0.Pixels(0)[0])
	require.Equal(t, uint32(0xFF0000FF), f1.Pixels(0)[0])

	frame, err := DecodeFrame(data, 2, 0, 0)
	require.ErrorIs(t, err, ErrNoFrame)
	require.Nil(t, frame)

	frame, err = DecodeFrame(data, -1, 0, 0)
	require.ErrorIs(t, err, ErrNoFrame)
	require.Nil(t, frame)
}

func TestImBufTexture(t *testing.T) {
	ib := FromRGBA([]byte{255, 128, 0, 128}, 1, 1, 0)
	tex := ib.Texture(0)
	require.NotZero(t, tex)
	defer gpu.TextureFree(tex)
	w, h, ok := gpu.TextureSize(tex)
	require.True(t, ok)
	require.Equal(t, 1, w)
	require.Equal(t, 1, h)
	_, _, rgba, _, _ := gpu.TextureData(tex)
	require.Equal(t, []byte{255, 128, 0, 128}, rgba)
	require.False(t, ib.TextureUpdate(1, tex))
	require.True(t, ib.TextureUpdate(0, tex))

	other := FromRGBA([]byte{0, 255, 0, 255, 0, 255, 0, 255}, 2, 1, 0)
	otherTex := other.Texture(0)
	require.NotZero(t, otherTex)
	defer gpu.TextureFree(otherTex)
	require.False(t, ib.TextureUpdate(0, otherTex)) // size mismatch
}

func TestWebPAnimFrameCoordinatesAndFlags(t *testing.T) {
	// ANMF: x/y are stored in 2-pixel units; the flags keep the raw bits
	payload := make([]byte, 16)
	put24 := func(b []byte, v int) { b[0], b[1], b[2] = byte(v), byte(v>>8), byte(v>>16) }
	put24(payload[0:3], 3)  // x -> 6
	put24(payload[3:6], 4)  // y -> 8
	put24(payload[6:9], 9)  // w - 1 -> 10
	put24(payload[9:12], 9) // h - 1 -> 10
	put24(payload[12:15], 50)
	payload[15] = 0x03 // dispose | no-blend

	chunk := append([]byte("ANMF"), 0, 0, 0, 0)
	binary.LittleEndian.PutUint32(chunk[4:], uint32(len(payload)))
	chunk = append(chunk, payload...)
	d := append([]byte("RIFF\x00\x00\x00\x00WEBP"), chunk...)

	fr := webpFrames(d)
	require.Len(t, fr, 1)
	require.Equal(t, 6, fr[0].x)
	require.Equal(t, 8, fr[0].y)
	require.Equal(t, 10, fr[0].w)
	require.Equal(t, 10, fr[0].h)
	require.Equal(t, 50, fr[0].duration)
	require.Equal(t, byte(0x03), fr[0].flags)
}

func TestAddFontCopiesItsData(t *testing.T) {
	data, err := gpu.DefaultFont()
	require.NoError(t, err)
	buf := append([]byte(nil), data...)
	require.NoError(t, gpu.AddFont("copytest", 0, buf))

	for i := range buf {
		buf[i] = 0 // the caller reuses its buffer
	}
	run, width := gpu.PrepareText("copytest", 0, 16, "Hi")
	require.NotNil(t, run, "the registered face survives the caller's buffer")
	require.Greater(t, width, float32(0))
}

func TestImBufSizeMatchesAllocation(t *testing.T) {
	ib := NewImBuf(2, 2, 1)
	require.NotNil(t, ib)
	require.Equal(t, 96+2*2*4, ib.Size, "header + 16-byte-aligned pixels")

	frames := NewImBuf(2, 2, 2)
	require.Equal(t, ((96+2*4+15)&^15)+2*2*2*4, frames.Size, "delays join the header")
}

func TestScaledGIFKeepsLoops(t *testing.T) {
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
	ib, err := Decode(mk(3), 2, 2) // a scaled decode
	require.NoError(t, err)
	require.NotNil(t, ib)
	require.Equal(t, 4, ib.LoopsCount(), "imb_scale keeps the loop count")
}

func TestSingleFrameGIFNoPanic(t *testing.T) {
	pal := color.Palette{color.RGBA{}, color.RGBA{R: 255, A: 255}}

	p := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)
	for i := range p.Pix {
		p.Pix[i] = 1
	}
	var buf bytes.Buffer
	require.NoError(t, gif.EncodeAll(&buf, &gif.GIF{Image: []*image.Paletted{p}, Delay: []int{5}}))
	ib, err := Decode(buf.Bytes(), 0, 0)
	require.NoError(t, err)
	require.NotNil(t, ib, "a static GIF decodes")
}

func TestDecodeErrors(t *testing.T) {
	_, err := Decode([]byte("not an image"), 0, 0)
	require.ErrorIs(t, err, ErrUnsupportedFormat)

	data := testGIF(t)
	_, err = DecodeFrame(data, 99, 0, 0)
	require.ErrorIs(t, err, ErrNoFrame)

	_, err = OpenAnim([]byte("still"), 0, 0)
	require.ErrorIs(t, err, ErrNotAnimation)

	_, err = LoadFile("no/such/file.png", 0, 0)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no/such/file.png")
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

func TestGIFRejectsOverBudgetFrames(t *testing.T) {
	data := testGIF(t)
	binary.LittleEndian.PutUint16(data[6:8], 8192)
	binary.LittleEndian.PutUint16(data[8:10], 4097) // maxFrames is 1
	_, _, frames, pixels, ok := gifInfo(data)
	require.True(t, ok)
	require.False(t, animBudgetOK(frames, pixels, 8192, 4097))
	_, err := Decode(data, 0, 0)
	require.ErrorIs(t, err, ErrDecode)
}

func TestGIFPixelBudgetPreflight(t *testing.T) {
	data := testGIF(t)
	p := gifFirstImage(data)
	require.Equal(t, byte(0x2C), data[p])
	binary.LittleEndian.PutUint16(data[p+5:p+7], 16384)
	binary.LittleEndian.PutUint16(data[p+7:p+9], 16384)

	_, _, frames, pixels, ok := gifInfo(data)
	require.True(t, ok)
	require.Equal(t, 2, frames)
	require.Greater(t, pixels, int64(ImBufMaxPixels))
	require.False(t, animBudgetOK(frames, pixels, 8192, 4097))

	_, err := Decode(data, 0, 0) // rejected before gif.DecodeAll
	require.ErrorIs(t, err, ErrDecode)
}

func webpTestChunk(id string, payload []byte) []byte {
	var sz [4]byte
	binary.LittleEndian.PutUint32(sz[:], uint32(len(payload)))
	out := append([]byte(id), sz[:]...)

	return append(out, payload...)
}

func testWebPAnimBytes(canvasW, canvasH, frameW, frameH, frames int) []byte {
	put24 := func(b []byte, v int) { b[0], b[1], b[2] = byte(v), byte(v>>8), byte(v>>16) }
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
	out := make([]byte, 0, 8+len(body))
	out = append(out, "RIFF"...)
	var sz [4]byte
	binary.LittleEndian.PutUint32(sz[:], uint32(len(body)))
	out = append(out, sz[:]...)

	return append(out, body...)
}

func webpPixels(d []byte) int64 {
	var pixels int64
	for _, fr := range webpFrames(d) {
		pixels += int64(fr.w) * int64(fr.h)
	}

	return pixels
}

func TestWebPRejectsOverBudgetFrames(t *testing.T) {
	d := testWebPAnimBytes(8192, 4097, 2, 2, 2)
	require.False(t, animBudgetOK(len(webpFrames(d)), webpPixels(d), 8192, 4097))
	_, err := OpenAnim(d, 0, 0)
	require.ErrorIs(t, err, ErrDecode)
}

func TestWebPRejectsOverBudgetPixels(t *testing.T) {
	d := testWebPAnimBytes(100, 100, 16000, 17000, 1)
	require.False(t, animBudgetOK(len(webpFrames(d)), webpPixels(d), 100, 100))
	_, err := OpenAnim(d, 0, 0)
	require.ErrorIs(t, err, ErrDecode)
}

func TestImBufFramesHaveDistinctKeys(t *testing.T) {
	ib := NewImBuf(2, 2, 3)
	require.NotNil(t, ib)
	require.Equal(t, ib.Key, ib.Pixmap(0).Key)
	require.Equal(t, ib.Key+1, ib.Pixmap(1).Key)
	require.Equal(t, ib.Key+2, ib.Pixmap(2).Key)

	other := NewImBuf(2, 2, 2)
	require.Equal(t, ib.Key+3, other.Key, "buffer key ranges do not overlap")
	require.NotEqual(t, ib.Pixmap(2).Key, other.Pixmap(0).Key)

	old := ib.Key
	ib.Rekey()
	require.NotEqual(t, old, ib.Key, "a rekey starts a fresh range")
	require.NotEqual(t, ib.Pixmap(0).Key, ib.Pixmap(1).Key)
}

func FuzzDecode(f *testing.F) {
	// tiny valid files per format, plus noise
	f.Add([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	f.Add([]byte("qoif\x00\x00\x00\x01\x00\x00\x00\x01\x04\x00\x00\x00\x00\x00\x00\x00\x00\x01"))
	f.Add([]byte("P6\n1 1\n255\n\x00\x00\x00"))
	f.Add([]byte{'T', 'G', 'A', ' '})
	f.Add([]byte("#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n\n-Y 1 +X 1\n"))
	f.Add([]byte("GIF89a"))
	f.Add(make([]byte, 0))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = Decode(data, 64, 64)
		_, _ = DecodeFrame(data, 0, 64, 64)
		_, _ = Probe(data)
	})
}

func decodeOK(t *testing.T, data []byte) *ImBuf {
	t.Helper()
	ib, err := Decode(data, 0, 0)
	require.NoError(t, err)

	return ib
}

func decodeErr(t *testing.T, data []byte) {
	t.Helper()
	ib, err := Decode(data, 0, 0)
	require.Error(t, err)
	require.Nil(t, ib)
}

func TestNewImBufRejectsOverflowingFrames(t *testing.T) {
	require.Nil(t, NewImBuf(2, 1, math.MaxInt))
	require.Nil(t, NewImBuf(ImBufMaxSide, ImBufMaxSide, 2))
	require.NotNil(t, NewImBuf(2, 2, 3))
}

func TestBoxTapsAreNonNegativeAndTotalOne(t *testing.T) {
	for _, c := range []struct{ src, dst int }{
		{10000, 1}, {10000, 3}, {1000, 7}, {17, 5}, {100, 99}, {5, 4},
	} {
		taps := newBoxTaps(c.src, c.dst)
		wi := 0

		for i := range c.dst {
			total := uint64(0)

			for _, w := range taps.w[wi : wi+taps.count[i]] {
				require.LessOrEqual(t, w, uint32(65536), "%v tap %d", c, i)
				total += uint64(w)
			}
			wi += taps.count[i]
			require.Equal(t, uint64(65536), total, "%v tap %d", c, i)
		}
	}
}

func TestLargeDownscaleKeepsAverage(t *testing.T) {
	ib := NewImBuf(10000, 1, 1)
	require.NotNil(t, ib)

	for i := range ib.Rect {
		ib.Rect[i] = 0xFF000000
	}
	ib.Rect[len(ib.Rect)-1] = 0xFFFFFFFF
	out := imbScale(ib, 1, 1)
	require.NotNil(t, out)
	px := out.Rect[0]
	require.Equal(t, uint32(0xFF), px>>24)
	require.LessOrEqual(t, px&0xFF, uint32(1), "one white pixel in 10000 stays near black")
}

func TestTIFFOrientationRejectsHugeOffset(t *testing.T) {
	for _, hdr := range [][]byte{
		{'I', 'I', 42, 0, 255, 255, 255, 255},
		{'M', 'M', 0, 42, 255, 255, 255, 255},
		{'I', 'I', 42, 0, 0, 0, 0, 128},
	} {
		require.NotPanics(t, func() { require.Equal(t, 1, TIFFOrientation(hdr)) })
	}
}

func TestProbeFileNeverReadsPastItsCeiling(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.bin")
	f, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, f.Truncate(ImBufMaxProbeBytes*4)) // a sparse file: no real allocation
	require.NoError(t, f.Close())
	_, ok := ProbeFile(path)
	require.False(t, ok)
	_, err = LoadFileLimit(path, 0, 0, 1024)
	require.ErrorIs(t, err, ErrFileTooLarge)
}
