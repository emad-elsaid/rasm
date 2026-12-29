// SPDX-License-Identifier: GPL-3.0-or-later

// Package histogram plots luma or RGB histogram bins.
package histogram

import (
	"cmp"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Histogram displays one to three channels of sampled bins.
type Histogram struct {
	rasm.Base

	Bins     []float64
	Channels int
}

// Init binds the histogram without copying the live bins.
func (n *Histogram) Init() {
	rasm.InitBase(n)
}

// WidgetInfo exposes the plot as a noninteractive image.
func (*Histogram) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "histogram", A11yRole: a11y.RoleImage}
}

// Destroy releases the bin data and clears the channel count.
func (n *Histogram) Destroy() {
	n.Bins, n.Channels = nil, 0
}

// Set copies count bins, padding missing channel values with zero.
func Set(n *Histogram, bins []float32, count, channels int) {
	n.Channels = scalar.Clamp(channels, 1, 3)
	n.Bins = make([]float64, max(0, count)*n.Channels)

	for i, v := range bins[:min(len(bins), len(n.Bins))] {
		n.Bins[i] = float64(v)
	}

	n.Invalidate()
}

// LayoutWidget requests a six-unit width and defaults to five units of height.
func (n *Histogram) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(n)

		return 0, 0
	}

	return 6 * rd.LayoutUnit(), cmp.Or(n.HeightUnits, 5) * rd.LayoutUnit()
}

// Draw plots the channel bins over a quarter-interval grid.
func (n *Histogram) Draw(rd *rasm.Renderer) {
	back := [4]float32{0.12, 0.12, 0.12, 1}
	rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		rasm.WidgetRadius(&rd.Theme.Regular), rasm.CnrAll, back)
	rd.ClipPush(n.X, n.Y, n.W, n.H)

	for k := 1; k < 4; k++ {
		g := [4]float32{1, 1, 1, 0.06}
		rd.FillF(scalar.FloorF(float32(n.X)+float32(n.W)*float32(k)/4+0.5),
			float32(n.Y), 1, float32(n.H), g)
		rd.FillF(float32(n.X),
			scalar.FloorF(float32(n.Y)+float32(n.H)*float32(k)/4+0.5),
			float32(n.W), 1, g)
	}

	channels := scalar.Clamp(n.Channels, 1, 3)
	if count := len(n.Bins) / channels; count >= 2 {
		pts := make([][2]float32, count+2)

		for ch := range channels {
			var col [4]float32

			if channels == 3 {
				col = Channel(ch + 1)
			} else {
				col = Channel(0)
			}

			pts[0] = [2]float32{float32(n.X), float32(n.Y + n.H)}
			for i := range count {
				v := scalar.Clamp(float32(n.Bins[i*channels+ch]), 0, 1)

				pts[i+1][0] = float32(n.X) + float32(n.W)*float32(i)/float32(count-1)
				pts[i+1][1] = float32(n.Y) + float32(n.H)*(1-v)
			}

			pts[count+1] = [2]float32{float32(n.X + n.W), float32(n.Y + n.H)}

			fill := [4]float32{col[0], col[1], col[2], 0.35}
			line := [4]float32{col[0], col[1], col[2], 0.9}

			rd.R.Polygon(pts, fill)

			for i := 1; i < count; i++ {
				rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 1, line)
			}
		}
	}

	rd.ClipPop()
	rd.OutlineRect(&n.Base)
}

// SetHistogramBins copies the bins and sets the number of interleaved channels.
func SetHistogramBins(n *Histogram, bins []float64, channels int) {
	if n == nil {
		return
	}

	n.Channels = scalar.Clamp(channels, 1, 3)
	n.Bins = slices.Clone(bins)
	n.Invalidate()
}

// Channel returns the plot color for luma, red, green or blue.
func Channel(index int) [4]float32 {
	return [...][4]float32{
		{0.9, 0.9, 0.9, 1}, {0.95, 0.35, 0.35, 1}, {0.4, 0.85, 0.4, 1}, {0.45, 0.55, 1, 1},
	}[index]
}
