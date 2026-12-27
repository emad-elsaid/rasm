// SPDX-License-Identifier: GPL-3.0-or-later

// Package histogram plots luma or RGB histogram bins.
package histogram

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Histogram displays one to three channels of sampled bins.
type Histogram struct {
	rasm.Base

	data histData
}

// New displays normalized bins as luma or interleaved RGB triples.
func New(bins []float64, o Opt) *Histogram {
	n := &Histogram{}
	rasm.InitBase(n)

	n.HeightUnits = 5
	o.Apply(n)

	if o.Height != nil {
		n.SetHeight(float32(*o.Height))
	}

	SetHistogramBins(n, bins, o.Channels)

	return n
}

// WidgetInfo exposes the plot as a noninteractive image.
func (*Histogram) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "histogram", A11yRole: a11y.RoleImage}
}

type histData struct {
	bins     []float32
	n        int
	channels int
}

// Destroy releases the bin data and clears the channel count.
func (n *Histogram) Destroy() {
	n.data = histData{}
}

// Set replaces the sample bins for the given channel count.
func Set(n *Histogram, bins []float32, count, channels int) {
	h := &n.data

	channels = max(1, min(channels, 3))

	size := max(1, count*channels)

	h.bins = make([]float32, size)
	copy(h.bins, bins)

	h.n = count
	h.channels = channels

	n.Invalidate()
}

// Measure returns a six-unit width and the configured height in pixels.
func (n *Histogram) Measure(rd *rasm.Renderer) (width, height float32) {
	return 6 * rd.LayoutUnit(), n.HeightUnits * rd.LayoutUnit()
}

// Draw plots the channel bins over a quarter-interval grid.
func (n *Histogram) Draw(rd *rasm.Renderer) {
	h := &n.data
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

	if h.n >= 2 {
		pts := make([][2]float32, h.n+2)
		for ch := range h.channels {
			var col [4]float32

			if h.channels == 3 {
				col = Channel(ch + 1)
			} else {
				col = Channel(0)
			}

			pts[0] = [2]float32{float32(n.X), float32(n.Y + n.H)}
			for i := range h.n {
				v := scalar.Clamp(h.bins[i*h.channels+ch], 0, 1)

				pts[i+1][0] = float32(n.X) + float32(n.W)*float32(i)/float32(h.n-1)
				pts[i+1][1] = float32(n.Y) + float32(n.H)*(1-v)
			}

			pts[h.n+1] = [2]float32{float32(n.X + n.W), float32(n.Y + n.H)}

			fill := [4]float32{col[0], col[1], col[2], 0.35}
			line := [4]float32{col[0], col[1], col[2], 0.9}

			rd.R.Polygon(pts, fill)

			for i := 1; i < h.n; i++ {
				rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 1, line)
			}
		}
	}

	rd.ClipPop()
	rd.OutlineRect(&n.Base)
}

// SetHistogramBins replaces the bins through Set.
func SetHistogramBins(n *Histogram, bins []float64, channels int) {
	if n == nil {
		return
	}

	channels = scalar.Clamp(channels, 1, 3)

	f := make([]float32, len(bins))
	for i, b := range bins {
		f[i] = float32(b)
	}

	Set(n, f, len(f)/channels, channels)
}

// Channel returns the plot color for luma, red, green or blue.
func Channel(index int) [4]float32 {
	return [...][4]float32{
		{0.9, 0.9, 0.9, 1}, {0.95, 0.35, 0.35, 1}, {0.4, 0.85, 0.4, 1}, {0.45, 0.55, 1, 1},
	}[index]
}
