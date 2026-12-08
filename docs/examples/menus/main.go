package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region menus
	file := ui.MenuButton("File", []ui.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O", OnClick: func() {}},
		ui.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() {}},
	}, ui.MenuButtonOpts{})

	bar := ui.MenuBar(ui.MenuBarOpts{
		Right: []*kit.Node{
			ui.Label("ready", ui.LabelOpts{}),
		},
	}, file)

	settings := ui.Popover("Settings", ui.PopoverOpts{Icon: "PREFERENCES"},
		ui.Checkbox("Wireframe", true, ui.CheckOpts{}),
		ui.NumberSlider("Size", 0.5, ui.NumberOpts{}),
	)
	column := ui.Column(ui.StackOpts{}, bar, settings)
	// #endregion menus
	example.Show("menus", 620, 240, column)
}
