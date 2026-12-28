// SPDX-License-Identifier: GPL-3.0-or-later

// Command waveformmonitor compares video luma with individual channel levels.
package main

import (
	"image"
	"image/color"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/waveformmonitor"
)

func main() {
	// #region waveformmonitor
	frame := image.NewRGBA(image.Rect(0, 0, 512, 128))

	for x := range 512 {
		for y := range 128 {
			v := float64(x)*math.Pi/256 + float64(y)/128
			r := uint8(127 + 120*math.Sin(2*v))
			b := uint8(127 + 95*math.Cos(3*v))
			frame.SetRGBA(x, y, color.RGBA{r, uint8(x / 2), b, 255})
		}
	}

	luma := rasm.Init(&waveformmonitor.WaveformMonitor{Input: frame})
	parade := rasm.Init(&waveformmonitor.WaveformMonitor{Input: frame, Parade: true})
	// #endregion waveformmonitor
	example.Show("waveformmonitor", 580, 510, luma, parade)
}
