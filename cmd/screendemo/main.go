// Screen demo: a real screen with two areas (a split), headers, a
// sidebar with category tabs, a hidden footer and a draggable edge, in
// a live X11 window. Writes the rendered raster to -dump, checks key
// pixels and reports the area geometry.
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
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	panelw "github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/separator"
	sidebarw "github.com/emad-elsaid/rasm/widgets/sidebar"
)

type scene struct {
	screen  *screen.Screen
	left    *area.Area
	right   *area.Area
	hdrL    *areaheader.Areaheader
	hdrR    *areaheader.Areaheader
	mainL   *label.Label
	mainR   *label.Label
	footer  *label.Label
	sidebar *sidebarw.Sidebar
	editor  *area.Area
}

func header(name string) *areaheader.Areaheader {
	h := areaheader.New(areaheader.Opt{})
	b := button.New(name, button.Opt{})

	b.Weight = 0

	sep := separator.New(separator.Opt{})

	sep.Weight = 1 // a header spacer shares the spare width

	o := button.New("Options", button.Opt{})

	o.Weight = 0

	h.Add(b)
	h.Add(sep)
	h.Add(o)

	return h
}

func panel(name, category string) *panelw.Panel {
	p := panelw.New("", panelw.Opt{})

	p.Text = name
	p.Category = category

	return p
}

func buildScene() *scene {
	s := &scene{}

	s.screen = screen.New(screen.Opt{})
	s.editor = area.New("3D Viewport", nil, area.Opt{})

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
	s.footer = label.New("Status: ready", label.Opt{})
	screen.RegionSetName(s.footer, "footer")
	screen.RegionSetSide(s.footer, "bottom")

	if !s.left.Add(s.footer) {
		log.Fatal("cannot add the footer")
	}

	screen.RegionSetHidden(s.footer, true)

	s.mainL = label.New("3D Viewport", label.Opt{})
	if !s.left.Add(s.mainL) {
		log.Fatal("cannot add the main region")
	}

	s.addSidebar()

	return s
}

func (s *scene) addSidebar() {
	// the right area's sidebar with two categories
	s.sidebar = sidebarw.New(sidebarw.Opt{})
	if !s.right.Add(s.sidebar) {
		log.Fatal("cannot add the sidebar")
	}

	item := panel("Transform", "Item")
	item.Body.Add(label.New("Location", label.Opt{}))
	item.Body.Add(label.New("Rotation", label.Opt{}))
	item.Body.Add(label.New("Scale", label.Opt{}))

	tool := panel("Snap", "Tool")
	tool.Body.Add(label.New("Increment", label.Opt{}))
	tool.Body.Add(label.New("Absolute Grid", label.Opt{}))
	s.sidebar.Add(item)
	s.sidebar.Add(tool)

	s.mainR = label.New("Properties", label.Opt{})
	if !s.right.Add(s.mainR) {
		log.Fatal("cannot add the main region")
	}
}

func rectOf(w rasm.Widget) rasm.Rect {
	n := w.BaseWidget()

	return rasm.R(n.X, n.Y, n.W, n.H)
}

const W, H = 900, 560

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

	divider := rectOf(s.right).Xmin - 2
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

	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	fmt.Printf("areas left=%v right=%v\n", left0, right0)
	fmt.Printf("headers left=%v right=%v\n", rectOf(s.hdrL), rectOf(s.hdrR))
	fmt.Printf("sidebar=%v mainL=%v mainR=%v footer=%v\n", rectOf(s.sidebar),
		rectOf(s.mainL), rectOf(s.mainR), rectOf(s.footer))

	ok := true
	check := func(name string, x, y int, want [4]uint8, tol int) {
		px := demoutil.Px(r, x, y)
		pass := demoutil.Near(px, want, tol)

		ok = ok && pass
		fmt.Printf("check %-16s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			name, x, y, px&0xFFFFFF, want[0], want[1], want[2], pass)
	}
	check("left header", s.hdrL.X+s.hdrL.W-8, s.hdrL.Y+2, theme.AreaHeader, 2)
	check("right header", s.hdrR.X+s.hdrR.W-8, s.hdrR.Y+2, theme.AreaHeader, 2)
	check("main region", s.mainL.X+20, s.mainL.Y+s.mainL.H-20, theme.RegionBg, 2)
	check("divider", divider, H/2, theme.EditorBorder, 2)
	check("sidebar tabs", s.sidebar.X+s.sidebar.W-2, s.sidebar.Y+4, theme.TabsBg, 2)

	if s.sidebar.Kids[0].W > 0 {
		p := rectOf(s.sidebar.Kids[0])
		check("panel header", p.Xmin+p.W()/2, p.Ymin+4, theme.PanelHeader, 3)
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
	moved := left1.W() > left0.W()
	fmt.Printf("edge drag: left %v -> %v moved=%v\n", left0, left1, moved)

	want := win.Renderer().ThemeSnapshot().EditorBorder
	px := demoutil.Px(win.Raster(), divider+70, winY)
	pass := demoutil.Near(px, want, 2)
	fmt.Printf("check %-16s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"divider moved", divider+70, winY, px&0xFFFFFF, want[0], want[1], want[2], pass)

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
	ctx.Key("", "space", rasm.Ctrl)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	maximized := !s.left.Visible() && rectOf(s.right) == rasm.R(0, 0, W, H)
	fmt.Printf("maximize: right=%v leftvisible=%v pass=%v\n", rectOf(s.right),
		s.left.Visible(), maximized)

	ctx.Key("", "space", rasm.Ctrl)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	restored := s.left.Visible() && rectOf(s.left) == left0
	fmt.Printf("restore: left=%v pass=%v\n", rectOf(s.left), restored)

	return maximized && restored
}

// shortLayout is the screen's saved layout, trimmed for the log.
func shortLayout(s *scene) string {
	l := s.screen.Layout()
	if len(l) > 240 {
		return l[:240] + "..."
	}

	return l
}
