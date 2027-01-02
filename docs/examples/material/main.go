// SPDX-License-Identifier: GPL-3.0-or-later

// Command material connects a noise texture and color ramp to a marble preview.
package main

import (
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/docs/examples/material/material"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	editor := newEditor()
	a := app.New()
	window := a.NewWindowWith("Material", [2]int{620, 484}, app.Opts{}, editor)
	window.Ctx.SetTheme("dark")

	window.Ctx.Theme.NodeBack = color.NRGBA{16, 17, 19, 255}
	window.Ctx.Theme.NodeGrid = color.NRGBA{50, 51, 56, 255}
	window.Ctx.Theme.NodeBody = color.NRGBA{48, 49, 54, 255}
	example.Run(window)
}

func noiseNode() *graphnode.GraphNode {
	t := material.Texture{Scale: 5, Detail: 3, Roughness: .5}
	factor := nodeeditor.Output[func(float64, float64) float64]("Factor")

	factor.Type = "float"
	factor.Set(t.Marble)

	control := func(label string, value *float64, high float64, digits int) *slider.Slider {
		return rasm.Init(&slider.Slider{
			Label:     text.Text{String: label},
			Value:     *value,
			Vmin:      0.0,
			HasMin:    true,
			Vmax:      high,
			HasMax:    true,
			Precision: digits,
			OnChange: func(v float64) {
				*value = v

				factor.Set(t.Marble)
			},
		})
	}

	return rasm.Init(&graphnode.GraphNode{
		Label:           text.Text{String: "Noise Texture"},
		InitialWidth:    204,
		BackgroundColor: color.NRGBA{102, 82, 140, 255},
		Outputs:         []graphnode.Socket{factor.Socket},
		Content: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				control("Scale", &t.Scale, 12, 2),
				control("Detail", &t.Detail, 8, 0),
				control("Roughness", &t.Roughness, 1, 2),
			},
		}),
	})
}

func rampNode() *graphnode.GraphNode {
	socket := nodeeditor.Output[*material.Palette]("Color")

	socket.Type = "color"

	var ramp *colorramp.ColorRamp

	publish := func([]colorramp.ColorStop) {
		var palette material.Palette

		for i := range palette {
			palette[i] = ramp.Evaluate(float64(i) / 511)
		}

		socket.Set(&palette)
	}

	ramp = rasm.Init(&colorramp.ColorRamp{
		Initial: []colorramp.ColorStop{
			{Pos: 0, Color: colors.Color{.13, .075, .2, 1}},
			{Pos: .265, Color: colors.Color{.34, .16, .37, 1}},
			{Pos: .53, Color: colors.Color{.91, .275, .13, 1}},
			{Pos: .765, Color: colors.Color{1, .56, .22, 1}},
			{Pos: 1, Color: colors.Color{1, .9, .68, 1}},
		},
		OnChange: publish,
	})
	publish(nil)

	return rasm.Init(&graphnode.GraphNode{
		Label:           text.Text{String: "Color Ramp"},
		InitialWidth:    224,
		Location:        [2]float64{14, 200},
		BackgroundColor: color.NRGBA{166, 84, 43, 255},
		Outputs:         []graphnode.Socket{socket.Socket},
		Content:         ramp,
	})
}

func previewNode() *graphnode.GraphNode {
	m := rasm.Init(&material.Material{})
	socket := nodeeditor.Input("Base Color", m.SetPalette)

	socket.Type = "color"

	factor := nodeeditor.Input("Factor", m.SetFactor)

	factor.Type = "float"

	return rasm.Init(&graphnode.GraphNode{
		Label:           text.Text{String: "Material Preview"},
		InitialWidth:    218,
		Location:        [2]float64{306, 42},
		BackgroundColor: color.NRGBA{54, 107, 92, 255},
		Inputs:          []graphnode.Socket{factor, socket},
		Content:         m,
	})
}

func newEditor() *nodeeditor.NodeEditor {
	noise, ramp, preview := noiseNode(), rampNode(), previewNode()
	editor := rasm.Init(&nodeeditor.NodeEditor{
		Events: true,
		Links:  []nodeeditor.NodeLink{{From: noise, To: preview}, {From: ramp, To: preview, In: 1}},
		Nodes:  []*graphnode.GraphNode{noise, ramp, preview},
	})
	compact := false

	rasm.On(editor, rasm.Handlers{Configure: func(_ rasm.Widget, w, h int) {
		narrow := h > w
		if narrow != compact {
			compact = narrow
			if compact {
				ramp.SetPos(0, 200)
				preview.SetPos(24, 400)
			} else {
				ramp.SetPos(14, 200)
				preview.SetPos(306, 42)
			}
		}

		editor.ViewAll()
	}})

	return editor
}
