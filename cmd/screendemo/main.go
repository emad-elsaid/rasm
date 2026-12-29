// SPDX-License-Identifier: GPL-3.0-or-later

// Command screendemo checks pixels and reports area geometry for a split X11 screen.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type scene struct {
	screen  *screen.Screen
	left    *area.Area
	right   *area.Area
	hdrL    *areaheader.Areaheader
	hdrR    *areaheader.Areaheader
	mainL   *text.Text
	mainR   *text.Text
	footer  *text.Text
	sidebar *sidebar.Sidebar
	editor  *area.Area
}

const W, H = 900, 560

func header(name string) *areaheader.Areaheader {
	h := rasm.Init(&areaheader.Areaheader{})
	b := rasm.Init(&button.Button{String: name})

	sep := rasm.Init(&separator.Separator{})

	o := rasm.Init(&button.Button{String: "Options"})

	h.Add(b)
	h.Add(sep)
	h.Add(o)

	return h
}

func newPanel(name, category string) *panel.Panel {
	p := rasm.Init(&panel.Panel{Title: text.Text{String: name}})

	p.Category = category

	return p
}

func buildScene() *scene {
	s := &scene{}

	s.screen = rasm.Init(&screen.Screen{})
	s.editor = rasm.Init(&area.Area{EditorName: "3D Viewport"})

	if !s.screen.Add(s.editor) {
		log.Fatal("cannot add the first area")
	}

	// the split: the original area keeps the left part
	s.right = screen.SplitArea(s.editor, screen.AxisV, 0.55)
	if s.right == nil {
		log.Fatal("cannot split the area")
	}

	s.left = s.editor

	s.hdrL = header("View")
	s.hdrR = header("Edit")

	if !s.left.Add(s.hdrL) || !s.right.Add(s.hdrR) {
		log.Fatal("cannot add the headers")
	}

	// a hidden footer: its edge tab shows at the bottom of the left area
	s.footer = rasm.Init(&text.Text{String: "Status: ready"})
	if !s.left.AddRegion(&area.Region{Content: s.footer, Type: area.RgnFooter, Hidden: true}) {
		log.Fatal("cannot add the footer")
	}

	s.mainL = rasm.Init(&text.Text{String: "3D Viewport"})
	if !s.left.Add(s.mainL) {
		log.Fatal("cannot add the main region")
	}

	s.addSidebar()

	return s
}

func (s *scene) addSidebar() {
	// the right area's sidebar with two categories
	s.sidebar = rasm.Init(&sidebar.Sidebar{})
	if !s.right.Add(s.sidebar) {
		log.Fatal("cannot add the sidebar")
	}

	item := newPanel("Transform", "Item")
	item.Body.Add(rasm.Init(&text.Text{String: "Location"}))
	item.Body.Add(rasm.Init(&text.Text{String: "Rotation"}))
	item.Body.Add(rasm.Init(&text.Text{String: "Scale"}))

	tool := newPanel("Snap", "Tool")
	tool.Body.Add(rasm.Init(&text.Text{String: "Increment"}))
	tool.Body.Add(rasm.Init(&text.Text{String: "Absolute Grid"}))
	s.sidebar.Add(item)
	s.sidebar.Add(tool)

	s.mainR = rasm.Init(&text.Text{String: "Properties"})
	if !s.right.Add(s.mainR) {
		log.Fatal("cannot add the main region")
	}
}

