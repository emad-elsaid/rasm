// The demoutil package: holds the helpers the demo commands share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package demoutil

import (
	"fmt"
	"image/png"
	"log"
	"os"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

func Label(text string) *kit.Node {
	n := kit.NewLabel()
	n.Text = text
	return n
}

func Px(r *gpu.Raster, x, y int) uint32 {
	if x < 0 || y < 0 || x >= r.Width() || y >= r.Height() {
		return 0
	}
	return r.Pixels()[y*r.Width()+x]
}

func RGB(px uint32) (int, int, int) {
	return int((px >> 16) & 0xFF), int((px >> 8) & 0xFF), int(px & 0xFF)
}

func Near(px uint32, want [4]uint8, tol int) bool {
	r, g, b := RGB(px)
	return kit.AbsInt(r-int(want[0])) <= tol && kit.AbsInt(g-int(want[1])) <= tol &&
		kit.AbsInt(b-int(want[2])) <= tol
}

func Ink(r *gpu.Raster, x0, y0, x1, y1 int, bg uint32) int {
	n := 0
	for y := max(0, y0); y < min(y1, r.Height()); y++ {
		for x := max(0, x0); x < min(x1, r.Width()); x++ {
			if Px(r, x, y) != bg {
				n++
			}
		}
	}
	return n
}

func ARGB(c [4]uint8) uint32 {
	return uint32(c[3])<<24 | uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

func CloseRGB(a, b uint32, d int) bool {
	return Near(a, [4]uint8{uint8(b >> 16), uint8(b >> 8), uint8(b), 255}, d)
}

func Check(name string, ok bool) {
	if !ok {
		log.Fatalf("check failed: %s", name)
	}
	fmt.Printf("check %-46s ok\n", name)
}

func DumpPNG(win kit.HostWindow, path string) {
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
