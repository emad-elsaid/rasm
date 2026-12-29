// SPDX-License-Identifier: GPL-3.0-or-later

// Command listdemo checks hover and selection pixels across tree, list and grid views.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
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
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tree"
)

const W, H = 760, 560

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")

	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	ctx, treeView, listView, grid := buildViews()
	ctx.SetAnimations(false)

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
	ctx.Motion(listView.Box().X+120, listView.Box().Y+top+hoverRow*20+10, 0)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	r := win.Raster()
	printViews(win, treeView, listView, grid)

	listOK := checkList(r, listView, top)
	triOK, triY, ind := checkChevron(r, treeView, top)
	gridOK := checkGrid(r, grid)
	textOK := checkTreeText(r, treeView, triY, ind)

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
		demoutil.RunWindow(win, timeout)
	}

	return 0
}

func printViews(win rasm.HostWindow, treeWidget *tree.Tree, listWidget *list.List, grid *gridview.Gridview) {
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", demoutil.Handle(win), W, H, win.Frames())
	fmt.Printf(
		"tree=%d,%d,%d,%d list=%d,%d,%d,%d grid=%d,%d,%d,%d\n",
		treeWidget.Box().X,
		treeWidget.Box().Y,
		treeWidget.Box().W,
		treeWidget.Box().H,
		listWidget.Box().X,
		listWidget.Box().Y,
		listWidget.Box().W,
		listWidget.Box().H,
		grid.Box().X,
		grid.Box().Y,
		grid.Box().W,
		grid.Box().H,
	)
	fmt.Printf("tree rows=%d hot=%d list rows=%d value=%d hot=%d grid cols=%d value=%d\n",
		treeWidget.RowCount(), treeWidget.Hot, len(listWidget.Items), int(listWidget.ScalarValue()),
		listWidget.Hot, gridCols(grid), int(grid.Value))
}

func buildViews() (*rasm.Context, *tree.Tree, *list.List, *gridview.Gridview) {
	root := rasm.Init(&column.Column{})

	root.Padding = 12

	ctx := rasm.NewContext(root)
	menu.Bind(ctx)
	root.Add(rasm.Init(&text.Text{String: "Data views: tree, list, grid view"}))

	views := rasm.Init(&row.Row{})
	treeWidget := rasm.Init(&tree.Tree{})

	listWidget := rasm.Init(&list.List{
		Items: []string{
			"Panel", "Menu", "Text Field", "Slider", "Checkbox",
			"Dropdown", "Swatch", "Curve",
		},
		Value: 2,
	})

	views.Add(treeWidget)
	views.Add(listWidget)
	root.Add(views)
	root.Add(rasm.Init(&text.Text{String: "Grid view: preview tiles (one selected, one colored)"}))
	populateTree(treeWidget)

	listWidget.SetHeaders([]string{"Widget", "Kind"})
	listWidget.SetIcons([]icons.Icon{
		icons.MeshCube(), icons.Collapsemenu(), icons.Text(),
		icons.Driver(), icons.Checkmark(), icons.DownArrowHlt(), icons.Color(), icons.CurveData(),
	})

	grid := rasm.Init(&gridview.Gridview{})

	grid.SetItems([]string{
		"Cube", "Sphere", "Cone", "Torus", "Plane",
		"Circle", "Cylinder", "Icosphere",
	})
	grid.SetIcons([]icons.Icon{
		icons.MeshCube(), icons.MeshUvsphere(), icons.MeshCone(),
		icons.MeshTorus(), icons.MeshPlane(), icons.MeshCircle(), icons.MeshCylinder(), icons.MeshIcosphere(),
	})

	grid.Value = 3

	palette := make([]color.NRGBA, len(grid.Items))

	palette[0] = color.NRGBA{217, 64, 51, 255}
	palette[1] = color.NRGBA{64, 166, 89, 255}
	grid.SetColors(palette)
	root.Add(grid)

	return ctx, treeWidget, listWidget, grid
}

func populateTree(treeWidget *tree.Tree) {
	cube := &tree.Node{
		Label: "Cube", Icon: icons.MeshCube(), Values: []string{"Mesh"},
		Children: []*tree.Node{
			{Label: "Mesh", Icon: icons.MeshData(), Values: []string{"Mesh"}},
			{Label: "Material", Icon: icons.Material(), Values: []string{"Material"}},
		},
	}
	scene := &tree.Node{
		Label: "Scene", Icon: icons.SceneData(),
		Children: []*tree.Node{
			{Label: "Camera", Icon: icons.CameraData(), Values: []string{"Object"}},
			cube,
			{Label: "Light", Icon: icons.Light(), Values: []string{"Object"}},
		},
	}

	cube.SetToggle(0, true)
	treeWidget.SetRoots([]*tree.Node{scene})
	treeWidget.Select(cube)
	treeWidget.SetHeaders([]string{"Name", "Kind"})
	treeWidget.SetIcons([]icons.Icon{icons.HideOff(), icons.HideOn()})
}

