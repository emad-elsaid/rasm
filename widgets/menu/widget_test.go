// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/selectionmenu"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type pickOwner struct {
	rasm.Base

	picked any
}

type contextProvider struct{ rasm.Base }

func TestDrawButton(t *testing.T) {
	rd := rasm.NewRenderer()
	palette := theme.LightTheme().Menu
	w := rasm.WidgetState(&palette, 0)
	require.Greater(t, w.Text.R, w.Item.R)

	frame := coretest.Frame(rd, 160, 100)
	rect := image.Rect(10, 10, 150, 90)
	content := rect
	DrawButton(rd, &w, &content, rasm.STNoEmboss, rasm.CnrAll)
	require.Equal(t, rect.Max.X-rd.Unit(), content.Max.X)

	left, right, top, bottom := rect.Max.X, rect.Min.X, rect.Max.Y, rect.Min.Y

	var brightness uint32

	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			pixel := coretest.Pixel(frame, x, y)
			if pixel == 0 {
				continue
			}

			brightness = max(brightness, (pixel>>16)&255)
			left, right = min(left, x), max(right, x)
			top, bottom = min(top, y), max(bottom, y)
		}
	}

	require.Greater(t, brightness, (uint32(w.Text.R)+uint32(w.Item.R))/2)
	require.LessOrEqual(t, brightness, uint32(w.Text.R))
	require.GreaterOrEqual(t, left, content.Max.X)
	require.InDelta(t, float64(content.Max.X+rect.Max.X)/2, float64(left+right+1)/2, 2)
	require.InDelta(t, float64(rect.Min.Y+rect.Max.Y)/2, float64(top+bottom+1)/2, 3)
}

func TestMenu_Layout(t *testing.T) {
	t.Run("large font rows and fixed separator", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, &column.Column{})
		defer ctx.Free()

		ctx.SetFontSize(32)

		m := rasm.Init(&Menu{Title: "Title", Items: []Item{{Text: "First"}, {Text: "-"}, {Text: "Second"}}})
		ctx.Popups.Open(m, root, nil)
		ctx.Layout()

		rd := ctx.RD
		require.InDelta(t, rd.RowHeight(), float32(m.RowRect(0).Min.Y-m.Y-menuPad(m)), 1)
		require.InDelta(t, rd.RowHeight(), float32(m.RowRect(0).Dy()), 1)
		require.InDelta(t, 0.5*rd.LayoutUnit(), float32(m.RowRect(1).Dy()), 1)
		require.InDelta(t, rd.RowHeight(), float32(m.RowRect(2).Dy()), 1)
		require.Equal(t, 2, menuRowAt(m, m.RowRect(2).Min.Y))
	})

	rd := rasm.NewRenderer()

	rd.ViewScale = 1.25

	menu := rasm.Init(&Menu{
		Items: []Item{
			{Text: "Alpha", Icon: icons.Checkmark(), Shortcut: "Ctrl+A"},
			{Text: "-"},
			{Text: "Beta", Checked: new(true)},
			{Text: "Gamma", Disabled: true},
		},
		Title:   "Title",
		Current: "Beta",
	})
	w, h := rasm.Natural(menu, rd)
	u, pad := rd.LayoutUnit(), 0.2*rd.LayoutUnit()
	require.InDelta(t, 4.5*u+2*pad, h, 0.0001)
	require.GreaterOrEqual(t, w, 9*u+2*pad)
	require.Equal(t, 2, menu.Hot) // the current item

	rasm.Arrange(menu, 10, 20, w, h, rd)

	r0 := RowRect(menu, 0)
	require.Equal(t, rasm.R(10+pad, 20+pad+u, w-2*pad, u).Snap(), r0)

	r1 := RowRect(menu, 1)
	require.Equal(t, scalar.IRound(20+pad+2.5*u), r1.Max.Y)
	require.Equal(t, r0.Max.Y, r1.Min.Y)
	require.Equal(t, r1.Max.Y, RowRect(menu, 2).Min.Y)
	require.Equal(t, scalar.IRound(20+h-pad), RowRect(menu, 3).Max.Y)
	require.Equal(t, 2, menuRowAt(menu, r1.Max.Y))

	// icons widen the rows' text start; the check row still measures to the title.
	require.Equal(t, 4, RowCount(menu))
	require.Equal(t, "Gamma", RowText(menu, 3))
}

func TestMenuPathWidth(t *testing.T) {
	ctx, _ := coretest.MenuRig(t, &column.Column{})
	defer ctx.Free()

	for _, size := range []float32{16, 32} {
		ctx.SetFontSize(size)

		rd := ctx.RD
		arrow := menuPathWidth(rd, "A"+pathSeparator+"B") -
			text.PlainWidth(rd, "A") - text.PlainWidth(rd, "B") - 2*text.PlainWidth(rd, " ")
		require.InDelta(t, pathArrowSize*rd.Scale(), arrow, 0.001)
	}
}

