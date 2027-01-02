// SPDX-License-Identifier: GPL-3.0-or-later

package dropdown

import (
	"fmt"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestDropdown_Layout(t *testing.T) {
	t.Run("empty captions keep row height", func(t *testing.T) {
		rd := rasm.NewRenderer()
		base := rasm.Init(&Dropdown{})
		emptyItem := rasm.Init(&Dropdown{Items: []string{""}})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{base, emptyItem}})
		root.SetFontScale(4)

		_, baseHeight := rasm.Natural(base, rd)
		_, emptyHeight := rasm.Natural(emptyItem, rd)
		require.InDelta(t, rd.LayoutUnit(), baseHeight, 0)
		require.InDelta(t, baseHeight, emptyHeight, 0)
	})

	for _, tc := range [][2]float32{{1.25, 1}, {1.25, 1.15}, {1.3, 1.15}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			rd := rasm.NewRenderer()

			rd.ViewScale, rd.TextScale = tc[0], tc[1]

			dd := rasm.Init(&Dropdown{Label: "Mode", Items: []string{"Short", "Widest choice"}})
			dd.SetIcons([]icons.Icon{{}, icons.Checkmark()})

			w, _ := rasm.Natural(dd, rd)
			caption := text.PlainWidth(rd, "Mode: Widest choice")
			required := caption + float32(image.LabelInset(rd)+rd.Unit()+2*rd.Pad())
			require.GreaterOrEqual(t, w, scalar.Ceil(required))

			dd.SetIcons(nil)

			w, _ = rasm.Natural(dd, rd)
			require.GreaterOrEqual(t, w, scalar.Ceil(caption+float32(rd.Unit()+2*rd.Pad())))

			dd.SetIconOnly(true)

			w, h := rasm.Natural(dd, rd)
			require.InDelta(t, 2*rd.LayoutUnit(), w, 0)
			require.InDelta(t, rd.LayoutUnit(), h, 0)
		})
	}

	t.Run("label without choices", func(t *testing.T) {
		rd := rasm.NewRenderer()
		dd := rasm.Init(&Dropdown{Label: "Mode"})
		w, _ := rasm.Natural(dd, rd)
		require.InDelta(t, scalar.Ceil(text.PlainWidth(rd, "Mode: ")+float32(rd.Unit()+2*rd.Pad())), w, 0)
	})

	t.Run("inherited icon size", func(t *testing.T) {
		dd := rasm.Init(&Dropdown{FallbackIcon: icons.Checkmark()})
		dd.SetIconOnly(true)

		root := rasm.Init(&column.Column{Content: []rasm.Widget{dd}})
		root.SetFontScale(0.25)

		rd := rasm.NewRenderer()
		w, h := rasm.Natural(dd, rd)
		rasm.Arrange(dd, 10.4, 10.4, w, h, rd)

		rd.TextScale = 0.25

		size := rd.IconSize()
		require.LessOrEqual(t, size, dd.W-rd.Unit())
		require.LessOrEqual(t, size, dd.H)
		require.Equal(t, 16, size)
		require.InDelta(t, size, image.IconWidth(rd, icons.Checkmark(), ""), 0)
	})
}

func TestDropdown_DrawTree(t *testing.T) {
	rd := rasm.NewRenderer()
	dd := rasm.Init(&Dropdown{})

	dd.Items = []string{"Alpha", "Beta"}
	dd.SetIcons([]icons.Icon{{}, icons.Checkmark()})

	dd.Label = "Mode"

	w, h := rasm.Natural(dd, rd)
	widest := text.PlainWidth(rd, "Beta") + 16*rd.Scale() + rd.LayoutUnit()/4
	expected := int(
		widest + rd.TextWidth("Mode", false) + rd.TextWidth(": ", false) + 2*rd.LayoutPad() + rd.LayoutUnit(),
	)
	require.InDelta(t, expected, w, 1)
	require.InDelta(t, rd.LayoutUnit(), h, 0)

	iconOnly := rasm.Init(&Dropdown{})
	iconOnly.SetIconOnly(true)

	iconOnly.Items = []string{"A"}
	w, h = rasm.Natural(iconOnly, rd)
	require.InDelta(t, 2*rd.LayoutUnit(), w, 0)
	require.InDelta(t, rd.LayoutUnit(), h, 0)

	r := coretest.Frame(rd, 160, 40)

	dd.X, dd.Y, dd.W, dd.H = 10, 5, 120, rasm.Unit()
	dd.Value = 1
	dd.DrawTree(rd)

	ink := 0

	for y := dd.Y; y < dd.Y+dd.H; y++ {
		for x := dd.X; x < dd.X+dd.W/2; x++ {
			if coretest.Pixel(r, x, y) != 0 {
				ink++
			}
		}
	}

	require.Positive(t, ink, "the selected text draws")

	chevron := 0

	for y := dd.Y; y < dd.Y+dd.H; y++ {
		for x := dd.X + dd.W - 6*dd.H/10; x < dd.X+dd.W; x++ {
			if coretest.Pixel(r, x, y) != 0 {
				chevron++
			}
		}
	}

	require.Positive(t, chevron, "menubut draws its chevron")
}

