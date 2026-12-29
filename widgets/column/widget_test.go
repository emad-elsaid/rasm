// SPDX-License-Identifier: GPL-3.0-or-later

package column

import (
	"testing"

	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/split"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type sidebar struct {
	Column

	Title  text.Text
	Apply  button.Button
	action sidebarAction
}

type sidebarAction struct {
	attachments int
	width       float32
	click       func()
}

func (s *sidebar) Init() {
	s.InitFor(s, &s.action)
}

func (*sidebar) ChildCount() int {
	return 2
}

func (s *sidebar) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &s.Title
	case 1:
		return &s.Apply
	}

	return nil
}

func (*sidebar) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "sidebar", Flags: rasm.ClsInteractive}
}

func (s *sidebar) Press(*input.Event) int {
	rasm.Emit(s, rasm.EvClick, nil, 0, 0)

	return 1
}

func (a *sidebarAction) AttachTo(owner *rasm.Base) {
	a.attachments++

	a.width, _ = rasm.Layout(owner, rasm.NewRenderer(), rasm.Loose(0)).Preferred()
	rasm.On(owner, rasm.Handlers{Click: a.click})
}

func TestColumn_InitFor(t *testing.T) {
	var clicks, applied []string

	a := sidebar{Padding: 12, Title: text.Text{String: "Settings", Bold: true}}
	b := sidebar{Spacing: 7, Align: true, Title: text.Text{String: "Help"}}

	a.action.click = func() { clicks = append(clicks, a.Title.String) }
	b.action.click = func() { clicks = append(clicks, b.Title.String) }
	a.Apply.OnClick = func() { applied = append(applied, a.Title.String) }
	b.Apply.OnClick = func() { applied = append(applied, b.Title.String) }

	for _, ui := range []*sidebar{&a, &b, &a} {
		var root rasm.Widget = ui

		s := coretest.New(root, 160, 80)
		s.Frame()
		require.Same(t, &ui.Base, s.Ctx.Root)
		require.Same(t, ui, s.Ctx.Root.Widget())
		require.Same(t, &ui.Title, s.Ctx.Root.Child(0))
		require.Same(t, &ui.Title, ui.Title.Widget())
		require.Same(t, ui, ui.Title.ParentWidget())

		require.Same(t, &ui.Apply, s.Ctx.Root.Child(1))
		require.Same(t, &ui.Apply.Base, ui.Apply.OwnerBase())
		require.Same(t, ui, ui.Apply.ParentWidget())
		require.Equal(t, 1, ui.Apply.ChildCount())
		require.Equal(t, "sidebar", ui.Type())
		require.Equal(t, 1, ui.action.attachments)

		s.Click(5, 5, 0)
		s.Click(ui.Apply.Box().X+1, ui.Apply.Box().Y+1, 0)
		s.Close()
	}

	require.Equal(t, []string{"Settings", "Help", "Settings"}, clicks)
	require.Equal(t, []string{"Settings", "Help", "Settings"}, applied)
	require.True(t, a.Title.Bold)
	require.Equal(t, 12, a.Padding)
	require.InDelta(t, 24, a.action.width, 0)
	require.Zero(t, a.Spacing)
	require.False(t, b.Title.Bold)
	require.True(t, b.Align)
	require.Equal(t, 7, b.Spacing)
}

