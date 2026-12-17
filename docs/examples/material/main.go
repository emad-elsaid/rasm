// SPDX-License-Identifier: GPL-3.0-or-later

// Command material connects a noise texture and color ramp to a marble preview.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/editors"
	"github.com/emad-elsaid/bui-go/ui/nodes"
	"github.com/emad-elsaid/bui-go/ui/widgets"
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

type palette [512]ui.Color

func main() {
	editor := newEditor()
	app := ui.NewAppWith("Material", [2]int{620, 484}, ui.AppOpts{Padding: new(0)}, editor)
	app.Ctx.SetTheme("dark")
	app.Ctx.Theme.NodeBack = [4]uint8{16, 17, 19, 255}
	app.Ctx.Theme.NodeGrid = [4]uint8{50, 51, 56, 255}
	app.Ctx.Theme.NodeBody = [4]uint8{48, 49, 54, 255}
	example.Run(app)
}

func noiseNode() *kit.Node {
	t := texture{scale: 5, detail: 3, roughness: .5}
	factor := nodes.Output[func(float64, float64) float64]("Factor")
	factor.Type = "float"
	factor.Set(t.marble)
	slider := func(label string, value *float64, high float64, digits int) *kit.Node {
		return widgets.NumberSlider(label, *value, widgets.NumberOpts{
			Min: new(0.0), Max: &high, Precision: &digits,
			OnChange: func(v float64) {
				*value = v
				factor.Set(t.marble)
			},
		})
	}

	return nodes.GraphNode("Noise Texture", nodes.GraphNodeOpts{
		Width: 204, Color: &ui.Color{.4, .32, .55, 1},
		Outputs: []nodes.Socket{factor.Socket},
		Body: ui.Column(slider("Scale", &t.scale, 12, 2),
			slider("Detail", &t.detail, 8, 0),
			slider("Roughness", &t.roughness, 1, 2)),
	})
}

func rampNode() *kit.Node {
	color := nodes.Output[*palette]("Color")
	color.Type = "color"
	var ramp *kit.Node
	publish := func([]editors.ColorStop) {
		var colors palette
		for i := range colors {
			colors[i] = editors.ColorRampEvaluate(ramp, float64(i)/511)
		}
		color.Set(&colors)
	}
	ramp = editors.ColorRamp([]editors.ColorStop{
		{Pos: 0, Color: ui.Color{.13, .075, .2, 1}},
		{Pos: .265, Color: ui.Color{.34, .16, .37, 1}},
		{Pos: .53, Color: ui.Color{.91, .275, .13, 1}},
		{Pos: .765, Color: ui.Color{1, .56, .22, 1}},
		{Pos: 1, Color: ui.Color{1, .9, .68, 1}},
	}, editors.ColorRampOpts{OnChange: publish})
	publish(nil)

	return nodes.GraphNode("Color Ramp", nodes.GraphNodeOpts{
		Width: 224, Location: [2]float64{14, 200}, Color: &ui.Color{.65, .33, .17, 1},
		Outputs: []nodes.Socket{color.Socket}, Body: ramp,
	})
}

func previewNode() *kit.Node {
	m := &material{}
	kit.InitBase(m)
	color := nodes.Input("Base Color", func(colors *palette) {
		m.colors = colors
		m.update()
	})
	color.Type = "color"
	factor := nodes.Input("Factor", func(f func(float64, float64) float64) {
		m.factor = f
		m.update()
	})
	factor.Type = "float"

	return nodes.GraphNode("Material Preview", nodes.GraphNodeOpts{
		Width: 218, Location: [2]float64{306, 42}, Color: &ui.Color{.21, .42, .36, 1},
		Inputs: []nodes.Socket{color, factor},
		Body:   m.BaseWidget(),
	})
}

func newEditor() *kit.Node {
	noise, ramp, preview := noiseNode(), rampNode(), previewNode()
	editor := nodes.NodeEditor([]*kit.Node{noise, ramp, preview}, nodes.NodeEditorOpts{
		Fill: true, Events: true,
		Links: []nodes.NodeLink{{From: ramp, To: preview}, {From: noise, To: preview, In: 1}},
	})
	compact := false
	ui.On(editor, ui.Handlers{Configure: func(n *kit.Node, w, h int) {
		narrow := h > w
		if narrow != compact {
			compact = narrow
			if compact {
				nodes.SetGraphNodeLocation(ramp, 0, 165)
				nodes.SetGraphNodeLocation(preview, 24, 340)
			} else {
				nodes.SetGraphNodeLocation(ramp, 14, 200)
				nodes.SetGraphNodeLocation(preview, 306, 42)
			}
		}
		nodes.NodeEditorViewAll(n)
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
	rd.RoundBox(x, y, w, h, 7*rd.Scale(), kit.CnrAll, ui.Color{.105, .11, .12, 1})
	d := min(w, h) * .93
	rd.R.DrawImage(x+(w-d)/2, y+(h-d)/2, d, d, &m.sphere, nil, 1, 0)
}