func TestMenu_OpenAt(t *testing.T) {
	t.Run("origin and live submenu picks", func(t *testing.T) {
		for _, search := range []bool{false, true} {
			ctx, root := coretest.MenuRig(t, &column.Column{})
			t.Cleanup(ctx.Free)

			m := Menu{
				Items:  []Item{{Text: "File", Sub: []Item{{Text: "Open", Description: "Read file"}}}},
				OnPick: func(string) { t.Fatal("stale callback") },
			}
			m.OpenAt(nil, root, 10, 10)
			m.OpenAt(ctx, root, 0, 0)
			require.Zero(t, m.X)
			require.Zero(t, m.Y)
			require.Same(t, &root.Base, ctx.Popups.Owner(0))

			if search {
				ctx.Key("open", "", 0)
				require.Equal(t, "File ▸ Open", m.RowText(0))
			} else {
				ctx.Key("", "Down", 0)
				ctx.Key("", "Right", 0)
				require.Equal(t, 2, ctx.Popups.Len())
				ctx.Key("", "Down", 0)
			}

			var picked string

			m.OnPick = func(label string) {
				require.Zero(t, ctx.Popups.Len())

				picked = label
			}

			ctx.Key("", "Return", 0)
			require.Equal(t, "Open", picked)
		}
	})

	t.Run("custom context menu captures typing over a selection", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
		s := coretest.New(rasm.Init(&column.Column{Padding: 70, Content: []rasm.Widget{field}}), 400, 360)

		defer s.Close()

		const x, y = 85, 80

		ctx := s.Ctx
		rasm.BindEvent(ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
			(&Menu{Items: FromSpec(selectionmenu.Items(&field.Base, x, y))}).OpenAt(ctx, field, x, y)
		})

		ctx.FocusNode(field)
		s.Frame()
		ctx.ContextMenu(x, y, 0)
		s.Frame()
		require.Equal(t, 1, ctx.Popups.Len())
		require.True(t, field.HasSelection())

		s.Key("x", "x", 0)
		require.Equal(t, "one two", field.Text)
		require.True(t, field.HasSelection())
		require.Same(t, &field.Base, ctx.Focus)
	})

	t.Run("surface settles without moving the hit area", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
		defer ctx.Free()

		var now time.Time

		ctx.SetAnimationClock(func() time.Time { return now })
		(&Menu{Items: []Item{{Text: "One"}}}).OpenAt(ctx, root, 40, 40)

		m := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		r := gpu.NewRaster(400, 300)
		_, err := ctx.Render(r, 400, 300, true)
		require.NoError(t, err)

		row := m.RowRect(0)
		x, y := m.X+m.W/2, m.Y+1

		start := coretest.Pixel(r, x, y)

		now = now.Add(time.Second)

		_, err = ctx.Render(r, 400, 300, false)
		require.NoError(t, err)
		require.Equal(t, row, m.RowRect(0))

		require.NotEqual(t, start, coretest.Pixel(r, x, y))

		require.False(t, ctx.Animating())
	})

	t.Run("MenuNavigationAndReturn", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))

		var picked []string

		items := []Item{
			{Text: "-"},
			{Text: "Alpha", OnClick: func() { picked = append(picked, "Alpha") }},
			{Text: "Beta", Disabled: true, OnClick: func() { picked = append(picked, "Beta") }},
			{Text: "Gamma", OnClick: func() { picked = append(picked, "Gamma") }},
			{Text: "Delta", OnClick: func() { picked = append(picked, "Delta") }},
		}
		(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

		menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		ctx.Layout()
		require.Equal(t, 1, ctx.Popups.Len())

		ctx.Key("", "Down", 0)
		require.Equal(t, 1, menu.Hot) // skipped the separator
		ctx.Key("", "Down", 0)
		require.Equal(t, 3, menu.Hot) // skipped the disabled row
		ctx.Key("", "Up", 0)
		require.Equal(t, 1, menu.Hot)
		ctx.Key("", "Home", 0)
		require.Equal(t, 1, menu.Hot)
		ctx.Key("", "End", 0)

		require.Equal(t, 4, menu.Hot)
		ctx.Key("", "Home", 0)
		ctx.Key("", "Return", 0)
		require.Equal(t, []string{"Alpha"}, picked)
		require.Zero(t, ctx.Popups.Len())

		// Escape closes the menu (the input handler's popup walk).
		(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

		menu = rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		ctx.Layout()
		ctx.Key("", "Escape", 0)
		require.Zero(t, ctx.Popups.Len())

		_ = menu
	})

	t.Run("MenuClickSelects", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))

		var picked []string

		items := []Item{
			{Text: "-"},
			{Text: "Alpha"},
			{Text: "Beta", OnClick: func() { picked = append(picked, "Beta") }},
		}
		(&Menu{Items: items}).OpenAt(ctx, root, 30, 30)

		menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		ctx.Layout()

		row := RowRect(menu, 2)

		x, y := row.Min.X+5, row.Min.Y+row.Dy()/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		require.Equal(t, []string{"Beta"}, picked)
		require.Zero(t, ctx.Popups.Len())
	})

	t.Run("MenuRefEmitsCall", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
		ref := "target"

		var (
			gotRef  any
			gotNode *rasm.Base
		)

		ctx.On = func(e rasm.Event) {
			if c, ok := e.(rasm.CallEvent); ok {
				gotNode, gotRef = c.N, c.Fn
			}
		}
		(&Menu{Items: []Item{{Text: "Call", Ref: ref}}}).OpenAt(ctx, root, 20, 20)

		menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		ctx.Layout()
		ctx.Key("", "Down", 0)
		ctx.Key("", "Return", 0)
		require.Equal(t, ref, gotRef)
		require.Same(t, &root.Base, gotNode)

		_ = menu
	})

	t.Run("MenuHoverChangesPixels", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))

		var now time.Time

		ctx.SetAnimationClock(func() time.Time { return now })
		(&Menu{Items: []Item{
			{Text: "One"},
			{Text: "Two"},
		}}).OpenAt(ctx, root, 40, 40)

		menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		ctx.Layout()

		r := gpu.NewRaster(400, 300)
		_, drawErr := ctx.Render(r, 400, 300, true)
		require.NoError(t, drawErr)

		now = now.Add(time.Second)

		_, drawErr = ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)

		row := RowRect(menu, 1)
		x, y := row.Min.X+4, row.Min.Y+row.Dy()/2
		before := coretest.Pixel(r, x, y)

		menu.Hot = 1
		menu.Invalidate()

		ctx.FullDirty = true
		_, drawErr = ctx.Render(r, 400, 300, true)
		require.NoError(t, drawErr)

		now = now.Add(100 * time.Millisecond)

		_, drawErr = ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)
		require.NotEqual(t, before, coretest.Pixel(r, x, y), "the hovered row is filled")
	})

	t.Run("MenuSearchLeafUnderDisabledSubmenuNotPickable", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))

		var picked []string

		pick := func(s string) func() { return func() { picked = append(picked, s) } }

		items := []Item{
			{Text: "Off", Disabled: true, Sub: []Item{
				{Text: "Gear", OnClick: pick("Gear")},
				{Text: "Inner", Sub: []Item{{Text: "Gadget", OnClick: pick("Gadget")}}},
			}},
			{Text: "On", Sub: []Item{{Text: "Gizmo", OnClick: pick("Gizmo")}}},
		}
		for _, q := range []string{"gear", "gadget"} {
			(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

			menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
			ctx.Layout()

			for _, c := range q {
				ctx.Key(string(c), string(c), 0)
			}

			require.Equal(t, 1, RowCount(menu), q)
			ctx.Key("", "Return", 0)
			require.Empty(t, picked, q)
			require.Equal(t, 1, ctx.Popups.Len(), q)
			ctx.Popups.CloseAll()
		}

		(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

		menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		ctx.Layout()

		for _, c := range "gizmo" {
			ctx.Key(string(c), string(c), 0)
		}

		ctx.Key("", "Return", 0)
		require.Equal(t, []string{"Gizmo"}, picked)

		_ = menu
	})
}

func (w *pickOwner) PopupPick(data any) {
	w.picked = data
}

func TestMenuPick(t *testing.T) {
	for _, mode := range []string{"submenu", "search"} {
		for _, edit := range []string{
			"callback", "payload", "reference", "disable leaf", "disable parent", "remove leaf", "remove parent",
			"delete first leaf", "rename parent",
		} {
			t.Run(mode+"/"+edit, func(t *testing.T) {
				owner := &pickOwner{}
				rasm.InitBase(owner)

				s := menuSession(t, owner)

				s.Ctx.On = func(e rasm.Event) {
					if call, ok := e.(rasm.CallEvent); ok {
						owner.picked = call.Fn
					}
				}

				m := Menu{
					Items: []Item{
						{Text: "File", Sub: []Item{
							{Text: "Open", OnClick: func() { t.Fatal("stale callback") }},
							{Text: "Delete", OnClick: func() { t.Fatal("wrong action") }},
						}},
					},
				}
				m.Open(s.Ctx, owner)

				if mode == "search" {
					s.Key("open", "", 0)
				} else {
					s.Key("", "Down", 0)
					s.Key("", "Right", 0)
					s.Key("", "Down", 0)
				}

				depth := s.Ctx.Popups.Len()
				leaf := &m.Items[0].Sub[0]

				switch edit {
				case "callback":
					leaf.OnClick = func() { owner.picked = edit }
				case "payload":
					leaf.OnClick, leaf.Data = nil, edit
				case "reference":
					leaf.OnClick, leaf.Ref = nil, edit
				case "disable leaf":
					leaf.Disabled = true
				case "disable parent":
					m.Items[0].Disabled = true
				case "remove leaf":
					m.Items[0].Sub = nil
				case "remove parent":
					m.Items = nil
				case "delete first leaf":
					m.Items[0].Sub = slices.Delete(m.Items[0].Sub, 0, 1)
				case "rename parent":
					m.Items[0].Text = "Edit"
				}

				s.Key("", "Return", 0)

				switch edit {
				case "callback", "payload", "reference":
					require.Equal(t, edit, owner.picked)
					require.Zero(t, s.Ctx.Popups.Len())
				default:
					require.Nil(t, owner.picked)
					require.Equal(t, depth, s.Ctx.Popups.Len())
				}
			})
		}
	}
}

