// SPDX-License-Identifier: GPL-3.0-or-later

// Command sequence combines a video preview, clips and an audio track.
package main

import (
	"bytes"
	"fmt"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/internal/videoclip"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/video"
	"github.com/emad-elsaid/rasm/widgets/waveform"
)

func soundtrack() []float32 {
	samples := make([]float32, 4*8000)
	for i := range samples {
		t := float64(i) / 8000

		samples[i] = float32(math.Sin(2*math.Pi*220*t) * math.Exp(-5*math.Mod(t, 0.5)))
	}

	return samples
}

func main() {
	showSequence(videoclip.Bytes())
}

// #region sequence

func pausedClip(data []byte, offset time.Duration) *video.Video {
	view := rasm.Init(&video.Video{Source: bytes.NewReader(data), Paused: true, ImageFit: rasm.FitContain})
	view.Video().Seek(offset)

	return view
}

func clip(data []byte, name string, offset time.Duration) *row.Row {
	label := rasm.Init(&text.Text{String: name, Bold: true})

	return rasm.Init(&row.Row{Content: []rasm.Widget{pausedClip(data, offset), label}})
}

func showSequence(data []byte) {
	preview := pausedClip(data, 0)
	status := rasm.Init(&text.Text{String: "Scrub the ruler to preview"})

	var (
		track *timeline.Timeline
		clips []timeline.Event
		seek  func(float64)
	)

	audio := rasm.Init(&waveform.Waveform{
		Samples: soundtrack(),
		OnSeek: func(f float64) {
			at := clips[2].Start + f*clips[2].Duration
			track.SetCursor(at)
			seek(at)
		},
	})

	clips = []timeline.Event{
		{Duration: 2, Child: clip(data, "Take A", 0)},
		{Start: 2, Duration: 2, Child: clip(data, "Take B", 2*time.Second)},
		{Track: 1, Duration: 4, Child: audio},
	}
	seek = func(at float64) {
		audio.SetCursor((at - clips[2].Start) / clips[2].Duration)

		for i, c := range clips[:2] {
			if at >= c.Start && at < c.Start+c.Duration {
				source := 2*float64(i) + at - c.Start
				preview.Video().Seek(time.Duration(source * float64(time.Second)))
				status.SetText(fmt.Sprintf("%.2f s    ·    Take %c", at, 'A'+i))

				return
			}
		}

		status.SetText(fmt.Sprintf("%.2f s    ·    Gap", at))
	}
	track = rasm.Init(&timeline.Timeline{
		Rows:      2,
		Editable:  true,
		NoOverlap: true,
		Step:      1.0 / 24,
		Tracks:    []timeline.Track{{Label: "Video", Height: 3}, {Label: "Audio", Height: 2}},
		Format:    func(t float64) string { return fmt.Sprintf("%.1f s", t) },
		OnSeek:    seek,
		OnEdit: func(updated []timeline.Event) {
			clips = updated

			status.SetText("Edit saved · scrub to preview")
		},
	})

	track.SetView(0, 5)
	track.SetEvents(clips)
	track.SetCursor(0)
	example.Show("sequence", 640, 330, preview, track, status)
}

// #endregion sequence
