// SPDX-License-Identifier: GPL-3.0-or-later

package coloreditors

import "github.com/emad-elsaid/bui-go/kit"

// NewRamp creates a Ramp node.
func NewRamp() *Ramp {
	w := &Ramp{}
	kit.InitBase(w)
	d := &rampData{n: 2, drag: -1}
	d.pos[1] = 1
	d.col[0][3] = 1
	d.col[1] = [4]float32{1, 1, 1, 1}
	w.data = *d
	return w
}

// NewCurve creates a Curve node.
func NewCurve() *Curve {
	w := &Curve{}
	kit.InitBase(w)
	d := &curveData{nchannels: 1, selected: -1, drag: -1}
	for c := 0; c < 4; c++ {
		d.npts[c] = 2
		d.pts[c][1] = [2]float32{1, 1}
	}
	w.data = *d
	w.HeightUnits = 8
	return w
}

// NewNormal creates a Normal node.
func NewNormal() *Normal {
	w := &Normal{}
	kit.InitBase(w)
	w.Color[0] = 0
	w.Color[1] = 0
	w.Color[2] = 1
	w.HeightUnits = 4
	return w
}

// NewHistogram creates a Histogram node.
func NewHistogram() *Histogram {
	w := &Histogram{}
	kit.InitBase(w)
	w.HeightUnits = 5
	return w
}
