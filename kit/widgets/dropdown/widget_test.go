// SPDX-License-Identifier: GPL-3.0-or-later

package dropdown

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/menutest"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/picker"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func TestDropdown_Draw(t *testing.T) {
	dd := New("", nil, "", Opt{})
	dd.Items = []string{"Alpha", "Beta"}
	dd.SetItemIconNames([]string{"", "CHECKMARK"})
	dd.Label = "Mode"
	w, h := kit.Natural(dd, testRD)
	widest := testRD.ContentWidth("Beta", dd.ItemIconAt(1), false)
	expected := int(widest + testRD.TextWidth("Mode", false) + testRD.TextWidth(": ", false) + 2.5*float32(kit.Unit()))
	require.InDelta(t, expected, w, 1)
	require.Equal(t, kit.Unit(), h)

	iconOnly := New("", nil, "", Opt{})
	iconOnly.SetIconOnly(true)
	iconOnly.Items = []string{"A"}
	w, h = kit.Natural(iconOnly, testRD)
	require.Equal(t, int(1.6*float32(kit.Unit())), w)
	require.Equal(t, kit.Unit(), h)

	r := menutest.DrawRig(testRD, 160, 40)
	dd.X, dd.Y, dd.W, dd.H = 10, 5, 120, kit.Unit()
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
		for _, icons := range []*picker.Choice{&New("", nil, "", Opt{}).Choice, &enum.New("", nil, "", enum.Opt{}).Choice} {
			icons.SetIconNames([]string{"CHECKMARK"})
			require.Equal(t, 1, icons.IconNameCount())
			name, ok := icons.IconNameAt(0)
			require.True(t, ok)
			require.Equal(t, "CHECKMARK", name)
			require.Equal(t, kit.IconsLookup("CHECKMARK"), icons.ItemIcon(0))
		}
	})

	t.Run("ChoiceAndMenuMapping", func(t *testing.T) {
		var picked string
		dd := New("Mode", []string{"Object", "Edit", "Sculpt"}, "Edit", Opt{
			Icons: []string{"X", "Y", "Z"}, OnChange: func(v string) { picked = v },
		})
		require.Equal(t, "dropdown", dd.Type())
		require.Equal(t, "Mode", dd.Label)
		require.Equal(t, []string{"Object", "Edit", "Sculpt"}, dd.Items)
		require.Equal(t, 1, int(dd.Value))
		require.Equal(t, []string{"X", "Y", "Z"}, dd.ItemIconsS)
		require.Equal(t, 1, int(dd.Defval))

		root := column.New(column.Opt{}, dd)
		ctx := kit.NewContext(root)
		menu.Bind(ctx)
		dd.SetValue(2)
		require.Equal(t, "Sculpt", picked)
		_ = ctx
	})
}

func TestDropdown_Press(t *testing.T) {
	t.Run("DropdownPressOpensMenu", func(t *testing.T) {
		ctx, root := menutest.PickerRig(t)
		dd := New("", nil, "", Opt{})
		dd.Items = []string{"One", "Two"}
		dd.Label = "Mode"
		dd.Value = 1
		root.Add(dd)
		ctx.Layout()

		require.Equal(t, 1, dd.Press(&kit.InputEvent{}))
		require.Equal(t, 1, ctx.PopupCount())
		popup := ctx.Popup(0)
		require.Same(t, dd.BaseWidget(), ctx.PopupOwner(0))
		require.Equal(t, 2, menu.MenuRowCount(popup))
		require.Equal(t, "One", menu.MenuRowText(popup, 0))
		require.Equal(t, "Two", menu.MenuRowText(popup, 1))
		require.Equal(t, 1, kit.As[*menu.Menu](popup).Hot) // the selected row is highlighted by the popup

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

		require.Equal(t, 1, dd.Press(&kit.InputEvent{}))
		require.Equal(t, 1, ctx.PopupCount())
		popup := kit.As[*menu.Menu](ctx.Popup(0))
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
	popup := menu.MenuShow(ctx, owner, []menu.MenuItem{
		{Text: "Numbers", Sub: []menu.MenuItem{{Text: "Two", Data: 1, Description: "Second number"}}},
	}, menu.MenuOpts{})
	ctx.Layout()
	ctx.Key("t", "t", 0)
	var row kit.A11yNode
	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Second number", row.Description)
	ctx.Key("", "Return", 0)
	require.Equal(t, 1, int(owner.Value))
}
