// SPDX-License-Identifier: GPL-3.0-or-later

// Command custom-widget pairs a custom lamp widget with an inspector.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/custom-widget/lamp"
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region custom-widget
	lamp := lamp.New()
	lamp.On = true
	root := split.New(
		lamp,
		lampInspector(lamp),
		split.Opt{Factor: new(.64)},
	)
	root.SetFill(true)
	// #endregion custom-widget
	example.Show("custom-widget", 720, 420, root)
}

// #region lamp-controls
func lampInspector(lamp *lamp.Lamp) *column.Column {
	control := func(label string, field *float32, low, high float64) *slider.Slider {
		opts := slider.Opt{
			Min:       &low,
			Max:       &high,
			Precision: new(2),
			Default:   new(float64(*field)),
			OnChange: func(v float64) {
				*field = float32(v)
				lamp.Invalidate()
			},
		}

		return slider.New(label, float64(*field), opts)
	}

	return column.New(
		column.Opt{},
		panel.New("Shape",
			panel.Opt{},
			control("Size", &lamp.Size, .5, 1.25),
			control("Height", &lamp.Height, .5, 1.8),
		),
		panel.New("Light",
			panel.Opt{},
			control("Glow", &lamp.Glow, 0, 2),
			control("Hue", &lamp.Hue, 0, 360),
		),
	)
}

// #endregion lamp-controls

func alternate() {
	// #region custom-widget-alternate
	root := row.New(row.Opt{})
	root.SetFill(true)
	first := lamp.New()
	second := lamp.New()
	first.On = true
	root.Add(first)
	root.Add(second)
	// #endregion custom-widget-alternate
	example.Show("custom-widget alternate", 420, 280, root)
}
