// Color demo: a swatch opens the color picker popup in a real X11
// window, with the alpha slider, hex field and dropper, then numeric
// pixel checks and a PNG dump.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/host"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/leaf"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/number"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/picker"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func label(text string) *kit.Node {
	n := kit.NewNode("label")
	n.Text = text
	return n
}

func px(r *gpu.Raster, x, y int) uint32 {
	if x < 0 || y < 0 || x >= r.Width() || y >= r.Height() {
		return 0
	}
	return r.Pixels()[y*r.Width()+x]
}

func argb(c [4]uint8) uint32 {
	return uint32(c[3])<<24 | uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

func closeRGB(a, b uint32, d int) bool {
	for s := uint(0); s < 24; s += 8 {
		x := int((a >> s) & 0xff)
		y := int((b >> s) & 0xff)
		if x-y > d || y-x > d {
			return false
		}
	}
	return true
}

func ink(r *gpu.Raster, x0, y0, x1, y1 int, bg uint32) int {
	n := 0
	for y := max(0, y0); y < min(y1, r.Height()); y++ {
		for x := max(0, x0); x < min(x1, r.Width()); x++ {
			if px(r, x, y) != bg {
				n++
			}
		}
	}
	return n
}

func check(name string, ok bool) {
	if !ok {
		log.Fatalf("check failed: %s", name)
	}
	fmt.Printf("check %-46s ok\n", name)
}

func dumpPNG(win kit.HostWindow, path string) {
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

func main() {
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	kit.SetAnimations(false)

	root.Add(label("Color picker: click the swatch to open the HSV wheel popup"))
	row := kit.NewNode("row")
	sw := kit.NewNode("swatch")
	sw.Weight = 0
	sw.Color = [4]float32{0.9, 0.35, 0.1, 0.65}
	row.Add(sw)
	row.Add(label("swatch with alpha 0.65"))
	root.Add(row)

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := kit.NewWindow("BUI Go color picker demo", ctx, 640, 520)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{OnClose: func(any, kit.HostWindow) bool { return true }})
	win.Show()
	win.RenderNow()

	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, kit.Scale(), kit.Unit())

	// a real click on the swatch opens the picker
	ctx.Press(sw.X+sw.W/2, sw.Y+sw.H/2, 0)
	ctx.Release(sw.X+sw.W/2, sw.Y+sw.H/2, 0)
	check("swatch click opens one popup", ctx.PopupCount() == 1)
	picker := ctx.Popup(0)
	check("popup is the color picker", picker != nil && picker.Type() == "picker")
	win.RenderNow()

	r := win.Raster()
	theme := kit.ActiveTheme()
	regionBg := argb(theme.RegionBg)
	menuBg := argb(theme.MenuBack.Inner)

	area := kit.PickerPart(picker, "area")
	strip := kit.PickerPart(picker, "strip")
	sl0 := kit.PickerPart(picker, "slider0")
	sl1 := kit.PickerPart(picker, "slider1")
	alpha := kit.PickerPart(picker, "alpha")
	hex := kit.PickerPart(picker, "hex")
	dropper := kit.PickerPart(picker, "dropper")
	check("all picker parts exist",
		area != nil && strip != nil && sl0 != nil && sl1 != nil &&
			alpha != nil && hex != nil && dropper != nil)
	check("picker is inside the window",
		picker.X >= 0 && picker.Y >= 0 && picker.X+picker.W <= W && picker.Y+picker.H <= H)
	check("alpha slider is included and visible",
		alpha.Flags&kit.NFVisible != 0 && alpha.W > 0 && alpha.H > 0)
	check("picker paints its menu back",
		closeRGB(px(r, picker.X+picker.W/2, picker.Y+picker.H-4), menuBg, 4))
	check("picker draws its contents",
		ink(r, picker.X+2, picker.Y+2, picker.X+picker.W-2, picker.Y+picker.H-2, menuBg) > 2000)

	// the wheel: the center is unsaturated (v = the swatch's max channel)
	rad := min(area.W, area.H)/2 - 1
	cx, cy := area.X+area.W/2, area.Y+area.H/2
	center := px(r, cx, cy)
	v := int(0.9*255 + 0.5)
	cr := int(center >> 16 & 0xff)
	cg := int(center >> 8 & 0xff)
	cb := int(center & 0xff)
	check("wheel center is gray at the swatch value",
		abs(cr-cg) <= 3 && abs(cg-cb) <= 3 && abs(cr-v) <= 5)
	rightPx := px(r, cx+rad-8, cy)
	check("wheel right side is the blue-violet hue",
		rightPx>>16&0xff < rightPx&0xff && rightPx>>8&0xff < 80)

	// the value strip: bright hue at the top, black at the bottom
	top := px(r, strip.X+2, strip.Y+2)
	bot := px(r, strip.X+2, strip.Y+strip.H-4)
	check("value strip top is the bright hue",
		top>>16&0xff > 200 && top&0xff < 40)
	check("value strip bottom is black", closeRGB(bot, 0, 8))

	// sliders: S = 0.89 fills its middle, H = 0.05 does not, and alpha 0.65
	// fills past the middle but not past three quarters
	hpx := px(r, sl0.X+sl0.W/2, sl0.Y+3)
	spx := px(r, sl1.X+sl1.W/2, sl1.Y+3)
	check("saturation slider fills and hue slider does not", hpx != spx)
	ay := alpha.Y + 3
	al := px(r, alpha.X+alpha.W/2, ay)
	ar := px(r, alpha.X+alpha.W*3/4, ay)
	check("alpha slider is filled up to its value", al != ar)

	// the hex field shows the swatch color
	hexText := hex.Text
	hc, ok := kit.ParseHex(hexText, 1)
	swc := sw.ColorValue()
	check("hex field is '#RRGGBB' of the swatch",
		ok && len(hexText) == 7 && hexText[0] == '#' &&
			abs(int(hc[0]*255+0.5)-int(swc[0]*255+0.5)) <= 1 &&
			abs(int(hc[1]*255+0.5)-int(swc[1]*255+0.5)) <= 1 &&
			abs(int(hc[2]*255+0.5)-int(swc[2]*255+0.5)) <= 1)
	fmt.Printf("  picker=%d,%d,%d,%d area=%d,%d,%d,%d hex=%q\n",
		picker.X, picker.Y, picker.W, picker.H, area.X, area.Y, area.W, area.H, hexText)
	fmt.Printf("  wheel center=%08x right=%08x strip top=%08x bottom=%08x alpha=%08x/%08x\n",
		center, rightPx, top, bot, al, ar)

	if *dump != "" {
		dumpPNG(win, *dump)
	}

	// the dropper samples the last frame, as the C does
	sx, sy := W-8, 8
	sample := px(r, sx, sy)
	check("dropper sample point is the region background",
		closeRGB(sample, regionBg, 6))
	ctx.Press(dropper.X+dropper.W/2, dropper.Y+dropper.H/2, 0)
	ctx.Release(dropper.X+dropper.W/2, dropper.Y+dropper.H/2, 0)
	check("dropper starts a modal", ctx.Modal != nil && ctx.Modal.Type() == "eyedropper")
	ctx.Press(sx, sy, 0)
	check("dropper modal ends after the pick", ctx.Modal == nil)
	picked := sw.ColorValue()
	sr := float32(int(sample>>16&0xff)) / 255
	sg := float32(int(sample>>8&0xff)) / 255
	sb := float32(int(sample&0xff)) / 255
	fmt.Printf("  sample=%d,%d pixel=%08x srgb=%.3f,%.3f,%.3f picked=%.3f,%.3f,%.3f,%.3f\n",
		sx, sy, sample, sr, sg, sb, picked[0], picked[1], picked[2], picked[3])
	check("dropper sets the swatch to the sampled pixel",
		absF(picked[0], sr) <= 1.5/255 && absF(picked[1], sg) <= 1.5/255 &&
			absF(picked[2], sb) <= 1.5/255)
	check("dropper keeps the picker alpha", absF(picked[3], 0.65) <= 1e-6)

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("live frames=%d popups=%d\n", win.Frames(), ctx.PopupCount())
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func absF(a, b float32) float32 {
	d := a - b
	if d < 0 {
		return -d
	}
	return d
}
