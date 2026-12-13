// Tests for the image port, against the C formulas.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPremulOverAndScale(t *testing.T) {
	// premultiplied 0x80 gray is white at half alpha: over white -> white
	require.Equal(t, uint32(0x00FFFFFF), premulOver(0x00FFFFFF, 0x80808080, false))
	// over black a premultiplied pixel shows its own color
	require.Equal(t, uint32(0x00404040), premulOver(0x00000000, 0x80404040, false))
	// an opaque source replaces the destination
	require.Equal(t, uint32(0x00FF0000), premulOver(0x00123456, 0xFFFF0000, false))
	// scaling truncates: white * 128/256 = 127 per lane
	require.Equal(t, uint32(0x7F7F7F7F), premulScale(0xFFFFFFFF, 128))
}

func TestDrawImage1To1IsCopy(t *testing.T) {
	img := &Pixmap{
		W: 4, H: 4, Format: PixmapARGB,
		PX: []uint32{
			0xFF0000FF, 0xFF00FF00, 0xFFFF0000, 0xFFFFFF00,
			0xFF00FFFF, 0xFFFFFFFF, 0xFF000000, 0xFF808080,
			0xFF123456, 0xFF654321, 0xFF112233, 0xFF332211,
			0xFF0F0F0F, 0xFFF0F0F0, 0xFF101010, 0xFF010101,
		},
	}
	r := NewRaster(10, 10)
	r.DrawImage(2, 2, 4, 4, img, nil, 1, 0)
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			require.Equal(t, img.PX[y*4+x]&0xFFFFFF, px(r, 2+x, 2+y))
		}
	}
	require.Equal(t, uint32(0), px(r, 6, 6)) // one past
}

func TestDrawImageAlphaBlends(t *testing.T) {
	img := &Pixmap{W: 1, H: 1, Format: PixmapARGB, PX: []uint32{0xFFFF0000}}
	r := NewRaster(4, 4)
	r.FillRect(0, 0, 4, 4, [4]float32{0x60 / 255.0, 0x60 / 255.0, 0x60 / 255.0, 1})
	r.DrawImage(1, 1, 2, 2, img, nil, 0.5, 0)
	// red at half alpha over gray 0x60: (175, 48, 48)
	require.Equal(t, uint32(0x00AF3030), px(r, 2, 2))
}

func TestDrawImageScaledBilinear(t *testing.T) {
	// 2x2: white top-left, black elsewhere; scaled to 4x4
	img := &Pixmap{W: 2, H: 2, Format: PixmapARGB,
		PX: []uint32{0xFFFFFFFF, 0xFF000000, 0xFF000000, 0xFF000000}}
	r := NewRaster(4, 4)
	r.DrawImage(0, 0, 4, 4, img, nil, 1, 0)
	require.Equal(t, uint32(0x00FFFFFF), px(r, 0, 0)) // clamped to the corner texel
	require.Equal(t, uint32(0x008F8F8F), px(r, 1, 1)) // (144A + 48B + 48C + 16D)/256
	require.Equal(t, uint32(0x00000000), px(r, 3, 3)) // clamped to the last texel
}

func TestPixmapReadNV12(t *testing.T) {
	// 4x2, uniform luma 81, neutral chroma -> gray 0x4C
	img := &Pixmap{W: 4, H: 2, Format: PixmapNV12BT601, NV12: make([]byte, 12)}
	for i := 0; i < 8; i++ {
		img.NV12[i] = 81
	}
	for i := 8; i < 12; i++ {
		img.NV12[i] = 128
	}
	dst := make([]uint32, 8)
	PixmapRead(img, 0, 2, dst)
	for i := range dst {
		require.Equal(t, uint32(0xFF4C4C4C), dst[i])
	}
	// blue-shifted chroma on the first pair: (76, 54, 189)
	img.NV12[8], img.NV12[9] = 184, 128
	PixmapRead(img, 0, 1, dst)
	require.Equal(t, uint32(0xFF4C36BD), dst[0])
	require.Equal(t, uint32(0xFF4C36BD), dst[1])
}

