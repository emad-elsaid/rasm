// SPDX-License-Identifier: GPL-3.0-or-later

package dropdown

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/internal/menutest"
	"github.com/emad-elsaid/rasm/widgets/internal/picker"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func TestDropdown_Draw(t *testing.T) {
	dd := New("", nil, "", Opt{})

	dd.Items = []string{"Alpha", "Beta"}
	dd.SetIcons([]*icons.Icon{nil, icons.Checkmark})

	dd.Label = "Mode"

	w, h := rasm.Natural(dd, testRD)
	widest := testRD.ContentWidth("Beta", dd.ItemIconAt(1), false)
	expected := int(widest + testRD.TextWidth("Mode", false) + testRD.TextWidth(": ", false) + 2.5*float32(rasm.Unit()))
	require.InDelta(t, expected, w, 1)
	require.Equal(t, rasm.Unit(), h)

	iconOnly := New("", nil, "", Opt{})
	iconOnly.SetIconOnly(true)

	iconOnly.Items = []string{"A"}
	w, h = rasm.Natural(iconOnly, testRD)
	require.Equal(t, int(1.6*float32(rasm.Unit())), w)
	require.Equal(t, rasm.Unit(), h)

	r := menutest.DrawRig(testRD, 160, 40)

	dd.X, dd.Y, dd.W, dd.H = 10, 5, 120, rasm.Unit()
	dd.Value = 1
	dd.Draw(testRD)

	ink := 0

	for y := dd.Y; y < dd.Y+dd.H; y++ {
		for x := dd.X; x < dd.X+dd.W/2; x++ {
			if menutest.Pixel(r, x, y) != 0 {
				ink++
			}
		}
	}

	require.Greater(t, ink, 0, "the selected text draws")

	chevron := 0

	for y := dd.Y; y < dd.Y+dd.H; y++ {
		for x := dd.X + dd.W - 6*dd.H/10; x < dd.X+dd.W; x++ {
			if menutest.Pixel(r, x, y) != 0 {
				chevron++
			}
		}
	}

	require.Greater(t, chevron, 0, "menubut draws its chevron")
}

func TestNew(t *testing.T) {
	t.Run("ChoiceWidgetsOwnDynamicIconItems", func(t *testing.T) {
		for _, choice := range []*picker.Choice{&New("", nil, "", Opt{}).Choice, &enum.New("", nil, "", enum.Opt{}).Choice} {
			choice.SetIcons([]*icons.Icon{icons.Checkmark})
			require.Len(t, choice.ItemIcons, 1)
			require.Equal(t, icons.Checkmark, choice.ItemIcon(0))
		}
	})

	t.Run("ChoiceAndMenuMapping", func(t *testing.T) {
		var picked string

		dd := New("Mode", []string{"Object", "Edit", "Sculpt"}, "Edit", Opt{
			Icons: []*icons.Icon{icons.X, icons.Play, icons.Pause}, OnChange: func(v string) { picked = v },
		})
		require.Equal(t, "dropdown", dd.Type())
		require.Equal(t, "Mode", dd.Label)
		require.Equal(t, []string{"Object", "Edit", "Sculpt"}, dd.Items)
		require.Equal(t, 1, int(dd.Value))
		require.Equal(t, []*icons.Icon{icons.X, icons.Play, icons.Pause}, dd.ItemIcons)
		require.Equal(t, 1, int(dd.Defval))

		root := column.New(column.Opt{}, dd)
		ctx := rasm.NewContext(root)
		menu.Bind(ctx)
		dd.SetValue(2)
		require.Equal(t, "Sculpt", picked)

		_ = ctx
	})
}

func TestDropdown_Press(t *testing.T) {
	t.Run("click reveals rows without delaying selection", func(t *testing.T) {
		dd := New("", []string{"One", "Two", "Three", "Four", "Five"}, "One", Opt{})
		s := coretest.New(column.New(column.Opt{}, dd), 320, 240)

		defer s.Close()

		s.Ctx.SetAnimationClock(s.Now)

		before := s.Frame()
		s.Click(dd.X+dd.W/2, dd.Y+dd.H/2, 0)

		start := s.Frame()
		require.Equal(t, 1, s.Ctx.PopupCount())

		m := rasm.As[*menu.Menu](s.Ctx.Popup(0))
		last := m.RowRect(4)
		x, y := last.Xmin+last.W()/2, last.Ymin+last.H()/2

		if anim.Available() {
			require.Equal(t, menutest.Pixel(before, x, y), menutest.Pixel(start, x, y))
			s.Advance(80 * time.Millisecond)

			mid := s.Frame()
			row := m.RowRect(2)
			require.NotEqual(
				t,
				menutest.Pixel(start, x, row.Ymin+row.H()/2),
				menutest.Pixel(mid, x, row.Ymin+row.H()/2),
			)
		} else {
			require.NotEqual(t, menutest.Pixel(before, x, y), menutest.Pixel(start, x, y))
		}

		require.Equal(t, last, m.RowRect(4))
		s.Click(x, y, 0)
		require.Equal(t, 4, int(dd.Value))
		require.Zero(t, s.Ctx.PopupCount())
	})

	t.Run("DropdownPressOpensMenu", func(t *testing.T) {
		ctx, root := menutest.PickerRig(t)
		dd := New("", nil, "", Opt{})

		dd.Items = []string{"One", "Two"}
		dd.Label = "Mode"
		dd.Value = 1
		root.Add(dd)
		ctx.Layout()

		require.Equal(t, 1, dd.Press(&rasm.InputEvent{}))
		require.Equal(t, 1, ctx.PopupCount())

		popup := ctx.Popup(0)
		require.Same(t, dd.BaseWidget(), ctx.PopupOwner(0))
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
		ctx, root := menutest.MenuRig(t)
		dd := New("", nil, "", Opt{})

		dd.Items = []string{"One", "Two"}
		dd.Value = 1
		root.Add(dd)
		ctx.Layout()

		require.Equal(t, 1, dd.Press(&rasm.InputEvent{}))
		require.Equal(t, 1, ctx.PopupCount())

		popup := rasm.As[*menu.Menu](ctx.Popup(0))
		require.NotNil(t, popup)
		require.Equal(t, 1, popup.Hot) // the current item
		require.Same(t, dd.BaseWidget(), ctx.PopupOwner(0))
	})
}

func TestDropdown_Key(t *testing.T) {
	ctx, root := menutest.MenuRig(t)
	t.Cleanup(ctx.Free)

	owner := New("", []string{"One", "Two"}, "One", Opt{})
	root.Add(owner)
	menu.Show(ctx, owner, []menu.Item{
		{Text: "Numbers", Sub: []menu.Item{{Text: "Two", Data: 1, Description: "Second number"}}},
	}, menu.Opts{})

	popup := rasm.As[*menu.Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	ctx.Key("t", "t", 0)

	var row rasm.A11yNode

	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Second number", row.Description)
	ctx.Key("", "Return", 0)
	require.Equal(t, 1, int(owner.Value))
}
