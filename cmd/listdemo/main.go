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
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/label"
	listw "github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/menu"
	roww "github.com/emad-elsaid/rasm/widgets/row"
	treew "github.com/emad-elsaid/rasm/widgets/tree"
)

const W, H = 760, 560

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	rasm.SetAnimations(false)

	ctx, tree, list, grid := buildViews()
	if !host.Supported() {
		log.Print("no X11 display (set DISPLAY)")

		return 1
	}

	win, err := host.NewWindow("Rasm lists demo", ctx, W, H)
	if err != nil {
		log.Print("cannot open an X11 window")

		return 1
	}
	defer win.Free()
	win.Show()
	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	// hover the fifth list row, then draw again
	top := viewTop()
	hoverRow := 4
	hoverX := list.X + 120
	hoverY := list.Y + top + hoverRow*20 + 10
	ctx.Motion(hoverX, hoverY, 0)
	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	r := win.Raster()
	printViews(win, tree, list, grid)
	listOK := checkList(r, list, top)
	triOK, triY, ind := checkChevron(r, tree, top)
	gridOK := checkGrid(r, grid)
	textOK := checkTreeText(r, tree, triY, ind)

	if dump != "" {
		if err := demoutil.DumpRaster(r, dump); err != nil {
			log.Print(err)

			return 1
		}
		fmt.Println("wrote", dump)
	}
	if !listOK || !triOK || !gridOK || !textOK {
		return 2
	}
	if timeout > 0 {
		fmt.Println("window open: capture with 'import -window', timeout", timeout)
		if err := win.RunFor(timeout); err != nil {
			log.Print(err)
		}
	}

	return 0
}

func printViews(win rasm.HostWindow, tree *treew.Tree, list *listw.List, grid *gridview.Gridview) {
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	fmt.Printf("tree=%d,%d,%d,%d list=%d,%d,%d,%d grid=%d,%d,%d,%d\n",
		tree.X, tree.Y, tree.W, tree.H, list.X, list.Y, list.W, list.H,
		grid.X, grid.Y, grid.W, grid.H)
	fmt.Printf("tree rows=%d hot=%d list rows=%d value=%d hot=%d grid cols=%d value=%d\n",
		treew.TreeRowCount(tree), tree.Hot, len(list.Items), int(list.Value),
		list.Hot, gridCols(grid), int(grid.Value))
}

func buildViews() (*rasm.Context, *treew.Tree, *listw.List, *gridview.Gridview) {
	root := column.New(column.Opt{})
	root.Padding = 12
	ctx := rasm.NewContext(root)
	menu.Bind(ctx)
	root.Add(label.New("Data views: tree, list, grid view", label.Opt{}))

	views := roww.New(roww.Opt{})
	tree := treew.New(nil, treew.Opt{})
	tree.Weight = 1
	list := listw.New(nil, 0, listw.Opt{})
	list.Weight = 1

	views.Add(tree)
	views.Add(list)
	root.Add(views)
	root.Add(label.New("Grid view: preview tiles (one selected, one colored)", label.Opt{}))
	populateTree(tree)

	list.Items = []string{
		"Panel", "Menu", "Text Field", "Slider", "Checkbox",
		"Dropdown", "Swatch", "Curve",
	}
	list.SetHeaders([]string{"Widget", "Kind"})
	list.SetIcons([]*icons.Icon{
		icons.MeshCube, icons.Collapsemenu, icons.Text,
		icons.Driver, icons.Checkmark, icons.DownArrowHlt, icons.Color, icons.CurveData,
	})
	list.Value = 2

	grid := gridview.New(nil, 0, gridview.Opt{})
	grid.Items = []string{
		"Cube", "Sphere", "Cone", "Torus", "Plane",
		"Circle", "Cylinder", "Icosphere",
	}
	grid.SetIcons([]*icons.Icon{
		icons.MeshCube, icons.MeshUvsphere, icons.MeshCone,
		icons.MeshTorus, icons.MeshPlane, icons.MeshCircle, icons.MeshCylinder, icons.MeshIcosphere,
	})
	grid.Value = 3

	colors := make([][4]float32, len(grid.Items))
	colors[0] = [4]float32{0.85, 0.25, 0.20, 1}
	colors[1] = [4]float32{0.25, 0.65, 0.35, 1}
	gridview.GridviewSetColors(grid, colors)
	root.Add(grid)

	return ctx, tree, list, grid
}

