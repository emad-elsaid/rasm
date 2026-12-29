// SPDX-License-Identifier: GPL-3.0-or-later

// Color demo: a swatch opens the color picker popup in a real X11
// window, with the alpha slider, hex field and dropper, then numeric
// pixel checks and a PNG dump.

package main

import (
	"fmt"
	"log"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func picker(timeout time.Duration, dump string) {
	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)
	menu.Bind(ctx)
	ctx.SetAnimations(false)

	root.Add(rasm.Init(&text.Text{String: "Color picker: click the swatch to open the HSV wheel popup"}))

	line := rasm.Init(&row.Row{})
	sw := &swatch.Swatch{Color: colors.Color{0.9, 0.35, 0.1, 0.65}}
	line.Add(sw)
	line.SetItem(sw, flex.Item{})
	line.Add(rasm.Init(&text.Text{String: "swatch with alpha 0.65"}))
	root.Add(line)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}

	win, err := host.NewWindow("Rasm color picker demo", ctx, 640, 520)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()

	win.SetCallbacks(rasm.WindowCallbacks{OnClose: func(any, rasm.HostWindow) bool { return true }})
	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	W, H := win.Size()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		demoutil.Handle(win), W, H, win.Renderer().Scale(), win.Renderer().Unit())

	picker := openPicker(ctx, sw)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	checkPicker(win, picker, sw)

	if dump != "" {
		demoutil.DumpPNG(win, dump)
	}

	checkDropper(win, ctx, sw, &picker.Dropper)

	if err := win.RunFor(timeout); err != nil {
		log.Print(err)
	}

	fmt.Printf("live frames=%d popups=%d\n", win.Frames(), ctx.Popups.Len())
}

func openPicker(ctx *rasm.Context, sw *swatch.Swatch) *colorpicker.ColorPicker {
	ctx.Press(sw.Box().X+sw.Box().W/2, sw.Box().Y+sw.Box().H/2, 0)
	ctx.Release(sw.Box().X+sw.Box().W/2, sw.Box().Y+sw.Box().H/2, 0)
	demoutil.Check("swatch click opens one popup", ctx.Popups.Len() == 1)

	picker := rasm.As[*colorpicker.ColorPicker](ctx.Popups.At(0))
	demoutil.Check("popup is the color picker", picker != nil)

	return picker
}

func checkPicker(win rasm.HostWindow, picker *colorpicker.ColorPicker, sw *swatch.Swatch) {
	W, H := win.Size()
	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()
	menuBg := demoutil.ARGB(theme.MenuBack.Inner)

	area, strip := &picker.Area, &picker.Strip
	sl0, sl1 := &picker.Sliders[0], &picker.Sliders[1]
	alpha, hex := picker.AlphaSlider, &picker.Hex

	demoutil.Check("all picker parts exist",
		area.Mode == hsvcontrol.Circle && strip.Mode == hsvcontrol.ValueStrip &&
			alpha != nil && picker.Child(7) == hex && picker.Child(8) == &picker.Dropper)
	demoutil.Check(
		"picker is inside the window",
		picker.Box().X >= 0 && picker.Box().Y >= 0 && picker.Box().X+picker.Box().W <= W &&
			picker.Box().Y+picker.Box().H <= H,
	)
	demoutil.Check("alpha slider is included and visible",
		alpha.Visible() && alpha.Box().W > 0 && alpha.Box().H > 0)

	demoutil.Check("picker paints its menu back",
		demoutil.CloseRGB(demoutil.Px(r, picker.Box().X+picker.Box().W/2, picker.Box().Y+picker.Box().H-4), menuBg, 4))
	demoutil.Check(
		"picker draws its contents",
		demoutil.Ink(
			r,
			picker.Box().X+2,
			picker.Box().Y+2,
			picker.Box().X+picker.Box().W-2,
			picker.Box().Y+picker.Box().H-2,
			menuBg,
		) > 2000,
	)

	center, rightPx, top, bot := checkWheel(r, area, strip)
	al, ar := checkSliders(r, sl0, sl1, alpha)

	checkHex(hex, sw)
	fmt.Printf(
		"  picker=%d,%d,%d,%d area=%d,%d,%d,%d hex=%q\n",
		picker.Box().X,
		picker.Box().Y,
		picker.Box().W,
		picker.Box().H,
		area.Box().X,
		area.Box().Y,
		area.Box().W,
		area.Box().H,
		hex.Text,
	)
	fmt.Printf("  wheel center=%08x right=%08x strip top=%08x bottom=%08x alpha=%08x/%08x\n",
		center, rightPx, top, bot, al, ar)
}

