//go:build linux && !js

// Vulkan-on-Wayland unit tests: environment selection and the readback path
// with a stand-in presenter. No driver, no display.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"encoding/binary"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestBlitDamage(t *testing.T) {
	t.Run("BlitDamageFullFrameRectIsOneCopy", func(t *testing.T) {
		const w, h = 4, 3

		px := make([]uint32, w*h)
		for i := range px {
			px[i] = uint32(i + 1)
		}
		b := &Buf{data: make([]byte, w*h*4), w: w, h: h}
		full := [][4]int{{0, 0, w, h}}
		require.True(t, blitDamage(b, px, w, h, full, damageIsFull(full, false, w, h)))
		require.Equal(t, px, pixels(b.data))
	})

	t.Run("BlitDamagePreservesAlternatingBuffers", func(t *testing.T) {
		const w, h = 8, 6

		px := make([]uint32, w*h)
		for i := range px {
			px[i] = uint32(i)
		}
		a := &Buf{data: make([]byte, w*h*4), w: w, h: h}
		b := &Buf{data: make([]byte, w*h*4), w: w, h: h}

		// the first frame is a full copy
		require.True(t, blitDamage(a, px, w, h, nil, true))
		a.valid = true
		require.Equal(t, pixels(a.data), px)

		// the other buffer holds the frame before this one: full copy
		require.True(t, blitDamage(b, px, w, h, [][4]int{{1, 1, 2, 2}}, true))
		b.valid = true

		// a partial redraw must equal the raster without a full copy
		px[2*w+3] = 0xBEEF
		px[4*w+5] = 0xCAFE
		a.addMiss([][4]int{{3, 2, 1, 1}, {5, 4, 1, 1}})
		require.False(t, blitDamage(a, px, w, h, [][4]int{{5, 4, 1, 1}}, false))
		require.Equal(t, px, pixels(a.data))
	})

	t.Run("MissedDamageAccumulatesAcrossBuffers", func(t *testing.T) {
		const w, h = 8, 6
		px := make([]uint32, w*h)
		a := &Buf{data: make([]byte, w*h*4), w: w, h: h}
		b := &Buf{data: make([]byte, w*h*4), w: w, h: h}

		require.True(t, blitDamage(a, px, w, h, nil, true))
		a.valid = true
		b.missFull = true // the other buffer missed the first frame

		px[1], px[2] = 2, 3
		r2 := [][4]int{{1, 0, 2, 1}}
		require.True(t, blitDamage(b, px, w, h, r2, needsFullCopy(b, false)))
		b.valid, b.missFull = true, false
		a.addMiss(r2)

		px[3*w+4] = 4
		r3 := [][4]int{{4, 3, 1, 1}}
		require.False(t, needsFullCopy(a, false))
		require.False(t, blitDamage(a, px, w, h, r3, false))
		require.Equal(t, px, pixels(a.data), "a caught both frames missed while b was presented")
	})
}

func TestMemcpyRect(t *testing.T) {
	const w, h = 6, 4

	src := make([]uint32, w*h)
	for i := range src {
		src[i] = uint32(i + 1)
	}
	dst := make([]byte, w*h*4)
	memcpyRect(dst, w, h, src, w, [4]int{0, 0, 3, 2})

	for y := range h {
		for x := range w {
			got := binary.LittleEndian.Uint32(dst[(y*w+x)*4:])
			want := uint32(0)
			if x < 3 && y < 2 {
				want = src[y*w+x]
			}
			require.Equal(t, want, got, "pixel %d,%d", x, y)
		}
	}
}

func TestHostState_Present(t *testing.T) {
	liveHost(t)
	t.Setenv("BUI_UI_SCALE", "1")
	root := column.New(column.Opt{}).BaseWidget()
	child := button.New("A", button.Opt{})
	root.Add(child)
	ctx := kit.NewContext(root)

	win, err := NewWindow("present test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()

	win.Show()
	render := func(text string, frame int, buf int) {
		waitBufFree(t, win, buf)
		child.Text = text
		child.Invalidate()
		win.RenderNow()
		waitFrames(t, win, frame)

		win.mu.Lock()
		last := win.lastBuf
		win.mu.Unlock()
		require.Equal(t, buf, last, "the two buffers alternate")
		checkPresented(t, win)
	}
	// the first two frames are full copies; the next two reuse each buffer
	render("A", 1, 0)
	render("B", 2, 1)
	render("C", 3, 0)
	render("D", 4, 1)
}

func TestNeedsFullCopy(t *testing.T) {
	b := &Buf{}
	require.True(t, needsFullCopy(b, false), "a new buffer starts full")
	b.valid = true
	require.False(t, needsFullCopy(b, false), "a valid buffer takes damage only")

	b.missFull = true
	require.True(t, needsFullCopy(b, false), "a missed full frame forces a copy")

	b.resetMiss(false)
	b.w, b.h = 128, 2

	rects := make([][4]int, 64)
	for i := range rects {
		rects[i] = [4]int{i * 2, 0, 1, 1}
	}
	b.addMiss(rects)
	require.False(t, damageIsFull(rects, false, b.w, b.h))
	require.False(t, needsFullCopy(b, false))
	require.Equal(t, rects, b.miss)
	b.addMiss([][4]int{{0, 0, b.w, b.h}})
	require.True(t, needsFullCopy(b, false))
	require.True(t, needsFullCopy(&Buf{valid: true}, true), "this frame is fully damaged")
}
