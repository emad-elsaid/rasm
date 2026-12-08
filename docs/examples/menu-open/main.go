package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region menu-open
	file := ui.MenuButton("File", []ui.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O", OnClick: func() {}},
		ui.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() {}},
	}, ui.MenuButtonOpts{})
	bar := ui.MenuBar(ui.MenuBarOpts{
		Right: []*kit.Node{ui.Label("ready", ui.LabelOpts{})},
	}, file)

	app := ui.NewApp("Menu", [2]int{620, 260}, ui.AppOpts{
		Padding: ui.Ptr(16),
		Spacing: ui.Ptr(10),
	}, bar)
	app.RenderRaster(620, 260, true)
	ui.MenuShow(app.Ctx, nil, []ui.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N"},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O"},
		ui.MenuSeparator(),
		{Text: "Quit", Icon: "X"},
	}, ui.MenuOpts{Title: "File", At: &[2]int{16, 42}})
	// #endregion menu-open
	example.Save(app, "menu-open", 620, 260)
}
