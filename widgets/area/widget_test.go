// SPDX-License-Identifier: GPL-3.0-or-later

package area

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type movingParent struct {
	rasm.Base
	rasm.Container

	move func()
}

type initializingChild struct {
	rasm.Base

	duringInit func()
}

func TestArea_Editor(t *testing.T) {
	t.Run("sidebar as main body", func(t *testing.T) {
		body := rasm.Init(&sidebar.Sidebar{})
		a := rasm.Init(&Area{EditorName: "Properties", Body: body})
		rd := rasm.NewRenderer()
		rasm.Layout(a, rd, rasm.Tight(400, 300)).At(rd, 0, 0)
		require.Same(t, body, a.RegionByName(RegionWindow))
		require.Nil(t, a.Region(RgnUI))
		require.Empty(t, RegionName(body))
		require.Equal(t, a.Box().LayoutRect, body.Box().LayoutRect)
	})

	header := rasm.Init(&text.Text{String: "header"})
	body := areaBody("body")
	sideContent := rasm.Init(
		&sidebar.Sidebar{Content: []rasm.Widget{rasm.Init(&panel.Panel{Title: text.Text{String: "Tools"}})}},
	)
	resized := [2]int{}
	side := &Region{
		Content:   sideContent,
		Size:      220,
		NoOverlap: true,
		Hotkey:    "n",
		Fixed:     true,
		MaxSize:   320,
		OnResize:  func(size int, hidden bool) { resized = [2]int{size, scalar.Btoi(hidden)} },
	}
	a := rasm.Init(&Area{
		EditorName: "3D Viewport", Body: body, Header: []rasm.Widget{header},
		Regions: []*Region{{Content: &text.Text{String: "footer"}, Type: RgnFooter, Hidden: true}, side},
	})
	require.Same(t, side, rgnOf(&sideContent.Base))
	require.Equal(t, "area", a.Type())
	require.Equal(t, "3D Viewport", a.Editor())

	require.Equal(t, 4, a.ChildCount())

	hdr := rasm.As[*areaheader.Areaheader](a.RegionByName(RegionHeader))
	require.NotNil(t, hdr)
	require.Equal(t, "areaheader", hdr.Type())
	require.Same(t, header.BaseWidget(), hdr.ChildBase(0))

	require.Same(t, body.Widget(), a.RegionByName(RegionWindow))
	require.Same(t, sideContent, a.RegionByName(RegionSidebar))

	require.Equal(t, RegionSidebar, RegionName(sideContent))
	require.Equal(t, "top", RegionSide(hdr), "the header's default side")
	require.Equal(t, "right", RegionSide(sideContent))
	require.Equal(t, 220, RegionSize(sideContent))
	require.False(t, RegionOverlap(sideContent))
	require.False(t, RegionResizable(sideContent))
	require.Equal(t, 320, RegionMaxSize(sideContent))
	require.Equal(t, "n", RegionHotkey(sideContent))
	require.False(t, RegionHidden(sideContent))

	footer := a.RegionByName(RegionFooter)
	require.NotNil(t, footer)
	require.True(t, RegionHidden(footer))
	require.Equal(t, "bottom", RegionSide(footer))
	require.Empty(t, RegionName(a.RegionByName(RegionWindow)))

	ctx := coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{a}}))
	ctx.Configure(800, 500)
	ctx.Deliver(sideContent.BaseWidget(), rasm.NewEvent(sideContent.BaseWidget(), rasm.EvResize, nil, 240, 1))
	require.Equal(t, [2]int{240, 1}, resized)

	require.Empty(t, (*Area)(nil).Editor())

	require.Empty(t, RegionName(nil))
	require.Zero(t, RegionSize(nil))
}