func TestMenuChildRow(t *testing.T) {
	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
	ctx.Configure(800, 300)

	var picked string

	items := []Item{{
		Text: "Sub",
		Sub:  []Item{{Text: "Child", OnClick: func() { picked = "child" }}},
	}}
	(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

	menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()
	ctx.Key("", "Down", 0)
	ctx.Key("", "Right", 0)
	require.Equal(t, 2, ctx.Popups.Len())

	sub := ctx.Popups.At(1)
	require.Same(t, &menu.Base, sub.Parent())
	require.Equal(t, menu.X+menu.W, sub.X)
	require.Equal(t, 0, rasm.As[*Menu](sub).fromRow)
	require.Equal(t, 0, menuChildRow(menu))

	ctx.Key("", "Left", 0) // back to the parent menu
	require.Equal(t, 1, ctx.Popups.Len())
	require.Same(t, &menu.Base, ctx.Popups.At(0))

	ctx.Key("", "Right", 0)
	ctx.Key("", "Down", 0)
	ctx.Key("", "Return", 0)
	require.Equal(t, "child", picked)
	require.Zero(t, ctx.Popups.Len())
}

func TestRowCount(t *testing.T) {
	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))

	var picked string

	items := []Item{
		{Text: "Cube", OnClick: func() { picked = "Cube" }},
		{Text: "Sphere", OnClick: func() { picked = "Sphere" }},
		{Text: "Tools", Sub: []Item{
			{Text: "Cylinder", OnClick: func() { picked = "Cylinder" }},
		}},
	}
	(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

	menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()
	require.Equal(t, 3, RowCount(menu))

	ctx.Key("s", "s", 0)
	ctx.Key("p", "p", 0)
	require.Equal(t, 1, RowCount(menu))
	require.Equal(t, 0, menu.Hot)
	require.Equal(t, "Sphere", RowText(menu, 0))
	ctx.Key("", "Return", 0)
	require.Equal(t, "Sphere", picked)
	// submenu leaves are searchable by their full path
	(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

	menu = rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()
	ctx.Key("l", "l", 0)
	ctx.Key("i", "i", 0)
	ctx.Key("n", "n", 0)
	ctx.Key("d", "d", 0)
	require.Equal(t, 1, RowCount(menu))
	require.Equal(t, "Tools \u25b8 Cylinder", RowText(menu, 0))

	ctx.Key("", "Return", 0)
	require.Equal(t, "Cylinder", picked)

	// Escape clears the query before closing
	(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

	menu = rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()
	ctx.Key("l", "l", 0)
	ctx.Key("i", "i", 0)
	ctx.Key("n", "n", 0)
	ctx.Key("d", "d", 0)
	require.Equal(t, 1, RowCount(menu))
	ctx.Key("", "Escape", 0)

	require.Equal(t, 1, ctx.Popups.Len())
	require.Equal(t, 3, RowCount(menu))
	ctx.Key("", "Escape", 0)
	require.Zero(t, ctx.Popups.Len())
}

func TestMenu_Wheel(t *testing.T) {
	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
	defer ctx.Free()

	items := make([]Item, 40)
	for i := range items {
		items[i] = Item{Text: "Action"}
	}

	items[1].Text = "-"

	picked := false

	items[39] = Item{Text: "Last", OnClick: func() { picked = true }}
	(&Menu{Items: items, Title: "Title"}).OpenAt(ctx, root, 395, 295)

	m := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()
	require.LessOrEqual(t, m.Y+m.H, ctx.WinH)
	ctx.Key("", "End", 0)

	require.Equal(t, 39, m.Hot)
	require.LessOrEqual(t, m.RowRect(39).Max.Y, ctx.WinH)
	ctx.Key("", "Home", 0)
	require.Equal(t, m.Y+menuPad(m)+rasm.RendererOf(m).Unit(), m.RowRect(0).Min.Y)

	x, y := m.X+m.W/2, m.Y+m.H/2
	require.Equal(t, 1, ctx.Wheel(x, y, -100, 0))

	_, drawErr := ctx.Render(gpu.NewRaster(400, 300), 400, 300, true)
	require.NoError(t, drawErr)
	require.Equal(t, -1, menuRowAt(m, m.Y+menuPad(m)+1))

	last := m.RowRect(39)
	require.LessOrEqual(t, last.Max.Y, ctx.WinH)

	y = last.Min.Y + last.Dy()/2
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	require.True(t, picked)
}

func TestMenu_Placement(t *testing.T) {
	t.Run("explicit capture keeps shortcuts away from unrelated editors", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
		s := coretest.New(root, 400, 360)

		defer s.Close()

		s.Ctx.FocusNode(field)

		popup := rasm.Init(&Menu{Items: []Item{{Text: "Open"}}})

		popup.Placement().CaptureKeys = true
		s.Ctx.Popups.Open(popup, root, nil)
		s.Frame()
		s.Key("", "Delete", 0)
		require.Equal(t, "one two", field.Text)
		require.True(t, field.HasSelection())
		require.Same(t, &popup.Base, s.Ctx.Popups.At(0))
	})

	t.Run("WideFilteredPath", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
		defer ctx.Free()

		parent := strings.Repeat("é", 300)
		leaf := Item{Text: "Target", Shortcut: "Ctrl+T"}
		(&Menu{Items: []Item{{Text: parent, Sub: []Item{leaf}}}}).OpenAt(ctx, root, 10, 10)

		m := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
		ctx.Key("target", "t", 0)

		_, drawErr := ctx.Render(gpu.NewRaster(400, 300), 400, 300, true)
		require.NoError(t, drawErr)
		require.Equal(t, parent+" ▸ Target", m.RowText(0))
		require.LessOrEqual(t, m.X+m.W, ctx.WinW)
	})

	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))

	items := make([]Item, 0, 6)

	for range 6 {
		items = append(items, Item{Text: "Item"})
	}

	(&Menu{Items: items}).OpenAt(ctx, root, 395, 295)

	menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()

	w, h := rasm.Natural(menu, ctx.RD)

	require.Equal(t, scalar.IRound(400-w), menu.X)
	require.Equal(t, scalar.IRound(max(0, 295-h)), menu.Y)
	require.GreaterOrEqual(t, menu.X, 0)
	require.LessOrEqual(t, menu.X+menu.W, 400)
	require.GreaterOrEqual(t, menu.Y, 0)
	require.LessOrEqual(t, menu.Y+menu.H, 300)

	// below the owner
	owner := rasm.Init(&text.Text{String: "Menu"}).BaseWidget()

	root.Add(owner)
	ctx.Layout()
	(&Menu{Items: items}).Open(ctx, owner)

	menu2 := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()
	require.Equal(t, owner.Y+owner.H, menu2.Y)
	require.Equal(t, owner.X, menu2.X)

	// a submenu beside the row flips left when it does not fit
	sub := rasm.Init(&Menu{Items: items})
	pl := sub.Placement()

	pl.SideX, pl.SideY, pl.SideXL = 380, 100, 300

	ctx.Popups.Open(sub, root, nil)

	sw, _ := rasm.Natural(sub, ctx.RD)
	require.Equal(t, scalar.IRound(max(0, 300-sw)), sub.X)
	require.Equal(t, max(0, min(100, 300-sub.H)), sub.Y)
}

func TestMenuFitPath(t *testing.T) {
	rd := rasm.NewRenderer()
	path := strings.Repeat("é", 80) + " ▸ Target"
	short := "… ▸ Target"

	require.Equal(t, path, menuFitPath(rd, path, 2000))
	require.Equal(t, short, menuFitPath(rd, path, 150))
	require.Equal(t, "Target", menuFitPath(rd, path, 10))
}

func TestMenuIndex(t *testing.T) {
	long := strings.Repeat("x", 400)
	out := menuIndex([]Item{{Text: long, Sub: []Item{{Text: long}}}}, nil)
	require.Len(t, out, 1)
	require.Equal(t, long+" ▸ "+long, out[0].leaf.item().Text)

	label := strings.Repeat("y", 510) + "é"

	out = menuIndex([]Item{{Text: label}}, out)
	require.Len(t, out, 1)
	require.Equal(t, label, out[0].leaf.item().Text)
}

func TestMenuSearchKey(t *testing.T) {
	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
	label := strings.Repeat("a", 126) + "é"
	(&Menu{Items: []Item{{Text: label}}}).OpenAt(ctx, root, 20, 20)

	m := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	ctx.Layout()
	ctx.Key(label, "", 0)
	require.Equal(t, label, m.query)
	require.Equal(t, label, m.RowText(0))
}

