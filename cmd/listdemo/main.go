// List demo: a tree, a list and a grid view in a live X11 window, one
// row selected, one hovered and a grid tile with a preview color. Writes
// the rendered raster to -dump and checks selected, hover, triangle, grid
// and text pixels.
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

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
)

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	kit.SetAnimations(false)
	if err := kit.SetTheme("dark"); err != nil {
		log.Fatal(err)
	}

	root := kit.NewColumn().BaseWidget()
	root.Padding = 12
	ctx := kit.NewContext(root)
	ctx.ContextMenuOpener = menus.OpenMenu
	root.Add(demoutil.Label("Data views: tree, list, grid view"))

	views := kit.NewRow().BaseWidget()
	tree := lists.NewTree().BaseWidget()
	tree.Weight = 1
	list := lists.NewList().BaseWidget()
	list.Weight = 1
	views.Add(tree)
	views.Add(list)
	root.Add(views)
	root.Add(demoutil.Label("Grid view: preview tiles (one selected, one colored)"))

	scene := lists.NewTreeItem("Scene", kit.IconsLookup("SCENE_DATA"))
	camera := lists.NewTreeItem("Camera", kit.IconsLookup("CAMERA_DATA"))
	cube := lists.NewTreeItem("Cube", kit.IconsLookup("MESH_CUBE"))
	mesh := lists.NewTreeItem("Mesh", kit.IconsLookup("MESH_DATA"))
	material := lists.NewTreeItem("Material", kit.IconsLookup("MATERIAL"))
	light := lists.NewTreeItem("Light", kit.IconsLookup("LIGHT"))
	scene.Add(camera)
	scene.Add(cube)
	cube.Add(mesh)
	cube.Add(material)
	scene.Add(light)
	cube.SetValues([]string{"Mesh"})
	mesh.SetValues([]string{"Mesh"})
	material.SetValues([]string{"Material"})
	camera.SetValues([]string{"Object"})
	light.SetValues([]string{"Object"})
	cube.Set("toggle0", 1)
	lists.TreeSetRoots(tree, []*lists.TreeItem{scene})
	lists.TreeSelect(tree, cube)
	tree.SetHeaders([]string{"Name", "Kind"})
	tree.SetIconNames([]string{"HIDE_OFF", "HIDE_ON"})

	list.Items.V = []string{"Panel", "Menu", "Text Field", "Slider", "Checkbox",
		"Dropdown", "Swatch", "Curve"}
	list.SetHeaders([]string{"Widget", "Kind"})
	list.SetIconNames([]string{"MESH_CUBE", "COLLAPSEMENU", "TEXT",
		"DRIVER", "CHECKMARK", "DOWNARROW_HLT", "COLOR", "CURVE_DATA"})
	list.Value = 2

	grid := lists.NewGridview().BaseWidget()
	grid.Items.V = []string{"Cube", "Sphere", "Cone", "Torus", "Plane",
		"Circle", "Cylinder", "Icosphere"}
	grid.SetIconNames([]string{"MESH_CUBE", "MESH_UVSPHERE", "MESH_CONE",
		"MESH_TORUS", "MESH_PLANE", "MESH_CIRCLE", "MESH_CYLINDER", "MESH_ICOSPHERE"})
	grid.Value = 3
	colors := make([][4]float32, len(grid.Items.V))
	colors[0] = [4]float32{0.85, 0.25, 0.20, 1}
	colors[1] = [4]float32{0.25, 0.65, 0.35, 1}
	lists.GridviewSetColors(grid, colors)
	root.Add(grid)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	const W, H = 760, 560
	win, err := host.NewWindow("BUI Go lists demo", ctx, W, H)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.Show()
	win.RenderNow()

	// hover the fifth list row, then draw again
	top := viewTop()
	hoverRow := 4
	hoverX := list.X + 120
	hoverY := list.Y + top + hoverRow*20 + 10
	ctx.Motion(hoverX, hoverY, 0)
	win.RenderNow()

	r := win.Raster()
	theme := kit.ActiveTheme()
	ok := true

	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	fmt.Printf("tree=%d,%d,%d,%d list=%d,%d,%d,%d grid=%d,%d,%d,%d\n",
		tree.X, tree.Y, tree.W, tree.H, list.X, list.Y, list.W, list.H,
		grid.X, grid.Y, grid.W, grid.H)
	fmt.Printf("tree rows=%d hot=%d list rows=%d value=%d hot=%d grid cols=%d value=%d\n",
		lists.TreeRowCount(tree), tree.Hot, len(list.Items.V), int(list.Value),
		list.Hot, gridCols(grid), int(grid.Value))

	// 1. the selected list row (index 2) fills with the selection color
	selY := list.Y + top + 2*20 + 10
	selX := list.X + list.W - 40
	selPx := demoutil.Px(r, selX, selY)
	selPass := demoutil.Near(selPx, theme.ListItem.InnerSel, 1)
	ok = ok && selPass
	fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"list selected", selX, selY, selPx&0xFFFFFF,
		theme.ListItem.InnerSel[0], theme.ListItem.InnerSel[1], theme.ListItem.InnerSel[2], selPass)

	// 2. the hovered list row (4) differs from the plain row below it
	hotPx := demoutil.Px(r, selX, list.Y+top+4*20+10)
	coldPx := demoutil.Px(r, selX, list.Y+top+5*20+10)
	hotPass := hotPx != coldPx
	ok = ok && hotPass
	fmt.Printf("check %-18s hot=#%06x cold=#%06x pass=%v\n",
		"list hover", hotPx&0xFFFFFF, coldPx&0xFFFFFF, hotPass)

	// 3. the tree's disclosure triangle on the selected Cube row and none
	// on the leaf Camera row
	ind := int(0.7*float32(kit.Unit()) + 0.5)
	triX := tree.X + 3 + ind + ind/2
	triY := tree.Y + top + 2*20 + 10
	leafX := triX
	leafY := tree.Y + top + 1*20 + 10
	triPx := demoutil.Px(r, triX, triY)
	leafPx := demoutil.Px(r, leafX, leafY)
	triPass := (triPx&0xFF) > 120 && (leafPx&0xFF) < 80
	ok = ok && triPass
	fmt.Printf("check %-18s tri=#%06x leaf=#%06x pass=%v\n",
		"tree triangle", triPx&0xFFFFFF, leafPx&0xFFFFFF, triPass)

	// 4. the selected grid tile's top band fills with the selection color
	tile := gridTile(grid, 3)
	gx, gy := tile.Xmin+tile.W()/2, tile.Ymin+3
	gridPx := demoutil.Px(r, gx, gy)
	gridPass := demoutil.Near(gridPx, theme.ListItem.InnerSel, 1)
	ok = ok && gridPass
	fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"grid selected", gx, gy, gridPx&0xFFFFFF,
		theme.ListItem.InnerSel[0], theme.ListItem.InnerSel[1], theme.ListItem.InnerSel[2], gridPass)

	// 5. the first grid tile keeps its preview color
	red := gridTile(grid, 0)
	redPx := demoutil.Px(r, red.Xmin+red.W()/2, red.Ymin+30)
	redPass := demoutil.Near(redPx, [4]uint8{217, 64, 51}, 2)
	ok = ok && redPass
	fmt.Printf("check %-18s got=#%06x want=#d94033 pass=%v\n",
		"grid preview", redPx&0xFFFFFF, redPass)

	// 6. the selected tree row draws white label ink
	bright := 0
	for y := triY - 6; y < triY+6; y++ {
		for x := tree.X + 3 + 2*ind; x < tree.X+tree.W-20; x++ {
			pr, pg, pb := demoutil.RGB(demoutil.Px(r, x, y))
			if pr > 200 && pg > 200 && pb > 200 {
				bright++
			}
		}
	}
	textPass := bright > 10
	ok = ok && textPass
	fmt.Printf("check %-18s bright=%d pass=%v\n", "tree text ink", bright, textPass)

	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, r.Image()); err != nil {
			_ = f.Close()
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", *dump)
	}
	if !ok {
		os.Exit(2)
	}
	if *timeout > 0 {
		fmt.Println("window open: capture with 'import -window', timeout", *timeout)
		win.RunFor(*timeout)
	}
}

// viewTop is rv_top: the pad plus column headers.
func viewTop() int {
	p := int(0.15*float32(kit.Unit()) + 0.5)
	return p + kit.Unit()
}

func gridCols(n *kit.Node) int {
	p := kit.Pad()
	cols := (n.W - p) / (4*kit.Unit() + p)
	if cols < 1 {
		cols = 1
	}
	return cols
}

// gridTile is the grid view's tile rect for an item.
func gridTile(n *kit.Node, i int) kit.Rect {
	tile, p, cols := 4*kit.Unit(), kit.Pad(), gridCols(n)
	gap := float32(n.W-cols*tile) / float32(cols+1)
	row, col := i/cols, i%cols
	return kit.R(
		int(float32(n.X)+gap+float32(col)*(float32(tile)+gap)+0.5),
		n.Y+p+(row-n.Scroll)*(tile+p), tile, tile)
}
