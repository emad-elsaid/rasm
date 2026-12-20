// SPDX-License-Identifier: GPL-3.0-or-later

// Command waveform scrubs a synthesized clip inside a timeline.
package main

import (
	"math"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/timeline"
	"github.com/emad-elsaid/bui-go/kit/widgets/waveform"
)

func main() {
	// #region waveform
	samples := make([]float32, 48000)
	for i := range samples {
		t := float64(i) / 8000
		gain := math.Exp(-4*math.Mod(t, 0.75)) * (0.75 + 0.23*math.Cos(7*t))
		samples[i] = float32(gain * math.Sin(2*math.Pi*220*t))
	}
	track := timeline.New(timeline.Opt{Tracks: []timeline.Track{{Label: "Audio", Height: 4}}})
	track.SetView(0, 8)
	clip := waveform.New(samples, waveform.Opt{OnSeek: func(fraction float64) {
		track.SetCursor(1 + 6*fraction)
	}})
	clip.SetCursor(0.4)
	track.SetEvents([]timeline.Event{{Start: 1, Duration: 6, Child: clip}})
	// #endregion waveform
	example.Show("waveform", 620, 170, track)
}