func TestMenuItems(t *testing.T) {
	rd := rasm.NewRenderer()
	ctx, root := coretest.A11yRig(t, &column.Column{})

	defer ctx.Free()

	picked := 0
	items := []Item{
		{Text: "Alpha", Shortcut: "Ctrl+A", OnClick: func() { picked = 1 }},
		{Text: "-"},
		{Text: "Beta", Checked: new(true)},
		{Text: "Gamma", Disabled: true},
	}
	(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)

	menu := rasm.As[*Menu](ctx.Popups.At(ctx.Popups.Len() - 1))
	w, h := rasm.Natural(menu, rd)
	rasm.Arrange(menu, menu.LayoutRect.Xmin, menu.LayoutRect.Ymin, w, h, rd)

	nodes, _ := a11y.Tree(ctx, "")
	coretest.A11yByRole(t, nodes, a11y.RoleMenu)

	alpha := coretest.A11yByName(t, nodes, "Alpha")
	require.Equal(t, uint16(a11y.RoleMenuItem), alpha.Role)
	require.Equal(t, "Ctrl+A", alpha.Description)
	require.NotZero(t, alpha.Flags&a11y.Clickable)
	require.NotZero(t, alpha.Flags&a11y.Focusable)

	r := RowRect(menu, 0)
	require.Equal(t, [4]float32{float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())},
		[4]float32{alpha.X, alpha.Y, alpha.W, alpha.H})

	beta := coretest.A11yByName(t, nodes, "Beta")
	require.Equal(t, uint16(a11y.RoleMenuItemCheckbox), beta.Role)
	require.NotZero(t, beta.Flags&a11y.Checkable)
	require.NotZero(t, beta.Flags&a11y.Checked)

	gamma := coretest.A11yByName(t, nodes, "Gamma")
	require.NotZero(t, gamma.Flags&a11y.Disabled)
	require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "-")) // separators are looked through

	// a reader focuses and then clicks a row
	require.True(t, a11y.Action(ctx, &a11y.Request{ID: alpha.ID, Action: a11y.Focus}))
	require.Equal(t, 0, menu.Hot)
	require.True(t, a11y.Action(ctx, &a11y.Request{ID: alpha.ID, Action: a11y.Click}))
	require.Equal(t, 1, picked)
	require.Zero(t, ctx.Popups.Len())
}

func TestRowText(t *testing.T) {
	items := []Item{{Text: "A", OnClick: func() {}, Sub: []Item{{Text: "B"}}}}
	menu := rasm.Init(&Menu{Items: items}).BaseWidget()
	require.Equal(t, 1, RowCount(menu))
	require.Equal(t, "A", RowText(menu, 0))

	items[0].Text = "changed"

	require.Equal(t, "A", RowText(menu, 0))
}

func (*contextProvider) ContextItems() []rasm.MenuItem {
	items := make([]rasm.MenuItem, 17)
	for i := range items {
		items[i] = rasm.MenuItem{Text: "Action", Enabled: 1}
	}

	items[16].Text = "Last"

	return items
}

