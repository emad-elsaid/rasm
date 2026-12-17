// SPDX-License-Identifier: GPL-3.0-or-later

// Command material connects a noise texture and color ramp to a marble preview.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/templates"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

type material struct {
	kit.Base
	factor func(float64, float64) float64
	colors *palette
	sphere gpu.Pixmap
}

type texture struct {
	scale, detail, roughness float64
}

type palette [512]kit.Color

func main() {
	editor := newEditor()
	app := app.NewAppWith("Material", [2]int{620, 484}, app.AppOpts{Padding: new(0)}, editor)
	app.Ctx.SetTheme("dark")
	app.Ctx.Theme.NodeBack = [4]uint8{16, 17, 19, 255}
	app.Ctx.Theme.NodeGrid = [4]uint8{50, 51, 56, 255}
	app.Ctx.Theme.NodeBody = [4]uint8{48, 49, 54, 255}
	example.Run(app)
}

func noiseNode() *nodeedit.GraphNode {
	t := texture{scale: 5, detail: 3, roughness: .5}
	factor := nodeedit.Output[func(float64, float64) float64]("Factor")
	factor.Type = "float"
	factor.Set(t.marble)
	slider := func(label string, value *float64, high float64, digits int) *number.Slider {
		return number.NewNumberSlider(label, *value, number.NumberOpts{
			Min: new(0.0), Max: &high, Precision: &digits,
			OnChange: func(v float64) {
				*value = v
				factor.Set(t.marble)
			},
		})
	}

	return nodeedit.NewGraphNodeWith("Noise Texture", nodeedit.GraphNodeOpts{
		Width: 204, Color: &kit.Color{.4, .32, .55, 1},
		Outputs: []nodeedit.Socket{factor.Socket},
		Body: kit.NewColumn(slider("Scale", &t.scale, 12, 2),
			slider("Detail", &t.detail, 8, 0),
			slider("Roughness", &t.roughness, 1, 2)),
	})
}

func rampNode() *nodeedit.GraphNode {
	color := nodeedit.Output[*palette]("Color")
	color.Type = "color"
	var ramp *templates.ColorRamp
	publish := func([]templates.ColorStop) {
		var colors palette
		for i := range colors {
			colors[i] = templates.ColorRampEvaluate(ramp, float64(i)/511)
		}
		color.Set(&colors)
	}
	ramp = templates.NewColorRamp([]templates.ColorStop{
		{Pos: 0, Color: kit.Color{.13, .075, .2, 1}},
		{Pos: .265, Color: kit.Color{.34, .16, .37, 1}},
		{Pos: .53, Color: kit.Color{.91, .275, .13, 1}},
		{Pos: .765, Color: kit.Color{1, .56, .22, 1}},
		{Pos: 1, Color: kit.Color{1, .9, .68, 1}},
	}, templates.ColorRampOpts{OnChange: publish})
	publish(nil)

	return nodeedit.NewGraphNodeWith("Color Ramp", nodeedit.GraphNodeOpts{
		Width: 224, Location: [2]float64{14, 200}, Color: &kit.Color{.65, .33, .17, 1},
		Outputs: []nodeedit.Socket{color.Socket}, Body: ramp,
	})
}

func previewNode() *nodeedit.GraphNode {
	m := &material{}
	kit.InitBase(m)
	color := nodeedit.Input("Base Color", func(colors *palette) {
		m.colors = colors
		m.update()
	})
	color.Type = "color"
	factor := nodeedit.Input("Factor", func(f func(float64, float64) float64) {
		m.factor = f
		m.update()
	})
	factor.Type = "float"

	return nodeedit.NewGraphNodeWith("Material Preview", nodeedit.GraphNodeOpts{
		Width: 218, Location: [2]float64{306, 42}, Color: &kit.Color{.21, .42, .36, 1},
		Inputs: []nodeedit.Socket{color, factor},
		Body:   m,
	})
}

func newEditor() *nodeedit.NodeEditor {
	noise, ramp, preview := noiseNode(), rampNode(), previewNode()
	editor := nodeedit.NewNodeEditorWith([]*nodeedit.GraphNode{noise, ramp, preview}, nodeedit.NodeEditorOpts{
		Fill: true, Events: true,
		Links: []nodeedit.NodeLink{{From: ramp, To: preview}, {From: noise, To: preview, In: 1}},
	})
	compact := false
	kit.On(editor, kit.Handlers{Configure: func(_ kit.Widget, w, h int) {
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

func (*material) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "material"}
}

func (*material) Measure(rd *kit.Renderer) (int, int) {
	return 9 * rd.Unit(), 9 * rd.Unit()
}

func (m *material) Draw(rd *kit.Renderer) {
	x, y, w, h := float32(m.X), float32(m.Y), float32(m.W), float32(m.H)
	rd.RoundBox(x, y, w, h, 7*rd.Scale(), kit.CnrAll, kit.Color{.105, .11, .12, 1})
	d := min(w, h) * .93
	rd.R.DrawImage(x+(w-d)/2, y+(h-d)/2, d, d, &m.sphere, nil, 1, 0)
}
