// SPDX-License-Identifier: GPL-3.0-or-later

package coloreditors

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
)

// NormalBallOpts configures NewNormalBall.
type NormalBallOpts struct {
	kit.Opts
	Size     *float64 // widget units; nil keeps upstream's 4
	OnChange func(value [3]float64)
}

// NewNormalBall creates a draggable direction picker drawn as a lit sphere.
func NewNormalBall(label string, value [3]float64, o NormalBallOpts) *Normal {
	n := NewNormal()
	o.Apply(n)
	if label != "" {
		n.SetLabel(label)
	}
	if o.Size != nil {
		n.SetHeight(float32(*o.Size))
	}
	n.store(value)
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n, kit.Handlers{Change: func(kit.Widget) { cb(n.direction()) }})
	}

	return n
}

func (n *Normal) store(value [3]float64) {
	x, y, z := value[0], value[1], value[2]
	l := math.Sqrt(x*x + y*y + z*z)
	if l == 0 {
		l = 1
	}
	n.SetColor([4]float32{
		float32(x / l), float32(y / l), float32(z / l), 1,
	})
}

// NormalBallValue is upstream's NormalBall.value.
func NormalBallValue(n *Normal) [3]float64 {
	if n == nil {
		return [3]float64{}
	}

	return n.direction()
}

func (n *Normal) direction() [3]float64 {
	c := n.Color

	return [3]float64{float64(c[0]), float64(c[1]), float64(c[2])}
}

// SetNormalBallValue aims the ball and reports the normalized value.
func SetNormalBallValue(n *Normal, value [3]float64) {
	if n == nil {
		return
	}
	n.store(value)
	if h := kit.Callbacks(n); h.Change != nil {
		h.Change(n)
	}
}

// NormalBallSize is upstream's size, in widget units.
func NormalBallSize(n *Normal) float64 {
	if n == nil {
		return 0
	}

	return n.HeightValue()
}

// -- histogram ----------------------------------------------------------

// HistogramOpts configures NewHistogramView.
type HistogramOpts struct {
	kit.Opts
	Height   *float64 // widget units; nil keeps upstream's 5
	Channels int      // 1 (default) luma, 3 interleaved RGB
}

// NewHistogramView displays normalized bins as luma or interleaved RGB triples.
func NewHistogramView(bins []float64, o HistogramOpts) *Histogram {
	n := NewHistogram()
	o.Apply(n)
	if o.Height != nil {
		n.SetHeight(float32(*o.Height))
	}
	SetHistogramBins(n, bins, o.Channels)

	return n
}

// SetHistogramBins replaces the bins through HistogramSet.
func SetHistogramBins(n *Histogram, bins []float64, channels int) {
	if n == nil {
		return
	}
	channels = kit.ClampI(channels, 1, 3)

	f := make([]float32, len(bins))
	for i, b := range bins {
		f[i] = float32(b)
	}
	HistogramSet(n, f, len(f)/channels, channels)
}
