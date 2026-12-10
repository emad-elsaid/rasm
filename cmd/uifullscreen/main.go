// Screen demo: a two-area Blender screen with headers and a resizable
// sidebar, through the declarative ui facade. -dump writes a PNG.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"strings"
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
	kit.SetAnimations(false)

	viewMenu := ui.MenuButton("View", []ui.MenuItem{
		{Text: "Frame All", Icon: "VIEW3D", Shortcut: "Home", OnClick: func() { fmt.Println("frame all") }},
		{Text: "Camera", Icon: "CAMERA_DATA", OnClick: func() { fmt.Println("camera view") }},
	}, ui.MenuButtonOpts{})
	propsMenu := ui.MenuButton("Properties", []ui.MenuItem{
		{Text: "Add", Icon: "ADD", OnClick: func() { fmt.Println("add property") }},
	}, ui.MenuButtonOpts{})

	viewHeader := []*kit.Node{viewMenu, ui.Spacer(ui.Opts{}),
		ui.Label("3D Viewport", ui.LabelOpts{})}
	scene := ui.Panel("Scene", ui.PanelOpts{},
		ui.Label("A two-area screen with regions", ui.LabelOpts{}),
		ui.NumberSlider("Size", 0.5, ui.NumberOpts{}),
		ui.Checkbox("Grid", true, ui.CheckOpts{}),
		ui.Button("Render", ui.ButtonOpts{Icon: "RENDER_STILL", OnClick: func() { fmt.Println("render") }}),
	)
	viewBody := ui.Column(ui.StackOpts{}, scene)
	sidebar := ui.Sidebar([]*kit.Node{
		ui.Panel("Object", ui.PanelOpts{Category: "Object"},
			ui.Label("Cube", ui.LabelOpts{}),
			ui.NumberField("X", 0, ui.NumberOpts{}),
		),
		ui.Panel("Tool", ui.PanelOpts{Category: "Tool", Pinned: true},
			ui.Label("Move", ui.LabelOpts{}),
		),
	}, ui.SidebarOpts{})
	viewport := ui.Area("3D Viewport", viewBody, ui.AreaOpts{
		Opts:   ui.Opts{Fill: true},
		Header: viewHeader,
	}, ui.RegionSpec{Node: sidebar, RegionOpts: ui.RegionOpts{
		Region: ui.RegionSidebar,
		Size:   ui.Ptr(250),
		Hotkey: "n",
		OnResize: func(size int, hidden bool) {
			fmt.Printf("sidebar resize %d hidden=%v\n", size, hidden)
		},
	}})

	propsHeader := []*kit.Node{propsMenu, ui.Spacer(ui.Opts{}),
		ui.Label("Properties", ui.LabelOpts{})}
	propsBody := ui.Column(ui.StackOpts{},
		ui.Panel("Transform", ui.PanelOpts{},
			ui.VectorField("Location", []float64{0, 0, 0}, ui.VectorOpts{}),
			ui.VectorField("Rotation", []float64{0, 0, 0}, ui.VectorOpts{}),
		),
		ui.Panel("Material", ui.PanelOpts{},
			ui.ColorSwatch("Base Color", ui.Color{0.8, 0.3, 0.2, 1}, ui.SwatchOpts{}),
			ui.NumberSlider("Roughness", 0.5, ui.NumberOpts{}),
		),
	)
	properties := ui.Area("Properties", propsBody, ui.AreaOpts{
		Opts:   ui.Opts{Fill: true},
		Header: propsHeader,
	})

	screen := ui.TwoAreaScreen(ui.ScreenOpts{
		Opts:   ui.Opts{Fill: true},
		Axis:   ui.AxisV,
		Factor: 0.62,
		OnArea: func(area *kit.Node, index, kind int) {
			editor := ""
			if area != nil {
				editor = ui.AreaEditor(area)
			}
			fmt.Printf("area event editor=%q index=%d kind=%d\n", editor, index, kind)
		},
		OnChange: func(layout string) { fmt.Printf("layout %d bytes\n", len(layout)) },
	}, viewport, properties)

	app := ui.NewApp("BUI Go full screen", [2]int{1000, 700}, ui.AppOpts{}, screen)
	defer app.Close()
	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := app.Open()
	if err != nil {
		log.Fatal(err)
	}
	win.RenderNow()

	areas := ui.ScreenAreas(screen)
	region := ui.AreaRegionOf(areas[0], ui.RegionSidebar)
	checks := []struct {
		name string
		ok   bool
	}{
		{"screen type", screen.Type() == "screen"},
		{"two areas", len(areas) == 2},
		{"layout text", strings.Contains(ui.ScreenLayout(screen), "\"areas\"")},
		{"first editor", ui.AreaEditor(areas[0]) == "3D Viewport"},
		{"second editor", ui.AreaEditor(areas[1]) == "Properties"},
		{"area by editor", ui.AreaByEditor(screen, "Properties") == areas[1]},
		{"sizes", areas[0].W > 0 && areas[0].H > 0 && areas[1].W > 0 && areas[1].H > 0},
		{"header", ui.AreaRegionOf(areas[0], ui.RegionHeader) != nil},
		{"window", ui.AreaRegionOf(areas[0], ui.RegionWindow) != nil},
		{"sidebar", region != nil && ui.RegionName(region) == ui.RegionSidebar},
		{"sidebar size", region != nil && ui.RegionSize(region) == 250},
		{"sidebar hotkey", region != nil && ui.RegionHotkey(region) == "n"},
	}
	failed := 0
	for _, c := range checks {
		fmt.Printf("check %-18s %v\n", c.name, c.ok)
		if !c.ok {
			failed++
		}
	}
	fmt.Printf("screen=%d,%d,%d,%d areas=%d,%d,%d,%d / %d,%d,%d,%d\n",
		screen.X, screen.Y, screen.W, screen.H,
		areas[0].X, areas[0].Y, areas[0].W, areas[0].H,
		areas[1].X, areas[1].Y, areas[1].W, areas[1].H)
	if region != nil {
		fmt.Printf("sidebar=%d,%d,%d,%d\n", region.X, region.Y, region.W, region.H)
	}
	fmt.Printf("raster=%dx%d checks=%d failed=%d\n",
		win.Raster().Width(), win.Raster().Height(), len(checks), failed)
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
