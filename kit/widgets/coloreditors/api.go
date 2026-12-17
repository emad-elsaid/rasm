// SPDX-License-Identifier: GPL-3.0-or-later

package coloreditors

import "github.com/emad-elsaid/bui-go/kit"

// NewRamp creates a Ramp node.
func NewRamp() *Ramp {
	w := &Ramp{data: rampData{n: 2, drag: -1}}
	kit.InitBase(w)
	w.data.pos[1] = 1
	w.data.col[0][3] = 1
	w.data.col[1] = [4]float32{1, 1, 1, 1}

	return w
}

// NewCurve creates a Curve node.
func NewCurve() *Curve {
	w := &Curve{data: curveData{nchannels: 1, selected: -1, drag: -1}}
	kit.InitBase(w)

	for c := range 4 {
		w.data.npts[c] = 2
		w.data.pts[c][1] = [2]float32{1, 1}
	}
	w.HeightUnits = 8

	return w
}

// NewNormal creates a Normal node.
func NewNormal() *Normal {
	w := &Normal{}
	kit.InitBase(w, &w.LabelText, &w.ColorField)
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
