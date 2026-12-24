// SPDX-License-Identifier: GPL-3.0-or-later

package label

import (
	"fmt"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm/coretest"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/stretchr/testify/require"
)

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

		wg.Go(func() {
			r := gpu.NewRaster(120, 200)
			rd := rasm.NewRenderer()
			rd.BeginFrame(r, r.Width(), r.Height())
			rd.ClipReset(120, 200)

			for i := range 150 {
				bars[g].PaintRotated(rd, 20, 10, fmt.Sprintf("tab %d-%d", g, i%90), [4]uint8{255, 255, 255, 255})
			}
		})
	}

	wg.Wait()

	for g, bar := range bars {
		require.NotEmpty(t, bar.rotCache)
		require.LessOrEqual(t, len(bar.rotCache), 64)

		for key := range bar.rotCache {
			require.Contains(t, key.text, fmt.Sprintf("tab %d-", g))
		}
	}
}
