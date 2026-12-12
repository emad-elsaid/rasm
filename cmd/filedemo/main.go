// File browser demo: a live X11 browser on a sample folder, two files
// selected, with numeric pixel checks for the toolbar, side region,
// selected row and the date / size columns. Writes the raster to -dump.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func rgb(px uint32) (int, int, int) {
	return int((px >> 16) & 0xFF), int((px >> 8) & 0xFF), int(px & 0xFF)
}

func near(px uint32, want [4]uint8, tol int) bool {
	r, g, b := rgb(px)
	return demoutil.Abs(r-int(want[0])) <= tol && demoutil.Abs(g-int(want[1])) <= tol &&
		demoutil.Abs(b-int(want[2])) <= tol
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func findType(n *kit.Node, cls *kit.Class) *kit.Node {
	if kit.SameClass(n, cls) {
		return n
	}
	for _, k := range n.Kids {
		if found := findType(k, cls); found != nil {
			return found
		}
	}
	return nil
}

func brightCount(r *gpu.Raster, rect kit.Rect, min int) int {
	count := 0
	for y := rect.Ymin; y < rect.Ymax; y++ {
		for x := rect.Xmin; x < rect.Xmax; x++ {
			pr, pg, pb := rgb(pixel(r, x, y))
			if pr >= min && pg >= min && pb >= min {
				count++
			}
		}
	}
	return count
}

// makeSample writes a deterministic listing under /tmp/opencode.
func makeSample() (string, error) {
	root := "/tmp/opencode/files-demo"
	if err := os.RemoveAll(root); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(root, "Projects"), 0o755); err != nil {
		return "", err
	}
	now := time.Now()
	files := []struct {
		name string
		size int
		ago  time.Duration
	}{
		{"alpha.txt", 2048, 0},
		{"beta.png", 4096, 24 * time.Hour},
		{"gamma.py", 512, 48 * time.Hour},
		{"image.png", 1024, 72 * time.Hour},
		{"README.md", 1200, 96 * time.Hour},
		{"scene.blend", 8192, 120 * time.Hour},
		{"scene.blend1", 4096, 144 * time.Hour},
		{"song.mp3", 3072, 168 * time.Hour},
		{".hidden", 10, 0},
	}
	for _, f := range files {
		p := filepath.Join(root, f.name)
		if err := os.WriteFile(p, make([]byte, f.size), 0o644); err != nil {
			return "", err
		}
		mt := now.Add(-f.ago)
		if err := os.Chtimes(p, mt, mt); err != nil {
			return "", err
		}
	}
	return root, nil
}

