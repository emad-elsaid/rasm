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
	"image/png"
	"log"
	"os"
	"time"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

func label(text string) *kit.Node {
	n := kit.NewNode("label")
	n.Text = text
	return n
}

func rgb(px uint32) (int, int, int) {
	return int((px >> 16) & 0xFF), int((px >> 8) & 0xFF), int(px & 0xFF)
}

func near(got uint32, want [4]uint8, tol int) bool {
	r, g, b := rgb(got)
	return abs(r-int(want[0])) <= tol && abs(g-int(want[1])) <= tol &&
		abs(b-int(want[2])) <= tol
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// blend is the raster's src-over blend at the source's alpha.
func blend(d, s [4]uint8) [4]uint8 {
	f := int(float32(s[3])/255*256 + 0.5)
	nf := 256 - f
	var o [4]uint8
	for i := 0; i < 3; i++ {
		o[i] = uint8((int(s[i])*f + int(d[i])*nf + 128) >> 8)
	}
	o[3] = 255
	return o
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func main() {
	timeout := flag.Duration("timeout", 6*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	kit.SetAnimations(false)
	kit.SetTheme("dark")

	root := kit.NewNode("column")
	root.Padding = 14
	ctx := kit.NewContext(root)

	root.Add(label("Multi-line textarea (Blender text box look)"))

	code := `package main

func main() {
    msg := "hello, bui"
    for i := 0; i < 3; i++ {
        println(msg, i)
    }
}`
	ta1 := kit.NewNode("textarea")
	ta1.SetTextValue(code)
	ta1.SetRows(10)
	root.Add(ta1)
	textarea.TextareaSetSpans(ta1, []textarea.TextSpan{{
		Start: 13, End: 17,
		Fg: [4]float32{0.95, 0.60, 0.25, 1}, HasFg: true,
	}})

	root.Add(label("Focused area: four leading spaces selected"))

	second := "first line\n    selected text\nlast line"
	ta2 := kit.NewNode("textarea")
	textarea.TextareaSetText(ta2, second)
	ta2.SetRows(4)
	root.Add(ta2)
	// the four spaces of line 2 are the selection; the caret sits at its end
	textarea.TextareaSetSelection(ta2, 11, 15)
	ctx.FocusNode(ta2)

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	const W, H = 720, 480
	win, err := kit.NewWindow("BUI Go textarea demo", ctx, W, H)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.Show()
	win.RenderNow()

	r := win.Raster()
	theme := kit.ActiveTheme()
	pad := kit.Pad()
	lh := int(0.8*float32(kit.Unit()) + 0.5)
	x0 := ta2.X + pad
	y1 := ta2.Y + pad/2 + lh
	selWant := blend(theme.Textfield.InnerSel, theme.Selection)

	bgX, bgY := ta2.X+40, ta2.Y+pad/2+3*lh+8
	selX := x0 + int(win.Renderer().TextWidth("  ", false))
	selY := y1 + lh/2
	caretX := x0 + int(win.Renderer().TextWidth("    ", false))
	caretY := y1 + 3

	checks := []struct {
		name string
		x, y int
		want [4]uint8
		tol  int
	}{
		{"focused background", bgX, bgY, theme.Textfield.InnerSel, 0},
		{"selection", selX, selY, selWant, 1},
		{"caret", caretX, caretY, theme.Cursor, 0},
	}
	ok := true
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	fmt.Printf("ta1=%d,%d,%d,%d ta2=%d,%d,%d,%d\n",
		ta1.X, ta1.Y, ta1.W, ta1.H, ta2.X, ta2.Y, ta2.W, ta2.H)
	for _, c := range checks {
		px := pixel(r, c.x, c.y)
		pass := near(px, c.want, c.tol)
		ok = ok && pass
		fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			c.name, c.x, c.y, px&0xFFFFFF, c.want[0], c.want[1], c.want[2], pass)
	}

	// text ink on the selected line: bright pixels past the selection
	bright := 0
	tx0 := x0 + int(win.Renderer().TextWidth("    ", false))
	for y := y1; y < y1+lh; y++ {
		for x := tx0; x < ta2.X+ta2.W-pad; x++ {
			pr, pg, pb := rgb(pixel(r, x, y))
			if pr >= 200 && pg >= 200 && pb >= 200 {
				bright++
			}
		}
	}
	textPass := bright > 10
	ok = ok && textPass
	fmt.Printf("check %-18s bright=%d pass=%v\n", "text ink", bright, textPass)

	// the orange "func" span on the first area
	span := 0
	sy := ta1.Y + pad/2 + 2*lh
	for y := sy; y < sy+lh; y++ {
		for x := ta1.X + pad; x < ta1.X+pad+int(win.Renderer().TextWidth("func", false)); x++ {
			pr, pg, pb := rgb(pixel(r, x, y))
			if pr > 170 && pg > 70 && pg < 210 && pb < 120 {
				span++
			}
		}
	}
	spanPass := span > 5
	ok = ok && spanPass
	fmt.Printf("check %-18s orange pixels=%d pass=%v\n", "span foreground", span, spanPass)

	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, r.Image()); err != nil {
			log.Fatal(err)
		}
		f.Close()
		fmt.Println("wrote", *dump)
	}
	if !ok {
		os.Exit(2)
	}
	if *timeout > 0 {
		fmt.Println("window open: capture with 'import -window', timeout", *timeout)
		win.RunFor(*timeout)
	}
}