func TestRegionSetHotkey(t *testing.T) {
	a := rasm.Init(&Area{EditorName: "editor", Body: areaBody("body")})
	side := rasm.Init(&sidebar.Sidebar{})
	require.True(t, a.AddRegion(&Region{Content: side, Type: RgnUI, Hotkey: "Ctrl+n"}))

	s := coretest.New(a, 600, 400)

	defer s.Close()

	require.False(t, RegionSetHotkey(side, "ctrol+n"))
	require.Equal(t, "Ctrl+n", RegionHotkey(side))
	s.Key("n", "n", 0)
	require.False(t, RegionHidden(side))
	s.Key("", "n", input.Ctrl)
	require.True(t, RegionHidden(side))
	require.True(t, RegionSetHotkey(side, ""))
	s.Key("", "n", input.Ctrl)
	require.True(t, RegionHidden(side))
}

func TestArea_MaxRegionSize(t *testing.T) {
	a := rasm.Init(&Area{EditorName: "editor"})
	ch := rasm.Init(&text.Text{}).BaseWidget()
	require.True(t, a.AddRegion(&Region{Content: ch, Type: RgnChannels}))

	rd := rasm.NewRenderer()
	rasm.Layout(a, rd, rasm.Tight(600, 400)).At(rd, 0, 0)
	require.Equal(t, 599, a.maxRegionSize(ch, aeRightToTopLeft))
}

func TestArea_Detached(t *testing.T) {
	t.Run("remove during resize", func(t *testing.T) {
		a := rasm.Init(&Area{EditorName: "Editor", Body: areaBody("body")})
		side := rasm.Init(
			&sidebar.Sidebar{Content: []rasm.Widget{rasm.Init(&panel.Panel{Title: text.Text{String: "Tools"}})}},
		)
		require.True(t, a.AddRegion(&Region{Content: side, Type: RgnUI, Size: 220}))

		s := coretest.New(a, 800, 600)
		defer s.Close()

		s.Frame()
		s.Ctx.Press(side.Box().X, 300, 0)
		require.True(t, a.rmd.active)
		a.Remove(side)
		s.Frame()
		s.Ctx.Motion(500, 300, 0)
		s.Ctx.Release(500, 300, 0)
		require.False(t, a.rmd.active)
	})

	child := areaBody("view")
	src, dst := rasm.Init(&Area{EditorName: "one"}), rasm.Init(&Area{EditorName: "two"})
	require.True(t, src.AddRegion(&Region{Content: child, Type: RgnFooter, Hidden: true}))
	src.MoveChildrenTo(dst)
	require.True(t, RegionHidden(child))
	require.Nil(t, src.Region(RgnFooter))
	src.Add(child)
	require.Nil(t, RegionOf(child))
	require.Nil(t, dst.Region(RgnFooter))
}

