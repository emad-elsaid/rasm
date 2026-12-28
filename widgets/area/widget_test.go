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

func areaBody(name string) *rasm.Base {
	return column.New(column.Opt{}, text.New(name, text.Opt{})).BaseWidget()
}

func TestArea_Editor(t *testing.T) {
	t.Run("sidebar as main body", func(t *testing.T) {
		body := sidebar.New(sidebar.Opt{})
		a := New("Properties", body, Opt{})
		rasm.Arrange(a, 0, 0, 400, 300, rasm.NewRenderer())
		require.Same(t, body, a.RegionByName(RegionWindow))
		require.Nil(t, a.Region(RgnUI))
		require.Empty(t, RegionName(body))
		require.Equal(t, a.LayoutRect, body.LayoutRect)
	})

	header := text.New("header", text.Opt{})
	body := areaBody("body")
	sideContent := sidebar.New(sidebar.Opt{}, panel.New("Tools", panel.Opt{}))
	resized := [2]int{}
	a := New("3D Viewport", body, Opt{
		Header: []rasm.Widget{header},
	})
	require.True(t, a.AddRegion(text.New("footer", text.Opt{}), RegionOpts{
		Region: RegionFooter,
		Hidden: true,
	}))
	require.True(t, a.AddRegion(sideContent, RegionOpts{
		Region:    RegionSidebar,
		Side:      "right",
		Size:      new(220),
		Overlap:   new(false),
		Hotkey:    "n",
		Resizable: new(false),
		MaxSize:   new(320),
		OnResize:  func(size int, hidden bool) { resized = [2]int{size, scalar.Btoi(hidden)} },
	}))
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

	ctx := coretest.Bind(column.New(column.Opt{}, a))
	ctx.Configure(800, 500)
	ctx.Deliver(sideContent.BaseWidget(), rasm.NewEvent(sideContent.BaseWidget(), rasm.EvResize, nil, 240, 1))
	require.Equal(t, [2]int{240, 1}, resized)

	require.Empty(t, (*Area)(nil).Editor())

	require.Empty(t, RegionName(nil))
	require.Zero(t, RegionSize(nil))
}

func TestRegionSetHotkey(t *testing.T) {
	a := New("editor", areaBody("body"), Opt{})
	side := sidebar.New(sidebar.Opt{})
	require.True(t, a.AddRegion(side, RegionOpts{Region: RegionSidebar, Hotkey: "Ctrl+n"}))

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
	a := New("editor", nil, Opt{})
	ch := text.New("", text.Opt{}).BaseWidget()
	require.True(t, a.AddRegion(ch, RegionOpts{Region: "channels"}))
	rasm.Arrange(a, 0, 0, 600, 400, rasm.NewRenderer())
	require.Equal(t, 599, a.maxRegionSize(ch, aeRightToTopLeft))
}

func TestArea_Detached(t *testing.T) {
	t.Run("remove during resize", func(t *testing.T) {
		a := New("Editor", areaBody("body"), Opt{})
		side := sidebar.New(sidebar.Opt{}, panel.New("Tools", panel.Opt{}))
		require.True(t, a.AddRegion(side, RegionOpts{Region: RegionSidebar, Size: new(220), Resizable: new(true)}))

		s := coretest.New(a, 800, 600)
		defer s.Close()

		s.Frame()
		s.Ctx.Press(side.X, 300, 0)
		require.True(t, a.rmd.active)
		a.Remove(side)
		s.Frame()
		s.Ctx.Motion(500, 300, 0)
		s.Ctx.Release(500, 300, 0)
		require.False(t, a.rmd.active)
	})

	child := areaBody("view")
	src, dst := New("one", nil, Opt{}), New("two", nil, Opt{})
	require.True(t, src.AddRegion(child, RegionOpts{Region: RegionFooter, Hidden: true}))
	src.MoveChildrenTo(dst)
	require.True(t, RegionHidden(child))
	require.Nil(t, src.Region(RgnFooter))
	src.Add(child)
	require.Nil(t, RegionOf(child))
	require.Nil(t, dst.Region(RgnFooter))
}

func TestArea_AddRegion(t *testing.T) {
	t.Run("a borrowed view still occupies its assigned region", func(t *testing.T) {
		body := sidebar.New(sidebar.Opt{})
		a := New("editor", body, Opt{})
		footer := areaBody("footer")
		require.True(t, a.AddRegion(footer, RegionOpts{Region: RegionFooter}))

		next := areaBody("next")
		source := column.New(column.Opt{}, next)
		s := coretest.New(a, 480, 320)

		defer s.Close()

		s.Frame()
		s.Ctx.Popups.Open(popoverpanel.New(&a.Base, &body.Base), a, nil)
		require.True(t, body.Borrowed())
		require.False(t, a.Add(next))
		require.False(t, a.AddRegion(next, RegionOpts{Region: RegionWindow}))
		require.False(t, RegionSetName(footer, RegionWindow))
		require.Same(t, source, next.ParentWidget())

		s.Ctx.Popups.CloseAll()
		require.Same(t, body, a.RegionByName(RegionWindow))
		require.Same(t, footer, a.Region(RgnFooter))
	})

	t.Run("literal main view", func(t *testing.T) {
		body := &text.Text{Text: "Editor"}
		a := New("editor", body, Opt{})
		require.Same(t, body, a.RegionByName(RegionWindow))
		require.Same(t, a, body.ParentWidget())
		require.Same(t, &body.Base, body.OwnerBase())
	})

	a := New("editor", areaBody("main"), Opt{})
	footer := areaBody("footer")
	require.True(t, a.AddRegion(footer, RegionOpts{Region: RegionFooter}))
	require.False(t, a.AddRegion(footer, RegionOpts{Region: RegionWindow}))
	require.False(t, RegionSetName(footer, RegionWindow))
	require.Same(t, footer, a.Region(RgnFooter))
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
