// GPU stream demo: a kit scene rendered twice, once by the CPU raster and
// once through the instance-stream seam into SoftwareBackend, compared
// numerically and shown in an X11 window (or dumped). The scene is the
// kit demo tree, which exercises every primitive the kit emits.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/software"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
)

const (
	W, H = 480, 360
)

// buildScene is the kit demo tree: panels, tabs, scroll, leaf widgets,
// number/slider/text/dropdown/swatch and a scrollbar.
func buildScene() (root, p1, tabs, sc, btn, cb, tg, pr, num, sl, tx, dd, sw *kit.Node) {
	root = kit.NewColumn().BaseWidget()
	kit.SetAnimations(false)

	p1 = panel.NewPanel().BaseWidget()
	p1.Text = "First Panel"
	body := p1.Body
	body.Add(demoutil.Label("A label in the first panel"))

	tabs = panel.NewTabs().BaseWidget()
	tabs.Items.V = []string{"Tab A", "Tab B"}
	pageA := kit.NewColumn().BaseWidget()
	pageA.Add(demoutil.Label("page A content"))
	pageB := kit.NewColumn().BaseWidget()
	pageB.Add(demoutil.Label("page B content"))
	tabs.Add(pageA)
	tabs.Add(pageB)
	body.Add(tabs)

	sc = kit.NewScroll().BaseWidget()
	sc.Rows = 3

	tall := kit.NewColumn().BaseWidget()
	for i := range 6 {
		tall.Add(demoutil.Label(fmt.Sprintf("scroll row %d", i+1)))
	}
	sc.Add(tall)
	body.Add(sc)

	leafRow := kit.NewRow().BaseWidget()
	btn = controls.NewButton().BaseWidget()
	btn.Text = "Button"
	btn.Weight = 0
	cb = controls.NewCheckbox().BaseWidget()
	cb.Label = "Check"
	cb.Value = 1
	cb.Weight = 0
	tg = controls.NewToggle().BaseWidget()
	tg.Label = "Toggle"
	tg.Value = 1
	tg.Weight = 0
	dec := controls.NewDecorator().BaseWidget()
	dec.Value = 1
	dec.Weight = 0
	leafRow.Add(btn)
	leafRow.Add(cb)
	leafRow.Add(tg)
	leafRow.Add(dec)
	body.Add(leafRow)

	pr = meter.NewProgress().BaseWidget()
	pr.Factor = 0.6
	pr.Text = "60%"
	body.Add(pr)

	valueRow := kit.NewRow().BaseWidget()
	num = number.NewNumber().BaseWidget()
	num.SetMin(0)
	num.SetMax(100)
	num.Value = 42
	num.Weight = 0
	sl = number.NewSlider().BaseWidget()
	sl.SetMin(0)
	sl.SetMax(1)
	sl.Value = 0.4
	sl.Weight = 0
	tx = text.NewText().BaseWidget()
	tx.Text = "Type here"
	tx.Weight = 0
	dd = menus.NewDropdown().BaseWidget()
	dd.Items.V = []string{"Choice"}
	dd.Weight = 0
	sw = colorpicker.NewSwatch().BaseWidget()
	sw.Label = "Color"
	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}
	sw.Weight = 0
	valueRow.Add(num)
	valueRow.Add(sl)
	valueRow.Add(tx)
	valueRow.Add(dd)
	body.Add(valueRow)
	swRow := kit.NewRow().BaseWidget()
	swRow.Add(sw)
	body.Add(swRow)
	root.Add(p1)

	p2 := panel.NewPanel().BaseWidget()
	p2.Text = "Collapsed"
	p2.Flags |= kit.NFCollapsed
	p2.Body.Add(demoutil.Label("hidden body"))
	root.Add(p2)

	sb := kit.NewScrollbar().BaseWidget()
	sb.HeightUnits = 6
	sb.Weight = 0
	sb.Value, sb.Factor = 0.25, 0.5
	row := kit.NewRow().BaseWidget()
	row.Add(sb)
	root.Add(row)
	return
}

func renderCPU(r *gpu.Raster, root *kit.Node) {
	ctx := kit.NewContext(root)
	ctx.Render(r, W, H, true)
}

func renderStream(root *kit.Node, src, dst *gpu.Raster) *software.Backend {
	ss := software.New(dst)
	dst.SetFont(kit.FontFamily(), 0)
	dst.SetAlpha(src.Alpha())
	src.AttachSink(ss.Sink())
	ctx := kit.NewContext(root)
	ctx.Render(src, W, H, true)
	src.DetachSink()
	return ss
}

// diff counts the pixels whose worst channel differs by more than 3 and 64.
func diff(a, b []uint32) (bad, gross, maxd int) {
	for i := range a {
		d := 0

		for s := 0; s < 24; s += 8 {
			da := int((a[i]>>s)&0xFF) - int((b[i]>>s)&0xFF)
			if da < 0 {
				da = -da
			}
			if da > d {
				d = da
			}
		}
		if d > maxd {
			maxd = d
		}
		if d > 3 {
			bad++
		}
		if d > 64 {
			gross++
		}
	}
	return
}

func writePNG(path string, r *gpu.Raster) {
	f, err := os.Create(path)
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
}

func sidecar(path, suffix string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + suffix + ext
}

