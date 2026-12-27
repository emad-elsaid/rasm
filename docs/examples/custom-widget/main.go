// SPDX-License-Identifier: GPL-3.0-or-later

// Command custom-widget pairs a custom lamp widget with an inspector.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/custom-widget/lamp"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/split"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region custom-widget
	light := lamp.New()

	light.On = true

	root := split.New(
		light,
		lampInspector(light),
		split.Opt{Factor: new(.64)},
	)

	// #endregion custom-widget
	example.ShowFilled("custom-widget", 720, 420, root)
}

// #region lamp-controls
func lampInspector(light *lamp.Lamp) *column.Column {
	control := func(label string, field *float32, low, high float64) *slider.Slider {
		opts := slider.Opt{
			Min:       &low,
			Max:       &high,
			Precision: new(2),
			Default:   new(float64(*field)),
			OnChange: func(v float64) {
				*field = float32(v)

				light.Invalidate()
			},
		}

		return slider.New(label, float64(*field), opts)
	}

	return column.New(
		column.Opt{},
		panel.New("Shape",
			panel.Opt{},
			control("Size", &light.Size, .5, 1.25),
			control("Height", &light.Height, .5, 1.8),
		),
		panel.New("Light",
			panel.Opt{},
			control("Glow", &light.Glow, 0, 2),
			control("Hue", &light.Hue, 0, 360),
		),
	)
}

// #endregion lamp-controls

func alternate() {
	// #region custom-widget-alternate
	root := row.New(row.Opt{})

	first := lamp.New()
	second := lamp.New()

	first.On = true
	root.Add(first)
	root.Add(second)
	// #endregion custom-widget-alternate
	example.ShowFilled("custom-widget alternate", 420, 280, root)
}