func checkList(r *gpu.Raster, listWidget *list.List, top int) bool {
	theme := listWidget.Ctx().ThemeSnapshot()
	// 1. the selected list row (index 2) fills with the selection color
	selY := listWidget.Box().Y + top + 2*20 + 10
	selX := listWidget.Box().X + listWidget.Box().W - 40
	selPx := demoutil.Px(r, selX, selY)
	selPass := demoutil.Near(selPx, theme.ListItem.InnerSel, 1)
	fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"list selected", selX, selY, selPx&0xFFFFFF,
		theme.ListItem.InnerSel.R, theme.ListItem.InnerSel.G, theme.ListItem.InnerSel.B, selPass)

	// 2. the hovered list row (4) differs from the plain row below it
	hotPx := demoutil.Px(r, selX, listWidget.Box().Y+top+4*20+10)
	coldPx := demoutil.Px(r, selX, listWidget.Box().Y+top+5*20+10)
	hotPass := hotPx != coldPx
	fmt.Printf("check %-18s hot=#%06x cold=#%06x pass=%v\n",
		"list hover", hotPx&0xFFFFFF, coldPx&0xFFFFFF, hotPass)

	return selPass && hotPass
}

func checkChevron(r *gpu.Raster, treeWidget *tree.Tree, top int) (passed bool, centerY, indent int) {
	ind := treeWidget.Indent()
	triX := treeWidget.Box().X + 3 + ind + ind/2
	triY := treeWidget.Box().Y + top + 2*20 + 10
	leafX := triX
	leafY := treeWidget.Box().Y + top + 1*20 + 10

	triPx := demoutil.Px(r, triX, triY+2)
	leafPx := demoutil.Px(r, leafX, leafY)
	ink := treeWidget.Ctx().ThemeSnapshot().ListItem.TextSel
	triPass := demoutil.Near(triPx, ink, 50) && !demoutil.Near(leafPx, ink, 50)
	fmt.Printf("check %-18s tri=#%06x leaf=#%06x pass=%v\n",
		"tree chevron", triPx&0xFFFFFF, leafPx&0xFFFFFF, triPass)

	return triPass, triY, ind
}

func checkGrid(r *gpu.Raster, grid *gridview.Gridview) bool {
	theme := grid.Ctx().ThemeSnapshot()
	// 4. the selected grid tile's top band fills with the selection color
	tile := gridTile(grid, 3)
	gx, gy := tile.Min.X+tile.Dx()/2, tile.Min.Y+3
	gridPx := demoutil.Px(r, gx, gy)
	gridPass := demoutil.Near(gridPx, theme.ListItem.InnerSel, 1)
	fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"grid selected", gx, gy, gridPx&0xFFFFFF,
		theme.ListItem.InnerSel.R, theme.ListItem.InnerSel.G, theme.ListItem.InnerSel.B, gridPass)

	// 5. the first grid tile keeps its preview color
	red := gridTile(grid, 0)
	redPx := demoutil.Px(r, red.Min.X+red.Dx()/2, red.Min.Y+30)
	redPass := demoutil.Near(redPx, color.NRGBA{217, 64, 51, 255}, 2)
	fmt.Printf("check %-18s got=#%06x want=#d94033 pass=%v\n",
		"grid preview", redPx&0xFFFFFF, redPass)

	return gridPass && redPass
}

func checkTreeText(r *gpu.Raster, treeWidget *tree.Tree, triY, ind int) bool {
	// 6. the selected tree row draws white label ink
	bright := 0

	for y := triY - 6; y < triY+6; y++ {
		for x := treeWidget.Box().X + 3 + 2*ind; x < treeWidget.Box().X+treeWidget.Box().W-20; x++ {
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
	cols := max((n.Box().W-p)/(4*rasm.Unit()+p), 1)

	return cols
}

// gridTile is the grid view's tile rect for an item.
func gridTile(n *gridview.Gridview, i int) image.Rectangle {
	tile, p, cols := 4*rasm.Unit(), rasm.Pad(), gridCols(n)
	gap := float32(n.Box().W-cols*tile) / float32(cols+1)
	rowIndex, col := i/cols, i%cols

	return rasm.Pixels(
		int(float32(n.Box().X)+gap+float32(col)*(float32(tile)+gap)+0.5),
		n.Box().Y+p+(rowIndex-n.Scroll)*(tile+p), tile, tile)
}
