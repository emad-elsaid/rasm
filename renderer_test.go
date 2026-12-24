// SPDX-License-Identifier: GPL-3.0-or-later

// The frame renderer: its defaults and its frame boundary.

package rasm

import (
	"image"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestNewRenderer(t *testing.T) {
	rd := NewRenderer()
	require.InDelta(t, float32(1), rd.TextScale, 0)
	require.Equal(t, 1, rd.Shadow)
	require.Nil(t, rd.R)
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

	ctx.Root.layoutScale = 2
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

func testFrame(r *gpu.Raster) *Renderer {
	rd := NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())

	return rd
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

func TestDrawText(t *testing.T) {
	t.Run("Backend grapheme fitting", func(t *testing.T) {
		rd := testFrame(gpu.NewRaster(80, 40))

		rd.measureText = func(_ string, _ int, _ float32, s string) (float32, bool) { return float32(len(s)), true }

		for _, cluster := range []string{"a\u0301", "👨‍👩‍👧‍👦"} {
			s := cluster + "abcdef"
			drawn, ell := fitWithEllipsis(rd, s, 5, false)
			require.True(t, ell)
			require.Equal(t, "…", drawn)
			require.Equal(t, len(cluster), tipWrapLen(rd, s, 2))
		}
	})

	t.Run("Logical alignment", func(t *testing.T) {
		r := gpu.NewRaster(200, 40)
		rd := testFrame(r)

		for _, tc := range []struct {
			s     string
			align int
			right bool
		}{
			{"abc", AlignStart, false},
			{"abc", AlignEnd, true},
			{"سلام", AlignStart, true},
			{"سلام", AlignEnd, false},
		} {
			r.Clear(0, 0, 200, 40)
			DrawText(rd, Pixels(0, 0, 200, 40), tc.s, DefaultTheme().Text, tc.align, false)

			count := 0

			for i, p := range r.Pixels() {
				if p != 0 {
					require.Equal(t, tc.right, i%200 >= 100)

					count++
				}
			}

			require.Positive(t, count)
		}
	})

	t.Run("WideMultiline", func(t *testing.T) {
		rd := testFrame(gpu.NewRaster(8192, 60))

		line := strings.Repeat("i", 510) + "éXYZ"
		got := DrawText(rd, Pixels(0, 0, 8192, 60), line+"\ni", DefaultTheme().Text, AlignLeft, false)
		require.InDelta(t, rd.TextWidth(line, false), got, 0)
	})

	t.Run("TextInEllipsizes", func(t *testing.T) {
		r := gpu.NewRaster(200, 24)
		rd := testFrame(r)

		// wide text in a narrow rect: drawn, and narrower than the full text
		full := "the quick brown fox jumps over the lazy dog"
		rect := Pixels(0, 0, 80, 24)
		drawn := DrawText(rd, rect, full, DefaultTheme().Text, AlignLeft, false)
		require.Less(t, drawn, rd.TextWidth(full, false))
		require.Greater(t, drawn, float32(10))
	})

	t.Run("EllipsisAlwaysDraws", func(t *testing.T) {
		r := gpu.NewRaster(40, 20)
		rd := testFrame(r)

		w := DrawText(rd, Pixels(0, 0, 6, 20), "some long text", DefaultTheme().Text, AlignLeft, false)
		require.Greater(t, w, float32(0)) // at least the ellipsis
	})
}

func TestRenderer_ClipPush(t *testing.T) {
	r := gpu.NewRaster(50, 20)
	rd := testFrame(r)
	rd.ClipPush(10, 10, 5, 5) // intersects [10..15]
	rd.ClipPush(20, 20, 5, 5) // empty: everything is clipped now
	rd.Fill(0, 0, 50, 20, [4]uint8{255, 255, 255, 255})

	for _, p := range r.Pixels() {
		require.Zero(t, p)
	}

	rd.ClipPop() // back to [10..15]
	rd.Fill(0, 0, 50, 20, [4]uint8{255, 255, 255, 255})
	require.NotZero(t, pxAt(r, 12, 12))
	require.Zero(t, pxAt(r, 0, 0))
}
