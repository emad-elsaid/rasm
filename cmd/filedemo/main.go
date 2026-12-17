// File browser demo: a live X11 browser on a sample folder, two files
// selected, with numeric pixel checks for the toolbar, side region,
// selected row and the date / size columns. Writes the raster to -dump.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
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
	"github.com/emad-elsaid/bui-go/ui/core"
)

func findWidget(n *kit.Node, is func(*kit.Node) bool) *kit.Node {
	if n != nil && is(n) {
		return n
	}

	return core.FindWidget(n, is)
}

// inkCheck counts bright pixels in a rect; more than need passes.
type inkCheck struct {
	name string
	rect kit.Rect
	min  int
	need int
}

func brightCount(r *gpu.Raster, rect kit.Rect, threshold int) int {
	count := 0

	for y := rect.Ymin; y < rect.Ymax; y++ {
		for x := rect.Xmin; x < rect.Xmax; x++ {
			pr, pg, pb := demoutil.RGB(demoutil.Px(r, x, y))
			if pr >= threshold && pg >= threshold && pb >= threshold {
				count++
			}
		}
	}

	return count
}

// makeSample writes a deterministic listing to a fresh temporary directory.
// The returned cleanup removes only that directory.
func makeSample() (dir string, cleanup func(), err error) {
	root, err := os.MkdirTemp("", "bui-filedemo-")
	if err != nil {
		return "", func() {}, err
	}
	if err := writeSample(root); err != nil {
		_ = os.RemoveAll(root)

		return "", func() {}, err
	}

	return root, func() { _ = os.RemoveAll(root) }, nil
}

// writeSample fills root with the sample files the row checks expect.
func writeSample(root string) error {
	if err := os.MkdirAll(filepath.Join(root, "Projects"), 0o755); err != nil {
		return err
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
			return err
		}
		mt := now.Add(-f.ago)
		if err := os.Chtimes(p, mt, mt); err != nil {
			return err
		}
	}

	return nil
}

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	dirFlag := flag.String("dir", "", "folder to browse (default: a per-run temporary sample)")
	flag.Parse()

	if code := run(*timeout, *dump, *dirFlag); code != 0 {
		os.Exit(code)
	}
}

// run returns 0 on success, 1 on a fatal error, 2 when a check fails.
func run(timeout time.Duration, dump, dirFlag string) int {
	if err := demoutil.CheckTimeout(timeout); err != nil {
		fmt.Fprintln(os.Stderr, "filedemo:", err)

		return 1
	}

	kit.SetAnimations(false)
	if err := kit.SetTheme("dark"); err != nil {
		fmt.Fprintln(os.Stderr, "filedemo:", err)

		return 1
	}

	dir := dirFlag
	sample := dir == ""
	if sample {
		var cleanup func()
		var err error
		dir, cleanup, err = makeSample()
		if err != nil {
			fmt.Fprintln(os.Stderr, "filedemo:", err)

			return 1
		}
		defer cleanup()
	}

	return showBrowser(timeout, dump, dir, sample)
}

const W, H = 1000, 620

func showBrowser(timeout time.Duration, dump, dir string, sample bool) int {
	fb := filebrowser.NewFilebrowser().BaseWidget()
	if fb == nil {
		fmt.Fprintln(os.Stderr, "filedemo: filebrowser class not registered")

		return 1
	}
	filebrowser.FBSetMode(fb, int(kit.FBModeOpen))
	filebrowser.FBSetMultiple(fb, true)
	filebrowser.FBSetFilters(fb, []string{"All files\t*", "Text\t.txt .md", "Images\t.png .jpg"})
	filebrowser.FBSetDir(fb, dir)

	ctx := kit.NewContext(fb)
	ctx.ContextMenuOpener = menus.OpenMenu
	win, err := host.NewWindow("BUI Go file browser", ctx, W, H)
	if err != nil {
		fmt.Fprintln(os.Stderr, "filedemo: cannot open a window:", err)

		return 1
	}
	defer win.Free()
	win.Show()
	win.RenderNow()

	list := findWidget(fb, func(n *kit.Node) bool { return kit.Is[*filebrowser.Filelist](n) })
	if list == nil {
		fmt.Fprintln(os.Stderr, "filedemo: filelist part not found")

		return 1
	}
	if sample {
		selectSample(ctx, list)
		win.RenderNow()
	}
	r := win.Raster()
	status := checkBrowser(win, fb, list, dir, sample)
	if status == 1 {
		return 1
	}
	if dump != "" {
		if err := demoutil.DumpRaster(r, dump); err != nil {
			fmt.Fprintln(os.Stderr, "filedemo:", err)

			return 1
		}
		fmt.Println("wrote", dump)
	}
	if status == 2 {
		fmt.Println("pixel checks failed")

		return 2
	}
	demoutil.RunWindow(win, timeout)

	return 0
}

