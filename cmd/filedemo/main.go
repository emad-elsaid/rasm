// SPDX-License-Identifier: GPL-3.0-or-later

// Command filedemo checks file browser pixels in a sample or user-selected directory.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

type inkCheck struct {
	name string
	rect image.Rectangle
	ink  color.NRGBA
	need int
}

const W, H = 1000, 620

func inkCount(r *gpu.Raster, rect image.Rectangle, ink color.NRGBA) int {
	count := 0

	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if demoutil.Near(demoutil.Px(r, x, y), ink, 70) {
				count++
			}
		}
	}

	return count
}

// makeSample writes a deterministic listing to a fresh temporary directory.
// The returned cleanup removes only that directory.
func makeSample() (dir string, cleanup func(), err error) {
	root, err := os.MkdirTemp("", "rasm-filedemo-")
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
	if err := os.MkdirAll(filepath.Join(root, "Projects"), 0o750); err != nil {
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
		if err := os.WriteFile(p, make([]byte, f.size), 0o600); err != nil {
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

	dir := dirFlag
	sample := dir == ""

	if sample {
		var (
			cleanup func()
			err     error
		)

		dir, cleanup, err = makeSample()
		if err != nil {
			fmt.Fprintln(os.Stderr, "filedemo:", err)

			return 1
		}
		defer cleanup()
	}

	return showBrowser(timeout, dump, dir, sample)
}

func newBrowser(dir string) *filebrowser.Filebrowser {
	fb := rasm.Init(&filebrowser.Filebrowser{})
	fb.SetMode(filebrowser.FBModeOpen)
	fb.SetMultiple(true)
	fb.SetFilters([]string{"All files\t*", "Text\t.txt .md", "Images\t.png .jpg"})
	fb.SetDir(dir)

	return fb
}

func showBrowser(timeout time.Duration, dump, dir string, sample bool) int {
	fb := newBrowser(dir)
	ctx := rasm.NewContext(fb)
	ctx.SetAnimations(false)
	menu.Bind(ctx)

	win, err := host.NewWindow("Rasm file browser", ctx, W, H)
	if err != nil {
		fmt.Fprintln(os.Stderr, "filedemo: cannot open a window:", err)

		return 1
	}
	defer win.Free()

	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	list := fb.List()
	if list == nil {
		fmt.Fprintln(os.Stderr, "filedemo: filelist part not found")

		return 1
	}

	if sample {
		selectSample(ctx, list)

		if err := win.RenderNow(); err != nil {
			log.Print(err)
		}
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

func selectSample(ctx *rasm.Context, list *filelist.Filelist) {
	for _, row := range []int{2, 4} {
		r := list.RowRect(row)
		mods := 0

		if row == 4 {
			mods = input.Ctrl
		}

		x, y := list.Box().X+100, r.Min.Y+r.Dy()/2
		ctx.Press(x, y, mods)
		ctx.Release(x, y, mods)
	}
}

func checkBrowser(
	win rasm.HostWindow,
	fb *filebrowser.Filebrowser,
	list *filelist.Filelist,
	dir string,
	sample bool,
) int {
	r := win.Raster()
	u := rasm.Unit()
	borderY := int(0.05 * float32(u))
	tileH := int(math.Ceil(float64(rasm.NewRenderer().FontSize()*1.25))*1.4 + 0.5)
	headerH := int(float32(tileH)*1.2) + 2*borderY
	itemH := tileH + 2*borderY

	selected := fb.SelectedCount()
	count := fb.Count()

	fmt.Printf("window=0x%x size=%dx%d frames=%d dir=%s\n", demoutil.Handle(win), W, H, win.Frames(), dir)
	fmt.Printf("browser=%d,%d,%d,%d list=%d,%d,%d,%d\n",
		fb.Box().X, fb.Box().Y, fb.Box().W, fb.Box().H, list.Box().X, list.Box().Y, list.Box().W, list.Box().H)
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

func checkColors(r *gpu.Raster, list *filelist.Filelist, sample bool) bool {
	theme := list.Ctx().ThemeSnapshot()
	u := rasm.Unit()
	margin := int(0.4 * float32(u))
	bh := int(1.3*float32(u) + 0.5)
	barH := bh + 2*margin

	sel := list.RowRect(2)
	plain := list.RowRect(3)
	selX, bgY := sel.Max.X-20, sel.Min.Y+3
	headerWant := colors.Over(theme.FileHeader, theme.FileBack)
	altWant := colors.Over(theme.FileRowAlternate, theme.FileBack)

	type check struct {
		name string
		x, y int
		want color.NRGBA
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
			check{"alternate row", selX, plain.Min.Y + 3, altWant, 1},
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
			c.want.R, c.want.G, c.want.B, pass)
	}

	return ok
}

func checkInk(
	r *gpu.Raster,
	fb *filebrowser.Filebrowser,
	list *filelist.Filelist,
	tileH int,
	sample bool,
) (bool, error) {
	u := rasm.Unit()
	pathNode := (*rasm.Base)(nil)

	for _, k := range fb.ChildBases() {
		if rasm.Is[*textfield.TextField](k) && tooltip.Of(k) == "Directory path" {
			pathNode = k
		}
	}

	if pathNode == nil {
		return false, errors.New("filedemo: path field not found")
	}

	th := list.Ctx().ThemeSnapshot()
	inkChecks := []inkCheck{
		{
			"path ink",
			rasm.Pixels(pathNode.Box().X, pathNode.Box().Y, pathNode.Box().W, pathNode.Box().H),
			th.Textfield.Text,
			20,
		},
		{"side ink", rasm.Pixels(fb.Box().X, fb.Box().Y, int(10*float32(u)), fb.Box().H), th.Text, 40},
	}

	if sample {
		borderX := int(0.4 * float32(u))
		tileW := list.Box().W - 2*borderX
		colPad := int(0.5 * float32(u))
		dateW := int(rasm.NewRenderer().TextWidth("30 Sep 2099 03:59", false) + 2*float32(colPad) + 0.5*float32(u))
		sizeW := int(rasm.NewRenderer().TextWidth("098.7 MiB", false) + 2*float32(colPad))

		nameW := tileW - dateW - sizeW
		dateX := list.Box().X + nameW
		sizeX := list.Box().X + nameW + dateW
		y, h := list.RowRect(2).Min.Y+2, tileH-4

		inkChecks = append(inkChecks,
			inkCheck{"date ink", rasm.Pixels(dateX+colPad, y, dateW-2*colPad, h), th.FileText, 20},
			inkCheck{"size ink", rasm.Pixels(sizeX+colPad, y, sizeW-2*colPad, h), th.FileText, 8},
			inkCheck{"selected name ink", rasm.Pixels(list.Box().X+30, y, nameW-40, h), th.ListItem.TextSel, 20},
		)
	}

	ok := true

	for _, c := range inkChecks {
		got := inkCount(r, c.rect, c.ink)
		pass := got >= c.need

		ok = ok && pass
		fmt.Printf("check %-18s count=%d need>=%d pass=%v\n", c.name, got, c.need, pass)
	}

	return ok, nil
}