func TestPixmapReadNV12RejectsOddDimensions(t *testing.T) {
	for _, c := range []struct{ w, h int }{{1, 2}, {3, 2}, {2, 3}, {1, 1}} {
		img := &Pixmap{W: c.w, H: c.h, Format: PixmapNV12BT601, NV12: make([]byte, c.w*c.h*3/2)}
		dst := make([]uint32, c.w*c.h)
		require.NotPanics(t, func() { PixmapRead(img, 0, c.h, dst) }, "%dx%d", c.w, c.h)
	}
}

func TestDrawImageNV12(t *testing.T) {
	img := &Pixmap{W: 4, H: 2, Format: PixmapNV12BT601, NV12: make([]byte, 12)}
	for i := 0; i < 8; i++ {
		img.NV12[i] = 81
	}
	for i := 8; i < 12; i++ {
		img.NV12[i] = 128
	}
	r := NewRaster(16, 16)
	r.DrawImage(2, 3, 4, 2, img, nil, 1, 0) // 1:1 fast path
	require.Equal(t, uint32(0x004C4C4C), px(r, 3, 4))
	require.Equal(t, uint32(0), px(r, 2, 2))

	scaled := NewRaster(16, 16)
	scaled.DrawImage(0, 0, 8, 4, img, nil, 1, 0) // 2x: uniform stays uniform
	require.Equal(t, uint32(0x004C4C4C), px(scaled, 4, 2))
	require.Equal(t, uint32(0x004C4C4C), px(scaled, 7, 3))
}

func TestDrawImageNearOneScaleResamples(t *testing.T) {
	// rows red/green/blue/white; kx = 4/4.001 is inside [1-1e-3, 1-1e-4):
	// the scaled path must run (as C), not the 1:1 copy
	img := &Pixmap{W: 4, H: 4, Format: PixmapARGB, PX: []uint32{
		0xFFFF0000, 0xFFFF0000, 0xFFFF0000, 0xFFFF0000,
		0xFF00FF00, 0xFF00FF00, 0xFF00FF00, 0xFF00FF00,
		0xFF0000FF, 0xFF0000FF, 0xFF0000FF, 0xFF0000FF,
		0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF,
	}}
	r := NewRaster(10, 10)
	r.DrawImage(2, 2, 4.001, 4.001, img, nil, 1, 0)
	// (5,5) samples u = v = 2.999: taps rows/cols 2..3 at fx = fy = 255
	// -> (254, 254, 255). The 1:1 copy would have put row 3's white there.
	require.Equal(t, uint32(0x00FEFEFF), px(r, 5, 5))
}

func TestEndFrameRegion(t *testing.T) {
	r := NewRaster(300, 300)
	red := [4]float32{1, 0, 0, 1}
	r.EndFrame()
	r.FillRect(10, 10, 2, 2, red)
	r.EndFrameRegion(8, 8, 8, 8)
	require.Equal(t, [][4]int{{0, 0, 64, 32}}, r.Damage())

	// a change outside the region is not the region's business
	r.FillRect(200, 200, 2, 2, red)
	r.EndFrameRegion(8, 8, 8, 8)
	require.Empty(t, r.Damage())
	r.EndFrame() // the full diff still finds it
	require.Equal(t, [][4]int{{192, 192, 64, 32}}, r.Damage())
}

func TestDrawImageNearOneScaleNoOverread(t *testing.T) {
	r := NewRaster(8, 8)
	pm := &Pixmap{PX: make([]uint32, 4*4), W: 4, H: 4, Format: PixmapARGB}
	// 4.00005 is inside the old 1e-4 heuristic; it must take the scaled path
	require.NotPanics(t, func() {
		r.DrawImage(0, 0, 4.00005, 4.00005, pm, nil, 1, 0)
	})
}