func TestOpenContextMenu(t *testing.T) {
	t.Run("IME redirect cancels the context menu", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "draft", Live: true})
		other := rasm.Init(&textfield.TextField{})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, other}}), 400, 360)

		defer s.Close()

		Bind(s.Ctx)
		s.Ctx.FocusNode(field)
		s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "界"})

		field.BeforeChange = func() { s.Ctx.FocusNode(other) }

		s.Ctx.ContextMenu(10, 10, 0)
		require.Same(t, &other.Base, s.Focus())
		require.Zero(t, s.Ctx.Popups.Len())
		require.Equal(t, "界", field.Text)
	})

	t.Run("delivered context click captures typing", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "draft", Live: true})
		s := coretest.New(field, 400, 360)

		defer s.Close()

		Bind(s.Ctx)
		s.Ctx.FocusNode(field)
		s.Ctx.Deliver(field, rasm.PointerEvent{N: &field.Base, Kind: rasm.EvContextClick, X: 10, Y: 10})
		s.Key("x", "x", 0)
		require.Equal(t, "draft", field.Text)
		require.Equal(t, "x", rasm.As[*Menu](s.Ctx.Popups.At(0)).query)
	})

	t.Run("direct popup opened by a context click captures typing", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
		s := coretest.New(rasm.Init(&column.Column{Padding: 70, Content: []rasm.Widget{field}}), 400, 360)

		defer s.Close()

		ctx := s.Ctx
		rasm.BindEvent(ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
			ctx.Popups.Open(rasm.Init(&Menu{Items: FromSpec(selectionmenu.Items(&field.Base, 85, 80))}), field, nil)
		})

		ctx.FocusNode(field)
		s.Frame()
		ctx.ContextMenu(85, 80, 0)
		s.Frame()
		s.Key("x", "x", 0)
		require.Equal(t, "one two", field.Text)
		require.True(t, field.HasSelection())
		require.Equal(t, "x", rasm.As[*Menu](ctx.Popups.At(0)).query)
	})

	t.Run("value menu commits the slider before copying", func(t *testing.T) {
		field := rasm.Init(&slider.Slider{Label: text.Text{String: "Value"}, Value: 0.5})
		s := menuSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{field}}))
		field.Activate()
		s.Key("0.75", "", 0)
		s.Ctx.ContextMenu(30, 10, 0)
		s.Frame()
		clickAction(t, s, "Copy Value")
		require.InDelta(t, 0.75, field.Value, 1e-6)
		require.Contains(t, s.Clipboard(), "0.75")
	})

	for _, when := range []string{"before", "after"} {
		t.Run("composition starts "+when+" menu opens", func(t *testing.T) {
			field := rasm.Init(&textarea.Textarea{Text: "draft"})
			s := menuSession(t, field)
			s.Ctx.FocusNode(field)

			if when == "before" {
				s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			}

			s.Ctx.ContextMenu(30, 10, 0)

			if when == "after" {
				s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			}

			require.Equal(t, 1, s.Ctx.Popups.Len())
			require.True(t, s.Ctx.IME.Composing())
			s.Key("", "Escape", 0)
			require.Zero(t, s.Ctx.Popups.Len())
			require.True(t, s.Ctx.IME.Composing())
			require.Same(t, &field.Base, s.Ctx.Focus)
			require.Equal(t, "draft", field.TextValue())
		})
	}

	t.Run("opening a value menu stops shortcut recording", func(t *testing.T) {
		field := rasm.Init(&hotkey.Hotkey{Label: "Shortcut", Text: "F2"})
		s := menuSession(t, field)
		s.Click(10, 10, 0)
		require.True(t, hotkey.Capturing(field))
		s.Ctx.ContextMenu(10, 10, 0)
		require.False(t, hotkey.Capturing(field))
		require.Nil(t, s.Ctx.Focus)
		require.Equal(t, "Copy Value", RowText(s.Ctx.Popups.At(0), 0))
	})

	t.Run("nested editor shortcuts close only the context menu", func(t *testing.T) {
		s := menuSession(t, rasm.Init(&column.Column{}))

		field := rasm.Init(&textfield.TextField{Text: "abc", Live: true})
		panel := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
		s.Ctx.Popups.Open(panel, s.Ctx.Root(), nil)
		rasm.Arrange(panel, 10, 10, 300, 100, s.Ctx.RD)
		s.Ctx.FocusNode(field)
		s.Ctx.ContextMenu(30, 20, 0)
		require.Equal(t, 2, s.Ctx.Popups.Len())

		s.Key("", "Delete", 0)
		require.Empty(t, field.Text)
		require.Same(t, &field.Base, s.Ctx.Focus)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Same(t, &panel.Base, s.Ctx.Popups.At(0))
		s.Key("", "z", input.Ctrl)
		require.Equal(t, "abc", field.Text)
	})

	for _, tc := range []struct {
		name, want string
		ok         bool
	}{
		{name: "unavailable", want: "draft"},
		{name: "empty", ok: true},
		{name: "focus moved", ok: true, want: "draft"},
		{name: "detached", ok: true, want: "draft"},
	} {
		t.Run("paste/"+tc.name, func(t *testing.T) {
			field := rasm.Init(&textfield.TextField{Text: "draft", Live: true})
			other := rasm.Init(&textfield.TextField{Text: "other", Live: true})
			s := menuSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{field, other}}))

			defer s.Ctx.SetHost(s.Ctx.Host)

			s.Ctx.SetHost(rasm.HostFuncs{ClipGetFunc: func() (string, bool) {
				switch tc.name {
				case "focus moved":
					s.Ctx.FocusNode(other)
				case "detached":
					field.Free()
				default:
					return "", tc.ok
				}

				return "PASTE", true
			}})
			s.Ctx.FocusNode(field)
			s.Ctx.ContextMenu(10, 10, 0)
			s.Frame()
			clickAction(t, s, "Paste")
			require.Equal(t, tc.want, field.Text)
			require.Equal(t, "other", other.Text)
		})
	}

	t.Run("paste uses the editor image handler", func(t *testing.T) {
		var got rasm.ClipboardImage

		area := rasm.Init(&textarea.Textarea{Text: "draft", OnPasteImage: func(img rasm.ClipboardImage) { got = img }})
		s := menuSession(t, area)
		s.SetClipboard("old")

		want := rasm.ClipboardImage{MIME: "image/png", Data: []byte{0, 255}}

		defer s.Ctx.SetHost(s.Ctx.Host)

		s.Ctx.SetHost(rasm.HostFuncs{ClipImageFunc: func() (rasm.ClipboardImage, bool) { return want, true }})
		s.Ctx.FocusNode(area)
		s.Ctx.ContextMenu(10, 10, 0)
		s.Frame()
		clickAction(t, s, "Paste")
		require.Equal(t, want, got)
		require.Equal(t, "draft", area.TextValue())
	})

	t.Run("paste takes one clipboard snapshot including leading line breaks", func(t *testing.T) {
		area := rasm.Init(&textarea.Textarea{Text: "replace", Rows: 3})
		s := menuSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{area}}))

		reads := 0

		defer s.Ctx.SetHost(s.Ctx.Host)

		s.Ctx.SetHost(rasm.HostFuncs{ClipGetFunc: func() (string, bool) {
			reads++
			if reads == 1 {
				return "\nαβ", true
			}

			return "", true
		}})
		s.Frame()
		s.Ctx.FocusNode(area)
		s.Key("", "a", input.Ctrl)
		s.Ctx.ContextMenu(10, 10, 0)
		s.Frame()
		clickAction(t, s, "Paste")

		require.Equal(t, 1, reads)
		require.Equal(t, "\nαβ", area.TextValue())
	})

	t.Run("shortcuts and menu navigation share the search edit", func(t *testing.T) {
		field := rasm.Init(&search.Search{Text: "café"})
		s := menuSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{field}}))
		s.Frame()
		s.Ctx.ContextMenu(80, 10, 0)
		s.Frame()
		s.Key("", "End", 0)
		s.Key("", "Return", 0)
		require.Zero(t, s.Ctx.Popups.Len())
		s.Key("", "x", input.Ctrl)

		require.Equal(t, "café", s.Clipboard())
		require.Empty(t, field.Edit.Text)
		s.Key("", "v", input.Ctrl)
		s.Key("", "a", input.Ctrl)
		s.Ctx.ContextMenu(80, 10, 0)
		s.SetClipboard("other")
		s.Key("", "c", input.Ctrl)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Equal(t, "café", s.Clipboard())

		s.Frame()
	})

	t.Run("right click preserves the selection and edit history", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
		s := menuSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{field}}))
		s.Frame()

		x, y := field.X+s.Ctx.RD.Pad(), field.Y+field.H/2
		s.Press(x, y, 0)
		s.Motion(x+scalar.IRound(s.Ctx.RD.TextWidth("one", false)), y, input.Button1)
		s.Release(x+scalar.IRound(s.Ctx.RD.TextWidth("one", false)), y, 0)
		require.NotNil(t, field.Edit)

		edit := field.Edit
		require.Equal(t, 3, edit.Caret)

		for _, step := range []struct{ action, want string }{
			{"Copy", "one two"},
			{"Cut", " two"},
			{"Paste", "one two"},
			{"Undo", " two"},
			{"Redo", "one two"},
			{"Select All", "one two"},
			{"Delete", ""},
		} {
			s.Ctx.ContextMenu(x+3, y, 0)
			s.Frame()
			require.Same(t, edit, field.Edit)
			clickAction(t, s, step.action)
			require.Same(t, edit, field.Edit)
			require.Equal(t, step.want, field.Text, step.action)
			require.Equal(t, "one", s.Clipboard())
		}
	})

	t.Run("multiline menu dismisses without clearing focus", func(t *testing.T) {
		area := rasm.Init(&textarea.Textarea{Text: "one\ntwo", Rows: 4})
		s := menuSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{area}}))
		s.Frame()
		s.Ctx.ContextMenu(10, 10, 0)
		s.Frame()
		clickAction(t, s, "Select All")

		s.Ctx.ContextMenu(10, 10, 0)
		s.Key("", "Escape", 0)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Same(t, &area.Base, s.Ctx.Focus)

		s.Key("", "c", input.Ctrl)
		require.Equal(t, "one\ntwo", s.Clipboard())
		s.Ctx.ContextMenu(10, 10, 0)
		s.Frame()
		clickAction(t, s, "Cut")
		require.Empty(t, area.TextValue())
		s.Key("", "z", input.Ctrl)
		require.Equal(t, "one\ntwo", area.TextValue())
	})

	t.Run("AllProviderActions", func(t *testing.T) {
		root := &contextProvider{}
		rasm.InitBase(root)

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.WinW, ctx.WinH = 400, 600
		Bind(ctx)
		ctx.Deliver(root, rasm.PointerEvent{N: &root.Base, Kind: rasm.EvContextClick})
		require.Equal(t, 1, ctx.Popups.Len())
		require.Equal(t, "Last", rasm.As[*Menu](ctx.Popups.At(0)).RowText(16))
	})

	t.Run("StandaloneValueMenu", func(t *testing.T) {
		value := rasm.Init(&slider.Slider{Label: text.Text{String: "Value"}, Value: 0.5})
		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{value}}))

		defer ctx.Free()

		ctx.WinW, ctx.WinH = 400, 300
		ctx.Root().W, ctx.Root().H = ctx.WinW, ctx.WinH
		value.W, value.H = 120, 30

		rasm.Bind(ctx)
		Bind(ctx)
		ctx.ContextMenu(10, 15, 0)
		require.Equal(t, 1, ctx.Popups.Len())
		require.Same(t, value.BaseWidget(), ctx.Popups.At(0).Parent())
		require.Equal(t, "Copy Value", rasm.As[*Menu](ctx.Popups.At(0)).RowText(0))

		ctx.Popups.CloseAll()
		ctx.ContextMenu(10, 15, input.FromTouch)
		require.Equal(t, 1, ctx.Popups.Len())
		require.Same(t, value.BaseWidget(), ctx.Popups.At(0).Parent())
	})
}

func TestBind(t *testing.T) {
	t.Run("BindPreservesCustomContextClick", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		calls := 0

		rasm.BindEvent(ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) { calls++ })
		Bind(ctx)
		Bind(ctx)
		ctx.Deliver(ctx.Root(), rasm.PointerEvent{N: ctx.Root(), Kind: rasm.EvContextClick})
		require.Equal(t, 1, calls)
	})
	t.Run("BindOnUnbind", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		calls := 0

		rasm.On(root, rasm.Handlers{Click: func() { calls++ }})
		Bind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root.BaseWidget()})
		require.Equal(t, 1, calls)
		rasm.Unbind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root.BaseWidget()})
		require.Equal(t, 1, calls)

		Bind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root.BaseWidget()})
		require.Equal(t, 2, calls)
	})
}

