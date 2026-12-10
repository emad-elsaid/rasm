// UI full demo: the declarative facade hosting every data view, the
// node editor, popovers, color fields and menus in a live X11 window.
// -dump writes one rendered frame as a PNG.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/ui"
)

func dumpPNG(win kit.HostWindow, path string) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, win.Raster().Image()); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %s (%dx%d)\n", path, win.Raster().Width(), win.Raster().Height())
}

func main() {
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	home, _ := os.UserHomeDir()
	kit.SetAnimations(false)

	list := ui.ListView([]string{"Cube", "Camera", "Light", "Mesh", "Empty", "Armature"},
		0, ui.ListViewOpts{
			Rows:  6,
			Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA", "ARMATURE_DATA"},
			OnChange: func(i int) {
				fmt.Printf("list select %d\n", i)
			},
			OnRename: func(i int, name string) {
				fmt.Printf("list rename %d -> %q\n", i, name)
			},
		})

	tree := ui.TreeView([]*ui.TreeItem{
		ui.NewTreeItem("Scene", ui.TreeItemOpts{Icon: "SCENE_DATA", Data: "scene"},
			ui.NewTreeItem("Cube", ui.TreeItemOpts{Icon: "MESH_CUBE", Toggles: map[string]bool{"hide": true}}),
			ui.NewTreeItem("Camera", ui.TreeItemOpts{Icon: "CAMERA_DATA"}),
			ui.NewTreeItem("Collection", ui.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
				ui.NewTreeItem("Light", ui.TreeItemOpts{Icon: "LIGHT"})),
		),
	}, ui.TreeViewOpts{
		Rows:    6,
		Columns: []string{"hide", "render"},
		OnChange: func(it *ui.TreeItem) {
			fmt.Printf("tree select %q\n", it.Label())
		},
		OnToggle: func(it *ui.TreeItem, column string, value bool) {
			fmt.Printf("tree toggle %q %s=%v\n", it.Label(), column, value)
		},
	})

	grid := ui.GridView([]ui.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &ui.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &ui.Color{0.2, 0.9, 0.2, 1}},
		{Label: "Blue", Color: &ui.Color{0.2, 0.3, 0.9, 1}},
	}, 0, ui.GridViewOpts{
		Tile: 3,
		Rows: 2,
		OnActivate: func(i int) {
			fmt.Printf("grid activate %d\n", i)
		},
	})

	in := 0.5
	value := ui.GraphNode("Value", ui.GraphNodeOpts{
		Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-220, 40},
		Kind:     "input",
	})
	math := ui.GraphNode("Math", ui.GraphNodeOpts{
		Inputs: []ui.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Controls: []ui.Control{
			{Kind: "button", Label: "Run"},
			{Kind: "dropdown", Label: "Mode", Options: []string{"Add", "Multiply"}, Index: 0},
		},
		OnChange: func(node *kit.Node, what string, value any) {
			fmt.Printf("node %q %s %v\n", node.Label, what, value)
		},
	})
	out := ui.GraphNode("Output", ui.GraphNodeOpts{
		Inputs:   []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{220, 40},
		Kind:     "output",
	})
	editor := ui.NodeEditor([]*kit.Node{value, math, out}, ui.NodeEditorOpts{
		Height: ui.Ptr(10.0),
		Links: []ui.NodeLink{
			{From: value, Out: 0, To: math, In: 0},
			{From: math, Out: 0, To: out, In: 0},
		},
		OnLinks: func(links []ui.NodeLink) {
			fmt.Printf("links %d\n", len(links))
		},
	})

	browser := ui.FileBrowser(home, ui.FileBrowserOpts{
		Mode:    kit.FBModeOpen,
		Filters: []string{"Images\t*.png *.jpg *.jpeg", "All Files\t*"},
		OnChange: func(dir string) {
			fmt.Printf("browse %s\n", dir)
		},
		OnSubmit: func(paths []string) {
			fmt.Printf("submit %v\n", paths)
		},
	})

	picker := ui.ColorPicker("Color", ui.Color{0.2, 0.5, 0.9, 1}, ui.ColorPickerOpts{})
	pop := ui.Popover("Settings", ui.PopoverOpts{Icon: "PREFERENCES"},
		ui.Checkbox("Wireframe", true, ui.CheckOpts{}),
		ui.NumberSlider("Size", 0.5, ui.NumberOpts{}),
		ui.Label("popover body", ui.LabelOpts{}))
	count := ui.Int("Count", 5, ui.NumberOpts{})
	evaluated, evalOK := ui.EvalNumber("2*pi")

	fileMenu := ui.MenuButton("File", []ui.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", Description: "New file",
			OnClick: func() { fmt.Println("menu new") }},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O",
			OnClick: func() { fmt.Println("menu open") }},
		ui.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() { fmt.Println("menu quit") }},
	}, ui.MenuButtonOpts{})
	bar := ui.MenuBar(ui.MenuBarOpts{Right: []*kit.Node{
		ui.Button("Menu", ui.ButtonOpts{Flat: true, OnClick: func() {
			ui.MenuShow(winCtx, nil, []ui.MenuItem{
				{Text: "Popup One"},
				{Text: "Popup Two"},
			}, ui.MenuOpts{Title: "From code", At: &[2]int{900, 40}, OnPick: func(text string) {
				fmt.Printf("picked %q\n", text)
			}})
		}}),
		ui.Label(fmt.Sprintf("2*pi = %.3f", evaluated), ui.LabelOpts{}),
	}}, fileMenu)

	left := ui.Column(ui.StackOpts{},
		ui.Panel("UI List", ui.PanelOpts{}, list),
		ui.Panel("Outliner", ui.PanelOpts{}, tree),
	)
	middle := ui.Column(ui.StackOpts{},
		ui.Panel("Node Editor", ui.PanelOpts{}, editor),
		ui.Panel("Preview Tiles", ui.PanelOpts{}, grid),
	)
	right := ui.Column(ui.StackOpts{Fill: true},
		ui.Panel("File Browser", ui.PanelOpts{}, browser),
	)
	footer := ui.Row(ui.StackOpts{},
		ui.Button("Run", ui.ButtonOpts{Icon: "PLAY", OnClick: func() { fmt.Println("run") }}),
		pop, picker, count,
	)

	root := ui.Column(ui.StackOpts{},
		bar,
		ui.Row(ui.StackOpts{Fill: true}, left, middle, right),
		footer,
	)
	app := ui.NewApp("BUI Go ui full", [2]int{1100, 760}, ui.AppOpts{Header: nil}, root)
	winCtx = app.Ctx
	defer app.Close()

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := app.Open()
	if err != nil {
		log.Fatal(err)
	}
	win.RenderNow()

	if !evalOK {
		log.Fatal("eval_number failed")
	}
	checks := []struct {
		name string
		ok   bool
	}{
		{"list laid out", list.W > 0 && list.H > 0},
		{"tree laid out", tree.W > 0 && tree.H > 0},
		{"grid laid out", grid.W > 0 && grid.H > 0},
		{"editor laid out", editor.W > 0 && editor.H > 0},
		{"browser laid out", browser.W > 0 && browser.H > 0},
		{"popover laid out", pop.W > 0 && pop.H > 0},
		{"picker laid out", picker.W > 0 && picker.H > 0},
		{"count is integer", count.Flags&kit.NFInteger != 0},
		{"tree rows", ui.TreeRowCount(tree) > 0},
		{"node links", len(ui.NodeEditorLinks(editor)) == 2},
		{"file browser dir", ui.FileBrowserDirectory(browser) != ""},
	}
	failed := 0
	for _, c := range checks {
		fmt.Printf("check %-22s %v\n", c.name, c.ok)
		if !c.ok {
			failed++
		}
	}
	th := kit.ActiveTheme()
	pixels := win.Raster().Pixels()
	width := win.Raster().Width()
	at := func(x, y int) uint32 { return pixels[y*width+x] }
	near := func(px uint32, want [4]uint8) bool {
		r, g, b := int(px>>16&0xff), int(px>>8&0xff), int(px&0xff)
		d := func(a, b int) int {
			if a < b {
				return b - a
			}
			return a - b
		}
		return d(r, int(want[0])) <= 2 && d(g, int(want[1])) <= 2 && d(b, int(want[2])) <= 2
	}
	pixelChecks := []struct {
		name string
		x, y int
		want [4]uint8
	}{
		{"region background", 3, win.Raster().Height() - 3, th.RegionBg},
		{"list selection", list.X + list.W/2, list.Y + kit.Pad() + kit.Unit()/2, th.ListItem.InnerSel},
	}
	pixelsRun := 0
	for _, c := range pixelChecks {
		ok := near(at(c.x, c.y), c.want)
		fmt.Printf("pixel %-22s at %d,%d %v\n", c.name, c.x, c.y, ok)
		pixelsRun++
		if !ok {
			failed++
		}
	}
	if c := ui.GridTileRect(grid, 1); c.W() > 0 {
		want := [4]uint8{b8(0.9), b8(0.2), b8(0.2), 255}
		x, y := c.Xmin+c.W()/2, c.Ymin+c.H()/2
		ok := near(at(x, y), want)
		fmt.Printf("pixel %-22s at %d,%d %v\n", "grid red tile", x, y, ok)
		pixelsRun++
		if !ok {
			failed++
		}
	}
	lw := int(kit.NewRenderer().TextWidth("Color", false)) + 2*kit.Pad()
	swX := picker.X + lw + (picker.W-lw)/4
	want := [4]uint8{b8(0.2), b8(0.5), b8(0.9), 255}
	ok := near(at(swX, picker.Y+picker.H/2), want)
	fmt.Printf("pixel %-22s at %d,%d %v\n", "picker swatch", swX, picker.Y+picker.H/2, ok)
	pixelsRun++
	if !ok {
		failed++
	}
	fmt.Printf("layout list=%v tree=%v grid=%v editor=%v browser=%v pop=%v picker=%v count=%v\n",
		rect(list), rect(tree), rect(grid), rect(editor), rect(browser), rect(pop), rect(picker), rect(count))
	fmt.Printf("raster=%dx%d structural=%d pixel=%d failed=%d popups=%d\n",
		win.Raster().Width(), win.Raster().Height(), len(checks), pixelsRun, failed, app.Ctx.PopupCount())

	if *dump != "" {
		dumpPNG(win, *dump)
	}
	if failed > 0 {
		log.Fatalf("%d checks failed", failed)
	}

	if *timeout > 0 {
		app.RunFor(*timeout)
	} else {
		app.Run()
	}
	fmt.Printf("closed frames=%d\n", win.Frames())
}

var winCtx *kit.Context

func b8(v float64) uint8 { return uint8(v*255 + 0.5) }

func rect(n *kit.Node) string {
	return fmt.Sprintf("%d,%d,%d,%d", n.X, n.Y, n.W, n.H)
}
