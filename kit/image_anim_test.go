// Tests for animated image sources (GIF frame clock).
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu/imbuf"
	"github.com/stretchr/testify/require"
)

func writeGIF(t *testing.T) string {
	t.Helper()
	pal := color.Palette{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}}
	frame := func(c color.Color) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
		for i := range img.Pix {
			if c == pal[0] {
				img.Pix[i] = 0
			} else {
				img.Pix[i] = 1
			}
		}
		return img
	}
	g := &gif.GIF{
		Image: []*image.Paletted{frame(pal[0]), frame(pal[1])},
		Delay: []int{5, 5},
	}
	path := filepath.Join(t.TempDir(), "anim.gif")
	f, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, gif.EncodeAll(f, g))
	require.NoError(t, f.Close())
	return path
}

func TestAnimatedSourcePlaysWhenShown(t *testing.T) {
	path := writeGIF(t)
	src := imageSourceGet(path)
	var info imbuf.ImageInfo
	require.True(t, imageSourceInfo(src, &info))
	a := imageSourceAnim(src)
	require.NotNil(t, a, "the GIF opens as an animation")
	require.NotNil(t, src.animFrame)

	first := src.animFrame.Rect[0]
	src.animDue = NowSeconds() - 1 // due now
	require.False(t, ImageTick(), "nobody draws it: paused")

	ctx := NewContext(nil)
	ctx.FullDirty = false
	src.waiters = map[*Context]imageWaiter{ctx: {gen: imageCache.gen, rect: Rect{0, 0, 4, 4}}}
	require.Greater(t, imageNextDue(ctx), 0.0)
	require.True(t, ImageTick(), "shown: the next frame advanced")
	require.NotEqual(t, first, src.animFrame.Rect[0], "the frame pixels changed")
	require.NotEmpty(t, ctx.Dirty, "only the waiter rect is damaged")

	defer SetAnimations(true)
	SetAnimations(false)
	src.animDue = NowSeconds() - 1
	require.False(t, ImageTick(), "reduced motion holds the frame")
	require.Zero(t, imageNextDue(ctx))
}

func TestImageTickDamagesWithoutHoldingCacheLock(t *testing.T) {
	path := writeGIF(t)
	src := imageSourceGet(path)
	var info imbuf.ImageInfo
	require.True(t, imageSourceInfo(src, &info))
	require.NotNil(t, imageSourceAnim(src))

	ctx := NewContext(nil)
	defer ctx.Free()
	ctx.FullDirty = false
	done := make(chan struct{})
	var once sync.Once
	ctx.Host = HostFuncs{RequestFunc: func() {
		ImageStats()
		ImagePoll()
		once.Do(func() { close(done) })
	}}
	src.animDue = NowSeconds() - 1
	src.waiters = map[*Context]imageWaiter{ctx: {gen: imageCache.gen, rect: Rect{0, 0, 4, 4}}}
	go ImageTick()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("host callback deadlocked on the image cache lock")
	}
}