func TestOpenPalette(t *testing.T) {
	t.Run("Enter breaks length ties by menu order unless history wins", func(t *testing.T) {
		const labels = "ABCDEFGHIJKL"

		s := menuSession(t, rasm.Init(&column.Column{}))
		picked := ""
		items := make([]Item, 1+len(labels))

		items[0].Text = "Cube collection"

		for i, label := range labels {
			name := "Cube " + string(label)

			items[i+1] = Item{Text: name, OnClick: func() { picked = name }}
		}

		var history RecentSearches

		for _, want := range []string{"Cube A", "Cube L"} {
			if want == "Cube L" {
				history.Add(want)
			}

			OpenPalette(s.Ctx, items, &history)
			s.Key("c", "", 0)
			s.Key("", "Return", 0)
			require.Equal(t, want, picked)
		}
	})

	t.Run("context click on root editor keeps palette capture", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "draft", Live: true})
		s := coretest.New(field, 640, 480)

		defer s.Close()

		rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
			OpenPalette(s.Ctx, []Item{{Text: "Open"}}, nil)
		})

		s.Ctx.FocusNode(field)
		s.Ctx.ContextMenu(10, 10, 0)
		s.Key("", "Delete", 0)
		require.Equal(t, "draft", field.Text)
		require.True(t, field.HasSelection())
		require.Equal(t, 1, s.Ctx.Popups.Len())
	})

	t.Run("commands undo independently", func(t *testing.T) {
		value := rasm.Init(&slider.Slider{})
		s := coretest.New(value, 640, 480)

		defer s.Close()

		for _, v := range []float64{0.25, 0.75} {
			OpenPalette(s.Ctx, []Item{{Text: "Set", OnClick: func() { value.SetValue(v) }}}, nil)
			s.Key("", "Return", 0)
			s.KeyRelease("Return", 0)
			require.InDelta(t, v, value.Value, 0)
		}

		require.True(t, s.Ctx.History.Undo())
		require.InDelta(t, 0.25, value.Value, 0)
	})

	t.Run("IME owns Escape during composition", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "draft"})
		s := coretest.New(field, 640, 480)

		defer s.Close()

		s.Ctx.FocusNode(field)
		require.Equal(t, 1, s.Ctx.IME.Event(rasm.ImeCompositionStart, nil))
		OpenPalette(s.Ctx, []Item{{Text: "Open"}}, nil)
		require.True(t, s.Ctx.IME.Composing())
		s.Key("", "Escape", 0)
		require.Equal(t, 1, s.Ctx.Popups.Len())
	})

	t.Run("pointer selection retains editor focus", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "draft"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field}}), 640, 480)

		defer s.Close()

		s.Ctx.FocusNode(field)

		edit := field.Edit

		OpenPalette(s.Ctx, []Item{{Text: "Open"}}, nil)
		s.Frame()
		clickAction(t, s, "Open")
		require.Same(t, &field.Base, s.Ctx.Focus)
		require.Same(t, edit, field.Edit)
	})

	field := rasm.Init(&textarea.Textarea{Text: "draft"})
	ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{field}}))

	defer ctx.Free()

	Bind(ctx)
	ctx.Configure(640, 480)
	ctx.FocusNode(field)

	picked := false

	var history RecentSearches

	OpenPalette(ctx, []Item{
		{Text: "Disabled", Disabled: true},
		Separator(),
		{Text: "File", Sub: []Item{
			{Text: "Save"},
			{Text: "Open", OnClick: func() { picked = true }},
		}},
	}, &history)

	m := rasm.As[*Menu](ctx.Popups.At(0))
	require.NotNil(t, m)

	_, drawErr := ctx.Render(gpu.NewRaster(640, 480), 640, 480, true)

	require.NoError(t, drawErr)
	require.Equal(t, 3, m.RowCount())
	require.Equal(t, 1, m.Hot)
	ctx.Key("open", "", 0)
	require.Equal(t, 1, m.RowCount())
	require.Contains(t, m.RowText(0), "Open")
	ctx.Key("", "Return", 0)

	require.True(t, picked)
	require.Zero(t, ctx.Popups.Len())
	require.Same(t, &field.Base, ctx.Focus)
	require.Equal(t, "draft", field.TextValue())

	choices := []Item{{Text: "cube a"}, {Text: "cube b"}}
	OpenPalette(ctx, choices, &history)
	ctx.Key("cube b", "", 0)
	ctx.Key("", "Return", 0)
	require.Zero(t, ctx.Popups.Len())

	for _, tc := range []struct {
		history *RecentSearches
		first   string
	}{{&history, "cube b"}, {nil, "cube a"}, {&RecentSearches{}, "cube a"}} {
		OpenPalette(ctx, choices, tc.history)
		ctx.Key("c", "", 0)
		require.Equal(t, tc.first, RowText(ctx.Popups.At(0), 0))
		ctx.Popups.CloseAll()
	}
}

func TestMenu_Open(t *testing.T) {
	t.Run("root editor is the default context menu anchor", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "draft", Live: true})
		s := coretest.New(field, 400, 360)

		defer s.Close()

		rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
			(&Menu{Items: []Item{{Text: "Exit"}}}).Open(s.Ctx, nil)
		})
		s.Ctx.FocusNode(field)
		s.Ctx.ContextMenu(10, 10, 0)
		s.Key("x", "x", 0)
		require.Equal(t, "draft", field.Text)
		require.Equal(t, "x", rasm.As[*Menu](s.Ctx.Popups.At(0)).query)
	})

	t.Run("programmatic menu preserves pending composition", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "one two"})
		s := coretest.New(field, 400, 360)

		defer s.Close()

		ctx := s.Ctx
		ctx.FocusNode(field)
		s.Key("", "End", 0)
		ctx.IME.Event(rasm.ImeCompositionStart, nil)
		ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "界"})
		(&Menu{Items: []Item{{Text: "Open"}}}).Open(ctx, field)
		ctx.EndEdit(true)
		require.Equal(t, "one two界", field.Text)
	})

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)
	Bind(ctx)
	ctx.Configure(320, 240)

	var picked string

	menu := &Menu{Items: []Item{
		{Text: "New"},
		Separator(),
		{Text: "Quit", OnClick: func() { picked = "quit" }},
	}, OnPick: func(text string) { picked = text }}
	menu.Open(ctx, root)
	require.Same(t, &menu.Base, ctx.Popups.At(0))
	require.Equal(t, 1, ctx.Popups.Len())
	require.Equal(t, "menu", menu.Type())
	require.Equal(t, "New", RowText(menu, 0))
	require.Equal(t, "-", RowText(menu, 1))

	// lay the popup out before clicking its first row
	_, err := ctx.Render(gpu.NewRaster(320, 240), 320, 240, true)
	require.NoError(t, err)

	row := RowRect(menu, 0)
	ctx.Press(row.Min.X+4, row.Min.Y+row.Dy()/2, 0)
	ctx.Release(row.Min.X+4, row.Min.Y+row.Dy()/2, 0)
	require.Equal(t, "New", picked)
	require.Equal(t, 0, ctx.Popups.Len())
}

func TestRecentSearches_Add(t *testing.T) {
	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))

	var h RecentSearches

	(&Menu{Items: []Item{
		{Text: "cube a"}, {Text: "cube b"}, {Text: "cube c"},
	}, History: &h}).OpenAt(ctx, root, 20, 20)

	m := rasm.As[*Menu](ctx.Popups.At(0))
	ctx.Layout()
	ctx.Key("c", "", 0)
	require.Equal(t, "cube a", m.RowText(0))

	first := &menuItems(m)[0]

	h.Add("cube c")
	h.Add("cube b")
	ctx.Key("u", "", 0)
	require.Equal(t, "cube a", m.RowText(0))

	ctx.Key("", "BackSpace", 0)
	require.NotSame(t, first, &menuItems(m)[0])
	require.Equal(t, "cube b", m.RowText(0))
	require.Equal(t, "cube c", m.RowText(1))
	require.Equal(t, "cube a", m.RowText(2))

	h.Enable(false)
	ctx.Key("", "Escape", 0)
	ctx.Key("c", "", 0)
	require.Equal(t, "cube a", m.RowText(0))

	h.Enable(true)
	h.Clear()
	ctx.Key("", "Escape", 0)
	ctx.Key("c", "", 0)
	require.Equal(t, "cube a", m.RowText(0))
}