func TestArea_AddRegion(t *testing.T) {
	t.Run("child initialization commits the region elsewhere", func(t *testing.T) {
		a, dst := rasm.Init(&Area{}), rasm.Init(&Area{})
		next := &text.Text{}
		r := &Region{Type: RgnTools}
		child := &initializingChild{duringInit: func() {
			r.Content = next
			require.True(t, dst.AddRegion(r))
		}}

		r.Content = child
		require.False(t, a.AddRegion(r))
		require.Nil(t, child.Parent())
		require.Zero(t, a.ChildCount())
		require.Same(t, next, r.Content)
		require.Same(t, r, rgnOf(&next.Base))
	})

	t.Run("child initialization changes the requested type", func(t *testing.T) {
		a := rasm.Init(&Area{})
		r := &Region{Type: RgnTools}

		r.Content = &initializingChild{duringInit: func() { r.Type = RgnNum }}
		require.False(t, a.AddRegion(r))
		require.Zero(t, a.ChildCount())
	})

	t.Run("child initialization transfers the original content", func(t *testing.T) {
		a, dst := rasm.Init(&Area{}), rasm.Init(&Area{})
		r := &Region{Type: RgnTools}

		r.Content = &initializingChild{duringInit: func() { require.True(t, dst.AddRegion(r)) }}
		require.False(t, a.AddRegion(r))
		require.Same(t, r.Content, dst.RegionByName(RegionToolbar))
		require.Zero(t, a.ChildCount())
	})

	t.Run("detach callback commits the same region", func(t *testing.T) {
		a := rasm.Init(&Area{})
		child := &text.Text{}
		r := &Region{Content: child, Type: RgnTools}
		source := &movingParent{move: func() { require.True(t, a.AddRegion(r)) }}
		rasm.InitBase(source, source.Component())
		require.True(t, source.Add(child))
		require.False(t, a.AddRegion(r))
		require.Same(t, r, rgnOf(&child.Base))
		require.Same(t, child, a.RegionByName(RegionToolbar))
	})

	t.Run("live region cannot be shared by two children", func(t *testing.T) {
		first, second := &text.Text{}, &text.Text{}
		r := &Region{Content: first, Type: RgnFooter}
		a := rasm.Init(&Area{Regions: []*Region{r}})
		dst := rasm.Init(&Area{})

		r.Content = second
		require.False(t, dst.AddRegion(r))
		require.Same(t, first, r.Content)
		require.Same(t, first, a.RegionByName(RegionFooter))
		require.Zero(t, dst.ChildCount())
		require.Nil(t, second.Parent())
	})

	t.Run("rejected type change keeps the committed slot", func(t *testing.T) {
		child := &text.Text{}
		r := &Region{Content: child, Type: RgnFooter}
		a := rasm.Init(&Area{Body: &text.Text{}, Regions: []*Region{r}})

		r.Type = RgnWindow
		require.False(t, a.AddRegion(r))
		require.Same(t, child, a.RegionByName(RegionFooter))
		require.Equal(t, RgnFooter, r.Type)
		require.True(t, RegionSetName(child, RegionToolbar))
		require.Same(t, child, a.RegionByName(RegionToolbar))
	})

	t.Run("readding a focused region preserves normal visibility", func(t *testing.T) {
		r := &Region{Content: &sidebar.Sidebar{}}
		a := rasm.Init(&Area{Regions: []*Region{r}})
		a.ApplyMode(ScreenFull)
		require.True(t, a.AddRegion(r))
		require.True(t, r.Hidden)
		a.ApplyMode(ScreenNormal)
		require.False(t, r.Hidden)
	})

	t.Run("focus visibility follows the destination", func(t *testing.T) {
		r := &Region{Content: &sidebar.Sidebar{}}
		a := rasm.Init(&Area{Regions: []*Region{r}})
		dst := rasm.Init(&Area{})
		dst.ApplyMode(ScreenFull)
		a.MoveChildrenTo(dst)
		require.True(t, r.Hidden)
		require.True(t, a.AddRegion(r))
		require.False(t, r.Hidden)
	})

	t.Run("late resize callback", func(t *testing.T) {
		r := &Region{Content: &sidebar.Sidebar{}, Hotkey: "n"}
		a := rasm.Init(&Area{Regions: []*Region{r}})
		s := coretest.New(a, 600, 400)

		defer s.Close()

		s.Frame()

		var calls []bool

		r.OnResize = func(_ int, hidden bool) { calls = append(calls, hidden) }

		s.Key("n", "n", 0)
		require.Equal(t, []bool{true}, calls)

		r.OnResize = nil

		s.Key("n", "n", 0)
		require.Len(t, calls, 1)
	})

	for _, when := range []string{"before attachment", "after attachment"} {
		t.Run("explicit resize "+when+" survives transfer", func(t *testing.T) {
			src, dst := rasm.Init(&Area{}), rasm.Init(&Area{})
			child := &sidebar.Sidebar{}
			r := &Region{Content: child, Hotkey: "n"}

			var calls []string

			child.On = func(e rasm.Event) {
				if _, ok := e.(rasm.ResizeEvent); ok {
					calls = append(calls, "raw")
				}
			}

			handlers := rasm.Handlers{Resize: func(rasm.Widget, int, bool) { calls = append(calls, "typed") }}

			if when == "before attachment" {
				rasm.On(child, handlers)
			}

			require.True(t, src.AddRegion(r))

			if when == "after attachment" {
				rasm.On(child, handlers)
			}

			r.OnResize = func(int, bool) { calls = append(calls, "region") }
			require.True(t, dst.AddRegion(r))

			s := coretest.New(dst, 600, 400)

			defer s.Close()

			s.Frame()
			s.Key("n", "n", 0)
			require.Equal(t, []string{"typed", "raw"}, calls)
			dst.Remove(child)
			s.Ctx.Deliver(child, rasm.NewEvent(&child.Base, rasm.EvResize, nil, 240, 0))
			require.Equal(t, []string{"typed", "raw", "typed", "raw"}, calls)
		})
	}

	t.Run("late callback receives explicit resize once after transfer", func(t *testing.T) {
		child := &text.Text{}
		r := &Region{Content: child}
		src := rasm.Init(&Area{Regions: []*Region{r}})
		dst := rasm.Init(&Area{})
		s := coretest.New(dst, 600, 400)

		defer s.Close()

		src.MoveChildrenTo(dst)

		var sizes []int

		r.OnResize = func(size int, _ bool) { sizes = append(sizes, size) }

		s.Ctx.Deliver(child, rasm.NewEvent(&child.Base, rasm.EvResize, nil, 240, 0))
		require.Equal(t, []int{240}, sizes)
		require.True(t, src.AddRegion(r))
		require.True(t, dst.AddRegion(r))
		s.Ctx.Deliver(child, rasm.NewEvent(&child.Base, rasm.EvResize, nil, 250, 0))
		require.Equal(t, []int{240, 250}, sizes)
	})

	t.Run("detach callback redirects the same content", func(t *testing.T) {
		a := rasm.Init(&Area{})
		child := &text.Text{}
		replacement := &Region{Content: child, Type: RgnTools}
		source := &movingParent{move: func() {
			require.False(t, a.AddRegion(&Region{Content: &text.Text{}, Type: RgnFooter}))
			require.True(t, a.AddRegion(replacement))
		}}
		rasm.InitBase(source, source.Component())
		require.True(t, source.Add(child))
		require.False(t, a.AddRegion(&Region{Content: child, Type: RgnFooter}))
		require.Same(t, replacement, rgnOf(&child.Base))
		require.Nil(t, a.Region(RgnFooter))
	})

	t.Run("late region keeps saved state across focus and transfer", func(t *testing.T) {
		a := rasm.Init(&Area{})
		a.RestoreRegion("sidebar", "left", 230, 0)
		a.ApplyMode(ScreenFull)

		child := &sidebar.Sidebar{}
		side := &Region{Content: child}
		require.True(t, a.AddRegion(side))
		require.True(t, side.Hidden)

		rd := rasm.NewRenderer()
		rasm.Layout(a, rd, rasm.Tight(600, 400)).At(rd, 0, 0)
		require.True(t, side.Hidden)
		require.Equal(t, RgnAlignLeft, side.Alignment)
		require.Equal(t, 230, side.Size)
		a.ApplyMode(ScreenNormal)
		require.False(t, side.Hidden)

		dst := rasm.Init(&Area{})
		a.MoveChildrenTo(dst)
		require.Same(t, side, rgnOf(&child.Base))
		require.True(t, RegionSetSize(child, 190))
		require.Equal(t, 190, side.Size)
	})

	t.Run("invalid regions leave existing ownership intact", func(t *testing.T) {
		child := &text.Text{}
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		a := rasm.Init(&Area{Regions: []*Region{nil, {}, {Content: child, Type: RgnNum}}})
		require.Zero(t, a.ChildCount())
		require.Same(t, source, child.ParentWidget())
		require.False(t, a.AddRegion(&Region{Content: child, Type: -1}))

		side := &Region{
			Content:   child,
			Type:      RgnUI,
			Alignment: RgnAlignTop,
			Size:      -1,
			MaxSize:   10001,
			Hotkey:    "ctrol+n",
		}
		require.True(t, a.AddRegion(side))
		require.Equal(t, RgnAlignRight, side.Alignment)
		require.Zero(t, side.Size)
		require.Zero(t, side.MaxSize)
		require.Empty(t, side.Hotkey)
	})

	t.Run("a borrowed view still occupies its assigned region", func(t *testing.T) {
		body := &sidebar.Sidebar{}
		a := rasm.Init(&Area{EditorName: "editor", Body: body})
		footer := areaBody("footer")
		require.True(t, a.AddRegion(&Region{Content: footer, Type: RgnFooter}))

		next := areaBody("next")
		source := rasm.Init(&column.Column{Content: []rasm.Widget{next}})
		s := coretest.New(a, 480, 320)

		defer s.Close()

		s.Frame()
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &a.Base, Body: &body.Base}, a, nil)
		require.Same(t, s.Ctx.Popups.At(0), body.Parent())
		require.False(t, a.Add(next))
		require.False(t, a.AddRegion(&Region{Content: next, Type: RgnWindow}))
		require.False(t, RegionSetName(footer, RegionWindow))
		require.Same(t, source, next.ParentWidget())

		s.Ctx.Popups.CloseAll()
		require.Same(t, body, a.RegionByName(RegionWindow))
		require.Same(t, footer, a.Region(RgnFooter))
	})

	t.Run("literal main view", func(t *testing.T) {
		body := &text.Text{String: "Editor"}
		a := rasm.Init(&Area{EditorName: "editor", Body: body})
		require.Same(t, body, a.RegionByName(RegionWindow))
		require.Same(t, a, body.ParentWidget())
		require.Same(t, body, body.Widget())
	})

	a := rasm.Init(&Area{EditorName: "editor", Body: areaBody("main")})
	footer := areaBody("footer")
	require.True(t, a.AddRegion(&Region{Content: footer, Type: RgnFooter}))
	require.False(t, a.AddRegion(&Region{Content: footer, Type: RgnWindow}))
	require.False(t, RegionSetName(footer, RegionWindow))
	require.Same(t, footer, a.Region(RgnFooter))
}

