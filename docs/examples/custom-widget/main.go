// SPDX-License-Identifier: GPL-3.0-or-later

// Command custom-widget pairs a custom lamp widget with an inspector.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/custom-widget/lamp"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region custom-widget
	light := rasm.Init(&lamp.Lamp{On: true, Glow: 1, Hue: 44})

	root := rasm.Init(&split.Split{Left: light, Right: lampInspector(light), InitialRatio: .64})

	// #endregion custom-widget
	example.ShowFilled("custom-widget", 720, 420, root)
}

// #region lamp-controls
func lampInspector(light *lamp.Lamp) *column.Column {
	control := func(label string, field *float32, low, high float64) *slider.Slider {
		return rasm.Init(&slider.Slider{
			Label: text.Text{String: label}, Value: float64(*field),
			Vmin: low, Vmax: high, HasMax: true, Precision: 2,
			OnChange: func(v float64) {
				*field = float32(v)

				light.Invalidate()
			},
		})
	}

	return rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&panel.Panel{
				Title: text.Text{String: "Shape"},
				Content: []rasm.Widget{
					control("Size", &light.Size, .5, 1.25),
					control("Height", &light.Height, .5, 1.8),
				},
			}),
			rasm.Init(&panel.Panel{
				Title:   text.Text{String: "Light"},
				Content: []rasm.Widget{control("Glow", &light.Glow, 0, 2), control("Hue", &light.Hue, 0, 360)},
			}),
		},
	})
}

// #endregion lamp-controls

func alternate() {
	// #region custom-widget-alternate
	root := rasm.Init(&row.Row{})

	first := rasm.Init(&lamp.Lamp{On: true, Glow: 1, Hue: 44})
	second := rasm.Init(&lamp.Lamp{Glow: 1, Hue: 44})

	root.Add(first)
	root.Add(second)
	// #endregion custom-widget-alternate
	example.ShowFilled("custom-widget alternate", 420, 280, root)
}