func populateTree(tree *treew.Tree) {
	scene := treew.Item("Scene", treew.TreeItemOpts{Icon: icons.SceneData})
	camera := treew.Item("Camera", treew.TreeItemOpts{Icon: icons.CameraData})
	cube := treew.Item("Cube", treew.TreeItemOpts{Icon: icons.MeshCube})
	mesh := treew.Item("Mesh", treew.TreeItemOpts{Icon: icons.MeshData})
	material := treew.Item("Material", treew.TreeItemOpts{Icon: icons.Material})
	light := treew.Item("Light", treew.TreeItemOpts{Icon: icons.Light})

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

	cube.SetToggle(0, true)
	treew.TreeSetRoots(tree, []*treew.TreeItem{scene})
	treew.TreeSelect(tree, cube)
	tree.SetHeaders([]string{"Name", "Kind"})
	tree.SetIcons([]*icons.Icon{icons.HideOff, icons.HideOn})
}

func checkList(r *gpu.Raster, list *listw.List, top int) bool {
	theme := rasm.ActiveTheme()
	// 1. the selected list row (index 2) fills with the selection color
	selY := list.Y + top + 2*20 + 10
	selX := list.X + list.W - 40
	selPx := demoutil.Px(r, selX, selY)
	selPass := demoutil.Near(selPx, theme.ListItem.InnerSel, 1)
	fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"list selected", selX, selY, selPx&0xFFFFFF,
		theme.ListItem.InnerSel[0], theme.ListItem.InnerSel[1], theme.ListItem.InnerSel[2], selPass)

	// 2. the hovered list row (4) differs from the plain row below it
	hotPx := demoutil.Px(r, selX, list.Y+top+4*20+10)
	coldPx := demoutil.Px(r, selX, list.Y+top+5*20+10)
	hotPass := hotPx != coldPx
	fmt.Printf("check %-18s hot=#%06x cold=#%06x pass=%v\n",
		"list hover", hotPx&0xFFFFFF, coldPx&0xFFFFFF, hotPass)

	return selPass && hotPass
}

func checkChevron(r *gpu.Raster, tree *treew.Tree, top int) (bool, int, int) {
	ind := tree.Indent()
	triX := tree.X + 3 + ind + ind/2
	triY := tree.Y + top + 2*20 + 10
	leafX := triX
	leafY := tree.Y + top + 1*20 + 10

	triPx := demoutil.Px(r, triX, triY+2)
	leafPx := demoutil.Px(r, leafX, leafY)
	ink := rasm.ActiveTheme().ListItem.TextSel
	triPass := demoutil.Near(triPx, ink, 50) && !demoutil.Near(leafPx, ink, 50)
	fmt.Printf("check %-18s tri=#%06x leaf=#%06x pass=%v\n",
		"tree chevron", triPx&0xFFFFFF, leafPx&0xFFFFFF, triPass)

	return triPass, triY, ind
}

func checkGrid(r *gpu.Raster, grid *gridview.Gridview) bool {
	theme := rasm.ActiveTheme()
	// 4. the selected grid tile's top band fills with the selection color
	tile := gridTile(grid, 3)
	gx, gy := tile.Xmin+tile.W()/2, tile.Ymin+3
	gridPx := demoutil.Px(r, gx, gy)
	gridPass := demoutil.Near(gridPx, theme.ListItem.InnerSel, 1)
	fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"grid selected", gx, gy, gridPx&0xFFFFFF,
		theme.ListItem.InnerSel[0], theme.ListItem.InnerSel[1], theme.ListItem.InnerSel[2], gridPass)

	// 5. the first grid tile keeps its preview color
	red := gridTile(grid, 0)
	redPx := demoutil.Px(r, red.Xmin+red.W()/2, red.Ymin+30)
	redPass := demoutil.Near(redPx, [4]uint8{217, 64, 51}, 2)
	fmt.Printf("check %-18s got=#%06x want=#d94033 pass=%v\n",
		"grid preview", redPx&0xFFFFFF, redPass)

	return gridPass && redPass
}

func checkTreeText(r *gpu.Raster, tree *treew.Tree, triY, ind int) bool {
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
	fmt.Printf("check %-18s bright=%d pass=%v\n", "tree text ink", bright, textPass)

	return textPass
}

// viewTop includes padding and column headers.
func viewTop() int {
	p := int(0.15*float32(rasm.Unit()) + 0.5)

	return p + rasm.Unit()
}

func gridCols(n *gridview.Gridview) int {
	p := rasm.Pad()
	cols := max((n.W-p)/(4*rasm.Unit()+p), 1)

	return cols
}

// gridTile is the grid view's tile rect for an item.
func gridTile(n *gridview.Gridview, i int) rasm.Rect {
	tile, p, cols := 4*rasm.Unit(), rasm.Pad(), gridCols(n)
	gap := float32(n.W-cols*tile) / float32(cols+1)
	row, col := i/cols, i%cols

	return rasm.R(
		int(float32(n.X)+gap+float32(col)*(float32(tile)+gap)+0.5),
		n.Y+p+(row-n.Scroll)*(tile+p), tile, tile)
}
