// SPDX-License-Identifier: GPL-3.0-or-later

// Command material connects a noise texture and color ramp to a marble preview.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/docs/examples/material/material"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/slider"
)

func main() {
	editor := newEditor()
	a := app.New()
	window := a.NewWindowWith("Material", [2]int{620, 484}, app.Opts{Padding: new(0)}, editor)
	window.Ctx.SetTheme("dark")

	window.Ctx.Theme.NodeBack = [4]uint8{16, 17, 19, 255}
	window.Ctx.Theme.NodeGrid = [4]uint8{50, 51, 56, 255}
	window.Ctx.Theme.NodeBody = [4]uint8{48, 49, 54, 255}
	window.Root.SetItem(editor, flex.Item{Grow: 1})
	example.Run(window)
}

func noiseNode() *graphnode.GraphNode {
	t := material.Texture{Scale: 5, Detail: 3, Roughness: .5}
	factor := nodeeditor.Output[func(float64, float64) float64]("Factor")

	factor.Type = "float"
	factor.Set(t.Marble)

	control := func(label string, value *float64, high float64, digits int) *slider.Slider {
		return slider.New(label, *value, slider.Opt{
			Min: new(0.0), Max: &high, Precision: &digits,
			OnChange: func(v float64) {
				*value = v

				factor.Set(t.Marble)
			},
		})
	}

	return graphnode.New("Noise Texture", graphnode.Opt{
		Width: 204, Color: &rasm.Color{.4, .32, .55, 1},
		Outputs: []graphnode.Socket{factor.Socket},
		Body: column.New(column.Opt{}, control("Scale", &t.Scale, 12, 2),
			control("Detail", &t.Detail, 8, 0),
			control("Roughness", &t.Roughness, 1, 2)),
	})
}

func rampNode() *graphnode.GraphNode {
	color := nodeeditor.Output[*material.Palette]("Color")

	color.Type = "color"

	var ramp *colorramp.ColorRamp

	publish := func([]colorramp.ColorStop) {
		var colors material.Palette

		for i := range colors {
			colors[i] = colorramp.Evaluate(ramp, float64(i)/511)
		}

		color.Set(&colors)
	}

	ramp = colorramp.New([]colorramp.ColorStop{
		{Pos: 0, Color: rasm.Color{.13, .075, .2, 1}},
		{Pos: .265, Color: rasm.Color{.34, .16, .37, 1}},
		{Pos: .53, Color: rasm.Color{.91, .275, .13, 1}},
		{Pos: .765, Color: rasm.Color{1, .56, .22, 1}},
		{Pos: 1, Color: rasm.Color{1, .9, .68, 1}},
	}, colorramp.Opt{OnChange: publish})
	publish(nil)

	return graphnode.New("Color Ramp", graphnode.Opt{
		Width: 224, Location: [2]float64{14, 200}, Color: &rasm.Color{.65, .33, .17, 1},
		Outputs: []graphnode.Socket{color.Socket}, Body: ramp,
	})
}

func previewNode() *graphnode.GraphNode {
	m := material.New()
	color := nodeeditor.Input("Base Color", m.SetPalette)

	color.Type = "color"

	factor := nodeeditor.Input("Factor", m.SetFactor)

	factor.Type = "float"

	return graphnode.New("Material Preview", graphnode.Opt{
		Width: 218, Location: [2]float64{306, 42}, Color: &rasm.Color{.21, .42, .36, 1},
		Inputs: []graphnode.Socket{factor, color},
		Body:   m,
	})
}

func newEditor() *nodeeditor.NodeEditor {
	noise, ramp, preview := noiseNode(), rampNode(), previewNode()
	editor := nodeeditor.New(nodeeditor.Opt{
		Events: true,
		Links:  []nodeeditor.NodeLink{{From: noise, To: preview}, {From: ramp, To: preview, In: 1}},
	}, noise, ramp, preview)
	compact := false

	rasm.On(editor, rasm.Handlers{Configure: func(_ rasm.Widget, w, h int) {
		narrow := h > w
		if narrow != compact {
			compact = narrow
			if compact {
				ramp.SetPos(0, 165)
				preview.SetPos(24, 340)
			} else {
				ramp.SetPos(14, 200)
				preview.SetPos(306, 42)
			}
		}

		editor.ViewAll()
	}})

	return editor
}
