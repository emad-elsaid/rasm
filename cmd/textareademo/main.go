// SPDX-License-Identifier: GPL-3.0-or-later

// Command textareademo checks text, caret and selection pixels in two X11 text areas.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

const W, H = 720, 480

// blend is the raster's src-over blend at the source's alpha.
func blend(d, s color.NRGBA) color.NRGBA {
	f := uint16(float32(s.A)/255*256 + 0.5)
	nf := 256 - f

	mix := func(x, y uint8) uint8 {
		return uint8((uint16(x)*f + uint16(y)*nf + 128) >> 8)
	}

	return color.NRGBA{mix(s.R, d.R), mix(s.G, d.G), mix(s.B, d.B), 255}
}

func main() {
	timeout := flag.Duration("timeout", 6*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")

	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	ctx, ta1, ta2 := buildTextAreas()
	ctx.SetAnimations(false)

	if !host.Supported() {
		log.Print("no X11 display (set DISPLAY)")

		return 1
	}

	win, err := host.NewWindow("Rasm textarea demo", ctx, W, H)
	if err != nil {
		log.Print("cannot open an X11 window")

		return 1
	}
	defer win.Free()

	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", demoutil.Handle(win), W, H, win.Frames())
	fmt.Printf("ta1=%d,%d,%d,%d ta2=%d,%d,%d,%d\n",
		ta1.Box().X, ta1.Box().Y, ta1.Box().W, ta1.Box().H, ta2.Box().X, ta2.Box().Y, ta2.Box().W, ta2.Box().H)

	selectionOK := checkSelection(win, ta2)
	spanOK := checkSpan(win, ta1)

	if dump != "" {
		if err := demoutil.DumpRaster(win.Raster(), dump); err != nil {
			log.Print(err)

			return 1
		}

		fmt.Println("wrote", dump)
	}

	if !selectionOK || !spanOK {
		return 2
	}

	if timeout > 0 {
		fmt.Println("window open: capture with 'import -window', timeout", timeout)

		if err := win.RunFor(timeout); err != nil {
			log.Print(err)
		}
	}

	return 0
}

func buildTextAreas() (context *rasm.Context, editor, selection *textarea.Textarea) {
	root := rasm.Init(&column.Column{})

	root.Padding = 14

	ctx := rasm.NewContext(root)

	root.Add(rasm.Init(&text.Text{String: "Multi-line textarea (Blender text box look)"}))

	code := `package main

func main() {
    msg := "hello, rasm"
    for i := 0; i < 3; i++ {
        println(msg, i)
    }
}`
	ta1 := rasm.Init(&textarea.Textarea{Text: code, Rows: 10})
	root.Add(ta1)
	textarea.SetSpans(ta1, []textarea.TextSpan{{
		Start: 13, End: 17,
		Color: color.NRGBA{242, 153, 64, 255}, HasColor: true,
	}})

	root.Add(rasm.Init(&text.Text{String: "Focused area: four leading spaces selected"}))

	second := "first line\n    selected text\nlast line"
	ta2 := rasm.Init(&textarea.Textarea{Text: second, Rows: 4})
	root.Add(ta2)
	// the four spaces of line 2 are the selection; the caret sits at its end
	textarea.SetSelection(ta2, 11, 15)
	ctx.FocusNode(ta2)

	return ctx, ta1, ta2
}

func checkSelection(win rasm.HostWindow, ta2 *textarea.Textarea) bool {
	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()
	pad := rasm.Pad()
	lh := (ta2.Box().H - rasm.Unit()) / (ta2.Rows - 1)
	x0 := ta2.Box().X + pad
	y1 := ta2.Box().Y + (rasm.Unit()-lh+1)/2 + lh

	bgX, bgY := ta2.Box().X+40, y1+2*lh+lh/2
	selX := x0 + int(win.Renderer().TextWidth("  ", false))
	selY := y1 + lh/2
	caretX := x0 + int(win.Renderer().TextWidth("    ", false))
	caretY := y1 + 3

	background := func(y int) color.NRGBA {
		w := theme.Textfield
		if w.Shaded == 0 {
			return w.InnerSel
		}

		shade := int(w.Shadetop) + int(w.Shadedown-w.Shadetop)*(y-ta2.Box().Y)/ta2.Box().H

		return colors.Shade(w.InnerSel, shade)
	}
	selWant := blend(background(selY), theme.Selection)

	checks := []struct {
		name string
		x, y int
		want color.NRGBA
		tol  int
	}{
		{"focused background", bgX, bgY, background(bgY), 1},
		{"selection", selX, selY, selWant, 1},
		{"caret", caretX, caretY, theme.Cursor, 0},
	}
	ok := true

	for _, c := range checks {
		px := demoutil.Px(r, c.x, c.y)
		pass := demoutil.Near(px, c.want, c.tol)

		ok = ok && pass
		fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			c.name, c.x, c.y, px&0xFFFFFF, c.want.R, c.want.G, c.want.B, pass)
	}

	textPass := checkTextInk(win, ta2, caretX, y1, lh)

	return ok && textPass
}

func checkTextInk(win rasm.HostWindow, ta2 *textarea.Textarea, tx0, y1, lh int) bool {
	r := win.Raster()
	pad := rasm.Pad()
	// text ink on the selected line: bright pixels past the selection
	bright := 0

	for y := y1; y < y1+lh; y++ {
		for x := tx0; x < ta2.Box().X+ta2.Box().W-pad; x++ {
			pr, pg, pb := demoutil.RGB(demoutil.Px(r, x, y))
			if pr >= 200 && pg >= 200 && pb >= 200 {
				bright++
			}
		}
	}

	textPass := bright > 10
	fmt.Printf("check %-18s bright=%d pass=%v\n", "text ink", bright, textPass)

	return textPass
}

func checkSpan(win rasm.HostWindow, ta1 *textarea.Textarea) bool {
	r := win.Raster()
	pad := rasm.Pad()
	lh := (ta1.Box().H - rasm.Unit()) / (ta1.Rows - 1)
	// the orange "func" span on the first area
	span := 0

	sy := ta1.Box().Y + (rasm.Unit()-lh+1)/2 + 2*lh
	for y := sy; y < sy+lh; y++ {
		for x := ta1.Box().X + pad; x < ta1.Box().X+pad+int(win.Renderer().TextWidth("func", false)); x++ {
			pr, pg, pb := demoutil.RGB(demoutil.Px(r, x, y))
			if pr > 170 && pg > 70 && pg < 210 && pb < 120 {
				span++
			}
		}
	}

	spanPass := span > 5
	fmt.Printf("check %-18s orange pixels=%d pass=%v\n", "span foreground", span, spanPass)

	return spanPass
}