func rectOf(w rasm.Widget) image.Rectangle {
	n := w.BaseWidget()

	return n.Box().Pixels()
}

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")

	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	s := buildScene()
	ctx := rasm.NewContext(s.screen)
	ctx.SetAnimations(false)
	menu.Bind(ctx)

	if !host.Supported() {
		log.Print("no X11 display (set DISPLAY)")

		return 1
	}

	win, err := host.NewWindow("Rasm screen demo", ctx, W, H)
	if err != nil {
		log.Print("cannot open an X11 window")

		return 1
	}
	defer win.Free()

	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	divider := rectOf(s.right).Min.X - 2
	pixelsOK := s.checkPixels(win, divider)
	dragOK := s.checkDrag(win, ctx, divider)
	zoomOK := s.checkMaximize(win, ctx, divider)
	fmt.Printf("layout=%s\n", shortLayout(s))

	if dump != "" {
		if err := demoutil.DumpRaster(win.Raster(), dump); err != nil {
			log.Print(err)

			return 1
		}

		fmt.Println("wrote", dump)
	}

	if !pixelsOK || !dragOK || !zoomOK {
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

func (s *scene) checkPixels(win rasm.HostWindow, divider int) bool {
	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()

	left0, right0 := rectOf(s.left), rectOf(s.right)

	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", demoutil.Handle(win), W, H, win.Frames())
	fmt.Printf("areas left=%v right=%v\n", left0, right0)
	fmt.Printf("headers left=%v right=%v\n", rectOf(s.hdrL), rectOf(s.hdrR))
	fmt.Printf("sidebar=%v mainL=%v mainR=%v footer=%v\n", rectOf(s.sidebar),
		rectOf(s.mainL), rectOf(s.mainR), rectOf(s.footer))

	ok := true
	check := func(name string, x, y int, want color.NRGBA, tol int) {
		px := demoutil.Px(r, x, y)
		pass := demoutil.Near(px, want, tol)

		ok = ok && pass
		fmt.Printf("check %-16s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			name, x, y, px&0xFFFFFF, want.R, want.G, want.B, pass)
	}
	check("left header", s.hdrL.Box().X+s.hdrL.Box().W-8, s.hdrL.Box().Y+2, theme.AreaHeader, 2)
	check("right header", s.hdrR.Box().X+s.hdrR.Box().W-8, s.hdrR.Box().Y+2, theme.AreaHeader, 2)
	check("main region", s.mainL.Box().X+20, s.mainL.Box().Y+s.mainL.Box().H-20, theme.RegionBg, 2)
	check("divider", divider, H/2, theme.EditorBorder, 2)
	check("sidebar tabs", s.sidebar.Box().X+s.sidebar.Box().W-2, s.sidebar.Box().Y+4, theme.TabsBg, 2)

	if s.sidebar.ChildBase(0).Box().W > 0 {
		p := rectOf(s.sidebar.ChildBase(0))
		check("panel header", p.Min.X+p.Dx()/2, p.Min.Y+4, theme.PanelHeader, 3)
	}

	return ok
}

func (s *scene) checkDrag(win rasm.HostWindow, ctx *rasm.Context, divider int) bool {
	left0 := rectOf(s.left)
	// the draggable edge: press the divider, drag it 70 px, release
	winY := H / 2
	ctx.Press(divider, winY, 0)
	ctx.Motion(divider+70, winY, 0)
	ctx.Release(divider+70, winY, 0)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	left1 := rectOf(s.left)
	moved := left1.Dx() > left0.Dx()
	fmt.Printf("edge drag: left %v -> %v moved=%v\n", left0, left1, moved)

	want := win.Renderer().ThemeSnapshot().EditorBorder
	px := demoutil.Px(win.Raster(), divider+70, winY)
	pass := demoutil.Near(px, want, 2)
	fmt.Printf("check %-16s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"divider moved", divider+70, winY, px&0xFFFFFF, want.R, want.G, want.B, pass)

	// drag it back
	ctx.Press(divider+70, winY, 0)
	ctx.Motion(divider, winY, 0)
	ctx.Release(divider, winY, 0)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	back := rectOf(s.left) == left0
	fmt.Printf("edge back: left=%v restored=%v\n", rectOf(s.left), back)

	return moved && pass && back
}

func (s *scene) checkMaximize(win rasm.HostWindow, ctx *rasm.Context, divider int) bool {
	left0 := rectOf(s.left)
	winY := H / 2
	ctx.Motion(divider+40, winY, 0)
	ctx.Key("", "space", input.Ctrl)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	maximized := !s.left.Visible() && rectOf(s.right) == rasm.Pixels(0, 0, W, H)
	fmt.Printf("maximize: right=%v leftvisible=%v pass=%v\n", rectOf(s.right),
		s.left.Visible(), maximized)

	ctx.Key("", "space", input.Ctrl)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	restored := s.left.Visible() && rectOf(s.left) == left0
	fmt.Printf("restore: left=%v pass=%v\n", rectOf(s.left), restored)

	return maximized && restored
}

// shortLayout is the screen's saved layout, trimmed for the log.
func shortLayout(s *scene) string {
	l := s.screen.SaveLayout()
	if len(l) > 240 {
		return l[:240] + "..."
	}

	return l
}