func TestDropdown_Init(t *testing.T) {
	t.Run("ChoiceWidgetsOwnDynamicIconItems", func(t *testing.T) {
		for _, choice := range []*menu.Choice{&rasm.Init(&Dropdown{}).Choice, &rasm.Init(&enum.Enum{}).Choice} {
			choice.SetIcons([]icons.Icon{icons.Checkmark()})
			require.Len(t, choice.ItemIcons, 1)
			require.Equal(t, icons.Checkmark(), choice.ItemIcon(0))
		}
	})

	t.Run("ChoiceAndMenuMapping", func(t *testing.T) {
		var picked string

		dd := rasm.Init(&Dropdown{
			Label:     "Mode",
			Items:     []string{"Object", "Edit", "Sculpt"},
			Initial:   "Edit",
			ItemIcons: []icons.Icon{icons.X(), icons.Play(), icons.Pause()},
			OnChange:  func(v string) { picked = v },
		})
		require.Equal(t, "dropdown", dd.Type())
		require.Equal(t, "Mode", dd.Label)
		require.Equal(t, []string{"Object", "Edit", "Sculpt"}, dd.Items)
		require.Equal(t, 1, int(dd.Value))
		require.Equal(t, []icons.Icon{icons.X(), icons.Play(), icons.Pause()}, dd.ItemIcons)
		require.Equal(t, 1, int(dd.Defval))

		root := rasm.Init(&column.Column{Content: []rasm.Widget{dd}})
		ctx := rasm.NewContext(root)
		menu.Bind(ctx)
		dd.SetValue(2)
		require.Equal(t, "Sculpt", picked)

		_ = ctx
	})
}

func TestDropdown_Press(t *testing.T) {
	t.Run("click reveals rows without delaying selection", func(t *testing.T) {
		dd := rasm.Init(&Dropdown{Items: []string{"One", "Two", "Three", "Four", "Five"}, Initial: "One"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{dd}}), 320, 240)

		defer s.Close()

		s.Ctx.SetAnimationClock(s.Now)

		before := s.Frame()
		s.Click(dd.X+dd.W/2, dd.Y+dd.H/2, 0)

		start := s.Frame()
		require.Equal(t, 1, s.Ctx.Popups.Len())

		m := rasm.As[*menu.Menu](s.Ctx.Popups.At(0))
		last := m.RowRect(4)
		x, y := last.Min.X+last.Dx()/2, last.Min.Y+last.Dy()/2

		require.Equal(t, coretest.Pixel(before, x, y), coretest.Pixel(start, x, y))
		s.Advance(80 * time.Millisecond)

		mid := s.Frame()
		row := m.RowRect(2)
		require.NotEqual(
			t,
			coretest.Pixel(start, x, row.Min.Y+row.Dy()/2),
			coretest.Pixel(mid, x, row.Min.Y+row.Dy()/2),
		)

		require.Equal(t, last, m.RowRect(4))
		s.Click(x, y, 0)
		require.Equal(t, 4, int(dd.Value))
		require.Zero(t, s.Ctx.Popups.Len())
	})

	t.Run("DropdownPressOpensMenu", func(t *testing.T) {
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
		dd := rasm.Init(&Dropdown{})

		dd.Items = []string{"One", "Two"}
		dd.Label = "Mode"
		dd.Value = 1
		root.Add(dd)
		ctx.Layout()

		require.Equal(t, 1, dd.Press(&input.Event{}))
		require.Equal(t, 1, ctx.Popups.Len())

		popup := ctx.Popups.At(0)
		require.Same(t, dd.BaseWidget(), ctx.Popups.Owner(0))
		require.Equal(t, 2, menu.RowCount(popup))
		require.Equal(t, "One", menu.RowText(popup, 0))
		require.Equal(t, "Two", menu.RowText(popup, 1))
		require.Equal(t, 1, rasm.As[*menu.Menu](popup).Hot) // the selected row is highlighted by the popup

		// value behavior: wheel step, text round trip, reset
		dd.StepBy(1)
		require.InDelta(t, 0, dd.Value, 0)
		dd.StepBy(-1)
		require.InDelta(t, 1, dd.Value, 0)
		require.True(t, dd.FromText("Two"))
		require.InDelta(t, 1, dd.Value, 0)

		s, ok := dd.ToText()
		require.True(t, ok)
		require.Equal(t, "Two", s)

		dd.Defval = 1
		dd.Value = 0
		dd.Reset()
		require.InDelta(t, 1, dd.Value, 0)
	})

	t.Run("DropdownOpensRealMenu", func(t *testing.T) {
		ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
		dd := rasm.Init(&Dropdown{})

		dd.Items = []string{"One", "Two"}
		dd.Value = 1
		root.Add(dd)
		ctx.Layout()

		require.Equal(t, 1, dd.Press(&input.Event{}))
		require.Equal(t, 1, ctx.Popups.Len())

		popup := rasm.As[*menu.Menu](ctx.Popups.At(0))
		require.NotNil(t, popup)
		require.Equal(t, 1, popup.Hot) // the current item
		require.Same(t, dd.BaseWidget(), ctx.Popups.Owner(0))
	})
}

func TestDropdown_Key(t *testing.T) {
	t.Run("paste prefers exact labels before trimming", func(t *testing.T) {
		w := &Dropdown{Items: []string{"One", "Two", " Two "}}
		s := coretest.New(w, 200, 40)

		defer s.Close()

		s.Motion(10, 10, 0)
		s.SetClipboard(" Two ")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, 2, int(w.Value))
		s.SetClipboard("Two\n")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, 1, int(w.Value))
	})

	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
	t.Cleanup(ctx.Free)

	owner := rasm.Init(&Dropdown{Items: []string{"One", "Two"}, Initial: "One"})
	root.Add(owner)

	popup := menu.Menu{OnPick: func(string) { t.Fatal("payload reached fallback") }, Items: []menu.Item{
		{Text: "Numbers", Sub: []menu.Item{{Text: "Two", Data: 1, Description: "Second number"}}},
	}}
	popup.Open(ctx, owner)
	ctx.Layout()
	ctx.Key("t", "t", 0)

	var row a11y.Node

	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Second number", row.Description)
	ctx.Key("", "Return", 0)
	require.Equal(t, 1, int(owner.Value))
}
