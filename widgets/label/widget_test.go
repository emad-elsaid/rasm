// SPDX-License-Identifier: GPL-3.0-or-later

package label

import (
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("Hover text without pointer capture", func(t *testing.T) {
		n := New("FPS", Opt{Tooltip: tooltip.Text("Frames per second")})
		s := coretest.New(n, 240, 100)

		defer s.Close()

		s.Motion(20, 10, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		require.Nil(t, s.Ctx.HitAt(20, 10))
		n.SetTooltip(nil)
		require.False(t, tooltip.Visible(s.Ctx))
	})
}

func TestLabel_Measure(t *testing.T) {
	rd := rasm.NewRenderer()
	n := New("short", Opt{})
	w1, _ := rasm.Natural(n, rd)
	// Use the setter to invalidate the field.
	n.SetText("a much longer label text here")

	w2, _ := rasm.Natural(n, rd)
	require.Greater(t, w2, w1)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestLabel_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	r := gpu.NewRaster(80, 24)
	rd.BeginFrame(r, 80, 24)

	n := New("", Opt{})

	n.Icon = icons.Checkmark()
	n.X, n.Y, n.W, n.H = 0, 0, 40, 20
	n.Draw(rd)

	ink := 0

	for y := range 20 {
		for x := range 40 {
			if pixel(r, x, y)&0x00FFFFFF != 0 {
				ink++
			}
		}
	}

	require.Positive(t, ink, "an icon-only label draws the icon")
}

func TestLabel_PaintRotated(t *testing.T) {
	t.Run("CrossWindow", func(t *testing.T) {
		var owner rasm.Caches

		defer owner.Close()

		var first *rotEntry

		for range 2 {
			n := New("", Opt{})
			ctx := rasm.NewContextWithResources(n, nil, &owner)
			coretest.Frame(ctx.RD, 120, 200)
			n.PaintRotated(ctx.RD, 20, 10, "Item", [4]uint8{255, 255, 255, 255})

			entries := *rasm.Cache[rotationCache](ctx)
			require.Len(t, entries, 1)

			for _, entry := range entries {
				if first == nil {
					first = entry
				}

				require.Same(t, first, entry)
			}

			ctx.Free()
		}
	})

	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 120, 200)
	// a bare draw of the rotated text helper: some white ink lands
	New("", Opt{}).PaintRotated(rd, 20, 10, "Item", [4]uint8{255, 255, 255, 255})

	var lit int

	for _, px := range r.Pixels() {
		if px != 0 {
			lit++
		}
	}

	require.Positive(t, lit)

	var (
		wg   sync.WaitGroup
		bars [8]*Label
	)

	for g := range bars {
		bars[g] = New("", Opt{})

		ctx := rasm.NewContext(bars[g])
		t.Cleanup(ctx.Free)

		wg.Go(func() {
			r := gpu.NewRaster(120, 200)
			rd := ctx.RD
			rd.BeginFrame(r, r.Width(), r.Height())
			rd.ClipReset(120, 200)

			for i := range 150 {
				bars[g].PaintRotated(rd, 20, 10, fmt.Sprintf("tab %d-%d", g, i%90), [4]uint8{255, 255, 255, 255})
			}
		})
	}

	wg.Wait()

	for g, bar := range bars {
		cache := *rasm.Cache[rotationCache](bar.Ctx())
		require.NotEmpty(t, cache)
		require.LessOrEqual(t, len(cache), 64)

		for key := range cache {
			require.Contains(t, key.text, fmt.Sprintf("tab %d-", g))
		}
	}
}

func labelFrame(r *gpu.Raster) *rasm.Renderer {
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())

	return rd
}

func TestLabel_DrawIcon(t *testing.T) {
	r := gpu.NewRaster(120, 20)
	rect := image.Rect(0, 0, 120, 20)
	require.InDelta(t, float64(TextIconCX(rect, "")), float64(rect.Min.X)+60, 1e-6)
	require.Less(t, TextIconCX(rect, "label"), TextIconCX(rect, ""))

	var line Label

	line.Present(rect, "label", icons.Checkmark(), [4]uint8{255, 255, 255, 255}, rasm.AlignCenter)
	line.DrawIcon(labelFrame(r), rect, line.ink, true)

	var icon, label int

	for i, p := range r.Pixels() {
		if p&0x00FFFFFF == 0 {
			continue
		}

		if i%120 < 20 {
			icon++
		} else {
			label++
		}
	}

	require.Positive(t, icon, "centered labels keep their icon at the left edge")
	require.Positive(t, label)
}

func painted(r *gpu.Raster) int {
	n := 0

	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			n++
		}
	}

	return n
}

func TestLabel_UnderlineText(t *testing.T) {
	col := [4]uint8{255, 255, 255, 255}
	r := gpu.NewRaster(80, 24)
	rd := labelFrame(r)

	var line Label

	line.drawPadded(rd, image.Rect(0, 0, 80, 24), "File", col, rasm.AlignLeft, false, rd.Pad())

	plain := painted(r)

	line.UnderlineEnd = 1

	ru := gpu.NewRaster(80, 24)
	rd.BeginFrame(ru, ru.Width(), ru.Height())

	line.drawPadded(rd, image.Rect(0, 0, 80, 24), "File", col, rasm.AlignLeft, false, rd.Pad())
	require.Greater(t, painted(ru), plain, "the menu key underline paints")
}

func TestLabel_DrawPadded(t *testing.T) {
	caption := New("", Opt{})

	t.Run("Logical alignment", func(t *testing.T) {
		r := gpu.NewRaster(200, 40)
		rd := labelFrame(r)

		for _, tc := range []struct {
			s     string
			align int
			right bool
		}{
			{"abc", rasm.AlignStart, false},
			{"abc", rasm.AlignEnd, true},
			{"سلام", rasm.AlignStart, true},
			{"سلام", rasm.AlignEnd, false},
		} {
			r.Clear(0, 0, 200, 40)
			caption.drawPadded(
				rd,
				rasm.Pixels(0, 0, 200, 40),
				tc.s,
				rasm.DefaultTheme().Text,
				tc.align,
				false,
				rd.Pad(),
			)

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
		rd := labelFrame(gpu.NewRaster(8192, 60))

		line := strings.Repeat("i", 510) + "éXYZ"
		got := caption.drawPadded(
			rd,
			rasm.Pixels(0, 0, 8192, 60),
			line+"\ni",
			rasm.DefaultTheme().Text,
			rasm.AlignLeft,
			false,
			rd.Pad(),
		)
		require.InDelta(t, rd.TextWidth(line, false), got, 0)
	})

	t.Run("TextInEllipsizes", func(t *testing.T) {
		r := gpu.NewRaster(200, 24)
		rd := labelFrame(r)

		// wide text in a narrow rect: drawn, and narrower than the full text
		full := "the quick brown fox jumps over the lazy dog"
		rect := rasm.Pixels(0, 0, 80, 24)
		drawn := caption.drawPadded(rd, rect, full, rasm.DefaultTheme().Text, rasm.AlignLeft, false, rd.Pad())
		require.Less(t, drawn, rd.TextWidth(full, false))
		require.Greater(t, drawn, float32(10))
	})

	t.Run("EllipsisAlwaysDraws", func(t *testing.T) {
		r := gpu.NewRaster(40, 20)
		rd := labelFrame(r)

		w := caption.drawPadded(
			rd,
			rasm.Pixels(0, 0, 6, 20),
			"some long text",
			rasm.DefaultTheme().Text,
			rasm.AlignLeft,
			false,
			rd.Pad(),
		)
		require.Greater(t, w, float32(0)) // at least the ellipsis
	})
}