func checkWheel(
	r *gpu.Raster,
	area *hsvcontrol.HSVControl,
	strip *hsvcontrol.HSVControl,
) (wheelCenter, wheelRight, stripTop, stripBottom uint32) {
	// the wheel: the center is unsaturated (v = the swatch's max channel)
	rad := min(area.Box().W, area.Box().H)/2 - 1
	cx, cy := area.Box().X+area.Box().W/2, area.Box().Y+area.Box().H/2
	center := demoutil.Px(r, cx, cy)
	v := int(0.9*255 + 0.5)
	cr, cg, cb := demoutil.RGB(center)
	demoutil.Check("wheel center is gray at the swatch value",
		scalar.AbsInt(cr-cg) <= 3 && scalar.AbsInt(cg-cb) <= 3 && scalar.AbsInt(cr-v) <= 5)

	rightPx := demoutil.Px(r, cx+rad-8, cy)
	demoutil.Check("wheel right side is the blue-violet hue",
		rightPx>>16&0xff < rightPx&0xff && rightPx>>8&0xff < 80)

	// the value strip: bright hue at the top, black at the bottom
	top := demoutil.Px(r, strip.Box().X+2, strip.Box().Y+2)
	bot := demoutil.Px(r, strip.Box().X+2, strip.Box().Y+strip.Box().H-4)

	demoutil.Check("value strip top is the bright hue",
		top>>16&0xff > 200 && top&0xff < 40)
	demoutil.Check("value strip bottom is black", demoutil.CloseRGB(bot, 0, 8))

	return center, rightPx, top, bot
}

func checkSliders(r *gpu.Raster, sl0, sl1, alpha *slider.Slider) (alphaLeft, alphaRight uint32) {
	hpx := demoutil.Px(r, sl0.Box().X+sl0.Box().W/2, sl0.Box().Y+3)
	spx := demoutil.Px(r, sl1.Box().X+sl1.Box().W/2, sl1.Box().Y+3)
	demoutil.Check("saturation slider fills and hue slider does not", hpx != spx)

	ay := alpha.Box().Y + 3
	al := demoutil.Px(r, alpha.Box().X+alpha.Box().W/2, ay)
	ar := demoutil.Px(r, alpha.Box().X+alpha.Box().W*3/4, ay)
	demoutil.Check("alpha slider is filled up to its value", al != ar)

	return al, ar
}

func checkHex(hex *textfield.TextField, sw *swatch.Swatch) {
	hexText := hex.Text
	hc, ok := colors.ParseHex(hexText, 1)
	swc := sw.ColorValue()
	demoutil.Check("hex field is '#RRGGBB' of the swatch",
		ok && len(hexText) == 7 && hexText[0] == '#' &&
			scalar.AbsInt(int(hc[0]*255+0.5)-int(swc[0]*255+0.5)) <= 1 &&
			scalar.AbsInt(int(hc[1]*255+0.5)-int(swc[1]*255+0.5)) <= 1 &&
			scalar.AbsInt(int(hc[2]*255+0.5)-int(swc[2]*255+0.5)) <= 1)
}

func checkDropper(win rasm.HostWindow, ctx *rasm.Context, sw *swatch.Swatch, dropper *button.Button) {
	W, _ := win.Size()
	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()
	regionBg := demoutil.ARGB(theme.RegionBg)

	// The dropper samples the last frame.
	sx, sy := W-8, 8
	sample := demoutil.Px(r, sx, sy)
	demoutil.Check("dropper sample point is the region background",
		demoutil.CloseRGB(sample, regionBg, 6))

	ctx.Press(dropper.Box().X+dropper.Box().W/2, dropper.Box().Y+dropper.Box().H/2, 0)
	ctx.Release(dropper.Box().X+dropper.Box().W/2, dropper.Box().Y+dropper.Box().H/2, 0)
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
}

func absF(a, b float32) float32 {
	d := a - b
	if d < 0 {
		return -d
	}

	return d
}
