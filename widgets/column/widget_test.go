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

func (*sidebar) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "sidebar", Flags: rasm.ClsInteractive}
}

func (s *sidebar) Press(*input.Event) int {
	rasm.Emit(s, rasm.EvClick, nil, 0, 0)

	return 1
}

type sidebarAction struct {
	attachments int
	width       float32
	click       func()
}

func (a *sidebarAction) AttachTo(owner *rasm.Base) {
	a.attachments++

	a.width, _ = rasm.As[*sidebar](owner).Measure(rasm.NewRenderer())
	rasm.On(owner, rasm.Handlers{Click: a.click})
}

func TestColumn_InitFor(t *testing.T) {
	var clicks, applied []string

	a := sidebar{Padding: 12, Title: text.Text{Text: "Settings", Bold: true}}
	b := sidebar{Spacing: 7, Align: true, Title: text.Text{Text: "Help"}}

	a.action.click = func() { clicks = append(clicks, a.Title.Text) }
	b.action.click = func() { clicks = append(clicks, b.Title.Text) }
	a.Apply.OnClick = func() { applied = append(applied, a.Title.Text) }
	b.Apply.OnClick = func() { applied = append(applied, b.Title.Text) }

	for _, ui := range []*sidebar{&a, &b, &a} {
		var root rasm.Widget = ui

		s := coretest.New(root, 160, 80)
		s.Frame()
		require.Same(t, &ui.Base, s.Ctx.Root)
		require.Same(t, ui, s.Ctx.Root.Widget())
		require.Same(t, &ui.Title, s.Ctx.Root.Child(0))
		require.Same(t, &ui.Title.Base, ui.Title.OwnerBase())
		require.Same(t, ui, ui.Title.ParentWidget())

		require.Same(t, &ui.Apply, s.Ctx.Root.Child(1))
		require.Same(t, &ui.Apply.Base, ui.Apply.OwnerBase())
		require.Same(t, ui, ui.Apply.ParentWidget())
		require.Equal(t, 1, ui.Apply.ChildCount())
		require.Equal(t, "sidebar", ui.Type())
		require.Equal(t, 1, ui.action.attachments)

		s.Click(5, 5, 0)
		s.Click(ui.Apply.X+1, ui.Apply.Y+1, 0)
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
	w := Column{Padding: 4}
	w.Init()
	require.Same(t, &w, w.Widget())

	a, b := text.New("First", text.Opt{}), text.New("Second", text.Opt{})
	require.True(t, w.Add(a))
	require.True(t, w.Add(b))

	s := coretest.New(&w, 160, 80)
	defer s.Close()

	s.Frame()
	require.Equal(t, 4, a.X)
	require.Equal(t, a.Y+a.H, b.Y)

	w.SetSpacingUnits(1)
	w.Init()
	s.Frame()
	require.Equal(t, a.Y+a.H+s.Ctx.RD.Unit(), b.Y)
}

func TestNew(t *testing.T) {
	t.Run("FractionalFill", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a, b := New(Opt{}), New(Opt{})

		col := New(Opt{Spacing: new(0), Items: []flex.Item{{Grow: 1}, {Grow: 1}}}, a, b)

		rasm.Arrange(col, 1.5, 0.25, 100.5, 51.5, rd)
		require.Equal(t, rasm.R(1.5, 0.25, 100.5, 25.75), a.LayoutRect)
		require.InDelta(t, a.LayoutRect.Ymax, b.LayoutRect.Ymin, 0)
		require.InDelta(t, col.LayoutRect.Ymax, b.LayoutRect.Ymax, 0)
		require.Equal(t, a.Y+a.H, b.Y)
	})

	t.Run("ColumnLayout", func(t *testing.T) {
		rd := rasm.NewRenderer()
		col := New(Opt{})
		a, b := text.New("AAAA", text.Opt{}), text.New("BB", text.Opt{})
		col.Add(a)
		col.Add(b)

		w, h := rasm.Natural(col, rd)
		// the widest label plus padding, stacked with the button space
		wa, ha := rasm.Natural(a, rd)
		_, hb := rasm.Natural(b, rd)

		require.GreaterOrEqual(t, w, wa)
		require.GreaterOrEqual(t, h, ha+hb+2)

		// arrangement places children top to bottom at full width
		rasm.Arrange(col, 0, 0, 200, h, rd)
		require.Equal(t, 0, a.X)
		require.Equal(t, b.Y, a.Y+a.H+2)
		require.Equal(t, 200, a.W)
		require.Equal(t, 200, b.W)

		// the aligned stack rounds only the ends
		col.SetAlign(true)
		col.Arrange(rd)
		require.Equal(t, rasm.CnrTL|rasm.CnrTR, a.Corners)
		require.Equal(t, rasm.CnrBL|rasm.CnrBR, b.Corners)
		col.SetAlign(false)
	})

	t.Run("FillSharesSpareHeight", func(t *testing.T) {
		rd := rasm.NewRenderer()
		col := New(Opt{})
		filler := New(Opt{})

		plain := text.New("plain", text.Opt{})

		col.Add(filler)
		col.SetItem(filler, flex.Item{Grow: 1})
		col.Add(plain)

		_, nh := rasm.Natural(plain, rd)
		_, fh := rasm.Natural(filler, rd) // an empty column is one unit tall

		rasm.Arrange(col, 0, 0, 100, fh+nh+100, rd)

		spare := float32(100 - 2)                 // minus the one inter-child gap
		require.InDelta(t, fh+spare, filler.H, 2) // the filler takes the spare
		require.InDelta(t, nh, plain.LayoutRect.H(), 0)
	})

	t.Run("RenderSmoke", func(t *testing.T) {
		rd := rasm.NewRenderer()
		// a tree laid out and drawn through the toolkit into the raster
		r := gpu.NewRaster(300, 200)
		rd.BeginFrame(r, 300, 200)

		root := New(Opt{})
		root.SetPadding(8)

		t1 := text.New("Hello rasm", text.Opt{})
		t2 := text.New("from pure Go", text.Opt{})

		root.Add(t1)
		root.Add(t2)

		w, h := rasm.Natural(root, rd)
		rasm.Arrange(root, 0, 0, w, h, rd)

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
		root := New(Opt{})
		root.SetPadding(4)

		lbl := text.New("hi", text.Opt{})
		root.Add(lbl)

		ctx := rasm.NewContext(root)

		ctx.WinW, ctx.WinH = 200, 100

		rd.BeginFrame(r, 200, 100)
		ctx.Layout()

		placed := lbl.X

		require.True(t, ctx.SetTheme("light"))
		ctx.Layout() // re-arranges at the new epoch even when rects match
		require.Equal(t, placed, lbl.X)
	})
	t.Run("StackMapping", func(t *testing.T) {
		a, b := text.New("a", text.Opt{}), text.New("b", text.Opt{})
		col := New(Opt{
			Disabled: true, Hidden: true,
			Align:   true,
			Spacing: new(6),
			Padding: 4,
		}, a, b)
		require.Equal(t, "column", col.Type())
		require.Equal(t, 2, col.ChildCount())
		require.Same(t, a, col.Child(0))
		require.Same(t, b, col.Child(1))

		require.True(t, col.Align)
		require.Zero(t, col.Enabled())
		require.Zero(t, col.Visible())
		require.Equal(t, 6, col.Spacing)
		require.Equal(t, 4, col.Padding)

		def := New(Opt{})

		require.Equal(t, -1, def.Spacing)
		require.Equal(t, 0, def.Padding)
		require.False(t, def.Align)

		line := row.New(row.Opt{}, a)
		require.Equal(t, "row", line.Type())

		gridWidget := grid.New(grid.Opt{Columns: new(3)})
		require.Equal(t, "grid", gridWidget.Type())
		require.Equal(t, 3, gridWidget.Columns)
		require.Equal(t, 2, grid.New(grid.Opt{}).Columns)
	})

	t.Run("ZeroValueConfigs", func(t *testing.T) {
		require.Equal(t, 0, New(Opt{Spacing: new(0)}).Spacing)
		require.Equal(t, 0, grid.New(grid.Opt{Columns: new(0)}).Columns)

		left, right := text.New("l", text.Opt{}), text.New("r", text.Opt{})
		panes := split.New(left, right, split.Opt{Factor: new(0.0)})
		require.Zero(t, panes.Item(left).Grow)
		require.InDelta(t, 1, panes.Item(right).Grow, 1e-6)

		sep := separator.New(separator.Opt{Factor: new(0.0)})
		require.Zero(t, sep.Factor)
		require.InDelta(t, 0.5, separator.New(separator.Opt{}).Factor, 1e-9)

		sc := scroll.New(nil, scroll.Opt{Rows: new(0.0)})
		require.Zero(t, sc.HeightUnits)
		require.InDelta(t, 8, scroll.New(nil, scroll.Opt{}).HeightUnits, 0)
	})
}