func main() {
	timeout := flag.Duration("timeout", 3*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "/tmp/opencode/gpu-demo.png", "write the stream frame here")
	flag.Parse()

	cpu := gpu.NewRaster(W, H)
	cpuRoot, _, _, _, _, _, _, _, _, _, _, _, _ := buildScene()
	renderCPU(cpu, cpuRoot)

	src := gpu.NewRaster(W, H)
	dst := gpu.NewRaster(W, H)
	streamRoot, p1, tabs, sc, btn, cb, _, pr, num, sl, _, dd, sw := buildScene()
	ss := renderStream(streamRoot, src, dst)

	bad, gross, maxd := diff(cpu.Pixels(), dst.Pixels())
	total := W * H
	fmt.Printf("parity: %d of %d pixels differ by more than 3, %d by more than 64 (max %d)\n",
		bad, total, gross, maxd)
	if os.Getenv("GPU_DEMO_DEBUG") != "" {
		type dp struct{ x, y, d int }
		var ds []dp

		for i := range cpu.Pixels() {
			d := 0

			for s := 0; s < 24; s += 8 {
				da := int((cpu.Pixels()[i]>>s)&0xFF) - int((dst.Pixels()[i]>>s)&0xFF)
				if da < 0 {
					da = -da
				}
				if da > d {
					d = da
				}
			}
			if d > 64 {
				ds = append(ds, dp{i % W, i / W, d})
			}
		}

		for i := 0; i < len(ds) && i < 20; i++ {
			p := ds[i]
			idx := p.y*W + p.x
			fmt.Printf("  (%d,%d) d=%d cpu=%06x stream=%06x\n", p.x, p.y, p.d,
				cpu.Pixels()[idx]&0xFFFFFF, dst.Pixels()[idx]&0xFFFFFF)
		}
	}
	st := ss.Stats()
	fmt.Printf("stream: frames=%d tris=%d lines=%d points=%d text=%d scissors=%d\n",
		st.Frames, st.Triangles, st.Lines, st.Points, st.Texts, st.Scissors)

	// interior samples: CPU and stream must agree exactly away from AA edges
	nodes := []struct {
		name string
		x, y int
	}{
		{"bg", 5, 5},
		{"panel-header", p1.X + 4, p1.Y + 4},
		{"tab", tabs.X + tabs.W/2, tabs.Y + 4},
		{"scroll-row", sc.X + 8, sc.Y + 8},
		{"button", btn.X + btn.W/2, btn.Y + btn.H/2},
		{"checkbox", cb.X + 6, cb.Y + cb.H/2},
		{"progress-fill", pr.X + pr.W/4, pr.Y + pr.H/2},
		{"number", num.X + num.W/2, num.Y + num.H/2},
		{"slider", sl.X + sl.W/2, sl.Y + sl.H/2},
		{"dropdown", dd.X + dd.W/2, dd.Y + dd.H/2},
		{"swatch", sw.X + sw.W/2, sw.Y + sw.H/2},
	}
	matched := 0

	for _, n := range nodes {
		i := n.y*W + n.x
		if i < 0 || i >= total {
			fmt.Printf("sample %-13s outside the frame\n", n.name)
			continue
		}
		c, s := cpu.Pixels()[i], dst.Pixels()[i]
		d := 0

		for sh := 0; sh < 24; sh += 8 {
			da := int((c>>sh)&0xFF) - int((s>>sh)&0xFF)
			if da < 0 {
				da = -da
			}
			if da > d {
				d = da
			}
		}
		if d <= 2 {
			matched++
		}
		fmt.Printf("sample %-13s cpu=%06x stream=%06x d=%d %s\n", n.name, c&0xFFFFFF, s&0xFFFFFF, d,
			map[bool]string{true: "match", false: "DIFF"}[d <= 2])
	}
	fmt.Printf("samples: %d of %d match\n", matched, len(nodes))

	fmt.Printf("layout: panel1=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d\n",
		p1.X, p1.Y, p1.W, p1.H, tabs.X, tabs.Y, tabs.W, tabs.H,
		sc.X, sc.Y, sc.W, sc.H)

	if *dump != "" {
		writePNG(*dump, dst)
		writePNG(sidecar(*dump, "-cpu"), cpu)
		fmt.Printf("wrote %s (stream) and %s (cpu)\n", *dump, sidecar(*dump, "-cpu"))
	}

	if bad > total/400 || gross > total/2000 || matched < len(nodes)-1 {
		fmt.Println("numeric checks FAILED")
		os.Exit(1)
	}
	fmt.Println("numeric checks passed")

	if !host.Supported() || os.Getenv("DISPLAY") == "" {
		fmt.Println("no X11 display: dumped only")
		return
	}
	// The window's own context is an opaque empty column, so its frame loop
	// never repaints over the stream pixels copied in.
	empty := kit.NewColumn().BaseWidget()
	empty.Flags |= kit.NFOpaque
	win, err := host.NewWindow("BUI GPU stream demo", kit.NewContext(empty), W, H)
	if err != nil {
		fmt.Println("cannot open an X11 window: dumped only")
		return
	}
	defer win.Free()
	win.Show()
	copy(win.Raster().Pixels(), dst.Pixels())
	win.RenderNow()
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	same := 0

	for i, v := range win.Raster().Pixels() {
		if v == dst.Pixels()[i] {
			same++
		}
	}
	fmt.Printf("window pixels: %d of %d match the sink frame\n", same, total)
	fmt.Printf("closed frames=%d\n", win.Frames())
}
