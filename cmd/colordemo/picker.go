// Color demo: a swatch opens the color picker popup in a real X11
// window, with the alpha slider, hex field and dropper, then numeric
// pixel checks and a PNG dump.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
)

func ink(r *gpu.Raster, x0, y0, x1, y1 int, bg uint32) int {
	n := 0
	for y := max(0, y0); y < min(y1, r.Height()); y++ {
		for x := max(0, x0); x < min(x1, r.Width()); x++ {
			if demoutil.Px(r, x, y) != bg {
				n++
			}
		}
	}
	return n
}

func picker(timeout time.Duration, dump string) {
	root := kit.NewColumn()
	ctx := kit.NewContext(root)
	ctx.ContextMenuOpener = menus.OpenMenu
	kit.SetAnimations(false)

	root.Add(demoutil.Label("Color picker: click the swatch to open the HSV wheel popup"))
	row := kit.NewRow()
	sw := colorpicker.NewSwatch()
	sw.Weight = 0
	sw.Color = [4]float32{0.9, 0.35, 0.1, 0.65}
	row.Add(sw)
	row.Add(demoutil.Label("swatch with alpha 0.65"))
	root.Add(row)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := host.NewWindow("BUI Go color picker demo", ctx, 640, 520)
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
	demoutil.Check("swatch click opens one popup", ctx.PopupCount() == 1)
	picker := ctx.Popup(0)
	demoutil.Check("popup is the color picker", picker != nil && picker.Type() == "picker")
	win.RenderNow()

	r := win.Raster()
	theme := kit.ActiveTheme()
	regionBg := demoutil.ARGB(theme.RegionBg)
	menuBg := demoutil.ARGB(theme.MenuBack.Inner)

	area := colorpicker.PickerPart(picker, "area")
	strip := colorpicker.PickerPart(picker, "strip")
	sl0 := colorpicker.PickerPart(picker, "slider0")
	sl1 := colorpicker.PickerPart(picker, "slider1")
	alpha := colorpicker.PickerPart(picker, "alpha")
	hex := colorpicker.PickerPart(picker, "hex")
	dropper := colorpicker.PickerPart(picker, "dropper")
	demoutil.Check("all picker parts exist",
		area != nil && strip != nil && sl0 != nil && sl1 != nil &&
			alpha != nil && hex != nil && dropper != nil)
	demoutil.Check("picker is inside the window",
		picker.X >= 0 && picker.Y >= 0 && picker.X+picker.W <= W && picker.Y+picker.H <= H)
	demoutil.Check("alpha slider is included and visible",
		alpha.Flags&kit.NFVisible != 0 && alpha.W > 0 && alpha.H > 0)
	demoutil.Check("picker paints its menu back",
		demoutil.CloseRGB(demoutil.Px(r, picker.X+picker.W/2, picker.Y+picker.H-4), menuBg, 4))
	demoutil.Check("picker draws its contents",
		ink(r, picker.X+2, picker.Y+2, picker.X+picker.W-2, picker.Y+picker.H-2, menuBg) > 2000)

	// the wheel: the center is unsaturated (v = the swatch's max channel)
	rad := min(area.W, area.H)/2 - 1
	cx, cy := area.X+area.W/2, area.Y+area.H/2
	center := demoutil.Px(r, cx, cy)
	v := int(0.9*255 + 0.5)
	cr := int(center >> 16 & 0xff)
	cg := int(center >> 8 & 0xff)
	cb := int(center & 0xff)
	demoutil.Check("wheel center is gray at the swatch value",
		demoutil.Abs(cr-cg) <= 3 && demoutil.Abs(cg-cb) <= 3 && demoutil.Abs(cr-v) <= 5)
	rightPx := demoutil.Px(r, cx+rad-8, cy)
	demoutil.Check("wheel right side is the blue-violet hue",
		rightPx>>16&0xff < rightPx&0xff && rightPx>>8&0xff < 80)

	// the value strip: bright hue at the top, black at the bottom
	top := demoutil.Px(r, strip.X+2, strip.Y+2)
	bot := demoutil.Px(r, strip.X+2, strip.Y+strip.H-4)
	demoutil.Check("value strip top is the bright hue",
		top>>16&0xff > 200 && top&0xff < 40)
	demoutil.Check("value strip bottom is black", demoutil.CloseRGB(bot, 0, 8))

	// sliders: S = 0.89 fills its middle, H = 0.05 does not, and alpha 0.65
	// fills past the middle but not past three quarters
	hpx := demoutil.Px(r, sl0.X+sl0.W/2, sl0.Y+3)
	spx := demoutil.Px(r, sl1.X+sl1.W/2, sl1.Y+3)
	demoutil.Check("saturation slider fills and hue slider does not", hpx != spx)
	ay := alpha.Y + 3
	al := demoutil.Px(r, alpha.X+alpha.W/2, ay)
	ar := demoutil.Px(r, alpha.X+alpha.W*3/4, ay)
	demoutil.Check("alpha slider is filled up to its value", al != ar)

	// the hex field shows the swatch color
	hexText := hex.Text
	hc, ok := kit.ParseHex(hexText, 1)
	swc := sw.ColorValue()
	demoutil.Check("hex field is '#RRGGBB' of the swatch",
		ok && len(hexText) == 7 && hexText[0] == '#' &&
			demoutil.Abs(int(hc[0]*255+0.5)-int(swc[0]*255+0.5)) <= 1 &&
			demoutil.Abs(int(hc[1]*255+0.5)-int(swc[1]*255+0.5)) <= 1 &&
			demoutil.Abs(int(hc[2]*255+0.5)-int(swc[2]*255+0.5)) <= 1)
	fmt.Printf("  picker=%d,%d,%d,%d area=%d,%d,%d,%d hex=%q\n",
		picker.X, picker.Y, picker.W, picker.H, area.X, area.Y, area.W, area.H, hexText)
	fmt.Printf("  wheel center=%08x right=%08x strip top=%08x bottom=%08x alpha=%08x/%08x\n",
		center, rightPx, top, bot, al, ar)

	if dump != "" {
		demoutil.DumpPNG(win, dump)
	}

	// the dropper samples the last frame, as the C does
	sx, sy := W-8, 8
	sample := demoutil.Px(r, sx, sy)
	demoutil.Check("dropper sample point is the region background",
		demoutil.CloseRGB(sample, regionBg, 6))
	ctx.Press(dropper.X+dropper.W/2, dropper.Y+dropper.H/2, 0)
	ctx.Release(dropper.X+dropper.W/2, dropper.Y+dropper.H/2, 0)
	demoutil.Check("dropper starts a modal", ctx.Modal != nil && ctx.Modal.Type() == "eyedropper")
	ctx.Press(sx, sy, 0)
	demoutil.Check("dropper modal ends after the pick", ctx.Modal == nil)
	picked := sw.ColorValue()
	sr := float32(int(sample>>16&0xff)) / 255
	sg := float32(int(sample>>8&0xff)) / 255
	sb := float32(int(sample&0xff)) / 255
	fmt.Printf("  sample=%d,%d pixel=%08x srgb=%.3f,%.3f,%.3f picked=%.3f,%.3f,%.3f,%.3f\n",
		sx, sy, sample, sr, sg, sb, picked[0], picked[1], picked[2], picked[3])
	demoutil.Check("dropper sets the swatch to the sampled pixel",
		absF(picked[0], sr) <= 1.5/255 && absF(picked[1], sg) <= 1.5/255 &&
			absF(picked[2], sb) <= 1.5/255)
	demoutil.Check("dropper keeps the picker alpha", absF(picked[3], 0.65) <= 1e-6)

	if timeout > 0 {
		win.RunFor(timeout)
	} else {
		win.Run()
	}
	fmt.Printf("live frames=%d popups=%d\n", win.Frames(), ctx.PopupCount())
}

func absF(a, b float32) float32 {
	d := a - b
	if d < 0 {
		return -d
	}
	return d
}
