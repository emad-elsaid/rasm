// Textarea demo: two multi-line text areas in a live X11 window, one
// with colored spans and one focused with a selection. Writes the
// rendered raster to -dump and checks background, text, caret and
// selection pixels.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

// blend is the raster's src-over blend at the source's alpha.
func blend(d, s [4]uint8) [4]uint8 {
	f := int(float32(s[3])/255*256 + 0.5)
	nf := 256 - f

	var o [4]uint8

	for i := range 3 {
		o[i] = uint8((int(s[i])*f + int(d[i])*nf + 128) >> 8)
	}

	o[3] = 255

	return o
}

const W, H = 720, 480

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

	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	fmt.Printf("ta1=%d,%d,%d,%d ta2=%d,%d,%d,%d\n",
		ta1.X, ta1.Y, ta1.W, ta1.H, ta2.X, ta2.Y, ta2.W, ta2.H)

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

func buildTextAreas() (*rasm.Context, *textarea.Textarea, *textarea.Textarea) {
	root := column.New(column.Opt{})

	root.Padding = 14

	ctx := rasm.NewContext(root)

	root.Add(label.New("Multi-line textarea (Blender text box look)", label.Opt{}))

	code := `package main

func main() {
    msg := "hello, rasm"
    for i := 0; i < 3; i++ {
        println(msg, i)
    }
}`
	ta1 := textarea.New(code, textarea.Opt{Rows: 10})
	root.Add(ta1)
	textarea.SetSpans(ta1, []textarea.TextSpan{{
		Start: 13, End: 17,
		Fg: [4]float32{0.95, 0.60, 0.25, 1}, HasFg: true,
	}})

	root.Add(label.New("Focused area: four leading spaces selected", label.Opt{}))

	second := "first line\n    selected text\nlast line"
	ta2 := textarea.New(second, textarea.Opt{Rows: 4})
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
	lh := (ta2.H - rasm.Unit()) / (ta2.Rows - 1)
	x0 := ta2.X + pad
	y1 := ta2.Y + (rasm.Unit()-lh+1)/2 + lh

	bgX, bgY := ta2.X+40, y1+2*lh+lh/2
	selX := x0 + int(win.Renderer().TextWidth("  ", false))
	selY := y1 + lh/2
	caretX := x0 + int(win.Renderer().TextWidth("    ", false))
	caretY := y1 + 3

	background := func(y int) [4]uint8 {
		w := theme.Textfield
		if w.Shaded == 0 {
			return w.InnerSel
		}

		shade := int(w.Shadetop) + int(w.Shadedown-w.Shadetop)*(y-ta2.Y)/ta2.H

		return rasm.ColorShade(w.InnerSel, shade)
	}
	selWant := blend(background(selY), theme.Selection)

	checks := []struct {
		name string
		x, y int
		want [4]uint8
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
			c.name, c.x, c.y, px&0xFFFFFF, c.want[0], c.want[1], c.want[2], pass)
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
		for x := tx0; x < ta2.X+ta2.W-pad; x++ {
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
	lh := (ta1.H - rasm.Unit()) / (ta1.Rows - 1)
	// the orange "func" span on the first area
	span := 0

	sy := ta1.Y + (rasm.Unit()-lh+1)/2 + 2*lh
	for y := sy; y < sy+lh; y++ {
		for x := ta1.X + pad; x < ta1.X+pad+int(win.Renderer().TextWidth("func", false)); x++ {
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
