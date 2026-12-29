// SPDX-License-Identifier: GPL-3.0-or-later

package coretest_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestBind(t *testing.T) {
	t.Run("ListViewFacadeDispatch", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		n := rasm.Init(&list.List{Items: []string{"one", "two"}})
		root.Add(n)

		renamed, activated := "", -1

		rasm.On(n, rasm.Handlers{
			Rename: func(_ rasm.Widget, index int, text string) {
				renamed = text

				require.Equal(t, 1, index)
			},
			Activate: func(_ rasm.Widget, index int) { activated = index },
		})
		ctx.Deliver(n, rasm.RenameEvent{N: n.BaseWidget(), Row: 1, Text: "two"})
		ctx.Deliver(n, rasm.ActivateEvent{N: n.BaseWidget(), Index: 1})
		require.Equal(t, "two", renamed)
		require.Equal(t, 1, activated)
	})

	t.Run("SwatchFacadeCallback", func(t *testing.T) {
		var got colors.Color

		sw := rasm.Init(
			&swatch.Swatch{
				Label:    text.Text{String: "colors.Color"},
				Color:    colors.Color{},
				OnChange: func(c colors.Color) { got = c },
			},
		)
		ctx := coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}))

		defer ctx.Free()

		sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
		require.InDelta(t, 0.1, got[0], 1e-6)
		require.InDelta(t, 0.2, got[1], 1e-6)
		require.InDelta(t, 0.3, got[2], 1e-6)
		require.InDelta(t, 1, got[3], 1e-6)
	})

	t.Run("TextCallbacksThroughBind", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		var gotText string

		tf := rasm.Init(&textfield.TextField{OnChange: func(s string) { gotText = s }})
		root.Add(tf)
		tf.SetValueString("abc")
		require.Equal(t, "abc", gotText)

		var gotArea string

		ta := rasm.Init(&textarea.Textarea{OnChange: func(s string) { gotArea = s }})
		root.Add(ta)
		ctx.Configure(300, 240)
		ctx.FocusNode(ta)
		ctx.Key("x", "x", 0)
		require.Equal(t, "x", gotArea)
	})

	t.Run("NumberRebind", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		numberEvents, lastNumber := 0, -1.0
		num := rasm.Init(&number.Number{
			Label:   text.Text{String: "Count"},
			Value:   5,
			Vmin:    0.0,
			HasMin:  true,
			Vmax:    100.0,
			HasMax:  true,
			Integer: true,
			OnChange: func(v float64) {
				numberEvents++

				lastNumber = v
			},
		})
		root.Add(num)

		num.SetValue(7)
		require.Equal(t, 1, numberEvents)
		require.InDelta(t, 7, lastNumber, 1e-9)
		num.SetValue(7) // unchanged: no event
		require.Equal(t, 1, numberEvents)
		menu.Bind(ctx) // idempotent: no second dispatcher
		num.SetValue(8)
		require.Equal(t, 2, numberEvents)

		rasm.Unbind(ctx)
		num.SetValue(9)
		require.Equal(t, 2, numberEvents)
		menu.Bind(ctx)
		num.SetValue(10)
		require.Equal(t, 3, numberEvents)
		require.InDelta(t, 10, lastNumber, 1e-9)
	})

	t.Run("FeatureImportsOpenColorPicker", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		cp := rasm.Init(&swatch.Swatch{Label: text.Text{String: "c"}, Color: colors.Color{0.2, 0.4, 0.6, 1}})
		root.Add(cp)
		ctx.Configure(300, 200)
		ctx.Press(cp.Box().X+cp.Box().W/2, cp.Box().Y+cp.Box().H/2, 0)
		ctx.Release(cp.Box().X+cp.Box().W/2, cp.Box().Y+cp.Box().H/2, 0)
		require.Equal(t, 1, ctx.Popups.Len())

		picker := rasm.As[*colorpicker.ColorPicker](ctx.Popups.At(0))

		require.NotNil(t, picker)
		require.Same(t, picker, picker.Hex.ParentWidget())
	})

	t.Run("EventsEnableRawDelivery", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		n := rasm.Init(&text.Text{String: "raw", Events: true, ViewEvents: true})
		plain := rasm.Init(&text.Text{String: "plain"})

		root.Add(n)
		root.Add(plain)
		require.NotZero(t, n.EventsEnabled())
		require.NotZero(t, n.ViewEventsEnabled())
		require.Zero(t, plain.EventsEnabled())

		keys, wheels, releases, presses, released := 0, 0, 0, 0, 0
		enters, leaves := 0, 0

		rasm.On(n, rasm.Handlers{
			Key:        func(_ rasm.Widget, text, keysym string, mods int) { keys++ },
			Wheel:      func(_ rasm.Widget, delta float64, mods int) { wheels++ },
			KeyRelease: func(_ rasm.Widget, keysym string, mods int) { releases++ },
			Press:      func(_ rasm.Widget, mods, button, x, y int) { presses++ },
			Release:    func(_ rasm.Widget, mods, button, x, y int) { released++ },
			Enter:      func(_ rasm.Widget, mods int) { enters++ },
			Leave:      func(_ rasm.Widget, mods int) { leaves++ },
		})
		ctx.Configure(240, 160)

		x, y := n.Box().X+n.Box().W/2, n.Box().Y+n.Box().H/2
		ctx.Motion(x, y, 0)
		ctx.Key("a", "a", 0)
		ctx.Wheel(x, y, 1, 0)
		ctx.KeyRelease("a", 0)
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)

		require.Equal(t, 1, keys)
		require.Equal(t, 1, wheels)
		require.Equal(t, 1, releases)
		require.Equal(t, 1, presses)
		require.Equal(t, 1, released)
		require.Equal(t, 1, enters)

		ctx.Motion(plain.Box().X+plain.Box().W/2, plain.Box().Y+plain.Box().H/2, 0)
		require.Equal(t, 1, leaves)
		ctx.Key("b", "b", 0)
		require.Equal(t, 1, keys, "a node without Events gets no raw key")
	})
}
