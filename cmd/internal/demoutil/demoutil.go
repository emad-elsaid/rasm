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
	n := kit.NewNode("label")
	n.Text = text
	return n
}

func Px(r *gpu.Raster, x, y int) uint32 {
	if x < 0 || y < 0 || x >= r.Width() || y >= r.Height() {
		return 0
	}
	return r.Pixels()[y*r.Width()+x]
}

func ARGB(c [4]uint8) uint32 {
	return uint32(c[3])<<24 | uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

func CloseRGB(a, b uint32, d int) bool {
	for s := uint(0); s < 24; s += 8 {
		x := int((a >> s) & 0xff)
		y := int((b >> s) & 0xff)
		if x-y > d || y-x > d {
			return false
		}
	}
	return true
}

func Abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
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