func TestColumn_Init(t *testing.T) {
	t.Run("Layout", func(t *testing.T) {
		w := Column{Padding: 4, Spacing: flex.NoGap}
		w.Init()
		require.Same(t, &w, w.Widget())

		a, b := rasm.Init(&text.Text{String: "First"}), rasm.Init(&text.Text{String: "Second"})
		require.True(t, w.Add(a))
		require.True(t, w.Add(b))

		s := coretest.New(&w, 160, 80)
		defer s.Close()

		s.Frame()
		require.Equal(t, 4, a.Box().X)
		require.Equal(t, a.Box().Y+a.Box().H, b.Box().Y)

		w.SetSpacingUnits(1)
		w.Init()
		s.Frame()
		require.Equal(t, a.Box().Y+a.Box().H+s.Ctx.RD.Unit(), b.Box().Y)
	})

	t.Run("FractionalFill", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a, b := rasm.Init(&Column{}), rasm.Init(&Column{})

		col := rasm.Init(&Column{
			Spacing: flex.NoGap,
			Items:   []flex.Item{{Grow: 1}, {Grow: 1}},
			Content: []rasm.Widget{a, b},
		})

		rasm.Layout(col, rd, rasm.Tight(100.5, 51.5)).At(rd, 1.5, 0.25)
		require.Equal(t, rasm.R(1.5, 0.25, 100.5, 25.75), a.Box().LayoutRect)
		require.InDelta(t, a.Box().LayoutRect.Ymax, b.Box().LayoutRect.Ymin, 0)
		require.InDelta(t, col.Box().LayoutRect.Ymax, b.Box().LayoutRect.Ymax, 0)
		require.Equal(t, a.Box().Y+a.Box().H, b.Box().Y)
	})

	t.Run("ColumnLayout", func(t *testing.T) {
		rd := rasm.NewRenderer()
		col := rasm.Init(&Column{})
		a, b := rasm.Init(&text.Text{String: "AAAA"}), rasm.Init(&text.Text{String: "BB"})
		col.Add(a)
		col.Add(b)

		w, h := rasm.Layout(col, rd, rasm.Loose(0)).Preferred()
		// the widest label plus padding, stacked with the button space
		wa, ha := rasm.Layout(a, rd, rasm.Loose(0)).Preferred()
		_, hb := rasm.Layout(b, rd, rasm.Loose(0)).Preferred()

		require.GreaterOrEqual(t, w, wa)
		require.GreaterOrEqual(t, h, ha+hb+2)

		// arrangement places children top to bottom at full width
		rasm.Layout(col, rd, rasm.Tight(200, h)).At(rd, 0, 0)
		require.Equal(t, 0, a.Box().X)
		require.Equal(t, b.Box().Y, a.Box().Y+a.Box().H+2)
		require.Equal(t, 200, a.Box().W)
		require.Equal(t, 200, b.Box().W)

		// the aligned stack rounds only the ends
		col.SetAlign(true)
		rasm.Layout(col, rd, rasm.Tight(200, h)).At(rd, 0, 0)
		require.Equal(t, rasm.CnrTL|rasm.CnrTR, a.Box().Corners)
		require.Equal(t, rasm.CnrBL|rasm.CnrBR, b.Box().Corners)
		col.SetAlign(false)
	})

	t.Run("FillSharesSpareHeight", func(t *testing.T) {
		rd := rasm.NewRenderer()
		col := rasm.Init(&Column{})
		filler := rasm.Init(&Column{})

		plain := rasm.Init(&text.Text{String: "plain"})

		col.Add(filler)
		col.SetItem(filler, flex.Item{Grow: 1})
		col.Add(plain)

		_, nh := rasm.Layout(plain, rd, rasm.Loose(0)).Preferred()
		_, fh := rasm.Layout(filler, rd, rasm.Loose(0)).Preferred() // an empty column is one unit tall

		rasm.Layout(col, rd, rasm.Tight(100, fh+nh+100)).At(rd, 0, 0)

		spare := float32(100 - 2)                       // minus the one inter-child gap
		require.InDelta(t, fh+spare, filler.Box().H, 2) // the filler takes the spare
		require.InDelta(t, nh, plain.Box().LayoutRect.H(), 0)
	})

	t.Run("RenderSmoke", func(t *testing.T) {
		rd := rasm.NewRenderer()
		// a tree laid out and drawn through the toolkit into the raster
		r := gpu.NewRaster(300, 200)
		rd.BeginFrame(r, 300, 200)

		root := rasm.Init(&Column{})
		root.SetPadding(8)

		t1 := rasm.Init(&text.Text{String: "Hello rasm"})
		t2 := rasm.Init(&text.Text{String: "from pure Go"})

		root.Add(t1)
		root.Add(t2)

		w, h := rasm.Layout(root, rd, rasm.Loose(0)).Preferred()
		rasm.Layout(root, rd, rasm.Tight(w, h)).At(rd, 0, 0)

		rasm.DrawTree(root, rd)

		lit := 0

		for _, p := range r.Pixels() {
			if p != 0 {
				lit++
			}
		}

		require.Greater(t, lit, 30)
	})

	t.Run("ThemeSwitchArrangesEverything", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := gpu.NewRaster(200, 100)
		root := rasm.Init(&Column{})
		root.SetPadding(4)

		lbl := rasm.Init(&text.Text{String: "hi"})
		root.Add(lbl)

		ctx := rasm.NewContext(root)

		ctx.WinW, ctx.WinH = 200, 100

		rd.BeginFrame(r, 200, 100)
		ctx.Layout()

		placed := lbl.Box().X

		require.True(t, ctx.SetTheme("light"))
		ctx.Layout() // re-arranges at the new epoch even when rects match
		require.Equal(t, placed, lbl.Box().X)
	})
	t.Run("StackMapping", func(t *testing.T) {
		a, b := rasm.Init(&text.Text{String: "a"}), rasm.Init(&text.Text{String: "b"})
		col := rasm.Init(&Column{
			Disabled: true,
			Hidden:   true,
			Align:    true,
			Spacing:  6,
			Padding:  4,
			Content:  []rasm.Widget{a, b},
		})
		require.Equal(t, "column", col.Type())
		require.Equal(t, 2, col.ChildCount())
		require.Same(t, a, col.Child(0))
		require.Same(t, b, col.Child(1))

		require.True(t, col.Align)
		require.Zero(t, col.Enabled())
		require.Zero(t, col.Visible())
		require.Equal(t, 6, col.Spacing)
		require.Equal(t, 4, col.Padding)

		def := rasm.Init(&Column{})

		require.Zero(t, def.Spacing)
		require.Equal(t, 0, def.Padding)
		require.False(t, def.Align)

		line := rasm.Init(&row.Row{Content: []rasm.Widget{a}})
		require.Equal(t, "row", line.Type())

		gridWidget := rasm.Init(&grid.Grid{Columns: 3})
		require.Equal(t, "grid", gridWidget.Type())
		require.Equal(t, 3, gridWidget.Columns)
		require.Equal(t, 2, rasm.Init(&grid.Grid{}).Columns)
	})

	t.Run("ZeroValueConfigs", func(t *testing.T) {
		require.Equal(t, flex.NoGap, rasm.Init(&Column{Spacing: flex.NoGap}).Spacing)
		require.Equal(t, 2, rasm.Init(&grid.Grid{Columns: 0}).Columns)
		require.Equal(t, 1, rasm.Init(&grid.Grid{Columns: 1}).Columns)

		left, right := rasm.Init(&text.Text{String: "l"}), rasm.Init(&text.Text{String: "r"})
		panes := rasm.Init(&split.Split{Left: left, Right: right, InitialRatio: split.CollapseLeft})
		require.Zero(t, panes.Item(left).Grow)
		require.InDelta(t, 1, panes.Item(right).Grow, 1e-6)

		sep := rasm.Init(&separator.Separator{Factor: separator.NoSpace})
		require.Zero(t, sep.Factor)
		require.InDelta(t, 0.5, rasm.Init(&separator.Separator{}).Factor, 1e-9)

		sc := rasm.Init(&scroll.Scroll{HeightUnits: scroll.NaturalHeight})
		require.Zero(t, sc.HeightUnits)
		require.InDelta(t, 8, rasm.Init(&scroll.Scroll{}).HeightUnits, 0)
	})
}