// rowRect is the list view's tile rect, from the kit itself.
func rowRect(list *kit.Node, i int) kit.Rect {
	return filebrowser.FileListRowRect(list, i)
}

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	dirFlag := flag.String("dir", "", "folder to browse (default: a sample under /tmp/opencode)")
	flag.Parse()

	kit.SetAnimations(false)
	kit.SetTheme("dark")

	dir := *dirFlag
	if dir == "" {
		var err error
		dir, err = makeSample()
		if err != nil {
			log.Fatal(err)
		}
	}

	fb := filebrowser.NewFilebrowser()
	if fb == nil {
		log.Fatal("filebrowser class not registered")
	}
	filebrowser.FBSetMode(fb, int(kit.FBModeOpen))
	filebrowser.FBSetMultiple(fb, true)
	filebrowser.FBSetFilters(fb, []string{"All files\t*", "Text\t.txt .md", "Images\t.png .jpg"})
	filebrowser.FBSetDir(fb, dir)

	ctx := kit.NewContext(fb)
	ctx.ContextMenuOpener = menus.OpenMenu
	const W, H = 1000, 620
	win, err := host.NewWindow("BUI Go file browser", ctx, W, H)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.Show()
	win.RenderNow()

	list := findType(fb, filebrowser.FilelistClass())
	if list == nil {
		log.Fatal("filelist part not found")
	}
	// The sample sorts as "..", Projects, then the files alphabetically;
	// rows 2 and 4 are alpha.txt and gamma.py.
	for _, row := range []int{2, 4} {
		r := rowRect(list, row)
		mods := 0
		if row == 4 {
			mods = kit.Ctrl
		}
		x, y := list.X+100, r.Ymin+r.H()/2
		ctx.Press(x, y, mods)
		ctx.Release(x, y, mods)
	}
	win.RenderNow()

	r := win.Raster()
	theme := kit.ActiveTheme()
	u := kit.Unit()
	margin := int(0.4 * float32(u))
	bh := int(1.3*float32(u) + 0.5)
	barH := bh + 2*margin
	borderX := int(0.4 * float32(u))
	borderY := int(0.05 * float32(u))
	tileH := int(math.Ceil(float64(kit.NewRenderer().FontSize()*1.25))*1.4 + 0.5)
	headerH := int(float32(tileH)*1.2) + 2*borderY
	itemH := tileH + 2*borderY
	tileW := list.W - 2*borderX
	colPad := int(0.5 * float32(u))
	dateW := int(kit.NewRenderer().TextWidth("30 Sep 2099 03:59", false) + 2*float32(colPad) + 0.5*float32(u))
	sizeW := int(kit.NewRenderer().TextWidth("098.7 MiB", false) + 2*float32(colPad))
	nameW := tileW - dateW - sizeW
	dateX := list.X + nameW
	sizeX := list.X + nameW + dateW

	sel := rowRect(list, 2)
	plain := rowRect(list, 3)
	selX, bgY := sel.Xmax-20, sel.Ymin+3
	headerWant := kit.ColorOver(theme.FileHeader, theme.FileBack)
	altWant := kit.ColorOver(theme.FileRowAlternate, theme.FileBack)

	selected := int(filebrowser.FBSelectedIndex(fb))
	count := int(filebrowser.FBCount(fb))
	ok := true
	fmt.Printf("window=0x%x size=%dx%d frames=%d dir=%s\n", win.Handle(), W, H, win.Frames(), dir)
	fmt.Printf("browser=%d,%d,%d,%d list=%d,%d,%d,%d\n",
		fb.X, fb.Y, fb.W, fb.H, list.X, list.Y, list.W, list.H)
	fmt.Printf("listing: count=%d selected=%d item_h=%d header_h=%d\n", count, selected, itemH, headerH)

	type check struct {
		name string
		x, y int
		want [4]uint8
		tol  int
	}
	checks := []check{
		{"header bar", W - 3, margin + bh/2, headerWant, 1},
		{"execute bar", W - 3, H - barH + margin + bh/2, headerWant, 1},
		{"side region", 2, H - 2, theme.RegionBg, 0},
		{"selected row", selX, bgY, theme.ListItem.InnerSel, 1},
		{"alternate row", selX, plain.Ymin + 3, altWant, 1},
	}
	for _, c := range checks {
		px := pixel(r, c.x, c.y)
		pass := near(px, c.want, c.tol)
		ok = ok && pass
		fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			c.name, c.x, c.y, px&0xFFFFFF,
			c.want[0], c.want[1], c.want[2], pass)
	}

	// text ink: path field, size column, date column and the side panels
	pathNode := (*kit.Node)(nil)
	for _, k := range fb.Kids {
		if kit.SameClass(k, text.TextClass()) && k.Desc == "Directory path" {
			pathNode = k
		}
	}
	if pathNode == nil {
		log.Fatal("path field not found")
	}
	inkChecks := []struct {
		name string
		rect kit.Rect
		min  int
		need int
	}{
		{"path ink", kit.R(pathNode.X, pathNode.Y, pathNode.W, pathNode.H), 150, 20},
		{"date ink", kit.R(dateX+colPad, sel.Ymin, dateW-2*colPad, tileH), 150, 20},
		{"size ink", kit.R(sizeX+colPad, rowRect(list, 2).Ymin, sizeW-2*colPad, tileH), 150, 8},
		{"selected name ink", kit.R(list.X+30, sel.Ymin, nameW-40, tileH), 200, 20},
		{"side ink", kit.R(fb.X, fb.Y, int(10*float32(u)), fb.H), 150, 40},
	}
	for _, c := range inkChecks {
		got := brightCount(r, c.rect, c.min)
		pass := got >= c.need
		ok = ok && pass
		fmt.Printf("check %-18s count=%d need>=%d pass=%v\n", c.name, got, c.need, pass)
	}

	selectedPass := selected == 2
	ok = ok && selectedPass
	fmt.Printf("check %-18s got=%d want=2 pass=%v\n", "selected count", selected, selectedPass)
	requireMkdir := filepath.Dir(*dump)
	if *dump != "" && requireMkdir != "." {
		_ = os.MkdirAll(requireMkdir, 0o755)
	}
	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, r.Image()); err != nil {
			log.Fatal(err)
		}
		f.Close()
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
