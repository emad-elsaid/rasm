// SPDX-License-Identifier: GPL-3.0-or-later

// The frame renderer: its defaults and its frame boundary.

package rasm

import (
	"image"
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/gif"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/stretchr/testify/require"
)

func TestNewRenderer(t *testing.T) {
	rd := NewRenderer()
	require.InDelta(t, float32(1), rd.TextScale, 0)
	require.Equal(t, 1, rd.Shadow)
	require.Nil(t, rd.R)
}

func TestRenderer_LayoutUnit(t *testing.T) {
	var rd *Renderer

	require.InDelta(t, Unit(), rd.LayoutUnit(), 0)
	require.Equal(t, Unit(), rd.Unit())

	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := theme.NewRegistry()
	require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"Sized","font.size":20}]}`)))
	require.True(t, ctx.ApplyTheme(reg, "Sized"))
	ctx.SetScale(1.25)

	rd = ctx.RD
	require.InDelta(t, 34.5, rd.LayoutUnit(), 0.001)
	require.Equal(t, ctx.Unit(), rd.Unit())

	rd.ViewScale = 2
	rd.TextScale = 3
	require.InDelta(t, 56, rd.LayoutUnit(), 0.001)
	require.Equal(t, 56, rd.Unit())
	require.InDelta(t, 120, rd.FontSize(), 0)
	require.InDelta(t, rd.LineHeight(), rd.RowHeight(), 0)
	ctx.SetFontSize(11)
	require.InDelta(t, 56, rd.LayoutUnit(), 0.001)
	require.InDelta(t, 66, rd.FontSize(), 0)

	for _, points := range []float32{11, 16, 24} {
		ctx.SetFontSize(points)
		require.Equal(t, 35, ctx.Unit())
		require.Equal(t, 14, ctx.Pad())
		require.InDelta(t, 56, rd.LayoutUnit(), 0)
		require.InDelta(t, 22.4, rd.LayoutPad(), 0.001)
		require.Equal(t, 32, rd.IconSize())
		require.InDelta(t, 16, rd.SpaceX(), 0)
		require.InDelta(t, 12, rd.SpaceY(), 0)
		require.InDelta(t, 56*rd.Theme.Regular.Roundness, rd.WidgetRadius(&rd.Theme.Regular), 0)
	}
}

func TestRenderer_DrawNodeImageFit(t *testing.T) {
	t.Run("clear after publication requests repaint", func(t *testing.T) {
		n := newTestImageWidget()
		ctx := NewContext(n)

		defer ctx.Free()

		cache := NewImageCache()
		ctx.SetImageCache(cache)
		n.SetImageSourceFS(nil, writeCachePNG(t, 4, 4), FitContain)
		cache.SetNotify(func() {
			require.Equal(t, 1, cache.Poll())
			cache.Clear()
		})

		rd := testFrame(gpu.NewRaster(4, 4))
		rd.DrawNodeImageFit(&n.ImageData, FitContain, 0, [4]float32{0, 0, 4, 4}, 1)
		require.Equal(t, []image.Rectangle{Pixels(0, 0, 4, 4)}, ctx.pending)
		require.Zero(t, cache.Stats().Sources)
	})

	t.Run("exit during zoom probe cancels draw", func(t *testing.T) {
		n := newTestImageWidget()
		ctx := NewContext(n)

		defer ctx.Free()

		d := gif.Decoder()
		probe := d.Probe
		calls := 0

		d.Probe = func(data []byte) (imbuf.ImageInfo, bool) {
			calls++
			if calls == 1 {
				ctx.ImageCache().Exit()
			}

			return probe(data)
		}

		cache := NewImageCache(d)
		ctx.SetImageCache(cache)
		n.SetImageSourceFS(nil, writeGIF(t), FitCover)

		rd := testFrame(gpu.NewRaster(4, 4))

		rd.ViewScale = 2
		rd.DrawNodeImageFit(&n.ImageData, FitCover, 0, [4]float32{0, 0, 4, 4}, 1)
		require.Positive(t, calls)
		require.Zero(t, cache.Stats().Sources)
		require.Zero(t, cache.Stats().Entries)
		require.Zero(t, imageNextDue(ctx))

		rd.DrawNodeImageFit(&n.ImageData, FitCover, 0, [4]float32{0, 0, 4, 4}, 1)
		require.NotZero(t, imageNextDue(ctx))
	})

	t.Run("switch cache during paint", func(t *testing.T) {
		n := newTestImageWidget()
		ctx := NewContext(n)

		defer ctx.Free()

		outer := NewImageCache()
		ctx.SetImageCache(outer)

		pass := imagePassBegin(ctx, Pixels(0, 0, 4, 4))

		defer pass.endPass()

		cache := NewImageCache(gif.Decoder())
		cache.SetBudget(0)
		ctx.SetImageCache(cache)
		n.SetImageSourceFS(nil, writeGIF(t), FitContain)

		rd := testFrame(gpu.NewRaster(4, 4))
		rd.DrawNodeImageFit(&n.ImageData, FitContain, 0, [4]float32{0, 0, 4, 4}, 1)
		require.NotZero(t, imageNextDue(ctx))
		require.Same(t, outer, ctx.imagePass.cache)
	})

	n := newTestImageWidget()
	ctx := NewContext(n)

	defer ctx.Free()

	cache := NewImageCache(gif.Decoder())
	cache.SetBudget(0)
	ctx.SetImageCache(cache)
	n.SetImageSourceFS(nil, writeGIF(t), FitContain)

	rd := testFrame(gpu.NewRaster(4, 4))
	rd.DrawNodeImageFit(&n.ImageData, FitContain, 0, [4]float32{0, 0, 4, 4}, 1)
	require.NotZero(t, imageNextDue(ctx))
	ctx.SetImageCache(nil)
	require.Zero(t, cache.Stats().Sources)
}

func TestRenderer_Icon(t *testing.T) {
	t.Run("FolderOutlineFollowsWindowTheme", func(t *testing.T) {
		rd := NewRenderer()
		render := func(border uint8) []uint32 {
			frame := gpu.NewRaster(24, 24)
			rd.BeginFrame(frame, 24, 24)

			palette := *rd.Theme

			palette.IconBorder = border
			rd.Theme = &palette
			rd.Fill(0, 0, 24, 24, color.NRGBA{153, 153, 153, 255})
			rd.Icon(icons.FileFolder(), 12, 12, nil, 1, 16)

			return frame.Pixels()
		}
		plain := render(0)
		outlined := render(142)
		require.Equal(t, plain[12*24+12], outlined[12*24+12])
		require.NotEqual(t, plain, outlined)
		require.Equal(t, plain, render(0))
	})

	for _, tc := range []struct {
		icon icons.Icon
		size float32
	}{
		{icons.Checkmark(), 0},
		{icons.Minus(), 16},
	} {
		t.Run(tc.icon.Name(), func(t *testing.T) {
			r := gpu.NewRaster(24, 24)
			testFrame(r).Icon(tc.icon, 12, 12, nil, 1, tc.size)

			for _, p := range r.Pixels() {
				if p&0x00FFFFFF != 0 {
					return
				}
			}

			t.Fatal("icon painted no pixels")
		})
	}
}

func TestRenderer_SetTextResources(t *testing.T) {
	first, second := NewRenderer(), NewRenderer()
	fonts := first.TextResources()
	require.NotSame(t, fonts, second.TextResources())

	r := gpu.NewRaster(40, 20)
	target := gpu.NewRaster(40, 20)
	r.AttachSink(gpu.NewSoftwareBackend(target).Sink())
	second.BeginFrame(r, 40, 20)
	require.Same(t, second.TextResources(), target.TextResources())

	second.SetTextResources(fonts)
	require.Same(t, fonts, r.TextResources())
	require.Same(t, fonts, target.TextResources())
	second.EndFrame()
	require.Same(t, fonts, second.TextResources())
}

func TestRenderer_BeginFrame(t *testing.T) {
	rd := NewRenderer()
	r := gpu.NewRaster(40, 20)
	rd.BeginFrame(r, 40, 20)
	require.Same(t, r, rd.R)
	require.Equal(t, image.Rect(0, 0, 40, 20), rd.Clip)
	rd.ClipPush(5, 5, 10, 10)
	require.Equal(t, image.Rect(5, 5, 15, 15), rd.Clip)

	rd.ClipPush(20, 0, 5, 5)
	require.True(t, rd.Clip.Empty())
	rd.ClipPop()
	require.Equal(t, image.Rect(5, 5, 15, 15), rd.Clip)
	rd.EndFrame()

	require.Nil(t, rd.R)
	require.Empty(t, rd.stack)
	// measuring still works without a raster
	require.Positive(t, rd.FontSize())
}

func TestRendererOf(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)

	defer ctx.Free()

	ctx.Root().layoutScale = 2
	ctx.RD.ClipReset(100, 100)
	ctx.RD.ClipPush(1, 1, 80, 80)
	ctx.RD.ClipPop()

	scaled := RendererOf(root)
	require.InDelta(t, float32(2), scaled.ViewScale, 0)

	frame := newRenderFrame(ctx, gpu.NewRaster(32, 24), 32, 24)
	rd := frame.renderer
	require.Same(t, ctx.RD.TextResources(), rd.TextResources())
	require.Same(t, scaled.TextResources(), rd.TextResources())
	ctx.RD.pushFrame(rd)

	defer ctx.RD.popFrame(rd)
	defer rd.EndFrame()

	rd.ClipPush(4, 4, 8, 8)
	scaled.ClipPush(1, 1, 5, 5)
	rd.ClipPop()
	require.Equal(t, image.Rect(0, 0, 32, 24), rd.Clip)
}

func TestRenderer_PushFrame(t *testing.T) {
	t.Run("DeepThenShallow", func(t *testing.T) {
		owner := NewRenderer()
		r := gpu.NewRaster(10, 10)

		for _, depth := range []int{4096, 2, 2} {
			frame := NewRenderer()
			frame.BeginFrame(r, 10, 10)
			owner.pushFrame(frame)

			for range depth {
				frame.ClipPush(1, 1, 5, 5)
			}

			for range depth {
				frame.ClipPop()
			}

			require.Equal(t, image.Rect(0, 0, 10, 10), frame.Clip)
			frame.EndFrame()
			owner.popFrame(frame)
		}

		require.Less(t, cap(owner.stack), 4096)
	})

	owner, outer, inner := NewRenderer(), NewRenderer(), NewRenderer()
	owner.ClipReset(100, 100)
	owner.ClipPush(1, 1, 80, 80)
	owner.ClipPop()

	owner.pushFrame(outer)
	outer.ClipReset(80, 80)
	outer.ClipPush(5, 5, 40, 40)
	owner.pushFrame(inner)
	inner.ClipReset(20, 20)
	inner.ClipPush(2, 2, 5, 5)
	inner.EndFrame()
	owner.popFrame(inner)

	require.Same(t, outer, owner.currentFrame())
	outer.ClipPop()
	require.Equal(t, image.Rect(0, 0, 80, 80), outer.Clip)
	outer.EndFrame()
	owner.popFrame(outer)
	require.Nil(t, owner.currentFrame())
}

func TestRenderer_TextWidth(t *testing.T) {
	rd := NewRenderer()
	calls := 0
	r := gpu.NewRaster(1, 1)
	r.AttachSink(&gpu.FuncSink{MeasureTextFunc: func(_ string, _ int, _ float32, _ string) (float32, bool) {
		calls++

		return 321, true
	}})
	rd.BeginFrame(r, 1, 1)
	rd.EndFrame()

	require.InDelta(t, float32(321), rd.TextWidth("long text", false), 0)
	require.Equal(t, 1, calls)
}

// ImeCompOf exposes the widget's composition state to external tests.
func ImeCompOf(n *Base) *text.Composition {
	return imeComp(n)
}

func TestRenderer_RoundBox(t *testing.T) {
	r := gpu.NewRaster(60, 30)

	testFrame(r).RoundBox(10, 5, 40, 20, 8, CnrTL, [4]float32{1, 1, 1, 1})
	// top-left is rounded away, bottom-left stays square
	require.Zero(t, pixel(r, 10, 5)&0x00FFFFFF)
	require.NotZero(t, pixel(r, 10, 24)&0x00FFFFFF)
}

func TestRenderer_FitLen(t *testing.T) {
	t.Run("Backend grapheme fitting", func(t *testing.T) {
		rd := testFrame(gpu.NewRaster(80, 40))

		rd.measureText = func(_ string, _ int, _ float32, s string) (float32, bool) { return float32(len(s)), true }

		for _, cluster := range []string{"a\u0301", "👨‍👩‍👧‍👦"} {
			s := cluster + "abcdef"
			require.Zero(t, rd.FitLen(s, 2, false))
			require.Equal(t, len(cluster), rd.WrapLen(s, 2, false))
		}
	})
}

func TestRenderer_ClipPush(t *testing.T) {
	r := gpu.NewRaster(50, 20)
	rd := testFrame(r)
	rd.ClipPush(10, 10, 5, 5) // intersects [10..15]
	rd.ClipPush(20, 20, 5, 5) // empty: everything is clipped now
	rd.Fill(0, 0, 50, 20, color.NRGBA{255, 255, 255, 255})

	for _, p := range r.Pixels() {
		require.Zero(t, p)
	}

	rd.ClipPop() // back to [10..15]
	rd.Fill(0, 0, 50, 20, color.NRGBA{255, 255, 255, 255})
	require.NotZero(t, pxAt(r, 12, 12))
	require.Zero(t, pxAt(r, 0, 0))
}

func testFrame(r *gpu.Raster) *Renderer {
	rd := NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())

	return rd
}
