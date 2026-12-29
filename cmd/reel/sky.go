// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"math"

	"github.com/emad-elsaid/rasm"
)

type sky struct {
	rasm.Base
}

func (s *sky) Init() {
	rasm.InitBase(s)
}

func (s *sky) Draw(rd *rasm.Renderer) {
	w, h := float32(s.W), float32(s.H)
	top, horizon := rgb(0x100e28), rgb(0xc35b68)

	for y := float32(0); y < h; y += 6 {
		t := y / h
		rd.R.FillRect(0, y, w, 6, mix(top, horizon, t*t*t))
	}

	for i := range 120 {
		x, y := float32(i*443%997)/997*w, float32(i*i*79%701)/920*h
		rd.R.FillRect(x, y, 3, 3, rgb(white).WithAlpha(float32(i%7+1)*.07))
	}

	for i := -12; i <= 12; i++ {
		d := float32(math.Round(math.Sqrt(float64(150-i*i)))) * 6
		rd.R.FillRect(.963*w-d, h*.71+float32(i*6), 2*d, 6, rgb(0xffaa78))
	}

	for k, c := range []int{0x632f50, 0x371c39, 0x140e25} {
		for i := range 32 {
			y := h*(.78+.082*float32(k)) + float32((i+4*k)*17%5)*5
			rd.R.FillRect(float32(i)*w/32, y, w/32+1, h-y, rgb(c))
		}
	}
}