func TestArea_Layout(t *testing.T) {
	t.Run("main view wraps beside a reserved sidebar", func(t *testing.T) {
		rd := rasm.NewRenderer()
		label := &text.Text{String: "one two three four five six seven eight", Wrap: true}
		a := rasm.Init(&Area{Body: label, Regions: []*Region{
			{Content: &sidebar.Sidebar{}, Size: 80, NoOverlap: true},
		}})
		_, height := rasm.Layout(a, rd, rasm.Loose(60+80*rd.Scale())).Preferred()
		_, want := rasm.Layout(label, rd, rasm.Loose(60)).Preferred()
		require.InDelta(t, want, height, 0.001)
	})

	rd := rasm.NewRenderer()
	child := &sidebar.Sidebar{}
	a := rasm.Init(&Area{Regions: []*Region{{Content: child}}})
	before, _ := a.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	rasm.Layout(a, rd, rasm.Tight(600, 400)).At(rd, 0, 0)

	after, _ := a.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, before, after, 0.001)
	require.True(t, RegionSetOverlap(child, false))

	reserved, _ := a.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.Greater(t, reserved, after)
}

func TestArea_ActionZoneAt(t *testing.T) {
	t.Run("BeyondTwenty", func(t *testing.T) {
		a := &Area{}
		for i := range 25 {
			az := a.azoneAdd(azoneRegion)
			require.NotNil(t, az)

			az.Rect = image.Rect(i, 0, i, 1)
		}

		require.NotNil(t, a.ActionZoneAt(24, 0))
	})
}

func areaBody(name string) *rasm.Base {
	return rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: name})}}).BaseWidget()
}

func (p *movingParent) Detached(*rasm.Base) {
	p.move()
}

func (c *initializingChild) Init() {
	rasm.InitBase(c)
	c.duringInit()
}
