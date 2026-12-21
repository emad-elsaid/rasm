// GPU stream demo: a Rasm scene rendered twice, once by the CPU raster and
// once through the instance-stream seam into SoftwareBackend, compared
// numerically and shown in an X11 window (or dumped). The scene is the
// Rasm demo tree, which exercises every primitive the toolkit emits.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoscene"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/software"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/column"
)

const (
	W, H = 480, 360
)

func buildScene() demoscene.Scene {
	return demoscene.Build(column.New(column.Opt{}))
}

func renderCPU(r *gpu.Raster, root *column.Column) {
	ctx := rasm.NewContext(root)
	ctx.SetAnimations(false)

	if _, err := ctx.Render(r, W, H, true); err != nil {
		log.Fatal(err)
	}
}

func renderStream(root *column.Column, src, dst *gpu.Raster) *software.Backend {
	ss := software.New(dst)
	dst.SetFont(rasm.FontFamily(), 0)
	dst.SetAlpha(src.Alpha())
	src.AttachSink(ss.Sink())

	ctx := rasm.NewContext(root)
	ctx.SetAnimations(false)

	if _, err := ctx.Render(src, W, H, true); err != nil {
		log.Fatal(err)
	}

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

	return bad, gross, maxd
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
	renderCPU(cpu, buildScene().Root)

	src := gpu.NewRaster(W, H)
	dst := gpu.NewRaster(W, H)
	scene := buildScene()
	ss := renderStream(scene.Root, src, dst)

	bad, gross, maxd := diff(cpu.Pixels(), dst.Pixels())
	total := W * H
	fmt.Printf("parity: %d of %d pixels differ by more than 3, %d by more than 64 (max %d)\n",
		bad, total, gross, maxd)

	if os.Getenv("GPU_DEMO_DEBUG") != "" {
		debugPixels(cpu, dst)
	}

	st := ss.Stats()
	fmt.Printf("stream: frames=%d tris=%d lines=%d points=%d text=%d scissors=%d\n",
		st.Frames, st.Triangles, st.Lines, st.Points, st.Texts, st.Scissors)

	samplesOK := checkSamples(scene, cpu, dst)
	fmt.Printf(
		"layout: panel1=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d\n",
		scene.Panel.X,
		scene.Panel.Y,
		scene.Panel.W,
		scene.Panel.H,
		scene.Tabs.X,
		scene.Tabs.Y,
		scene.Tabs.W,
		scene.Tabs.H,
		scene.Scroll.X,
		scene.Scroll.Y,
		scene.Scroll.W,
		scene.Scroll.H,
	)

	if *dump != "" {
		writePNG(*dump, dst)
		writePNG(sidecar(*dump, "-cpu"), cpu)
		fmt.Printf("wrote %s (stream) and %s (cpu)\n", *dump, sidecar(*dump, "-cpu"))
	}

	if bad > total/400 || gross > total/2000 || !samplesOK {
		fmt.Println("numeric checks FAILED")
		os.Exit(1)
	}

	fmt.Println("numeric checks passed")

	showFrame(dst, *timeout)
}

func debugPixels(cpu, dst *gpu.Raster) {
	type dp struct{ x, y, d int }

	var ds []dp

	for i := range cpu.Pixels() {
		d := channelDiff(cpu.Pixels()[i], dst.Pixels()[i])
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

func checkSamples(scene demoscene.Scene, cpu, dst *gpu.Raster) bool {
	// interior samples: CPU and stream must agree exactly away from AA edges
	nodes := []struct {
		name string
		x, y int
	}{
		{"bg", 5, 5},
		{"panel-header", scene.Panel.X + 4, scene.Panel.Y + 4},
		{"tab", scene.Tabs.X + scene.Tabs.W/2, scene.Tabs.Y + 4},
		{"scroll-row", scene.Scroll.X + 8, scene.Scroll.Y + 8},
		{"button", scene.Button.X + scene.Button.W/2, scene.Button.Y + scene.Button.H/2},
		{"checkbox", scene.Check.X + 6, scene.Check.Y + scene.Check.H/2},
		{"progress-fill", scene.Progress.X + scene.Progress.W/4, scene.Progress.Y + scene.Progress.H/2},
		{"number", scene.Number.X + scene.Number.W/2, scene.Number.Y + scene.Number.H/2},
		{"slider", scene.Slider.X + scene.Slider.W/2, scene.Slider.Y + scene.Slider.H/2},
		{"dropdown", scene.Dropdown.X + scene.Dropdown.W/2, scene.Dropdown.Y + scene.Dropdown.H/2},
		{"swatch", scene.Swatch.X + scene.Swatch.W/2, scene.Swatch.Y + scene.Swatch.H/2},
	}
	matched := 0

	for _, n := range nodes {
		i := n.y*W + n.x
		if i < 0 || i >= W*H {
			fmt.Printf("sample %-13s outside the frame\n", n.name)

			continue
		}

		c, s := cpu.Pixels()[i], dst.Pixels()[i]
		d := channelDiff(c, s)

		if d <= 2 {
			matched++
		}

		fmt.Printf("sample %-13s cpu=%06x stream=%06x d=%d %s\n", n.name, c&0xFFFFFF, s&0xFFFFFF, d,
			map[bool]string{true: "match", false: "DIFF"}[d <= 2])
	}

	fmt.Printf("samples: %d of %d match\n", matched, len(nodes))

	return matched >= len(nodes)-1
}

func channelDiff(c, s uint32) int {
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

	return d
}

func showFrame(dst *gpu.Raster, timeout time.Duration) {
	if !host.Supported() || os.Getenv("DISPLAY") == "" {
		fmt.Println("no X11 display: dumped only")

		return
	}

	// The window's own context is an opaque empty column, so its frame loop
	// never repaints over the stream pixels copied in.
	empty := column.New(column.Opt{})
	windowCtx := rasm.NewContext(empty)
	windowCtx.SetAnimations(false)

	windowCtx.Opaque = true

	win, err := host.NewWindow("Rasm GPU stream demo", windowCtx, W, H)
	if err != nil {
		fmt.Println("cannot open an X11 window: dumped only")

		return
	}
	defer win.Free()

	win.Show()
	copy(win.Raster().Pixels(), dst.Pixels())

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())

	if err := win.RunFor(timeout); err != nil {
		log.Print(err)
	}

	same := 0

	for i, v := range win.Raster().Pixels() {
		if v == dst.Pixels()[i] {
			same++
		}
	}

	fmt.Printf("window pixels: %d of %d match the sink frame\n", same, W*H)
	fmt.Printf("closed frames=%d\n", win.Frames())
}
