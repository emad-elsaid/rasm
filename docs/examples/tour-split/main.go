package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-split
	list := ui.Panel("List", ui.PanelOpts{},
		ui.ListView([]string{"Cube", "Camera", "Light"}, 0, ui.ListViewOpts{
			Rows:  4,
			Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT"},
		}),
	)
	properties := ui.Panel("Properties", ui.PanelOpts{},
		ui.Row(ui.StackOpts{},
			ui.Label("Name", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
			ui.TextField("", "Cube", ui.TextOpts{}),
		),
		ui.NumberSlider("Size", 0.5, ui.NumberOpts{}),
		ui.Checkbox("Visible", true, ui.CheckOpts{}),
	)
	split := ui.Split(list, properties, ui.Ptr(0.42), ui.StackOpts{})
	// #endregion tour-split
	example.Show("tour-split", 760, 320, split)
}
