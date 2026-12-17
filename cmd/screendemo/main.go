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

	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	panelw "github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
)

type scene struct {
	screen  *kit.Node
	left    *kit.Node
	right   *kit.Node
	hdrL    *kit.Node
	hdrR    *kit.Node
	mainL   *kit.Node
	mainR   *kit.Node
	footer  *kit.Node
	sidebar *kit.Node
	editor  *kit.Node
}

func header(name string) *kit.Node {
	h := screen.NewAreaheader().BaseWidget()
	b := controls.NewButton().BaseWidget()
	b.Text = name
	b.Weight = 0
	sep := kit.NewSeparator().BaseWidget()
	sep.Weight = 1 // a header spacer shares the spare width
	o := controls.NewButton().BaseWidget()
	o.Text = "Options"
	o.Weight = 0

	h.Add(b)
	h.Add(sep)
	h.Add(o)

	return h
}

func panel(name, category string) *kit.Node {
	p := panelw.NewPanel().BaseWidget()
	p.Text = name
	p.Category = category

	return p
}

func buildScene() *scene {
	s := &scene{}
	s.screen = screen.NewScreen().BaseWidget()
	s.editor = screen.NewArea("3D Viewport").BaseWidget()
	if !s.screen.Add(s.editor) {
		log.Fatal("cannot add the first area")
	}

	// the split: the original area keeps the left part
	s.right = screen.AreaSplit(s.editor, screen.AxisV, 0.55)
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
	s.footer = demoutil.Label("Status: ready")
	screen.RegionSetName(s.footer, "footer")
	screen.RegionSetSide(s.footer, "bottom")
	if !s.left.Add(s.footer) {
		log.Fatal("cannot add the footer")
	}
	screen.RegionSetHidden(s.footer, true)
	s.mainL = demoutil.Label("3D Viewport")
	if !s.left.Add(s.mainL) {
		log.Fatal("cannot add the main region")
	}

	s.addSidebar()

	return s
}

func (s *scene) addSidebar() {
	// the right area's sidebar with two categories
	s.sidebar = screen.NewSidebar().BaseWidget()
	if !s.right.Add(s.sidebar) {
		log.Fatal("cannot add the sidebar")
	}
	item := panel("Transform", "Item")
	item.Body.Add(demoutil.Label("Location"))
	item.Body.Add(demoutil.Label("Rotation"))
	item.Body.Add(demoutil.Label("Scale"))

	tool := panel("Snap", "Tool")
	tool.Body.Add(demoutil.Label("Increment"))
	tool.Body.Add(demoutil.Label("Absolute Grid"))
	s.sidebar.Add(item)
	s.sidebar.Add(tool)

	s.mainR = demoutil.Label("Properties")
	if !s.right.Add(s.mainR) {
		log.Fatal("cannot add the main region")
	}
}

func rectOf(n *kit.Node) kit.Rect {
	return kit.R(n.X, n.Y, n.W, n.H)
}

const W, H = 900, 560

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	kit.SetAnimations(false)
	kit.SetScale(1)
	s := buildScene()
	ctx := kit.NewContext(s.screen)
	ctx.ContextMenuOpener = menus.OpenMenu

	if !host.Supported() {
		log.Print("no X11 display (set DISPLAY)")

		return 1
	}
	win, err := host.NewWindow("BUI Go screen demo", ctx, W, H)
	if err != nil {
		log.Print("cannot open an X11 window")

		return 1
	}
	defer win.Free()
	win.Show()
	win.RenderNow()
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
		win.RunFor(timeout)
	}

	return 0
}

func (s *scene) checkPixels(win kit.HostWindow, divider int) bool {
	r := win.Raster()
	theme := kit.ActiveTheme()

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

func (s *scene) checkDrag(win kit.HostWindow, ctx *kit.Context, divider int) bool {
	left0 := rectOf(s.left)
	// the draggable edge: press the divider, drag it 70 px, release
	winY := H / 2
	ctx.Press(divider, winY, 0)
	ctx.Motion(divider+70, winY, 0)
	ctx.Release(divider+70, winY, 0)
	win.RenderNow()

	left1 := rectOf(s.left)
	moved := left1.W() > left0.W()
	fmt.Printf("edge drag: left %v -> %v moved=%v\n", left0, left1, moved)
	want := kit.ActiveTheme().EditorBorder
	px := demoutil.Px(win.Raster(), divider+70, winY)
	pass := demoutil.Near(px, want, 2)
	fmt.Printf("check %-16s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
		"divider moved", divider+70, winY, px&0xFFFFFF, want[0], want[1], want[2], pass)

	// drag it back
	ctx.Press(divider+70, winY, 0)
	ctx.Motion(divider, winY, 0)
	ctx.Release(divider, winY, 0)
	win.RenderNow()
	back := rectOf(s.left) == left0
	fmt.Printf("edge back: left=%v restored=%v\n", rectOf(s.left), back)

	return moved && pass && back
}

func (s *scene) checkMaximize(win kit.HostWindow, ctx *kit.Context, divider int) bool {
	left0 := rectOf(s.left)
	winY := H / 2
	ctx.Motion(divider+40, winY, 0)
	ctx.Key("", "space", kit.Ctrl)
	win.RenderNow()
	maximized := !s.left.Visible() && rectOf(s.right) == kit.R(0, 0, W, H)
	fmt.Printf("maximize: right=%v leftvisible=%v pass=%v\n", rectOf(s.right),
		s.left.Visible(), maximized)

	ctx.Key("", "space", kit.Ctrl)
	win.RenderNow()
	restored := s.left.Visible() && rectOf(s.left) == left0
	fmt.Printf("restore: left=%v pass=%v\n", rectOf(s.left), restored)

	return maximized && restored
}

// shortLayout is the screen's saved layout, trimmed for the log.
func shortLayout(s *scene) string {
	l := screen.ScreenLayout(s.screen)
	if len(l) > 240 {
		return l[:240] + "..."
	}

	return l
}