func TestRecentSearches_Save(t *testing.T) {
	t.Run("RecentSearchesSaveLoad", func(t *testing.T) {
		var h RecentSearches

		h.Add("first")
		h.Add("second")

		const name = "recent-searches.txt"

		dir := t.TempDir()
		path := filepath.Join(dir, name)
		require.NoError(t, h.Save(path))

		data, err := fs.ReadFile(os.DirFS(dir), name)
		require.NoError(t, err)
		require.Equal(t, "first\nsecond\n", string(data)) // oldest first

		h.Clear()
		require.NoError(t, h.Load(path))
		require.Equal(t, 0, h.times["first"])
		require.Equal(t, 1, h.times["second"])

		// The trailing newline adds no entry, so the next add gets time 2.
		_, ok := h.times[""]
		require.False(t, ok)
		h.Add("third")
		require.Equal(t, 2, h.times["third"])

		// save -> load -> save is byte-identical
		require.NoError(t, h.Save(path))

		data2, err := fs.ReadFile(os.DirFS(dir), name)
		require.NoError(t, err)
		require.Equal(t, "first\nsecond\nthird\n", string(data2))
	})

	t.Run("RecentSearchesSaveAfterFailedLoadKeepsFile", func(t *testing.T) {
		var h RecentSearches

		dir := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.Mkdir(dir, 0o750))
		require.Error(t, h.Load(dir))
		require.NoError(t, h.Save(dir))
		require.DirExists(t, dir)
	})

	t.Run("RecentSearchesSaveWithoutClearKeepsFile", func(t *testing.T) {
		var h RecentSearches

		path := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.WriteFile(path, []byte("keep\n"), 0o600))
		require.NoError(t, h.Load(filepath.Join(t.TempDir(), "missing")))
		require.NoError(t, h.Save(path))
		require.FileExists(t, path)
	})
}

func TestRecentSearches_Clear(t *testing.T) {
	t.Run("RecentSearchesClearInPlace", func(t *testing.T) {
		var h RecentSearches

		h.Add("x")

		times := h.times
		h.Clear()
		require.Empty(t, times)
	})

	t.Run("RecentSearchesClearPersists", func(t *testing.T) {
		var h RecentSearches

		path := filepath.Join(t.TempDir(), "recent")

		h.Add("a")
		require.NoError(t, h.Save(path))
		require.FileExists(t, path)

		h.Clear()
		require.NoError(t, h.Save(path))
		require.NoFileExists(t, path)
		require.NoError(t, h.Save(path)) // already gone
		require.NoError(t, h.Load(path))
		require.Empty(t, h.times)
	})
}

func TestRecentSearches_Load(t *testing.T) {
	t.Run("RecentSearchesLoadLimits", func(t *testing.T) {
		var h RecentSearches

		require.NoError(t, h.Load(t.TempDir()+"/missing"))

		path := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.WriteFile(path, []byte(numberedLines(10050)), 0o600))
		require.NoError(t, h.Load(path))
		require.Len(t, h.times, 10050)
		require.NoError(t, os.WriteFile(path, []byte("first\nlast\n"), 0o600))
		require.NoError(t, h.LoadLimit(path, 5))
		require.Len(t, h.times, 1)
		require.Contains(t, h.times, "last")
	})

	t.Run("RecentSearchesLoadOversized", func(t *testing.T) {
		var h RecentSearches

		load := func(t *testing.T, content string) map[string]int {
			t.Helper()

			path := filepath.Join(t.TempDir(), "recent")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			require.NoError(t, h.Load(path))

			return h.times
		}
		t.Run("partial first line is dropped", func(t *testing.T) {
			got := load(t, strings.Repeat("x", maxRecentBytes)+"\nkeep1\nkeep2\n")
			require.Equal(t, map[string]int{"keep1": 0, "keep2": 1}, got)
		})
		t.Run("multibyte cut", func(t *testing.T) {
			got := load(t, strings.Repeat("é", maxRecentBytes/2)+"é\nkeep\n")
			require.Equal(t, map[string]int{"keep": 0}, got)
		})
		t.Run("boundary on a line start", func(t *testing.T) {
			tail := "keep\n"

			got := load(t, "gone\n"+strings.Repeat("y", maxRecentBytes-len(tail)-1)+"\n"+tail)
			for k := range got {
				require.NotContains(t, k, "gone")
			}

			require.Contains(t, got, "keep")
		})
		t.Run("single oversized line", func(t *testing.T) {
			require.Empty(t, load(t, strings.Repeat("z", 2*maxRecentBytes)))
		})
		t.Run("single oversized line then newline", func(t *testing.T) {
			require.Empty(t, load(t, strings.Repeat("z", 2*maxRecentBytes)+"\n"))
		})
	})
}

func TestExtractNormalizedWords(t *testing.T) {
	words, start := extractNormalizedWords("Add Cube")
	require.Equal(t, []string{"add", "cube"}, words)
	require.Equal(t, 0, start)

	// the menu arrow is a separator and starts a new group
	words, start = extractNormalizedWords("Mesh ▸ Add Cube")
	require.Equal(t, []string{"mesh", "add", "cube"}, words)
	require.Equal(t, 1, start)

	words, start = extractNormalizedWords("a-b_c/d")
	require.Equal(t, []string{"a", "b", "c", "d"}, words)
	require.Equal(t, 0, start)

	words, start = extractNormalizedWords("ÄPFEL Straße")
	require.Equal(t, []string{"äpfel", "straße"}, words)
	require.Equal(t, 0, start)
}

func TestRuneDistance(t *testing.T) {
	require.Equal(t, 0, runeDistance([]rune("something"), []rune("something"), 20))
	require.Equal(t, 1, runeDistance([]rune("ca"), []rune("ac"), 20)) // transposition
	require.Equal(t, 1, runeDistance([]rune("hello"), []rune("hell"), 20))
	require.Equal(t, 1, runeDistance([]rune("ab"), []rune("b"), 20)) // one deletion
	require.Equal(t, 3, runeDistance([]rune(""), []rune("abc"), 20))
	require.Equal(t, 1, runeDistance([]rune("é"), []rune("e"), 20))
}

func TestGetFuzzyMatchErrors(t *testing.T) {
	t.Run("AdjacentWindowAtThreshold", func(t *testing.T) {
		require.Equal(t, 4, getFuzzyMatchErrors("abcdefgh", "aabXdeYfZWhQ"))
	})

	t.Run("LongDivergentSuffix", func(t *testing.T) {
		prefix := strings.Repeat("a", 256)
		require.Equal(
			t,
			-1,
			getFuzzyMatchErrors(prefix+strings.Repeat("c", 100000), prefix+strings.Repeat("b", 100000)),
		)
	})

	require.Equal(t, 0, getFuzzyMatchErrors("cube", "add cube")) // substring
	require.Equal(t, 1, getFuzzyMatchErrors("cude", "cube"))     // one substitution
	require.Equal(t, -1, getFuzzyMatchErrors("xyz", "add cube"))
	require.Equal(t, -1, getFuzzyMatchErrors("x", "add cube")) // single char, absent
}

