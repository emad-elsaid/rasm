// SPDX-License-Identifier: GPL-3.0-or-later

// The demoutil package: holds the helpers the demo commands share.

package demoutil

import (
	"fmt"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Px reads a raster pixel or returns zero outside the raster.
func Px(r *gpu.Raster, x, y int) uint32 {
	if x < 0 || y < 0 || x >= r.Width() || y >= r.Height() {
		return 0
	}

	return r.Pixels()[y*r.Width()+x]
}

// RGB unpacks the color channels of an ARGB pixel.
func RGB(px uint32) (r, g, b int) {
	return int((px >> 16) & 0xFF), int((px >> 8) & 0xFF), int(px & 0xFF)
}

// Near compares a pixel with an RGBA color within a per-channel tolerance, ignoring alpha.
func Near(px uint32, want color.NRGBA, tol int) bool {
	r, g, b := RGB(px)

	return scalar.AbsInt(r-int(want.R)) <= tol && scalar.AbsInt(g-int(want.G)) <= tol &&
		scalar.AbsInt(b-int(want.B)) <= tol
}

// Ink counts non-background pixels in the clipped rectangle.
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

// ARGB packs RGBA bytes into an ARGB pixel.
func ARGB(c color.NRGBA) uint32 {
	return uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}

// CloseRGB compares two pixels within a per-channel tolerance, ignoring alpha.
func CloseRGB(a, b uint32, d int) bool {
	return Near(a, color.NRGBA{uint8(b >> 16 & 255), uint8(b >> 8 & 255), uint8(b & 255), 255}, d)
}

// Check prints a successful check or exits on failure.
func Check(name string, ok bool) {
	if !ok {
		log.Fatalf("check failed: %s", name)
	}

	fmt.Printf("check %-46s ok\n", name)
}

// Handle returns the diagnostic window ID or zero if the host has none.
func Handle(win rasm.Host) uint32 {
	if native, ok := win.(interface{ Handle() uint32 }); ok {
		return native.Handle()
	}

	return 0
}

// DumpPNG saves the window raster or exits on failure.
func DumpPNG(win rasm.HostWindow, path string) {
	if err := DumpRaster(win.Raster(), path); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("wrote %s (%dx%d)\n", path, win.Raster().Width(), win.Raster().Height())
}

// DumpRaster writes r as a PNG, creating the parent directory.
func DumpRaster(r *gpu.Raster, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, ".rasm-*.png")
	if err != nil {
		return err
	}

	defer func() { _ = os.Remove(f.Name()) }()

	if err := png.Encode(f, r.Image()); err != nil {
		_ = f.Close()

		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return os.Rename(f.Name(), path)
}

// CheckTimeout rejects a negative run time; zero means "until closed".
func CheckTimeout(d time.Duration) error {
	if d < 0 {
		return fmt.Errorf("timeout must be >= 0 (got %s); 0 waits until the window closes", d)
	}

	return nil
}

// RunWindow runs win for timeout, or until the window closes when it is zero.
func RunWindow(win rasm.HostWindow, timeout time.Duration) {
	if timeout > 0 {
		fmt.Println("window open: capture with 'import -window', timeout", timeout)

		if err := win.RunFor(timeout); err != nil {
			log.Print(err)
		}

		return
	}

	fmt.Println("window open: capture with 'import -window', close the window to exit")

	if err := win.Run(); err != nil {
		log.Print(err)
	}
}
