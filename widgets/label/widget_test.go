// SPDX-License-Identifier: GPL-3.0-or-later

package label

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm/coretest"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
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