func selectSample(ctx *kit.Context, list *kit.Node) {
	for _, row := range []int{2, 4} {
		r := filebrowser.FileListRowRect(list, row)
		mods := 0
		if row == 4 {
			mods = kit.Ctrl
		}
		x, y := list.X+100, r.Ymin+r.H()/2
		ctx.Press(x, y, mods)
		ctx.Release(x, y, mods)
	}
}

func checkBrowser(win kit.HostWindow, fb, list *kit.Node, dir string, sample bool) int {
	r := win.Raster()
	u := kit.Unit()
	borderY := int(0.05 * float32(u))
	tileH := int(math.Ceil(float64(kit.NewRenderer().FontSize()*1.25))*1.4 + 0.5)
	headerH := int(float32(tileH)*1.2) + 2*borderY
	itemH := tileH + 2*borderY

	selected := int(filebrowser.FBSelectedIndex(fb))
	count := int(filebrowser.FBCount(fb))

	fmt.Printf("window=0x%x size=%dx%d frames=%d dir=%s\n", win.Handle(), W, H, win.Frames(), dir)
	fmt.Printf("browser=%d,%d,%d,%d list=%d,%d,%d,%d\n",
		fb.X, fb.Y, fb.W, fb.H, list.X, list.Y, list.W, list.H)
	fmt.Printf("listing: count=%d selected=%d item_h=%d header_h=%d\n", count, selected, itemH, headerH)

	ok := checkColors(r, list, sample)
	inkOK, err := checkInk(r, fb, list, tileH, sample)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}
	if sample {
		selectedPass := selected == 2
		ok = ok && selectedPass
		fmt.Printf("check %-18s got=%d want=2 pass=%v\n", "selected index", selected, selectedPass)
	}
	if !ok || !inkOK {
		return 2
	}

	return 0
}

func checkColors(r *gpu.Raster, list *kit.Node, sample bool) bool {
	theme := kit.ActiveTheme()
	u := kit.Unit()
	margin := int(0.4 * float32(u))
	bh := int(1.3*float32(u) + 0.5)
	barH := bh + 2*margin

	sel := filebrowser.FileListRowRect(list, 2)
	plain := filebrowser.FileListRowRect(list, 3)
	selX, bgY := sel.Xmax-20, sel.Ymin+3
	headerWant := kit.ColorOver(theme.FileHeader, theme.FileBack)
	altWant := kit.ColorOver(theme.FileRowAlternate, theme.FileBack)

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
	}
	if sample {
		checks = append(checks,
			check{"selected row", selX, bgY, theme.ListItem.InnerSel, 1},
			check{"alternate row", selX, plain.Ymin + 3, altWant, 1},
		)
	} else {
		fmt.Println("custom folder: skipping the fixed sample row and ink checks")
	}

	ok := true

	for _, c := range checks {
		px := demoutil.Px(r, c.x, c.y)
		pass := demoutil.Near(px, c.want, c.tol)
		ok = ok && pass
		fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			c.name, c.x, c.y, px&0xFFFFFF,
			c.want[0], c.want[1], c.want[2], pass)
	}

	return ok
}

func checkInk(r *gpu.Raster, fb, list *kit.Node, tileH int, sample bool) (bool, error) {
	u := kit.Unit()
	pathNode := (*kit.Node)(nil)

	for _, k := range fb.Kids {
		if kit.Is[*text.Text](k) && k.Desc == "Directory path" {
			pathNode = k
		}
	}
	if pathNode == nil {
		return false, fmt.Errorf("filedemo: path field not found")
	}
	inkChecks := []inkCheck{
		{"path ink", kit.R(pathNode.X, pathNode.Y, pathNode.W, pathNode.H), 150, 20},
		{"side ink", kit.R(fb.X, fb.Y, int(10*float32(u)), fb.H), 150, 40},
	}
	if sample {
		borderX := int(0.4 * float32(u))
		tileW := list.W - 2*borderX
		colPad := int(0.5 * float32(u))
		dateW := int(kit.NewRenderer().TextWidth("30 Sep 2099 03:59", false) + 2*float32(colPad) + 0.5*float32(u))
		sizeW := int(kit.NewRenderer().TextWidth("098.7 MiB", false) + 2*float32(colPad))

		nameW := tileW - dateW - sizeW
		dateX := list.X + nameW
		sizeX := list.X + nameW + dateW
		sel := filebrowser.FileListRowRect(list, 2)
		inkChecks = append(inkChecks,
			inkCheck{"date ink", kit.R(dateX+colPad, sel.Ymin, dateW-2*colPad, tileH), 150, 20},
			inkCheck{"size ink", kit.R(sizeX+colPad, sel.Ymin, sizeW-2*colPad, tileH), 150, 8},
			inkCheck{"selected name ink", kit.R(list.X+30, sel.Ymin, nameW-40, tileH), 200, 20},
		)
	}

	ok := true

	for _, c := range inkChecks {
		got := brightCount(r, c.rect, c.min)
		pass := got >= c.need
		ok = ok && pass
		fmt.Printf("check %-18s count=%d need>=%d pass=%v\n", c.name, got, c.need, pass)
	}

	return ok, nil
}
