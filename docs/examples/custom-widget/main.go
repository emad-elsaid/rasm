// SPDX-License-Identifier: GPL-3.0-or-later

// Command custom-widget pairs a custom lamp widget with an inspector.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region custom-widget
	lamp := NewLamp()
	lamp.On = true
	root := ui.Split(
		lamp.BaseWidget(),
		lampInspector(lamp),
		ui.SplitOpts{Factor: new(.64)},
	)
	root.SetFill(true)
	// #endregion custom-widget
	example.Show("custom-widget", 720, 420, root)
}

// #region lamp-controls
func lampInspector(lamp *Lamp) *kit.Node {
	slider := func(label string, field *float32, low, high float64) *kit.Node {
		opts := widgets.NumberOpts{
			Min:       &low,
			Max:       &high,
			Precision: new(2),
			Default:   new(float64(*field)),
			OnChange: func(v float64) {
				*field = float32(v)
				lamp.Invalidate()
			},
		}

		return widgets.NumberSlider(label, float64(*field), opts)
	}

	return ui.Column(
		ui.Panel("Shape",
			slider("Size", &lamp.Size, .5, 1.25),
			slider("Height", &lamp.Height, .5, 1.8),
		),
		ui.Panel("Light",
			slider("Glow", &lamp.Glow, 0, 2),
			slider("Hue", &lamp.Hue, 0, 360),
		),
	)
}

// #endregion lamp-controls

func alternate() {
	// #region custom-widget-alternate
	root := kit.NewRow()
	root.BaseWidget().SetFill(true)
	first := NewLamp()
	second := NewLamp()
	first.On = true
	root.Add(first)
	root.Add(second)
	// #endregion custom-widget-alternate
	example.Show("custom-widget alternate", 420, 280, root.BaseWidget())
}