func TestMenuFilter(t *testing.T) {
	t.Run("clearing search releases sources and reuses words", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, &column.Column{})
		m := &Menu{Items: []Item{{Text: "Cube"}}}
		m.OpenAt(ctx, root, 20, 20)
		ctx.Key("c", "", 0)
		require.Same(t, &m.Items[0], m.index[0].leaf.source)

		words := m.index[0].words

		ctx.Key("", "Escape", 0)

		m.Items = CloneItems(m.Items)
		require.Nil(t, m.index[0].leaf.source)
		ctx.Key("c", "", 0)
		require.Same(t, &words[0], &m.index[0].words[0])
		require.Same(t, &m.Items[0], m.sources[0])
	})

	for _, edit := range []string{"rename", "disable parent", "replace items"} {
		t.Run(edit+" between keystrokes", func(t *testing.T) {
			ctx, root := coretest.MenuRig(t, &column.Column{})
			m := &Menu{Items: []Item{{
				Text: "Add", Sub: []Item{{Text: "Cube"}},
			}}}
			m.OpenAt(ctx, root, 20, 20)
			ctx.Key("c", "", 0)
			require.Equal(t, "Add ▸ Cube", m.RowText(0))

			switch edit {
			case "rename":
				m.Items[0].Text = "Create"
				m.Items[0].Sub[0].Text = "Cylinder"

				ctx.Key("ylinder", "", 0)
				require.Equal(t, "Create ▸ Cylinder", m.RowText(0))
			case "disable parent":
				m.Items[0].Disabled = true

				ctx.Key("u", "", 0)
				ctx.Key("", "Return", 0)
				require.Equal(t, 1, ctx.Popups.Len())
			case "replace items":
				m.Items = CloneItems(m.Items)

				ctx.Key("u", "", 0)

				var row a11y.Node

				require.True(t, m.A11yItem(0, &row))
				require.Equal(t, a11y.ItemID(&m.Items[0].Sub[0], 0), row.ID)
			}
		})
	}

	for _, tc := range []struct {
		name, query  string
		labels, want []string
	}{
		{"exact and ties", "cube", []string{"cube a", "cube", "cubes long", "cube x", "cube y"}, []string{"cube", "cube a", "cube x", "cube y", "cubes long"}},
		{"Unicode", "äPF", []string{"Apfel", "Äpfel"}, []string{"Äpfel"}},
		{"fuzzy", "ad cu", []string{"Add Cube", "Add Cylinder", "Add Camera", "Apply Scale", "Delete"}, []string{"Add Cube", "Add Cylinder", "Add Camera", "Apply Scale"}},
		{"initials", "msfv", []string{"Mark Sharp from Vertices"}, []string{"Mark Sharp from Vertices"}},
		{"partial words", "rocc", []string{"rotate edge ccw"}, []string{"rotate edge ccw"}},
		{"word order", "bose", []string{"select boundary"}, nil},
		{"deprecated", "thing", []string{"old thing (deprecated)", "new thing"}, []string{"new thing", "old thing (deprecated)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
			items := make([]Item, 0, len(tc.labels))

			for _, label := range tc.labels {
				items = append(items, Item{Text: label})
			}

			(&Menu{Items: items}).OpenAt(ctx, root, 20, 20)
			ctx.Layout()
			ctx.Key(tc.query, "", 0)

			m := rasm.As[*Menu](ctx.Popups.At(0))
			require.Equal(t, len(tc.want), m.RowCount())

			for i, label := range tc.want {
				require.Equal(t, label, m.RowText(i))
			}
		})
	}

	t.Run("shorter path wins equal leaves", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
		a11y.Install(ctx)

		var history RecentSearches

		history.Add("Long Parent ▸ Cube")
		(&Menu{Items: []Item{
			{Text: "Long Parent", Sub: []Item{{Text: "Cube"}}},
			{Text: "A", Sub: []Item{{Text: "Cube"}}},
		}, History: &history}).OpenAt(ctx, root, 20, 20)
		ctx.Layout()
		ctx.Key("c", "", 0)
		ctx.Layout()

		m := rasm.As[*Menu](ctx.Popups.At(0))
		require.Equal(t, "Long Parent ▸ Cube", m.RowText(0))

		nodes, _ := a11y.Tree(ctx, "")
		first := coretest.A11yByName(t, nodes, "Long Parent ▸ Cube")

		ctx.Key("ube", "", 0)
		ctx.Layout()
		require.Equal(t, "A ▸ Cube", m.RowText(0))
		require.Equal(t, "Long Parent ▸ Cube", m.RowText(1))
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: first.ID, Action: a11y.Focus}))
		require.Equal(t, 1, m.HoveredIndex())
	})
	t.Run("leaf before parent", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
		(&Menu{Items: []Item{
			{Text: "Cube", Sub: []Item{{Text: "A"}}},
			{Text: "Mesh", Sub: []Item{{Text: "Cube"}}},
		}}).OpenAt(ctx, root, 20, 20)
		ctx.Layout()
		ctx.Key("cube", "", 0)
		require.Equal(t, "Mesh ▸ Cube", RowText(ctx.Popups.At(0), 0))
		require.Equal(t, "Cube ▸ A", RowText(ctx.Popups.At(0), 1))
	})
	t.Run("LongInitials", func(t *testing.T) {
		m := rasm.Init(&Menu{Items: []Item{{Text: strings.Repeat("a ", 32768)}}})

		m.query = strings.Repeat("a", 16384)
		menuFilter(m)
		require.Equal(t, 1, m.RowCount())
	})
	t.Run("LongQuerySuffix", func(t *testing.T) {
		prefix := strings.Repeat("a", 256)
		m := rasm.Init(&Menu{Items: []Item{{Text: prefix}, {Text: prefix + " unique"}}})

		m.query = prefix + " unique"
		menuFilter(m)
		require.Equal(t, 1, m.RowCount())
		require.Equal(t, m.query, m.RowText(0))
	})
}

func TestCountCodePoints(t *testing.T) {
	require.Equal(t, 2, countCodePoints("ab"))
	require.Equal(t, 1, countCodePoints("a\x00b"), "stops at an embedded NUL")
	require.Equal(t, 1, countCodePoints("a\xc3"), "drops a sequence crossing the end")
	require.Equal(t, 2, countCodePoints("a\xc3\xa9"))
}

func TestItemColors(t *testing.T) {
	style := theme.WCol{
		Inner: color.NRGBA{100, 100, 100, 255}, Text: color.NRGBA{255, 255, 255, 255},
		Outline: color.NRGBA{0, 0, 0, 255}, OutlineSel: color.NRGBA{200, 200, 200, 255},
		TextSel: color.NRGBA{1, 2, 3, 4},
	}
	w := itemColors(&style, rasm.STHover)
	// inner * 0.8 + text * 0.2 = 131
	require.Equal(t, uint8(131), w.Inner.R)
	require.Equal(t, uint8(255), w.Inner.A)
	// Equal parts Outline and OutlineSel yield 100.
	require.Equal(t, uint8(100), w.Outline.R)
	require.Equal(t, [3]uint8{1, 2, 3}, [3]uint8{w.Text.R, w.Text.G, w.Text.B})
	require.Equal(t, uint8(255), w.Text.A)

	w = itemColors(&style, rasm.STDisabled|rasm.STHover)
	require.Equal(t, uint8(128), w.Text.A)
	require.Equal(t, uint8(64), w.Inner.A)
}

func TestValueContextItems(t *testing.T) {
	t.Run("copy-only list lets unsupported keys bubble", func(t *testing.T) {
		w := &list.List{Items: []string{"one", "two"}}
		s := menuSession(t, w)
		s.Motion(10, 10, 0)
		require.Zero(t, s.Key("", "v", input.Ctrl))
		require.Zero(t, s.Key("", "BackSpace", 0))

		s.Ctx.Deliver(w, rasm.PointerEvent{N: &w.Base, Kind: rasm.EvContextClick, X: 10, Y: 10})

		m := rasm.As[*Menu](s.Ctx.Popups.At(0))
		require.NotNil(t, m)
		require.Equal(t, 1, m.RowCount())
		require.Equal(t, "Copy Value", m.RowText(0))
	})

	n := rasm.Init(&slider.Slider{Label: text.Text{String: "Value"}, Value: 0.5, Defval: 0.25, DefaultSet: true})
	items := ValueContextItems(n)
	require.Len(t, items, 4)
	require.Equal(t, "Copy Value", items[0].Text)
	require.Equal(t, "-", items[2].Text)
	require.NotNil(t, items[3].Fn)
	items[3].Fn(nil) // reset to default
	require.InDelta(t, 0.25, n.Value, 0)
}

func menuSession(t *testing.T, root rasm.Widget) *coretest.Session {
	t.Helper()

	s := coretest.New(root, 480, 360)
	t.Cleanup(s.Close)
	Bind(s.Ctx)

	return s
}

func clickAction(t *testing.T, s *coretest.Session, action string) {
	t.Helper()
	require.Equal(t, 1, s.Ctx.Popups.Len())

	m := rasm.As[*Menu](s.Ctx.Popups.At(0))
	for i := range m.RowCount() {
		if m.RowText(i) != action {
			continue
		}

		r := m.RowRect(i)
		s.Click(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2, 0)
		s.Frame()
		require.Zero(t, s.Ctx.Popups.Len(), action)

		return
	}

	t.Fatalf("missing action %q", action)
}

func numberedLines(n int) string {
	var b strings.Builder

	for i := range n {
		b.WriteString(strconv.Itoa(i) + "\n")
	}

	return b.String()
}
